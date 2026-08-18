package metric

import "sync"

// Gauge 是线程安全的瞬时值。
type Gauge struct {
	mu sync.Mutex
	v  int64
}

// Set 替换当前值，返回新值。
func (g *Gauge) Set(v int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.v = v
	return v
}

// Add 增减当前值。
func (g *Gauge) Add(n int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.v += n
	return g.v
}

// Value 返回当前值。
func (g *Gauge) Value() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.v
}
