//go:build goexperiment.simd && !tmi_portable

package tmi

import (
	"math/bits"

	archsimd "simd/archsimd"
)

func tagMask16(q, eq, end, weights archsimd.Uint8x16) uint64 {
	match := weights.Masked(q.Equal(eq).Or(q.Equal(end))).ReshapeToUint64s()
	return packMask16(match.GetElem(0), match.GetElem(1))
}

func scanDelimiters(raw []byte, offsets *tagOffsets) int {
	eq := archsimd.BroadcastUint8x16('=')
	end := archsimd.BroadcastUint8x16(';')
	weights := archsimd.BroadcastUint64x2(0x8040201008040201).ReshapeToUint8s()
	n := 0
	for base := 0; base < len(raw); base += 64 {
		at := min(base, len(raw)-64)
		b := raw[at : at+64]
		mask := tagMask16(archsimd.LoadUint8x16(b), eq, end, weights) |
			tagMask16(archsimd.LoadUint8x16(b[16:]), eq, end, weights)<<16 |
			tagMask16(archsimd.LoadUint8x16(b[32:]), eq, end, weights)<<32 |
			tagMask16(archsimd.LoadUint8x16(b[48:]), eq, end, weights)<<48
		mask >>= base - at
		if n+bits.OnesCount64(mask) >= 2*maxIndexedTags {
			return 0
		}
		for mask != 0 {
			pos := base + bits.TrailingZeros64(mask)
			if raw[pos] != "=;"[n&1] {
				return 0
			}
			offsets[n] = uint16(pos) //nolint:gosec
			n++
			mask &= mask - 1
		}
	}
	return n
}
