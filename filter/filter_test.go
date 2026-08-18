package filter_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/filter"
)

func TestGlob(t *testing.T) {
	cases := []struct {
		pat, key string
		want     bool
	}{
		{"*", "anything", true},
		{"hello", "hello", true},
		{"hello", "world", false},
		{"user:*", "user:42", true},
		{"user:*", "admin:1", false},
		{"*.log", "app.log", true},
	}
	for _, c := range cases {
		if got := filter.Match(c.pat, c.key); got != c.want {
			t.Fatalf("match %q %q = %v want %v", c.pat, c.key, got, c.want)
		}
	}
}

func TestSet(t *testing.T) {
	s := filter.FromSlice([]string{"a", "b", "a"})
	if s.Len() != 2 {
		t.Fatalf("set len %d", s.Len())
	}
	if !s.Has("a") {
		t.Fatal("has a")
	}
}

func TestContainsAny(t *testing.T) {
	out := filter.ContainsAny([]string{"a", "b", "c"}, []string{"b*"})
	if len(out) != 1 || out[0] != "b" {
		t.Fatalf("contains any %v", out)
	}
}
