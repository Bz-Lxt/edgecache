package idgen

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/digest"
)

// Prefixed 是带前缀与校验位的进程内唯一标识生成器，便于在日志与审计里肉眼定位。
// 形如 PREFIX-<seq>-<crc4>，seq 单调递增，crc4 由前缀+seq 摘要取低 4 位十六进制。
type Prefixed struct {
	prefix string
	seq    uint64
}

// NewPrefixed 构造一个绑定前缀的生成器，前缀会被清洗为安全字符。
func NewPrefixed(prefix string) *Prefixed {
	prefix = sanitizePrefix(prefix)
	if prefix == "" {
		prefix = "id"
	}
	return &Prefixed{prefix: prefix}
}

// sanitizePrefix 只保留字母数字与短横线，其余替换为短横线，避免标识里混入分隔符歧义。
func sanitizePrefix(p string) string {
	out := make([]byte, 0, len(p))
	for i := 0; i < len(p); i++ {
		c := p[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' {
			out = append(out, c)
		} else {
			out = append(out, '-')
		}
	}
	return strings.Trim(string(out), "-")
}

// Next 生成下一个带校验位的标识。
func (p *Prefixed) Next() string {
	n := atomic.AddUint64(&p.seq, 1)
	return p.format(n)
}

// format 组装 PREFIX-seq-crc4，crc4 用摘要取末 4 位。
func (p *Prefixed) format(n uint64) string {
	crc := digest.Short(digest.SumString(fmt.Sprintf("%s|%d", p.prefix, n)), 4)
	return fmt.Sprintf("%s-%d-%s", p.prefix, n, crc)
}

// Parse 把带校验位的标识拆回前缀与序号，并校验 crc4 是否匹配。
func Parse(id string) (prefix string, seq uint64, err error) {
	parts := strings.Split(id, "-")
	if len(parts) < 3 {
		return "", 0, errors.New("bad id format")
	}
	crc := parts[len(parts)-1]
	seqStr := parts[len(parts)-2]
	prefix = strings.Join(parts[:len(parts)-2], "-")
	n, perr := strconv.ParseUint(seqStr, 10, 64)
	if perr != nil {
		return "", 0, fmt.Errorf("bad seq: %w", perr)
	}
	want := digest.Short(digest.SumString(fmt.Sprintf("%s|%d", prefix, n)), 4)
	if crc != want {
		return "", 0, errors.New("id checksum mismatch")
	}
	return prefix, n, nil
}

// Valid 判断标识是否能被 Parse 还原且校验通过。
func Valid(id string) bool {
	_, _, err := Parse(id)
	return err == nil
}

// WithStamp 生成一个绑定业务时间戳的短标识，用于审计事件串联。
func WithStamp(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	t := clk.Now()
	return fmt.Sprintf("%s-%s", sanitizePrefix(prefix), t.Format("20060102150405"))
}

// Age 返回 WithStamp 生成标识距今的秒数；无法解析返回 0。
func Age(stampID string, clk clock.Clock) int {
	if clk == nil {
		clk = clock.Beijing{}
	}
	i := strings.LastIndex(stampID, "-")
	if i < 0 {
		return 0
	}
	raw := stampID[i+1:]
	t, err := time.ParseInLocation("20060102150405", raw, clock.Zone())
	if err != nil {
		return 0
	}
	return int(clk.Now().Sub(t).Seconds())
}
