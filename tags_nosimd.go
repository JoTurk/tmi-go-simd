//go:build !goexperiment.simd

package tmi

func scanSIMD(_ []byte, _ *tagOffsets) int { return 0 }

func yieldSIMDTags(_ []byte, _ func([]byte, []byte) bool) bool { return false }
