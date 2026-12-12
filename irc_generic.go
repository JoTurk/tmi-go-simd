//go:build !goexperiment.simd || (!amd64 && !arm64 && !wasm) || tmi_portable

package tmi

func checkLine(line []byte) int { return checkScalar(line) }
