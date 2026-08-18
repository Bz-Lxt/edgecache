package idgen_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/idgen"
)

func TestPrefixedNextAndParse(t *testing.T) {
	p := idgen.NewPrefixed("user")
	id := p.Next()
	prefix, seq, err := idgen.Parse(id)
	if err != nil {
		t.Fatalf("parse %s: %v", id, err)
	}
	if prefix != "user" {
		t.Fatalf("prefix %s", prefix)
	}
	if seq != 1 {
		t.Fatalf("seq %d", seq)
	}
}

func TestPrefixedMonotonic(t *testing.T) {
	p := idgen.NewPrefixed("tx")
	a := p.Next()
	b := p.Next()
	if a == b {
		t.Fatal("ids should differ")
	}
	_, sa, _ := idgen.Parse(a)
	_, sb, _ := idgen.Parse(b)
	if sb != sa+1 {
		t.Fatalf("seq not monotonic: %d %d", sa, sb)
	}
}

func TestPrefixedSanitizesPrefix(t *testing.T) {
	p := idgen.NewPrefixed("weird/prefix!")
	id := p.Next()
	prefix, _, err := idgen.Parse(id)
	if err != nil {
		t.Fatalf("parse %s: %v", id, err)
	}
	if prefix == "weird/prefix!" {
		t.Fatalf("prefix not sanitized: %q", prefix)
	}
}

func TestPrefixedDefaultPrefix(t *testing.T) {
	p := idgen.NewPrefixed("")
	id := p.Next()
	prefix, _, err := idgen.Parse(id)
	if err != nil || prefix != "id" {
		t.Fatalf("default prefix: %s %v", prefix, err)
	}
}

func TestParseRejectsBadFormat(t *testing.T) {
	if _, _, err := idgen.Parse("noseparator"); err == nil {
		t.Fatal("should reject bad format")
	}
}

func TestParseRejectsBadChecksum(t *testing.T) {
	// 合法格式但校验位被篡改
	p := idgen.NewPrefixed("user")
	id := p.Next()
	tampered := id[:len(id)-4] + "0000"
	if _, _, err := idgen.Parse(tampered); err == nil {
		t.Fatal("should reject bad checksum")
	}
}

func TestValid(t *testing.T) {
	p := idgen.NewPrefixed("ok")
	id := p.Next()
	if !idgen.Valid(id) {
		t.Fatal("valid should be true for generated id")
	}
	if idgen.Valid("garbage") {
		t.Fatal("valid should be false for garbage")
	}
}

func TestWithStampAndAge(t *testing.T) {
	s := idgen.WithStamp("evt", nil)
	if s == "" {
		t.Fatal("stamp id should be non-empty")
	}
	// 刚生成的戳，年龄应很小（0 或接近 0）
	if a := idgen.Age(s, nil); a < 0 || a > 60 {
		t.Fatalf("age %d", a)
	}
}
