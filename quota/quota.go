package quota

import "sync"

// Counter 是带上限的令牌计数器，用于 L1 容量准入。
type Counter struct {
	mu    sync.Mutex
	limit int
	used  int
}

// New 构造一个容量为 limit 的计数器，非正按 1024。
func New(limit int) *Counter {
	if limit <= 0 {
		limit = 1024
	}
	return &Counter{limit: limit}
}

// Acquire 在未满时占一个名额，返回是否成功。
func (c *Counter) Acquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= c.limit {
		return false
	}
	c.used++
	return true
}

// Release 归还一个名额。
func (c *Counter) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used > 0 {
		c.used--
	}
}

// Used 返回当前已用名额。
func (c *Counter) Used() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}

// Limit 返回容量上限。
func (c *Counter) Limit() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit
}

// Reset 把已用清零。
func (c *Counter) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.used = 0
}
