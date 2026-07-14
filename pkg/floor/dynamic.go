package floor

import "github.com/fuzicheng/bidcore/pkg/types"

// DynamicFunc is the signature for a user-supplied dynamic floor callback.
type DynamicFunc func(ctx types.AuctionContext, deal *types.Deal) (int64, error)

// Dynamic delegates floor computation to a user-provided callback.
// The returned floor type is always FloorTypeDynamic.
type Dynamic struct {
	Fn       DynamicFunc
	Fallback int64 // used when Fn returns an error
}

func (d Dynamic) Floor(ctx types.AuctionContext, deal *types.Deal) (int64, types.FloorType, error) {
	price, err := d.Fn(ctx, deal)
	if err != nil {
		return d.Fallback, types.FloorTypeDynamic, nil
	}
	return price, types.FloorTypeDynamic, nil
}
