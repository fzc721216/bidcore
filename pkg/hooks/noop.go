package hooks

import (
	"time"

	"github.com/fzc721216/bidcore/pkg/types"
)

// Noop is the default observer that discards all events.
type Noop struct{}

func (Noop) OnAuctionStart(*types.AuctionRequest)                  {}
func (Noop) OnAdmissionComplete(*types.AuctionRequest, int, int)   {}
func (Noop) OnGroupAuctionComplete(string, types.GroupResult)      {}
func (Noop) OnAuctionComplete(*types.AuctionResult, time.Duration) {}
func (Noop) OnError(string, error)                                 {}
