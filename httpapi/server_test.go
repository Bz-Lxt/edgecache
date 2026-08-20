package httpapi_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/edgecache/config"
	"github.com/Bz-Lxt/edgecache/engine"
	"github.com/Bz-Lxt/edgecache/httpapi"
	"github.com/Bz-Lxt/edgecache/origin"
)

func newServer(t *testing.T) (*httpapi.Server, *engine.Engine) {
	t.Helper()
	dir := t.TempDir()
	originDir := filepath.Join(dir, "origin")
	if err := os.MkdirAll(originDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := origin.NewLocal(originDir).Write(context.Background(), "hello", []byte("world")); err != nil {
		t.Fatal(err)
	}
	eng, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Origin: originDir, L1Cap: 8})
	if err != nil {
		t.Fatal(err)
	}
	srv := httpapi.New(eng, ":0", "")
	return srv, eng
}

func do(s *httpapi.Server, method, path string, body any) *httptest.ResponseRecorder {
	var buf *bytes.Buffer
	if body != nil {
		raw, _ := json.Marshal(body)
		buf = bytes.NewBuffer(raw)
	} else {
		buf = &bytes.Buffer{}
	}
	r := httptest.NewRequest(method, path, buf)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, r)
	return rr
}

func decode(rr *httptest.ResponseRecorder, v any) {
	_ = json.Unmarshal(rr.Body.Bytes(), v)
}

func TestHealth(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/health", nil)
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}
	var m map[string]string
	decode(rr, &m)
	if m["status"] != "ok" {
		t.Fatalf("health body %v", m)
	}
}

func TestOpsPage(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/", nil)
	if rr.Code != 200 {
		t.Fatalf("index %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("content-type %s", ct)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("edgecache")) {
		t.Fatalf("ops page missing title: %s", rr.Body.String())
	}
}

func TestPutGetInvalidateEvict(t *testing.T) {
	s, _ := newServer(t)
	val := base64.StdEncoding.EncodeToString([]byte("payload"))
	rr := do(s, http.MethodPost, "/v1/cache", map[string]any{"key": "k1", "value": val, "ttl": 0, "layer": 1})
	if rr.Code != 201 {
		t.Fatalf("put %d %s", rr.Code, rr.Body.String())
	}
	rr = do(s, http.MethodGet, "/v1/cache?key=k1", nil)
	if rr.Code != 200 {
		t.Fatalf("get %d", rr.Code)
	}
	var ent map[string]any
	decode(rr, &ent)
	if ent["key"] != "k1" {
		t.Fatalf("entry %v", ent)
	}
	rr = do(s, http.MethodPost, "/v1/invalidate", map[string]any{"key": "k1"})
	if rr.Code != 200 {
		t.Fatalf("invalidate %d", rr.Code)
	}
	rr = do(s, http.MethodGet, "/v1/cache?key=k1", nil)
	if rr.Code != 404 {
		t.Fatalf("after invalidate get %d", rr.Code)
	}
}

func TestOriginBackfillViaGet(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/v1/cache?key=hello", nil)
	if rr.Code != 200 {
		t.Fatalf("get origin %d %s", rr.Code, rr.Body.String())
	}
	var ent map[string]any
	decode(rr, &ent)
	b, _ := base64.StdEncoding.DecodeString(ent["value"].(string))
	if string(b) != "world" {
		t.Fatalf("origin value %s", b)
	}
}

func TestWarm(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodPost, "/v1/warm", map[string]any{"keys": []string{"hello"}})
	if rr.Code != 200 {
		t.Fatalf("warm %d %s", rr.Code, rr.Body.String())
	}
}

func TestStats(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/v1/stats", nil)
	if rr.Code != 200 {
		t.Fatalf("stats %d", rr.Code)
	}
	var st map[string]any
	decode(rr, &st)
	if st["capacity"] == nil {
		t.Fatalf("stats body %v", st)
	}
}

func TestEntries(t *testing.T) {
	s, _ := newServer(t)
	val := base64.StdEncoding.EncodeToString([]byte("x"))
	do(s, http.MethodPost, "/v1/cache", map[string]any{"key": "e1", "value": val, "layer": 1})
	rr := do(s, http.MethodGet, "/v1/entries", nil)
	if rr.Code != 200 {
		t.Fatalf("entries %d", rr.Code)
	}
	var items []map[string]any
	decode(rr, &items)
	if len(items) == 0 {
		t.Fatalf("entries empty")
	}
}

func TestErrors(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodGet, "/v1/errors", nil)
	if rr.Code != 200 {
		t.Fatalf("errors %d", rr.Code)
	}
}

func TestMetaIncrEndpoint(t *testing.T) {
	s, _ := newServer(t)
	rr := do(s, http.MethodPost, "/v1/meta", map[string]any{"key": "c", "delta": 5})
	if rr.Code != 200 {
		t.Fatalf("incr %d %s", rr.Code, rr.Body.String())
	}
	var m map[string]int64
	decode(rr, &m)
	if m["value"] != 5 {
		t.Fatalf("value %d", m["value"])
	}
	rr = do(s, http.MethodGet, "/v1/meta?key=c", nil)
	if rr.Code != 200 {
		t.Fatalf("meta %d", rr.Code)
	}
	var g map[string]string
	decode(rr, &g)
	if g["value"] != "5" {
		t.Fatalf("meta value %s", g["value"])
	}
}
