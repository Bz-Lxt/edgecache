package digest

import "strings"

// NormalizeID 把任意标识符压成小写十六位串：保留 0-9a-f，丢弃其余字符。
func NormalizeID(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex 在右侧补 0 直到长度达到 n。
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}

// Mask 把摘要中段替换成省略号，仅用于运维页脱敏展示。
func Mask(s string) string {
	if len(s) <= 8 {
		return s
	}
	return s[:4] + "…" + s[len(s)-4:]
}
