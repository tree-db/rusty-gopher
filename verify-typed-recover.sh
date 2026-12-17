#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/cmd/oracle"
printf 'module example.org/rg/recover\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/parser.go" <<'GO'
package parser

import (
 "errors"
 "io"
)
type Syntax string
func (e Syntax) Error() string { return string(e) }
type Foreign string
func (e Foreign) Error() string { return string(e) }

func descend(depth int, payload string) {
 if depth==0 {panic(Syntax(payload))}
 descend(depth-1,payload)
}
func evalFails(depth int) error {
 descend(depth,"return\x00value")
 return nil
}
func Parse(mode, depth int, reader io.Reader) (out []int, err error) {
 defer func(){
  e:=recover()
  switch e:=e.(type) {
  case nil:return
  case Syntax:err=e
  default:panic(e)
  }
 }()
 out=[]int{depth,mode}
 if mode==0{return []int{762,depth},nil}
 if mode==1{descend(depth,"partial\xff")}
 if mode==2{return []int{999},evalFails(depth)}
 if mode==3{panic(Foreign("partial\xff"))}
 if mode==4{_,_=reader.Read(nil)}
 if mode==5{
  err=errors.New("prior")
  out[0]=42
  descend(depth,"prior replaced")
 }
 if mode==6{err=errors.New("preserved on no panic")}
 return
}
func Single(depth int) (err error) {
 defer func(){
  e:=recover()
  switch e:=e.(type) {
  case nil:return
  case Syntax:err=e
  default:panic(e)
  }
 }()
 if depth>0{descend(depth,"single")}
 return nil
}
func AssertSyntax(e error) (string,bool) {
 x,ok:=e.(Syntax)
 return string(x),ok
}
GO
cat >"$w/go/parser_test.go" <<'GO'
package parser
import "testing"
func TestRecovery(t *testing.T){
 out,e:=Parse(0,2,nil)
 if len(out)!=2||out[0]!=762||out[1]!=2||e!=nil{t.Fatal("normal explicit return")}
 out,e=Parse(1,5,nil)
 s,ok:=AssertSyntax(e)
 if len(out)!=2||out[0]!=5||out[1]!=1||!ok||s!="partial\xff"{t.Fatal("typed payload or partial output lost")}
 out,e=Parse(2,5,nil)
 s,ok=AssertSyntax(e)
 if len(out)!=2||out[0]!=5||out[1]!=2||!ok||s!="return\x00value"{t.Fatal("named results committed before all RHS evaluated")}
 out,e=Parse(5,9,nil)
 s,ok=AssertSyntax(e)
 if len(out)!=2||out[0]!=42||!ok||s!="prior replaced"{t.Fatal("recovery did not overwrite existing named error")}
 out,e=Parse(6,5,nil)
 if len(out)!=2||out[0]!=5||e==nil||e.Error()!="preserved on no panic"{t.Fatal("naked return without panic")}
 e=Single(3)
 s,ok=AssertSyntax(e)
 if !ok||s!="single"||Single(0)!=nil{t.Fatal("single named output")}
 a,b,c:=error(Syntax("equal")),error(Syntax("equal")),error(Foreign("equal"))
 if a!=b||a==c||a==errorsText(){t.Fatal("typed string error identity collapsed")}
 missing,ok:=AssertSyntax(c)
 if ok||missing!=""{t.Fatal("wrong dynamic type must return zero plus false")}
}
func errorsText() error {return Syntax("different")}
GO
cat >"$w/go/cmd/oracle/main.go" <<'GO'
package main

import(
 "fmt"
 "io"

 p "example.org/rg/recover"
)
type rendezvous struct{v *int}
func (r rendezvous) Read([]byte)(int,error){panic(r.v)}
func ordinary(mode,depth int){
 a,e:=p.Parse(mode,depth,nil)
 text:=""
 if e!=nil{text=e.Error()}
 s,ok:=p.AssertSyntax(e)
 fmt.Printf("%d %d %v %t %x %t %x\n",mode,depth,a,e!=nil,text,ok,s)
}
func foreign(depth int){
 defer func(){
  v,ok:=recover().(p.Foreign)
  if !ok||string(v)!="partial\xff"{panic("wrong foreign payload")}
  fmt.Printf("foreign %d %x\n",depth,string(v))
 }()
 p.Parse(3,depth,nil)
}
func unmatched(){
 v:=new(int)
 defer func(){
  if recover()!=v{panic("pointer identity changed")}
  fmt.Println("foreign identity true")
 }()
 var r io.Reader=rendezvous{v}
 p.Parse(4,3,r)
}
func main(){
 for _,depth:=range []int{0,1,3,9,31,128}{
  for _,mode:=range []int{0,1,2,5,6}{ordinary(mode,depth)}
  foreign(depth)
 }
 unmatched()
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .;go run -buildvcs=false ./cmd/oracle >"$w/go.out")
for o in rust repeat; do "$w/gopher" translate --source "$w/go" --package . --out "$w/$o";done
diff -ru "$w/rust" "$w/repeat"
sym=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
x=json.load(open(sys.argv[1]))["files"]
print("p_"+hashlib.sha256(x[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$sym/g" >"$w/rust/src/bin/recovery_oracle.rs" <<'RS'
use go2rust_output::{go_io::Reader,go_typed_panic::NamedStringPanic,PORTPKG as p};
use std::cell::RefCell;
use std::fmt::Write;
fn hex(v:&[u8])->String{let mut s=String::new();for b in v{write!(&mut s,"{b:02x}").unwrap();}s}
fn ordinary(mode:i64,depth:i64){
 let(a,e)=p::g_Parse(mode,depth,Reader::default());
 let text=e.as_ref().map(|value|hex(value.text().bytes())).unwrap_or_default();
 let (s,ok)=p::g_AssertSyntax(e.clone());
 let mut n=String::from("[");
 for (i,v) in a.to_vec().into_iter().enumerate(){if i>0{n.push(' ');}write!(&mut n,"{v}").unwrap();}
 n.push(']');
 println!("{mode} {depth} {n} {} {text} {ok} {}",e.is_some(),hex(s.bytes()));
}
fn foreign(depth:i64){
 let caught=std::panic::catch_unwind(||{
  p::g_Parse(3,depth,Reader::default());
 }).unwrap_err().downcast::<NamedStringPanic>().unwrap();
 assert_eq!(caught.name,"example.org/rg/recover.Foreign");
 assert_eq!(&caught.bytes,b"partial\xff");
 println!("foreign {depth} {}",hex(&caught.bytes));
}
fn unmatched(){
 struct Marker(u64);
 let marker=Box::new(Marker(123));
 let address=std::ptr::from_ref::<Marker>(&marker);
 let token=RefCell::new(Some(marker));
 let reader=Reader::from_fn(move |_|std::panic::resume_unwind(token.borrow_mut().take().unwrap()));
 let actual=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||{p::g_Parse(4,3,reader);}))
  .unwrap_err().downcast::<Marker>().unwrap();
 assert_eq!(actual.0,123);
 assert_eq!(address,std::ptr::from_ref::<Marker>(&actual));
 println!("foreign identity true");
}
fn main(){
 for depth in [0,1,3,9,31,128] {
  for mode in [0,1,2,5,6]{ordinary(mode,depth);}
  foreign(depth);
 }
 unmatched();
}
RS
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --bin recovery_oracle --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/nonexistent "$w/rust/target/$mode/recovery_oracle" >"$w/$mode"
 cmp "$w/go.out" "$w/$mode"
done
if RUSTFLAGS="-C panic=abort" cargo check --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" >"$w/abort" 2>&1;then exit 1;fi
grep -Fq 'Go typed recovery requires Rust panic=unwind' "$w/abort"
# Make matching recovery forget the dynamic error while keeping the Rust
# source valid. The exact generated stock test must fail.
sed -i -E 's/Some\(val\) => (g_err) = crate::go_error::new_str\([0-9]+, val\)/Some(_val) => \1 = None/' "$w/repeat/src/ported/parser.rs"
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -Fq 'typed payload or partial output lost' "$w/mutant"
reject(){
 printf 'package parser\n%s\n' "$1" >"$w/go/negative.go"
 (cd "$w/go";go test -run '^$' -buildvcs=false -count=1 .)
 if "$w/gopher" translate --source "$w/go" --package . --out "$w/no-$2" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq 'defer/recover requires one leading typed string-error recovery' "$w/diag"
 test ! -e "$w/no-$2"
}
reject 'func late()(err error){_ = 5;defer func(){_ = recover()}();return nil}' late
reject 'func multi()(err error){defer func(){_ = recover()}();defer func(){}();return nil}' multi
reject 'func escaped()(err error){ f:=func(){_ = recover()};defer f();return nil }' escape
reject 'func swallow()(err error){defer func(){e:=recover();switch e:=e.(type){case nil:return;case Syntax:err=e;default:panic("replacement")}}();return nil}' wrong-default
echo 'PASS: Go/native normal and typed recovery, partial/named results and RHS trap phases, unchanged nonmatching payload identity, and strict defer refusals'
