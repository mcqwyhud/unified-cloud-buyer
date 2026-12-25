package toolhandler

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"os"
	"path/filepath"
	"strings"

	"github.com/mcqwyhud/unified-service-tool/internal/authorization"
	"github.com/mcqwyhud/unified-service-tool/internal/catalog"

	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
)

type fakeProvider struct{}
func(fakeProvider) ID()string{return "fake"}
func(fakeProvider) Discover(context.Context,purchase.Request)([]purchase.Offer,error){return []purchase.Offer{{ID:"offer",ProviderID:"fake",ProductID:"vm",Available:true}},nil}
func(fakeProvider) Purchase(context.Context,purchase.Request,purchase.Offer)(purchase.Order,error){return purchase.Order{ID:"order",Status:purchase.OrderFulfilled},nil}
func(fakeProvider) CallWorkflow(_ context.Context, operation string, input json.RawMessage) (json.RawMessage, error) {
	if operation != "list" { return nil, errors.New("unexpected operation") }
	return json.RawMessage(`{"resources":[{"id":"i-1"}]}`), nil
}
func(fakeProvider) ValidateWorkflow(operation string, input json.RawMessage) error {
	if operation != "create" { return errors.New("unexpected operation") }
	return nil
}
func(fakeProvider) ExecuteWorkflow(_ context.Context, operation string, input json.RawMessage) (json.RawMessage, error) {
	if operation != "create" { return nil, errors.New("unexpected operation") }
	return json.RawMessage(`{"id":"sub-1"}`), nil
}

type countingWorkflowProvider struct { calls *int }
func (p countingWorkflowProvider) ID() string { return "counting" }
func (p countingWorkflowProvider) Discover(context.Context, purchase.Request) ([]purchase.Offer, error) { return nil, nil }
func (p countingWorkflowProvider) Purchase(context.Context, purchase.Request, purchase.Offer) (purchase.Order, error) { return purchase.Order{}, errors.New("unused") }
func (p countingWorkflowProvider) ValidateWorkflow(operation string, input json.RawMessage) error {
	if operation != "create" { return errors.New("unexpected operation") }
	return nil
}
func (p countingWorkflowProvider) ExecuteWorkflow(context.Context, string, json.RawMessage) (json.RawMessage, error) {
	(*p.calls)++
	return json.RawMessage(`{"id":"created-once"}`), nil
}

type fakeBatchRenewProvider struct {
	fakeProvider
	executeCalls int
}

func (p *fakeBatchRenewProvider) ID() string { return "onesproxy-static" }
func (p *fakeBatchRenewProvider) GetResource(_ context.Context, id string) (purchase.Resource, error) {
	return purchase.Resource{ID:id, ProviderID:"onesproxy-static", Status:"active", Renewable:true}, nil
}
func (p *fakeBatchRenewProvider) Renew(context.Context, purchase.RenewalRequest, purchase.Resource) (purchase.Renewal, error) {
	return purchase.Renewal{}, errors.New("single renewal should not be used")
}
func (p *fakeBatchRenewProvider) ValidateWorkflow(operation string, _ json.RawMessage) error {
	if operation != "renew_batch" { return errors.New("unexpected workflow: " + operation) }
	return nil
}
func (p *fakeBatchRenewProvider) ExecuteWorkflow(_ context.Context, operation string, _ json.RawMessage) (json.RawMessage, error) {
	if operation != "renew_batch" { return nil, errors.New("unexpected workflow: " + operation) }
	p.executeCalls++
	return json.RawMessage(`{"id":"TO-1","provider_order_id":"TO-1","total_count":2,"success_count":2,"fail_count":0,"results":[{"proxy_id":"ST-1","success":true},{"proxy_id":"ST-2","success":true}]}`), nil
}

func newTestHandler(service *purchase.Service, registries ...*catalog.Registry) (*Handler, error) {
	policy := authorization.Policy{Version:"test-v1", Rules: []authorization.Rule{{PrincipalID:"*", ToolID:"*", Effect:authorization.EffectRead, Decision:authorization.DecisionAllow},{PrincipalID:"*", ToolID:"*", Effect:authorization.EffectWrite, Decision:authorization.DecisionAllow},{PrincipalID:"*", ToolID:"*", Effect:authorization.EffectDestructive, Decision:authorization.DecisionAllow}}}
	return NewWithPolicy(service, policy, registries...)
}

func testAuthorizedContext() context.Context { return authorization.WithPrincipal(context.Background(), authorization.Principal{ID:"test-suite", Type:"test"}) }

func TestHandlerPurchase(t *testing.T){
	service,err:=purchase.NewService(fakeProvider{}); if err!=nil { t.Fatal(err) }
	handler,_:=newTestHandler(service)
	input:=json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"test"}`)
	result,err:=handler.Call(testAuthorizedContext(),"purchase",input); if err!=nil { t.Fatal(err) }
	if result.(purchase.Result).Order.ID!="order" { t.Fatal("unexpected purchase result") }
}

func TestHandlerRejectsUnknownToolAndTrailingJSON(t *testing.T){
	service,_:=purchase.NewService(fakeProvider{}); handler,_:=newTestHandler(service)
	if _,err:=handler.Call(testAuthorizedContext(),"unknown",json.RawMessage(`{}`)); err==nil { t.Fatal("expected unknown tool error") }
	if _,err:=handler.Call(testAuthorizedContext(),"purchase",json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"x"} {}`)); err==nil { t.Fatal("expected trailing JSON error") }
}

func TestHandlerValidatesCapabilityWhenDeclared(t *testing.T) {
	dir:=t.TempDir()
	data:=`schema_version: "1"
id: compute.virtualization
version: "1.0.0"
properties:
  vcpu: {type: integer}
required: [vcpu]
`
	if err:=os.WriteFile(filepath.Join(dir,"vm.yaml"),[]byte(data),0600); err!=nil { t.Fatal(err) }
	registry,err:=catalog.LoadRegistry(dir); if err!=nil { t.Fatal(err) }
	service,_:=purchase.NewService(fakeProvider{}); handler,_:=newTestHandler(service,registry)
	input:=json.RawMessage(`{"category":"compute.virtual-machine","capability_id":"compute.virtualization","capability_version":"1.0.0","requirements":{"vcpu":"four"},"quantity":1,"idempotency_key":"bad-capability"}`)
	if _,err:=handler.Call(testAuthorizedContext(),"purchase",input); err==nil { t.Fatal("expected capability type validation error") }
}

func TestHandlerPurchaseStatusQuery(t *testing.T) {
	service,_:=purchase.NewService(fakeProvider{}); handler,_:=newTestHandler(service)
	input:=json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"status-key"}`)
	if _,err:=handler.Call(testAuthorizedContext(),"purchase",input); err!=nil { t.Fatal(err) }
	result,err:=handler.Call(testAuthorizedContext(),"purchase.get",json.RawMessage(`{"idempotency_key":"status-key"}`)); if err!=nil { t.Fatal(err) }
	if result.(purchase.PurchaseStatus).Status!="fulfilled" { t.Fatalf("unexpected status: %+v",result) }
}

func TestHandlerCallsProviderWorkflow(t *testing.T) {
	service, err := purchase.NewService(fakeProvider{})
	if err != nil { t.Fatal(err) }
	handler, _ := newTestHandler(service)
	input := json.RawMessage(`{"provider_id":"fake","operation":"list","input":{"page":1}}`)
	result, err := handler.Call(testAuthorizedContext(), "provider.call", input)
	if err != nil { t.Fatal(err) }
	raw, ok := result.(json.RawMessage)
	if !ok { t.Fatalf("expected raw JSON result, got %T", result) }
	var decoded map[string][]map[string]string
	if err := json.Unmarshal(raw, &decoded); err != nil { t.Fatal(err) }
	if len(decoded["resources"]) != 1 || decoded["resources"][0]["id"] != "i-1" {
		t.Fatalf("unexpected workflow result: %s", raw)
	}
}

func TestHandlerExecutesProviderWriteWorkflowIdempotently(t *testing.T) {
	service, err := purchase.NewService(fakeProvider{})
	if err != nil { t.Fatal(err) }
	handler, _ := newTestHandler(service)
	input := json.RawMessage(`{"provider_id":"fake","operation":"create","idempotency_key":"subaccount-create-1","input":{"parameters":{"user_ref":"u1"}}}`)
	result, err := handler.Call(testAuthorizedContext(), "provider.execute", input)
	if err != nil { t.Fatal(err) }
	if string(result.(json.RawMessage)) != `{"id":"sub-1"}` { t.Fatalf("unexpected result: %v", result) }
	result, err = handler.Call(testAuthorizedContext(), "provider.execute", input)
	if err != nil { t.Fatal(err) }
	if string(result.(json.RawMessage)) != `{"id":"sub-1"}` { t.Fatalf("unexpected replay result: %v", result) }
	if _, err := handler.Call(testAuthorizedContext(), "provider.execute", json.RawMessage(`{"provider_id":"fake","operation":"create","idempotency_key":"subaccount-create-1","input":{"parameters":{"user_ref":"u2"}}}`)); !errors.Is(err, purchase.ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}
}

func TestProviderWriteWorkflowDoesNotReplayExternalSideEffect(t *testing.T) {
	calls := 0
	service, err := purchase.NewService(countingWorkflowProvider{calls:&calls})
	if err != nil { t.Fatal(err) }
	handler, _ := newTestHandler(service)
	input := json.RawMessage(`{"provider_id":"counting","operation":"create","idempotency_key":"same-key","input":{"parameters":{"user":"u1"}}}`)
	for i := 0; i < 2; i++ {
		result, callErr := handler.Call(testAuthorizedContext(), "provider.execute", input)
		if callErr != nil { t.Fatal(callErr) }
		if string(result.(json.RawMessage)) != `{"id":"created-once"}` { t.Fatalf("unexpected result: %v", result) }
	}
	if calls != 1 { t.Fatalf("expected one external write, got %d", calls) }
}

func TestHandlerRejectsCapabilityWithoutRegistry(t *testing.T) {
	service,err:=purchase.NewService(fakeProvider{}); if err!=nil { t.Fatal(err) }
	handler,_:=newTestHandler(service)
	input:=json.RawMessage(`{"category":"compute.virtual-machine","capability_id":"compute.virtualization","capability_version":"1.0.0","requirements":{"vcpu":2},"quantity":1,"idempotency_key":"missing-schema"}`)
	if _,err:=handler.Call(testAuthorizedContext(),"purchase",input); err==nil { t.Fatal("expected missing capability registry error") }
}

func TestHandlerBatchRenewalUsesDedicatedIdempotentTool(t *testing.T) {
	provider := &fakeBatchRenewProvider{}
	service, err := purchase.NewService(provider)
	if err != nil { t.Fatal(err) }
	handler, _ := newTestHandler(service)
	input := json.RawMessage(`{"provider_id":"onesproxy-static","resource_ids":["ST-1","ST-2"],"period":{"unit":"day","count":30},"idempotency_key":"batch-renew-1"}`)
	for i := 0; i < 2; i++ {
		result, callErr := handler.Call(testAuthorizedContext(), "resource.renew.batch", input)
		if callErr != nil { t.Fatal(callErr) }
		batch := result.(purchase.BatchRenewalResult)
		if batch.ProviderOrderID != "TO-1" || batch.SuccessCount != 2 || batch.FailCount != 0 {
			t.Fatalf("unexpected batch renewal result: %+v", batch)
		}
	}
	if provider.executeCalls != 1 { t.Fatalf("expected one provider write, got %d", provider.executeCalls) }
	if _, err := handler.Call(testAuthorizedContext(), "provider.execute", json.RawMessage(`{"provider_id":"onesproxy-static","operation":"renew_batch","idempotency_key":"unsafe","input":{"parameters":{"days":30,"proxy_ids":["ST-1"]}}}`)); err == nil {
		t.Fatal("generic provider.execute must not expose the destructive renew_batch workflow")
	}
}

func TestBatchRenewalRejectsDuplicateResourceIDs(t *testing.T) {
	req := purchase.BatchRenewalRequest{
		ProviderID:"onesproxy-static", ResourceIDs:[]string{"ST-1","ST-1"},
		Period:purchase.RenewalPeriod{Unit:"day",Count:30}, IdempotencyKey:"duplicate-resource",
	}
	if err := req.Validate(); err == nil { t.Fatal("expected duplicate resource ID validation error") }
}


func TestRegisteredToolIDsAreImplementedByHandler(t *testing.T) {
	service, err := purchase.NewService(fakeProvider{})
	if err != nil { t.Fatal(err) }
	handler, err := newTestHandler(service)
	if err != nil { t.Fatal(err) }

	for _, id := range RegisteredToolIDs() {
		_, callErr := handler.Call(testAuthorizedContext(), id, json.RawMessage(`{}`))
		if callErr == nil { t.Errorf("tool %q unexpectedly accepted an empty input", id) }
		if callErr != nil && strings.Contains(callErr.Error(), "unknown tool") {
			t.Errorf("registered tool %q has no handler implementation", id)
		}
	}
}

func TestHandlerRejectsUnauthenticatedInvocation(t *testing.T) {
	service, err := purchase.NewService(fakeProvider{})
	if err != nil { t.Fatal(err) }
	handler, err := newTestHandler(service)
	if err != nil { t.Fatal(err) }
	if _, err := handler.Call(testAuthorizedContext(), ToolPurchase, json.RawMessage(`{}`)); !errors.Is(err, authorization.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated error before tool execution, got %v", err)
	}
}

func TestHandlerRequiresConfirmationBeforeWrite(t *testing.T) {
	service, err := purchase.NewService(fakeProvider{})
	if err != nil { t.Fatal(err) }
	handler, err := newTestHandler(service)
	if err != nil { t.Fatal(err) }
	ctx := authorization.WithPrincipal(context.Background(), authorization.Principal{ID:"agent", Type:"service"})
	_, err = handler.Call(ctx, ToolPurchase, json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"must-not-execute"}`))
	if !errors.Is(err, ErrConfirmationRequired) { t.Fatalf("expected confirmation requirement, got %v", err) }
	if _, err := handler.Call(ctx, ToolPurchaseGet, json.RawMessage(`{"idempotency_key":"must-not-execute"}`)); !errors.Is(err, purchase.ErrIdempotencyNotFound) {
		t.Fatalf("purchase side effect happened before confirmation: %v", err)
	}
}
