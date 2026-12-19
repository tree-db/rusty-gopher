#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/cmd/probe"
printf 'module example.org/pointer-fields\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/fields.go" <<'GO'
package fields
type Cell struct {Value int64}
func New() *Cell {return &Cell{Value:4}}
func Get(p *Cell) int64 {return p.Value}
func mark(trace []int64, v int64) {trace[0]=trace[0]*10+v}
func pick(trace []int64, v int64, p *Cell) *Cell {mark(trace,v);return p}
func pair(trace []int64)(int64,int64){mark(trace,3);return 57,81}
func Fault(trace []int64,p *Cell){pick(trace,1,p).Value,pick(trace,2,nil).Value=pair(trace)}
func result(trace []int64, tag,v int64)int64 {mark(trace,tag);return v}
func Split(trace []int64,a,b *Cell) {pick(trace,1,a).Value,pick(trace,2,b).Value=result(trace,3,57),result(trace,4,81)}
func Grouped(trace []int64,a,b *Cell) {a.Value,b.Value=result(trace,1,trace[0]),81}
func Alias(p *Cell) {q:=p;p.Value,q.Value=17,23}
func Swap(trace []int64,a,b *Cell){pick(trace,1,a).Value,pick(trace,2,b).Value=pair(trace)}
func Rebind(p,q *Cell)(int64,int64) {
 original:=p
 p,p.Value=q,41
 return original.Value,p.Value
}
func Blank(trace []int64, p *Cell){_,p.Value=pair(trace)}
GO
cat >"$w/go/fields_test.go" <<'GO'
package fields
import "testing"
func TestStages(t *testing.T) {
 trace:=[]int64{0};a,b:=New(),New(); Swap(trace,a,b)
 if trace[0]!=123 || Get(a)!=57 || Get(b)!=81 {t.Fatalf("destination and RHS order")}
 trace[0]=0
 Split(trace,a,b)
 if trace[0]!=1234 || Get(a)!=57 || Get(b)!=81 {t.Fatalf("separate calls must retain lexical order")}
 trace[0]=5
 Grouped(trace,a,b)
 if trace[0]!=51 || Get(a)!=5 || Get(b)!=81 {t.Fatalf("argument load must precede the call")}
 Alias(a)
 if Get(a)!=23 {t.Fatalf("store order for alias")}
 old,next:=Rebind(a,b)
 if old!=41 || next!=81 {t.Fatalf("destination used rebound pointer")}
 trace[0]=0
 Blank(trace,b)
 if trace[0]!=3 || Get(b)!=81 {t.Fatalf("blank tuple result")}
}
GO
cat >"$w/go/cmd/probe/main.go" <<'GO'
package main
import ("fmt";"example.org/pointer-fields")
func main() {
 trace:=[]int64{0}; p:=fields.New()
 defer func(){if recover()==nil{panic("expected nil field trap")};fmt.Println(trace[0],fields.Get(p))}()
 fields.Fault(trace,p)
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .; go run -buildvcs=false ./cmd/probe >"$w/go-proof")
grep -qx '123 57' "$w/go-proof"
"$w/rusty" translate --source "$w/go" --package . --out "$w/rust"
grp=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,pathlib,sys
x=json.loads(pathlib.Path(sys.argv[1]).read_text())['files'][0]['package']
print('p_'+hashlib.sha256(x.encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$grp/g" >"$w/rust/src/bin/probe.rs" <<'RS'
use go2rust_output::PORTPKG::{g_New,g_Get,g_Fault};
use go2rust_output::go_slice::Slice;
fn main(){
 let trace=Slice::literal(vec![0i64]);
 let p=g_New();
 let r=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||g_Fault(trace.clone(),p.clone())));
 assert!(r.is_err(),"expected nil field trap");
 println!("{} {}",trace.get(0),g_Get(p));
}
RS
for mode in debug release;do
 flags=();if [[ "$mode" == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --bin probe --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/probe" >"$w/rust-proof-$mode" 2>"$w/trap-$mode"
 diff -u "$w/go-proof" "$w/rust-proof-$mode"
 grep -q 'nil Go pointer' "$w/trap-$mode"
done
echo 'PASS: pointer-field targets evaluated once before RHS; earlier fields commit before a later nil trap; alias, rebind and blank tuple exact'

# An integer divide used as a parallel operand is not necessarily executed
# before its sibling call, even when it appears first in the source tuple.
mkdir "$w/order"
printf 'module example.org/parallel-pointer-order\ngo 1.26.0\n' >"$w/order/go.mod"
for mode in siblings nested call-args; do
 case "$mode" in
  siblings) rhs='1/d,mark(t)' ;;
  nested) rhs='1/d+mark(t),4' ;;
  call-args) rhs='combine(1/d,mark(t)),4' ;;
 esac
 cat >"$w/order/main.go" <<GO
package main
import "fmt"
type R struct{ X,Y int }
func mark(t []int) int { t[0]=t[0]+1; fmt.Println("CALLED",t[0]); return 7 }
func combine(x,y int)int{return x+y}
func main() { r:=&R{}; t:=[]int{0}; d:=0; r.X,r.Y=$rhs }
GO
 (cd "$w/order"; go build -buildvcs=false -o "$w/ordering-go" .)
 if "$w/ordering-go" >"$w/order.out" 2>"$w/order.err"; then exit 1; fi
 grep -Fxq 'CALLED 1' "$w/order.out"
 grep -Fq 'integer divide by zero' "$w/order.err"
 if "$w/rusty" translate --source "$w/order" --out "$w/reject-order" --postprocess none >"$w/order-reject" 2>&1; then exit 1; fi
 grep -Fq 'parallel pointer-field assignment mixes calls with potentially trapping operands' "$w/order-reject"
 test ! -e "$w/reject-order"
done
echo 'PASS: Go executes sibling calls across or within RHS values before divide traps; admitted call arguments still run before their parent call'
