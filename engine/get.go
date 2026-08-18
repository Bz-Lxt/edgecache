package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/policy"
	"github.com/Bz-Lxt/edgecache/segment"
	"github.com/Bz-Lxt/edgecache/types"
)

// Get 按 L1 -> L2 -> 回源的顺序取值，回源命中时回填到 L1。
func (e *Engine) Get(ctx context.Context, key string) (types.Entry, error) {
	if err := ctx.Err(); err != nil {
		return types.Entry{}, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if ent, ok := e.l1[key]; ok {
		if e.ttl.IsExpired(*ent) {
			e.removeLocked(key, types.OpEvict)
			// fall through to L2 / origin
		} else {
			ent.Hits++
			_ = e.db.TouchEntry(context.Background(), key, clock.Format(e.clk.Now()), ent.Hits)
			return types.CloneEntry(*ent), nil
		}
	}
	// L2：从 SQLite 取元数据，按层取值
	ent, err := e.db.GetEntry(context.Background(), key)
	if err == nil {
		if e.ttl.IsExpired(ent) {
			e.removeLocked(key, types.OpEvict)
			// fall through to origin
		} else {
			val, gerr := e.readValue(ent)
			if gerr != nil {
				return types.Entry{}, gerr
			}
			out := ent
			out.Value = val
			if ent.Layer == types.LayerL1 {
				// L1 条目可能未装入内存，命中时重新挂回 L1
				cp := out
				e.l1[key] = &cp
			}
			out.Hits++
			_ = e.db.TouchEntry(context.Background(), key, clock.Format(e.clk.Now()), out.Hits)
			return types.CloneEntry(out), nil
		}
	}
	// 回源
	if e.org == nil {
		return types.Entry{}, types.ErrNotFound
	}
	body, ferr := e.org.Fetch(ctx, key)
	if ferr != nil {
		return types.Entry{}, ferr
	}
	got, perr := e.putLocked(ctx, key, body, 0, types.LayerL1)
	if perr != nil {
		return types.Entry{}, perr
	}
	e.events.Publish(eventOf("get_backfill", key, e.clk))
	return got, nil
}

// readValue 按层取值：L1 从条目取，L2 从段文件取并校验完整性。
func (e *Engine) readValue(ent types.Entry) ([]byte, error) {
	if ent.Layer == types.LayerL2 {
		body, err := e.seg.Get(ent.Key)
		if err != nil {
			return nil, err
		}
		return body, nil
	}
	return ent.Value, nil
}

// removeLocked 删除一个键的全部痕迹：内存、SQLite、L2 段文件，并补一条 WAL。
func (e *Engine) removeLocked(key, op string) {
	if ent, ok := e.l1[key]; ok && ent.Segment != "" {
		_ = e.seg.Delete(key)
	}
	if ent, err := e.db.GetEntry(context.Background(), key); err == nil && ent.Segment != "" {
		_ = e.seg.Delete(key)
	}
	delete(e.l1, key)
	_ = e.db.DeleteEntry(context.Background(), key)
	_ = e.appendWrite(op, keyBody{Key: key}, clock.Format(e.clk.Now()))
}

// pickEvictLocked 从 L1 中挑一个可淘汰键，跳过仍受保护（Pinned 且在 TTL 内）的条目。
func (e *Engine) pickEvictLocked() (string, bool) {
	pol := policy.NewEviction(clock.Format(e.clk.Now()))
	items := make([]types.Entry, 0, len(e.l1))
	for _, ent := range e.l1 {
		items = append(items, *ent)
	}
	return pol.Select(items)
}

// emptyBytes 返回一个非 nil 的空字节切片，满足 SQLite NOT NULL。
func emptyBytes() []byte { return []byte{} }

var _ = segment.Name // 保留 segment 依赖，便于后续按需扩展
