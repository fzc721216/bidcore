// Command basic demonstrates a mixed open + deal auction with bidcore.
package main

import (
	"fmt"

	"github.com/fzc721216/bidcore/pkg/auction"
	"github.com/fzc721216/bidcore/pkg/floor"
	"github.com/fzc721216/bidcore/pkg/strategy"
	"github.com/fzc721216/bidcore/pkg/types"
)

func main() {
	engine := auction.New(
		auction.WithStrategy(strategy.SecondPrice{MinIncrement: 1000}),
		auction.WithFloorProvider(floor.Static{Price: 500_000, Type: types.FloorTypeHard}),
	)

	req := &types.AuctionRequest{
		ID: "auction-123",
		Bids: []types.Bid{
			{ID: "bid-1", BidderID: "dsp-a", Price: 2_500_000},
			{ID: "bid-2", BidderID: "dsp-b", Price: 3_000_000},
			{ID: "bid-3", BidderID: "dsp-c", Price: 1_800_000, DealID: "deal-1"},
		},
		Deals: []types.Deal{
			{ID: "deal-1", Type: types.DealTypePreferredDeal, FixedPrice: 1_500_000, AllowedBuyers: []string{"dsp-c"}},
		},
		Floor: types.Floor{Price: 500_000, Type: types.FloorTypeHard},
	}

	result, err := engine.Run(req)
	if err != nil {
		panic(err)
	}
	if !result.Filled {
		fmt.Println("no fill")
		return
	}

	fmt.Printf("Winner:   %s (deal=%q)\n", result.Winner.Bid.BidderID, result.Winner.DealID)
	fmt.Printf("Clearing: $%.2f\n", float64(result.SettlementPrice)/1_000_000)
	fmt.Printf("Losers:   %d\n", len(result.Losers))
}
