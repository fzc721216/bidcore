package hooks

import (
	"time"

	"github.com/fuzicheng/bidcore/pkg/types"
)

// Multi fans out each event to every wrapped observer, in order.
type Multi []Observer

func (m Multi) OnAuctionStart(req *types.AuctionRequest) {
	for _, o := range m {
		o.OnAuctionStart(req)
	}
}

func (m Multi) OnAdmissionComplete(req *types.AuctionRequest, admitted, rejected int) {
	for _, o := range m {
		o.OnAdmissionComplete(req, admitted, rejected)
	}
}

func (m Multi) OnGroupAuctionComplete(groupID string, r types.GroupResult) {
	for _, o := range m {
		o.OnGroupAuctionComplete(groupID, r)
	}
}

func (m Multi) OnAuctionComplete(r *types.AuctionResult, elapsed time.Duration) {
	for _, o := range m {
		o.OnAuctionComplete(r, elapsed)
	}
}

func (m Multi) OnError(stage string, err error) {
	for _, o := range m {
		o.OnError(stage, err)
	}
}
