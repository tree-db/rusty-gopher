#!/usr/bin/env bash
# Qualify inline single append without changing heap, alias or operand rules.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
prior=${1:-}; if [[ -n $prior ]]; then prior=$(realpath "$prior");fi
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
g=${SINGLE_APPEND_COMPILER:-"$w/gopher"}
if [[ -z ${SINGLE_APPEND_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust=-l -o "$g" .)
fi
mkdir "$w/empty"
module() {
 mkdir "$w/$1"
 printf 'module example.org/singleappend\ngo 1.26.3\n' >"$w/$1/go.mod"
}
translate() {
 "$1" translate --source "$w/$2" --package . --tests omit --postprocess none \
   --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$3"
}
build_rust() {
 local name=$1 mode=$2 flags=()
 if [[ $mode == release ]];then flags+=(--release);fi
 cargo build --offline --locked --quiet "${flags[@]}" --manifest-path "$w/$name/Cargo.toml"
}
native() {
 (cd "$w/empty"; env -i PATH= "$w/$1/target/$2/go2rust-output")
}
build_go() {
 (cd "$w/$1"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/$1-go" .)
}
module accepted
cat >"$w/accepted/main.go" <<'GO'
package main
import "fmt"

type Named []byte
func addNamed(s Named, b byte) Named {return append(s,b)}
func host(s []byte) []byte {fmt.Println("host");return s}
func item(s []byte) byte {fmt.Println("item");s[0]=88;return s[0]}
func main(){
 var nils []byte
 empty:=[]byte{}
 first:=append(nils,byte(7))
 nilSame:=append(nils)==nil
 emptySame:=append(empty)==nil
 fmt.Println("nil",nilSame,emptySame,first[0],len(first),cap(first))
 base:=[]byte{10,20,30,40}
 p:=base[1:2]
 a:=base[2:]
 same:=append(p,base[0])
 fmt.Println("inplace",a[0],same[1],len(p),cap(same))
 split:=append(p[:1:1],same[1])
 split[0]=77
 fmt.Println("detach",base[1],split[0],split[1],len(split),cap(split))
 words:=[]string{"λ","b","c","d"}
 kept:=append(words[1:2],words[0])
 words[0]="changed"
 other:=append(kept[:2:2],kept[0])
 other[0]="new"
 fmt.Println("noncopy",words[2],kept[0],kept[1],other[0],other[2],cap(other))
 n:=addNamed(Named{8},9)
 fmt.Println("named",n[0],n[1],len(n),cap(n))
 h:=make([]byte,1,2)
 seq:=append(host(h),item(h))
 fmt.Println("ordered",h[0],seq[1],len(h),cap(seq))
 m:=append(seq,44,55)
 fmt.Println("multi",m[1],m[2],m[3])
 t:=append(m,"\x00\xff"...)
 fmt.Println("spread",t[4],t[5])
}
GO
build_go accepted
"$w/accepted-go" >"$w/go-accepted.out"
grep -Fxq 'inplace 10 10 1 3' "$w/go-accepted.out"
grep -Fxq 'detach 20 77 10 2 8' "$w/go-accepted.out"
grep -Fxq 'ordered 88 88 1 2' "$w/go-accepted.out"
grep -Fxq 'spread 0 255' "$w/go-accepted.out"
translate "$g" accepted fixed-good
grep -Fq '.append_values([g_b], 1, false)' "$w/fixed-good/src/ported/main.rs"
grep -Fq 'values:impl AsRef<[T]>' "$w/fixed-good/src/go_slice.rs"
grep -Fq 'append_values(vec![' "$w/fixed-good/src/ported/main.rs"
grep -Fq '.bytes().to_vec()' "$w/fixed-good/src/ported/main.rs"
crates=(fixed-good)
if [[ -n $prior ]];then
 translate "$prior" accepted before-good
 grep -Fq '.append_values(vec![g_b], 1, false)' "$w/before-good/src/ported/main.rs"
 crates+=(before-good)
fi
for crate in "${crates[@]}";do
 for mode in debug release;do
  build_rust "$crate" "$mode"
  native "$crate" "$mode" >"$w/$crate-$mode.out"
  cmp "$w/go-accepted.out" "$w/$crate-$mode.out"
 done
done

module trapping
cat >"$w/trapping/main.go" <<'GO'
package main
import "fmt"
func head(s []byte)[]byte{fmt.Println("head");return s}
func value(s []byte,i int)byte{fmt.Println("value");return s[i]}
func trial(s []byte,i int)[]byte{return append(head(s),value(s,i))}
func main(){out:=trial(nil,1);fmt.Println(len(out))}
GO
build_go trapping
if "$w/trapping-go" >"$w/go-trap.out" 2>"$w/go-trap.err";then exit 1;fi
printf 'head\nvalue\n' | cmp - "$w/go-trap.out"
grep -Fq 'index out of range' "$w/go-trap.err"
translate "$g" trapping fixed-trap
for mode in debug release;do
 build_rust fixed-trap "$mode"
 if native fixed-trap "$mode" >"$w/rust-trap.out" 2>"$w/rust-trap.err";then exit 1;fi
 cmp "$w/go-trap.out" "$w/rust-trap.out"
 grep -Fq 'index out of range' "$w/rust-trap.err"
done

module only_spread
cat >"$w/only_spread/core.go" <<'GO'
package control
func Spread(a,b []byte)[]byte{return append(a,b...)}
GO
translate "$g" only_spread spread-fixed
grep -Fq 'pub fn append_values(mut self,values:Vec<T>' "$w/spread-fixed/src/go_slice.rs"
if [[ -n $prior ]];then
 translate "$prior" only_spread spread-before
 diff -rq "$w/spread-before" "$w/spread-fixed"
fi
printf '%s\n' 'PASS: byte, named and string append parity in both Rust profiles; nil/growth/alias/effects and trap order; multi/spread unchanged; spread-only crate uses the original Vec helper'
