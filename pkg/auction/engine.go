// Package auction provides the core auction engine that orchestrates
// admission, grouping, per-group bidding, cross-group selection, and settlement.
package auction

import (
	"github.com/fzc721216/bidcore/pkg/floor"
	"github.com/fzc721216/bidcore/pkg/hooks"
	"github.com/fzc721216/bidcore/pkg/strategy"
	"github.com/fzc721216/bidcore/pkg/types"
)

// Engine is the main auction orchestrator. It is immutable after construction
// and safe for concurrent use: Run takes no locks and keeps all mutable state
// stack-local.
type Engine struct {
	defaultStrategy strategy.Strategy
	floorProvider   floor.Provider
	observer        hooks.Observer
	priorityChain   []types.DealType
	dealStrategies  map[types.DealType]strategy.Strategy
	admitFilters    []AdmitFunc
	privateBeatsOpen bool
}

// New constructs an Engine with sensible defaults, applying any options.
// Defaults: second-price auction (1000 micro increment), zero hard floor,
// no-op observer, standard PG>Preferred>Private>Open priority chain, and
// private deals winning over open by priority.
func New(opts ...Option) *Engine {
	e := &Engine{
		defaultStrategy:  strategy.SecondPrice{MinIncrement: 1000},
		floorProvider:    floor.Static{Price: 0, Type: types.FloorTypeHard},
		observer:         hooks.Noop{},
		privateBeatsOpen: true,
		priorityChain: []types.DealType{
			types.DealTypeProgrammaticGuaranteed,
			types.DealTypePreferredDeal,
			types.DealTypePrivateAuction,
			types.DealTypeOpenAuction,
		},
	}
	for _, o := range opts {
		o.apply(e)
	}
	return e
}

// Run executes a complete auction for the given request. It never returns a
// nil result on success; a no-fill outcome is reported via result.Filled=false.
func (e *Engine) Run(req *types.AuctionRequest) (*types.AuctionResult, error) {
	return e.pipeline(req)
}
