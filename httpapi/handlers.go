package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/Bz-Lxt/edgecache/types"
)

// handleHealth 健康探针，永远返回 200。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// handleCache GET 取值，POST 写值。
func (s *Server) handleCache(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		key := r.URL.Query().Get("key")
		if key == "" {
			writeJSON(w, 400, map[string]string{"error": "missing key"})
			return
		}
		ent, err := s.eng.Get(r.Context(), key)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, entryView(ent))
	case http.MethodPost:
		var req putRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		value, err := decodeValue(req.Value)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		layer := req.Layer
		if layer == 0 {
			layer = types.LayerL1
		}
		ent, err := s.eng.PutLayer(r.Context(), req.Key, value, req.TTL, layer)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, entryView(ent))
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

// handleInvalidate POST 失效一个键，可选 layer 指定层。
func (s *Server) handleInvalidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var req invRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var err error
	if req.Layer == 0 {
		err = s.eng.Invalidate(r.Context(), req.Key)
	} else {
		err = s.eng.InvalidateLayer(r.Context(), req.Key, req.Layer)
	}
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok", "key": req.Key})
}

// handleWarm POST 预热一批键。
func (s *Server) handleWarm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var req warmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	n, err := s.eng.Warm(r.Context(), req.Keys)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"warmed": n, "total": len(req.Keys)})
}

// handleEvict POST 按容量与世代淘汰。
func (s *Server) handleEvict(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	n, err := s.eng.Evict(r.Context())
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]int{"evicted": n})
}

// handleStats GET 运行态统计。
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.eng.Stats())
}

// handleEntries GET 条目列表摘要，供运维页。
func (s *Server) handleEntries(w http.ResponseWriter, r *http.Request) {
	items, err := s.eng.Summary(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}

// handleErrors GET 最近错误。
func (s *Server) handleErrors(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if limit <= 0 {
		limit = 50
	}
	errs, err := s.eng.Errors(r.Context(), limit)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, errs)
}

// handleMeta GET 读一条 meta 值，POST 把一个 meta 计数器原子加 delta 并返回新值。
func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		key := r.URL.Query().Get("key")
		if key == "" {
			writeJSON(w, 400, map[string]string{"error": "missing key"})
			return
		}
		v, err := s.eng.Meta(r.Context(), key)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"key": key, "value": v})
	case http.MethodPost:
		var req metaRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if req.Key == "" {
			writeJSON(w, 400, map[string]string{"error": "missing key"})
			return
		}
		n, err := s.eng.IncrMeta(r.Context(), req.Key, req.Delta)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]int64{"value": n})
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

type putRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"` // base64 编码
	TTL   int    `json:"ttl"`
	Layer int    `json:"layer,omitempty"`
}

type invRequest struct {
	Key   string `json:"key"`
	Layer int    `json:"layer,omitempty"`
}

type warmRequest struct {
	Keys []string `json:"keys"`
}

type metaRequest struct {
	Key   string `json:"key"`
	Delta int64  `json:"delta"`
}

// entryViewOf is intentionally unused; kept to document the JSON shape.
var _ = entryViewOf

// EntryView is the JSON representation of a cache entry.
type EntryView struct {
	Key        string `json:"key"`
	Value      string `json:"value"`
	Layer      int    `json:"layer"`
	TTL        int    `json:"ttl"`
	Expires    string `json:"expires"`
	Created    string `json:"created"`
	Updated    string `json:"updated"`
	Hits       int64  `json:"hits"`
	Generation uint64 `json:"generation"`
	Pinned     bool   `json:"pinned"`
	ETag       string `json:"etag"`
}

func entryViewOf() {} // document helper

func entryView(e types.Entry) EntryView {
	return EntryView{
		Key: e.Key, Value: base64.StdEncoding.EncodeToString(e.Value),
		Layer: e.Layer, TTL: e.TTL, Expires: e.Expires,
		Created: e.Created, Updated: e.Updated, Hits: e.Hits,
		Generation: e.Generation, Pinned: e.Pinned, ETag: e.ETag,
	}
}

func decodeValue(s string) ([]byte, error) {
	if s == "" {
		return nil, nil
	}
	return base64.StdEncoding.DecodeString(s)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func statusOf(err error) int {
	switch err {
	case types.ErrInvalid, types.ErrLayer:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrQuota, types.ErrConflict:
		return 409
	case types.ErrCanceled:
		return 499
	case types.ErrOrigin:
		return 502
	default:
		return 500
	}
}
