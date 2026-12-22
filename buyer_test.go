package buyer

import "testing"

func TestPublicSDKTypesAreAvailable(t *testing.T) {
	var request Request
	request.Category = "compute.virtual-machine"
	var release ReleaseRequest
	release.ResourceID = "resource-1"
	if request.Category == "" || release.ResourceID == "" { t.Fatal("public SDK aliases are unavailable") }
}
