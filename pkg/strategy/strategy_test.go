package strategy

import (
	"testing"

	"github.com/fuzicheng/bidcore/pkg/types"
)

func bids(prices ...int64) []types.Bid {
	out := make([]types.Bid, len(prices))
	for i, p := range prices {
		out[i] = types.Bid{ID: string(rune('A' + i)), Price: p}
	}
	return out
}

func TestFirstPrice(t *testing.T) {
	cases := []struct {
		name     string
		bids     []types.Bid
		floor    int64
		wantIdx  int
		wantClr  int64
	}{
		{"basic", bids(3_000_000, 2_000_000), 0, 0, 3_000_000},
		{"with floor below winner", bids(3_000_000, 2_000_000), 1_000_000, 0, 3_000_000},
		{"floor above winner (soft-floor passed)", bids(3_000_000), 5_000_000, 0, 5_000_000},
		{"single bid no floor", bids(1_500_000), 0, 0, 1_500_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			idx, clr, err := FirstPrice{}.Run(c.bids, c.floor)
			if err != nil {
				t.Fatal(err)
			}
			if idx != c.wantIdx || clr != c.wantClr {
				t.Errorf("got (%d, %d), want (%d, %d)", idx, clr, c.wantIdx, c.wantClr)
			}
		})
	}
}

func TestSecondPrice(t *testing.T) {
	s := SecondPrice{MinIncrement: 1000}
	cases := []struct {
		name    string
		bids    []types.Bid
		floor   int64
		wantClr int64
	}{
		{"basic", bids(5_000_000, 3_000_000), 0, 3_001_000},
		{"floor raises clearing", bids(5_000_000, 3_000_000), 4_000_000, 4_000_000},
		{"single bid pays floor", bids(5_000_000), 2_000_000, 2_000_000},
		{"single bid no floor", bids(5_000_000), 0, 0},
		{"clearing capped at winner bid", bids(3_000_000, 2_900_000), 3_500_000, 3_000_000},
		{"tied bids", bids(4_000_000, 4_000_000), 0, 4_000_000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			idx, clr, err := s.Run(c.bids, c.floor)
			if err != nil {
				t.Fatal(err)
			}
			if idx != 0 {
				t.Errorf("winner should be index 0, got %d", idx)
			}
			if clr != c.wantClr {
				t.Errorf("clearing: got %d, want %d", clr, c.wantClr)
			}
		})
	}
}

func TestRegistry(t *testing.T) {
	if _, ok := Get("first-price"); !ok {
		t.Fatal("first-price not registered")
	}
	if _, ok := Get("second-price"); !ok {
		t.Fatal("second-price not registered")
	}
	if _, ok := Get("nonexistent"); ok {
		t.Fatal("should not find nonexistent")
	}
	Register("custom", FirstPrice{})
	if _, ok := Get("custom"); !ok {
		t.Fatal("custom not found after register")
	}
}
