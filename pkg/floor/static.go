package floor

import "github.com/fzc721216/bidcore/pkg/types"

// Static always returns the same floor regardless of context.
type Static struct {
	Price int64
	Type  types.FloorType
}

func (s Static) Floor(_ types.AuctionContext, _ *types.Deal) (int64, types.FloorType, error) {
	return s.Price, s.Type, nil
}
