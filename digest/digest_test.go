package digest_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/digest"
)

func TestSumStable(t *testing.T) {
	if digest.SumString("abc") != digest.SumString("abc") {
		t.Fatal("sum not stable")
	}
	if digest.SumString("abc") == digest.SumString("abd") {
		t.Fatal("collision")
	}
}

func TestEncodeDecode(t *testing.T) {
	in := []byte{0xde, 0xad, 0xbe, 0xef}
	s := digest.Encode(in)
	out, err := digest.Decode(s)
	if err != nil || len(out) != 4 || out[0] != 0xde {
		t.Fatalf("decode %v %v", out, err)
	}
}

func TestStream(t *testing.T) {
	s := digest.NewStream()
	_, _ = s.Write([]byte("hello"))
	a := s.Sum()
	if a != digest.SumString("hello") {
		t.Fatalf("stream %s vs %s", a, digest.SumString("hello"))
	}
}

func TestBucket(t *testing.T) {
	if digest.Bucket("k", 0) != 0 {
		t.Fatal("zero bucket")
	}
	for i := 0; i < 100; i++ {
		b := digest.Bucket("k", 8)
		if b < 0 || b >= 8 {
			t.Fatalf("bucket out of range %d", b)
		}
	}
}

func TestShort(t *testing.T) {
	s := digest.SumString("hello world")
	if len(digest.Short(s, 8)) != 8 {
		t.Fatal("short len")
	}
}

func TestMask(t *testing.T) {
	s := digest.SumString("hello")
	if m := digest.Mask(s); m == s {
		t.Fatal("mask unchanged")
	}
}
