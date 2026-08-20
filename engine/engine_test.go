package engine_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/config"
	"github.com/Bz-Lxt/edgecache/engine"
	"github.com/Bz-Lxt/edgecache/origin"
	"github.com/Bz-Lxt/edgecache/types"
)

func newEngine(t *testing.T, dir string) *engine.Engine {
	t.Helper()
	cfg := config.Config{Dir: dir, Addr: ":0", Origin: filepath.Join(dir, "origin"), L1Cap: 5}
	eng, err := engine.Open(cfg)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return eng
}

func writeOrigin(t *testing.T, dir, key, val string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := origin.NewLocal(dir).Write(context.Background(), key, []byte(val)); err != nil {
		t.Fatal(err)
	}
}

func TestPutGetRestart(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	if _, err := eng.Put(context.Background(), "alpha", []byte("v1"), 0); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, err := eng.Get(context.Background(), "alpha")
	if err != nil || string(got.Value) != "v1" {
		t.Fatalf("get %+v %v", got, err)
	}
	if err := eng.Close(); err != nil {
		t.Fatal(err)
	}
	// 重新打开同一目录，必须重放 WAL，使最后一次成功提交可见
	eng2 := newEngine(t, dir)
	defer eng2.Close()
	again, err := eng2.Get(context.Background(), "alpha")
	if err != nil || string(again.Value) != "v1" {
		t.Fatalf("restart get %+v %v", again, err)
	}
}

func TestOriginRefreshInvalidate(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	originDir := filepath.Join(dir, "origin")
	writeOrigin(t, originDir, "doc", "v1")
	got, err := eng.Get(context.Background(), "doc")
	if err != nil || string(got.Value) != "v1" {
		t.Fatalf("first get %+v %v", got, err)
	}
	// 源文件更新后，必须 Invalidate 再 Get 才读到新值
	writeOrigin(t, originDir, "doc", "v2")
	stale, err := eng.Get(context.Background(), "doc")
	if err != nil || string(stale.Value) != "v1" {
		t.Fatalf("cached get should still be v1: %+v %v", stale, err)
	}
	if err := eng.Invalidate(context.Background(), "doc"); err != nil {
		t.Fatalf("invalidate: %v", err)
	}
	fresh, err := eng.Get(context.Background(), "doc")
	if err != nil || string(fresh.Value) != "v2" {
		t.Fatalf("after invalidate get should be v2: %+v %v", fresh, err)
	}
}

func TestEvictKeepsPinnedInTTL(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	ctx := context.Background()
	// 钉住一个键并给 TTL，使其受保护
	if _, err := eng.Put(ctx, "pinned", []byte("keep"), 3600); err != nil {
		t.Fatal(err)
	}
	if err := eng.Pin(ctx, "pinned"); err != nil {
		t.Fatal(err)
	}
	// 填满其余键
	for i := 0; i < 8; i++ {
		key := "k" + string(rune('a'+i))
		if _, err := eng.Put(ctx, key, []byte("x"), 0); err != nil {
			t.Fatal(err)
		}
	}
	n, err := eng.Evict(ctx)
	if err != nil {
		t.Fatalf("evict: %v", err)
	}
	if n == 0 {
		t.Fatalf("expected some evictions, got %d", n)
	}
	// 仍在 TTL 内且被钉住的键不得被淘汰
	got, err := eng.Get(ctx, "pinned")
	if err != nil || string(got.Value) != "keep" {
		t.Fatalf("pinned key was evicted: %+v %v", got, err)
	}
}

func TestCanceledPutLeavesNoRecord(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := eng.Put(ctx, "ghost", []byte("nope"), 0)
	if !errors.Is(err, types.ErrCanceled) {
		t.Fatalf("want canceled, got %v", err)
	}
	// 取消的写路径不得留下半提交记录
	if _, err := eng.Get(context.Background(), "ghost"); !errors.Is(err, types.ErrNotFound) {
		t.Fatalf("ghost key should not exist, got %+v %v", eng, err)
	}
}

func TestConcurrencyNoRace(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	originDir := filepath.Join(dir, "origin")
	for i := 0; i < 20; i++ {
		writeOrigin(t, originDir, "key"+itoa(i), "val")
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "key" + itoa(i)
			_, _ = eng.Get(context.Background(), key)
			_, _ = eng.Put(context.Background(), key, []byte("new"), 0)
			_ = eng.Invalidate(context.Background(), key)
		}(i)
	}
	wg.Wait()
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf []byte
	for i > 0 {
		buf = append([]byte{byte('0' + i%10)}, buf...)
		i /= 10
	}
	return string(buf)
}

func TestL2PutAndGet(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	ctx := context.Background()
	body := bytes.Repeat([]byte("z"), 2048)
	if _, err := eng.PutLayer(ctx, "blob", body, 0, types.LayerL2); err != nil {
		t.Fatalf("put layer: %v", err)
	}
	got, err := eng.Get(ctx, "blob")
	if err != nil || !bytes.Equal(got.Value, body) {
		t.Fatalf("l2 get %+v %v", got, err)
	}
}

func TestWarm(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	originDir := filepath.Join(dir, "origin")
	writeOrigin(t, originDir, "w1", "one")
	writeOrigin(t, originDir, "w2", "two")
	n, err := eng.Warm(context.Background(), []string{"w1", "w2", "missing"})
	if err != nil {
		t.Fatalf("warm: %v", err)
	}
	if n != 2 {
		t.Fatalf("want 2 warmed, got %d", n)
	}
	got, err := eng.Get(context.Background(), "w1")
	if err != nil || string(got.Value) != "one" {
		t.Fatalf("after warm get %+v %v", got, err)
	}
}

func TestGenerationBump(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	g1 := eng.Generation()
	g2, err := eng.BumpGeneration(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if g2 != g1+1 {
		t.Fatalf("generation should advance: %d -> %d", g1, g2)
	}
}

func TestTTLExpiry(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	ctx := context.Background()
	originDir := filepath.Join(dir, "origin")
	writeOrigin(t, originDir, "temp", "fresh")
	// 取一次让值进缓存
	if _, err := eng.Get(ctx, "temp"); err != nil {
		t.Fatal(err)
	}
	// 直接覆盖写一个短 TTL
	if _, err := eng.Put(ctx, "temp", []byte("stale"), 1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	// 过期后 Get 应回源读到新值
	writeOrigin(t, originDir, "temp", "fresh2")
	got, err := eng.Get(ctx, "temp")
	if err != nil || string(got.Value) != "fresh2" {
		t.Fatalf("expired entry should refetch origin: %+v %v", got, err)
	}
}

func TestClockIsBeijing(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	now := eng.Clock().Now()
	// 北京时间偏移应为 +8h，且秒级
	if _, off := now.Zone(); off != int(clock.Offset.Seconds()) {
		t.Fatalf("clock offset = %d, want %d", off, int(clock.Offset.Seconds()))
	}
}

func TestIncrMetaAccumulates(t *testing.T) {
	dir := t.TempDir()
	eng := newEngine(t, dir)
	defer eng.Close()
	ctx := context.Background()
	n, err := eng.IncrMeta(ctx, "counter", 5)
	if err != nil || n != 5 {
		t.Fatalf("first incr %d %v", n, err)
	}
	n, err = eng.IncrMeta(ctx, "counter", 3)
	if err != nil || n != 8 {
		t.Fatalf("second incr %d %v", n, err)
	}
	got, err := eng.Meta(ctx, "counter")
	if err != nil || got != "8" {
		t.Fatalf("meta %s %v", got, err)
	}
}
