package policy

import (
	"container/list"
	"sync"
)

// LFUCache 是线程安全的最低频率使用缓存，按访问频次淘汰，频次相同按 FIFO。
// 适合做回源结果或摘要到条目的二级缓存，补齐 LRU 只看时序的盲区。
type LFUCache struct {
	mu     sync.Mutex
	cap    int
	m      map[string]*lfuEntry
	freqs  map[uint64]*list.List
	nodes  map[*lfuEntry]*list.Element
	min    uint64
	size   int
}

type lfuEntry struct {
	key   string
	val   any
	freq  uint64
}

// NewLFU 构造一个容量为 cap 的 LFU 缓存，非正按 64。
func NewLFU(cap int) *LFUCache {
	if cap <= 0 {
		cap = 64
	}
	return &LFUCache{
		cap:   cap,
		m:     map[string]*lfuEntry{},
		freqs: map[uint64]*list.List{},
		nodes: map[*lfuEntry]*list.Element{},
	}
}

// Get 取值，命中时频次加一并搬到更高频次桶。
func (c *LFUCache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok {
		return nil, false
	}
	c.bump(e)
	return e.val, true
}

// Set 写入；容量超限则淘汰最低频次桶里最旧的项。
func (c *LFUCache) Set(key string, val any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.m[key]; ok {
		e.val = val
		c.bump(e)
		return
	}
	if c.size >= c.cap {
		c.evict()
	}
	e := &lfuEntry{key: key, val: val, freq: 1}
	c.m[key] = e
	c.pushBucket(1, e)
	if c.min == 0 {
		c.min = 1
	}
	c.size++
}

// Delete 显式删除一个键，返回是否命中。
func (c *LFUCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok {
		return false
	}
	c.detach(e)
	delete(c.m, key)
	c.size--
	return true
}

// Len 返回当前条数。
func (c *LFUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.size
}

// Clear 清空全部条目。
func (c *LFUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]*lfuEntry{}
	c.freqs = map[uint64]*list.List{}
	c.nodes = map[*lfuEntry]*list.Element{}
	c.min = 0
	c.size = 0
}

// Freq 返回某键当前频次，未命中返回 0。
func (c *LFUCache) Freq(key string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok {
		return 0
	}
	return e.freq
}

// bump 把命中的条目频次加一，搬到下一频次桶。
func (c *LFUCache) bump(e *lfuEntry) {
	old := e.freq
	c.detach(e)
	e.freq = old + 1
	c.pushBucket(e.freq, e)
}

// pushBucket 把条目挂到指定频次桶尾部。
func (c *LFUCache) pushBucket(freq uint64, e *lfuEntry) {
	lst, ok := c.freqs[freq]
	if !ok {
		lst = list.New()
		c.freqs[freq] = lst
	}
	c.nodes[e] = lst.PushBack(e)
}

// detach 把条目从当前频次桶摘掉，并清理空桶。
func (c *LFUCache) detach(e *lfuEntry) {
	el, ok := c.nodes[e]
	if !ok {
		return
	}
	lst := c.freqs[e.freq]
	lst.Remove(el)
	delete(c.nodes, e)
	if lst.Len() == 0 {
		delete(c.freqs, e.freq)
		if c.min == e.freq {
			c.min = 0
		}
	}
}

// evict 淘汰最低频次桶里最旧的项。
func (c *LFUCache) evict() {
	freq := c.minFreq()
	lst, ok := c.freqs[freq]
	if !ok || lst.Len() == 0 {
		// 桶表被外部清理过的兜底：从任意最低桶取
		for f, l := range c.freqs {
			if l.Len() > 0 {
				freq = f
				lst = l
				break
			}
		}
	}
	if lst == nil || lst.Len() == 0 {
		return
	}
	front := lst.Front()
	if front == nil {
		return
	}
	e := front.Value.(*lfuEntry)
	c.detach(e)
	delete(c.m, e.key)
	c.size--
}

// minFreq 返回当前最低非空频次桶号。
func (c *LFUCache) minFreq() uint64 {
	if c.min != 0 {
		if lst, ok := c.freqs[c.min]; ok && lst.Len() > 0 {
			return c.min
		}
	}
	var f uint64
	for k, lst := range c.freqs {
		if lst.Len() > 0 && (f == 0 || k < f) {
			f = k
		}
	}
	c.min = f
	return f
}

// Keys 返回全部键，频次升序、同频次按入桶序。
func (c *LFUCache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, c.size)
	for freq := uint64(1); freq > 0; freq++ {
		lst, ok := c.freqs[freq]
		if !ok {
			if freq > c.maxFreq() {
				break
			}
			continue
		}
		for el := lst.Front(); el != nil; el = el.Next() {
			out = append(out, el.Value.(*lfuEntry).key)
		}
		if freq >= c.maxFreq() {
			break
		}
	}
	return out
}

// maxFreq 返回当前最高非空频次桶号。
func (c *LFUCache) maxFreq() uint64 {
	var f uint64
	for k, lst := range c.freqs {
		if lst.Len() > 0 && k > f {
			f = k
		}
	}
	return f
}
