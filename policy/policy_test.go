package policy_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/policy"
	"github.com/Bz-Lxt/edgecache/types"
)

func TestTTLExpiry(t *testing.T) {
	// 过期点早于 now 即过期；钉住且在 TTL 内的键不会被淘汰
	now := "2024-01-01 12:00:00"
	pol := policy.NewEviction(now)
	items := []types.Entry{
		{Key: "pinned", Expires: "2024-01-02 00:00:00", Pinned: true, Generation: 1},
		{Key: "free", Expires: "", Generation: 0, Hits: 5},
	}
	key, ok := pol.Select(items)
	if !ok || key != "free" {
		t.Fatalf("should evict free, got %s %v", key, ok)
	}
}

func TestLRU(t *testing.T) {
	c := policy.NewLRU(2)
	c.Set("a", 1)
	c.Set("b", 2)
	_, _ = c.Get("a")
	c.Set("c", 3) // 淘汰 b
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should be evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Fatal("a should survive")
	}
}

func TestFIFO(t *testing.T) {
	var f policy.FIFO
	items := []types.Entry{
		{Key: "a", Created: "2024-01-01 10:00:00"},
		{Key: "b", Created: "2024-01-01 09:00:00"},
	}
	key, ok := f.Select(items, "2024-01-01 12:00:00")
	if !ok || key != "b" {
		t.Fatalf("fifo %s %v", key, ok)
	}
}

func TestGenerationTracker(t *testing.T) {
	g := policy.NewGen()
	a := g.Bump()
	b := g.Bump()
	if b != a+1 {
		t.Fatal("bump")
	}
	g.Adopt(100)
	if g.Current() != 100 {
		t.Fatalf("adopt %d", g.Current())
	}
}

func TestInspect(t *testing.T) {
	items := []types.Entry{
		{Key: "a", Pinned: true, Expires: "2024-01-02 00:00:00"},
		{Key: "b", Pinned: false, Expires: "2024-01-01 10:00:00"},
	}
	c := policy.Inspect(items, "2024-01-01 12:00:00")
	if c.Total != 2 || c.Protected != 1 || c.Evictable != 1 {
		t.Fatalf("inspect %+v", c)
	}
}
