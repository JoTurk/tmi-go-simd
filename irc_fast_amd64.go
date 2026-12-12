//go:build goexperiment.simd && !tmi_portable

package tmi

import (
	"math/bits"

	archsimd "simd/archsimd"
)

func parseChannelMessage(line []byte, msg *IRCMessage) bool {
	if len(msg.Raw) < 64 {
		return false
	}
	size := max(len(line), 64)
	skip := uint(size-len(line)) & 63
	header := msg.Raw[len(msg.Raw)-size:]
	var spaces, ats, bangs uint64
	switch {
	case archsimd.X86.AVX512():
		block := archsimd.LoadUint8x64(header)
		spaces = block.Equal(archsimd.BroadcastUint8x64(' ')).ToBits()
		ats = block.Equal(archsimd.BroadcastUint8x64('@')).ToBits()
		bangs = block.Equal(archsimd.BroadcastUint8x64('!')).ToBits()
	case archsimd.X86.AVX2():
		a := archsimd.LoadUint8x32(header)
		b := archsimd.LoadUint8x32(header[32:])
		spaces = matchPair(a, b, ' ')
		ats = matchPair(a, b, '@')
		bangs = matchPair(a, b, '!')
	default:
		return false
	}
	spaces >>= skip
	end := bits.TrailingZeros64(spaces)
	spaces &= spaces - 1
	second := bits.TrailingZeros64(spaces)
	last := bits.TrailingZeros64(spaces & (spaces - 1))
	if end <= 1 || last >= 64 || last+1 >= len(line) || line[last+1] != ':' || line[second+1] != '#' {
		return false
	}
	cmd := commonCommand(line[end+1 : second])
	if cmd == "" {
		return false
	}
	at := bits.TrailingZeros64(ats >> skip)
	bang := bits.TrailingZeros64(bangs >> skip)
	if at >= end {
		msg.Prefix.Host = line[1:end:end]
	} else {
		msg.Prefix.Host = line[at+1 : end : end]
		msg.Prefix.Nick = line[1:min(at, bang):end]
		if bang < at {
			msg.Prefix.User = line[bang+1 : at : end]
		}
	}
	msg.Command = cmd
	msg.Channel = line[second+1 : last : last]
	msg.Params = line[last+1:]
	msg.Text = line[last+2:]
	return true
}

// A low minimum needs an exact check because CTCP actions contain 0x01.
func checkLine(line []byte) int {
	if len(line) < 64 {
		return checkScalar(line)
	}
	if !archsimd.X86.AVX512() {
		if archsimd.X86.AVX2() {
			return checkLineAVX2(line)
		}
		return checkScalar(line)
	}
	space := archsimd.BroadcastUint8x64(' ')
	limit := len(line) - 64
	last := archsimd.LoadUint8x64(line[limit:])
	m := last
	start := 0
	i := 0
	for ; i < limit; i += 64 {
		b := archsimd.LoadUint8x64(line[i:])
		m = m.Min(b)
		if mask := b.Equal(space).ToBits(); mask != 0 {
			start = i + bits.TrailingZeros64(mask) + 1
			i += 64
			break
		}
	}
	for ; i < limit; i += 64 {
		m = m.Min(archsimd.LoadUint8x64(line[i:]))
	}
	if start == 0 {
		if mask := last.Equal(space).ToBits(); mask != 0 {
			start = limit + bits.TrailingZeros64(mask) + 1
		}
	}
	if m.LessEqual(archsimd.BroadcastUint8x64('\r')).ToBits() != 0 && containsInvalidByte(line) {
		return -1
	}
	return start
}

func matchPair(a, b archsimd.Uint8x32, ch byte) uint64 {
	v := archsimd.BroadcastUint8x32(ch)
	return uint64(a.Equal(v).ToBits()) | uint64(b.Equal(v).ToBits())<<32
}

func checkLineAVX2(line []byte) int {
	last := len(line) - 64
	lo := archsimd.LoadUint8x32(line[last:])
	hi := archsimd.LoadUint8x32(line[last+32:])
	m := lo.Min(hi)
	start := 0
	for i := 0; i < last; i += 64 {
		block := line[i : i+64]
		a, b := archsimd.LoadUint8x32(block), archsimd.LoadUint8x32(block[32:])
		m = m.Min(a.Min(b))
		if start == 0 {
			if mask := matchPair(a, b, ' '); mask != 0 {
				start = i + bits.TrailingZeros64(mask) + 1
			}
		}
	}
	if start == 0 {
		if mask := matchPair(lo, hi, ' '); mask != 0 {
			start = last + bits.TrailingZeros64(mask) + 1
		}
	}
	if m.LessEqual(archsimd.BroadcastUint8x32('\r')).ToBits() != 0 && containsInvalidByte(line) {
		return -1
	}
	return start
}
