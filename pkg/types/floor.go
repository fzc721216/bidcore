package types

// FloorType classifies the enforcement mode of a price floor.
type FloorType int8

const (
	FloorTypeHard    FloorType = iota // reject bids below
	FloorTypeSoft                     // allow bids below under special logic
	FloorTypeDynamic                  // computed per-request by a Provider
)

func (t FloorType) String() string {
	switch t {
	case FloorTypeHard:
		return "hard"
	case FloorTypeSoft:
		return "soft"
	case FloorTypeDynamic:
		return "dynamic"
	default:
		return "unknown"
	}
}

// Floor is the base floor configuration attached to an AuctionRequest.
type Floor struct {
	Price    int64     // in micros
	Type     FloorType
	Currency string
}
