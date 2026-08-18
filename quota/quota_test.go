package quota_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/quota"
)

func TestCounterAcquire(t *testing.T) {
	c := quota.New(2)
	if !c.Acquire() || !c.Acquire() {
		t.Fatal("acquire 1,2")
	}
	if c.Acquire() {
		t.Fatal("should be full")
	}
	c.Release()
	if !c.Acquire() {
		t.Fatal("after release")
	}
}

func TestGauge(t *testing.T) {
	g := quota.NewGauge(100)
	if !g.Reserve(60) {
		t.Fatal("reserve 60")
	}
	if g.Reserve(50) {
		t.Fatal("should exceed")
	}
	g.Release(60)
	if g.Used() != 0 {
		t.Fatalf("used %d", g.Used())
	}
}
