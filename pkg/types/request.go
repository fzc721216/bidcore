package types

// AuctionRequest is a single auction to be resolved by the engine.
type AuctionRequest struct {
	ID      string
	Bids    []Bid
	Deals   []Deal // deals active for this impression
	Floor   Floor  // base floor; may be raised by a floor.Provider
	Context AuctionContext
}

// AuctionContext carries request-level metadata used for dynamic decisions
// such as per-request floors.
type AuctionContext struct {
	Geo       string // ISO country code
	AdSlotID  string
	Publisher string
	UserID    string // hashed/anonymized upstream
	Timestamp int64  // unix millis
	Ext       map[string]any
}

// DealByID returns a pointer to the deal with the given id, or nil.
func (r *AuctionRequest) DealByID(id string) *Deal {
	if id == "" {
		return nil
	}
	for i := range r.Deals {
		if r.Deals[i].ID == id {
			return &r.Deals[i]
		}
	}
	return nil
}
