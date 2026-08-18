package metric

import "sync"

// Counters 是线程安全的命名计数器集合。
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New 构造一个空计数器集合。
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add 给 name 累加 n。
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Get 返回 name 的当前值。
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Snapshot 返回所有计数器的副本。
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Reset 清零全部计数器，用于评测阶段的复位。
func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}
