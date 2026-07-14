package auction

import "github.com/fzc721216/bidcore/pkg/types"

// selectWinner walks the priority chain high-to-low and returns the first level
// that produced a winner. Within a level, ties break by highest clearing price.
// When privateBeatsOpen is false, private and open compete together on price.
func (e *Engine) selectWinner(outcomes []groupOutcome) *groupOutcome {
	for _, dt := range e.priorityChain {
		if dt == types.DealTypePrivateAuction && !e.privateBeatsOpen {
			if best := bestByPrice(outcomes, types.DealTypePrivateAuction, types.DealTypeOpenAuction); best != nil {
				return best
			}
			continue
		}
		if best := bestByPrice(outcomes, dt); best != nil {
			return best
		}
	}
	return bestByPrice(outcomes)
}

// bestByPrice returns the outcome with the highest clearing price among the
// given deal types. With no types, it considers all outcomes.
func bestByPrice(outcomes []groupOutcome, dts ...types.DealType) *groupOutcome {
	var best *groupOutcome
	for i := range outcomes {
		if len(dts) > 0 && !containsType(dts, outcomes[i].result.DealType) {
			continue
		}
		if best == nil || outcomes[i].result.ClearingPrice > best.result.ClearingPrice {
			best = &outcomes[i]
		}
	}
	return best
}

func containsType(dts []types.DealType, t types.DealType) bool {
	for _, d := range dts {
		if d == t {
			return true
		}
	}
	return false
}
