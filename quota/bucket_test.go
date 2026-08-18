package quota_test

import (
	"context"
	"testing"
	"time"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/quota"
)

// manualClock 是测试用可控时钟，Now 返回固定值，手动改 t 推进，避免 Step 自动推进。
type manualClock struct{ t time.Time }

func (m *manualClock) Now() time.Time { return m.t }

func TestBucketAllowUntilEmpty(t *testing.T) {
	clk := &manualClock{t: time.Unix(1_700_000_000, 0).In(clock.Zone())}
	b := quota.NewBucket(3, 3, clk)
	if !b.Allow(1) || !b.Allow(1) || !b.Allow(1) {
		t.Fatal("first three should be allowed")
	}
	if b.Allow(1) {
		t.Fatal("fourth should be denied")
	}
	if b.Tokens() != 0 {
		t.Fatalf("tokens %d", b.Tokens())
	}
}

func TestBucketRefillsOverTime(t *testing.T) {
	t0 := time.Unix(1_700_000_000, 0).In(clock.Zone())
	clk := &manualClock{t: t0}
	b := quota.NewBucket(2, 2, clk)
	if !b.Allow(2) {
		t.Fatal("initial allow should succeed")
	}
	if b.Tokens() != 0 {
		t.Fatalf("after drain tokens %d", b.Tokens())
	}
	clk.t = t0.Add(time.Second)
	if b.Tokens() != 2 {
		t.Fatalf("after 1s tokens %d", b.Tokens())
	}
}

func TestBucketRefillCapsAtCapacity(t *testing.T) {
	t0 := time.Unix(1_700_000_000, 0).In(clock.Zone())
	clk := &manualClock{t: t0}
	b := quota.NewBucket(4, 10, clk)
	if !b.Allow(4) {
		t.Fatal("allow 4 should succeed")
	}
	clk.t = t0.Add(2 * time.Second)
	if got := b.Tokens(); got != 4 {
		t.Fatalf("tokens should cap at 4, got %d", got)
	}
}

func TestBucketTakePartial(t *testing.T) {
	clk := &manualClock{t: time.Unix(1_700_000_000, 0).In(clock.Zone())}
	b := quota.NewBucket(3, 3, clk)
	if !b.Allow(1) {
		t.Fatal("allow 1 should succeed")
	}
	if got := b.Take(5); got != 2 {
		t.Fatalf("take should get 2, got %d", got)
	}
	if b.Tokens() != 0 {
		t.Fatalf("tokens after take %d", b.Tokens())
	}
}

func TestBucketWaitSucceeds(t *testing.T) {
	clk := &manualClock{t: time.Unix(1_700_000_000, 0).In(clock.Zone())}
	b := quota.NewBucket(1, 1, clk)
	if err := b.Wait(context.Background(), 1); err != nil {
		t.Fatalf("wait failed: %v", err)
	}
}

func TestBucketWaitCanceled(t *testing.T) {
	b := quota.NewBucket(0, 1, clock.Beijing{})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := b.Wait(ctx, 5); err == nil {
		t.Fatal("wait should error on cancel")
	}
}

func TestBucketCapacityAndRate(t *testing.T) {
	b := quota.NewBucket(7, 3, nil)
	if b.Capacity() != 7 {
		t.Fatalf("capacity %d", b.Capacity())
	}
	if b.Rate() != 3 {
		t.Fatalf("rate %v", b.Rate())
	}
}
