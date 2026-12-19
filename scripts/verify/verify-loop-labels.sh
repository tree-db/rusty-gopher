#!/usr/bin/env bash
# Tiny independent stock-Go fixtures, not a claim that uniseg is fully ported.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
old=${1:-}; if [[ -n $old ]];then old=$(realpath "$old");fi
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -p 1 -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/cmd/probe" "$w/plain" "$w/empty"
printf 'module example.org/looplabels\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$w/go/go.mod" "$w/plain/go.mod"
cat >"$w/go/loops.go" <<'GO'
package loops

type Cursor struct{ Calls,Limit int }
func (c *Cursor) Next() bool{
 c.Calls++
 n:=c.Calls
 return n<=c.Limit
}
func Cycle(input []rune,mode int) (int,int,int,int) {
 c:=&Cursor{Limit:4}
 index:=99
 trace,complete:=0,0
 GraphemeLoop:
 for index=0;c.Next();index++{
  for _,r:=range input{
   if index==1 && r==20 {continue GraphemeLoop}
   if mode==1 && index==2 && r==20 {break GraphemeLoop}
   if r==30 {break}
   trace+=int(r)+index
  }
  complete++
 }
 calls:=c.Calls
 return index,calls,trace,complete
}
func TextRows(s string) (int,int,int) {
 index,score,complete:=0,0,0
 Outer:
 for index=0;index<3;index++{
  Text:
  for off,r:=range s{
   switch r{
   case 'n':continue Text
   case 'c':continue Outer
   case 'b':break Text
   case 'x':break Outer
   case 's':break
   }
   score+=off+int(r)+index
  }
  complete++
 }
 return index,score,complete
}
func SliceRows(s []int) (int,int,int){
 count,score:=0,0
 Rows:
 for i,v:=range s {
  count++
  if i==0 {s=nil}
  for j:=0;j<3;j++{
   if v==1 {continue Rows}
   if v==3 {break Rows}
   break
  }
  score+=v
 }
 return count,score,len(s)
}
func FunctionBoundary() int{
 score:=0
 Again:
 for k:=0;k<3;k++ {
  inner:=func(n int) int {
   subtotal:=0
   Again:
   for j:=0;j<n;j++{
    for _,v:=range []int{0,1}{
     if v==1{continue Again}
     subtotal+=j
    }
   }
   return subtotal
  }
  score+=inner(k+2)
  if k==1 {break Again}
 }
 return score
}
func Forever(n int) int {
 steps:=0
 Whole:
 for {
  for _,x:=range []int{1}{
   if n<=0 {break Whole}
   steps+=x
   n--
   continue Whole
  }
 }
 return steps
}
GO
cat >"$w/plain/plain.go" <<'GO'
package loops
func Plain(n int) int{
 score:=0
 for j:=0;j<n;j++{
  if j==3{continue}
  if j==6{break}
  score+=j
 }
 return score
}
GO
cp "$w/plain/plain.go" "$w/go/plain.go"
cat >"$w/go/loops_test.go" <<'GO'
package loops
import "testing"
func TestLabels(t *testing.T){
 i,n,trace,complete:=Cycle([]rune{10,20,30,40},1)
 if i!=2 || n!=3 || trace!=53 || complete!=1 {t.Fatal("outer break must skip its post and condition")}
 i,n,trace,complete=Cycle([]rune{10,20,30,40},0)
 if i!=4 || n!=5 || trace!=111 || complete!=3 {t.Fatal("outer continue must execute its own post before condition")}
 a,b,c:=SliceRows([]int{1,2,3,4})
 if a!=3 || b!=2 || c!=0 {t.Fatal("labeled range must use its snapshotted header")}
 if FunctionBoundary()!=4 || Forever(7)!=7 || Plain(10)!=12 {t.Fatal("function boundary or plain loop changed")}
}
GO
cat >"$w/go/cmd/probe/main.go" <<'GO'
package main
import("fmt";p "example.org/looplabels")
func main(){
 for _,m:=range []int{0,1,2}{
  input:=[]rune{10,20,30,40}
  if m==2{input=nil}
  i,n,s,k:=p.Cycle(input,m)
  fmt.Println("for",m,i,n,s,k)
 }
 for _,text:=range []string{"","cn","nλsb","nx","\xffa"} {
  i,s,k:=p.TextRows(text)
  fmt.Println("text",i,s,k)
 }
 for _,s:=range [][]int{nil,{}, {1,2,3,4},{2,4,6}}{
  n,total,left:=p.SliceRows(s)
  fmt.Println("slice",n,total,left)
 }
 fmt.Println("boundary",p.FunctionBoundary(),"forever",p.Forever(0),p.Forever(7),"plain",p.Plain(10))
}
GO
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go";go test "${flags[@]}" -count=1 .;go run "${flags[@]}" ./cmd/probe >"$w/want")
test "$(wc -l <"$w/want")" -eq 13
runner() {
 "$1" translate --source "$w/$2" --package . --tests "$3" --postprocess none --out "$w/$4"
}
if [[ -n $old ]];then
 if runner "$old" go include old-denied >"$w/old.log" 2>&1;then exit 1;fi
 grep -Fq 'statement *ast.LabeledStmt' "$w/old.log"
 test ! -e "$w/old-denied"
 runner "$old" plain omit old-plain
 runner "$w/gopher" plain omit new-plain
 diff -rq "$w/old-plain" "$w/new-plain"
fi
runner "$w/gopher" go include rust
runner "$w/gopher" go include repeat
diff -rq "$w/rust" "$w/repeat"
symbol=$(python3 - "$w/go" "$w/rust" <<'PY'
import hashlib,json,sys
from pathlib import Path
go,rs=map(Path,sys.argv[1:])
m=json.loads((rs/'go2rust-manifest.json').read_text())
assert {x['go']: x['role'] for x in m['files']}=={'loops.go':'production','plain.go':'production','loops_test.go':'test'},m
for row in m['files']:
    assert hashlib.sha256((go/row['go']).read_bytes()).hexdigest()==row['sha256']
    assert (rs/row['rust']).is_file()
    assert Path(row['rust']).name==Path(row['go']).with_suffix('.rs').name
print('p_'+hashlib.sha256(m['files'][0]['package'].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$symbol/g" >"$w/rust/src/bin/probe.rs" <<'RS'
use go2rust_output::{go_slice::Slice, go_string::Str, PORTPKG as p};
fn main(){
  for m in 0..3{
    let a=if m==2{Slice::default()}else{Slice::literal(vec![10,20,30,40])};
    let(i,n,s,k)=p::g_Cycle(a,m);
    println!("for {m} {i} {n} {s} {k}");
  }
  for s in [b"".as_slice(), b"cn", "nλsb".as_bytes(), b"nx", b"\xffa"]{
    let(i,s,k)=p::g_TextRows(Str::new(s));
    println!("text {i} {s} {k}");
  }
  for s in [Slice::default(), Slice::literal(vec![]),Slice::literal(vec![1,2,3,4]),Slice::literal(vec![2,4,6])]{
    let(n,t,l)=p::g_SliceRows(s);
    println!("slice {n} {t} {l}");
  }
  println!("boundary {} forever {} {} plain {}",p::g_FunctionBoundary(),p::g_Forever(0),p::g_Forever(7),p::g_Plain(10));
}
RS
reject(){
 mkdir "$w/$1";cp "$w/go/go.mod" "$w/$1/go.mod"
 printf 'package loops\n%s\n' "$2" >"$w/$1/cap.go"
 (cd "$w/$1";go test "${flags[@]}" -count=1 .) >"$w/go-$1.log"
 if runner "$w/gopher" "$1" omit "denied-$1" >"$w/$1.log" 2>&1;then exit 1;fi
 grep -Fq "$3" "$w/$1.log"
 test ! -e "$w/denied-$1"
}
reject goto 'func bad(n int) { if n==0 {goto Again}; Again: for n>0 {n--} }' 'unsupported branch goto'
reject labeled-switch 'func bad(n int) { End: switch n {case 1:break End} }' 'only labels directly on for or range loops are lowered'
reject labeled-block 'func bad(n int) { Here: { if n>0 {n--;goto Here} } }' 'only labels directly on for or range loops are lowered'
rm -rf "$w/go"
for mode in debug release;do
 opts=(); [[ $mode != release ]] || opts+=(--release)
 RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet "${opts[@]}" --lib --manifest-path "$w/rust/Cargo.toml" >"$w/test-$mode"
 grep -Fq '1 passed; 0 failed' "$w/test-$mode"
 RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${opts[@]}" --bin probe --manifest-path "$w/rust/Cargo.toml"
 (cd "$w/empty"; timeout 30s env -i PATH="$w/empty" "$w/rust/target/$mode/probe") >"$w/$mode"
 cmp "$w/want" "$w/$mode"
done
echo 'PASS: nested named break/continue, post/condition, nil and snapshotted range, raw rune indices, closure label identity and ordinary loop all match pinned Go in native Rust debug/release; 1 unchanged fixture test + 13 oracle rows/profile, source manifest, three atomic refusals'
