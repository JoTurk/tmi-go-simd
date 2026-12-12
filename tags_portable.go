//go:build goexperiment.simd && ((!amd64 && !arm64 && !wasm) || tmi_portable)

package tmi

func scanDelimiters(raw []byte, offsets *tagOffsets) int {
	return scanPortable(raw, offsets)
}
