package ledger

import (
	"sync"

	"github.com/Bz-Lxt/edgecache/types"
)

// Entry 是审计账本里的一条记录。
type Entry struct {
	Seq   uint64 `json:"seq"`
	Op    string `json:"op"`
	Key   string `json:"key"`
	Stamp string `json:"stamp"`
	Layer int    `json:"layer"`
	Note  string `json:"note"`
}

// Ledger 是固定容量的环形审计账本。
type Ledger struct {
	mu   sync.Mutex
	cap  int
	buf  []Entry
	head int
	seq  uint64
}

// New 构造一个容量为 cap 的账本，过小按 64。
func New(cap int) *Ledger {
	if cap < 4 {
		cap = 64
	}
	return &Ledger{cap: cap, buf: make([]Entry, 0, cap)}
}

// Record 追加一条审计记录，返回其序号。
func (l *Ledger) Record(op string, key, stamp string, layer int, note string) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seq++
	e := Entry{Seq: l.seq, Op: op, Key: key, Stamp: stamp, Layer: layer, Note: note}
	if len(l.buf) < l.cap {
		l.buf = append(l.buf, e)
		return l.seq
	}
	l.buf[l.head] = e
	l.head = (l.head + 1) % l.cap
	return l.seq
}

// List 返回按序号排列的副本。
func (l *Ledger) List() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.buf) < l.cap {
		out := make([]Entry, len(l.buf))
		copy(out, l.buf)
		return out
	}
	out := make([]Entry, 0, l.cap)
	out = append(out, l.buf[l.head:]...)
	out = append(out, l.buf[:l.head]...)
	return out
}

// FromErrors 把最近错误转成账本条目。
func FromErrors(errs []types.LayerError) []Entry {
	out := make([]Entry, 0, len(errs))
	for _, e := range errs {
		out = append(out, Entry{Op: e.Op, Key: e.Key, Stamp: e.Stamp, Layer: e.Layer, Note: e.Reason})
	}
	return out
}
