package providerhttp

import (
    "os"
    "path/filepath"
    "testing"

    "github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

func TestJSONBodyTemplatePreservesTypesAndOmitsOptionalFields(t *testing.T) {
    dir := t.TempDir()
    templateDir := filepath.Join(dir, "workflows", "templates")
    if err := os.MkdirAll(templateDir, 0700); err != nil { t.Fatal(err) }
    body := "{\n" +
        "  \"region\": \"{{request.requirements.region}}\",\n" +
        "  \"plan\": \"{{offer.product_id}}\",\n" +
        "  \"enable_ipv6\": \"{{request.parameters.enable_ipv6?}}\",\n" +
        "  \"ssh_key_ids\": \"{{request.parameters.ssh_key_ids?}}\",\n" +
        "  \"snapshot_id\": \"{{request.parameters.snapshot_id?}}\",\n" +
        "  \"metadata\": \"{{request.parameters.metadata?}}\",\n" +
        "  \"label\": \"node-{{request.parameters.label}}\"\n" +
        "}"
    if err := os.WriteFile(filepath.Join(templateDir, "purchase.json"), []byte(body), 0600); err != nil { t.Fatal(err) }
    cfg := providerconfig.Config{ProviderDir:dir}
    op := providerconfig.Operation{BodyFile:"workflows/templates/purchase.json"}
    source := map[string]any{
        "request":map[string]any{
            "requirements":map[string]any{"region":"nrt"},
            "parameters":map[string]any{
                "enable_ipv6":false,
                "ssh_key_ids":[]any{"key-1"},
                "metadata":map[string]any{"source":"test"},
                "label":"edge",
            },
        },
        "offer":map[string]any{"product_id":"vc2-1c-1gb"},
    }
    payload, err := requestPayloadWithConfig(cfg, op, source)
    if err != nil { t.Fatal(err) }
    object := payload.(map[string]any)
    if object["region"]!="nrt" || object["plan"]!="vc2-1c-1gb" || object["label"]!="node-edge" { t.Fatalf("unexpected string values: %#v",object) }
    if value,ok:=object["enable_ipv6"].(bool); !ok || value { t.Fatalf("boolean type was not preserved: %#v",object["enable_ipv6"]) }
    if value,ok:=object["ssh_key_ids"].([]any); !ok || len(value)!=1 { t.Fatalf("array type was not preserved: %#v",object["ssh_key_ids"]) }
    if value,ok:=object["metadata"].(map[string]any); !ok || value["source"]!="test" { t.Fatalf("object type was not preserved: %#v",object["metadata"]) }
    if _,ok:=object["snapshot_id"]; ok { t.Fatalf("missing optional key should be omitted: %#v",object) }
}

func TestJSONBodyTemplateRequiresRequiredValues(t *testing.T) {
    dir := t.TempDir()
    filename := filepath.Join(dir, "body.json")
    if err := os.WriteFile(filename, []byte("{\"region\":\"{{request.requirements.region}}\"}"), 0600); err != nil { t.Fatal(err) }
    _, err := requestPayloadWithConfig(providerconfig.Config{ProviderDir:dir}, providerconfig.Operation{BodyFile:"body.json"}, map[string]any{"request":map[string]any{"requirements":map[string]any{}}})
    if err == nil { t.Fatal("expected missing required template value error") }
}
