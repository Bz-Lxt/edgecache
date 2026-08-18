package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/types"
)

// BatchPut 批量写值到 L1，返回成功条数；单条取消会中断剩余。
func (e *Engine) BatchPut(ctx context.Context, items []PutItem) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	n := 0
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return n, types.ErrCanceled
		}
		if _, err := e.Put(ctx, it.Key, it.Value, it.TTL); err != nil {
			e.recordErr(types.OpPut, it.Key, types.LayerL1, err)
			return n, err
		}
		n++
	}
	return n, nil
}

// PutItem 是批量写入的单元。
type PutItem struct {
	Key   string
	Value []byte
	TTL   int
}

// BatchGet 批量取值，返回命中与未命中两类。
func (e *Engine) BatchGet(ctx context.Context, keys []string) (hits []types.Entry, misses []string, err error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, types.ErrCanceled
	}
	for _, k := range keys {
		if err := ctx.Err(); err != nil {
			return hits, misses, types.ErrCanceled
		}
		ent, gerr := e.Get(ctx, k)
		if gerr != nil {
			misses = append(misses, k)
			continue
		}
		hits = append(hits, ent)
	}
	return hits, misses, nil
}

// BatchInvalidate 批量失效。
func (e *Engine) BatchInvalidate(ctx context.Context, keys []string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	n := 0
	for _, k := range keys {
		if err := e.Invalidate(ctx, k); err == nil {
			n++
		}
	}
	return n, nil
}

// Checkpoint 推进世代并截断 WAL 前缀，落一条检查点记录。
func (e *Engine) Checkpoint(ctx context.Context, note string) (uint64, error) {
	g, err := e.BumpGeneration(ctx, note)
	if err != nil {
		return 0, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.journal.TruncatePrefix(g); err != nil {
		return g, err
	}
	e.book.Record("checkpoint", "", clock.Format(e.clk.Now()), 0, note)
	return g, nil
}

// Purge 清空全部缓存与段文件，保留 schema，用于测试与运维复位。
func (e *Engine) Purge(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.l1 = map[string]*types.Entry{}
	if _, err := e.db.SQL().ExecContext(context.Background(), `DELETE FROM entries`); err != nil {
		return err
	}
	if err := e.seg.Purge(); err != nil {
		return err
	}
	e.quota.Reset()
	e.metric.Add("purge", 1)
	return nil
}
