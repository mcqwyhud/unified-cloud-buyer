package providerhttp

import (
	"encoding/json"
	"testing"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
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

func TestOptionalRequestMappingOmitsMissingAndPreservesTypes(t *testing.T) {
	op:=providerconfig.Operation{
		RequestMapping:map[string]string{"region":"request.requirements.region","plan":"offer.product_id"},
		OptionalRequestMapping:map[string]string{
			"enable_ipv6":"request.parameters.enable_ipv6",
			"ssh_key_ids":"request.parameters.ssh_key_ids",
			"snapshot_id":"request.parameters.snapshot_id",
		},
	}
	source:=map[string]any{
		"request":map[string]any{
			"requirements":map[string]any{"region":"nrt"},
			"parameters":map[string]any{"enable_ipv6":false,"ssh_key_ids":[]any{"key-1"}},
		},
		"offer":map[string]any{"product_id":"vc2-1c-1gb"},
	}
	payload,err:=requestPayload(op,source)
	if err!=nil { t.Fatal(err) }
	object:=payload.(map[string]any)
	if object["region"]!="nrt" || object["plan"]!="vc2-1c-1gb" { t.Fatalf("required fields missing: %#v",object) }
	if value,ok:=object["enable_ipv6"].(bool); !ok || value { t.Fatalf("boolean type/value not preserved: %#v",object["enable_ipv6"]) }
	if value,ok:=object["ssh_key_ids"].([]any); !ok || len(value)!=1 || value[0]!="key-1" { t.Fatalf("array type/value not preserved: %#v",object["ssh_key_ids"]) }
	if _,ok:=object["snapshot_id"]; ok { t.Fatalf("missing optional field should be omitted: %#v",object) }
}

func TestResponseMappingSupportsArrayIndex(t *testing.T) {
	op := providerconfig.Operation{ResponseMapping: map[string]string{
		"id": "InstanceIdSets.InstanceIdSet.0.InstanceId",
	}}
	got, err := normalizeResponse(op, []byte(`{"InstanceIdSets":{"InstanceIdSet":[{"InstanceId":"i-abc"}]}}`), false)
	if err != nil { t.Fatal(err) }
	var result map[string]any
	if err := json.Unmarshal(got, &result); err != nil { t.Fatal(err) }
	if result["id"] != "i-abc" { t.Fatalf("unexpected array mapping: %s", got) }
}


func TestDeclarativePurchaseResourceMappingSupportsDynamicAttributesAndMultipleResources(t *testing.T) {
	op:=providerconfig.Operation{
		ResponseMapping:map[string]string{"id":"order.id","provider_order_id":"order.number","status":"order.state"},
		ResponseResourcesPath:"data.instances",
		ResponseResourceMapping:map[string]string{"id":"instance_id","status":"state","attributes.address":"network.ip","attributes.port":"network.port","attributes.credentials.username":"auth.user","attributes.credentials.password":"auth.pass"},
	}
	got,err:=normalizeResponse(op,[]byte(`{"order":{"id":"o-1","number":"p-1","state":"fulfilled"},"data":{"instances":[{"instance_id":"r-1","state":"active","network":{"ip":"192.0.2.1","port":8080},"auth":{"user":"u1","pass":"p1"}},{"instance_id":"r-2","state":"active","network":{"ip":"192.0.2.2","port":8081},"auth":{"user":"u2","pass":"p2"}}]}}`),false)
	if err!=nil { t.Fatal(err) }
	var result map[string]any
	if err:=json.Unmarshal(got,&result); err!=nil { t.Fatal(err) }
	resources,ok:=result["resources"].([]any); if !ok || len(resources)!=2 { t.Fatalf("unexpected mapped resources: %s",got) }
	first:=resources[0].(map[string]any); attrs:=first["attributes"].(map[string]any)
	if result["id"]!="o-1" || attrs["address"]!="192.0.2.1" { t.Fatalf("dynamic attributes were not mapped: %s",got) }
	credentials:=attrs["credentials"].(map[string]any)
	if credentials["username"]!="u1" || credentials["password"]!="p1" { t.Fatalf("nested attributes were not mapped: %s",got) }
}

func TestDeclarativeResponseCollectionUsesConfiguredOutputName(t *testing.T) {
	op := providerconfig.Operation{
		ResponseCollectionPath: "instances",
		ResponseCollectionName: "resources",
		ResponseItemMapping: map[string]string{"id": "id", "status": "state"},
	}
	got, err := normalizeResponse(op, []byte(`{"instances":[{"id":"i-1","state":"active"}]}`), true)
	if err != nil { t.Fatal(err) }
	var result map[string]json.RawMessage
	if err := json.Unmarshal(got, &result); err != nil { t.Fatal(err) }
	if _, ok := result["resources"]; !ok { t.Fatalf("configured collection name missing: %s", got) }
	if _, ok := result["offers"]; ok { t.Fatalf("hard-coded offers key should not be present: %s", got) }
}
