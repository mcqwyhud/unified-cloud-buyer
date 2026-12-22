package purchase

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

var (
	ErrDuplicateProvider = errors.New("duplicate provider id")
	ErrIdempotencyConflict = errors.New("idempotency key reused with a different request")
)

type Result struct {
	PurchaseID    string `json:"purchase_id"`
	SelectedOffer Offer  `json:"selected_offer"`
	Order         Order  `json:"order"`
}

type cachedPurchase struct {
	request Request
	result  Result
	err     error
}

// Service is the shared application service behind CLI and future tool adapters.
// The in-memory idempotency cache is process-local; durable cross-process protection
// will be provided by the persistence layer.
type Service struct {
	providers []Provider
	mu        sync.Mutex
	completed map[string]cachedPurchase
}

func NewService(providers ...Provider) (*Service, error) {
	seen := make(map[string]struct{}, len(providers))
	for _, provider := range providers {
		if provider == nil || strings.TrimSpace(provider.ID()) == "" {
			return nil, errors.New("provider and provider id are required")
		}
		if _, exists := seen[provider.ID()]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateProvider, provider.ID())
		}
		seen[provider.ID()] = struct{}{}
	}
	return &Service{providers: append([]Provider(nil), providers...), completed: make(map[string]cachedPurchase)}, nil
}

func (s *Service) Purchase(ctx context.Context, req Request) (Result, error) {
	if err := req.Validate(); err != nil {
		return Result{}, err
	}
	// Serialize the process-local purchase critical section. This prevents two
	// concurrent calls with the same key from submitting twice in this process.
	s.mu.Lock()
	defer s.mu.Unlock()

	if previous, ok := s.completed[req.IdempotencyKey]; ok {
		if !reflect.DeepEqual(previous.request, req) {
			return Result{}, ErrIdempotencyConflict
		}
		return previous.result, previous.err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	allowed := make(map[string]struct{}, len(req.Constraints.Providers))
	excluded := make(map[string]struct{}, len(req.Constraints.ExcludedProviders))
	for _, id := range req.Constraints.Providers {
		allowed[id] = struct{}{}
	}
	for _, id := range req.Constraints.ExcludedProviders {
		excluded[id] = struct{}{}
	}

	var offers []Offer
	var discoveryErrors []error
	eligibleProviders := make(map[string]Provider)
	for _, provider := range s.providers {
		id := provider.ID()
		if len(allowed) > 0 {
			if _, ok := allowed[id]; !ok {
				continue
			}
		}
		if _, ok := excluded[id]; ok {
			continue
		}
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		found, err := provider.Discover(ctx, req)
		if err != nil {
			discoveryErrors = append(discoveryErrors, fmt.Errorf("discover provider %s: %w", id, err))
			continue
		}
		eligibleProviders[id] = provider
		offers = append(offers, found...)
	}
	if len(offers) == 0 && len(discoveryErrors) > 0 {
		return Result{}, errors.Join(discoveryErrors...)
	}

	selected, err := SelectOffer(req, offers)
	if err != nil {
		if len(discoveryErrors) > 0 {
			return Result{}, errors.Join(append(discoveryErrors, err)...)
		}
		return Result{}, err
	}
	provider, ok := eligibleProviders[selected.ProviderID]
	if !ok {
		return Result{}, fmt.Errorf("selected offer references undiscovered provider %q", selected.ProviderID)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	order, err := provider.Purchase(ctx, req, selected)
	if err != nil {
		wrapped := fmt.Errorf("purchase with provider %s: %w", provider.ID(), err)
		// A provider error may happen after its API accepted the order. Cache the
		// outcome for this key so the caller cannot accidentally submit it twice.
		s.completed[req.IdempotencyKey] = cachedPurchase{request: req, err: wrapped}
		return Result{}, wrapped
	}
	if order.ProviderID == "" {
		order.ProviderID = provider.ID()
	}
	result := Result{PurchaseID: req.IdempotencyKey, SelectedOffer: selected, Order: order}
	// Cache every returned order, including result_unknown: never submit it again
	// merely because the provider has not yet confirmed the outcome.
	s.completed[req.IdempotencyKey] = cachedPurchase{request: req, result: result}
	return result, nil
}
