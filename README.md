# tmi-go-simd

A Twitch IRC client built to benchmark Go 1.27's experimental SIMD support.

**SIMD is opt-in.** The parser uses scalar code unless you build with `GOEXPERIMENT=simd`.

The parser is a Go port of [tmi-rs](https://github.com/jprochazk/tmi-rs) 0.10.0 (commit [`0e01172`](https://github.com/jprochazk/tmi-rs/commit/0e011728b04a208634fbe102c02c8644220caea7)) with a shared input buffer and other optimizations.

Thanks to [ByteZ1337](https://github.com/ByteZ1337) for some of the optimization ideas.

## Benchmarks

Median time across 150 samples to parse [1,000 Twitch IRC messages](https://github.com/jprochazk/tmi-rs/blob/0e011728b04a208634fbe102c02c8644220caea7/benches/parse.rs) and index all 16,807 tags.

| Platform | Go 1.27.5 | tmi-rs 0.10.0 | Go speedup |
|---|---:|---:|---:|
| Ryzen 9 9950X3D | 47.62 µs (AVX-512) | 72.02 µs (AVX2) | 1.51× |
| Ryzen 9 9950X3D | 65.86 µs (AVX2) | 72.02 µs (AVX2) | 1.09× |
| Apple M5 | 75.63 µs (NEON) | 87.67 µs (NEON) | 1.16× |
| Ryzen 9 9950X3D · WASM | 203.33 µs (SIMD128) | 385.86 µs (scalar) | 1.90× |
| Apple M5 · WASM | 271.24 µs (SIMD128) | 419.99 µs (scalar) | 1.55× |
