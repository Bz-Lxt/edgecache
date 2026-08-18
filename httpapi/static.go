package httpapi

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Bz-Lxt/edgecache/web"
)

// staticFS 返回可用的静态资源文件系统：优先用 -web 目录覆盖，否则用嵌入资源。
func (s *Server) staticFS() fs.FS {
	if s.web != "" {
		if info, err := os.Stat(s.web); err == nil && info.IsDir() {
			return os.DirFS(s.web)
		}
	}
	sub, err := fs.Sub(web.FS(), ".")
	if err != nil {
		return web.FS()
	}
	return sub
}

// handleIndex 在根路径提供运维页。根目录请求按 index.html 解析；
// 已注册的 .html 子页也由此处理器统一服务。
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p == "" {
		p = "index.html"
	}
	f := s.staticFS()
	data, err := fs.ReadFile(f, p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch filepath.Ext(p) {
	case ".html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}
