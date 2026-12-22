package purchase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type ReleaseResult struct {
	ReleaseID string `json:"release_id"`
	Release Release `json:"release"`
}
type ReleaseStatus struct {
	IdempotencyKey string `json:"idempotency_key"`
	Status string `json:"status"`
	Result *ReleaseResult `json:"result,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

type releaseCapability interface { SupportsRelease() bool }

// Release is explicit and irreversible. It verifies the exact resource identity
// before the destructive operation and never replays an uncertain write.
func (s *Service) Release(ctx context.Context, req ReleaseRequest) (ReleaseResult, error) {
	if err := req.Validate(); err != nil { return ReleaseResult{}, err }
	var lifecycle ResourceLifecycleProvider
	var releaser ResourceReleaser
	for _, candidate := range s.providers {
		if candidate.ID() != req.ProviderID { continue }
		var ok bool
		lifecycle, ok = candidate.(ResourceLifecycleProvider)
		if !ok { return ReleaseResult{}, fmt.Errorf("provider %q does not support resource queries required for safe release", req.ProviderID) }
		releaser, ok = candidate.(ResourceReleaser)
		if !ok { return ReleaseResult{}, fmt.Errorf("provider %q does not support resource release", req.ProviderID) }
		if capability, declared := candidate.(releaseCapability); declared && !capability.SupportsRelease() {
			return ReleaseResult{}, fmt.Errorf("provider %q does not support resource release", req.ProviderID)
		}
		break
	}
	if lifecycle == nil || releaser == nil { return ReleaseResult{}, fmt.Errorf("provider %q is not configured", req.ProviderID) }

	encoded, err := json.Marshal(req); if err != nil { return ReleaseResult{}, err }
	sum := sha256.Sum256(encoded)
	storeKey := "release:" + req.IdempotencyKey
	record, claimed, err := s.store.Claim(ctx, storeKey, hex.EncodeToString(sum[:]))
	if err != nil { return ReleaseResult{}, err }
	if !claimed {
		switch record.Status {
		case "reserved", "submitting": return ReleaseResult{}, ErrPurchaseInProgress
		default:
			if len(record.ResultJSON) > 0 { var result ReleaseResult; if err := json.Unmarshal(record.ResultJSON, &result); err != nil { return ReleaseResult{}, err }; return result, nil }
			if record.Status == "result_unknown" { return ReleaseResult{}, fmt.Errorf("%w: %s", ErrPurchaseOutcomeUnknown, record.ErrorMessage) }
			if record.ErrorMessage != "" { return ReleaseResult{}, errors.New(record.ErrorMessage) }
			return ReleaseResult{}, ErrPurchaseInProgress
		}
	}
	releaseReservation := true
	defer func(){ if releaseReservation { _ = s.store.Release(context.Background(), storeKey, record.OwnerToken) } }()

	resource, err := lifecycle.GetResource(ctx, req.ResourceID)
	if err != nil { return ReleaseResult{}, fmt.Errorf("get resource before release: %w", err) }
	if resource.ID != req.ResourceID || (resource.ProviderID != "" && resource.ProviderID != req.ProviderID) {
		return ReleaseResult{}, errors.New("provider returned a mismatched resource identity")
	}
	switch strings.ToLower(resource.Status) {
	case "deleted", "terminated", "released", "cancelled":
		return ReleaseResult{}, errors.New("resource is already inactive")
	case "":
		return ReleaseResult{}, errors.New("provider resource status is required before destructive release")
	}
	if err := ctx.Err(); err != nil { return ReleaseResult{}, err }
	if err := s.store.MarkSubmitting(ctx, storeKey, record.OwnerToken); err != nil { return ReleaseResult{}, err }
	releaseReservation = false

	result, err := releaser.Release(ctx, req, resource)
	if err != nil {
		if errors.Is(err, ErrProviderRejected) {
			wrapped := fmt.Errorf("provider %s rejected release: %w", req.ProviderID, err)
			_ = s.store.Complete(context.Background(), storeKey, record.OwnerToken, "rejected", nil, wrapped.Error())
			return ReleaseResult{}, wrapped
		}
		wrapped := fmt.Errorf("%w: provider %s release: %w", ErrPurchaseOutcomeUnknown, req.ProviderID, err)
		_ = s.store.Complete(context.Background(), storeKey, record.OwnerToken, "result_unknown", nil, wrapped.Error())
		return ReleaseResult{}, wrapped
	}
	if (result.ProviderID != "" && result.ProviderID != req.ProviderID) || (result.ResourceID != "" && result.ResourceID != req.ResourceID) {
		message := "provider returned a release for a different provider or resource"
		_ = s.store.Complete(context.Background(), storeKey, record.OwnerToken, "result_unknown", nil, message)
		return ReleaseResult{}, fmt.Errorf("%w: %s", ErrPurchaseOutcomeUnknown, message)
	}
	if result.ProviderID == "" { result.ProviderID = req.ProviderID }
	if result.ResourceID == "" { result.ResourceID = req.ResourceID }
	if result.ID == "" { result.ID = req.IdempotencyKey }
	if result.Status == "" { result.Status = OrderResultUnknown }
	status := string(result.Status)
	switch status { case "accepted", "provisioning", "fulfilled", "rejected", "result_unknown": default: status = "result_unknown" }
	if status == "result_unknown" {
		_ = s.store.Complete(context.Background(), storeKey, record.OwnerToken, status, nil, "provider did not confirm the release result")
		return ReleaseResult{}, fmt.Errorf("%w: provider did not confirm the release result", ErrPurchaseOutcomeUnknown)
	}
	output := ReleaseResult{ReleaseID:req.IdempotencyKey, Release:result}
	payload, err := json.Marshal(output)
	if err != nil { _ = s.store.Complete(context.Background(), storeKey, record.OwnerToken, "result_unknown", nil, "unable to persist release result"); return ReleaseResult{}, fmt.Errorf("%w: unable to persist release result", ErrPurchaseOutcomeUnknown) }
	if err := s.store.Complete(context.Background(), storeKey, record.OwnerToken, status, payload, ""); err != nil { return ReleaseResult{}, fmt.Errorf("%w: persist release result: %v", ErrPurchaseOutcomeUnknown, err) }
	return output, nil
}

func (s *Service) GetRelease(ctx context.Context, key string) (ReleaseStatus, error) {
	if strings.TrimSpace(key) == "" { return ReleaseStatus{}, errors.New("idempotency_key is required") }
	record, err := s.store.Get(ctx, "release:"+key); if err != nil { return ReleaseStatus{}, err }
	status := ReleaseStatus{IdempotencyKey:key, Status:record.Status, ErrorMessage:record.ErrorMessage}
	if len(record.ResultJSON) > 0 { var result ReleaseResult; if err := json.Unmarshal(record.ResultJSON, &result); err != nil { return ReleaseStatus{}, err }; status.Result = &result }
	return status, nil
}
