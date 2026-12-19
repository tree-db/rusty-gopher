#!/usr/bin/env bash
set -euo pipefail
[[ $# == 1 ]]
here=$(cd -- "$(dirname -- "$0")" && pwd)
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG
[[ $(go version | awk '{print $3,$4}') = 'go1.26.3 linux/amd64' ]]
rust="$(rustc --print sysroot)/bin/rustc"
[[ $("$rust" --version | awk '{print $2}') = 1.93.1 ]]
mkdir -- "$1"; out=$(realpath -e -- "$1")
mkdir "$out/build" "$out/go"
cp -a "$here/endpoints/go/." "$out/go/"
(cd "$out/go"; sha256sum -c SHA256SUMS)
mkdir "$out/go/cmd"
cp "$here/harness/bench.go" "$out/go/cmd/main.go"
(cd "$out/go"; go build -p 1 -trimpath -buildvcs=false -ldflags='-s -w' -o "$out/native-go" ./cmd)
for lane in before after; do
    base="$here/endpoints/$lane"
    "$rust" --edition=2021 -Awarnings -C opt-level=3 -C debuginfo=0 --crate-name go2rust_output --crate-type rlib "$base/src/lib.rs" -o "$out/build/libgo2rust_output.rlib"
    for kind in time alloc; do
        flags=(); [[ "$kind" = time ]] || flags=(--cfg 'feature="count-alloc"')
        "$rust" --edition=2021 -Awarnings -C opt-level=3 -C debuginfo=0 -C strip=symbols "${flags[@]}" --crate-name matched_bench "$here/harness/bench.rs" --extern "go2rust_output=$out/build/libgo2rust_output.rlib" -o "$out/$lane-$kind"
    done
    rm -f -- "$out/build/libgo2rust_output.rlib"
done
