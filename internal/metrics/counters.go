package metrics

import "sync"

type Counters struct {
	mu     sync.RWMutex
	values map[string]uint64
}

func New() *Counters                       { return &Counters{values: map[string]uint64{}} }
func (c *Counters) Inc(name string)        { c.mu.Lock(); defer c.mu.Unlock(); c.values[name]++ }
func (c *Counters) Get(name string) uint64 { c.mu.RLock(); defer c.mu.RUnlock(); return c.values[name] }
func (c *Counters) Snapshot() map[string]uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := map[string]uint64{}
	for k, v := range c.values {
		out[k] = v
	}
	return out
}
