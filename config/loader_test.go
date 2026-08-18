package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/edgecache/config"
)

func TestLoadFileParsesKV(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "conf")
	content := "# comment\nEDGECACHE_DIR=/data\nEDGECACHE_ADDR=:9999\n\nEDGECACHE_L1CAP=512\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := config.LoadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if m["EDGECACHE_DIR"] != "/data" {
		t.Fatalf("dir %v", m["EDGECACHE_DIR"])
	}
	if m["EDGECACHE_ADDR"] != ":9999" {
		t.Fatalf("addr %v", m["EDGECACHE_ADDR"])
	}
	if m["EDGECACHE_L1CAP"] != "512" {
		t.Fatalf("l1cap %v", m["EDGECACHE_L1CAP"])
	}
}

func TestLoadFileMissingReturnsEmpty(t *testing.T) {
	m, err := config.LoadFile(filepath.Join(t.TempDir(), "nope"))
	if err != nil || len(m) != 0 {
		t.Fatalf("expected empty, got %v %v", m, err)
	}
}

func TestOverlayApplies(t *testing.T) {
	m := map[string]string{
		"EDGECACHE_DIR":    "/d",
		"EDGECACHE_ADDR":   ":1",
		"EDGECACHE_ORIGIN": "/o",
		"EDGECACHE_L1CAP":  "8",
	}
	c := config.Overlay(config.Config{}, m)
	if c.Dir != "/d" || c.Addr != ":1" || c.Origin != "/o" || c.L1Cap != 8 {
		t.Fatalf("overlay %+v", c)
	}
}

func TestOverlaySkipsBad(t *testing.T) {
	m := map[string]string{"EDGECACHE_L1CAP": "notanum"}
	c := config.Overlay(config.Config{L1Cap: 5}, m)
	if c.L1Cap != 5 {
		t.Fatalf("bad value should not overwrite: %d", c.L1Cap)
	}
}

func TestDiffAndEqual(t *testing.T) {
	a := config.Config{Dir: "/a", L1Cap: 1}
	b := config.Config{Dir: "/b", L1Cap: 1}
	d := config.Diff(a, b)
	if len(d) != 1 || d[0] != "dir" {
		t.Fatalf("diff %v", d)
	}
	if !config.Equal(a, a) {
		t.Fatal("equal should be true for identical")
	}
	if config.Equal(a, b) {
		t.Fatal("equal should be false for different")
	}
}

func TestConfigString(t *testing.T) {
	s := config.Config{Dir: "d", Addr: ":8", Web: "w", Origin: "o", L1Cap: 1, L2Cap: 2}.String()
	if s == "" {
		t.Fatal("string should not be empty")
	}
}

func TestJoinPathIgnoresEmpty(t *testing.T) {
	if got := config.JoinPath("a", "", "b"); got != "a/b" {
		t.Fatalf("join %s", got)
	}
}
