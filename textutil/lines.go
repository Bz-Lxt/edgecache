package textutil

import "strings"

// SplitLines 把多行文本切成行，丢弃尾部空行。
func SplitLines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// TrimLines 去掉每行首尾空白后返回。
func TrimLines(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Indent 给每行加前缀，便于生成结构化日志。
func Indent(lines []string, prefix string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = prefix + l
	}
	return out
}

// CountLines 统计行数。
func CountLines(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

// ContainsFold 在忽略大小写下判断是否包含子串。
func ContainsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// HeadLine 返回第一行非空内容。
func HeadLine(s string) string {
	for _, l := range SplitLines(s) {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// Fields 按连续空白切分。
func Fields(s string) []string {
	return strings.Fields(s)
}
