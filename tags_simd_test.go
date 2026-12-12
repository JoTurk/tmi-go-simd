//go:build goexperiment.simd

package tmi

import (
	"slices"
	"strings"
	"testing"

	simd "simd"
)

func TestSIMDTagOffsets(t *testing.T) {
	for i := range 64 {
		raw := []byte("a=" + strings.Repeat("x", 62+i) + ";b=;c=1")
		var offsets tagOffsets
		n := scanSIMD(raw, &offsets)
		if simd.Emulated() {
			if n != 0 {
				t.Fatal("expected scalar fallback on emulated SIMD")
			}
			continue
		}

		end := uint16(64 + i)
		want := []uint16{1, end, end + 2, end + 3, end + 5, end + 7}
		if !slices.Equal(offsets[:n], want) {
			t.Fatalf("len=%d: selected scanner returned %v, want %v", len(raw), offsets[:n], want)
		}
		clear(offsets[:])
		n = scanPortable(raw, &offsets)
		if !slices.Equal(offsets[:n], want[:len(want)-1]) {
			t.Fatalf("len=%d: portable scanner returned %v, want %v", len(raw), offsets[:n], want[:len(want)-1])
		}
	}
}

func TestSIMDTagLaneOrder(t *testing.T) {
	if simd.Emulated() {
		t.Skip("requires native SIMD")
	}

	// The empty 'nn' value crosses the 64-byte boundary.
	raw := []byte("a=;bb=12;ccc=34;" + "dddd=;e=123;f=0;" + "g=;hh=;iii=;j=1;" + "k=1;ll=;mmm=;nn=" + ";o=2")
	want := []uint16{
		1, 2, 5, 8, 12, 15, 20, 21, 23, 27, 29, 31,
		33, 34, 37, 38, 42, 43, 45, 47, 49, 51, 54, 55, 59, 60, 63, 64, 66, 68,
	}
	var offsets tagOffsets
	n := scanSIMD(raw, &offsets)
	if !slices.Equal(offsets[:n], want) {
		t.Fatalf("tag offsets = %v, want %v", offsets[:n], want)
	}
}
