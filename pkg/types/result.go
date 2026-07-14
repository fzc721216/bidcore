package types

// AuctionResult is the final outcome of a single auction.
type AuctionResult struct {
	RequestID       string
	Winner          *WinRecord    // nil if no fill
	Losers          []LossRecord
	GroupResults    []GroupResult // per-group auction outcomes
	Filled          bool
	SettlementPrice int64 // final clearing price in micros
}

// WinRecord captures why and at what price a bid won.
type WinRecord struct {
	Bid           Bid
	ClearingPrice int64  // what winner actually pays
	DealID        string // which deal was matched; empty = open
	Reason        string
}

// LossRecord captures why a bid lost.
type LossRecord struct {
	Bid    Bid
	Reason LossReason
	Detail string
}

// GroupResult is the outcome of a single group's auction phase.
type GroupResult struct {
	GroupID       string // deal ID or OpenGroupID
	DealType      DealType
	WinningBid    *Bid
	ClearingPrice int64
	Participants  int
}

// OpenGroupID is the canonical group key for bids without a deal.
const OpenGroupID = "__open__"
