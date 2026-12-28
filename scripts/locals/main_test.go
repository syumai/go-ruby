package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLocalBindings(t *testing.T) {
	src := []byte(`package p
func f(s struct{x int32}) int64 {
 var x, y int32
 var z int64
 x = s.x
 { x := 3; y = int32(x) }
 z = int64(x+y)
 return z
}`)
	got, err := pack(src, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"var _int32 [2]int32", "var _int64 [1]int64", "_int32[0] = s.x", "x := 3; _int32[1] = int32(x)", "_int64[0] = int64(_int32[0]+_int32[1])", "return _int64[0]"} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
	again, err := pack(got, 3)
	if err != nil || !bytes.Equal(got, again) {
		t.Fatal("not idempotent", err)
	}
}
