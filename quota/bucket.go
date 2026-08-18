package quota

import (
	"context"
	"sync"
	"time"

	"github.com/Bz-Lxt/edgecache/clock"
)

// Bucket 是令牌桶限流器，按业务时钟匀速补充令牌，用于限制回源与预热速率。
// 与 Counter 的「固定容量」不同，Bucket 随时间回补，适合节流而非硬上限。
type Bucket struct {
	mu       sync.Mutex
	clk      clock.Clock
	cap      int
	tokens   float64
	rate     float64 // 每秒补充令牌数
	last     time.Time
}

// NewBucket 构造一个容量为 cap、每秒补 rate 令牌的桶；非正参数按 1 处理。
// clk 为 nil 时使用北京时间，便于在测试里注入可控时钟。
func NewBucket(cap, rate int, clk clock.Clock) *Bucket {
	if cap <= 0 {
		cap = 1
	}
	if rate <= 0 {
		rate = cap
	}
	if clk == nil {
		clk = clock.Beijing{}
	}
	return &Bucket{
		cap:    cap,
		tokens: float64(cap),
		rate:   float64(rate),
		clk:    clk,
		last:   clk.Now(),
	}
}

// Allow 在令牌充足时扣 n 个并返回 true，否则返回 false 不扣。
func (b *Bucket) Allow(n int) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if b.tokens < float64(n) {
		return false
	}
	b.tokens -= float64(n)
	return true
}

// Take 尝试扣 n 个令牌，不足时扣到 0 并返回实际扣减量。
func (b *Bucket) Take(n int) int {
	if n <= 0 {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	want := float64(n)
	if b.tokens < want {
		want = b.tokens
	}
	b.tokens -= want
	return int(want)
}

// Tokens 返回当前可用令牌数（向下取整），先按时间回补。
func (b *Bucket) Tokens() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if b.tokens < 0 {
		return 0
	}
	return int(b.tokens)
}

// Capacity 返回桶容量。
func (b *Bucket) Capacity() int { return b.cap }

// Rate 返回每秒补充速率。
func (b *Bucket) Rate() float64 { return b.rate }

// Refill 手动触发一次按时间回补，便于测试断言。
func (b *Bucket) Refill() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
}

// refill 把自上次回补以来按速率应得令牌加上去，封顶到容量。假定已持锁。
func (b *Bucket) refill() {
	now := b.clk.Now()
	if now.Before(b.last) {
		b.last = now
		return
	}
	elapsed := now.Sub(b.last).Seconds()
	if elapsed <= 0 {
		return
	}
	b.tokens += b.rate * elapsed
	if b.tokens > float64(b.cap) {
		b.tokens = float64(b.cap)
	}
	b.last = now
}

// Wait 在 ctx 未取消前阻塞到令牌充足并扣 n 个；用真实时间节流，业务时间仅记账。
func (b *Bucket) Wait(ctx context.Context, n int) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if b.Allow(n) {
			return nil
		}
		// 估算补足所需休眠，最少 1ms，避免忙等。
		need := float64(n) - b.tokens
		dur := time.Duration(need/b.rate*float64(time.Second)) + time.Millisecond
		if dur > time.Second {
			dur = time.Second
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(dur):
		}
	}
}
