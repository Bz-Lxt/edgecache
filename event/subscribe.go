package event

import (
	"context"
	"sync"
	"sync/atomic"
)

// Handler 是订阅者的回调签名，返回 false 表示该订阅者要被移除。
type Handler func(Event) bool

// Dispatcher 在环形缓冲之上叠加发布/订阅：每次 Publish 既落总线又分发给全部订阅者。
// 订阅者按注册顺序同步调用，调用期间不再持锁，避免回调内再 Publish 造成死锁。
type Dispatcher struct {
	mu     sync.Mutex
	subs   map[uint64]Handler
	nextID uint64
	bus    *Bus
}

// NewDispatcher 构造一个绑定总线的分发器。
func NewDispatcher(bus *Bus) *Dispatcher {
	if bus == nil {
		bus = New(64)
	}
	return &Dispatcher{subs: map[uint64]Handler{}, bus: bus}
}

// Subscribe 注册一个订阅者，返回订阅 ID，用于 Unsubscribe。
func (d *Dispatcher) Subscribe(h Handler) uint64 {
	if h == nil {
		return 0
	}
	id := atomic.AddUint64(&d.nextID, 1)
	d.mu.Lock()
	d.subs[id] = h
	d.mu.Unlock()
	return id
}

// Unsubscribe 注销一个订阅者，返回是否命中。
func (d *Dispatcher) Unsubscribe(id uint64) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.subs[id]; !ok {
		return false
	}
	delete(d.subs, id)
	return true
}

// Subs 返回当前订阅者数量。
func (d *Dispatcher) Subs() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.subs)
}

// Publish 落总线并分发到全部订阅者；订阅者返回 false 时就地注销。
func (d *Dispatcher) Publish(ev Event) {
	d.bus.Publish(ev)
	d.mu.Lock()
	snapshot := make([]uint64, 0, len(d.subs))
	for id := range d.subs {
		snapshot = append(snapshot, id)
	}
	d.mu.Unlock()
	var drop []uint64
	for _, id := range snapshot {
		d.mu.Lock()
		h, ok := d.subs[id]
		d.mu.Unlock()
		if !ok {
			continue
		}
		if !h(ev) {
			drop = append(drop, id)
		}
	}
	for _, id := range drop {
		d.mu.Lock()
		delete(d.subs, id)
		d.mu.Unlock()
	}
}

// Bus 返回底层环形总线，便于直接读取最近事件。
func (d *Dispatcher) Bus() *Bus { return d.bus }

// Close 清空全部订阅者。
func (d *Dispatcher) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.subs = map[uint64]Handler{}
}

// SubscribeKind 是一个便利方法，只把匹配 kind 的事件回调给 h。
func (d *Dispatcher) SubscribeKind(kind string, h Handler) uint64 {
	if h == nil {
		return 0
	}
	return d.Subscribe(func(ev Event) bool {
		if ev.Kind != kind {
			return true
		}
		return h(ev)
	})
}

// Wait 在 ctx 未取消前阻塞到 cond 返回 true；期间每收到一条事件都检查一次。
// 它把事件投递到一个无缓冲通道，cond 读到首条满足条件的事件即返回。
func (d *Dispatcher) Wait(ctx context.Context, cond func(Event) bool) (Event, bool) {
	if cond == nil {
		return Event{}, false
	}
	ch := make(chan Event, 1)
	id := d.Subscribe(func(ev Event) bool {
		if cond(ev) {
			select {
			case ch <- ev:
			default:
			}
			return false
		}
		return true
	})
	defer d.Unsubscribe(id)
	select {
	case <-ctx.Done():
		return Event{}, false
	case ev, ok := <-ch:
		return ev, ok
	}
}
