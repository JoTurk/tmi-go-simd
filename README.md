# tmi-go-simd

A Twitch IRC client built to benchmark Go 1.27's experimental SIMD support.

**SIMD is opt-in.** The parser uses scalar code unless you build with `GOEXPERIMENT=simd`.

The parser is a Go port of [tmi-rs](https://github.com/jprochazk/tmi-rs) 0.10.0 (commit [`0e01172`](https://github.com/jprochazk/tmi-rs/commit/0e011728b04a208634fbe102c02c8644220caea7)) with a shared input buffer and other optimizations.

Thanks to [ByteZ1337](https://github.com/ByteZ1337) for some of the optimization ideas.

## Benchmarks

Median time across 150 samples to parse [1,000 Twitch IRC messages](https://github.com/jprochazk/tmi-rs/blob/0e011728b04a208634fbe102c02c8644220caea7/benches/parse.rs) and index all 16,807 tags.

| Platform | Go 1.27.5 | tmi-rs | Go speedup |
|---|---:|---:|---:|
| Ryzen 9 9950X3D | 52.55 µs (AVX-512) | 71.36 µs (AVX-512) | 1.36× |
| Ryzen 9 9950X3D | 71.46 µs (AVX2) | 71.89 µs (AVX2) | 1.01× |
| Apple M5 | 75.63 µs (NEON) | 87.67 µs (NEON) | 1.16× |
| Ryzen 9 9950X3D · WASM | 203.33 µs (SIMD128) | 385.86 µs (scalar) | 1.90× |
| Apple M5 · WASM | 271.24 µs (SIMD128) | 419.99 µs (scalar) | 1.55× |

### Run the benchmarks

Run [`scripts/bench.sh`](scripts/bench.sh) from the repo root with Go 1.27.5 and Git. It caches the pinned tmi-rs corpus. Comparisons also require Rust, Cargo and `jq`.

```sh
./scripts/bench.sh avx512    # Go vs tmi-rs
./scripts/bench.sh avx2      # Go vs tmi-rs
./scripts/bench.sh native    # Go with automatic CPU selection
./scripts/bench.sh portable  # Go with portable SIMD
./scripts/bench.sh scalar    # Go without SIMD
```

