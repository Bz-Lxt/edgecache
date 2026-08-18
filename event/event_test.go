package event_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/event"
)

func TestBusRing(t *testing.T) {
	b := event.New(4)
	for i := 0; i < 6; i++ {
		b.Publish(event.Event{Kind: "k", ID: string(rune('a' + i))})
	}
	all := b.List()
	if len(all) != 4 {
		t.Fatalf("ring size %d", len(all))
	}
	if all[0].ID != "c" {
		t.Fatalf("ring oldest %s", all[0].ID)
	}
}

func TestFilterKind(t *testing.T) {
	evs := []event.Event{
		{Kind: "put", Key: "a"},
		{Kind: "get", Key: "b"},
		{Kind: "put", Key: "c"},
	}
	if len(event.FilterKind(evs, "put")) != 2 {
		t.Fatal("filter kind")
	}
	if len(event.FilterKey(evs, "a")) != 1 {
		t.Fatal("filter key")
	}
}

func TestRecent(t *testing.T) {
	evs := []event.Event{{ID: "1"}, {ID: "2"}, {ID: "3"}}
	if len(event.Recent(evs, 2)) != 2 {
		t.Fatal("recent")
	}
}
