//go:build goexperiment.simd && (arm64 || wasm) && !tmi_portable

package tmi

import (
	"bytes"

	archsimd "simd/archsimd"
)

func minBlock(line []byte) archsimd.Uint8x16 {
	a := archsimd.LoadUint8x16(line).Min(archsimd.LoadUint8x16(line[16:]))
	b := archsimd.LoadUint8x16(line[32:]).Min(archsimd.LoadUint8x16(line[48:]))
	return a.Min(b)
}

func atMost(v archsimd.Uint8x16, limit byte) bool {
	mask := v.LessEqual(archsimd.BroadcastUint8x16(limit)).ToInt8x16().ToBits().ReshapeToUint64s()
	return mask.GetElem(0)|mask.GetElem(1) != 0
}

func checkLine(line []byte) int {
	if len(line) < 16 {
		return checkScalar(line)
	}
	last := len(line) - 16
	m := archsimd.LoadUint8x16(line[last:])
	start, i := 0, 0
	for ; i+64 <= len(line); i += 64 {
		block := line[i : i+64]
		low := minBlock(block)
		m = m.Min(low)
		if start == 0 && atMost(low, ' ') {
			if p := bytes.IndexByte(block, ' '); p >= 0 {
				start = i + p + 1
			}
		}
	}
	if start == 0 {
		if p := bytes.IndexByte(line[i:], ' '); p >= 0 {
			start = i + p + 1
		}
	}
	for ; i < last; i += 16 {
		m = m.Min(archsimd.LoadUint8x16(line[i:]))
	}
	if atMost(m, '\r') && containsInvalidByte(line) {
		return -1
	}
	return start
}
