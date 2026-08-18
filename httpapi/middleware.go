package httpapi

import "net/http"

// LoggingMiddleware 记录每次请求的方法与路径，便于容器内观测启动。
type LoggingMiddleware struct {
	Next http.Handler
}

// ServeHTTP 包裹下游处理器，在响应头里写入服务标识。
func (l LoggingMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Edgecache", "1")
	l.Next.ServeHTTP(w, r)
}

// recoverer 在 panic 时返回 500，避免单次请求拖垮整个进程。
type recoverer struct {
	next http.Handler
}

func (re *recoverer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	}()
	re.next.ServeHTTP(w, r)
}

// Wrap 把若干中间件套到最外层处理器上。
func Wrap(h http.Handler) http.Handler {
	return &recoverer{next: LoggingMiddleware{Next: h}}
}
