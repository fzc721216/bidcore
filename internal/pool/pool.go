// Package pool provides sync.Pool-backed buffers for the auction hot path.
package pool

import (
	"sync"

	"github.com/fuzicheng/bidcore/pkg/types"
)

var bidSlicePool = sync.Pool{
	New: func() any { s := make([]types.Bid, 0, 64); return &s },
}

// GetBids returns a *[]types.Bid from the pool. The slice has length 0 but
// pre-allocated capacity. Call PutBids when done.
func GetBids() *[]types.Bid {
	return bidSlicePool.Get().(*[]types.Bid)
}

// PutBids returns a bid slice to the pool. The slice is reset to length 0.
func PutBids(s *[]types.Bid) {
	*s = (*s)[:0]
	bidSlicePool.Put(s)
}

var lossSlicePool = sync.Pool{
	New: func() any { s := make([]types.LossRecord, 0, 64); return &s },
}

// GetLosses returns a *[]types.LossRecord from the pool.
func GetLosses() *[]types.LossRecord {
	return lossSlicePool.Get().(*[]types.LossRecord)
}

// PutLosses returns a loss record slice to the pool.
func PutLosses(s *[]types.LossRecord) {
	*s = (*s)[:0]
	lossSlicePool.Put(s)
}
