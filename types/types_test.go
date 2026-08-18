package types_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/types"
)

func TestLayerName(t *testing.T) {
	cases := map[int]string{
		types.LayerL1:     "L1",
		types.LayerL2:     "L2",
		types.LayerOrigin: "ORIGIN",
		99:                "?",
	}
	for l, want := range cases {
		if got := types.LayerName(l); got != want {
			t.Fatalf("layer %d -> %s want %s", l, got, want)
		}
	}
}

func TestValidKey(t *testing.T) {
	if !types.ValidKey("hello") {
		t.Fatal("hello should be valid")
	}
	if types.ValidKey("") {
		t.Fatal("empty invalid")
	}
	if types.ValidKey("has space") {
		t.Fatal("space invalid")
	}
}

func TestCloneEntry(t *testing.T) {
	e := types.Entry{Key: "k", Value: []byte("v")}
	c := types.CloneEntry(e)
	c.Value[0] = 'x'
	if e.Value[0] != 'v' {
		t.Fatal("clone should be independent")
	}
}

func TestFromEntry(t *testing.T) {
	e := types.Entry{Key: "k", Value: []byte("abc"), Layer: types.LayerL1}
	s := types.FromEntry(e)
	if s.Key != "k" || s.Bytes != 3 || s.Layer != types.LayerL1 {
		t.Fatalf("summary %+v", s)
	}
}

func TestSentinelAndRetryable(t *testing.T) {
	if !types.IsRetryable(types.ErrConflict) {
		t.Fatal("conflict retryable")
	}
	if !types.IsClientError(types.ErrInvalid) {
		t.Fatal("invalid client")
	}
	if len(types.Sentinel) < 5 {
		t.Fatalf("sentinel list too short: %d", len(types.Sentinel))
	}
}

func TestOpKind(t *testing.T) {
	if types.OpKind(types.OpPut) != "write" {
		t.Fatal("put is write")
	}
	if types.OpKind("unknown") != "read" {
		t.Fatal("unknown is read")
	}
}
