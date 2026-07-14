package strategy

import "github.com/fuzicheng/bidcore/pkg/types"

// FirstPrice clears at the winner's own bid. The highest bidder wins and pays
// what they bid (raised to the floor when their bid is below it — such bids
// should already be filtered upstream for hard floors).
type FirstPrice struct{}

func (FirstPrice) Name() string { return "first-price" }

func (FirstPrice) Run(bids []types.Bid, floor int64) (int, int64, error) {
	return 0, max(bids[0].Price, floor), nil
}
