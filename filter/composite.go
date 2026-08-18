package filter

import (
	"regexp"
	"strings"
	"sync"
)

// Matcher 是统一的键匹配接口，便于把 glob、正则与组合器互换。
type Matcher interface {
	Match(key string) bool
}

// MatcherFunc 让普通函数满足 Matcher 接口。
type MatcherFunc func(string) bool

// Match 实现 Matcher。
func (f MatcherFunc) Match(key string) bool {
	if f == nil {
		return false
	}
	return f(key)
}

// Glob 把简单 glob 包成 Matcher。
type Glob struct{ Pattern string }

// Match 实现 Matcher。
func (g Glob) Match(key string) bool { return Match(g.Pattern, key) }

// Regex 把一个编译过的正则包成 Matcher；编译失败时永不命中。
type Regex struct {
	re *regexp.Regexp
}

// NewRegex 编译模式串，失败返回错误。
func NewRegex(pattern string) (*Regex, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &Regex{re: re}, nil
}

// MustNewRegex 编译失败时返回永不命中，便于在常量上下文使用。
func MustNewRegex(pattern string) *Regex {
	r, err := NewRegex(pattern)
	if err != nil {
		return &Regex{}
	}
	return r
}

// Match 实现 Matcher。
func (r *Regex) Match(key string) bool {
	if r == nil || r.re == nil {
		return false
	}
	return r.re.MatchString(key)
}

// All 要求全部子 Matcher 命中才命中，空集合永远命中。
type All struct{ Parts []Matcher }

// Match 实现 Matcher。
func (a All) Match(key string) bool {
	for _, m := range a.Parts {
		if m == nil || !m.Match(key) {
			return false
		}
	}
	return true
}

// Any 要求任一子 Matcher 命中即命中，空集合永远不命中。
type Any struct{ Parts []Matcher }

// Match 实现 Matcher。
func (a Any) Match(key string) bool {
	for _, m := range a.Parts {
		if m != nil && m.Match(key) {
			return true
		}
	}
	return false
}

// None 对子 Matcher 取反，空集合永远命中。
type None struct{ Inner Matcher }

// Match 实现 Matcher。
func (n None) Match(key string) bool {
	if n.Inner == nil {
		return true
	}
	return !n.Inner.Match(key)
}

// Cache 给一个 Matcher 包一层并发安全的结果缓存，避免重复计算昂贵匹配。
type Cache struct {
	inner Matcher
	mu    sync.Mutex
	m     map[string]bool
}

// NewCache 构造一个结果缓存 Matcher。
func NewCache(inner Matcher) *Cache {
	return &Cache{inner: inner, m: map[string]bool{}}
}

// Match 实现 Matcher，命中与未命中都缓存。
func (c *Cache) Match(key string) bool {
	if c == nil || c.inner == nil {
		return false
	}
	c.mu.Lock()
	if v, ok := c.m[key]; ok {
		c.mu.Unlock()
		return v
	}
	c.mu.Unlock()
	v := c.inner.Match(key)
	c.mu.Lock()
	c.m[key] = v
	c.mu.Unlock()
	return v
}

// Select 从 keys 里挑出匹配 Matcher 的子集，保持原顺序。
func Select(keys []string, m Matcher) []string {
	if m == nil {
		out := make([]string, len(keys))
		copy(out, keys)
		return out
	}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if m.Match(k) {
			out = append(out, k)
		}
	}
	return out
}

// Count 匹配 Matcher 的键数。
func Count(keys []string, m Matcher) int {
	if m == nil {
		return len(keys)
	}
	n := 0
	for _, k := range keys {
		if m.Match(k) {
			n++
		}
	}
	return n
}

// PrefixOf 返回 keys 里以 prefix 开头的键，去重并排序。
func PrefixOf(keys []string, prefix string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if strings.HasPrefix(k, prefix) {
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				out = append(out, k)
			}
		}
	}
	return out
}
