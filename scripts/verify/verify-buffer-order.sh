#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go/probe" "$w/tools" "$w/home/tmp"
printf 'module example.org/buffer-order-check\ngo 1.26.0\n' >"$w/go/go.mod"
fixture=${BUFFER_ORDER_FIXTURE:-local}
case "$fixture" in local|owned-inline|owned-adjacent) ;; *) exit 2;; esac
stage() {
 cp "$d/oracle/buffer-order/staged.go.in" "$w/go/probe/core.go"
 if [[ $# != 0 ]]; then
  python3 "$d/oracle/buffer-order/unstage.py" "$w/go/probe/core.go" "$1"
 fi
 if [[ "$fixture" != local ]]; then
  python3 "$d/oracle/buffer-order/own-locals.py" "$w/go/probe/core.go" "$fixture"
 fi
}
stage
cp "$d/oracle/buffer-order/native.go.in" "$w/go/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/expected"
test "$(grep -Ec '^0 [0-9]+ true 97$' "$w/expected")" -eq 15
test "$(grep -Ec '^1 [0-9]+ false 97$' "$w/expected")" -eq 15
compiler=${BUFFER_ORDER_COMPILER:-"$w/gopher"}
if [[ -z ${BUFFER_ORDER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
translate() {
 "$compiler" translate --source "$w/go" --package ./probe --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$1"
}
translate rust
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/buffer-order/native.rs" >"$w/rust/src/bin/order.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args+=(--release)
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --offline --locked --quiet --bin order "${args[@]}") >"$w/rust.out"
 cmp "$w/expected" "$w/rust.out"
done
for witness in nested-buffer nested-space outer-space outer-buffer \
 outer-local-write outer-local-read outer-local-read-byte outer-local-string \
 address-addressed address-aliased address-rebound address-passed address-writer address-reader address-readfull; do
 stage "$witness"
 (cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/unstaged.out"
 cmp "$w/expected" "$w/unstaged.out"
 if translate "$witness" >"$w/error" 2>&1; then
  echo "incorrectly emitted $witness" >&2; exit 1
 fi
 case "$witness" in
  nested-buffer) phrase='stream arguments mix calls with potentially trapping operands' ;;
  nested-space) phrase='unicode.IsSpace argument mixes calls with potentially trapping operands' ;;
  *) phrase='separate buffered I/O or Unicode adapter operands that mix calls with a possible trap' ;;
 esac
 grep -Fq "$phrase" "$w/error" || { cat "$w/error"; exit 1; }
 test ! -e "$w/$witness"
done
printf 'PASS: %s nested and enclosing buffer/IsSpace order; 15 valid-Go refusals and staged counterparts in both Rust profiles, with the original pre-trap side effect\n' "$fixture"
if [[ "$fixture" == local ]]; then
 for origin in owned-inline owned-adjacent; do
  BUFFER_ORDER_FIXTURE="$origin" BUFFER_ORDER_COMPILER="$compiler" "$d/scripts/verify/verify-buffer-order.sh"
 done
fi
