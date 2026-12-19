#!/usr/bin/env bash
set -euo pipefail
here=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
c=${ENDIAN_COMPILER:-"$w/gopher"}
if [[ -z ${ENDIAN_COMPILER:-} ]]; then
 (cd "$here"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
mkdir -p "$w/inputs" "$w/tools" "$w/home/tmp"
cp -a "$here/fixtures/bounded-endian/." "$w/inputs/"
(cd "$w/inputs"; go test -p 1 -count=1 ./...)
build(){
 "$c" translate --source "$1" --package . --tests unit-examples --postprocess none --out "$2"
}
build "$w/inputs" "$w/rust"
build "$w/inputs" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
diff -rq "$w/rust" "$here/generated/bounded-endian"
ref=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust/src/lib.rs" | tail -1)
test -n "$ref"
mkdir -p "$w/inputs/cmd/oracle" "$w/rust/src/bin"
cat >"$w/inputs/cmd/oracle/main.go" <<'GO'
package main
import (
 "fmt"
 source "example.invalid/bounded-endian"
)
func one(b []byte) (out string) {
 defer func(){if recover()!=nil {out="panic"}}()
 v:=source.Decode(b)
 return fmt.Sprintf("%08x/%016x/%08x/%04x",v.A,v.B,v.C,v.D)
}
func main(){
 for n:=0;n<193;n++{
  for seed:=0;seed<32;seed++{
   b:=make([]byte,n)
   for i:=range b{b[i]=byte(seed*171+i*53+(seed^i)*73)}
   v,ok:=source.DecodeIf(b)
   fmt.Printf("%s %v %08x/%016x/%08x/%04x\n",one(b),ok,v.A,v.B,v.C,v.D)
  }
 }
}
GO
cat >"$w/rust/src/bin/oracle.rs" <<'RS'
use go2rust_output::{go_slice::Slice,PLACEHOLDER::*};
fn main() {
    std::panic::set_hook(Box::new(|_|{}));
    for n in 0..193i64 {
        for seed in 0..32i64 {
            let b = Slice::literal((0..n).map(|i|(seed*171+i*53+(seed^i)*73) as u8).collect());
            let left=match std::panic::catch_unwind(std::panic::AssertUnwindSafe(||g_Decode(b.clone()))) {
                Ok(v) => format!("{:08x}/{:016x}/{:08x}/{:04x}",v.g_A,v.g_B,v.g_C,v.g_D),
                Err(_) => String::from("panic")
            };
            let (v,ok)=g_DecodeIf(b);
            println!("{} {} {:08x}/{:016x}/{:08x}/{:04x}",left,ok,v.g_A,v.g_B,v.g_C,v.g_D);
        }
    }
}
RS
sed -i "s/PLACEHOLDER/$ref/" "$w/rust/src/bin/oracle.rs"
(cd "$w/inputs"; go run -p 1 -buildvcs=false ./cmd/oracle >"$w/go")
test "$(wc -l <"$w/go")" -eq 6176
test "$(grep -c '^panic false ' "$w/go")" -eq 576
rm -rf "$w/inputs"
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$n")")" "$w/tools/$n"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" RUSTFLAGS=-Awarnings \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 "$w/tools/cargo" "$@")
}
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args+=(--release)
 native test --locked --offline --lib "${args[@]}" >"$w/$profile.test"
 grep -Fq '1 passed; 0 failed; 0 ignored' "$w/$profile.test"
 native run --locked --offline --bin oracle --quiet "${args[@]}" >"$w/$profile"
 cmp "$w/go" "$w/$profile"
done
refuse(){
 local label="$1" start="$2"
 mkdir "$w/$label"
 printf 'module example.invalid/%s\n\ngo 1.26\n' "$label" >"$w/$label/go.mod"
 printf 'package fixture\nimport "encoding/binary"\nimport "math/bits"\nfunc RotateForTest(x uint64)uint64{return bits.RotateLeft64(x,-3)}\n' >"$w/$label/p.go"
 printf '%s\n' "$start" 'return binary.LittleEndian.Uint64(src[0:8])+binary.LittleEndian.Uint64(src[8:16]) }' >>"$w/$label/p.go"
 (cd "$w/$label"; go test -p 1 .) >/dev/null
 local out="$w/bad-$label" rc=0
 "$c" translate --source "$w/$label" --package . --tests omit --postprocess none --out "$out" >"$w/$label.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$out" || -L "$out" ]]; then
  cat "$w/$label.log" >&2
  echo "expected atomic refusal ($label), got $rc" >&2;exit 1
 fi
 grep -Eq 'potentially trapping operands|separate a map, pointer or slice read' "$w/$label.log"
}
refuse unguarded 'func Decode(src []byte, other []byte, check bool)uint64{'
refuse short-prefix 'func Decode(src []byte, other []byte, check bool)uint64{ _=src[3]'
refuse stale 'func Decode(src []byte, other []byte, check bool)uint64{ _=src[15];src=other'
refuse other-header 'func Decode(src []byte, other []byte, check bool)uint64{ _=other[15]'
refuse conditional 'func Decode(src []byte, other []byte, check bool)uint64{ if check{_=src[15]}'
refuse parallel-rebind 'func Decode(src []byte, other []byte, check bool)uint64{ src,_=other,src[15]'
refuse mutable-sibling 'func Set(src []byte)uint64{src[0]=7;return 0}
func Decode(src []byte, other []byte, check bool)uint64{ _=src[15]; if check { return Set(src)+binary.LittleEndian.Uint64(src[0:8]) }'
mkdir "$w/nil-array"
printf 'module example.invalid/nil-array\n\ngo 1.26\n' >"$w/nil-array/go.mod"
cat >"$w/nil-array/p.go" <<'GO'
package nilarray
import ("encoding/binary"; "math/bits")
func Rot(x uint64)uint64 {return bits.RotateLeft64(x,-3)}
func Ratio(n uint64)uint64{return 1/n}
func Mixed(src []byte,p *[4]byte,n uint64)uint64{
 _=src[7]
 _=binary.LittleEndian.Uint64(src[:8])
 return uint64(len(p[:0]))+Ratio(n)
}
GO
cp "$w/nil-array/p.go" "$w/nil-array-p-original.go"
for variant in ':0' '0:' ':'; do
 sed "s/p\[:0\]/p[$variant]/" "$w/nil-array-p-original.go" >"$w/nil-array/p.go"
 (cd "$w/nil-array"; go test -p 1 .) >/dev/null
 out="$w/nil-array-rs"; rc=0
 "$c" translate --source "$w/nil-array" --package . --tests omit --postprocess none --out "$out" >"$w/nil-array.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$out" || -L "$out" ]]; then
  cat "$w/nil-array.log" >&2
  echo "expected atomic refusal for unrelated p[$variant], got $rc" >&2;exit 1
 fi
 grep -E 'potentially trapping operands|separate a map, pointer or slice read' "$w/nil-array.log" >/dev/null
done
printf '6,176 differential rows/profile, 576 combined short-input cases; oracle SHA256 '; sha256sum "$w/go" | cut -d' ' -f1
printf '%s\n' 'Exact fixed-window decoder passed Go and Go-free Rust; deterministic regeneration and ten atomic refusals passed.'
