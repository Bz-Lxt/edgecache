package segment_test

import (
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/edgecache/segment"
)

func TestStorePutGet(t *testing.T) {
	s := segment.NewStore(t.TempDir())
	body := []byte("hello segment")
	name, err := s.Put("key1", body)
	if err != nil {
		t.Fatal(err)
	}
	if name == "" {
		t.Fatal("empty segment name")
	}
	got, err := s.Get("key1")
	if err != nil || string(got) != string(body) {
		t.Fatalf("get %s %v", got, err)
	}
}

func TestStoreDelete(t *testing.T) {
	s := segment.NewStore(t.TempDir())
	_, _ = s.Put("key1", []byte("v"))
	if err := s.Delete("key1"); err != nil {
		t.Fatal(err)
	}
	if s.Has("key1") {
		t.Fatal("should be gone")
	}
}

func TestStoreCorruptReturnsError(t *testing.T) {
	dir := t.TempDir()
	s := segment.NewStore(dir)
	_, _ = s.Put("key1", []byte("data"))
	// 破坏段文件内容
	name := segment.Name("key1")
	if err := writeFile(filepath.Join(dir, name), []byte("corrupt")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("key1"); err == nil {
		t.Fatal("expected checksum error")
	}
}

func TestStoreList(t *testing.T) {
	s := segment.NewStore(t.TempDir())
	for i := 0; i < 3; i++ {
		_, _ = s.Put(string(rune('a'+i)), []byte("v"))
	}
	names, err := s.Names()
	if err != nil || len(names) != 3 {
		t.Fatalf("names %d %v", len(names), err)
	}
	sz, err := s.Size()
	if err != nil || sz == 0 {
		t.Fatalf("size %d %v", sz, err)
	}
}

func writeFile(path string, body []byte) error {
	return segment.Write(filepath.Dir(path), filepath.Base(path), body)
}
