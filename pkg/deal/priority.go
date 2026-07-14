package deal

import "github.com/fuzicheng/bidcore/pkg/types"

// DefaultChain is the standard deal-type priority order, highest first.
var DefaultChain = []types.DealType{
	types.DealTypeProgrammaticGuaranteed,
	types.DealTypePreferredDeal,
	types.DealTypePrivateAuction,
	types.DealTypeOpenAuction,
}

// Rank returns the position of a deal type in the chain (0 = highest priority).
// A type absent from the chain ranks last.
func Rank(chain []types.DealType, t types.DealType) int {
	for i, dt := range chain {
		if dt == t {
			return i
		}
	}
	return len(chain)
}

// Higher reports whether deal type a outranks b in the given chain.
func Higher(chain []types.DealType, a, b types.DealType) bool {
	return Rank(chain, a) < Rank(chain, b)
}
