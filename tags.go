package tmi

import (
	"bytes"
	"math"
)

func lookupTag(raw []byte, key string) ([]byte, bool) {
	for pair := range bytes.SplitSeq(raw, []byte(";")) {
		name, value, _ := bytes.Cut(pair, []byte("="))
		if len(name) > 0 && string(name) == key {
			return value, true
		}
	}
	return nil, false
}

const maxIndexedTags = 32

type tagOffsets [2 * maxIndexedTags]uint16

type tagIndex struct {
	raw     []byte
	offsets tagOffsets
	count   int
}

func indexTags(raw []byte) tagIndex {
	tags := tagIndex{raw: raw}
	tags.count = scanTags(raw, &tags.offsets)
	return tags
}

func scanTags(raw []byte, buf *tagOffsets) int {
	if len(raw) == 0 || len(raw) > math.MaxUint16 {
		return 0
	}
	if n := scanSIMD(raw, buf); n != 0 {
		return n
	}

	start, n := 0, 0
	for pair := range bytes.SplitSeq(raw, []byte(";")) {
		if n == 2*maxIndexedTags {
			return 0
		}
		key, _, _ := bytes.Cut(pair, []byte("="))
		buf[n], buf[n+1] = uint16(start+len(key)), uint16(start+len(pair)) //nolint:gosec
		n += 2
		start += len(pair) + 1
	}
	return n
}

func (tags *tagIndex) get(key string) ([]byte, bool) {
	if len(tags.raw) == 0 {
		return nil, false
	}
	if tags.count == 0 {
		return lookupTag(tags.raw, key)
	}
	start := 0
	for offsets := tags.offsets[:tags.count]; len(offsets) >= 2; offsets = offsets[2:] {
		eq, end := int(offsets[0]), int(offsets[1])
		if eq > start && eq-start == len(key) && string(tags.raw[start:eq]) == key {
			if eq == end {
				return nil, true
			}
			return tags.raw[eq+1 : end : end], true
		}
		start = end + 1
	}
	return nil, false
}
