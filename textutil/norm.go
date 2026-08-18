package textutil

import "strings"

// Clip 去首尾空白后截断到 n 字节；n 非正或更短则原样返回。
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty 判断去空白后是否非空。
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// SplitCSV 把逗号分隔串切成干净切片，丢弃空段。
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV 把切片拼回逗号分隔串，丢弃空段。
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}

// LowerFold 去空白并转小写，用于键归一。
func LowerFold(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
