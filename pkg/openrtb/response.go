package openrtb

// BidResponse is the subset of an OpenRTB 2.5 bid response relevant to auction.
type BidResponse struct {
	ID      string     `json:"id"`
	SeatBid []SeatBid  `json:"seatbid,omitempty"`
	Cur     string     `json:"cur,omitempty"`
	Ext     map[string]any `json:"ext,omitempty"`
}

// SeatBid is a collection of bids from a single bidder (seat).
type SeatBid struct {
	Bid  []Bid  `json:"bid"`
	Seat string `json:"seat,omitempty"`
}

// Bid is a single bid within a SeatBid.
type Bid struct {
	ID    string  `json:"id"`
	ImpID string  `json:"impid"`
	Price float64 `json:"price"`
	AdM   string  `json:"adm,omitempty"`
	CrID  string  `json:"crid,omitempty"`
	DealID string `json:"dealid,omitempty"`
	Ext   map[string]any `json:"ext,omitempty"`
}
