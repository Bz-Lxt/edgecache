package cursor_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/cursor"
	"github.com/Bz-Lxt/edgecache/types"
)

func items() []types.Summary {
	return []types.Summary{
		{Key: "a", Hits: 1, Layer: types.LayerL1, Created: "2024-01-01 10:00:00"},
		{Key: "b", Hits: 3, Layer: types.LayerL2, Created: "2024-01-01 09:00:00"},
		{Key: "c", Hits: 2, Layer: types.LayerL1, Created: "2024-01-01 11:00:00"},
	}
}

func TestCursorNext(t *testing.T) {
	c := cursor.New(items())
	n := 0
	for c.HasNext() {
		if _, ok := c.Next(); ok {
			n++
		}
	}
	if n != 3 {
		t.Fatalf("next %d", n)
	}
}

func TestSortByHits(t *testing.T) {
	sorted := cursor.SortByHits(items())
	if sorted[0].Key != "b" {
		t.Fatalf("top hit %s", sorted[0].Key)
	}
}

func TestPage(t *testing.T) {
	c := cursor.New(items())
	page := c.Page(1, 2)
	if len(page) != 2 || page[0].Key != "b" {
		t.Fatalf("page %v", page)
	}
}

func TestFilterExpired(t *testing.T) {
	in := []types.Summary{
		{Key: "a", Expires: "2024-01-01 09:00:00"},
		{Key: "b", Expires: ""},
	}
	exp := cursor.FilterExpired(in, "2024-01-01 10:00:00")
	if len(exp) != 1 || exp[0].Key != "a" {
		t.Fatalf("expired %v", exp)
	}
}
