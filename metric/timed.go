package metric

import "time"

// Timed 把一次计时观测记录到直方图。
type Timed struct {
	hist *Histogram
	start time.Time
}

// StartTimer 构造一个计时器，结束时调用 Stop 把耗时（秒）记入直方图。
func (h *Histogram) StartTimer() *Timed {
	return &Timed{hist: h, start: time.Now()}
}

// Stop 记录自构造以来的秒数。
func (t *Timed) Stop() float64 {
	if t == nil || t.hist == nil {
		return 0
	}
	sec := time.Since(t.start).Seconds()
	t.hist.Observe(sec)
	return sec
}

// ObserveMs 把毫秒值记录到直方图。
func (h *Histogram) ObserveMs(ms float64) {
	h.Observe(ms / 1000)
}

// ObserveBytes 把字节数记录到提供的计数器，便于观测缓存体量。
func ObserveBytes(c *Counters, name string, n int64) {
	if c == nil {
		return
	}
	c.Add(name, n)
}

// Merge 把另一份计数器合并进来。
func Merge(dst, src *Counters) {
	if dst == nil || src == nil {
		return
	}
	for k, v := range src.Snapshot() {
		dst.Add(k, v)
	}
}

// TopN 返回值最大的 n 个计数器键值对。
func TopN(c *Counters, n int) []KV {
	if c == nil || n <= 0 {
		return nil
	}
	snap := c.Snapshot()
	out := make([]KV, 0, len(snap))
	for k, v := range snap {
		out = append(out, KV{Key: k, Value: v})
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Value > out[i].Value {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if n > len(out) {
		n = len(out)
	}
	return out[:n]
}

// KV 是计数器键值对。
type KV struct {
	Key   string
	Value int64
}
