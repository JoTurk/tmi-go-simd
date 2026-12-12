//go:build goexperiment.simd && (amd64 || arm64) && !tmi_portable

package tmi

import "math/bits"

// Subtraction borrows from each ';' back to its '='. An odd n carries a borrow from the previous block.
func alternating(equals, semis uint64, n int) bool {
	return (semis-equals-uint64(n&1))&(equals|semis) == equals
}

func appendDelimiters(offsets *tagOffsets, n, base int, equals, semis uint64) int {
	mask := equals | semis
	if !alternating(equals, semis, n) {
		return -1
	}
	for mask != 0 {
		if n >= 2*maxIndexedTags-1 {
			return -1
		}
		offsets[n] = uint16(base + bits.TrailingZeros64(mask)) //nolint:gosec
		n++
		mask &= mask - 1
	}
	return n
}
