#!/usr/bin/env bash
set -euo pipefail
[[ "$#" == 5 ]]
before=$(realpath -e -- "$1"); after=$(realpath -e -- "$2"); go_source=$(realpath -e -- "$3")
out=$(realpath -e -- "$4"); rust=$(realpath -e -- "$5")
test "$("$rust" --version | awk '{print $2}')" = 1.93.1
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir "$out/build"
work="$out/build"
mkdir "$work/go"
cp -a "$go_source/." "$work/go/"
(cd "$work/go"; sha256sum -c SHA256SUMS)
mkdir "$work/go/cmd"
cp "$out/bench.go" "$work/go/cmd/main.go"
(cd "$work/go"; go build -p 1 -trimpath -buildvcs=false -o "$out/native-go" ./cmd)
for label in before after; do
 root=$before; [[ "$label" == before ]] || root=$after
 "$rust" --edition=2021 -Awarnings -C opt-level=3 --crate-name go2rust_output --crate-type rlib "$root/src/lib.rs" -o "$work/libgo2rust_output.rlib"
 "$rust" --edition=2021 -Awarnings -C opt-level=3 --crate-name matched_bench "$out/bench.rs" --extern "go2rust_output=$work/libgo2rust_output.rlib" -o "$out/$label-time"
 "$rust" --edition=2021 -Awarnings -C opt-level=3 --cfg 'feature="count-alloc"' --crate-name matched_bench "$out/bench.rs" --extern "go2rust_output=$work/libgo2rust_output.rlib" -o "$out/$label-alloc"
 rm -- "$work/libgo2rust_output.rlib"
done
