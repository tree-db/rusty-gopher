#!/usr/bin/env bash
# The real Go call can mutate a sibling operand before a later bounds/divide
# trap. Until this schedule is lowered, don't publish a differently ordered crate.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
profile=go1.26.3-linux-amd64-v1-heap
go_flag=-gcflags=all=-d=variablemakethreshold=0
(cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/cmd/check" "$w/empty"
printf 'module example.org/byte-adapter-order\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/support.go" <<'GO'
package probe
func mark(trace []byte) []byte { trace[0]=7; return trace }
func order(v byte) []byte { return []byte{v} }
GO
cat >"$w/go/cmd/check/main.go" <<'GO'
package main
import ("fmt"; p "example.org/byte-adapter-order")
func main(){
 trace:=[]byte{0}
 stopped:=false
 func() {
  defer func(){stopped=recover()!=nil}()
  p.Probe(0,trace)
 }()
 fmt.Println(stopped,trace[0])
}
GO
translate() {
 "$w/gopher" translate --source "$w/go" --package . --tests omit     --postprocess none --append-profile "$profile" --out "$w/$1"
}
bad() {
 local name=$1 result=$2 body=$3 diagnosis=$4
 cat >"$w/go/probe.go" <<GO
package probe
import b "bytes"
func Probe(d int, trace []byte) $result { $body }
GO
 (cd "$w/go";go run -p 1 -buildvcs=false "$go_flag" ./cmd/check) >"$w/go.out"
 grep -Fxq 'true 7' "$w/go.out"
 if translate "denied-$name" >"$w/diag" 2>&1;then
  echo "accepted unresolved Go operand order: $name" >&2;exit 1
 fi
 grep -Fq "$diagnosis" "$w/diag"
 test ! -e "$w/denied-$name"
}
direct='byte adapter arguments mix calls with potentially trapping operands'
outer='byte adapter in enclosing operands mixes calls with potentially trapping operands'
bad index '' '_=b.Index([]byte{byte(10/d)}, mark(trace))' "$direct"
bad suffix '' '_=b.HasSuffix([]byte{byte(10/d)}, mark(trace))' "$direct"
bad trim '' '_=b.TrimSuffix([]byte{byte(10/d)}, mark(trace))' "$direct"
bad replace '' '_=b.ReplaceAll([]byte{byte(10/d)}, mark(trace), []byte{8})' "$direct"
bad array '' 'a:=[1]byte{65}; _=b.Index([]byte{a[d+4]}, mark(trace))' "$direct"
bad enclosing '(int,int)' 'return 10/d, b.Index([]byte{7},mark(trace))' "$outer"

cat >"$w/go/probe.go" <<'GO'
package probe
import b "bytes"
func Ordered(i int,trace []byte) int {
 a:=[1]byte{65}
 return b.Index(order(a[i]),mark(trace))
}
func Staged(d int,trace []byte) (int,int){
 numerator:=10/d
 hit:=b.Index([]byte{7},mark(trace))
 return numerator,hit
}
func Cold(d int,trace []byte) int{
 if false && 10/d==b.Index([]byte{7},mark(trace)){return 0}
 return 97
}
GO
cat >"$w/go/cmd/check/main.go" <<'GO'
package main
import ("fmt"; p "example.org/byte-adapter-order")
func check(name string,x int,run func(int,[]byte) int){
 trace:=[]byte{0}
 stopped:=false
 result:=0
 func(){
  defer func(){stopped=recover()!=nil}()
  result=run(x,trace)
 }()
 fmt.Println(name,result,stopped,trace[0])
}
func main(){
 check("ordered-valid",0,p.Ordered)
 check("ordered-trap",4,p.Ordered)
 staged:=func(d int,trace []byte) int {n,i:=p.Staged(d,trace);return n+i}
 check("staged-valid",2,staged)
 check("staged-trap",0,staged)
 check("static-cold",0,p.Cold)
}
GO
(cd "$w/go";go run -p 1 -buildvcs=false "$go_flag" ./cmd/check) >"$w/go-positive"
printf 'ordered-valid -1 false 7\nordered-trap 0 true 0\nstaged-valid 5 false 7\nstaged-trap 0 true 0\nstatic-cold 97 false 0\n' >"$w/want"
cmp "$w/want" "$w/go-positive"
translate rust
pkg=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))
print("p_"+hashlib.sha256(m["files"][0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$pkg/g" >"$w/rust/src/bin/order.rs" <<'RS'
use go2rust_output::{go_slice::Slice, PORTPKG as p};
fn check(name:&str,x:i64,run:impl FnOnce(i64,Slice<u8>)->i64){
 let trace=Slice::literal(vec![0]);
 let result=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||run(x,trace.clone())));
 println!("{name} {} {} {}",result.as_ref().copied().unwrap_or(0),result.is_err(),trace.get(0));
}
fn staged(d:i64,trace:Slice<u8>)->i64{let(n,i)=p::g_Staged(d,trace);n+i}
fn main(){
 check("ordered-valid",0,p::g_Ordered);
 check("ordered-trap",4,p::g_Ordered);
 check("staged-valid",2,staged);
 check("staged-trap",0,staged);
 check("static-cold",0,p::g_Cold);
}
RS
rm -rf "$w/go"
for mode in debug release;do
 flags=();[[ $mode != release ]] || flags+=(--release)
 RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --target-dir "$w/target" --bin order
 (cd "$w/empty";env -i PATH="$w/empty" "$w/target/$mode/order") >"$w/$mode.out" 2>"$w/$mode.err"
 cmp "$w/go-positive" "$w/$mode.out"
done
echo 'PASS: four byte adapters, array bounds and enclosing tuple order reject atomically; staged, lexically ordered and cold controls match in both Rust profiles'
