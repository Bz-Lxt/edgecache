package textutil_test

import (
	"strings"
	"testing"

	"github.com/Bz-Lxt/edgecache/textutil"
)

func TestClip(t *testing.T) {
	if textutil.Clip("  hello  ", 3) != "hel" {
		t.Fatal("clip")
	}
	if !textutil.NonEmpty(" x ") {
		t.Fatal("nonempty")
	}
}

func TestSplitCSV(t *testing.T) {
	out := textutil.SplitCSV("a, b ,,c")
	if len(out) != 3 || out[2] != "c" {
		t.Fatalf("splitcsv %v", out)
	}
}

func TestChunkConcat(t *testing.T) {
	parts := textutil.Chunk([]byte("abcdef"), 2)
	if len(parts) != 3 {
		t.Fatalf("chunk %d", len(parts))
	}
	if string(textutil.Concat(parts)) != "abcdef" {
		t.Fatal("concat")
	}
}

func TestEscapeHTML(t *testing.T) {
	if got := textutil.EscapeHTML(`<a>"x"</a>`); !strings.Contains(got, "&lt;") || !strings.Contains(got, "&quot;") {
		t.Fatalf("escape html %s", got)
	}
}

func TestEscapeURLRoundtrip(t *testing.T) {
	in := "hello world & friends"
	enc := textutil.EscapeURL(in)
	if textutil.UnescapeURL(enc) != in {
		t.Fatalf("url roundtrip %s -> %s -> %s", in, enc, textutil.UnescapeURL(enc))
	}
}

func TestHumanBytes(t *testing.T) {
	if textutil.HumanBytes(0) != "0B" {
		t.Fatal("zero bytes")
	}
	if !strings.HasSuffix(textutil.HumanBytes(2048), "KiB") {
		t.Fatalf("kib %s", textutil.HumanBytes(2048))
	}
}

func TestSplitLines(t *testing.T) {
	lines := textutil.SplitLines("a\nb\nc")
	if len(lines) != 3 {
		t.Fatalf("lines %d", len(lines))
	}
}
