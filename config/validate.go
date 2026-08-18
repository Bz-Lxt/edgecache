package config

import "strings"

// ValidDir 判断目录路径是否合法：非空、非根、无空字节。
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr 判断监听地址是否含端口且无空白。
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// ValidLayer 判断层级整数是否落在已知范围。
func ValidLayer(layer int) bool {
	switch layer {
	case 0, 1, 2:
		return true
	default:
		return false
	}
}

// JoinPath 把多段拼成目录路径，忽略空段。
func JoinPath(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "/")
}
