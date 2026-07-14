package types

import "testing"

func TestEnumStrings(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{BidStatusWon.String(), "won"},
		{BidStatusFiltered.String(), "filtered"},
		{LossReasonBelowFloor.String(), "below_floor"},
		{LossReasonCurrencyMismatch.String(), "currency_mismatch"},
		{DealTypeProgrammaticGuaranteed.String(), "programmatic_guaranteed"},
		{FloorTypeHard.String(), "hard"},
		{FloorTypeDynamic.String(), "dynamic"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestDefaultPriority(t *testing.T) {
	if DefaultPriority(DealTypeProgrammaticGuaranteed) <= DefaultPriority(DealTypeOpenAuction) {
		t.Fatal("PG must outrank open auction")
	}
	order := []DealType{
		DealTypeProgrammaticGuaranteed,
		DealTypePreferredDeal,
		DealTypePrivateAuction,
		DealTypeOpenAuction,
	}
	for i := 1; i < len(order); i++ {
		if DefaultPriority(order[i-1]) <= DefaultPriority(order[i]) {
			t.Errorf("priority not strictly descending at %d", i)
		}
	}
}

func TestDealByID(t *testing.T) {
	r := &AuctionRequest{Deals: []Deal{{ID: "d1"}, {ID: "d2"}}}
	if r.DealByID("d2") == nil {
		t.Fatal("expected to find d2")
	}
	if r.DealByID("nope") != nil {
		t.Fatal("expected nil for unknown deal")
	}
	if r.DealByID("") != nil {
		t.Fatal("empty id must return nil")
	}
}
