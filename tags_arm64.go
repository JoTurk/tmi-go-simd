//go:build goexperiment.simd && !tmi_portable

package tmi

import "simd/archsimd"

var (
	neonOrder   = [16]byte{0, 8, 1, 9, 2, 10, 3, 11, 4, 12, 5, 13, 6, 14, 7, 15}
	neonWeights = [16]byte{1, 1, 2, 2, 4, 4, 8, 8, 16, 16, 32, 32, 64, 64, 128, 128}
)

// Interleave halves so each uint16 holds two independent byte masks.
func scanDelimiters(raw []byte, offsets *tagOffsets) int {
	order := archsimd.LoadUint8x16Array(&neonOrder)
	weights := archsimd.LoadUint8x16Array(&neonWeights)
	equals := archsimd.BroadcastUint8x16('=')
	semis := archsimd.BroadcastUint8x16(';')
	n := 0
	for base := 0; base < len(raw); base += 64 {
		at := min(base, len(raw)-64)
		block := raw[at : at+64]
		a := archsimd.LoadUint8x16(block).LookupOrZero(order)
		b := archsimd.LoadUint8x16(block[16:]).LookupOrZero(order)
		c := archsimd.LoadUint8x16(block[32:]).LookupOrZero(order)
		d := archsimd.LoadUint8x16(block[48:]).LookupOrZero(order)
		eq := neonMask(a, b, c, d, equals, weights) >> (uint(base-at) & 63)
		end := neonMask(a, b, c, d, semis, weights) >> (uint(base-at) & 63)
		n = appendDelimiters(offsets, n, base, eq, end)
		if n < 0 {
			return 0
		}
	}
	return n
}

// Distinct bit weights prevent carries between masks.
func neonMask(a, b, c, d, target, weights archsimd.Uint8x16) uint64 {
	ma := weights.Masked(a.Equal(target)).ReshapeToUint16s()
	mb := weights.Masked(b.Equal(target)).ReshapeToUint16s()
	mc := weights.Masked(c.Equal(target)).ReshapeToUint16s()
	md := weights.Masked(d.Equal(target)).ReshapeToUint16s()
	pairs := ma.ConcatAddPairs(mb).ConcatAddPairs(mc.ConcatAddPairs(md))
	return pairs.ConcatAddPairs(pairs).ReshapeToUint64s().GetElem(0)
}
