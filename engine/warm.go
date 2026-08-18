package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/origin"
	"github.com/Bz-Lxt/edgecache/types"
)

// Warm 预热一批键：对每个键回源取值并回填到 L1，跳过已缓存且未过期的键。
func (e *Engine) Warm(ctx context.Context, keys []string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	if e.org == nil {
		return 0, types.ErrOrigin
	}
	warmed := 0
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return warmed, types.ErrCanceled
		}
		if !types.ValidKey(key) {
			continue
		}
		// 已缓存且未过期则跳过
		if ent, err := e.db.GetEntry(context.Background(), key); err == nil && !e.ttl.IsExpired(ent) {
			continue
		}
		body, ferr := e.org.Fetch(ctx, key)
		if ferr != nil {
			e.recordErr(types.OpWarm, key, types.LayerOrigin, ferr)
			continue
		}
		if _, err := e.Put(ctx, key, body, 0); err != nil {
			e.recordErr(types.OpWarm, key, types.LayerL1, err)
			continue
		}
		warmed++
		e.events.Publish(eventOf(types.OpWarm, key, e.clk))
	}
	e.metric.Add(types.OpWarm, int64(warmed))
	return warmed, nil
}

// WarmAll 对本地回源目录下的全部键执行预热，返回成功条数。
func (e *Engine) WarmAll(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	local, ok := e.org.(*origin.Local)
	if !ok {
		return 0, types.ErrOrigin
	}
	keys, err := local.Keys(ctx)
	if err != nil {
		return 0, err
	}
	return e.Warm(ctx, keys)
}

var _ = clock.Format
