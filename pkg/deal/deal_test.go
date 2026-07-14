package deal

import (
	"testing"

	"github.com/fuzicheng/bidcore/pkg/types"
)

func TestEligible(t *testing.T) {
	cases := []struct {
		name   string
		bid    types.Bid
		deal   types.Deal
		ok     bool
		reason types.LossReason
	}{
		{
			name: "open buyer allowed",
			bid:  types.Bid{BidderID: "dsp-x", Price: 1_000_000},
			deal: types.Deal{Type: types.DealTypePrivateAuction, AllowedBuyers: nil},
			ok:   true,
		},
		{
			name: "whitelisted buyer",
			bid:  types.Bid{BidderID: "dsp-a", Price: 1_000_000},
			deal: types.Deal{Type: types.DealTypePrivateAuction, AllowedBuyers: []string{"dsp-a", "dsp-b"}},
			ok:   true,
		},
		{
			name:   "buyer not in whitelist",
			bid:    types.Bid{BidderID: "dsp-z", Price: 1_000_000},
			deal:   types.Deal{Type: types.DealTypePrivateAuction, AllowedBuyers: []string{"dsp-a"}},
			ok:     false,
			reason: types.LossReasonDealNotEligible,
		},
		{
			name: "preferred deal price sufficient",
			bid:  types.Bid{BidderID: "dsp-a", Price: 5_000_000},
			deal: types.Deal{Type: types.DealTypePreferredDeal, FixedPrice: 3_000_000},
			ok:   true,
		},
		{
			name:   "preferred deal price too low",
			bid:    types.Bid{BidderID: "dsp-a", Price: 2_000_000},
			deal:   types.Deal{Type: types.DealTypePreferredDeal, FixedPrice: 3_000_000},
			ok:     false,
			reason: types.LossReasonBelowFloor,
		},
		{
			name:   "PG price too low",
			bid:    types.Bid{BidderID: "dsp-a", Price: 1_000_000},
			deal:   types.Deal{Type: types.DealTypeProgrammaticGuaranteed, FixedPrice: 2_000_000},
			ok:     false,
			reason: types.LossReasonBelowFloor,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason := Eligible(&c.bid, &c.deal)
			if ok != c.ok {
				t.Errorf("eligible: got %v, want %v", ok, c.ok)
			}
			if reason != c.reason {
				t.Errorf("reason: got %v, want %v", reason, c.reason)
			}
		})
	}
}

func TestPriority(t *testing.T) {
	chain := DefaultChain
	if !Higher(chain, types.DealTypeProgrammaticGuaranteed, types.DealTypeOpenAuction) {
		t.Error("PG must outrank open")
	}
	if !Higher(chain, types.DealTypePreferredDeal, types.DealTypePrivateAuction) {
		t.Error("preferred must outrank private")
	}
	if Higher(chain, types.DealTypeOpenAuction, types.DealTypeProgrammaticGuaranteed) {
		t.Error("open must not outrank PG")
	}
	if Rank(chain, types.DealTypeProgrammaticGuaranteed) != 0 {
		t.Error("PG should be rank 0")
	}
}
