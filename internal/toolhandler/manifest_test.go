package toolhandler

import (
	"encoding/json"
	"testing"

	"github.com/mcqwyhud/unified-service-tool/internal/authorization"
	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
)

func TestManifest(t *testing.T) {
	var manifest struct {
		SchemaVersion int `json:"schemaVersion"`
		Tools []struct {
			ID string `json:"id"`
			Effect string `json:"effect"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(Manifest(), &manifest); err != nil { t.Fatal(err) }
	if manifest.SchemaVersion != 1 || len(manifest.Tools) == 0 { t.Fatal("invalid manifest") }

	manifestIDs := make(map[string]bool, len(manifest.Tools))
	for _, tool := range manifest.Tools {
		if tool.ID == "" || manifestIDs[tool.ID] || tool.InputSchema["type"] != "object" {
			t.Fatalf("invalid or duplicate tool: %s", tool.ID)
		}
		if tool.Effect != "read" && tool.Effect != "write" && tool.Effect != "destructive" {
			t.Fatalf("invalid effect: %s", tool.ID)
		}
		manifestIDs[tool.ID] = true
	}

	service, err := purchase.NewService(fakeProvider{})
	if err != nil { t.Fatal(err) }
	handler, err := NewWithPolicy(service, authorization.Policy{Version:"manifest-test-v1"})
	if err != nil { t.Fatal(err) }
	registeredIDs := handler.ToolIDs()
	if len(manifestIDs) != len(registeredIDs) {
		t.Fatalf("manifest/handler tool count mismatch: manifest=%d handler=%d", len(manifestIDs), len(registeredIDs))
	}
	for _, id := range registeredIDs {
		if !manifestIDs[id] { t.Errorf("handler tool missing from manifest: %s", id) }
		delete(manifestIDs, id)
	}
	for id := range manifestIDs { t.Errorf("manifest tool has no handler: %s", id) }
}
