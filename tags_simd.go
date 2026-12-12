//go:build goexperiment.simd

package tmi

import (
	"math"
	"math/bits"

	simd "simd"
)

func yieldSIMDTags(raw []byte, yield func([]byte, []byte) bool) bool {
	var buf tagOffsets
	n := scanSIMD(raw, &buf)
	if n == 0 {
		return false
	}
	start := 0
	for offsets := buf[:n]; len(offsets) >= 2; offsets = offsets[2:] {
		eq, end := int(offsets[0]), int(offsets[1])
		if eq > start && !yield(raw[start:eq:eq], raw[eq+1:end:end]) {
			break
		}
		start = end + 1
	}
	return true
}

func scanSIMD(raw []byte, offsets *tagOffsets) int {
	length := len(raw)
	if length < 64 || length > math.MaxUint16 || simd.Emulated() {
		return 0
	}
	n := scanDelimiters(raw, offsets)
	if n%2 == 0 {
		return 0
	}
	offsets[n] = uint16(length)
	return n + 1
}

func scanPortable(raw []byte, offsets *tagOffsets) int {
	equals := simd.BroadcastUint8s('=')
	semis := simd.BroadcastUint8s(';')
	width := equals.Len()
	if width != 16 && width != 32 && width != 64 {
		return 0
	}

	weights := simd.BroadcastUint64s(0x8040201008040201).ReshapeToUint8s()
	n := 0
	for base := 0; base < len(raw); base += width {
		at := min(base, len(raw)-width)
		block := simd.LoadUint8s(raw[at:])
		matches := block.Equal(equals).Or(block.Equal(semis))
		var words [8]uint64
		weights.Masked(matches).ReshapeToUint64s().Store(words[:])
		mask := packMask16(words[0], words[1])
		if width >= 32 {
			mask |= packMask16(words[2], words[3]) << 16
		}
		if width == 64 {
			mask |= packMask16(words[4], words[5]) << 32
			mask |= packMask16(words[6], words[7]) << 48
		}
		mask >>= base - at
		if n+bits.OnesCount64(mask) >= 2*maxIndexedTags {
			return 0
		}
		for mask != 0 {
			pos := base + bits.TrailingZeros64(mask)
			if raw[pos] != "=;"[n%2] {
				return 0
			}
			offsets[n] = uint16(pos) //nolint:gosec
			n++
			mask &= mask - 1
		}
	}
	return n
}

// Multiplication sums the byte weights into the high byte.
func packMask16(low, high uint64) uint64 {
	const ones = 0x0101010101010101
	lo := low * ones >> 56
	hi := high * ones >> 56
	return lo | hi<<8
}
