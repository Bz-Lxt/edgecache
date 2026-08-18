package quota

import "sync"

// Gauge 是可增减的配额计量，用于按字节计的 L2 容量。
type Gauge struct {
	mu     sync.Mutex
	limit  int64
	used   int64
}

// NewGauge 构造一个字节配额，非正按 64MiB。
func NewGauge(limit int64) *Gauge {
	if limit <= 0 {
		limit = 64 << 20
	}
	return &Gauge{limit: limit}
}

// Reserve 在未超限时预占 n 字节，返回是否成功。
func (g *Gauge) Reserve(n int64) bool {
	if n < 0 {
		n = 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.used+n > g.limit {
		return false
	}
	g.used += n
	return true
}

// Release 归还 n 字节。
func (g *Gauge) Release(n int64) {
	if n < 0 {
		n = 0
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.used -= n
	if g.used < 0 {
		g.used = 0
	}
}

// Used 返回已用字节。
func (g *Gauge) Used() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.used
}

// Limit 返回字节上限。
func (g *Gauge) Limit() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.limit
}
