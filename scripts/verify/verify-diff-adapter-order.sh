#!/usr/bin/env bash
# Compare actual Go observables before rejecting unsupported Rust evaluation
# order for the real string and captured fixture adapters used by Diff/Txtar.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
go_flag=-gcflags=all=-d=variablemakethreshold=0
(cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/cmd/check" "$w/go/testdata" "$w/empty"
printf 'module example.org/diff-adapter-order\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'data\n' >"$w/go/testdata/a.txt"

cat >"$w/go/support.go" <<'GO'
package probe
func mark(trace []byte) string {trace[0]=7;return "testdata/a.txt"}
func markInt(trace []byte) int {trace[0]=7;return 7}
func markBytes(trace []byte) []byte {trace[0]=7;return trace}
func count(n int,e error) int {return n}
func bytesLen(v []byte,e error) int {if e!=nil{return -1};return len(v)}
func namesLen(v []string,e error) int {if e!=nil{return -1};return len(v)}
func sum(a,b int) int {return a+b}
func required(s string) string {return s}
GO
cat >"$w/go/cmd/check/main.go" <<'GO'
package main
import ("fmt"; p "example.org/diff-adapter-order")
func main(){
 trace:=[]byte{0}
 stopped:=false
 func(){defer func(){stopped=recover()!=nil}(); p.Probe(0,trace)}()
 fmt.Println(stopped,trace[0])
}
GO
translate() {
 "$w/gopher" translate --source "$w/go" --package . --tests include --test-fixtures testdata \
   --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$1"
}
bad() {
 local kind=$1 imports=$2 result=$3 body=$4 diagnosis=$5
 cat >"$w/go/probe.go" <<GO
package probe
import $imports
func Probe(d int,trace []byte) $result { $body }
GO
 (cd "$w/go";go run -p 1 -buildvcs=false "$go_flag" ./cmd/check) >"$w/go.out"
 grep -Fxq 'true 7' "$w/go.out"
 if translate "denied-$kind" >"$w/diag" 2>&1;then
  echo "$kind accepted an unresolved Go effect/trap order" >&2;exit 1
 fi
 grep -Fq "$diagnosis" "$w/diag"
 test ! -e "$w/denied-$kind"
}
string_outer='string adapter in enclosing operands mixes calls with potentially trapping operands'
path_outer='path or fixture adapter in enclosing operands mixes calls with potentially trapping operands'
bad split 's "strings"' '(int,[]string)' 'return 10/d,s.SplitAfter(mark(trace),",")' "$string_outer"
bad split_binary 's "strings"' int 'return 1/d+len(s.SplitAfter(mark(trace),"a"))' "$string_outer"
bad trim 's "strings"' '(int,string)' 'return 10/d,s.TrimSpace(mark(trace))' "$string_outer"
bad base 'p "path/filepath"' '(int,string)' 'return 10/d,p.Base(mark(trace))' "$path_outer"
bad read 'f "os"' '(int,int)' 'return 10/d,bytesLen(f.ReadFile(mark(trace)))' "$path_outer"
bad glob 'p "path/filepath"' '(int,int)' 'return 10/d,sum(namesLen(p.Glob("testdata/*.txt")),markInt(trace))' "$path_outer"

buffer_outer='owned buffer adapter in enclosing operands mixes calls with potentially trapping operands'
bad write 'b "bytes"' '(int,int)' 'var buf b.Buffer;return 10/d,count(buf.Write(markBytes(trace)))' "$buffer_outer"
bad write_string 'b "bytes"' '(int,int)' 'var buf b.Buffer;return 10/d,count(buf.WriteString(mark(trace)))' "$buffer_outer"
bad fprintf '(b "bytes"; f "fmt")' '(int,int)' 'var buf b.Buffer;return 10/d,count(f.Fprintf(&buf,"%s",mark(trace)))' "$buffer_outer"

string_direct='string adapter arguments mix calls with potentially trapping operands'
path_direct='path or fixture adapter arguments mix calls with potentially trapping operands'
bad trim_arg 's "strings"' string 'a:=[1]string{"x"}; return s.TrimSpace(a[d+2]+mark(trace))' "$string_direct"
bad base_arg 'p "path/filepath"' string 'a:=[1]string{"x"}; return p.Base(a[d+2]+mark(trace))' "$path_direct"
bad read_arg 'f "os"' '([]byte,error)' 'a:=[1]string{"x"}; return f.ReadFile(a[d+2]+mark(trace))' "$path_direct"

cat >"$w/go/probe.go" <<'GO'
package probe
import (f "os"; p "path/filepath"; s "strings")
func join(a,b string) string {return a+":"+b}
func Ordered(i int,trace []byte) string {
 a:=[1]string{"x/first"}
 return join(p.Base(required(a[i])),s.TrimSpace(mark(trace)))
}
func Staged(d int,trace []byte) string{
 n:=10/d
 b:=p.Base(mark(trace))
 if n==5{return b}
 return ""
}
func Cold(d int,trace []byte) string{
 if false && 10/d==len(s.SplitAfter(mark(trace),",")){return ""}
 return "cold"
}
func Paths(ignored int,trace []byte) string {
 name:=p.Base(mark(trace))
 files,err:=p.Glob("testdata/*.txt")
 if err!=nil{return "glob failed"}
 data,err:=f.ReadFile(files[0])
 if err!=nil{return "read failed"}
 return name+":"+s.TrimSpace(string(data))
}
GO
cat >"$w/go/cmd/check/main.go" <<'GO'
package main
import ("fmt"; p "example.org/diff-adapter-order")
func check(name string,x int,run func(int,[]byte) string){
 trace:=[]byte{0}
 stopped:=false
 var result string
 func(){defer func(){stopped=recover()!=nil}(); result=run(x,trace)}()
 fmt.Println(name,result,stopped,trace[0])
}
func main(){
 check("ordered-valid",0,p.Ordered)
 check("ordered-trap",4,p.Ordered)
 check("staged-valid",2,p.Staged)
 check("staged-trap",0,p.Staged)
 check("static-cold",0,p.Cold)
 check("captured-paths",0,p.Paths)
}
GO
(cd "$w/go";go run -p 1 -buildvcs=false "$go_flag" ./cmd/check) >"$w/go-positive"
printf 'ordered-valid first:testdata/a.txt false 7\nordered-trap  true 0\nstaged-valid a.txt false 7\nstaged-trap  true 0\nstatic-cold cold false 0\ncaptured-paths a.txt:data false 7\n' >"$w/want"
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
use go2rust_output::{go_slice::Slice, go_string::Str, PORTPKG as p};
fn check(name:&str,x:i64,run:impl FnOnce(i64,Slice<u8>)->Str){
 let trace=Slice::literal(vec![0]);
 let result=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||run(x,trace.clone())));
 let text=result.as_ref().map(|s|String::from_utf8_lossy(s.bytes())).unwrap_or_default();
 println!("{name} {text} {} {}",result.is_err(),trace.get(0));
}
fn main(){
 check("ordered-valid",0,p::g_Ordered);
 check("ordered-trap",4,p::g_Ordered);
 check("staged-valid",2,p::g_Staged);
 check("staged-trap",0,p::g_Staged);
 check("static-cold",0,p::g_Cold);
 check("captured-paths",0,p::g_Paths);
}
RS
rm -rf "$w/go"
for mode in debug release;do
 flags=();[[ $mode != release ]] || flags+=(--release)
 RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --target-dir "$w/target" --bin order
 (cd "$w/empty";env -i PATH="$w/empty" "$w/target/$mode/order") >"$w/$mode.out" 2>"$w/$mode.err"
 cmp "$w/go-positive" "$w/$mode.out"
done
printf '%s\n' 'PASS: nine enclosing and three nested adapter-order cases reproduce Go effects and refuse atomically; six ordered, staged, cold and captured-fixture controls match in Go-free Rust debug/release'
