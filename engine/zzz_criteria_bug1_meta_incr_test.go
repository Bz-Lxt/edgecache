package engine_test

// 运行命令（工作目录为仓库根）：
//   go test -race -count=20 -run='^TestIncrMetaConcurrentNoLostUpdate$' ./engine/
//
// 基线（缺陷存在）期望 20/20 红；正解（缺陷修复）期望 20/20 绿。

import (
	"context"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"github.com/Bz-Lxt/edgecache/config"
	"github.com/Bz-Lxt/edgecache/engine"
)

// TestIncrMetaConcurrentNoLostUpdate 断言：多个调用方同时把同一个 meta 计数器加一，
// 最终值必须正好等于调用方数量。一个把读-改-写放在引擎互斥锁之外的实现，
// 会在并发下读到相同的旧值并各自写回，稳定丢失增量，使最终值小于调用方数量。
func TestIncrMetaConcurrentNoLostUpdate(t *testing.T) {
	// 强制真并行，使并发增量真正重叠；非同步的读-改-写会稳定丢失增量。
	prev := runtime.GOMAXPROCS(8)
	if runtime.NumCPU() > 8 {
		prev = runtime.GOMAXPROCS(runtime.NumCPU())
	}
	defer runtime.GOMAXPROCS(prev)

	dir := t.TempDir()
	eng, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Origin: "", L1Cap: 8})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()

	const workers = 64
	// 用一个屏障同时放行全部 worker，使它们都在同一窗口内进入读-改-写。
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, err := eng.IncrMeta(ctx, "counter", 1); err != nil {
				t.Errorf("incr: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	got, err := eng.Meta(ctx, "counter")
	if err != nil {
		t.Fatalf("meta: %v", err)
	}
	n, err := strconv.ParseInt(got, 10, 64)
	if err != nil {
		t.Fatalf("parse meta %q: %v", got, err)
	}
	if n != workers {
		t.Fatalf("meta counter = %d, want %d (concurrent increments were lost)", n, workers)
	}
}
