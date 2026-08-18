package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode 把字节切片转成小写十六进制串。
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode 把十六进制串还原成字节。
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short 截取摘要前 n 个字符，n 非正或串更短则原样返回。
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold 比较两个十六进制摘要是否相等（忽略大小写与首尾空白）。
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// Or 返回第一个非空摘要，便于在缺失时回退。
func Or(alts ...string) string {
	for _, a := range alts {
		if strings.TrimSpace(a) != "" {
			return a
		}
	}
	return ""
}
