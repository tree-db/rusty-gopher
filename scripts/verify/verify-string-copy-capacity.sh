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
scope="$d/oracle/string-copy/capacity"
mkdir -p "$w"/{escaped,contents,test-only,dependency/{app,copywhere},tools,home/tmp}
for p in escaped contents test-only dependency; do
 printf 'module example.org/copy-capacity\n\ngo 1.26.0\n' >"$w/$p/go.mod"
done
cp "$scope/escaped.go.in" "$w/escaped/main.go"
cp "$scope/contents.go.in" "$w/contents/main.go"
cp "$scope/test-activator.go.in" "$w/test-only/activation_test.go"
cat >"$w/test-only/source.go" <<'GO'
package probe
func Convert(s string) []byte { return []byte(s) }
GO
cat >"$w/dependency/copywhere/copy.go" <<'GO'
package copywhere
func CopyOne(s string) int {
	dest := make([]byte, 1)
	return copy(dest, s)
}
GO
cat >"$w/dependency/app/path.go" <<'GO'
package app
import "example.org/copy-capacity/copywhere"
func Convert(s string) []byte {
	_ = copywhere.CopyOne(s)
	return []byte(s)
}
GO
refuse() {
 local dir=$1 name=$2; shift 2
 if "$compiler" translate --source "$w/$dir" --postprocess none --out "$w/denied-$name" \
   "$@" >"$w/denied-$name.log" 2>&1; then
   echo "unproved capacity escaped the guard ($name)" >&2
   exit 1
 else test "$?" = 2
 fi
 test ! -e "$w/denied-$name"
 grep -Fq 'unmodeled slice capacity in a graph using copy from a string to a byte slice' "$w/denied-$name.log"
}
refuse escaped default
refuse escaped heap --append-profile go1.26.3-linux-amd64-v1-heap
refuse dependency other-package --package ./app --tests omit
refuse test-only test-root --tests include

for p in escaped contents; do
 (cd "$w/$p"; go run -buildvcs=false .) >"$w/$p-go-default.out"
 (cd "$w/$p"; go run -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 .) >"$w/$p-go-heap.out"
 cmp "$w/$p-go-default.out" "$w/$p-go-heap.out"
done
printf '1 3 8 88\n1 11 16 88\n' >"$w/wanted-escaped"
cmp "$w/wanted-escaped" "$w/escaped-go-default.out"
printf '0 0 0 0 0 0 0\n1 1 1 97 0 1 1\n2 2 4 255 195 4 4\n2 2 11 97 98 11 11\n' >"$w/wanted-contents"
cmp "$w/wanted-contents" "$w/contents-go-default.out"

"$compiler" translate --source "$w/contents" --postprocess none --out "$w/rust"
"$compiler" translate --source "$w/contents" --postprocess none --out "$w/rust-repeat"
diff -rq "$w/rust" "$w/rust-repeat"
# This is a proof gate, not a change to emitted string-copy behavior.
grep -Fq '.copy_string_bytes(' "$w/rust/src/ported/main.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
if [[ -n ${STRING_COPY_CAPACITY_ARCHIVE:-} ]]; then
 mkdir -p "$STRING_COPY_CAPACITY_ARCHIVE"/{generated-rust,inputs,receipts}
 cp -a "$w/rust/." "$STRING_COPY_CAPACITY_ARCHIVE/generated-rust/"
 cp -a "$w"/{escaped,contents,test-only,dependency} "$STRING_COPY_CAPACITY_ARCHIVE/inputs/"
fi
rm -r "$w"/{escaped,contents,test-only,dependency}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
   CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" \
   run --offline --locked --quiet "${flags[@]}") >"$w/rust-$mode.out"
 cmp "$w/wanted-contents" "$w/rust-$mode.out"
done
if [[ -n ${STRING_COPY_CAPACITY_ARCHIVE:-} ]]; then
 cp "$w"/{denied-*.log,*-go-default.out,*-go-heap.out,rust-debug.out,rust-release.out} "$STRING_COPY_CAPACITY_ARCHIVE/receipts/"
fi
echo 'PASS: newly admitted copy activates the graph capacity check, while contents-only conversions and explicit allocation still match Go-free debug/release'
