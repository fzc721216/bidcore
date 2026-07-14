// Package hooks defines observability interfaces for the auction engine.
package hooks

import (
	"time"

	"github.com/fzc721216/bidcore/pkg/types"
)

// Observer is notified of auction lifecycle events.
// All methods must be non-blocking. Implementations must be goroutine-safe.
type Observer interface {
	OnAuctionStart(req *types.AuctionRequest)
	OnAdmissionComplete(req *types.AuctionRequest, admitted, rejected int)
	OnGroupAuctionComplete(groupID string, r types.GroupResult)
	OnAuctionComplete(r *types.AuctionResult, elapsed time.Duration)
	OnError(stage string, err error)
}
