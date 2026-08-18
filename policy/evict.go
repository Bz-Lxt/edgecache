package policy

import "github.com/Bz-Lxt/edgecache/types"

// EvictionPolicy 封装按容量与世代挑选淘汰候选条目的规则。
type EvictionPolicy struct {
	now string
}

// NewEviction 构造一个淘汰策略，传入当前北京时间串。
func NewEviction(now string) EvictionPolicy {
	return EvictionPolicy{now: now}
}

// Select 从候选条目中挑出一个可淘汰键；找不到返回空串与 false。
// 规则：跳过仍在 TTL 内且被钉住（Pinned）的条目；优先淘汰已过期、世代更旧、命中更少的。
func (p EvictionPolicy) Select(items []types.Entry) (string, bool) {
	var best *types.Entry
	for i := range items {
		e := &items[i]
		if p.protected(e) {
			continue
		}
		if best == nil || p.rank(e) < p.rank(best) {
			best = e
		}
	}
	if best == nil {
		return "", false
	}
	return best.Key, true
}

// protected 判断条目是否受保护：被钉住且仍在 TTL 内。
func (p EvictionPolicy) protected(e *types.Entry) bool {
	if !e.Pinned {
		return false
	}
	if e.Expires == "" {
		return false
	}
	return !clockExpired(p.now, e.Expires)
}

// rank 给候选打分，分数越小越优先淘汰。
func (p EvictionPolicy) rank(e *types.Entry) int {
	score := int(e.Generation) * -1
	if clockExpired(p.now, e.Expires) {
		score -= 1 << 30
	}
	score -= int(e.Hits)
	return score
}

func clockExpired(now, expires string) bool {
	if expires == "" || now == "" {
		return false
	}
	return now > expires
}
