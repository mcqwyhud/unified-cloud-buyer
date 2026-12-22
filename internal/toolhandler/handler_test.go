package toolhandler

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/purchase"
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
