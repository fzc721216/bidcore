package auction

import (
	"sync"
	"testing"

	"github.com/fzc721216/bidcore/pkg/floor"
	"github.com/fzc721216/bidcore/pkg/strategy"
	"github.com/fzc721216/bidcore/pkg/types"
)

func TestEngine_BasicSecondPrice(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t1",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 3_000_000},
			{ID: "b2", BidderID: "dsp-b", Price: 5_000_000},
			{ID: "b3", BidderID: "dsp-c", Price: 2_000_000},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Filled {
		t.Fatal("expected fill")
	}
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("expected b2 to win, got %s", r.Winner.Bid.ID)
	}
	// second price = 3_000_000 + 1000 = 3_001_000
	if r.SettlementPrice != 3_001_000 {
		t.Fatalf("expected clearing 3001000, got %d", r.SettlementPrice)
	}
}

func TestEngine_FirstPrice(t *testing.T) {
	e := New(WithStrategy(strategy.FirstPrice{}))
	req := &types.AuctionRequest{
		ID: "t2",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 4_000_000},
			{ID: "b2", BidderID: "dsp-b", Price: 7_000_000},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("expected b2, got %s", r.Winner.Bid.ID)
	}
	if r.SettlementPrice != 7_000_000 {
		t.Fatalf("expected clearing 7000000, got %d", r.SettlementPrice)
	}
}

func TestEngine_FloorFilters(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t3",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 500_000},
			{ID: "b2", BidderID: "dsp-b", Price: 3_000_000},
		},
		Floor: types.Floor{Price: 1_000_000, Type: types.FloorTypeHard},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Filled {
		t.Fatal("expected fill")
	}
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("expected b2, got %s", r.Winner.Bid.ID)
	}
	// single bid above floor; second-price clears at floor
	if r.SettlementPrice != 1_000_000 {
		t.Fatalf("expected clearing at floor 1000000, got %d", r.SettlementPrice)
	}
	// b1 should be lost with below_floor
	found := false
	for _, l := range r.Losers {
		if l.Bid.ID == "b1" && l.Reason == types.LossReasonBelowFloor {
			found = true
		}
	}
	if !found {
		t.Error("expected b1 to be lost with below_floor")
	}
}

func TestEngine_NoFill(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t4",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 500_000},
		},
		Floor: types.Floor{Price: 1_000_000, Type: types.FloorTypeHard},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Filled {
		t.Fatal("expected no fill")
	}
}

func TestEngine_InvalidBids(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t5",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 0},
			{ID: "b2", BidderID: "dsp-b", Price: -100},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Filled {
		t.Fatal("no valid bids; expected no fill")
	}
	if len(r.Losers) != 2 {
		t.Fatalf("expected 2 losses, got %d", len(r.Losers))
	}
}

func TestEngine_DealPreferred(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t6",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 4_000_000},
			{ID: "b2", BidderID: "dsp-b", Price: 3_000_000, DealID: "deal-1"},
		},
		Deals: []types.Deal{
			{ID: "deal-1", Type: types.DealTypePreferredDeal, FixedPrice: 2_500_000, AllowedBuyers: []string{"dsp-b"}},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Filled {
		t.Fatal("expected fill")
	}
	// Preferred beats open by priority
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("expected preferred deal winner b2, got %s", r.Winner.Bid.ID)
	}
	if r.SettlementPrice != 2_500_000 {
		t.Fatalf("expected fixed price 2500000, got %d", r.SettlementPrice)
	}
}

func TestEngine_DealPG(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t7",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 10_000_000},
			{ID: "b2", BidderID: "dsp-b", Price: 5_000_000, DealID: "pg1"},
		},
		Deals: []types.Deal{
			{ID: "pg1", Type: types.DealTypeProgrammaticGuaranteed, FixedPrice: 5_000_000},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("PG must always win, got %s", r.Winner.Bid.ID)
	}
}

func TestEngine_DealIneligible(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "t8",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-x", Price: 5_000_000, DealID: "deal-1"},
			{ID: "b2", BidderID: "dsp-a", Price: 3_000_000},
		},
		Deals: []types.Deal{
			{ID: "deal-1", Type: types.DealTypePrivateAuction, AllowedBuyers: []string{"dsp-a"}},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Filled {
		t.Fatal("expected fill from open auction")
	}
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("expected b2 (only eligible open bid), got %s", r.Winner.Bid.ID)
	}
}

func TestEngine_OrphanDeal(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID:   "t9",
		Bids: []types.Bid{{ID: "b1", BidderID: "dsp-a", Price: 5_000_000, DealID: "nonexistent"}},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Filled {
		t.Fatal("orphan deal bid should not fill")
	}
}

func TestEngine_DynamicFloor(t *testing.T) {
	e := New(WithFloorProvider(floor.Dynamic{
		Fn: func(ctx types.AuctionContext, _ *types.Deal) (int64, error) {
			if ctx.Geo == "US" {
				return 4_000_000, nil
			}
			return 1_000_000, nil
		},
		Fallback: 500_000,
	}))
	req := &types.AuctionRequest{
		ID: "t10",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 3_000_000},
			{ID: "b2", BidderID: "dsp-b", Price: 5_000_000},
		},
		Floor:   types.Floor{Price: 1_000_000, Type: types.FloorTypeHard},
		Context: types.AuctionContext{Geo: "US"},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Filled {
		t.Fatal("expected fill")
	}
	// dynamic floor 4M > base 1M, so b1 (3M) is filtered. single winner b2 clears at 4M.
	if r.Winner.Bid.ID != "b2" {
		t.Fatalf("expected b2, got %s", r.Winner.Bid.ID)
	}
	if r.SettlementPrice != 4_000_000 {
		t.Fatalf("expected clearing 4000000, got %d", r.SettlementPrice)
	}
}

func TestEngine_PrivateVsOpenByPrice(t *testing.T) {
	e := New(WithPrivateBeatsOpen(false))
	req := &types.AuctionRequest{
		ID: "t11",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "dsp-a", Price: 8_000_000},
			{ID: "b2", BidderID: "dsp-b", Price: 3_000_000, DealID: "priv1"},
		},
		Deals: []types.Deal{
			{ID: "priv1", Type: types.DealTypePrivateAuction},
		},
	}
	r, err := e.Run(req)
	if err != nil {
		t.Fatal(err)
	}
	// With privateBeatsOpen=false, open's higher clearing wins
	if r.Winner.Bid.ID != "b1" {
		t.Fatalf("expected open winner b1, got %s", r.Winner.Bid.ID)
	}
}

func TestEngine_ConcurrentSafety(t *testing.T) {
	e := New()
	req := &types.AuctionRequest{
		ID: "conc",
		Bids: []types.Bid{
			{ID: "b1", BidderID: "a", Price: 2_000_000},
			{ID: "b2", BidderID: "b", Price: 4_000_000},
		},
	}
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := e.Run(req)
			if err != nil {
				t.Error(err)
			}
			if !r.Filled {
				t.Error("expected fill")
			}
		}()
	}
	wg.Wait()
}

func BenchmarkEngine_10Bids(b *testing.B) {
	e := New()
	bids := make([]types.Bid, 10)
	for i := range bids {
		bids[i] = types.Bid{ID: string(rune('A' + i)), BidderID: "dsp", Price: int64((i + 1) * 1_000_000)}
	}
	req := &types.AuctionRequest{ID: "bench10", Bids: bids}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Run(req)
	}
}

func BenchmarkEngine_100Bids(b *testing.B) {
	e := New()
	bids := make([]types.Bid, 100)
	for i := range bids {
		bids[i] = types.Bid{ID: string(rune(i)), BidderID: "dsp", Price: int64((i + 1) * 100_000)}
	}
	req := &types.AuctionRequest{ID: "bench100", Bids: bids}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		e.Run(req)
	}
}
