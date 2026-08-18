package wal_test

import (
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/edgecache/wal"
)

func TestAppendReplay(t *testing.T) {
	dir := t.TempDir()
	j, err := wal.Open(filepath.Join(dir, "cache.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(wal.Record{Op: "put", Body: []byte(`{"key":"a"}`), Stamp: "t1"}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(wal.Record{Op: "invalidate", Body: []byte(`{"key":"a"}`), Stamp: "t2"}); err != nil {
		t.Fatal(err)
	}
	recs, err := wal.ReplayFile(j.Path())
	if err != nil || len(recs) != 2 {
		t.Fatalf("replay %d %v", len(recs), err)
	}
	if recs[1].Seq != 2 {
		t.Fatalf("seq %d", recs[1].Seq)
	}
}

func TestReopenRestoresSeq(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "cache.wal")
	j, err := wal.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	_ = j.Append(wal.Record{Op: "put", Body: []byte(`{}`)})
	_ = j.Append(wal.Record{Op: "put", Body: []byte(`{}`)})
	_ = j.Close()
	j2, err := wal.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer j2.Close()
	if got := j2.NextSeq(); got != 3 {
		t.Fatalf("next seq %d", got)
	}
}

func TestEncodeDecode(t *testing.T) {
	rec := wal.Record{Op: "put", Seq: 5, Body: []byte(`{"key":"x"}`), Stamp: "t"}
	frame, err := wal.Encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	out, err := wal.Decode(frame)
	if err != nil || out.Op != "put" || out.Seq != 5 {
		t.Fatalf("decode %+v %v", out, err)
	}
}

func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "cache.wal")
	j, err := wal.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i := 0; i < 5; i++ {
		_ = j.Append(wal.Record{Op: "put", Body: []byte(`{}`)})
	}
	if err := j.TruncatePrefix(4); err != nil {
		t.Fatal(err)
	}
	recs, err := wal.ReplayFile(p)
	if err != nil || len(recs) != 2 {
		t.Fatalf("after truncate %d %v", len(recs), err)
	}
}

func TestCountByOp(t *testing.T) {
	recs := []wal.Record{
		{Op: "put"}, {Op: "put"}, {Op: "invalidate"},
	}
	m := wal.CountByOp(recs)
	if m["put"] != 2 || m["invalidate"] != 1 {
		t.Fatalf("counts %v", m)
	}
}
