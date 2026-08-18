package ledger_test

import (
	"strings"
	"testing"

	"github.com/Bz-Lxt/edgecache/ledger"
)

func TestRecordList(t *testing.T) {
	l := ledger.New(8)
	l.Record("put", "a", "t1", 1, "")
	l.Record("invalidate", "a", "t2", 0, "")
	all := l.List()
	if len(all) != 2 {
		t.Fatalf("list %d", len(all))
	}
	if all[0].Seq != 1 || all[1].Seq != 2 {
		t.Fatalf("seq order %+v", all)
	}
}

func TestRing(t *testing.T) {
	l := ledger.New(4)
	for i := 0; i < 6; i++ {
		l.Record("op", "k", "t", 0, "")
	}
	if len(l.List()) != 4 {
		t.Fatalf("ring %d", len(l.List()))
	}
}

func TestExportImportCSV(t *testing.T) {
	l := ledger.New(8)
	l.Record("put", "a", "t1", 1, "n1")
	l.Record("invalidate", "a", "t2", 0, "")
	var sb strings.Builder
	if err := ledger.ExportCSV(&sb, l.List()); err != nil {
		t.Fatal(err)
	}
	got, err := ledger.ImportCSV(sb.String())
	if err != nil || len(got) != 2 {
		t.Fatalf("import %d %v", len(got), err)
	}
}

func TestSummarize(t *testing.T) {
	entries := []ledger.Entry{
		{Op: "put", Stamp: "2024-01-01 09:00:00"},
		{Op: "put", Stamp: "2024-01-01 10:00:00"},
		{Op: "invalidate", Stamp: "2024-01-01 11:00:00"},
	}
	s := ledger.Summarize(entries)
	if s.ByOp["put"] != 2 || s.FirstByOp["put"] != "2024-01-01 09:00:00" {
		t.Fatalf("summarize %+v", s)
	}
}
