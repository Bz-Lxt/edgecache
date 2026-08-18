package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/event"
	"github.com/Bz-Lxt/edgecache/ledger"
	"github.com/Bz-Lxt/edgecache/types"
	"github.com/Bz-Lxt/edgecache/wal"
)

// Snapshot 把当前全部条目序列化为 JSON，便于导出与备份。
func (e *Engine) Snapshot(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	ents, err := e.db.ListEntries(context.Background())
	if err != nil {
		return nil, err
	}
	return json.Marshal(ents)
}

// WALSummary 返回 WAL 文件的动作直方图与总条数。
func (e *Engine) WALSummary() (map[string]int, int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return wal.Summarize(e.journal.Path())
}

// Events returns the most recent events up to n.
func (e *Engine) RecentEvents(n int) []event.Event {
	all := e.Events()
	if n <= 0 || n >= len(all) {
		return all
	}
	return all[len(all)-n:]
}

// ResetCounters 清零全部计数器。
func (e *Engine) ResetCounters() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.metric.Reset()
}

// SetMeta 写入一条自定义元数据并记进账本。
func (e *Engine) SetMeta(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.db.SetMeta(context.Background(), key, value); err != nil {
		return err
	}
	e.book.Record("meta", key, clock.Format(e.clk.Now()), 0, value)
	return nil
}

// Meta 读取一条元数据。
func (e *Engine) Meta(ctx context.Context, key string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.db.Meta(context.Background(), key)
}

// LedgerList 返回审计账本条目。
func (e *Engine) LedgerList() []ledgerEntry {
	e.mu.Lock()
	defer e.mu.Unlock()
	items := e.book.List()
	out := make([]ledgerEntry, len(items))
	for i, it := range items {
		out[i] = ledgerEntry(it)
	}
	return out
}

// ledgerEntry 是对外暴露的账本条目别名。
type ledgerEntry = ledger.Entry
