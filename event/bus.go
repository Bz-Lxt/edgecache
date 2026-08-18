package event

import "sync"

// Event 是一条操作事件，供运维页审计与最近错误视图。
type Event struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Key  string `json:"key"`
	Note string `json:"note"`
	Stamp string `json:"stamp"`
}

// Bus 是固定容量的环形事件缓冲。
type Bus struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
}

// New 构造一个容量为 cap 的环形总线；过小按 64 处理。
func New(cap int) *Bus {
	if cap < 4 {
		cap = 64
	}
	return &Bus{cap: cap, buf: make([]Event, 0, cap)}
}

// Publish 追加一条事件，缓冲满后按环形覆盖最旧。
func (b *Bus) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List 返回按时间顺序的事件副本。
func (b *Bus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[b.head:]...)
	out = append(out, b.buf[:b.head]...)
	return out
}

// Len 返回当前事件条数。
func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}
