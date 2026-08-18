package filter_test

import (
	"testing"

	"github.com/Bz-Lext/edgecache/filter"
)

func TestGlobMatcher(t *testing.T) {
	m := filter.Glob{Pattern: "user:*"}
	if !m.Match("user:1") {
		t.Fatal("should match user:1")
	}
	if m.Match("order:1") {
		t.Fatal("should not match order:1")
	}
}

func TestRegexMatcher(t *testing.T) {
	m, err := filter.NewRegex(`^user:\d+$`)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Match("user:42") {
		t.Fatal("should match user:42")
	}
	if m.Match("user:abc") {
		t.Fatal("should not match user:abc")
	}
}

func TestRegexBadPatternNeverMatches(t *testing.T) {
	m := filter.MustNewRegex("(")
	if m.Match("anything") {
		t.Fatal("bad regex should never match")
	}
}

func TestAllMatcher(t *testing.T) {
	all := filter.All{Parts: []filter.Matcher{
		filter.Glob{Pattern: "user:*"},
		filter.Glob{Pattern: "*:42"},
	}}
	if !all.Match("user:42") {
		t.Fatal("both should match user:42")
	}
	if all.Match("user:1") {
		t.Fatal("only first matches user:1")
	}
}

func TestAnyMatcher(t *testing.T) {
	any := filter.Any{Parts: []filter.Matcher{
		filter.Glob{Pattern: "a:*"},
		filter.Glob{Pattern: "b:*"},
	}}
	if !any.Match("a:1") || !any.Match("b:1") {
		t.Fatal("should match a:* or b:*")
	}
	if any.Match("c:1") {
		t.Fatal("should not match c:1")
	}
	if any.Match("x") {
		t.Fatal("empty any should not match")
	}
}

func TestNoneMatcher(t *testing.T) {
	n := filter.None{Inner: filter.Glob{Pattern: "a:*"}}
	if !n.Match("b:1") {
		t.Fatal("should match non-a")
	}
	if n.Match("a:1") {
		t.Fatal("should not match a")
	}
}

func TestCacheMatcher(t *testing.T) {
	calls := 0
	inner := filter.MatcherFunc(func(string) bool {
		calls++
		return true
	})
	c := filter.NewCache(inner)
	c.Match("k")
	c.Match("k")
	c.Match("k")
	if calls != 1 {
		t.Fatalf("expected 1 inner call, got %d", calls)
	}
}

func TestSelectAndCount(t *testing.T) {
	keys := []string{"a:1", "b:1", "a:2", "c:1"}
	m := filter.Glob{Pattern: "a:*"}
	sel := filter.Select(keys, m)
	if len(sel) != 2 || sel[0] != "a:1" || sel[1] != "a:2" {
		t.Fatalf("select %v", sel)
	}
	if n := filter.Count(keys, m); n != 2 {
		t.Fatalf("count %d", n)
	}
}

func TestPrefixOfDedups(t *testing.T) {
	keys := []string{"ab1", "ab2", "cd1", "ab1"}
	out := filter.PrefixOf(keys, "ab")
	if len(out) != 2 {
		t.Fatalf("prefixof %v", out)
	}
}
