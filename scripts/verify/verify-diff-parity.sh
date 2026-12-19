#!/usr/bin/env bash
# Replay the independently generated Diff and Txtar byte-parity corpus.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
up="$d/upstream/go-diff"
oracle="$d/oracle/diff-parity"
(cd "$up/internal"; sha256sum -c ../SHA256SUMS >/dev/null)
mkdir -p "$w/go/diff" "$w/go/txtar" "$w/go/cmd/probe" "$w/empty" "$w/home" "$w/tools"
printf 'module example.org/diff-qa\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$up/internal/diff/diff.go" "$w/go/diff/"
cp "$up/internal/txtar/archive.go" "$w/go/txtar/"
cp "$oracle/main.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-run" ./cmd/probe)
python3 "$oracle/cases.py" >"$w/cases.tsv"
"$w/go-run" <"$w/cases.tsv" >"$w/go.out"
(
 cd "$w"
 sha256sum -c <<'HASHES'
b6c57379ab5fd48e96eef8988630fa0a2203c6f7545b7e8cc6d8554da419c850  cases.tsv
3df8dceca684af0d8ee55f33e8e618016a5522ed82977dc305ba4578feebb66c  go.out
HASHES
 test "$(wc -l <cases.tsv)" -eq 2618
 test "$(grep -c '^d' cases.tsv)" -eq 2097
 test "$(grep -c '^t' cases.tsv)" -eq 521
)
mkdir -p "$w/rust/src/bin"
cp "$d/generated/diff/Cargo.toml" "$d/generated/diff/Cargo.lock" "$w/rust/"
cp -a "$d/generated/diff/src/." "$w/rust/src/"
cp -a "$d/generated/diff/go2rust-fixture-data" "$w/rust/"
cp "$oracle/main.rs" "$w/rust/src/bin/comparison.rs"
test ! -e "$w/rust/target"
tool=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$tool/$name" "$w/tools/$name"; done
for name in cc gcc ar as ld; do ln -s "$(command -v "$name")" "$w/tools/$name"; done
! PATH="$w/tools" command -v go
rm -rf "$w/go"
for mode in debug release; do
    flags=()
    if [[ "$mode" == release ]]; then flags+=(--release); fi
    (
        cd "$w/rust"
        env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" \
            CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
            "$w/tools/cargo" build --quiet --offline --locked --bin comparison "${flags[@]}"
    )
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/comparison") <"$w/cases.tsv" >"$w/$mode.out"
    cmp "$w/go.out" "$w/$mode.out"
done
printf 'PASS: 2,097 Diff and 521 Txtar Parse/Format and alias records per Go-free Rust profile\n'
