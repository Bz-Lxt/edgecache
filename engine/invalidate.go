package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/types"
)

// Invalidate 把一个键在全部层级失效：清内存、删段文件、删 SQLite 行、补 WAL。
func (e *Engine) Invalidate(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	if !types.ValidKey(key) {
		return types.ErrInvalid
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.removeLocked(key, types.OpInvalidate)
	e.metric.Add(types.OpInvalidate, 1)
	e.events.Publish(eventOf(types.OpInvalidate, key, e.clk))
	e.book.Record(types.OpInvalidate, key, clock.Format(e.clk.Now()), 0, "")
	return nil
}

// InvalidateLayer 只失效指定层级：L1 清内存，L2 删段文件并降级。
func (e *Engine) InvalidateLayer(ctx context.Context, key string, layer int) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	if !types.ValidKey(key) {
		return types.ErrInvalid
	}
	if layer != types.LayerL1 && layer != types.LayerL2 {
		return types.ErrLayer
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if layer == types.LayerL1 {
		delete(e.l1, key)
		ent, err := e.db.GetEntry(context.Background(), key)
		if err == nil && ent.Layer == types.LayerL1 {
			// L1 被清后，若段文件仍在则降级为 L2
			if ent.Segment != "" {
				ent.Layer = types.LayerL2
				ent.Updated = clock.Format(e.clk.Now())
				_ = e.db.PutEntry(context.Background(), ent)
			} else {
				_ = e.db.DeleteEntry(context.Background(), key)
			}
		}
	} else {
		ent, err := e.db.GetEntry(context.Background(), key)
		if err == nil && ent.Layer == types.LayerL2 {
			_ = e.seg.Delete(key)
			ent.Segment = ""
			ent.Updated = clock.Format(e.clk.Now())
			_ = e.db.PutEntry(context.Background(), ent)
		}
	}
	_ = e.appendWrite(types.OpInvalidate, keyBody{Key: key}, clock.Format(e.clk.Now()))
	e.metric.Add(types.OpInvalidate, 1)
	e.events.Publish(eventOf(types.OpInvalidate, key, e.clk))
	return nil
}
