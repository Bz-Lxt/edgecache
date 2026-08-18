package clock_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/edgecache/clock"
)

func TestBeijingOffset(t *testing.T) {
	now := clock.Beijing{}.Now()
	_, off := now.Zone()
	if off != int(clock.Offset.Seconds()) {
		t.Fatalf("offset %d want %d", off, int(clock.Offset.Seconds()))
	}
}

func TestStepClock(t *testing.T) {
	start := time.Unix(1700000000, 0).In(clock.Zone())
	s := clock.NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	if !b.After(a) {
		t.Fatalf("step not advancing: %v %v", a, b)
	}
}

func TestFormatParse(t *testing.T) {
	t1 := time.Unix(1700000000, 0).In(clock.Zone())
	s := clock.Format(t1)
	p, err := clock.Parse(s)
	if err != nil || !p.Equal(t1) {
		t.Fatalf("roundtrip %s -> %v %v", s, p, err)
	}
}

func TestExpired(t *testing.T) {
	now := "2024-01-01 12:00:00"
	exp := "2024-01-01 11:00:00"
	if !clock.Expired(now, exp) {
		t.Fatal("should be expired")
	}
	if clock.Expired(now, "") {
		t.Fatal("empty never expires")
	}
}

func TestFixedClock(t *testing.T) {
	want := time.Unix(1700000000, 0).In(clock.Zone())
	c := clock.Fixed{T: want}
	if got := c.Now(); !got.Equal(want) {
		t.Fatal("fixed clock")
	}
}
