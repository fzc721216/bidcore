package types

import "time"

// Bid represents a single bid submitted to an auction.
//
// Prices are expressed in micros of the bid currency (1 unit = 1,000,000
// micros) so the hot path never touches floating point.
type Bid struct {
	ID         string
	BidderID   string
	DealID     string // empty means the bid competes in the open auction
	Price      int64  // in micros
	Currency   string // ISO 4217, e.g. "USD"; validated at admission
	AdMarkup   string // creative markup, opaque to the engine
	CreativeID string
	Timestamp  time.Time

	Ext map[string]any
}

// BidStatus is the lifecycle state of a bid within one auction.
type BidStatus int8

const (
	BidStatusActive BidStatus = iota
	BidStatusWon
	BidStatusLost
	BidStatusFiltered // rejected during admission
)

func (s BidStatus) String() string {
	switch s {
	case BidStatusActive:
		return "active"
	case BidStatusWon:
		return "won"
	case BidStatusLost:
		return "lost"
	case BidStatusFiltered:
		return "filtered"
	default:
		return "unknown"
	}
}

// LossReason explains why a bid did not win.
type LossReason int8

const (
	LossReasonNone LossReason = iota
	LossReasonBelowFloor
	LossReasonOutbid
	LossReasonDealNotEligible
	LossReasonDealPriorityLower
	LossReasonInvalidBid
	LossReasonBidderBlocked
	LossReasonCurrencyMismatch
)

func (r LossReason) String() string {
	switch r {
	case LossReasonNone:
		return "none"
	case LossReasonBelowFloor:
		return "below_floor"
	case LossReasonOutbid:
		return "outbid"
	case LossReasonDealNotEligible:
		return "deal_not_eligible"
	case LossReasonDealPriorityLower:
		return "deal_priority_lower"
	case LossReasonInvalidBid:
		return "invalid_bid"
	case LossReasonBidderBlocked:
		return "bidder_blocked"
	case LossReasonCurrencyMismatch:
		return "currency_mismatch"
	default:
		return "unknown"
	}
}
