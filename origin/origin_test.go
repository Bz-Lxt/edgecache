package origin_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/edgecache/origin"
	"github.com/Bz-Lxt/edgecache/types"
)

func TestLocalFetch(t *testing.T) {
	dir := t.TempDir()
	l := origin.NewLocal(dir)
	ctx := context.Background()
	if err := l.Write(ctx, "foo", []byte("bar")); err != nil {
		t.Fatal(err)
	}
	body, err := l.Fetch(ctx, "foo")
	if err != nil || string(body) != "bar" {
		t.Fatalf("fetch %s %v", body, err)
	}
}

func TestLocalMissing(t *testing.T) {
	l := origin.NewLocal(t.TempDir())
	if _, err := l.Fetch(context.Background(), "nope"); err != types.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestLocalRefresh(t *testing.T) {
	dir := t.TempDir()
	l := origin.NewLocal(dir)
	ctx := context.Background()
	_ = l.Write(ctx, "k", []byte("v1"))
	b1, _ := l.Fetch(ctx, "k")
	if string(b1) != "v1" {
		t.Fatal("first fetch")
	}
	_ = l.Write(ctx, "k", []byte("v2"))
	b2, _ := l.Fetch(ctx, "k")
	if string(b2) != "v2" {
		t.Fatalf("refreshed fetch %s", b2)
	}
}

func TestLocalKeys(t *testing.T) {
	dir := t.TempDir()
	l := origin.NewLocal(dir)
	ctx := context.Background()
	_ = l.Write(ctx, "a", []byte("1"))
	_ = l.Write(ctx, "b", []byte("2"))
	keys, err := l.Keys(ctx)
	if err != nil || len(keys) != 2 {
		t.Fatalf("keys %v %v", keys, err)
	}
}

func TestMemory(t *testing.T) {
	m := origin.NewMemory()
	m.Set("k", []byte("v"))
	b, err := m.Fetch(context.Background(), "k")
	if err != nil || string(b) != "v" {
		t.Fatalf("memory fetch %s %v", b, err)
	}
	if _, err := m.Fetch(context.Background(), "x"); err != types.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestLocalPathSafe(t *testing.T) {
	dir := t.TempDir()
	l := origin.NewLocal(dir)
	if err := l.Write(context.Background(), "..escape", []byte("x")); err != nil {
		t.Fatal(err)
	}
	// 原样文件名（含 ..）不应逃逸到目录之外
	if _, err := os.Stat(filepath.Join(dir, "..escape")); err == nil {
		t.Fatal("escaped key should not create a literal ..escape file outside dir")
	}
	// 仍可按原键读取
	b, err := l.Fetch(context.Background(), "..escape")
	if err != nil || string(b) != "x" {
		t.Fatalf("fetch escaped key %s %v", b, err)
	}
}
