package config_test

import (
	"os"
	"testing"

	"github.com/Bz-Lxt/edgecache/config"
)

func TestFromEnv(t *testing.T) {
	os.Setenv("EDGECACHE_DIR", "/tmp/ec")
	os.Setenv("EDGECACHE_ADDR", ":9999")
	os.Setenv("EDGECACHE_ORIGIN", "/tmp/origin")
	os.Setenv("EDGECACHE_L1CAP", "32")
	defer os.Unsetenv("EDGECACHE_DIR")
	defer os.Unsetenv("EDGECACHE_ADDR")
	defer os.Unsetenv("EDGECACHE_ORIGIN")
	defer os.Unsetenv("EDGECACHE_L1CAP")
	c := config.FromEnv(config.Config{})
	if c.Dir != "/tmp/ec" || c.Addr != ":9999" || c.Origin != "/tmp/origin" || c.L1Cap != 32 {
		t.Fatalf("env %+v", c)
	}
}

func TestNormalizeDefaults(t *testing.T) {
	c, err := config.Normalize(config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "data" || c.Addr != ":8080" || c.L1Cap != 1024 {
		t.Fatalf("defaults %+v", c)
	}
}

func TestNormalizeBadAddr(t *testing.T) {
	if _, err := config.Normalize(config.Config{Addr: "bad"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidDir(t *testing.T) {
	if !config.ValidDir("/data") {
		t.Fatal("valid dir")
	}
	if config.ValidDir("/") {
		t.Fatal("root invalid")
	}
}
