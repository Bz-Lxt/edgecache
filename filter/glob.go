package filter

import "strings"

// Match 判断 key 是否匹配简单 glob：* 匹配任意长度任意字符。
func Match(pattern, key string) bool {
	if pattern == "" {
		return true
	}
	return globMatch(pattern, key)
}

func globMatch(pattern, s string) bool {
	pi, si, star := 0, 0, -1
	starSI := 0
	for si < len(s) {
		if pi < len(pattern) && (pattern[pi] == s[si] || pattern[pi] == '?') {
			pi++
			si++
		} else if pi < len(pattern) && pattern[pi] == '*' {
			star = pi
			starSI = si
			pi++
		} else if star != -1 {
			pi = star + 1
			starSI++
			si = starSI
		} else {
			return false
		}
	}
	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}
	return pi == len(pattern)
}

// Prefix 判断 key 是否以指定前缀开头。
func Prefix(prefix, key string) bool {
	return strings.HasPrefix(key, prefix)
}

// ContainsAny 返回与 patterns 中任一匹配的键。
func ContainsAny(keys []string, patterns []string) []string {
	if len(patterns) == 0 {
		out := make([]string, len(keys))
		copy(out, keys)
		return out
	}
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		for _, p := range patterns {
			if Match(p, k) {
				out = append(out, k)
				break
			}
		}
	}
	return out
}
