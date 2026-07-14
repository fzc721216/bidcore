package openrtb

import (
	"math"

	"github.com/fzc721216/bidcore/pkg/types"
)

const microMultiplier = 1_000_000

// ToMicros converts a float64 price (e.g. 2.50 USD) to int64 micros (2_500_000).
func ToMicros(price float64) int64 {
	return int64(math.Round(price * microMultiplier))
}

// FromMicros converts int64 micros back to float64.
func FromMicros(micros int64) float64 {
	return float64(micros) / microMultiplier
}

// ToAuctionRequest converts an OpenRTB BidRequest (for one impression) and a
// set of BidResponses from DSPs into a bidcore AuctionRequest.
//
// impIdx selects which Imp in the BidRequest to auction for. Bids from all
// responses that target that Imp are collected.
func ToAuctionRequest(breq *BidRequest, responses []BidResponse, impIdx int) *types.AuctionRequest {
	imp := breq.Imp[impIdx]
	req := &types.AuctionRequest{
		ID:    breq.ID + "/" + imp.ID,
		Floor: convertFloor(imp),
		Deals: convertDeals(imp.PMP),
		Context: extractContext(breq, imp),
	}

	for _, resp := range responses {
		cur := resp.Cur
		for _, sb := range resp.SeatBid {
			seat := sb.Seat
			for _, b := range sb.Bid {
				if b.ImpID != imp.ID {
					continue
				}
				req.Bids = append(req.Bids, types.Bid{
					ID:         b.ID,
					BidderID:   seat,
					DealID:     b.DealID,
					Price:      ToMicros(b.Price),
					Currency:   cur,
					AdMarkup:   b.AdM,
					CreativeID: b.CrID,
					Ext:        b.Ext,
				})
			}
		}
	}
	return req
}

// FromAuctionResult converts a bidcore AuctionResult back to an OpenRTB-style
// winner notification. Returns nil if there is no fill.
func FromAuctionResult(result *types.AuctionResult, currency string) *WinNotice {
	if !result.Filled || result.Winner == nil {
		return nil
	}
	return &WinNotice{
		BidID:         result.Winner.Bid.ID,
		ImpID:        "", // caller should fill from context
		Seat:          result.Winner.Bid.BidderID,
		DealID:        result.Winner.DealID,
		Price:         FromMicros(result.SettlementPrice),
		Currency:      currency,
		AdM:           result.Winner.Bid.AdMarkup,
		ClearingPrice: FromMicros(result.SettlementPrice),
	}
}

// WinNotice carries the information needed to notify the winning DSP.
type WinNotice struct {
	BidID         string  `json:"bid_id"`
	ImpID         string  `json:"imp_id"`
	Seat          string  `json:"seat"`
	DealID        string  `json:"deal_id,omitempty"`
	Price         float64 `json:"price"`
	Currency      string  `json:"cur"`
	AdM           string  `json:"adm,omitempty"`
	ClearingPrice float64 `json:"clearing_price"`
}

func convertFloor(imp Imp) types.Floor {
	return types.Floor{
		Price:    ToMicros(imp.BidFloor),
		Type:     types.FloorTypeHard,
		Currency: imp.BidFloorCur,
	}
}

func convertDeals(pmp *PMP) []types.Deal {
	if pmp == nil {
		return nil
	}
	out := make([]types.Deal, 0, len(pmp.Deals))
	for _, d := range pmp.Deals {
		dt := mapDealType(d.AT, pmp.PrivateAuction)
		td := types.Deal{
			ID:            d.ID,
			Type:          dt,
			FloorPrice:    ToMicros(d.BidFloor),
			AllowedBuyers: d.WSeat,
			Priority:      types.DefaultPriority(dt),
		}
		if dt == types.DealTypePreferredDeal || dt == types.DealTypeProgrammaticGuaranteed {
			td.FixedPrice = ToMicros(d.BidFloor)
		}
		out = append(out, td)
	}
	return out
}

// mapDealType maps OpenRTB AT (auction type) to bidcore DealType.
// AT: 1=first-price, 2=second-price, 3=fixed price.
// When AT is 3, it's a fixed-price deal (Preferred or PG — we default to Preferred).
func mapDealType(at int, privateAuction int) types.DealType {
	switch at {
	case 3:
		return types.DealTypePreferredDeal
	default:
		if privateAuction == 1 {
			return types.DealTypePrivateAuction
		}
		return types.DealTypeOpenAuction
	}
}

func extractContext(breq *BidRequest, imp Imp) types.AuctionContext {
	ctx := types.AuctionContext{
		AdSlotID: imp.ID,
	}
	if breq.Device != nil && breq.Device.Geo != nil {
		ctx.Geo = breq.Device.Geo.Country
	}
	if breq.Site != nil && breq.Site.Publisher != nil {
		ctx.Publisher = breq.Site.Publisher.ID
	} else if breq.App != nil && breq.App.Publisher != nil {
		ctx.Publisher = breq.App.Publisher.ID
	}
	if breq.User != nil {
		ctx.UserID = breq.User.ID
	}
	return ctx
}
