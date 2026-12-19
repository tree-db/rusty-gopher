#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOEXPERIMENT= GOAMD64=v1
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
cp -R "$d/upstream/go-issue26153/." "$w/source/"
(
 cd "$w/source"; sha256sum -c SHA256SUMS
 cmp issue26153/issue26153.go "$(go env GOROOT)/test/fixedbugs/issue26153.go"
 go build -p 1 -buildvcs=false -o "$w/stock-go" ./issue26153
)
"$w/stock-go" >"$w/stock-go.log" 2>&1
test ! -s "$w/stock-go.log"
compiler=${SCALAR_POINTERS_COMPILER:-"$w/go2rust"}
if [[ -z ${SCALAR_POINTERS_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for out in stock stock-repeat; do
 "$compiler" translate --source "$w/source" --package ./issue26153 --tests include --postprocess none --out "$w/$out"
done
diff -rq "$w/stock" "$w/stock-repeat"
diff -rq "$d/generated/go-issue26153" "$w/stock"
python3 - "$w/stock/go2rust-manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
assert len(m["files"])==1
f=m["files"][0]
assert (f["go"], f["rust"], f["role"], f["sha256"])==(
 "issue26153/issue26153.go","src/ported/issue26153/issue26153.rs","production",
 "17d9f8aead7a2f8fea0f6f66f4e11dd82530d2b6cd01bde3bce4cdff72d6494d")
assert not m["not_selected"]
PY
rm -rf "$w/source"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}

mkdir -p "$w/cases"
printf 'module example.invalid/scalar-pointer-controls\ngo 1.26.0\n' >"$w/cases/go.mod"
for name in good load_nil store_nil compound_nil field element global pointer_to_pointer named loop closure_param search_param parallel mixed_read mixed_new direct_order hidden_order hidden_import pointer_helper_impl capacity test_only; do
 mkdir "$w/cases/$name"
done
cat >"$w/cases/good/p.go" <<'GO'
package main

import (
 "fmt"
 "math"
 "sort"
)

func parameter(i int) *int {
 p:=&i
 i+=1
 return p
}
func copyPointer(p *int)*int{return p}
func setNumber(p *int,n int){*p=n}
func clobber(p *int) int { *p=30; return 5 }
func initialize(p *int) int { *p+=3; return *p }
func writes(s *string) { *s="A\xff\x00" }
func boolSlot(b *bool){*b=false}
func floatSlot(f *float64){*f=1/math.Inf(-1)}
func returnLocal() *string {
 text:="escaped"
 return &text
}

func searchControls(needle int) (int,int) {
 p:=&needle
 plain:=sort.Search(5,func(i int)bool{return i>=*p})
 shadowed:=sort.Search(5,func(i int)bool{
  if i>=0 {
   i:=i
   q:=&i
   return *q>=*p
  }
  return false
 })
 return plain,shadowed
}

func associate(n int) int {
 fmt.Println("plain helper",n)
 return n
}
func loadSlot(p *int)int {return *p}

func main() {
 n:=3
 p:=&n
 same:=p
 distinct:=new(3)
 copyN:=new(n)
 zero:=new(int)
 var absent *int
 var nilAgain *int
 fmt.Println("identity",p==same,p!=distinct,p==distinct,absent==nilAgain,absent==nil,p!=nil)
 independent:=copyPointer(same)
 setNumber(independent,17)
 n++
 fmt.Println("shared and copied",*p,n,*distinct,*copyN,*zero)
 p=distinct
 *p=8
 fmt.Println("rebind",n,*same,*p)
 left:=parameter(8)
 right:=parameter(8)
 *left=22
 fmt.Println("activation identities",left!=right,*left,*right)
 *same+=clobber(same)
 fmt.Println("compound reload",n)
 q:=new(initialize(&n))
 n=100
 fmt.Println("single initialization",*q,n)
 var text string
 writes(&text)
 oldText:=new(text)
 text="rebound"
 raw:=*oldText
 fmt.Println("string bytes",len(raw),raw[1],raw[2])
 fmt.Println("return local",*returnLocal())
 b:=true
 boolSlot(&b)
 fmt.Println("bool",b)
 f:=1.25
 floatSlot(&f)
 negInf:=math.Inf(-1)
 fmt.Println("negative zero",1/f==negInf)
 a:=byte(6)
 aPtr:=&a
 var alias *uint8=aPtr
 *alias=9
 fmt.Println("predeclared alias",aPtr==alias,a,*alias)
 plain,shadowed:=searchControls(3)
 fmt.Println("search ordinary slot and shadowed local",plain,shadowed)
 helperPair:=associate(3)+associate(4)
 loaded:=loadSlot(&helperPair)
 divisor:=2
 quotient:=10/divisor
 fmt.Println("separate ordered work",loaded+quotient)
}
GO
cat >"$w/good-expect" <<'OUT'
identity true true false true true true
shared and copied 18 18 3 3 0
rebind 18 18 8
activation identities true 22 9
compound reload 35
single initialization 38 100
string bytes 3 255 0
return local escaped
bool false
negative zero true
predeclared alias true 9 9
search ordinary slot and shadowed local 3 3
plain helper 3
plain helper 4
separate ordered work 12
OUT
cat >"$w/cases/load_nil/p.go" <<'GO'
package main
import "fmt"
func deref(p *int) int {return *p}
func main(){fmt.Println("TRACE before-load");_ = deref(nil)}
GO
cat >"$w/cases/store_nil/p.go" <<'GO'
package main
import "fmt"
func site(p *int)*int{fmt.Println("TRACE address operand");return p}
func number()int{fmt.Println("TRACE value operand");return 7}
func main(){*site(nil)=number()}
GO
sed 's/\*site(nil)=number()/\*site(nil)+=number()/' "$w/cases/store_nil/p.go" >"$w/cases/compound_nil/p.go"
printf 'TRACE before-load\n' >"$w/load_nil-expect"
printf 'TRACE address operand\nTRACE value operand\n' >"$w/store_nil-expect"
cp "$w/store_nil-expect" "$w/compound_nil-expect"
cat >"$w/cases/field/p.go" <<'GO'
package field
type T struct{ N int }
func F() *int { t:=T{N:7}; return &t.N }
GO
cat >"$w/cases/element/p.go" <<'GO'
package element
func F(s []int) *int { return &s[0] }
GO
cat >"$w/cases/global/p.go" <<'GO'
package global
var n int
func F() *int { return &n }
GO
cat >"$w/cases/pointer_to_pointer/p.go" <<'GO'
package pointer_to_pointer
func F(p *int) **int { return &p }
GO
cat >"$w/cases/named/p.go" <<'GO'
package named
func F() (n int,p *int) { p=&n; return }
GO
cat >"$w/cases/loop/p.go" <<'GO'
package loop
func F() *int {
 for i:=0;i<3;i++{if i==2 { return &i }}
 return nil
}
GO
cat >"$w/cases/closure_param/p.go" <<'GO'
package closure_param
func F(){
 f:=func(n int)*int{return &n}
 p:=f(7)
 if *p!=7{panic("addressed closure parameter")}
}
GO
cat >"$w/cases/search_param/p.go" <<'GO'
package main
import ("fmt";"sort")
func main(){fmt.Println(sort.Search(5,func(i int) bool {return *(&i)>=3}))}
GO
cat >"$w/cases/parallel/p.go" <<'GO'
package parallel
func F(p,q *int) { *p,*q=*q,*p }
GO
cat >"$w/cases/mixed_read/p.go" <<'GO'
package mixed_read
func Change(p *int)int{*p=8;return 1}
func F(p *int)int{return *p+Change(p)}
GO
cat >"$w/cases/mixed_new/p.go" <<'GO'
package mixed_new
import "fmt"
func Other()*int{fmt.Println("call");return new(int)}
func F(d int)bool{return new(10/d)==Other()}
GO
cat >"$w/cases/direct_order/main.go" <<'GO'
package main
import "fmt"
func readPointer()*int{fmt.Println("reading pointer");return nil}
func main(){d:=0;z:=10/d+*readPointer();fmt.Println(z)}
GO
cat >"$w/cases/hidden_order/a_main.go" <<'GO'
package main
import "fmt"
func main(){d:=0;z:=10/d+read();fmt.Println(z)}
GO
cat >"$w/cases/hidden_order/z_pointer.go" <<'GO'
package main
import "fmt"
func read()int{var p *int;fmt.Println("reading");return *p}
GO
cat >"$w/cases/hidden_import/main.go" <<'GO'
package main
import ("fmt";"example.invalid/scalar-pointer-controls/pointer_helper_impl")
func bridge()int{return pointer_helper_impl.Read()}
func main(){d:=0;z:=10/d+bridge();fmt.Println(z)}
GO
cat >"$w/cases/pointer_helper_impl/read.go" <<'GO'
package pointer_helper_impl
import "fmt"
func Read()int{var p *int;fmt.Println("reading dependency");return *p}
GO
cat >"$w/cases/capacity/p.go" <<'GO'
package capacity
func Cell() *int {return new(7)}
func Capacity(s string) int { b:=[]byte(s); return cap(b) }
GO
cat >"$w/cases/test_only/p.go" <<'GO'
package test_only
func Seed()int {return 11}
GO
cat >"$w/cases/test_only/p_test.go" <<'GO'
package test_only
import "testing"
func TestLocal(t *testing.T){
 n:=Seed()
 p:=&n
 q:=p
 q2:=new(n)
 if p!=q || p==q2 {t.Fatal("scalar pointer identity")}
 *p=20
 if n!=20 || *q!=20 || *q2!=11 {t.Fatal("scalar pointer copy/alias")}
}
GO

for pkg in good load_nil store_nil compound_nil; do
 (cd "$w/cases"; go build -p 1 -buildvcs=false -o "$w/$pkg-go" "./$pkg")
 "$compiler" translate --source "$w/cases" --package "./$pkg" --tests omit --postprocess none --out "$w/$pkg-rust"
 if [[ $pkg == good ]]; then
  "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1
  cmp "$w/$pkg-expect" "$w/$pkg-go.log"
 else
  if "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1; then exit 1; fi
  grep '^TRACE ' "$w/$pkg-go.log" | cmp "$w/$pkg-expect" -
 fi
done
(cd "$w/cases"; go test -p 1 -count=1 ./test_only)
"$compiler" translate --source "$w/cases" --package ./test_only --tests include --postprocess none --out "$w/test-rust"

deny(){
 local pkg=$1 diagnostic=$2
 (cd "$w/cases"; go test -p 1 -c -o "$w/$pkg-go" "./$pkg") >"$w/check-$pkg.log" 2>&1
 if "$compiler" translate --source "$w/cases" --package "./$pkg" --tests omit --postprocess none --out "$w/$pkg-denied" >"$w/deny-$pkg" 2>&1; then
   echo "unexpected admission: $pkg" >&2; exit 1
 else test "$?" = 2
 fi
 if ! grep -Fq "$diagnostic" "$w/deny-$pkg"; then cat "$w/deny-$pkg" >&2; exit 1; fi
 test ! -e "$w/$pkg-denied"
}
deny field 'scalar address requires an admitted local variable or parameter'
deny element 'scalar address requires an admitted local variable or parameter'
deny global 'scalar address requires an admitted local variable or parameter'
deny pointer_to_pointer 'non-scalar or named type'
deny named 'address-taken loop bindings, parameters and named results are not lowered'
deny loop 'address-taken loop bindings, parameters and named results are not lowered'
deny closure_param 'local inline closure requires named non-addressed parameters'
(cd "$w/cases"; go run -p 1 -buildvcs=false ./search_param) >"$w/search-param-go.log"
printf '3\n' | cmp - "$w/search-param-go.log"
deny search_param 'sort.Search requires a non-addressed inline predicate parameter'
deny parallel 'pointer-backed destination requires a simple assignment'
deny mixed_read 'separate a map, pointer or slice read from sibling calls'
deny mixed_new 'scalar pointer sibling expressions mix calls with potentially trapping operands'
for pkg in direct_order hidden_order hidden_import;do
 (cd "$w/cases";go build -p 1 -buildvcs=false -o "$w/$pkg-go" "./$pkg")
 if "$w/$pkg-go" >"$w/$pkg.stdout" 2>"$w/$pkg.stderr";then exit 1;fi
done
printf 'reading pointer\n' | cmp - "$w/direct_order.stdout"
grep -Fq 'integer divide by zero' "$w/direct_order.stderr"
printf 'reading\n' | cmp - "$w/hidden_order.stdout"
grep -Fq 'nil pointer dereference' "$w/hidden_order.stderr"
printf 'reading dependency\n' | cmp - "$w/hidden_import.stdout"
grep -Fq 'nil pointer dereference' "$w/hidden_import.stderr"
deny direct_order 'scalar pointer sibling expressions mix calls with potentially trapping operands'
deny hidden_order 'scalar-pointer graph mixes calls with potentially trapping operands'
deny hidden_import 'scalar-pointer graph mixes calls with potentially trapping operands'
deny capacity 'graph using builtin scalar pointers'

rm -rf "$w/cases"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 for pkg in stock good; do
  path="$w/$pkg-rust"; [[ $pkg != stock ]] || path="$w/stock"
  native "$path" run --offline --locked --quiet "${args[@]}" >"$w/$pkg-$mode.log" 2>&1
  cmp "$w/$pkg-go.log" "$w/$pkg-$mode.log"
 done
 for pkg in load_nil store_nil compound_nil; do
  if native "$w/$pkg-rust" run --offline --locked --quiet "${args[@]}" >"$w/$pkg-$mode.log" 2>&1; then exit 1; fi
  grep '^TRACE ' "$w/$pkg-$mode.log" | cmp "$w/$pkg-expect" -
  grep -Fq 'nil Go pointer' "$w/$pkg-$mode.log"
 done
 native "$w/test-rust" test --offline --locked --lib "${args[@]}" >"$w/test-$mode"
 grep -Fq '1 passed; 0 failed' "$w/test-$mode"
done

if [[ -n ${SCALAR_POINTERS_REPLAY_OUT:-} ]]; then
 mkdir "$SCALAR_POINTERS_REPLAY_OUT"
 for name in stock good-rust load_nil-rust store_nil-rust compound_nil-rust test-rust; do
  mkdir "$SCALAR_POINTERS_REPLAY_OUT/$name"
  cp -R "$w/$name/"{Cargo.toml,Cargo.lock,go2rust-manifest.json,src} "$SCALAR_POINTERS_REPLAY_OUT/$name/"
 done
 cp "$w/"{good,load_nil,store_nil,compound_nil}-expect "$SCALAR_POINTERS_REPLAY_OUT/"
fi

# Reproduce the old bug in an isolated generated copy. The actual Go
# self-check, not a new Rust-only assertion, must catch the removed store.
sed -i 's/\*_g_ptr_place = _g_ptr_rhs;/let _ = _g_ptr_rhs;/' "$w/stock/src/ported/issue26153/issue26153.rs"
if native "$w/stock" run --offline --locked --quiet >"$w/mutant" 2>&1; then exit 1; fi
grep -Fq 'write incorrectly elided' "$w/mutant"
echo 'PASS: whole original issue26153 and lost-store mutation, exact scalar alias/escape/identity/capture traces, 3 nil-load/store controls, 15 refusals, including the Go-valid Search predicate and helper-hidden pointer order, Go-free debug and release'
