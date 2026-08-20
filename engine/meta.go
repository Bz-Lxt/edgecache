package engine

import (
	"context"
	"strconv"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/types"
)

// IncrMeta 把一个 meta 计数器原子地加 delta 并返回新值；键不存在时按 0 起算。
// 整个读-改-写串在引擎互斥锁内，保证并发调用互不覆盖。写路径同时追加一条
// WAL 审计记录，使增量在重放时可见。
func (e *Engine) IncrMeta(ctx context.Context, key string, delta int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	if !types.ValidKey(key) {
		return 0, types.ErrInvalid
	}
	// 整个读-改-写串在引擎互斥锁内，保证并发调用互不覆盖。
	// 若不加锁，读到的 cur 与写回的新值之间会被并发请求插入，
	// 导致后写覆盖前写、增量被丢。
	e.mu.Lock()
	defer e.mu.Unlock()
	cur, err := e.db.Meta(context.Background(), key)
	if err != nil {
		return 0, err
	}
	n := int64(0)
	if cur != "" {
		if v, perr := strconv.ParseInt(cur, 10, 64); perr == nil {
			n = v
		}
	}
	n += delta
	if err := e.appendWrite("meta_incr", keyBody{Key: key}, clock.Format(e.clk.Now())); err != nil {
		return 0, err
	}
	if err := e.db.SetMeta(context.Background(), key, strconv.FormatInt(n, 10)); err != nil {
		return 0, err
	}
	e.book.Record("meta", key, clock.Format(e.clk.Now()), 0, strconv.FormatInt(n, 10))
	return n, nil
}
