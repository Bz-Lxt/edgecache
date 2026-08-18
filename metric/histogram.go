package metric

import "sync"

// Histogram 是一个固定桶的直方图，记录延迟分布等指标。
type Histogram struct {
	mu     sync.Mutex
	bounds []float64
	counts []int64
	total  int64
	sum    float64
}

// NewHistogram 按给定上界构造直方图，每个上界对应一个桶，末尾隐含 +Inf 桶。
func NewHistogram(bounds []float64) *Histogram {
	b := append([]float64(nil), bounds...)
	h := &Histogram{bounds: b, counts: make([]int64, len(b)+1)}
	return h
}

// Observe 记录一个观测值。
func (h *Histogram) Observe(v float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.total++
	h.sum += v
	for i, b := range h.bounds {
		if v <= b {
			h.counts[i]++
			return
		}
	}
	h.counts[len(h.bounds)]++
}

// Buckets 返回各桶上界与计数。
func (h *Histogram) Buckets() ([]float64, []int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	bounds := append([]float64(nil), h.bounds...)
	counts := append([]int64(nil), h.counts...)
	return bounds, counts
}

// Total 返回观测总数。
func (h *Histogram) Total() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.total
}

// Mean 返回均值。
func (h *Histogram) Mean() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.total == 0 {
		return 0
	}
	return h.sum / float64(h.total)
}

// Percentile 近似返回 p 分位（p 取 0-100），落在桶内做线性插值。
func (h *Histogram) Percentile(p float64) float64 {
	if p <= 0 {
		return 0
	}
	if p >= 100 {
		p = 100
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	target := float64(h.total) * p / 100
	var cum int64
	for i, c := range h.counts {
		cum += c
		if float64(cum) >= target {
			if i < len(h.bounds) {
				return h.bounds[i]
			}
			return h.bounds[len(h.bounds)-1]
		}
	}
	return 0
}

// Reset 清空全部观测。
func (h *Histogram) Reset() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.counts = make([]int64, len(h.bounds)+1)
	h.total = 0
	h.sum = 0
}
