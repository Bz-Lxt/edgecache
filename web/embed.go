package web

import "embed"

//go:embed *.html
var assets embed.FS

// FS 返回嵌入静态资源的只读文件系统。
func FS() embed.FS { return assets }
