#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS=-tags=purego GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
sys=$(rustc --print sysroot)/bin
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
printf 'module example.invalid/closed-byte-windows\n\ngo 1.26\n' >"$w/source/go.mod"
cat >"$w/source/main.go" <<'GO'
package main
import("encoding/binary";"fmt";"math/bits")
// Keep the same existing operand-order fence with and without the proof.
func RotateFence(x uint64)uint64{return bits.RotateLeft64(x,-3)}
func pair(b []byte)uint32 {
 return binary.LittleEndian.Uint32(b[:4])+binary.LittleEndian.Uint32(b[4:8])
}
func head(b []byte)uint32{
 if len(b)<8{return 0}
 return pair(b)
}
func tail(b []byte)uint32 {
 n:=len(b)
 if n<8{return 0}
 block:=(n-1)/8*8
 off:=block+((n-1)&7)-7
 return pair(b[off:])
}
func sum(b []byte)uint32{
 var y uint32
 for len(b)>=8{
  y+=binary.LittleEndian.Uint32(b[:4])+binary.LittleEndian.Uint32(b[4:8])
  b=b[8:]
 }
 return y
}
func main() {
 all:=[]byte{180,81,33,70,4,5,6,7,8,9,10,19,34,65,126,255,42,13,174,12,75}
 for j:=0;j<=len(all);j++ {
  for k:=0;k<=j;k++ {
   a:=all[k:j]
   fmt.Println(j,k,head(a),tail(a),sum(a))
  }
 }
}
GO
c=${WINDOW_COMPILER:-"$w/gopher"}
if [[ -z ${WINDOW_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB GOFLAGS= go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
translate(){
 "$c" translate --source "$1" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap-purego --out "$2" "${@:3}"
}
reject(){
 local rc=0
 translate "$@" >"$2.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e $2 || -L $2 ]];then
  cat "$2.log" >&2; echo "expected atomic refusal ($2), got $rc" >&2; return 1
 fi
 grep -Fq 'potentially trapping operands' "$2.log" || { cat "$2.log" >&2; return 1; }
}
(cd "$w/source"; go run -p 1 -buildvcs=false . >"$w/expected")
test "$(wc -l <"$w/expected")" -eq 253
reject "$w/source" "$w/default-no-output"
translate "$w/source" "$w/rust" --prove-closed-byte-windows
for p in unseen-caller stale-length;do cp -a "$w/source" "$w/$p"; done
cat >>"$w/unseen-caller/main.go" <<'GO'
func unchecked(b []byte)uint32{return pair(b)}
GO
sed -i '/off:=block/a\ b=b[:0]' "$w/stale-length/main.go"
for p in unseen-caller stale-length; do
 (cd "$w/$p"; go test -p 1 . >/dev/null)
 reject "$w/$p" "$w/bad-$p" --prove-closed-byte-windows
done
rm -rf "$w/source" "$w/unseen-caller" "$w/stale-length"
for p in cargo rustc rustdoc; do ln -s "$sys/$p" "$w/tools/$p"; done
for p in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$p")")" "$w/tools/$p"; done
! PATH="$w/tools" command -v go
for mode in debug release;do
 flag=(); [[ "$mode" != release ]]||flag+=(--release)
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" RUSTFLAGS=-Awarnings \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 "$w/tools/cargo" run --offline --locked --quiet "${flag[@]}") >"$w/$mode"
 cmp "$w/expected" "$w/$mode"
done
printf '%s\n' '253 exact Go/Rust records in both Go-free profiles. The default, unproved typed caller and stale length all refuse atomically.'
