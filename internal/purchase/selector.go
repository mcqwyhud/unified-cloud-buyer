package purchase

import (
	"fmt"
	"strings"
)

func SelectOffer(req Request, offers []Offer) (Offer, error) {
	if err := req.Validate(); err != nil {
		return Offer{}, err
	}

	candidates := make([]Offer, 0, len(offers))
	allowed := make(map[string]struct{}, len(req.Constraints.Providers))
	excluded := make(map[string]struct{}, len(req.Constraints.ExcludedProviders))
	for _, id := range req.Constraints.Providers { allowed[id] = struct{}{} }
	for _, id := range req.Constraints.ExcludedProviders { excluded[id] = struct{}{} }

	for _, offer := range offers {
		if offer.ID == "" || offer.ProviderID == "" || offer.ProductID == "" || !offer.Available { continue }
		if len(allowed) > 0 {
			if _, ok := allowed[offer.ProviderID]; !ok { continue }
		}
		if _, ok := excluded[offer.ProviderID]; ok { continue }
		if req.Constraints.MaxPrice != nil && !withinPriceLimit(offer.Price, *req.Constraints.MaxPrice) { continue }
		candidates = append(candidates, offer)
	}
	if len(candidates) == 0 { return Offer{}, ErrNoEligibleOffers }

	strategy := req.Selection.Strategy
	if strategy == "" { strategy = StrategyBestMatch }
	if strategy == StrategyBestMatch { return candidates[0], nil }
	return lowestPrice(candidates)
}

func withinPriceLimit(price *Price, limit PriceLimit) bool {
	if price == nil || !validComparablePrice(*price) || !samePriceBasis(*price, limit) { return false }
	cmp, err := compareDecimal(price.Amount, limit.Amount)
	return err == nil && cmp <= 0
}

func lowestPrice(offers []Offer) (Offer, error) {
	var selected Offer
	var basis Price
	for i, offer := range offers {
		// Never silently discard an eligible but unpriced offer: doing so could
		// select a more expensive offer and falsely claim it is the cheapest.
		if offer.Price == nil || !validComparablePrice(*offer.Price) {
			return Offer{}, ErrUncomparablePrice
		}
		if i == 0 {
			selected = offer
			basis = *offer.Price
			continue
		}
		if !samePriceBasis(*offer.Price, PriceLimit{Currency: basis.Currency, Period: basis.Period}) {
			return Offer{}, ErrUncomparablePrice
		}
		cmp, err := compareDecimal(offer.Price.Amount, selected.Price.Amount)
		if err != nil { return Offer{}, ErrUncomparablePrice }
		if cmp < 0 { selected = offer }
	}
	if len(offers) == 0 { return Offer{}, ErrNoEligibleOffers }
	return selected, nil
}

func validComparablePrice(p Price) bool {
	return validDecimal(p.Amount) && len(p.Currency) == 3 && p.Currency == strings.ToUpper(p.Currency) && strings.TrimSpace(p.Period) != ""
}

func samePriceBasis(a Price, b PriceLimit) bool {
	return a.Currency == b.Currency && a.Period == b.Period
}

// compareDecimal compares non-negative decimal strings without floating-point conversion.
func compareDecimal(a, b string) (int, error) {
	if !validDecimal(a) || !validDecimal(b) { return 0, fmt.Errorf("invalid decimal") }
	ai, af := splitDecimal(a)
	bi, bf := splitDecimal(b)
	ai, bi = strings.TrimLeft(ai, "0"), strings.TrimLeft(bi, "0")
	if ai == "" { ai = "0" }
	if bi == "" { bi = "0" }
	if len(ai) < len(bi) { return -1, nil }
	if len(ai) > len(bi) { return 1, nil }
	if ai < bi { return -1, nil }
	if ai > bi { return 1, nil }
	width := len(af)
	if len(bf) > width { width = len(bf) }
	af += strings.Repeat("0", width-len(af))
	bf += strings.Repeat("0", width-len(bf))
	if af < bf { return -1, nil }
	if af > bf { return 1, nil }
	return 0, nil
}

func splitDecimal(value string) (string, string) {
	parts := strings.SplitN(value, ".", 2)
	if len(parts) == 1 { return parts[0], "" }
	return parts[0], parts[1]
}
