#!/usr/bin/env bash
# Select real import graphs, not a concatenation of the Go source files.
# Optional argument: the previous compiler, as a sensitivity check.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
if [[ -n $old ]]; then old=$(realpath "$old"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir -p "$w/go"/{a_view,z_seed,z_text,a_empty,z_grow,z_order,z_legacy,z_capacity} "$w/tools" "$w/home/tmp"
printf 'module example.org/buffergraph\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/z_seed/seed.go" <<'GO'
package factory
import b "bytes"
func New(seed []byte) *b.Buffer { return b.NewBuffer(seed) }
GO
# A separate dependency keeps the intentional capacity escape out of the
# positive graphs, which each select only reachable packages.
cat >"$w/go/z_text/text.go" <<'GO'
package factory
import "bytes"
func FromText(s string) *bytes.Buffer { return bytes.NewBuffer([]byte(s)) }
GO
cat >"$w/go/a_view/header.go" <<'GO'
package view
import "example.org/buffergraph/z_seed"
func View(seed []byte) []byte { return factory.New(seed).Bytes() }
GO
cat >"$w/go/a_view/read.go" <<'GO'
package view
import "example.org/buffergraph/z_seed"
func Consume(seed []byte) (int,int,int,byte) {
 b:=factory.New(seed)
 dst:=make([]byte,1)
 n,_:=b.Read(dst)
 unread:=b.Bytes()
 return n,len(unread),cap(unread),unread[0]
}
GO
cat >"$w/go/a_empty/empty.go" <<'GO'
package factory
import "bytes"
func New() *bytes.Buffer { return bytes.NewBuffer(nil) }
func Mark(t []byte) *bytes.Buffer { t[0]=77; return New() }
GO
cat >"$w/go/z_grow/play.go" <<'GO'
package grow
import "example.org/buffergraph/a_empty"
func Play(payload []byte) (int,int,byte,byte,int,int) {
 b:=factory.New()
 b.Write([]byte{65,66,67})
 v:=b.Bytes()
 first:=cap(v)
 v[1]=90
 dst:=make([]byte,1)
 _,_=b.Read(dst)
 unread:=b.Bytes()
 prefix,remaining:=unread[0],cap(unread)
 b.Write(payload)
 grown:=b.Bytes()
 return first,remaining,dst[0],prefix,len(grown),cap(grown)
}
func choose(a int, b []byte) int { return len(b)+a }
func Staged(d int,t []byte) int {
 b:=factory.Mark(t)
 q:=1/d
 return choose(q,b.Bytes())
}
GO
cat >"$w/go/z_order/order.go" <<'GO'
package order
import "example.org/buffergraph/a_empty"
func choose(a int, b []byte) int { return len(b)+a }
func Check(d int,t []byte) int { return choose(1/d,factory.Mark(t).Bytes()) }
GO
cat >"$w/go/z_capacity/capacity.go" <<'GO'
package capacity
import "example.org/buffergraph/z_text"
func View(s string) []byte { return factory.FromText(s).Bytes() }
GO
cat >"$w/go/z_legacy/plain.go" <<'GO'
package legacy
import "example.org/buffergraph/z_seed"
type fake struct{ N byte }
func (f fake) Bytes() []byte {return []byte{f.N}}
func Text() (string,byte) {
 r:=fake{17}
 s:=r.Bytes()
 n:=s[0]
 text:=factory.New([]byte("old")).String()
 return text,n
}
GO
cat >"$w/go/z_legacy/plain_test.go" <<'GO'
package legacy
import "testing"
func TestPlain(t *testing.T) {
 s,n:=Text()
 if s!="old" || n!=17 {t.Fatal("unexpected fake view")}
}
GO
cat >"$w/go/z_legacy/aliased_test.go" <<'GO'
package legacy
import ("testing"; "example.org/buffergraph/z_seed")
func TestAliased(t *testing.T) {
 b:=factory.New([]byte("abc"))
 s:=b.Bytes()
 s[0]='z'
 if b.String()!="zbc" {t.Fatal("not aliased")}
}
GO
cat >"$w/go/main.go" <<'GO'
package main
import (
 "fmt"; "os"
 a "example.org/buffergraph/a_view"
 c "example.org/buffergraph/z_capacity"
 z "example.org/buffergraph/z_grow"
 o "example.org/buffergraph/z_order"
)
func trace(label string, f func(int,[]byte)int){
 p:=[]byte{0}
 defer func(){fmt.Println(label,recover()!=nil,p[0])}()
 f(0,p)
}
var escaped []byte
func main(){
 s:=make([]byte,3,9)
 copy(s,[]byte{1,2,3})
 v:=a.View(s)
 v[0]=7; s[1]=8
 fmt.Println("seed",len(v),cap(v),s[0],v[1])
 n,l,k,x:=a.Consume(s)
 fmt.Println("consume",n,l,k,x)
 nilView:=a.View(nil)
 empty:=a.View(make([]byte,0,7))
 fmt.Println("empty",len(nilView),cap(nilView),nilView==nil,len(empty),cap(empty),empty==nil)
 f,g,h,i,j,k:=z.Play(make([]byte,90))
 fmt.Println("growth",f,g,h,i,j,k)
 trace("staged",z.Staged)
 trace("order",o.Check)
 escaped=c.View(os.Args[1])
 fmt.Println("cap",len(escaped),cap(escaped),string(escaped))
}
GO
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go run "${flags[@]}" . abc) >"$w/expected"
(cd "$w/go"; go test "${flags[@]}" ./z_legacy) >/dev/null
for line in 'seed 3 9 7 8' 'consume 1 2 8 8' 'empty 0 0 true 0 7 false' 'growth 64 63 65 90 92 128' \
 'staged true 77' 'order true 77' 'cap 3 8 abc'; do
 grep -Fxq "$line" "$w/expected"
done
(cd "$w/go"; go list -f '{{join .Imports ","}}' ./a_view ./z_grow) >"$w/imports"
cmp <(printf 'example.org/buffergraph/z_seed\nexample.org/buffergraph/a_empty\n') "$w/imports"
compiler=${BUFFER_GRAPH_COMPILER:-"$w/gopher"}
if [[ -z ${BUFFER_GRAPH_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
P=go1.26.3-linux-amd64-v1-heap
translate() {
 local bin=$1 package=$2 out=$3; shift 3
 "$bin" translate --source "$w/go" --package "$package" --postprocess none --out "$w/$out" "$@"
}
view='bytes.Buffer.Bytes (aliased byte view, pinned growth)'
legacy='bytes.NewBuffer (shared initial backing, read-only graph)'
if [[ -n $old ]]; then
 if translate "$old" ./a_view old-rejected --tests omit --append-profile "$P" >"$w/old.err" 2>&1; then exit 1; fi
 grep -Fq 'Buffer.Bytes requires the pinned append heap profile and a supported concrete receiver' "$w/old.err"
 translate "$old" ./z_legacy legacy-old --tests unit --test-file plain_test.go --append-profile "$P"
fi
translate "$compiler" ./a_view seed --tests omit --append-profile "$P"
translate "$compiler" ./z_grow grow --tests omit --append-profile "$P"
translate "$compiler" ./z_legacy legacy-unit --tests unit --test-file plain_test.go --append-profile "$P"
translate "$compiler" ./z_legacy legacy-both --tests include --append-profile "$P"
for p in seed grow legacy-both; do grep -Fq "$view" "$w/$p/go2rust-stdlib-adapters.json"; done
grep -Fq "$legacy" "$w/legacy-unit/go2rust-stdlib-adapters.json"
if grep -Fq "$view" "$w/legacy-unit/go2rust-stdlib-adapters.json"; then exit 1; fi
if [[ -n $old ]]; then diff -rq "$w/legacy-old" "$w/legacy-unit"; fi
if translate "$compiler" ./a_view no-profile --tests omit >"$w/no-profile.log" 2>&1; then exit 1; fi
grep -Fq 'Buffer.Bytes requires the pinned append heap profile' "$w/no-profile.log"
test ! -e "$w/no-profile"
if translate "$compiler" ./z_order unordered --tests omit --append-profile "$P" >"$w/unordered.log" 2>&1; then exit 1; fi
grep -Fq 'buffered I/O or Unicode adapter operands' "$w/unordered.log"
test ! -e "$w/unordered"
if translate "$compiler" ./z_capacity dynamic-cap --tests omit --append-profile "$P" >"$w/dynamic-cap.log" 2>&1; then exit 1; fi
grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using bytes.Buffer.Bytes' "$w/dynamic-cap.log"
test ! -e "$w/dynamic-cap"
mkdir -p "$w/seed/src/bin" "$w/grow/src/bin"
module() { printf '%s' "example.org/buffergraph/$1" | sha256sum | cut -c1-16; }
cat >"$w/seed/src/bin/check.rs" <<'RS'
use go2rust_output::{go_slice::Slice, SCOPE::{g_View,g_Consume}};
fn main(){
 let s=Slice::make(3,Some(9));
 s.set(0,1); s.set(1,2); s.set(2,3);
 let v=g_View(s.clone());
 v.set(0,7); s.set(1,8);
 println!("seed {} {} {} {}",v.len(),v.cap(),s.get(0),v.get(1));
 let (n,l,k,x)=g_Consume(s);
 println!("consume {n} {l} {k} {x}");
 let a=g_View(Slice::default());
 let b=g_View(Slice::make(0,Some(7)));
 println!("empty {} {} {} {} {} {}",a.len(),a.cap(),a.is_nil(),b.len(),b.cap(),b.is_nil());
}
RS
cat >"$w/grow/src/bin/check.rs" <<'RS'
use go2rust_output::{go_slice::Slice, SCOPE::{g_Play,g_Staged}};
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main(){
 let (f,g,h,i,j,k)=g_Play(Slice::make(90,None));
 println!("growth {f} {g} {h} {i} {j} {k}");
 std::panic::set_hook(Box::new(|_|()));
 let t=Slice::literal(vec![0]);
 let trapped=catch_unwind(AssertUnwindSafe(||g_Staged(0,t.clone()))).is_err();
 println!("staged {trapped} {}",t.get(0));
}
RS
sed -i "s/SCOPE/p_$(module a_view)/" "$w/seed/src/bin/check.rs"
sed -i "s/SCOPE/p_$(module z_grow)/" "$w/grow/src/bin/check.rs"
rm -rf "$w/go"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native(){
 local sub=$1; shift
 (cd "$w/$sub"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
grep -vE '^(cap|order) ' "$w/expected" >"$w/admitted"
for mode in debug release; do
 rust=(); if [[ "$mode" == release ]]; then rust+=(--release); fi
 { native seed run --offline --locked --quiet "${rust[@]}" --bin check
   native grow run --offline --locked --quiet "${rust[@]}" --bin check; } >"$w/actual"
 cmp "$w/admitted" "$w/actual"
 native legacy-unit test --offline --locked --quiet "${rust[@]}" --lib >"$w/test"
 grep -Fq '1 passed; 0 failed' "$w/test"
 native legacy-both test --offline --locked --quiet "${rust[@]}" --lib >"$w/test"
 grep -Fq '2 passed; 0 failed' "$w/test"
done
echo 'PASS: selected cross-package concrete Buffer.Bytes, both emission orders, nil/empty/alias/cap/growth, order/profile/capacity refusals, typed user method and excluded-test controls'
