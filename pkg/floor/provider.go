// Package floor provides the floor price provider interface and built-in
// implementations (static, dynamic).
package floor

import "github.com/fzc721216/bidcore/pkg/types"

// Provider computes the effective floor for an auction request.
// Implementations should be fast (<100µs) since they run in the hot path.
type Provider interface {
	Floor(ctx types.AuctionContext, deal *types.Deal) (price int64, floorType types.FloorType, err error)
}
