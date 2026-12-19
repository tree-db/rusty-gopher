#!/usr/bin/env bash
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
sys=$(rustc --print sysroot)/bin
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
printf 'module example.invalid/rotate32-fields\n\ngo 1.26\n' >"$w/source/go.mod"
cat >"$w/source/main.go" <<'GO'
package main
import ("fmt";"math/bits")
type State struct {Lo uint32;Hi uint64}
func Word(x uint32,k int)(uint32,uint64) {
 q:=State{Lo:x,Hi:0xfedcba9876543210}
 q.Lo ^= 0x80000001
 q.Lo &= 0x7fffffff
 q.Lo |= 0x04000000
 q.Hi &^= 0xff00ff00ff0000ff
 return bits.RotateLeft32(q.Lo,k),bits.RotateLeft64(q.Hi,k)
}
func step1(s []int,x uint32)uint32{s[0]=11;return x}
func step2(s []int,k int)int{s[0]=s[0]*10+2;return k}
func main(){
 for _, k:=range []int{-9223372036854775808,-129,-66,-65,-64,-33,-32,-31,-1,0,1,31,32,33,63,64,65,129,9223372036854775807} {
  for _,x:=range []uint32{0,1,0x7fffffff,0x80000000,0xffffffff,0x5a5aa5a5}{
   a,b:=Word(x,k)
   s:=[]int{0}
   c:=bits.RotateLeft32(step1(s,x),step2(s,k))
   fmt.Println(x,k,a,b,c,s[0])
  }
 }
}
GO
c=${ROTATE_COMPILER:-"$w/gopher"}
if [[ -z ${ROTATE_COMPILER:-} ]];then
 (cd "$here"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
(cd "$w/source"; go run -p 1 -buildvcs=false . >"$w/expected")
test "$(wc -l <"$w/expected")" -eq 114
"$c" translate --source "$w/source" --package . --tests omit --stdlib-calls --postprocess none --out "$w/rust"
grep -Fq 'math/bits.RotateLeft32' "$w/rust/go2rust-stdlib-call-sites.json"
rm -rf "$w/source"
for p in cargo rustc rustdoc; do ln -s "$sys/$p" "$w/tools/$p"; done
for p in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$p")")" "$w/tools/$p"; done
! PATH="$w/tools" command -v go
for mode in debug release; do
 args=(); [[ "$mode" != release ]]||args+=(--release)
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" RUSTFLAGS=-Awarnings \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 "$w/tools/cargo" run --offline --locked --quiet "${args[@]}") >"$w/$mode"
 cmp "$w/expected" "$w/$mode"
done
for p in bare-pointer order; do
 mkdir "$w/$p"
 printf 'module example.invalid/%s\n\ngo 1.26\n' "$p" >"$w/$p/go.mod"
done
cat >"$w/bare-pointer/p.go" <<'GO'
package fixture
type Word struct {X uint32}
func Write(w *Word,x uint32){w.X ^= x}
GO
cat >"$w/order/p.go" <<'GO'
package fixture
import "math/bits"
func Touch(buf []int)uint32{buf[0]=7;return 4}
func Mixed(buf []int,div int)int{return 10/div+int(bits.RotateLeft32(Touch(buf),1))}
GO
for p in bare-pointer order; do
 (cd "$w/$p"; go test -p 1 .) >/dev/null
 bad="$w/bad-$p"; rc=0
 "$c" translate --source "$w/$p" --package . --tests omit --postprocess none --out "$bad" >"$w/$p.log" 2>&1||rc=$?
 if [[ $rc != 2 || -e $bad || -L $bad ]];then
  cat "$w/$p.log" >&2
  echo "expected atomic refusal ($p), got $rc" >&2
  exit 1
 fi
done
grep -Fq '{"code":"unsupported","path":"p.go","line":3,"column":30,"detail":"pointer-backed assignment operator not lowered"}' "$w/bare-pointer.log"
grep -Fq 'potentially trapping operands' "$w/order.log"
printf '%s\n' '114 exact Go/Rust scalar records in both Go-free profiles; RotateLeft32 audit plus pointer and trap-order refusals passed.'
