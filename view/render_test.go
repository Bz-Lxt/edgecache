package view_test

import (
	"strings"
	"testing"

	"github.com/Bz-Lxt/edgecache/types"
	"github.com/Bz-Lxt/edgecache/view"
)

func TestRenderTableHeader(t *testing.T) {
	items := []types.Summary{
		{Key: "a", Layer: 1, TTL: 60, Hits: 3, Bytes: 10, Expires: "2026-01-01 00:00:00"},
		{Key: "bb", Layer: 2, TTL: 0, Hits: 12, Bytes: 100, Expires: ""},
	}
	out := view.RenderTable(items)
	if !strings.Contains(out, "key") || !strings.Contains(out, "hits") {
		t.Fatalf("missing header: %q", out)
	}
	if !strings.Contains(out, "bb") {
		t.Fatalf("missing row: %q", out)
	}
}

func TestRenderTableEmpty(t *testing.T) {
	out := view.RenderTable(nil)
	if !strings.Contains(out, "empty") {
		t.Fatalf("empty should say empty: %q", out)
	}
}

func TestRenderErrorsHeader(t *testing.T) {
	errs := []types.LayerError{
		{Stamp: "2026-01-01 00:00:00", Op: "put", Key: "k", Layer: 1, Reason: "boom"},
	}
	out := view.RenderErrors(errs)
	if !strings.Contains(out, "boom") || !strings.Contains(out, "op") {
		t.Fatalf("missing error row: %q", out)
	}
}

func TestRenderErrorsEmpty(t *testing.T) {
	out := view.RenderErrors(nil)
	if !strings.Contains(out, "no errors") {
		t.Fatalf("empty errors: %q", out)
	}
}

func TestRenderPageWithStats(t *testing.T) {
	stats := types.Stats{L1Size: 2, L2Size: 1, Capacity: 10, Generation: 3}
	p := view.NewPage("Cache").WithStats(stats)
	out := view.RenderPage(p)
	if !strings.Contains(out, "Cache") || !strings.Contains(out, "l1=2") {
		t.Fatalf("page render: %q", out)
	}
}

func TestRenderPageWithItems(t *testing.T) {
	items := []types.Summary{{Key: "x", Layer: 1, Hits: 1}}
	p := view.NewPage("Entries").WithItems(items)
	out := view.RenderPage(p)
	if !strings.Contains(out, "x") {
		t.Fatalf("page items: %q", out)
	}
}
