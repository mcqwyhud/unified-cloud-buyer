package toolhandler

import "encoding/json"

// Stable identifiers used by the dispatch implementation.
const (
	ToolPurchase = "purchase"
	ToolPurchaseGet = "purchase.get"
	ToolResourceRenewGet = "resource.renew.get"
	ToolResourceReleaseGet = "resource.release.get"
	ToolProviderCall = "provider.call"
	ToolProviderSchema = "provider.schema"
	ToolProviderExecute = "provider.execute"
	ToolResourceGet = "resource.get"
	ToolResourceRenew = "resource.renew"
	ToolResourceRenewBatch = "resource.renew.batch"
	ToolResourceRelease = "resource.release"
)

// RegisteredToolIDs derives the public tool list from the manifest so discovery
// has one catalog source. The contract test verifies every manifest ID is routed
// by Handler.Call and that no duplicate IDs are published.
func RegisteredToolIDs() []string {
	var manifest struct {
			Tools []struct {
			ID string `json:"id"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(Manifest(), &manifest); err != nil {
		return nil
	}
	ids := make([]string, 0, len(manifest.Tools))
	for _, tool := range manifest.Tools {
		ids = append(ids, tool.ID)
	}
	return ids
}
