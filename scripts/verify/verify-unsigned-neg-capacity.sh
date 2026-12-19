#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
for p in escaped contents; do
 mkdir "$w/$p"
 printf 'module example.org/unsigned-capacity\n\ngo 1.26.0\n' >"$w/$p/go.mod"
 cp "$d/oracle/unsigned-neg/capacity/$p.go.in" "$w/$p/main.go"
 (cd "$w/$p"; go run -buildvcs=false .) >"$w/$p-default.out"
 (cd "$w/$p"; go run -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 .) >"$w/$p-heap.out"
 cmp "$w/$p-default.out" "$w/$p-heap.out"
done
test "$(cat "$w/escaped-default.out")" = '255 3 8 88'
test "$(cat "$w/contents-default.out")" = '255 3'
for p in default heap; do
 flags=()
 if [[ "$p" == heap ]]; then flags=(--append-profile go1.26.3-linux-amd64-v1-heap); fi
 if "$compiler" translate --source "$w/escaped" --postprocess none --out "$w/denied-$p" \
   "${flags[@]}" >"$w/denied-$p.log" 2>&1; then
   echo "unproved capacity escaped the unsigned-negation guard ($p)" >&2
   exit 1
 else test "$?" = 2
 fi
 test ! -e "$w/denied-$p"
 grep -Fq 'unmodeled slice capacity in a graph using unsigned unary negation' "$w/denied-$p.log"
done
"$compiler" translate --source "$w/contents" --postprocess none --out "$w/rust"
"$compiler" translate --source "$w/contents" --postprocess none --out "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
grep -Fq '.wrapping_neg()' "$w/rust/src/ported/main.rs"
if [[ -n ${UNSIGNED_NEG_CAPACITY_ARCHIVE:-} ]]; then
 mkdir -p "$UNSIGNED_NEG_CAPACITY_ARCHIVE"/{generated-rust,inputs,receipts}
 cp -a "$w/rust/." "$UNSIGNED_NEG_CAPACITY_ARCHIVE/generated-rust/"
 cp -a "$w"/{escaped,contents} "$UNSIGNED_NEG_CAPACITY_ARCHIVE/inputs/"
fi
mkdir -p "$w/tools" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
rm -r "$w"/{escaped,contents}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
   CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" \
   run --offline --locked --quiet "${flags[@]}") >"$w/rust-$mode.out"
 cmp "$w/contents-default.out" "$w/rust-$mode.out"
done
if [[ -n ${UNSIGNED_NEG_CAPACITY_ARCHIVE:-} ]]; then
 cp "$w"/{denied-*.log,*-default.out,*-heap.out,rust-debug.out,rust-release.out} "$UNSIGNED_NEG_CAPACITY_ARCHIVE/receipts/"
fi
echo 'PASS: standalone unsigned negation refuses exposed dynamic capacity without changing native contents-only arithmetic'
