package engine

import (
	"context"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/types"
)

// Evict 按容量与世代淘汰 L1 中多余的条目，仍处于 TTL 内且被钉住的键不会被淘汰。
func (e *Engine) Evict(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	evicted := 0
	for len(e.l1) > e.l1Cap {
		key, ok := e.pickEvictLocked()
		if !ok {
			break
		}
		e.removeLocked(key, types.OpEvict)
		evicted++
	}
	e.metric.Add(types.OpEvict, int64(evicted))
	if evicted > 0 {
		e.events.Publish(eventOf(types.OpEvict, "", e.clk))
	}
	return evicted, nil
}

// ForceEvict 无视容量上限之外的限制，强制把所有已过期条目清理掉，返回清理条数。
func (e *Engine) ForceEvict(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	evicted := 0
	for key, ent := range e.l1 {
		if e.ttl.IsExpired(*ent) {
			e.removeLocked(key, types.OpEvict)
			evicted++
		}
	}
	e.metric.Add("force_evict", int64(evicted))
	return evicted, nil
}

// Pin 把一个键钉住，使 Evict 不会在 TTL 内淘汰它。
func (e *Engine) Pin(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.pinLocked(key, true)
}

// Unpin 解除钉住。
func (e *Engine) Unpin(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.pinLocked(key, false)
}

func (e *Engine) pinLocked(key string, on bool) error {
	ent, err := e.db.GetEntry(context.Background(), key)
	if err != nil {
		return err
	}
	ent.Pinned = on
	ent.Updated = clock.Format(e.clk.Now())
	if err := e.db.PutEntry(context.Background(), ent); err != nil {
		return err
	}
	if cp, ok := e.l1[key]; ok {
		cp.Pinned = on
		cp.Updated = ent.Updated
	}
	return nil
}
