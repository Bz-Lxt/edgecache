package policy_test

import (
	"fmt"
	"testing"

	"github.com/Bz-Lext/edgecache/policy"
)

func TestLFUBasicGetSet(t *testing.T) {
	c := policy.NewLFU(4)
	c.Set("a", 1)
	c.Set("b", 2)
	if v, ok := c.Get("a"); !ok || v.(int) != 1 {
		t.Fatalf("get a = %v %v", v, ok)
	}
	if v, ok := c.Get("b"); !ok || v.(int) != 2 {
		t.Fatalf("get b = %v %v", v, ok)
	}
	if c.Len() != 2 {
		t.Fatalf("len %d", c.Len())
	}
}

func TestLFUEvictsLeastFrequent(t *testing.T) {
	c := policy.NewLFU(2)
	c.Set("a", 1)
	c.Set("b", 2)
	// a 命中两次，频次升到 3；b 仍是 1
	_, _ = c.Get("a")
	_, _ = c.Get("a")
	// 插入 c 应淘汰频次最低的 b
	c.Set("c", 3)
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Fatal("a should still be present")
	}
	if _, ok := c.Get("c"); !ok {
		t.Fatal("c should be present")
	}
}

func TestLFUFreqTracksAccess(t *testing.T) {
	c := policy.NewLFU(8)
	c.Set("k", 1)
	if c.Freq("k") != 1 {
		t.Fatalf("initial freq %d", c.Freq("k"))
	}
	_, _ = c.Get("k")
	_, _ = c.Get("k")
	if c.Freq("k") != 3 {
		t.Fatalf("after 2 gets freq %d", c.Freq("k"))
	}
	if c.Freq("missing") != 0 {
		t.Fatal("missing freq should be 0")
	}
}

func TestLFUUpdateExistingBumps(t *testing.T) {
	c := policy.NewLFU(2)
	c.Set("a", 1)
	_, _ = c.Get("a")
	c.Set("a", 9) // 覆盖并升频
	if v, ok := c.Get("a"); !ok || v.(int) != 9 {
		t.Fatalf("updated value %v %v", v, ok)
	}
	c.Set("b", 2)
	c.Set("c", 3) // b 频次最低，应被淘汰
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should be evicted")
	}
}

func TestLFUDeleteAndClear(t *testing.T) {
	c := policy.NewLFU(4)
	c.Set("a", 1)
	c.Set("b", 2)
	if !c.Delete("a") {
		t.Fatal("delete a should hit")
	}
	if c.Delete("a") {
		t.Fatal("delete a twice should miss")
	}
	if c.Len() != 1 {
		t.Fatalf("len after delete %d", c.Len())
	}
	c.Clear()
	if c.Len() != 0 {
		t.Fatalf("len after clear %d", c.Len())
	}
}

func TestLFUKeysByFrequency(t *testing.T) {
	c := policy.NewLFU(8)
	c.Set("lo", 0)
	c.Set("hi", 0)
	_, _ = c.Get("hi")
	_, _ = c.Get("hi")
	keys := c.Keys()
	if len(keys) != 2 || keys[0] != "lo" || keys[1] != "hi" {
		t.Fatalf("keys order %v", keys)
	}
}

func TestLFUManyEntries(t *testing.T) {
	c := policy.NewLFU(5)
	for i := 0; i < 100; i++ {
		c.Set(fmt.Sprintf("k%d", i), i)
	}
	if c.Len() != 5 {
		t.Fatalf("len should be capped at 5, got %d", c.Len())
	}
}
