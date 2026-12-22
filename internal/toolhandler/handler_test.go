package toolhandler

import (
	"context"
	"encoding/json"
	"testing"
	"os"
	"path/filepath"

	"github.com/mcqwyhud/unified-service-tool/internal/catalog"

	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
)

type fakeProvider struct{}
func(fakeProvider) ID()string{return "fake"}
func(fakeProvider) Discover(context.Context,purchase.Request)([]purchase.Offer,error){return []purchase.Offer{{ID:"offer",ProviderID:"fake",ProductID:"vm",Available:true}},nil}
func(fakeProvider) Purchase(context.Context,purchase.Request,purchase.Offer)(purchase.Order,error){return purchase.Order{ID:"order",Status:purchase.OrderFulfilled},nil}

func TestHandlerPurchase(t *testing.T){
	service,err:=purchase.NewService(fakeProvider{}); if err!=nil { t.Fatal(err) }
	handler,_:=New(service)
	input:=json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"test"}`)
	result,err:=handler.Call(context.Background(),"purchase",input); if err!=nil { t.Fatal(err) }
	if result.(purchase.Result).Order.ID!="order" { t.Fatal("unexpected purchase result") }
}

func TestHandlerRejectsUnknownToolAndTrailingJSON(t *testing.T){
	service,_:=purchase.NewService(fakeProvider{}); handler,_:=New(service)
	if _,err:=handler.Call(context.Background(),"unknown",json.RawMessage(`{}`)); err==nil { t.Fatal("expected unknown tool error") }
	if _,err:=handler.Call(context.Background(),"purchase",json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"x"} {}`)); err==nil { t.Fatal("expected trailing JSON error") }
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
	service,_:=purchase.NewService(fakeProvider{}); handler,_:=New(service,registry)
	input:=json.RawMessage(`{"category":"compute.virtual-machine","capability_id":"compute.virtualization","capability_version":"1.0.0","requirements":{"vcpu":"four"},"quantity":1,"idempotency_key":"bad-capability"}`)
	if _,err:=handler.Call(context.Background(),"purchase",input); err==nil { t.Fatal("expected capability type validation error") }
}

func TestHandlerPurchaseStatusQuery(t *testing.T) {
	service,_:=purchase.NewService(fakeProvider{}); handler,_:=New(service)
	input:=json.RawMessage(`{"category":"compute","requirements":{"region":"us"},"quantity":1,"idempotency_key":"status-key"}`)
	if _,err:=handler.Call(context.Background(),"purchase",input); err!=nil { t.Fatal(err) }
	result,err:=handler.Call(context.Background(),"purchase.get",json.RawMessage(`{"idempotency_key":"status-key"}`)); if err!=nil { t.Fatal(err) }
	if result.(purchase.PurchaseStatus).Status!="fulfilled" { t.Fatalf("unexpected status: %+v",result) }
}
