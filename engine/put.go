package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/digest"
	"github.com/Bz-Lxt/edgecache/types"
)

// Put 把键值写入 L1 并持久化，ttl 为秒，非正表示永不过期。
func (e *Engine) Put(ctx context.Context, key string, value []byte, ttl int) (types.Entry, error) {
	if err := ctx.Err(); err != nil {
		return types.Entry{}, types.ErrCanceled
	}
	if !types.ValidKey(key) {
		return types.Entry{}, types.ErrInvalid
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.putLocked(ctx, key, value, ttl, types.LayerL1)
}

// PutLayer 把键值写入指定层级（L1 或 L2）。
func (e *Engine) PutLayer(ctx context.Context, key string, value []byte, ttl, layer int) (types.Entry, error) {
	if err := ctx.Err(); err != nil {
		return types.Entry{}, types.ErrCanceled
	}
	if !types.ValidKey(key) {
		return types.Entry{}, types.ErrInvalid
	}
	if layer != types.LayerL1 && layer != types.LayerL2 {
		return types.Entry{}, types.ErrLayer
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.putLocked(ctx, key, value, ttl, layer)
}

// putLocked 假定已持锁，完成一次跨层写入：WAL -> 段文件 -> SQLite -> 内存。
// 持久化使用后台上下文，避免调用方取消在 WAL 与 SQLite 之间留下半提交记录。
func (e *Engine) putLocked(ctx context.Context, key string, value []byte, ttl, layer int) (types.Entry, error) {
	now := e.clk.Now()
	stamp := clock.Format(now)
	etag := digest.Sum(value)
	ent := types.Entry{
		Key:        key,
		Value:      value,
		Layer:      layer,
		TTL:        ttl,
		Expires:    e.ttl.Expiry(ttl),
		Created:    stamp,
		Updated:    stamp,
		Hits:       0,
		Generation: e.gen.Current(),
		Pinned:     false,
		ETag:       etag,
		Segment:    "",
	}
	// 先把值落盘到 L2 段文件，再写 WAL 与 SQLite，避免先登记后缺值。
	if layer == types.LayerL2 {
		name, err := e.seg.Put(key, value)
		if err != nil {
			e.recordErr(types.OpPutLayer, key, layer, err)
			return types.Entry{}, err
		}
		ent.Segment = name
		ent.Value = emptyBytes() // L2 条目的值只存在段文件里，SQLite 存空字节占位
	}
	if err := e.appendWrite(types.OpPut, ent, stamp); err != nil {
		e.recordErr(types.OpPut, key, layer, err)
		return types.Entry{}, err
	}
	if err := e.db.PutEntry(context.Background(), ent); err != nil {
		e.recordErr(types.OpPut, key, layer, err)
		return types.Entry{}, err
	}
	if layer == types.LayerL1 {
		cp := ent
		e.l1[key] = &cp
	}
	e.quota.Acquire()
	e.metric.Add(types.OpPut, 1)
	e.events.Publish(eventOf(types.OpPut, key, e.clk))
	e.book.Record(types.OpPut, key, stamp, layer, "")
	return types.CloneEntry(ent), nil
}

// recordErr 把一次写失败记进最近错误表与事件总线。
func (e *Engine) recordErr(op, key string, layer int, err error) {
	_ = e.db.PutError(context.Background(), types.LayerError{
		Stamp:  clock.Format(e.clk.Now()),
		Op:     op,
		Key:    key,
		Layer:  layer,
		Reason: types.FormatReason(err),
	})
	e.events.Publish(eventOf(op, key, e.clk))
	e.metric.Add("errors", 1)
}
