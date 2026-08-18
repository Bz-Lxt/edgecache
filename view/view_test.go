package view_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/types"
	"github.com/Bz-Lxt/edgecache/view"
)

func items() []types.Summary {
	return []types.Summary{
		{Key: "a", Layer: types.LayerL1, Bytes: 10, Generation: 1, Pinned: true},
		{Key: "b", Layer: types.LayerL2, Bytes: 20, Generation: 2},
		{Key: "c", Layer: types.LayerL1, Bytes: 30, Generation: 1},
	}
}

func TestPagePaginate(t *testing.T) {
	p := view.NewPage("list").WithItems(items())
	page := p.Paginate(0, 2)
	if len(page.Items) != 2 || !page.HasMore {
		t.Fatalf("page %+v", page)
	}
}

func TestGroupByLayer(t *testing.T) {
	g := view.GroupByLayer(items())
	if len(g[types.LayerL1]) != 2 || len(g[types.LayerL2]) != 1 {
		t.Fatalf("group %+v", g)
	}
}

func TestTotals(t *testing.T) {
	byLayer, count := view.Totals(items())
	if byLayer[types.LayerL1] != 40 || count[types.LayerL2] != 1 {
		t.Fatalf("totals %+v %v", byLayer, count)
	}
}

func TestPickPinned(t *testing.T) {
	pinned := view.PickPinned(items())
	if len(pinned) != 1 || pinned[0].Key != "a" {
		t.Fatalf("pinned %+v", pinned)
	}
}

func TestKeys(t *testing.T) {
	if len(view.Keys(items())) != 3 {
		t.Fatal("keys")
	}
}
