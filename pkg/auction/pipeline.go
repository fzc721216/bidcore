package auction

import (
	"sort"
	"time"

	"github.com/fzc721216/bidcore/internal/pool"
	"github.com/fzc721216/bidcore/pkg/types"
)

// groupOutcome is the internal result of a single group's auction phase.
type groupOutcome struct {
	result    types.GroupResult
	winner    types.Bid
	floorPri  int64
	floorHard bool
	hasWinner bool
}

func (e *Engine) pipeline(req *types.AuctionRequest) (*types.AuctionResult, error) {
	start := time.Now()
	e.observer.OnAuctionStart(req)

	result := &types.AuctionResult{RequestID: req.ID}

	// Stage 1: Admission.
	admitted, losses := e.admit(req)
	result.Losers = losses
	e.observer.OnAdmissionComplete(req, len(*admitted), len(losses))
	if len(*admitted) == 0 {
		pool.PutBids(admitted)
		e.observer.OnAuctionComplete(result, time.Since(start))
		return result, nil
	}

	// Stage 2: Grouping.
	groups := e.group(*admitted, req, &result.Losers)
	pool.PutBids(admitted)

	// Stage 3: Per-group auction.
	outcomes := make([]groupOutcome, 0, len(groups))
	for i := range groups {
		out, groupLosses := e.runGroup(&groups[i], req)
		result.Losers = append(result.Losers, groupLosses...)
		if out.hasWinner {
			outcomes = append(outcomes, out)
			result.GroupResults = append(result.GroupResults, out.result)
			e.observer.OnGroupAuctionComplete(out.result.GroupID, out.result)
		}
	}
	if len(outcomes) == 0 {
		e.observer.OnAuctionComplete(result, time.Since(start))
		return result, nil
	}

	// Stage 4: Cross-group selection.
	winner := e.selectWinner(outcomes)

	// Stage 5: Settlement.
	final := settle(winner.winner.Price, winner.result.ClearingPrice, winner.floorPri, winner.floorHard)
	result.Winner = &types.WinRecord{
		Bid:           winner.winner,
		ClearingPrice: final,
		DealID:        winner.winner.DealID,
		Reason:        winner.result.GroupID,
	}
	result.Filled = true
	result.SettlementPrice = final

	for i := range outcomes {
		if outcomes[i].result.GroupID != winner.result.GroupID {
			result.Losers = append(result.Losers, types.LossRecord{
				Bid:    outcomes[i].winner,
				Reason: types.LossReasonDealPriorityLower,
			})
		}
	}

	e.observer.OnAuctionComplete(result, time.Since(start))
	return result, nil
}

// runGroup sorts, floor-filters, and runs the strategy for a single group.
func (e *Engine) runGroup(g *group, req *types.AuctionRequest) (groupOutcome, []types.LossRecord) {
	var losses []types.LossRecord
	floorPrice, floorType := e.effectiveFloor(req.Context, g.deal, req.Floor)
	hard := floorType == types.FloorTypeHard

	sort.Slice(g.bids, func(i, j int) bool { return g.bids[i].Price > g.bids[j].Price })

	// Fixed-price deals settle at their negotiated price; no competitive auction.
	if g.deal != nil && (g.deal.Type == types.DealTypePreferredDeal || g.deal.Type == types.DealTypeProgrammaticGuaranteed) {
		winner := g.bids[0]
		for _, b := range g.bids[1:] {
			losses = append(losses, types.LossRecord{Bid: b, Reason: types.LossReasonOutbid})
		}
		return groupOutcome{
			result: types.GroupResult{
				GroupID: g.id, DealType: g.dealType,
				WinningBid: &winner, ClearingPrice: g.deal.FixedPrice, Participants: len(g.bids),
			},
			winner: winner, floorPri: g.deal.FixedPrice, floorHard: false, hasWinner: true,
		}, losses
	}

	activeBuf := pool.GetBids()
	for _, b := range g.bids {
		if hard && b.Price < floorPrice {
			losses = append(losses, types.LossRecord{Bid: b, Reason: types.LossReasonBelowFloor})
			continue
		}
		*activeBuf = append(*activeBuf, b)
	}
	if len(*activeBuf) == 0 {
		pool.PutBids(activeBuf)
		return groupOutcome{}, losses
	}

	strat := e.defaultStrategy
	if s, ok := e.dealStrategies[g.dealType]; ok {
		strat = s
	}
	active := *activeBuf
	idx, clearing, err := strat.Run(active, floorPrice)
	if err != nil {
		pool.PutBids(activeBuf)
		e.observer.OnError("strategy", err)
		return groupOutcome{}, losses
	}
	winner := active[idx]
	for i := range active {
		if i != idx {
			losses = append(losses, types.LossRecord{Bid: active[i], Reason: types.LossReasonOutbid})
		}
	}
	pool.PutBids(activeBuf)
	return groupOutcome{
		result: types.GroupResult{
			GroupID: g.id, DealType: g.dealType,
			WinningBid: &winner, ClearingPrice: clearing, Participants: len(active),
		},
		winner: winner, floorPri: floorPrice, floorHard: hard, hasWinner: true,
	}, losses
}

// effectiveFloor resolves the floor for a group as the max of base floor,
// provider floor, and any deal-specific floor. A provider error falls back to
// the base floor.
func (e *Engine) effectiveFloor(ctx types.AuctionContext, d *types.Deal, base types.Floor) (int64, types.FloorType) {
	price := base.Price
	ftype := base.Type
	if p, t, err := e.floorProvider.Floor(ctx, d); err == nil {
		if p > price {
			price = p
			ftype = t
		}
	} else {
		e.observer.OnError("floor", err)
	}
	if d != nil && d.FloorPrice > price {
		price = d.FloorPrice
		ftype = types.FloorTypeHard
	}
	return price, ftype
}
