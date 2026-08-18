package policy

import (
	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/types"
)

// TTLPolicy 计算条目的过期时间串。
type TTLPolicy struct {
	clk clock.Clock
}

// NewTTL 构造一个绑定时钟的 TTL 策略。
func NewTTL(clk clock.Clock) TTLPolicy {
	if clk == nil {
		clk = clock.Beijing{}
	}
	return TTLPolicy{clk: clk}
}

// Expiry 返回 ttl 秒后的北京时间串；ttl 非正返回空串表示永不过期。
func (p TTLPolicy) Expiry(ttl int) string {
	if ttl <= 0 {
		return ""
	}
	return clock.Format(clock.AddSeconds(p.clk.Now(), ttl))
}

// IsExpired 判断条目相对当前时钟是否过期。
func (p TTLPolicy) IsExpired(e types.Entry) bool {
	if e.Expires == "" {
		return false
	}
	return clock.Expired(clock.Format(p.clk.Now()), e.Expires)
}

// Remaining 返回条目距过期的秒数，负值表示已过期。
func (p TTLPolicy) Remaining(e types.Entry) int {
	if e.Expires == "" {
		return 0
	}
	exp, err := clock.Parse(e.Expires)
	if err != nil || exp.IsZero() {
		return 0
	}
	return int(exp.Sub(p.clk.Now()).Seconds())
}
