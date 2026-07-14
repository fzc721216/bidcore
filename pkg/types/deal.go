package types

// DealType classifies the trading agreement between buyer and seller.
type DealType int8

const (
	DealTypeOpenAuction           DealType = iota // public RTB
	DealTypePrivateAuction                        // invited buyers, with floor
	DealTypePreferredDeal                         // fixed price, buyer gets first-look
	DealTypeProgrammaticGuaranteed                // fixed price + guaranteed volume
)

func (t DealType) String() string {
	switch t {
	case DealTypeOpenAuction:
		return "open_auction"
	case DealTypePrivateAuction:
		return "private_auction"
	case DealTypePreferredDeal:
		return "preferred_deal"
	case DealTypeProgrammaticGuaranteed:
		return "programmatic_guaranteed"
	default:
		return "unknown"
	}
}

// Deal represents a pre-negotiated trading agreement.
type Deal struct {
	ID            string
	Type          DealType
	FloorPrice    int64    // in micros; 0 = no deal-specific floor
	FixedPrice    int64    // for Preferred/PG deals
	AllowedBuyers []string // empty = all buyers; non-empty = whitelist
	Priority      int      // higher = evaluated first; default PG=40, Preferred=30, Private=20, Open=10
	SeatID        string   // for PG: the guaranteed seat
}

// DefaultPriority returns the standard priority for a deal type.
func DefaultPriority(t DealType) int {
	switch t {
	case DealTypeProgrammaticGuaranteed:
		return 40
	case DealTypePreferredDeal:
		return 30
	case DealTypePrivateAuction:
		return 20
	case DealTypeOpenAuction:
		return 10
	default:
		return 0
	}
}
