//go:build goexperiment.simd && !tmi_portable

package tmi

import (
	"math/bits"

	archsimd "simd/archsimd"
)

func scanDelimiters(raw []byte, offsets *tagOffsets) int {
	switch {
	case archsimd.X86.AVX512() && archsimd.X86.AVX512VBMI2():
		return scanAVX512(raw, offsets)
	case archsimd.X86.AVX2():
		return scanAVX2(raw, offsets)
	default:
		return scanPortable(raw, offsets)
	}
}

var bytePositions = [64]byte{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31,
	32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47,
	48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63,
}

func scanAVX512(raw []byte, offsets *tagOffsets) int {
	lanes := archsimd.LoadUint8x64Array(&bytePositions)
	equals := archsimd.BroadcastUint8x64('=')
	semis := archsimd.BroadcastUint8x64(';')
	n := 0
	for base := 0; base < len(raw); base += 64 {
		at := min(base, len(raw)-64)
		block := archsimd.LoadUint8x64(raw[at:])
		skip := uint(base-at) & 63
		eq := block.Equal(equals).ToBits() >> skip
		end := block.Equal(semis).ToBits() >> skip
		mask := eq | end
		if mask == 0 {
			continue
		}
		count := bits.OnesCount64(mask)
		if !alternating(eq, end, n) || count > 32 || n+count >= 2*maxIndexedTags {
			return 0
		}
		packed := lanes.Compress(archsimd.Mask8x64FromBits(mask)).GetLo().ExtendToUint16()
		packed.Add(archsimd.BroadcastUint16x32(uint16(base))).StorePart(offsets[n:])
		n += count
	}
	return n
}

func scanAVX2(raw []byte, offsets *tagOffsets) int {
	n := 0
	for base := 0; base < len(raw); base += 64 {
		at := min(base, len(raw)-64)
		x := raw[at : at+64]
		a := archsimd.LoadUint8x32(x)
		b := archsimd.LoadUint8x32(x[32:])
		eq := matchPair(a, b, '=') >> (uint(base-at) & 63)
		end := matchPair(a, b, ';') >> (uint(base-at) & 63)
		if eq|end == 0 {
			continue
		}
		n = appendDelimiters(offsets, n, base, eq, end)
		if n < 0 {
			return 0
		}
	}
	return n
}
