package policy

// GenerationTracker 维护一个单调递增的世代号，用于淘汰与快照隔离。
type GenerationTracker struct {
	current uint64
	high    uint64
}

// NewGen 构造一个从 1 起步的世代跟踪器。
func NewGen() *GenerationTracker { return &GenerationTracker{current: 1} }

// Bump 推进到下一代并返回新号。
func (g *GenerationTracker) Bump() uint64 {
	g.current++
	if g.current > g.high {
		g.high = g.current
	}
	return g.current
}

// Current 返回当前世代号。
func (g *GenerationTracker) Current() uint64 { return g.current }

// High 返回历史最高世代号。
func (g *GenerationTracker) High() uint64 { return g.high }

// Adopt 在重放 WAL 后把已知世代号并入跟踪器，保证后续不回退。
func (g *GenerationTracker) Adopt(seq uint64) {
	if seq > g.high {
		g.high = seq
	}
	if seq > g.current {
		g.current = seq
	}
}
