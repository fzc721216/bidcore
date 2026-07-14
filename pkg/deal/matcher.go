package deal

import (
	"slices"

	"github.com/fuzicheng/bidcore/pkg/types"
)

// Eligible reports whether a bid is allowed to transact on the given deal.
// A bid is eligible when the deal permits its buyer (empty AllowedBuyers means
// all buyers are allowed) and, for fixed-price deals, its price is sufficient.
func Eligible(bid *types.Bid, deal *types.Deal) (bool, types.LossReason) {
	if !buyerAllowed(bid.BidderID, deal.AllowedBuyers) {
		return false, types.LossReasonDealNotEligible
	}
	switch deal.Type {
	case types.DealTypePreferredDeal, types.DealTypeProgrammaticGuaranteed:
		if bid.Price < deal.FixedPrice {
			return false, types.LossReasonBelowFloor
		}
	}
	return true, types.LossReasonNone
}

func buyerAllowed(buyer string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	return slices.Contains(allowed, buyer)
}
