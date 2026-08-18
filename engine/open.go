package engine

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/config"
	"github.com/Bz-Lxt/edgecache/event"
	"github.com/Bz-Lxt/edgecache/ledger"
	"github.com/Bz-Lxt/edgecache/metric"
	"github.com/Bz-Lxt/edgecache/origin"
	"github.com/Bz-Lxt/edgecache/policy"
	"github.com/Bz-Lxt/edgecache/quota"
	"github.com/Bz-Lxt/edgecache/segment"
	"github.com/Bz-Lxt/edgecache/store"
	"github.com/Bz-Lxt/edgecache/types"
	"github.com/Bz-Lxt/edgecache/wal"
)

// Engine 是分层缓存领域引擎，组合内存 L1、文件段 L2、回源与持久化。
type Engine struct {
	mu     sync.Mutex
	cfg    config.Config
	db     *store.DB
	journal *wal.Journal
	seg    *segment.Store
	org    origin.Origin
	clk    clock.Clock
	ttl    policy.TTLPolicy
	gen    *policy.GenerationTracker
	quota  *quota.Counter
	metric *metric.Counters
	events *event.Bus
	book   *ledger.Ledger
	l1     map[string]*types.Entry
	l1Cap  int
	closed bool
}

// Open 按 cfg 打开一个引擎：建好 l1/l2 目录、SQLite 与 WAL，并重放日志恢复状态。
func Open(cfg config.Config) (*Engine, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	if err := os.MkdirAll(filepath.Join(cfg.Dir, "l1"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(cfg.Dir, "l2"), 0o755); err != nil {
		return nil, err
	}
	db, err := store.Open(filepath.Join(cfg.Dir, "cache.sqlite"), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(filepath.Join(cfg.Dir, "cache.wal"))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	var org origin.Origin
	if cfg.Origin != "" {
		org = origin.NewLocal(cfg.Origin)
	}
	e := &Engine{
		cfg: cfg, db: db, journal: j,
		seg: segment.NewStore(filepath.Join(cfg.Dir, "l2")),
		org: org, clk: clk,
		ttl: policy.NewTTL(clk), gen: policy.NewGen(),
		quota: quota.New(cfg.L1Cap), metric: metric.New(),
		events: event.New(256), book: ledger.New(256),
		l1: map[string]*types.Entry{}, l1Cap: cfg.L1Cap,
	}
	if err := e.replay(); err != nil {
		_ = e.Close()
		return nil, err
	}
	if err := e.loadL1(context.Background()); err != nil {
		_ = e.Close()
		return nil, err
	}
	return e, nil
}

// Close 关闭 WAL 与数据库。
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	_ = e.journal.Close()
	return e.db.Close()
}

// Clock 返回引擎使用的业务时钟。
func (e *Engine) Clock() clock.Clock { return e.clk }

// Config 返回归一化后的运行配置。
func (e *Engine) Config() config.Config { return e.cfg }

// SegmentStore 返回 L2 段仓库，供运维页查询。
func (e *Engine) SegmentStore() *segment.Store { return e.seg }

// replay 重放 WAL：把每条写记录幂等地落到 SQLite，使最后一次成功提交在重开后可见。
func (e *Engine) replay() error {
	recs, err := wal.ReplayFile(e.journal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		switch rec.Op {
		case types.OpPut, types.OpPutLayer:
			var ent types.Entry
			if err := json.Unmarshal(rec.Body, &ent); err != nil {
				return err
			}
			if err := e.db.PutEntry(ctx, ent); err != nil {
				return err
			}
			e.gen.Adopt(ent.Generation)
		case types.OpInvalidate, types.OpEvict:
			var b keyBody
			if err := json.Unmarshal(rec.Body, &b); err != nil {
				return err
			}
			if ent, err := e.db.GetEntry(ctx, b.Key); err == nil && ent.Segment != "" {
				_ = e.seg.Delete(b.Key)
			}
			_ = e.db.DeleteEntry(ctx, b.Key)
		}
	}
	return nil
}

// loadL1 重放后把最近 l1Cap 条 L1 条目装回内存。
func (e *Engine) loadL1(ctx context.Context) error {
	ents, err := e.db.ListEntries(ctx)
	if err != nil {
		return err
	}
	var l1 []types.Entry
	for _, ent := range ents {
		if ent.Layer == types.LayerL1 {
			l1 = append(l1, ent)
		}
	}
	if len(l1) > e.l1Cap {
		l1 = l1[len(l1)-e.l1Cap:]
	}
	for i := range l1 {
		cp := l1[i]
		e.l1[cp.Key] = &cp
	}
	if cur, err := e.db.CurrentGeneration(ctx); err == nil {
		e.gen.Adopt(cur)
	}
	return nil
}

// appendWrite 把一条写记录追加到 WAL，使用后台上下文以免被调用方取消打断提交。
func (e *Engine) appendWrite(op string, body any, stamp string) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return e.journal.Append(wal.Record{Op: op, Body: raw, Stamp: stamp})
}

// keyBody 是 Invalidate/Evict 的 WAL 载荷。
type keyBody struct {
	Key string `json:"key"`
}
