package providerhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/mcqwyhud/unified-service-tool/internal/purchase"
	"github.com/mcqwyhud/unified-service-tool/internal/providerruntime"
)

// SupportsRelease reports whether this provider declares a destructive release operation.
func (p *Provider) SupportsRelease() bool {
	operation, ok := p.config.Operations["release"]
	return ok && operation.Effect == "destructive"
}

// Release implements the optional destructive resource lifecycle operation.
// A successful 204 response is a complete confirmation and has no JSON body.
func (p *Provider) Release(ctx context.Context, request purchase.ReleaseRequest, resource purchase.Resource) (purchase.Release, error) {
	operation, ok := p.config.Operations["release"]
	if !ok || operation.Effect != "destructive" {
		return purchase.Release{}, fmt.Errorf("%w: provider does not support resource release", purchase.ErrProviderRejected)
	}
	source := map[string]any{"request":request, "resource":resource}
	var payload any
	var err error
	if operation.BodyFile != "" || len(operation.RequestMapping) > 0 || len(operation.OptionalRequestMapping) > 0 {
		payload, err = requestPayloadWithConfig(p.config, operation, source)
		if err != nil { return purchase.Release{}, err }
	}
	query, err := queryParameters(operation, source); if err != nil { return purchase.Release{}, err }
	pathValues, err := pathParameters(operation, source); if err != nil { return purchase.Release{}, err }
	headers, err := headerParameters(operation, source); if err != nil { return purchase.Release{}, err }
	response, err := p.runtime.DoWithOptions(ctx, p.config, "release", payload, providerruntime.RequestOptions{Query:query, Path:pathValues, Headers:headers})
	if err != nil {
		if errors.Is(err, providerruntime.ErrDefinitiveRejection) { return purchase.Release{}, fmt.Errorf("%w: %v", purchase.ErrProviderRejected, err) }
		return purchase.Release{}, err
	}
	result := purchase.Release{ID:request.IdempotencyKey, ProviderID:p.ID(), ResourceID:resource.ID, Status:purchase.OrderFulfilled}
	if len(bytes.TrimSpace(response.Body)) == 0 { return result, nil }
	body, err := normalizeResponse(operation, response.Body, false)
	if err != nil { return purchase.Release{}, fmt.Errorf("%w: map release response: %v", providerruntime.ErrResultUnknown, err) }
	if err := json.Unmarshal(body, &result); err != nil { return purchase.Release{}, fmt.Errorf("%w: decode release response: %v", providerruntime.ErrResultUnknown, err) }
	if result.ProviderID == "" { result.ProviderID = p.ID() }
	if result.ResourceID == "" { result.ResourceID = resource.ID }
	if result.ID == "" { result.ID = request.IdempotencyKey }
	if result.Status == "" { result.Status = purchase.OrderFulfilled }
	return result, nil
}
