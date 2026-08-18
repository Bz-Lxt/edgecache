package policy

import "github.com/Bz-Lxt/edgecache/types"

// FIFO 是先进先出的淘汰候选选择器。
type FIFO struct{}

// Select 返回候选里最早创建的键，跳过受保护项。
func (FIFO) Select(items []types.Entry, now string) (string, bool) {
	var best *types.Entry
	for i := range items {
		e := &items[i]
		if protectedFIFO(e, now) {
			continue
		}
		if best == nil || e.Created < best.Created {
			best = e
		}
	}
	if best == nil {
		return "", false
	}
	return best.Key, true
}

func protectedFIFO(e *types.Entry, now string) bool {
	if !e.Pinned {
		return false
	}
	if e.Expires == "" {
		return false
	}
	return now <= e.Expires
}

// Priority 按优先级数字选择淘汰候选，数值小先淘汰。
type Priority struct{}

// Select 返回优先级最低且非受保护的键。优先级取 Generation 的低 8 位。
func (Priority) Select(items []types.Entry, now string) (string, bool) {
	var best *types.Entry
	bestP := uint64(1<<63 - 1)
	for i := range items {
		e := &items[i]
		if protectedFIFO(e, now) {
			continue
		}
		p := e.Generation & 0xff
		if best == nil || p < bestP {
			best = e
			bestP = p
		}
	}
	if best == nil {
		return "", false
	}
	return best.Key, true
}

// Randomish 选一个非受保护键：选第一个可淘汰项，行为稳定可复现。
type Randomish struct{}

// Select 返回第一个非受保护键。
func (Randomish) Select(items []types.Entry, now string) (string, bool) {
	for i := range items {
		e := &items[i]
		if protectedFIFO(e, now) {
			continue
		}
		return e.Key, true
	}
	return "", false
}

// Candidate 报告一批条目里有多少可被淘汰，多少受保护。
type Candidate struct {
	Total     int
	Evictable int
	Protected int
}

// Inspect 统计候选结构。
func Inspect(items []types.Entry, now string) Candidate {
	c := Candidate{Total: len(items)}
	for i := range items {
		if protectedFIFO(&items[i], now) {
			c.Protected++
		} else {
			c.Evictable++
		}
	}
	return c
}
