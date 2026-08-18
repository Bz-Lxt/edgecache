package cursor

import (
	"context"

	"github.com/Bz-Lxt/edgecache/types"
)

// Cursor 是条目迭代游标，用于运维页分页列表。
type Cursor struct {
	items []types.Summary
	pos   int
}

// New 把摘要切片包成游标。
func New(items []types.Summary) *Cursor {
	return &Cursor{items: items}
}

// HasNext 判断是否还有下一条。
func (c *Cursor) HasNext() bool { return c.pos < len(c.items) }

// Next 返回下一条与是否成功。
func (c *Cursor) Next() (types.Summary, bool) {
	if !c.HasNext() {
		return types.Summary{}, false
	}
	v := c.items[c.pos]
	c.pos++
	return v, true
}

// Len 返回游标内总条数。
func (c *Cursor) Len() int { return len(c.items) }

// Drain 在 ctx 未取消前取出剩余条目。
func (c *Cursor) Drain(ctx context.Context) []types.Summary {
	out := make([]types.Summary, 0, len(c.items)-c.pos)
	for c.HasNext() {
		if err := ctx.Err(); err != nil {
			break
		}
		v, ok := c.Next()
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// Page 返回从 offset 起、最多 n 条的子集，便于运维页分页。
func (c *Cursor) Page(offset, n int) []types.Summary {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(c.items) {
		return nil
	}
	if n <= 0 || offset+n > len(c.items) {
		n = len(c.items) - offset
	}
	out := make([]types.Summary, n)
	copy(out, c.items[offset:offset+n])
	return out
}
