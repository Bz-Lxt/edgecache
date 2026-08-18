package origin

import (
	"context"
	"sync"

	"github.com/Bz-Lxt/edgecache/types"
)

// Multiplexer 把多个回源串成链：按顺序尝试，第一个命中即返回。
type Multiplexer struct {
	sources []Origin
}

// NewMux 构造一个回源链。
func NewMux(sources ...Origin) *Multiplexer {
	return &Multiplexer{sources: sources}
}

// Name 返回链上各源名拼接。
func (m *Multiplexer) Name() string {
	out := "mux{"
	for i, s := range m.sources {
		if i > 0 {
			out += ","
		}
		out += s.Name()
	}
	return out + "}"
}

// Fetch 依次尝试各源，命中即返回；全未命中返回最后一个错误或 ErrNotFound。
func (m *Multiplexer) Fetch(ctx context.Context, key string) ([]byte, error) {
	var last error
	for _, s := range m.sources {
		if err := ctx.Err(); err != nil {
			return nil, types.ErrCanceled
		}
		body, err := s.Fetch(ctx, key)
		if err == nil {
			return body, nil
		}
		last = err
	}
	if last == nil {
		last = types.ErrNotFound
	}
	return nil, last
}

// Exists 任一源命中即为 true。
func (m *Multiplexer) Exists(ctx context.Context, key string) bool {
	for _, s := range m.sources {
		if s.Exists(ctx, key) {
			return true
		}
	}
	return false
}

// Add 往链尾追加一个源。
func (m *Multiplexer) Add(s Origin) {
	m.sources = append(m.sources, s)
}

// Len 返回源数量。
func (m *Multiplexer) Len() int { return len(m.sources) }

// Cached 在另一个回源前加一层内存缓存，避免重复回源。
type Cached struct {
	inner Origin
	mu    sync.Mutex
	m     map[string]cachedValue
}

type cachedValue struct {
	body []byte
	ok   bool
}

// NewCached 包装一个回源，附加内存层。
func NewCached(inner Origin) *Cached {
	return &Cached{inner: inner, m: map[string]cachedValue{}}
}

// Name 返回包装后的标识。
func (c *Cached) Name() string { return "cached(" + c.inner.Name() + ")" }

// Fetch 先查内存层，未命中再回源并缓存结果（含未命中）。
func (c *Cached) Fetch(ctx context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	v, hit := c.m[key]
	c.mu.Unlock()
	if hit {
		if !v.ok {
			return nil, types.ErrNotFound
		}
		out := make([]byte, len(v.body))
		copy(out, v.body)
		return out, nil
	}
	body, err := c.inner.Fetch(ctx, key)
	c.mu.Lock()
	c.m[key] = cachedValue{body: body, ok: err == nil}
	c.mu.Unlock()
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(body))
	copy(out, body)
	return out, nil
}

// Exists 走底层回源。
func (c *Cached) Exists(ctx context.Context, key string) bool {
	return c.inner.Exists(ctx, key)
}

// Drop 丢弃一个键的缓存，便于源更新后强制回源。
func (c *Cached) Drop(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, key)
}

// Size 返回内存层缓存的键数。
func (c *Cached) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.m)
}
