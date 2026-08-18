package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/cursor"
	"github.com/Bz-Lxt/edgecache/event"
	"github.com/Bz-Lxt/edgecache/types"
)

// Summary 返回所有缓存条目的摘要，便于运维页列表视图。
func (e *Engine) Summary(ctx context.Context) ([]types.Summary, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ents, err := e.db.ListEntries(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]types.Summary, 0, len(ents))
	for _, ent := range ents {
		s := types.FromEntry(ent)
		if ent.Layer == types.LayerL2 {
			if body, err := e.seg.Get(ent.Key); err == nil {
				s.Bytes = len(body)
			}
		}
		out = append(out, s)
	}
	return out, nil
}

// Cursor 返回按命中数排序的游标，便于运维页分页。
func (e *Engine) Cursor(ctx context.Context) (*cursor.Cursor, error) {
	items, err := e.Summary(ctx)
	if err != nil {
		return nil, err
	}
	return cursor.New(cursor.SortByHits(items)), nil
}

// Errors 返回最近 limit 条错误，供运维页「最近错误」视图。
func (e *Engine) Errors(ctx context.Context, limit int) ([]types.LayerError, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.db.RecentErrors(context.Background(), limit)
}

// Events 返回最近事件。
func (e *Engine) Events() []event.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.events.List()
}

// Stats 返回运行态统计。
func (e *Engine) Stats() types.Stats {
	e.mu.Lock()
	defer e.mu.Unlock()
	l2, _ := e.seg.Size()
	return types.Stats{
		L1Size:     len(e.l1),
		L2Size:     int(l2),
		Capacity:   e.l1Cap,
		Generation: e.gen.Current(),
		Counters:   e.metric.Snapshot(),
	}
}

// Generation 返回当前世代号。
func (e *Engine) Generation() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.gen.Current()
}

// BumpGeneration 推进到下一代并落库。
func (e *Engine) BumpGeneration(ctx context.Context, note string) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	g := e.gen.Bump()
	if err := e.db.PutGeneration(context.Background(), int64(g), clock.Format(e.clk.Now()), note); err != nil {
		return 0, err
	}
	return g, nil
}

// eventOf 把一次操作的事件组装出来。
func eventOf(op, key string, clk clock.Clock) event.Event {
	return event.Event{Kind: op, Key: key, Stamp: clock.Format(clk.Now())}
}
