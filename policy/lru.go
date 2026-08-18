package policy

import (
	"container/list"
	"sync"
)

// LRUCache 是线程安全的最近最少使用缓存，用于内部小状态缓存。
type LRUCache struct {
	mu    sync.Mutex
	cap   int
	m     map[string]*list.Element
	order *list.List
}

type lruItem struct {
	key string
	val any
}

// NewLRU 构造一个容量为 cap 的 LRU 缓存。
func NewLRU(cap int) *LRUCache {
	if cap <= 0 {
		cap = 64
	}
	return &LRUCache{cap: cap, m: map[string]*list.Element{}, order: list.New()}
}

// Get 取值，命中则前移到队首。
func (c *LRUCache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.m[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*lruItem).val, true
}

// Set 写入；容量超限则淘汰队尾。
func (c *LRUCache) Set(key string, val any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.m[key]; ok {
		el.Value.(*lruItem).val = val
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&lruItem{key: key, val: val})
	c.m[key] = el
	if c.order.Len() > c.cap {
		back := c.order.Back()
		if back != nil {
			item := c.order.Remove(back).(*lruItem)
			delete(c.m, item.key)
		}
	}
}

// Delete 删除一个键。
func (c *LRUCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.m[key]
	if !ok {
		return false
	}
	c.order.Remove(el)
	delete(c.m, key)
	return true
}

// Len 返回当前条数。
func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}

// Clear 清空。
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]*list.Element{}
	c.order = list.New()
}

// Keys 按从最近到最久返回键。
func (c *LRUCache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, c.order.Len())
	for el := c.order.Front(); el != nil; el = el.Next() {
		out = append(out, el.Value.(*lruItem).key)
	}
	return out
}
