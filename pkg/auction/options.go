package auction

import (
	"github.com/fuzicheng/bidcore/pkg/floor"
	"github.com/fuzicheng/bidcore/pkg/hooks"
	"github.com/fuzicheng/bidcore/pkg/strategy"
	"github.com/fuzicheng/bidcore/pkg/types"
)

// Option configures an Engine at construction time.
type Option interface {
	apply(*Engine)
}

type optionFunc func(*Engine)

func (f optionFunc) apply(e *Engine) { f(e) }

// WithStrategy sets the default auction strategy used for open and private groups.
func WithStrategy(s strategy.Strategy) Option {
	return optionFunc(func(e *Engine) { e.defaultStrategy = s })
}

// WithFloorProvider sets the provider used to resolve per-request effective floors.
func WithFloorProvider(fp floor.Provider) Option {
	return optionFunc(func(e *Engine) { e.floorProvider = fp })
}

// WithObserver sets the lifecycle observer.
func WithObserver(o hooks.Observer) Option {
	return optionFunc(func(e *Engine) { e.observer = o })
}

// WithPriorityChain overrides the deal-type priority order (highest first).
func WithPriorityChain(chain []types.DealType) Option {
	return optionFunc(func(e *Engine) { e.priorityChain = chain })
}

// WithStrategyForDealType overrides the strategy for a specific deal type.
func WithStrategyForDealType(dt types.DealType, s strategy.Strategy) Option {
	return optionFunc(func(e *Engine) {
		if e.dealStrategies == nil {
			e.dealStrategies = make(map[types.DealType]strategy.Strategy)
		}
		e.dealStrategies[dt] = s
	})
}

// WithAdmissionFilter appends a custom admission filter to the pipeline.
func WithAdmissionFilter(f AdmitFunc) Option {
	return optionFunc(func(e *Engine) { e.admitFilters = append(e.admitFilters, f) })
}

// WithPrivateBeatsOpen controls whether private-auction deals win over open
// auction by priority (true, default) or compete purely on clearing price (false).
func WithPrivateBeatsOpen(v bool) Option {
	return optionFunc(func(e *Engine) { e.privateBeatsOpen = v })
}
