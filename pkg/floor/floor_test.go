package floor

import (
	"errors"
	"testing"

	"github.com/fzc721216/bidcore/pkg/types"
)

func TestStatic(t *testing.T) {
	s := Static{Price: 2_000_000, Type: types.FloorTypeHard}
	price, ft, err := s.Floor(types.AuctionContext{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if price != 2_000_000 || ft != types.FloorTypeHard {
		t.Errorf("got (%d, %v), want (2000000, hard)", price, ft)
	}
}

func TestDynamic(t *testing.T) {
	called := false
	d := Dynamic{
		Fn: func(ctx types.AuctionContext, deal *types.Deal) (int64, error) {
			called = true
			if ctx.Geo == "US" {
				return 5_000_000, nil
			}
			return 1_000_000, nil
		},
		Fallback: 500_000,
	}

	price, ft, err := d.Floor(types.AuctionContext{Geo: "US"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callback not invoked")
	}
	if price != 5_000_000 || ft != types.FloorTypeDynamic {
		t.Errorf("got (%d, %v)", price, ft)
	}
}

func TestDynamicFallback(t *testing.T) {
	d := Dynamic{
		Fn:       func(_ types.AuctionContext, _ *types.Deal) (int64, error) { return 0, errors.New("fail") },
		Fallback: 750_000,
	}
	price, _, err := d.Floor(types.AuctionContext{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if price != 750_000 {
		t.Errorf("expected fallback 750000, got %d", price)
	}
}
