package textutil

import "strings"

// QuoteKey 给键加引号并截断，用于错误信息里安全展示。
func QuoteKey(key string) string {
	const max = 64
	if len(key) > max {
		key = key[:max] + "…"
	}
	return "\"" + strings.ReplaceAll(strings.ReplaceAll(key, "\\", "\\\\"), "\"", "\\\"") + "\""
}

// Truncate 在字节层截断，超出 n 则追加省略号字节序列。
func Truncate(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// PadRight 在右侧补空格到长度 n。
func PadRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}
