package openrtb

import (
	"testing"

	"github.com/fuzicheng/bidcore/pkg/types"
)

func TestToMicros(t *testing.T) {
	cases := []struct {
		in   float64
		want int64
	}{
		{2.50, 2_500_000},
		{0.001, 1_000},
		{0, 0},
		{10.0, 10_000_000},
	}
	for _, c := range cases {
		got := ToMicros(c.in)
		if got != c.want {
			t.Errorf("ToMicros(%f) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestFromMicros(t *testing.T) {
	got := FromMicros(2_500_000)
	if got != 2.5 {
		t.Errorf("FromMicros(2500000) = %f, want 2.5", got)
	}
}

func TestToAuctionRequest(t *testing.T) {
	breq := &BidRequest{
		ID: "req-1",
		Imp: []Imp{
			{
				ID:          "imp-1",
				BidFloor:    1.0,
				BidFloorCur: "USD",
				PMP: &PMP{
					PrivateAuction: 1,
					Deals: []Deal{
						{ID: "deal-abc", BidFloor: 2.0, AT: 2, WSeat: []string{"seat-a"}},
					},
				},
			},
		},
		Device: &Device{Geo: &Geo{Country: "US"}},
		Site:   &Site{Publisher: &Publisher{ID: "pub-1"}},
		User:   &User{ID: "user-123"},
	}

	responses := []BidResponse{
		{
			Cur: "USD",
			SeatBid: []SeatBid{
				{
					Seat: "seat-a",
					Bid: []Bid{
						{ID: "bid-1", ImpID: "imp-1", Price: 3.50, DealID: "deal-abc"},
					},
				},
				{
					Seat: "seat-b",
					Bid: []Bid{
						{ID: "bid-2", ImpID: "imp-1", Price: 2.00},
						{ID: "bid-3", ImpID: "imp-2", Price: 5.00}, // different imp
					},
				},
			},
		},
	}

	req := ToAuctionRequest(breq, responses, 0)

	if req.ID != "req-1/imp-1" {
		t.Errorf("ID: got %q", req.ID)
	}
	if req.Floor.Price != 1_000_000 {
		t.Errorf("Floor: got %d", req.Floor.Price)
	}
	if req.Floor.Currency != "USD" {
		t.Errorf("Currency: got %q", req.Floor.Currency)
	}
	if len(req.Bids) != 2 {
		t.Fatalf("expected 2 bids (imp-1 only), got %d", len(req.Bids))
	}
	if req.Bids[0].Price != 3_500_000 {
		t.Errorf("bid-1 price: got %d", req.Bids[0].Price)
	}
	if req.Bids[0].DealID != "deal-abc" {
		t.Errorf("bid-1 deal: got %q", req.Bids[0].DealID)
	}
	if req.Bids[1].BidderID != "seat-b" {
		t.Errorf("bid-2 seat: got %q", req.Bids[1].BidderID)
	}

	if len(req.Deals) != 1 {
		t.Fatalf("expected 1 deal, got %d", len(req.Deals))
	}
	d := req.Deals[0]
	if d.ID != "deal-abc" {
		t.Errorf("deal ID: got %q", d.ID)
	}
	if d.Type != types.DealTypePrivateAuction {
		t.Errorf("deal type: got %v", d.Type)
	}
	if d.FloorPrice != 2_000_000 {
		t.Errorf("deal floor: got %d", d.FloorPrice)
	}
	if len(d.AllowedBuyers) != 1 || d.AllowedBuyers[0] != "seat-a" {
		t.Errorf("deal buyers: got %v", d.AllowedBuyers)
	}

	if req.Context.Geo != "US" {
		t.Errorf("context geo: got %q", req.Context.Geo)
	}
	if req.Context.Publisher != "pub-1" {
		t.Errorf("context publisher: got %q", req.Context.Publisher)
	}
	if req.Context.UserID != "user-123" {
		t.Errorf("context user: got %q", req.Context.UserID)
	}
}

func TestFromAuctionResult_NoFill(t *testing.T) {
	r := &types.AuctionResult{Filled: false}
	if FromAuctionResult(r, "USD") != nil {
		t.Error("expected nil for no-fill")
	}
}

func TestFromAuctionResult_Fill(t *testing.T) {
	r := &types.AuctionResult{
		Filled:          true,
		SettlementPrice: 2_500_000,
		Winner: &types.WinRecord{
			Bid:           types.Bid{ID: "bid-1", BidderID: "seat-x", AdMarkup: "<ad/>"},
			ClearingPrice: 2_500_000,
			DealID:        "deal-1",
		},
	}
	wn := FromAuctionResult(r, "USD")
	if wn == nil {
		t.Fatal("expected win notice")
	}
	if wn.BidID != "bid-1" {
		t.Errorf("bid id: got %q", wn.BidID)
	}
	if wn.Seat != "seat-x" {
		t.Errorf("seat: got %q", wn.Seat)
	}
	if wn.Price != 2.5 {
		t.Errorf("price: got %f", wn.Price)
	}
	if wn.DealID != "deal-1" {
		t.Errorf("deal: got %q", wn.DealID)
	}
}

func TestMapDealType(t *testing.T) {
	if mapDealType(3, 0) != types.DealTypePreferredDeal {
		t.Error("AT=3 should be preferred deal")
	}
	if mapDealType(2, 1) != types.DealTypePrivateAuction {
		t.Error("AT=2 + private=1 should be private auction")
	}
	if mapDealType(1, 0) != types.DealTypeOpenAuction {
		t.Error("AT=1 + private=0 should be open auction")
	}
}
