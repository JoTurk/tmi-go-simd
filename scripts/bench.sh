#!/usr/bin/env bash
set -euo pipefail
cd "${DEVENV_ROOT:-$(dirname "$0")/..}"

mode=${1:-native}
rev=b28221c81204eef665da374ef8fd277ffd85e466
export GOEXPERIMENT=simd GOMAXPROCS=1
flags=()
case "$mode" in
    native) ;;
    scalar) export GOEXPERIMENT=nosimd ;;
    portable) flags=(-tags=tmi_portable) ;;
    avx2|avx512)
        export RUSTFLAGS="-C target-cpu=native" GOAMD64=v3 GODEBUG="" GOFLAGS=""
        feature=avx512vbmi2
        if [[ $mode == avx2 ]]; then
            rev=0e011728b04a208634fbe102c02c8644220caea7
            feature=avx2
            export GODEBUG=cpu.avx512f=off
        fi
        features=$(rustc -C target-cpu=native --print cfg)
        if [[ $(go env GOARCH) != amd64 || $features != *"target_feature=\"$feature\""* ]]; then
            echo "This comparison requires x86-64 with $feature." >&2
            exit 1
        fi
        command -v jq >/dev/null || { echo "Install jq to compare results." >&2; exit 1; }
        ;;
    *) echo "Usage: bench [native|scalar|portable|avx2|avx512]" >&2; exit 1 ;;
esac

src="${XDG_CACHE_HOME:-$HOME/.cache}/tmi-go-simd/$rev"
if [[ ! -d $src/.git ]]; then
    git init -q "$src"
fi
if ! git -C "$src" rev-parse --verify --quiet HEAD >/dev/null; then
    git -C "$src" fetch -q --depth=1 https://github.com/jprochazk/tmi-rs.git "$rev"
    git -C "$src" checkout -q --detach "$rev"
fi
if [[ $(git -C "$src" rev-parse HEAD) != "$rev" || -n $(git -C "$src" status --porcelain) ]]; then
    echo "Expected a clean checkout of $rev in $src" >&2
    exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TMI_BENCH_CORPUS="$work/data.txt"
head -n 1000 "$src/benches/data.txt" > "$TMI_BENCH_CORPUS"
bench='^BenchmarkParseIRCMessage1000$'
if [[ $mode != avx512 && $mode != avx2 ]]; then
    go test "${flags[@]}" -run '^$' -bench "$bench" -benchmem -count=3 .
    exit 0
fi

go version
rustc --version
echo "Comparing $mode against tmi-rs $rev"
pin=()
if [[ -n ${CPU:-} ]]; then
    pin=(taskset -c "$CPU")
fi
go test -c -o "$work/go.test" .
(cd "$src" && cargo bench --locked --bench parse --no-run)
for round in 1 2 3; do
    "${pin[@]}" "$work/go.test" -test.run '^$' -test.bench "$bench" \
        -test.count=50 -test.benchtime=20ms -test.benchmem > "$work/go-$round.log"
    awk '/^BenchmarkParseIRCMessage1000/ {print $3}' "$work/go-$round.log" >> "$work/go.ns"
    export CRITERION_HOME="$work/criterion-$round"
    (cd "$src" && "${pin[@]}" cargo bench --locked --bench parse -- twitch/1000 --noplot)
    jq 'range(.iters | length) as $i | .times[$i] / .iters[$i]' \
        "$CRITERION_HOME/twitch/1000/new/sample.json" >> "$work/rust.ns"
done

median() {
    jq -s 'if length != 150 then error("expected 150 samples") else sort | (.[74] + .[75]) / 2000 end' "$1"
}
go_us=$(median "$work/go.ns")
rust_us=$(median "$work/rust.ns")
awk -v g="$go_us" -v r="$rust_us" 'BEGIN {
    printf "Median per 1,000 messages: Go %.2f µs, tmi-rs %.2f µs, Go speedup %.2fx\n", g, r, r/g
}'
