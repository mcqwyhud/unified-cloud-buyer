package providerhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mcqwyhud/unified-service-tool/internal/providerconfig"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
	"github.com/mcqwyhud/unified-service-tool/internal/providerruntime"
)

func TestReleaseAcceptsVultrStyleNoContent(t *testing.T) {
	deleted:=false
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		switch {
		case r.Method==http.MethodGet && r.URL.Path=="/instances/vm-123":
			_ = json.NewEncoder(w).Encode(map[string]any{"instance":map[string]any{"id":"vm-123","status":"active"}})
		case r.Method==http.MethodDelete && r.URL.Path=="/instances/vm-123":
			deleted=true
			w.WriteHeader(http.StatusNoContent)
		default: http.NotFound(w,r)
		}
	}))
	defer server.Close()
	cfg:=providerconfig.Config{
		SchemaVersion:"1",
		Provider:providerconfig.Provider{ID:"demo",Name:"Demo"},
		API:providerconfig.API{BaseURL:server.URL,AllowedHosts:[]string{"127.0.0.1"},Timeout:providerconfig.Duration(5e9)},
		Operations:map[string]providerconfig.Operation{
			"resource_get":{Effect:"read",Method:"GET",Path:"/instances/{id}",PathParameters:map[string]string{"id":"resource_id"},ResponseMapping:map[string]string{"id":"instance.id","status":"instance.status"}},
			"release":{Effect:"destructive",Method:"DELETE",Path:"/instances/{id}",PathParameters:map[string]string{"id":"request.resource_id"},SuccessStatus:[]int{204},DefinitiveFailureStatus:[]int{404}},
		},
	}
	provider,err:=New(cfg,providerruntime.New(server.Client())); if err!=nil { t.Fatal(err) }
	resource,err:=provider.GetResource(context.Background(),"vm-123"); if err!=nil { t.Fatal(err) }
	result,err:=provider.Release(context.Background(),purchase.ReleaseRequest{ProviderID:"demo",ResourceID:"vm-123",IdempotencyKey:"release-123"},resource)
	if err!=nil { t.Fatal(err) }
	if !deleted || result.Status!=purchase.OrderFulfilled || result.ResourceID!="vm-123" { t.Fatalf("unexpected release: deleted=%v result=%+v",deleted,result) }
}
