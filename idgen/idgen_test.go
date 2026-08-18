package idgen_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/idgen"
)

func TestNextUnique(t *testing.T) {
	a := idgen.Next("x", nil)
	b := idgen.Next("x", nil)
	if a == b {
		t.Fatal("not unique")
	}
	if len(a) != 64 {
		t.Fatalf("len %d", len(a))
	}
}

func TestMany(t *testing.T) {
	out := idgen.Many("y", 3)
	if len(out) != 3 {
		t.Fatalf("many %d", len(out))
	}
}

func TestGen(t *testing.T) {
	if idgen.Gen("s", 1) != "s-0000000001" {
		t.Fatalf("gen %s", idgen.Gen("s", 1))
	}
}

func TestShort(t *testing.T) {
	s := idgen.Short("0123456789abcdef0123")
	if len(s) != 16 {
		t.Fatalf("short %d", len(s))
	}
}
