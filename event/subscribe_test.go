package event_test

import (
	"context"
	"testing"
	"time"

	"github.com/Bz-Lxt/edgecache/event"
)

func TestDispatcherSubscribe(t *testing.T) {
	d := event.NewDispatcher(event.New(8))
	var got []string
	id := d.Subscribe(func(ev event.Event) bool {
		got = append(got, ev.Key)
		return true
	})
	d.Publish(event.Event{Kind: "put", Key: "a"})
	d.Publish(event.Event{Kind: "put", Key: "b"})
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("got %v (sub %d)", got, id)
	}
}

func TestDispatcherUnsubscribe(t *testing.T) {
	d := event.NewDispatcher(nil)
	var n int
	id := d.Subscribe(func(event.Event) bool { n++; return true })
	if !d.Unsubscribe(id) {
		t.Fatal("unsubscribe should hit")
	}
	if d.Unsubscribe(id) {
		t.Fatal("unsubscribe twice should miss")
	}
	d.Publish(event.Event{Kind: "put"})
	if n != 0 {
		t.Fatalf("after unsubscribe n %d", n)
	}
}

func TestDispatcherHandlerReturnFalseRemoves(t *testing.T) {
	d := event.NewDispatcher(nil)
	var n int
	d.Subscribe(func(ev event.Event) bool {
		n++
		return false // 处理一次后自注销
	})
	d.Publish(event.Event{Kind: "put"})
	d.Publish(event.Event{Kind: "put"})
	if n != 1 {
		t.Fatalf("should fire once, got %d", n)
	}
	if d.Subs() != 0 {
		t.Fatalf("should have no subs, got %d", d.Subs())
	}
}

func TestDispatcherSubscribeKindFilters(t *testing.T) {
	d := event.NewDispatcher(nil)
	var got string
	d.SubscribeKind("put", func(ev event.Event) bool {
		got = ev.Key
		return true
	})
	d.Publish(event.Event{Kind: "get", Key: "ignore"})
	d.Publish(event.Event{Kind: "put", Key: "kept"})
	if got != "kept" {
		t.Fatalf("got %s", got)
	}
}

func TestDispatcherWait(t *testing.T) {
	d := event.NewDispatcher(nil)
	go func() {
		time.Sleep(10 * time.Millisecond)
		d.Publish(event.Event{Kind: "put", Key: "late"})
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ev, ok := d.Wait(ctx, func(e event.Event) bool { return e.Key == "late" })
	if !ok || ev.Key != "late" {
		t.Fatalf("wait got %v %v", ev, ok)
	}
}

func TestDispatcherWaitTimeout(t *testing.T) {
	d := event.NewDispatcher(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, ok := d.Wait(ctx, func(e event.Event) bool { return true })
	if ok {
		t.Fatal("should timeout")
	}
}

func TestDispatcherBusRecorded(t *testing.T) {
	d := event.NewDispatcher(nil)
	d.Publish(event.Event{Kind: "put", Key: "a"})
	if d.Bus().Len() != 1 {
		t.Fatalf("bus should record, got %d", d.Bus().Len())
	}
}
