package textutil_test

import (
	"strings"
	"testing"

	"github.com/Bz-Lxt/edgecache/textutil"
)

func TestTableRenderBasic(t *testing.T) {
	tbl := textutil.NewTable().
		Header("key", "hits").
		Row("a", "3").
		Row("bb", "12")
	out := tbl.Render()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 4 { // header + sep + 2 rows
		t.Fatalf("lines %d: %q", len(lines), out)
	}
	if lines[0][:1] != "k" {
		t.Fatalf("header line %q", lines[0])
	}
	if !strings.HasPrefix(lines[2], "a ") {
		t.Fatalf("row a not aligned: %q", lines[2])
	}
}

func TestTableEmpty(t *testing.T) {
	out := textutil.NewTable().Render()
	if out != "" {
		t.Fatalf("empty table should render empty, got %q", out)
	}
}

func TestTableRowPads(t *testing.T) {
	tbl := textutil.NewTable().
		Header("k", "v").
		Row("short", "x") // v 短于表头
	out := tbl.Render()
	if !strings.Contains(out, "short  x") {
		t.Fatalf("expected alignment, got %q", out)
	}
}

func TestTableCountAndCols(t *testing.T) {
	tbl := textutil.NewTable().Header("a", "b").Row("1", "2").Row("3", "4")
	if tbl.CountRows() != 2 {
		t.Fatalf("rows %d", tbl.CountRows())
	}
	if tbl.Cols() != 2 {
		t.Fatalf("cols %d", tbl.Cols())
	}
}

func TestRepeatRow(t *testing.T) {
	r := textutil.RepeatRow("x", 3)
	if len(r) != 3 || r[0] != "x" || r[2] != "x" {
		t.Fatalf("repeatrow %v", r)
	}
}

func TestIntRow(t *testing.T) {
	r := textutil.IntRow([]int64{1, 22, 333})
	if r[0] != "1" || r[1] != "22" || r[2] != "333" {
		t.Fatalf("introw %v", r)
	}
}
