package auction

import "github.com/fuzicheng/bidcore/pkg/types"

// group is a set of bids competing under the same trading agreement.
type group struct {
	id       string
	dealType types.DealType
	deal     *types.Deal // nil for the open group
	bids     []types.Bid
}

// group partitions admitted bids by their deal. Bids without a deal go to the
// open group. Bids referencing a missing deal are recorded as ineligible losses.
func (e *Engine) group(admitted []types.Bid, req *types.AuctionRequest, losses *[]types.LossRecord) []group {
	byID := make(map[string]*group)
	order := make([]string, 0, 4)
	for i := range admitted {
		b := admitted[i]
		gid := types.OpenGroupID
		dtype := types.DealTypeOpenAuction
		var d *types.Deal
		if b.DealID != "" {
			d = findDeal(req.Deals, b.DealID)
			if d == nil {
				*losses = append(*losses, types.LossRecord{Bid: b, Reason: types.LossReasonDealNotEligible})
				continue
			}
			gid = b.DealID
			dtype = d.Type
		}
		g, ok := byID[gid]
		if !ok {
			g = &group{id: gid, dealType: dtype, deal: d}
			byID[gid] = g
			order = append(order, gid)
		}
		g.bids = append(g.bids, b)
	}
	groups := make([]group, 0, len(order))
	for _, id := range order {
		groups = append(groups, *byID[id])
	}
	return groups
}
