package providerhttp

import (
	"testing"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
)

func TestPathAndHeaderParameterMappings(t *testing.T) {
	op := providerconfig.Operation{
		PathParameters: map[string]string{"instance_id":"resource.id"},
		HeaderMapping: map[string]string{"X-Region":"request.region"},
	}
	source := map[string]any{
		"resource":map[string]any{"id":"vm-123"},
		"request":map[string]any{"region":"us-east"},
	}
	path, err := pathParameters(op, source)
	if err != nil { t.Fatal(err) }
	headers, err := headerParameters(op, source)
	if err != nil { t.Fatal(err) }
	if path["instance_id"] != "vm-123" || headers["X-Region"] != "us-east" { t.Fatalf("unexpected mapped values: %#v %#v", path, headers) }
}

func TestPathAndHeaderMappingsRejectMissingSource(t *testing.T) {
	op := providerconfig.Operation{PathParameters:map[string]string{"id":"resource.id"}, HeaderMapping:map[string]string{"X-Region":"request.region"}}
	if _, err := pathParameters(op, map[string]any{}); err == nil { t.Fatal("expected missing path source error") }
	if _, err := headerParameters(op, map[string]any{}); err == nil { t.Fatal("expected missing header source error") }
}
