package strategy

import "github.com/fzc721216/bidcore/pkg/types"

// SecondPrice implements a Vickrey (second-price) auction. The highest bidder
// wins and pays max(second highest bid + MinIncrement, floor). The clearing
// price is capped at the winner's own bid.
type SecondPrice struct {
	MinIncrement int64 // typically 1000 (= $0.001 at USD micros)
}

func (s SecondPrice) Name() string { return "second-price" }

func (s SecondPrice) Run(bids []types.Bid, floor int64) (int, int64, error) {
	var secondPrice int64
	if len(bids) > 1 {
		secondPrice = bids[1].Price + s.MinIncrement
	} else {
		secondPrice = floor
	}
	clearing := min(max(secondPrice, floor), bids[0].Price)
	return 0, clearing, nil
}
