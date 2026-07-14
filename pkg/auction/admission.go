package auction

import (
	"github.com/fzc721216/bidcore/internal/pool"
	"github.com/fzc721216/bidcore/pkg/deal"
	"github.com/fzc721216/bidcore/pkg/types"
)

// AdmitFunc is a pluggable admission filter. It returns admit=true to keep the
// bid, or false with a reason to reject it.
type AdmitFunc func(bid *types.Bid, req *types.AuctionRequest) (admit bool, reason types.LossReason)

// admit validates bids and rejects those that fail field, currency, or deal
// eligibility checks. The returned *[]types.Bid is borrowed from the pool and
// MUST be returned via pool.PutBids after the caller is done with it.
func (e *Engine) admit(req *types.AuctionRequest) (*[]types.Bid, []types.LossRecord) {
	admitted := pool.GetBids()
	var losses []types.LossRecord
	for i := range req.Bids {
		b := req.Bids[i]
		if reason, ok := e.validateBid(&b, req); !ok {
			losses = append(losses, types.LossRecord{Bid: b, Reason: reason})
			continue
		}
		*admitted = append(*admitted, b)
	}
	return admitted, losses
}

func (e *Engine) validateBid(b *types.Bid, req *types.AuctionRequest) (types.LossReason, bool) {
	if b.Price <= 0 {
		return types.LossReasonInvalidBid, false
	}
	if req.Floor.Currency != "" && b.Currency != "" && b.Currency != req.Floor.Currency {
		return types.LossReasonInvalidBid, false
	}
	if b.DealID != "" {
		d := findDeal(req.Deals, b.DealID)
		if d == nil {
			return types.LossReasonDealNotEligible, false
		}
		if ok, reason := deal.Eligible(b, d); !ok {
			return reason, false
		}
	}
	for _, f := range e.admitFilters {
		if ok, reason := f(b, req); !ok {
			return reason, false
		}
	}
	return types.LossReasonNone, true
}

func findDeal(deals []types.Deal, id string) *types.Deal {
	for i := range deals {
		if deals[i].ID == id {
			return &deals[i]
		}
	}
	return nil
}
