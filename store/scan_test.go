package store_test

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/edgecache/types"
)

func TestScanEntriesPaginated(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		_ = db.PutEntry(ctx, types.Entry{Key: string(rune('a' + i)), Layer: types.LayerL1, Value: []byte("v"), Created: "t", Updated: "t"})
	}
	page, err := db.ScanEntries(ctx, 0, 0, 2)
	if err != nil || len(page) != 2 {
		t.Fatalf("first page %d %v", len(page), err)
	}
	page2, err := db.ScanEntries(ctx, 0, 2, 2)
	if err != nil || len(page2) != 2 {
		t.Fatalf("second page %d %v", len(page2), err)
	}
}

func TestScanEntriesByLayer(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutEntry(ctx, types.Entry{Key: "l1", Layer: types.LayerL1, Value: []byte("v"), Created: "t", Updated: "t"})
	_ = db.PutEntry(ctx, types.Entry{Key: "l2", Layer: types.LayerL2, Value: []byte("v"), Created: "t", Updated: "t"})
	ents, err := db.ScanEntries(ctx, types.LayerL2, 0, 100)
	if err != nil || len(ents) != 1 || ents[0].Key != "l2" {
		t.Fatalf("layer scan %+v %v", ents, err)
	}
}

func TestEntriesByGeneration(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutEntry(ctx, types.Entry{Key: "g1", Layer: 1, Value: []byte("v"), Generation: 5, Created: "t", Updated: "t"})
	_ = db.PutEntry(ctx, types.Entry{Key: "g2", Layer: 1, Value: []byte("v"), Generation: 9, Created: "t", Updated: "t"})
	ents, err := db.EntriesByGeneration(ctx, 5)
	if err != nil || len(ents) != 1 || ents[0].Key != "g1" {
		t.Fatalf("by gen %+v %v", ents, err)
	}
}

func TestPinnedEntries(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutEntry(ctx, types.Entry{Key: "p", Layer: 1, Value: []byte("v"), Pinned: true, Created: "t", Updated: "t"})
	_ = db.PutEntry(ctx, types.Entry{Key: "u", Layer: 1, Value: []byte("v"), Pinned: false, Created: "t", Updated: "t"})
	ents, err := db.PinnedEntries(ctx)
	if err != nil || len(ents) != 1 || ents[0].Key != "p" {
		t.Fatalf("pinned %+v %v", ents, err)
	}
}

func TestExpiredEntries(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutEntry(ctx, types.Entry{Key: "exp", Layer: 1, Value: []byte("v"), Expires: "2020-01-01 00:00:00", Created: "t", Updated: "t"})
	_ = db.PutEntry(ctx, types.Entry{Key: "live", Layer: 1, Value: []byte("v"), Expires: "2030-01-01 00:00:00", Created: "t", Updated: "t"})
	ents, err := db.ExpiredEntries(ctx, "2026-01-01 00:00:00")
	if err != nil || len(ents) != 1 || ents[0].Key != "exp" {
		t.Fatalf("expired %+v %v", ents, err)
	}
	if ents, _ := db.ExpiredEntries(ctx, ""); ents != nil {
		t.Fatalf("empty now should return nil, got %v", ents)
	}
}

func TestEntryKeys(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	for _, k := range []string{"a", "b", "c"} {
		_ = db.PutEntry(ctx, types.Entry{Key: k, Layer: 1, Value: []byte("v"), Created: "t", Updated: "t"})
	}
	keys, err := db.EntryKeys(ctx)
	if err != nil || len(keys) != 3 {
		t.Fatalf("entry keys %v %v", keys, err)
	}
}
