package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/store"
	"github.com/Bz-Lxt/edgecache/types"
)

func newDB(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "cache.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestPutGetEntry(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	e := types.Entry{Key: "k", Layer: types.LayerL1, Value: []byte("v"), Created: "t", Updated: "t"}
	if err := db.PutEntry(ctx, e); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetEntry(ctx, "k")
	if err != nil || string(got.Value) != "v" {
		t.Fatalf("get %+v %v", got, err)
	}
}

func TestGetMissing(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	if _, err := db.GetEntry(context.Background(), "nope"); err != types.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestDeleteEntry(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutEntry(ctx, types.Entry{Key: "d", Layer: types.LayerL1, Value: []byte("v"), Created: "t", Updated: "t"})
	if err := db.DeleteEntry(ctx, "d"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetEntry(ctx, "d"); err != types.ErrNotFound {
		t.Fatalf("after delete want not found, got %v", err)
	}
}

func TestMetaRoundTrip(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	if err := db.SetMeta(ctx, "g", "1"); err != nil {
		t.Fatal(err)
	}
	v, err := db.Meta(ctx, "g")
	if err != nil || v != "1" {
		t.Fatalf("meta %s %v", v, err)
	}
}

func TestListEntries(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = db.PutEntry(ctx, types.Entry{Key: string(rune('a' + i)), Layer: types.LayerL1, Value: []byte("v"), Created: "t", Updated: "t"})
	}
	ents, err := db.ListEntries(ctx)
	if err != nil || len(ents) != 3 {
		t.Fatalf("list %d %v", len(ents), err)
	}
}

func TestErrorsRoundTrip(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	_ = db.PutError(ctx, types.LayerError{Stamp: "t", Op: "put", Key: "k", Layer: 1, Reason: "boom"})
	errs, err := db.RecentErrors(ctx, 10)
	if err != nil || len(errs) != 1 || errs[0].Reason != "boom" {
		t.Fatalf("errors %+v %v", errs, err)
	}
}

func TestGenerationRoundTrip(t *testing.T) {
	db := newDB(t)
	defer db.Close()
	ctx := context.Background()
	if err := db.PutGeneration(ctx, 7, "t", "note"); err != nil {
		t.Fatal(err)
	}
	cur, err := db.CurrentGeneration(ctx)
	if err != nil || cur != 7 {
		t.Fatalf("current gen %d %v", cur, err)
	}
}
