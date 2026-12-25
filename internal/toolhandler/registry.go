package toolhandler

// Stable tool identifiers shared by dispatch, discovery and contract tests.
const (
	ToolPurchase = "purchase"
	ToolPurchaseGet = "purchase.get"
	ToolResourceRenewGet = "resource.renew.get"
	ToolResourceReleaseGet = "resource.release.get"
	ToolProviderCall = "provider.call"
	ToolProviderExecute = "provider.execute"
	ToolResourceGet = "resource.get"
	ToolResourceRenew = "resource.renew"
	ToolResourceRenewBatch = "resource.renew.batch"
	ToolResourceRelease = "resource.release"
)

// RegisteredToolIDs returns a copy-safe ordered list of the stable tool IDs.
// Keep dispatch cases tied to these constants; contract tests verify each is handled.
func RegisteredToolIDs() []string {
	return []string{
		ToolPurchase,
		ToolPurchaseGet,
		ToolResourceRenewGet,
		ToolResourceReleaseGet,
		ToolProviderCall,
		ToolProviderExecute,
		ToolResourceGet,
		ToolResourceRenew,
		ToolResourceRenewBatch,
		ToolResourceRelease,
	}
}
