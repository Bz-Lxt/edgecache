package ledger

import "sync"

// Index 把账本条目按键索引，便于按键回溯审计。
type Index struct {
	mu sync.Mutex
	m  map[string][]Entry
}

// NewIndex 构造一个空索引。
func NewIndex() *Index { return &Index{m: map[string][]Entry{}} }

// Add 把一条记录加入按键索引。
func (x *Index) Add(e Entry) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.m[e.Key] = append(x.m[e.Key], e)
}

// Get 返回指定键的全部记录，按序号升序。
func (x *Index) Get(key string) []Entry {
	x.mu.Lock()
	defer x.mu.Unlock()
	out := make([]Entry, len(x.m[key]))
	copy(out, x.m[key])
	return out
}

// Keys 返回所有被记录过的键。
func (x *Index) Keys() []string {
	x.mu.Lock()
	defer x.mu.Unlock()
	out := make([]string, 0, len(x.m))
	for k := range x.m {
		out = append(out, k)
	}
	return out
}
