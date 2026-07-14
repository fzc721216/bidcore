// Package strategy defines the pluggable auction algorithm interface and the
// built-in first-price and second-price implementations.
package strategy

import "github.com/fuzicheng/bidcore/pkg/types"

// Strategy defines an auction algorithm. Implementations must be safe for
// concurrent use.
type Strategy interface {
	// Name returns a stable identifier, e.g. "first-price".
	Name() string

	// Run resolves the auction for one group of bids.
	//
	// bids is guaranteed non-empty and sorted by price descending. floor is
	// the effective floor for the group in micros (0 means no floor). It
	// returns the index of the winning bid within bids and the clearing
	// price the winner pays.
	Run(bids []types.Bid, floor int64) (winnerIdx int, clearingPrice int64, err error)
}
