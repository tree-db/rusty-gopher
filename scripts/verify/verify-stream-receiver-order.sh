#!/usr/bin/env bash
# Compare receiver and nested stream operand order against pinned Go.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
unset CARGO_BUILD_TARGET
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/pass" "$w/go/cmd/oracle"
printf 'module example.org/stream-order\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/pass/input.go" <<'GO'
package pass
import("io";"bytes")
type Wrap struct { W io.Writer }
func buffer(b byte)[]byte{return []byte{b+1}}
func side(s []int)[]byte{s[0]++;return []byte{2}}
func Field(p *Wrap,b []byte){p.W.Write(b)}
func Nested(w io.Writer,s []byte,i int){w.Write(buffer(s[i]))}
func mark(t []int) int {t[0]++;return t[0]}
func Staged(w io.Writer,t []int,d int){m:=mark(t);w.Write(buffer(byte(1/d+m)))}
func Standard(s []byte,i int)[]byte{r:=bytes.NewReader(buffer(s[i]));d:=make([]byte,1);r.Read(d);return d}
func NilWriter(w io.Writer,t []int){w.Write(side(t))}
func NilReader(r io.Reader,t []int){r.Read(side(t))}
func NilReaderAt(r io.ReaderAt,t []int){r.ReadAt(side(t),0)}
func NilCloser(w io.WriteCloser,t []int){w.Write(side(t))}
func NilBuffer(w *bytes.Buffer,t []int){w.Write(side(t))}
GO
# Separate Go-valid negatives: neither earlier diagnostic nor unrelated
# unsupported field types can mask the admitted method-order combinations.
for spec in write:Writer:Write read:Reader:Read closer:WriteCloser:Write effect:Writer:Write;do
 IFS=: read -r kind typ method <<<"$spec"
 mkdir "$w/go/$kind"
 expr='return s[i:]'
 if [[ "$kind" == effect ]];then expr='s[0]=8;return s';fi
 cat >"$w/go/$kind/input.go" <<GO
package $kind
import "io"
type Wrap struct{ W io.$typ }
func get(s []byte,i int)[]byte{$expr}
func Run(p *Wrap,s []byte,i int){p.W.$method(get(s,i))}
GO
done
# The same nested call/trap shape through the interface dispatcher, an
# exact concrete std method, and a package adapter.
for kind in nestedwrite nestedbuffer nestednew;do
 case "$kind" in
  nestedwrite) param='w io.Writer,'; imp='"io"'; call='w.Write(buf(1/d+mark(t)))' ;;
  nestedbuffer) param='w *bytes.Buffer,'; imp='"bytes"'; call='w.Write(buf(1/d+mark(t)))' ;;
  nestednew) param=''; imp='"bytes"'; call='_=bytes.NewReader(buf(1/d+mark(t)))' ;;
 esac
 mkdir "$w/go/$kind"
 cat >"$w/go/$kind/input.go" <<GO
package $kind
import $imp
func mark(t []int)int {t[0]++;return t[0]}
func buf(v int)[]byte {return nil}
func Run(${param}t []int,d int) {$call}
GO
done
cat >"$w/go/cmd/oracle/main.go" <<'GO'
package main
import("bytes";"fmt";"strings"
 "example.org/stream-order/pass";"example.org/stream-order/write";"example.org/stream-order/read";
 "example.org/stream-order/closer";"example.org/stream-order/effect";
 "example.org/stream-order/nestedwrite";"example.org/stream-order/nestedbuffer";"example.org/stream-order/nestednew")
func observed(f func()) (s string) {
 defer func(){if v:=recover();v!=nil{s=fmt.Sprint(v)}}(); f(); return
}
func nilMethod(name string,f func([]int)){
 t:=[]int{0}; p:=observed(func(){f(t)})
 if !strings.Contains(p,"invalid memory address or nil pointer"){panic(p)}
 fmt.Printf("%s=%d,panic\n",name,t[0])
}
func main(){
 b:=&bytes.Buffer{}
 pass.Field(&pass.Wrap{W:b},[]byte{'a'});fmt.Println("field="+b.String())
 pass.Nested(b,[]byte{'b'},0);fmt.Println("nested="+b.String())
 trace:=[]int{0}
 pass.Staged(b,trace,1);fmt.Printf("staged=%d,%d\n",trace[0],b.Bytes()[2])
 fmt.Printf("standard=%s\n",pass.Standard([]byte{'d'},0))
 nilMethod("writer",func(t []int){pass.NilWriter(nil,t)})
 nilMethod("reader",func(t []int){pass.NilReader(nil,t)})
 nilMethod("readerat",func(t []int){pass.NilReaderAt(nil,t)})
 nilMethod("closer",func(t []int){pass.NilCloser(nil,t)})
 nilMethod("buffer",func(t []int){pass.NilBuffer(nil,t)})
 for _,s:=range []string{
  observed(func(){write.Run(nil,nil,1)}),
  observed(func(){read.Run(nil,nil,1)}),
  observed(func(){closer.Run(nil,nil,1)}),
 }{
  if !strings.Contains(s,"slice bounds out of range"){panic(s)}
 }
 for _,f:=range []func([]int){
  func(t []int){nestedwrite.Run(b,t,0)},
  func(t []int){nestedbuffer.Run(b,t,0)},
  func(t []int){nestednew.Run(t,0)},
 }{
  t:=[]int{0}
  if !strings.Contains(observed(func(){f(t)}),"integer divide by zero")||t[0]!=1{
   panic("nested argument trapped before mark")
  }
 }
 bts:=[]byte{1}
 if !strings.Contains(observed(func(){effect.Run(nil,bts,1)}),"invalid memory address or nil pointer")||bts[0]!=8{
  panic("receiver trapped before argument mutation")
 }
}
GO
(cd "$w/go";go test ./...;go run ./cmd/oracle >"$w/go.out")
"$w/gopher" translate --source "$w/go" --package ./pass --tests omit --out "$w/rust"
pkg=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
p=json.load(open(sys.argv[1]))["files"][0]["package"]
print("p_"+hashlib.sha256(p.encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PACKAGE as d/$pkg as d/" >"$w/rust/src/bin/control.rs" <<'RS'
use go2rust_output::{go_io::{BytesBuffer,Reader,ReaderAt,WriteCloser,Writer},go_ptr::Ptr,go_slice::Slice,PACKAGE as d};
fn nil_method(name:&str,call:impl FnOnce(Slice<i64>)){
 let trace=Slice::literal(vec![0]);
 assert!(std::panic::catch_unwind(std::panic::AssertUnwindSafe(||call(trace.clone()))).is_err());
 println!("{name}={},panic",trace.get(0));
}
fn main(){
 let b=BytesBuffer::new();
 d::g_Field(Ptr::new(d::g_Wrap{g_W:b.as_writer()}),Slice::literal(vec![b'a']));
 println!("field={}",b.string());
 d::g_Nested(b.as_writer(),Slice::literal(vec![b'b']),0);
 println!("nested={}",b.string());
 let trace=Slice::literal(vec![0]);
 d::g_Staged(b.as_writer(),trace.clone(),1);
 println!("staged={},{}",trace.get(0),b.string().bytes()[2]);
 let bytes=d::g_Standard(Slice::literal(vec![b'd']),0);
 println!("standard={}",char::from(bytes.get(0)));
 nil_method("writer",|t|d::g_NilWriter(Writer::default(),t));
 nil_method("reader",|t|d::g_NilReader(Reader::default(),t));
 nil_method("readerat",|t|d::g_NilReaderAt(ReaderAt::default(),t));
 nil_method("closer",|t|d::g_NilCloser(WriteCloser::default(),t));
 nil_method("buffer",|t|d::g_NilBuffer(BytesBuffer::default(),t));
}
RS
mkdir "$w/empty"
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]];then flags=(--release);fi
 cargo build --offline --locked --target-dir "$w/bin" --manifest-path "$w/rust/Cargo.toml" "${flags[@]}" --bin control
 (cd "$w/empty";env -i PATH="$w/empty" "$w/bin/$mode/control") >"$w/out-$mode" 2>"$w/panics-$mode"
 cmp "$w/go.out" "$w/out-$mode"
done
for kind in write read closer effect;do
 if "$w/gopher" translate --source "$w/go" --package "./$kind" --tests omit --out "$w/reject-$kind" >"$w/diag" 2>&1;then
  echo "misordered $kind admitted" >&2;exit 1
 fi
 if [[ "$kind" == effect ]];then
  grep -Eq 'separate a (map, pointer or slice read|potentially trapping stream receiver)' "$w/diag"
 else
  grep -Fq 'separate a potentially trapping stream receiver from argument calls' "$w/diag"
 fi
 test ! -e "$w/reject-$kind"
done
for kind in nestedwrite nestedbuffer nestednew;do
 if "$w/gopher" translate --source "$w/go" --package "./$kind" --tests omit --postprocess none --out "$w/reject-$kind" >"$w/diag" 2>&1;then
  echo "nested operand ordering admitted: $kind" >&2;exit 1
 fi
 grep -Fq 'stream arguments mix calls with potentially trapping operands' "$w/diag"
 test ! -e "$w/reject-$kind"
done
printf 'PASS: safe nested calls and explicit staging, 5 nil-dispatch traces per profile, 4 receiver and 3 nested Go-confirmed ordering refusals\n'
