package strategy

import "sync"

var (
	registryMu sync.RWMutex
	registry   = map[string]Strategy{
		"first-price":  FirstPrice{},
		"second-price": SecondPrice{MinIncrement: 1000},
	}
)

// Register makes a strategy available under the given name.
func Register(name string, s Strategy) {
	registryMu.Lock()
	registry[name] = s
	registryMu.Unlock()
}

// Get retrieves a strategy by name. Returns nil, false if not found.
func Get(name string) (Strategy, bool) {
	registryMu.RLock()
	s, ok := registry[name]
	registryMu.RUnlock()
	return s, ok
}
