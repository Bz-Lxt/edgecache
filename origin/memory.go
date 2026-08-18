package origin

import (
	"context"

	"github.com/Bz-Lxt/edgecache/types"
)

// Memory 是内存回源，用于不需要落盘的测试。
type Memory struct {
	m map[string][]byte
}

// NewMemory 构造一个空内存回源。
func NewMemory() *Memory { return &Memory{m: map[string][]byte{}} }

// Name 返回回源标识。
func (m *Memory) Name() string { return "memory" }

// Set 写入键值。
func (m *Memory) Set(key string, body []byte) {
	v := make([]byte, len(body))
	copy(v, body)
	m.m[key] = v
}

// Fetch 读取键值，缺失返回 ErrNotFound。
func (m *Memory) Fetch(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	v, ok := m.m[key]
	if !ok {
		return nil, types.ErrNotFound
	}
	out := make([]byte, len(v))
	copy(out, v)
	return out, nil
}

// Exists 判断键是否存在。
func (m *Memory) Exists(ctx context.Context, key string) bool {
	_, ok := m.m[key]
	return ok
}

// Keys 返回全部键。
func (m *Memory) Keys() []string {
	out := make([]string, 0, len(m.m))
	for k := range m.m {
		out = append(out, k)
	}
	return out
}

// Len 返回键数。
func (m *Memory) Len() int { return len(m.m) }
