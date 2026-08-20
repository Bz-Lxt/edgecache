package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Bz-Lxt/edgecache/engine"
)

// Server 是 edgecache 的 HTTP 服务，把引擎动作暴露为 JSON 接口与运维页。
type Server struct {
	eng  *engine.Engine
	addr string
	web  string
	http *http.Server
}

// New 构造一个服务实例，注册全部路由。
func New(e *engine.Engine, addr, web string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	if web == "" {
		web = "web"
	}
	s := &Server{eng: e, addr: addr, web: web}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/cache", s.handleCache)
	mux.HandleFunc("/v1/invalidate", s.handleInvalidate)
	mux.HandleFunc("/v1/warm", s.handleWarm)
	mux.HandleFunc("/v1/evict", s.handleEvict)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/v1/entries", s.handleEntries)
	mux.HandleFunc("/v1/errors", s.handleErrors)
	mux.HandleFunc("/v1/meta", s.handleMeta)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe 启动监听。
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown 优雅关停。
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Handler 返回已注册路由的处理器，便于测试与挂载。
func (s *Server) Handler() http.Handler { return s.http.Handler }
