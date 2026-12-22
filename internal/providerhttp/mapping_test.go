package providerhttp

import (
	"encoding/json"
	"testing"

	"github.com/mcqwyhud/unified-cloud-buyer/internal/providerconfig"
)

func TestDeclarativeResponseCollectionMapping(t *testing.T) {
	op:=providerconfig.Operation{ResponseCollectionPath:"data.items",ResponseItemMapping:map[string]string{
		"id":"sku","product_id":"sku","available":"enabled","attributes":"spec",
	}}
	got,err:=normalizeResponse(op,[]byte(`{"data":{"items":[{"sku":"vm-1","enabled":true,"spec":{"cpu":2}}]}}`),true)
	if err!=nil { t.Fatal(err) }
	var result struct { Offers []map[string]any `json:"offers"` }
	if err:=json.Unmarshal(got,&result); err!=nil { t.Fatal(err) }
	if len(result.Offers)!=1 || result.Offers[0]["product_id"]!="vm-1" { t.Fatalf("unexpected mapping: %s",got) }
}

func TestDeclarativeRequestMapping(t *testing.T) {
	payload,err:=requestPayload(providerconfig.Operation{RequestMapping:map[string]string{"sku":"offer.product_id","count":"request.quantity"}},map[string]any{"request":map[string]any{"quantity":2},"offer":map[string]any{"product_id":"vm-1"}})
	if err!=nil { t.Fatal(err) }
	object:=payload.(map[string]any)
	if object["sku"]!="vm-1" || object["count"]!=float64(2) { t.Fatalf("unexpected payload: %#v",object) }
}

func TestQueryParameterMapping(t *testing.T) {
	values,err:=queryParameters(providerconfig.Operation{QueryMapping:map[string]string{"region":"request.requirements.region","count":"request.quantity"}},map[string]any{"request":map[string]any{"requirements":map[string]any{"region":"us"},"quantity":2}})
	if err!=nil { t.Fatal(err) }
	if values["region"]!="us" || values["count"]!="2" { t.Fatalf("unexpected query mapping: %#v",values) }
}
