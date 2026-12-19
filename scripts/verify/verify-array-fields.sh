#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd);w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/cmd/probe"
printf 'module example.org/array-field\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/arrays.go" <<'GO'
package arrays
type Packet struct {Data [8]byte; Wide [1024]byte }
func New() *Packet { return &Packet{Data:[8]byte{0,1,2,3,4,5,6,7}} }
func View(p *Packet,lo,hi,max int) []byte {return p.Data[lo:hi:max]}
func Get(p *Packet,ix int) byte {return p.Data[ix]}
func Put(p *Packet,ix int,v byte) {p.Data[ix]=v}
func Replace(p *Packet) {p.Data=[8]byte{5,6,7,8,9}}
func Copy(p *Packet)[8]byte{return p.Data}
func Wide(p *Packet,i int) []byte {return p.Wide[i:1024]}
func Overlap(p *Packet) int {return copy(p.Data[1:],p.Data[:])}
func separate() (Packet,int) {return Packet{Data:[8]byte{8,9}},10}
func FreshShadow(p Packet) byte {
 orig:=p.Data[:]
 {
  p,n:=separate()
  orig[1]=70
  p.Data[1]=byte(n)
  if p.Data[1]!=10 {return 0}
 }
 return p.Data[1]
}
func Owned(p *Packet) byte {
 v:=*p
 s:=v.Data[:]
 p.Data[0]=88
 s[0]=77
 return v.Data[0]
}
func mark(trace []int64,n int64, v int) int {trace[0]=10*trace[0]+n;return v}
func riskyValue(trace []int64) byte { mark(trace,2,0);return 41 }
func SliceFault(p *Packet,t []int64) { _ = p.Data[mark(t,1,0):mark(t,2,4):mark(t,3,8)] }
func IndexFault(p *Packet,t []int64) { _ = p.Data[mark(t,1,0)] }
func StoreFault(p *Packet,t []int64) { p.Data[mark(t,1,0)] = riskyValue(t) }
func BoundsFault(p *Packet,t []int64) { _ = p.Data[mark(t,1,-1):mark(t,2,4):mark(t,3,8)] }
GO
cat >"$w/go/arrays_test.go" <<'GO'
package arrays
import "testing"
func TestViews(t *testing.T) {
 p:=New()
 s:=View(p,1,4,6)
 if len(s)!=3||cap(s)!=5 {t.Fatalf("view bounds")}
 s[0]=91
 if Get(p,1)!=91{t.Fatalf("view became a copy")}
 Put(p,2,92)
 if s[1]!=92{t.Fatalf("direct field lost old alias")}
 old:=Copy(p)
 Replace(p)
 if s[0]!=6||s[1]!=7||s[2]!=8||old[1]!=91||old[2]!=92 {t.Fatalf("array assignment or value copy lost its semantics")}
 if Owned(p)!=77||Get(p,0)!=88{t.Fatalf("struct value copy shared array backing")}
 w:=Wide(p,1000);w[0]=6
 if Wide(p,999)[1]!=6{t.Fatalf("large zero array field")}
 if Overlap(p)!=7||Get(p,1)!=88||Get(p,2)!=6{t.Fatalf("overlap must be memmove")}
 if FreshShadow(CopyRecord(p))!=70{t.Fatalf("fresh or shadowed record must use a separate field address")}
}
func CopyRecord(p *Packet) Packet {return *p}
GO
cat >"$w/go/cmd/probe/main.go" <<'GO'
package main
import("fmt";"example.org/array-field")
func try(f func(*arrays.Packet,[]int64),p *arrays.Packet){
 t:=[]int64{0}
 defer func(){if recover()==nil{panic("missing array trap")};fmt.Println(t[0])}()
 f(p,t)
}
func main(){try(arrays.SliceFault,nil);try(arrays.IndexFault,nil);try(arrays.StoreFault,nil);try(arrays.BoundsFault,arrays.New())}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .;go run -buildvcs=false ./cmd/probe >"$w/go-proof")
printf '123\n1\n12\n123\n' | diff -u "$w/go-proof" -
"$w/rusty" translate --source "$w/go" --package . --out "$w/rust"
grp=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,pathlib,sys
x=json.loads(pathlib.Path(sys.argv[1]).read_text())['files'][0]['package']
print('p_'+hashlib.sha256(x.encode()).hexdigest()[:16])
PY
)
# Addressable views are deliberately cheap; no bytes moved by shared_view.
grep -Fq 'self.0.clone()' "$w/rust/src/go_slice.rs"
grep -Fq '.shared_view()' "$w/rust/src/ported/arrays.rs"
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$grp/g" >"$w/rust/src/bin/probe.rs" <<'RS'
use go2rust_output::PORTPKG::{g_Packet,g_New,g_SliceFault,g_IndexFault,g_StoreFault,g_BoundsFault};
use go2rust_output::{go_slice::Slice,go_ptr::Ptr};
fn trial(f:fn(Ptr<g_Packet>, Slice<i64>),p:Ptr<g_Packet>){
 let t=Slice::literal(vec![0i64]);
 let r=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||f(p,t.clone())));
 assert!(r.is_err());
 println!("{}",t.get(0));
}
fn main(){trial(g_SliceFault,Ptr::default());trial(g_IndexFault,Ptr::default());trial(g_StoreFault,Ptr::default());trial(g_BoundsFault,g_New());}
RS
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --bin probe --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/probe" >"$w/rust-proof-$mode" 2>"$w/fault-$mode"
 diff -u "$w/go-proof" "$w/rust-proof-$mode"
done
# Runtime anti-copy control: turning a view into an owned copy compiles, but
# the source-level alias assertion must reject the behavior.
sed -i '/pub fn shared_view/,/^    }/s/self.0.clone()/Slice::literal(self.0.to_vec())/' "$w/rust/src/go_slice.rs"
if cargo test --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -Fq 'view became a copy' "$w/mutant"
# Wholesale rebinding needs to preserve every extant field view and is not
# yet lowered; fail before producing a misleading value replacement.
cat >>"$w/go/arrays.go" <<'GO'
func Unsupported(p *Packet){*p=Packet{}}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
if "$w/rusty" translate --source "$w/go" --package . --out "$w/no-overwrite" >"$w/diag" 2>&1;then exit 1;fi
grep -Fq 'whole-record overwrite with addressable array fields is not lowered' "$w/diag"
test ! -e "$w/no-overwrite"
sed -i '/^func Unsupported(/d' "$w/go/arrays.go"
cat >>"$w/go/arrays.go" <<'GO'
func RedeclKeepsFieldAddress() int {
 p:=Packet{Data:[8]byte{1,2}}
 view:=p.Data[:]
 p,n := separate()
 return int(view[1])*1000+int(p.Data[1])*100+n
}
GO
cat >>"$w/go/arrays_test.go" <<'GO'
func TestRedecl(t *testing.T) {
 if RedeclKeepsFieldAddress()!=9910 {t.Fatalf("reused record binding changed address")}
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
if "$w/rusty" translate --source "$w/go" --package . --out "$w/no-redeclare" >"$w/diag" 2>&1;then exit 1;fi
grep -Fq 'whole-record overwrite with addressable array fields is not lowered' "$w/diag"
test ! -e "$w/no-redeclare"
echo 'PASS: no-copy addressable fixed-array views, independent value copies, nil/bounds order, and refusal of reused record assignment'

# The Go compiler can run an RHS call before a potentially trapping LHS
# operand computation. The final nil dereference is a separate store-stage
# check and must still happen only after all RHS effects (StoreFault above).
mkdir "$w/order"
printf 'module example.org/array-order\ngo 1.26.0\n' >"$w/order/go.mod"
cat >"$w/order/main.go" <<'GO'
package main
import "fmt"
type Packet struct { Data [4]byte }
func called() byte { fmt.Println("called before index trap"); return 2 }
func main() { p:=&Packet{}; z:=0; p.Data[1/z]=called() }
GO
(cd "$w/order"; go build -buildvcs=false -o "$w/ordered-go" .)
if "$w/ordered-go" >"$w/order.out" 2>"$w/order.err"; then exit 1;fi
grep -Fxq 'called before index trap' "$w/order.out"
grep -Fq 'integer divide by zero' "$w/order.err"
if "$w/rusty" translate --source "$w/order" --out "$w/no-order" --postprocess none >"$w/diag" 2>&1; then exit 1;fi
grep -Fq 'array field store mixes calls with potentially trapping operands' "$w/diag"
test ! -e "$w/no-order"
echo 'PASS: refuse unresolved Go call-before-index-trap order, preserve delayed nil and ordinary array-field stores'

# Go may execute the sibling call before loading the array contents, at
# each of the indexed, full-array, and containing-record value read sites.
mkdir "$w/load"
printf 'module example.org/array-load-order\ngo 1.26.0\n' >"$w/load/go.mod"
cat >"$w/load-prefix" <<'GO'
package main
import "fmt"
type S struct { Data [2]byte }
func change(b []byte) byte {b[0]=7;return 1}
func changeA(b []byte) [2]byte {b[0]=7;return [2]byte{7}}
func changeS(b []byte) S {b[0]=7;return S{Data:[2]byte{7}}}
func readA(a [2]byte,d byte)byte {return a[0]+d}
func readS(a S,d byte)byte {return a.Data[0]+d}
GO
for kind in index inline array-arg record-arg array-eq record-eq; do
  setup='var v S; s:=v.Data[:]'
  expected=8
  case "$kind" in
    index) expr='v.Data[0]+change(s)' ;;
    inline) setup='var v S'; expr='v.Data[0]+change(v.Data[:])' ;;
    array-arg) expr='readA(v.Data,change(s))' ;;
    record-arg) expr='readS(v,change(s))' ;;
    array-eq) expr='v.Data==changeA(s)'; expected=true ;;
    record-eq) expr='v==changeS(s)'; expected=true ;;
  esac
  cp "$w/load-prefix" "$w/load/main.go"
  printf 'func main(){%s;fmt.Println(%s)}\n' "$setup" "$expr" >>"$w/load/main.go"
  (cd "$w/load";go build -buildvcs=false -o "$w/load-go" .)
  "$w/load-go" >"$w/load-go.out"
  grep -Fxq "$expected" "$w/load-go.out"
  if "$w/rusty" translate --source "$w/load" --out "$w/no-load-$kind" --postprocess none >"$w/diag" 2>&1; then exit 1; fi
  grep -Fq 'separate a map, pointer or slice read from sibling calls' "$w/diag"
  test ! -e "$w/no-load-$kind"
done

# An explicit earlier load keeps its value, but an earlier slice header
# still aliases the backing bytes. Staging an index or bound is not a load.
cp "$w/load-prefix" "$w/load/main.go"
cat >>"$w/load/main.go" <<'GO'
func viewRead(b []byte,n byte) byte {return b[0]+n}
func bound() int {fmt.Println("bound");return 1}
func main(){
 var v S
 s:=v.Data[:]
 at:=v.Data[0]
 a:=v.Data
 r:=v
 delta:=change(s)
 fmt.Println(at+delta,readA(a,delta),readS(r,delta),int(v.Data[0]))
 var view S
 viaHeader:=viewRead(view.Data[:],change(view.Data[:]))
 size:=len(view.Data)+int(change(view.Data[:]))
 view.Data[bound()]=3
 one:=view.Data[bound()]
 fmt.Println(viaHeader,size,one)
}
GO
(cd "$w/load";go build -buildvcs=false -o "$w/load-go" .)
"$w/load-go" >"$w/load-go.out"
printf '1 1 1 7\nbound\nbound\n8 3 3\n' | diff -u "$w/load-go.out" -
"$w/rusty" translate --source "$w/load" --out "$w/load-rust"
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/load-rust/Cargo.toml"
 env -i PATH=/usr/bin:/bin "$w/load-rust/target/$mode/go2rust-output" >"$w/load-rust-$mode.out"
 cmp "$w/load-go.out" "$w/load-rust-$mode.out"
done
echo 'PASS: Go can load aliased array fields after sibling calls; mixed indexed/array/record reads refuse; explicit staging and views match'

# An explicit return implicitly overwrites a named result even if the
# returned slice has already escaped into a sibling result. Go also copies
# the record out of its slot: the caller's record and old view do not alias.
mkdir "$w/result"
printf 'module example.org/array-result\ngo 1.26.0\n' >"$w/result/go.mod"
cat >"$w/result-prefix" <<'GO'
package main
import "fmt"
type S struct { B [2]byte }
func separate(s []byte) (S, []byte) {return S{B:[2]byte{9}},s}
GO
for kind in explicit forwarding shadow; do
  case "$kind" in
    explicit) body='s=a.B[:]; return S{B:[2]byte{9}},s' ;;
    forwarding) body='s=a.B[:]; return separate(s)' ;;
    shadow) body='s=a.B[:]; {a:=S{B:[2]byte{9}}; return a,s}' ;;
  esac
  cp "$w/result-prefix" "$w/result/main.go"
  printf 'func fail()(a S,s []byte){%s}\n' "$body" >>"$w/result/main.go"
  printf 'func main(){a,s:=fail();fmt.Println(a.B[0],s[0])}\n' >>"$w/result/main.go"
  (cd "$w/result";go build -buildvcs=false -o "$w/result-go" .)
  "$w/result-go" | grep -Fxq '9 9'
  if "$w/rusty" translate --source "$w/result" --out "$w/no-result-$kind" --postprocess none >"$w/diag" 2>&1; then exit 1; fi
  grep -Fq 'whole-record overwrite with addressable array fields is not lowered in an explicit named-result return' "$w/diag"
  test ! -e "$w/no-result-$kind"
done
cp "$w/result-prefix" "$w/result/main.go"
cat >>"$w/result/main.go" <<'GO'
func naked() (a S,s []byte) {
 a.B=[2]byte{8}
 s=a.B[:]
 return
}
func self() (a S,s []byte) {
 a.B=[2]byte{7}
 return (a),a.B[:]
}
func unnamed() (S,[]byte) {
 a:=S{B:[2]byte{6}}
 return a,a.B[:]
}
func closure() (a S) {
 f:=func() S {return S{B:[2]byte{5}}}
 other:=f()
 a.B=other.B
 return
}
func blank() (_ S,ok bool) {return S{},true}
func main() {
 a,s:=naked()
 a.B[0]=4; s[1]=5
 fmt.Println(a.B[0],s[0],a.B[1],s[1])
 b,t:=self()
 b.B[0]=3; t[1]=4
 fmt.Println(b.B[0],t[0],b.B[1],t[1])
 c,u:=unnamed()
 c.B[0]=2; u[1]=3
 fmt.Println(c.B[0],u[0],c.B[1],u[1])
 d:=closure()
 empty,ok:=blank()
 fmt.Println(d.B[0],empty.B[0],ok)
}
GO
(cd "$w/result";go build -buildvcs=false -o "$w/result-go" .)
"$w/result-go" >"$w/result-go.out"
printf '4 8 0 5\n3 7 0 4\n2 6 0 3\n5 0 true\n' | diff -u "$w/result-go.out" -
"$w/rusty" translate --source "$w/result" --out "$w/result-rust"
for mode in debug release; do
  flags=(); if [[ "$mode" == release ]]; then flags=(--release); fi
  cargo build --offline --locked "${flags[@]}" --manifest-path "$w/result-rust/Cargo.toml"
  env -i PATH=/usr/bin:/bin "$w/result-rust/target/$mode/go2rust-output" >"$w/result-rust-$mode.out"
  cmp "$w/result-go.out" "$w/result-rust-$mode.out"
done
echo 'PASS: refuse implicit named array-field overwrites; bare, self, unnamed, nested and blank results copy out correctly'

# A three-clause for initializer owns a different record on each Go 1.22+
# iteration. The old views must not observe either post or next body writes.
mkdir "$w/loop"
printf 'module example.org/array-loop\ngo 1.26.0\n' >"$w/loop/go.mod"
for kind in body continue-post; do
  case "$kind" in
    body) post=''; first='s.B[0]=1; prev=s.B[:]'; expected=1 ;;
    continue-post) post='s.B[0]=s.B[0]+1'; first='prev=s.B[:]'; expected=0 ;;
  esac
  cat >"$w/loop/main.go" <<GO
package main
import "fmt"
type S struct {B [2]int}
func main(){
 var prev []int
 for s:=(S{}); s.B[0]<2; $post {
  if prev==nil { $first; continue }
  s.B[0]=2; fmt.Println(prev[0]); return
 }
}
GO
  (cd "$w/loop"; go build -buildvcs=false -o "$w/loop-go" .)
  "$w/loop-go" | grep -Fxq "$expected"
  if "$w/rusty" translate --source "$w/loop" --out "$w/no-loop-$kind" --postprocess none >"$w/diag" 2>&1; then exit 1; fi
  grep -Fq 'array field view of a for-init binding needs per-iteration storage' "$w/diag"
  test ! -e "$w/no-loop-$kind"
done

# Each apparent sibling can be nested inside an index, bound, or value.
# Go's pinned compiler executes the call even though the sibling divides
# by zero. Evaluated len remains effectful even though folded len/cap do not.
mkdir "$w/operands"
printf 'module example.org/array-operands\ngo 1.26.0\n' >"$w/operands/go.mod"
cat >"$w/operands-prefix" <<'GO'
package main
import "fmt"
type S struct{ B [4]int }
func call() int {fmt.Println("CALLED");return 0}
func picked() []int {fmt.Println("PICKED");return []int{7}}
func f(v int) int {fmt.Println("ENTERED",v);return v+1}
GO
for kind in read slice indexed-store whole-store evaluated-len signed-shift; do
  case "$kind" in
    read) stmt='_ = s.B[1/d+call()]' ;;
    slice) stmt='_ = s.B[:1/d+call()]' ;;
    indexed-store) stmt='s.B[0] = 1/d+call()' ;;
    whole-store) stmt='s.B = [4]int{1/d+call()}' ;;
    evaluated-len) stmt='s.B[1/d+len(picked())] = call()' ;;
    signed-shift) stmt='s.B[0] = 1<<(d-1)+call()' ;;
  esac
  cp "$w/operands-prefix" "$w/operands/main.go"
  printf 'func main(){s:=S{}; d:=0; %s}\n' "$stmt" >>"$w/operands/main.go"
  (cd "$w/operands"; go build -buildvcs=false -o "$w/operands-go" .)
  if "$w/operands-go" >"$w/operands.out" 2>"$w/operands.err"; then exit 1; fi
  if [[ "$kind" == signed-shift ]]; then
    grep -Fxq 'CALLED' "$w/operands.out"
    grep -Fq 'negative shift amount' "$w/operands.err"
  else
    if [[ "$kind" == evaluated-len ]]; then grep -Fxq 'PICKED' "$w/operands.out"; else grep -Fxq 'CALLED' "$w/operands.out"; fi
    grep -Fq 'integer divide by zero' "$w/operands.err"
  fi
  if "$w/rusty" translate --source "$w/operands" --out "$w/no-operand-$kind" --postprocess none >"$w/diag" 2>&1; then exit 1; fi
  grep -Eq 'array field (store|read|slice) mixes calls with potentially trapping operands' "$w/diag"
  test ! -e "$w/no-operand-$kind"
done
cp "$w/operands-prefix" "$w/operands/main.go"
cat >>"$w/operands/main.go" <<'GO'
func main(){
 var p *S
 var earlier S
 var view []int
 for s:=(S{}); s.B[0]<2; s.B[0]=s.B[0]+1 {
  view=earlier.B[:]
  view[0]=view[0]+s.B[0]
  {s:=S{}; shadow:=s.B[:]; shadow[0]=5; view[1]=s.B[0]}
 }
 fmt.Println(view[0],view[1])
 q:=[]int{7}; i:=0
 earlier.B[0]=f(q[i])
 x:=3; u:=uint(2)
 earlier.B[1]=(x<<u)+call()
 earlier.B[2]=(x<<1)+call()
 earlier.B[3]=len(p.B)+cap(p.B)+call()
 fmt.Println(earlier.B[0],earlier.B[1],earlier.B[2],earlier.B[3])
 p.B[len(p.B)-1] = call()
}
GO
(cd "$w/operands"; go build -buildvcs=false -o "$w/operands-go" .)
if "$w/operands-go" >"$w/operands.out" 2>"$w/operands.err"; then exit 1; fi
grep -Fq 'invalid memory address or nil pointer dereference' "$w/operands.err"
printf '1 5\nENTERED 7\nCALLED\nCALLED\nCALLED\n8 12 6 8\nCALLED\n' | diff -u "$w/operands.out" -
"$w/rusty" translate --source "$w/operands" --out "$w/operands-rust"
for mode in debug release; do
  flags=(); if [[ "$mode" == release ]]; then flags=(--release); fi
  cargo build --offline --locked "${flags[@]}" --manifest-path "$w/operands-rust/Cargo.toml"
  if env -i PATH=/usr/bin:/bin "$w/operands-rust/target/$mode/go2rust-output" >"$w/operands-$mode.out" 2>"$w/operands-$mode.err"; then exit 1; fi
  grep -Fq 'nil Go pointer' "$w/operands-$mode.err"
  cmp "$w/operands.out" "$w/operands-$mode.out"
done
echo 'PASS: loop slot lifetime, nested array operands, folded len/cap, and required argument-before-call order'
