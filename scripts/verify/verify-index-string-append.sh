#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/cmd/probe"
printf 'module example.org/rg/index-string\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/updates.go" <<'GO'
package updates

func mark(t []int,n int,v int) int{t[0]=10*t[0]+n;return v}
func host(t []int,s []string) []string {mark(t,1,0);return s}
func rhs(t []int,s []string) string{mark(t,3,0);s[0]="changed";return "+\xff"}
func pass(t []int)string {mark(t,3,0);return "-"}
func stop(t []int)string{mark(t,3,0);panic("rhs-first")}
func Alias(t []int,s []string,i int){
 host(t,s)[mark(t,2,i)] += rhs(t,s)
}
func NilHost(t []int,i int){
 host(t,nil)[mark(t,2,i)] += pass(t)
}
func Fault(t []int,s []string,i int){
 host(t,s)[mark(t,2,i)] += stop(t)
}
type Holder struct { Value []string }
func capture(h *Holder,t []int) []string{mark(t,1,0);return h.Value}
func rebind(t []int,h *Holder,next []string)string{mark(t,3,0);h.Value=next;return "!"}
func Rebind(t []int,old,next []string)string {
 h:=&Holder{Value:old}
 capture(h,t)[mark(t,2,0)] += rebind(t,h,next)
 v:=h.Value
 return v[0]
}
GO
cat >"$w/go/updates_test.go" <<'GO'
package updates
import "testing"
func TestObservedOrder(t *testing.T) {
 own:=[]string{"old","other"}
 slice:=own[:]
 trace:=[]int{0}
 Alias(trace,slice,0)
 if trace[0]!=123||own[0]!="changed+\xff"||own[1]!="other"{t.Fatal("compound must read after RHS and retain backing alias")}
 trace[0]=0
 other:=[]string{"replacement"}
 got:=Rebind(trace,own,other)
 if trace[0]!=123||got!="replacement"||own[0]!="changed+\xff!"||other[0]!="replacement" {t.Fatal("compound must capture host once")}
}
GO
cat >"$w/go/cmd/probe/main.go" <<'GO'
package main
import("fmt";p "example.org/rg/index-string")
func trial(i,mode int){
 t:=[]int{0}
 s:=make([]string,2,4);s[0]="old";s[1]="other"
 defer func(){
  err:=recover()
  status:="ok"
  if err!=nil {status="bounds";if err=="rhs-first"{status="rhs-first"}}
  fmt.Printf("%d %d %d %x %x %s\n",i,mode,t[0],s[0],s[1],status)
 }()
 switch mode{
 case 0:p.Alias(t,s,i)
 case 1:p.NilHost(t,i)
 case 2:p.Fault(t,s,i)
 }
}
func main(){for _,i:=range []int{-1,0,1,2,3,4}{for m:=0;m<3;m++{trial(i,m)}}}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .;go run -buildvcs=false ./cmd/probe >"$w/go.out")
for dst in rust repeat;do "$w/gopher" translate --source "$w/go" --package . --out "$w/$dst";done
diff -ru "$w/rust" "$w/repeat"
sym=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))["files"]
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir -p "$w/rust/src/bin"
sed "s/PACKAGE as p/$sym as p/" >"$w/rust/src/bin/probe.rs" <<'RS'
use go2rust_output::{go_slice::Slice,go_string::Str,PACKAGE as p};
use std::fmt::Write;
fn hex(b:&[u8])->String{let mut s=String::new();for v in b {write!(&mut s,"{v:02x}").unwrap();}s}
fn trial(i:i64,mode:u8){
 let t=Slice::literal(vec![0]);let s=Slice::make(2,Some(4));
 s.set(0,Str::new(b"old"));s.set(1,Str::new(b"other"));
 let e=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||{
  match mode {0=>p::g_Alias(t.clone(),s.clone(),i),1=>p::g_NilHost(t.clone(),i),_=>p::g_Fault(t.clone(),s.clone(),i)}
 }));
 let status=match e{
  Ok(())=>"ok",
  Err(e)=>{
   let msg=e.downcast_ref::<String>().map(String::as_str).or_else(||e.downcast_ref::<&str>().copied()).unwrap();
   if msg=="rhs-first"{"rhs-first"}else{assert!(msg.contains("index"),"{msg}");"bounds"}
  }
 };
 println!("{i} {mode} {} {} {} {status}",t.get(0),hex(s.get(0).bytes()),hex(s.get(1).bytes()));
}
fn main(){std::panic::set_hook(Box::new(|_|{}));for i in [-1,0,1,2,3,4]{for m in 0..3{trial(i,m);}}}
RS
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --bin probe --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/nonexistent "$w/rust/target/$mode/probe" >"$w/$mode"
 cmp "$w/go.out" "$w/$mode"
done
# Mutation: move the RHS staging past loading the old slot. This is well
# typed but sees a stale value and therefore must fail the unchanged test.
python3 - "$w/repeat/src/ported/updates.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
s,n=re.subn(r"([ \t]*let _g_append_rhs = [^;]+;\n)([ \t]*let _g_append_pos = [^;]+;\n[ \t]*let _g_append_left = [^;]+;\n)",r"\2\1",s,count=1)
assert n==1
p.write_text(s)
PY
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mut" 2>&1;then exit 1;fi
grep -Fq 'compound must read after RHS' "$w/mut"
reject(){
 printf 'package updates\n%s\n' "$1" >"$w/go/negative.go"
 (cd "$w/go";go test -run '^$' -buildvcs=false -count=1 .)
 if "$w/gopher" translate --source "$w/go" --package . --out "$w/no-$2" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq "$3" "$w/diag"
 test ! -e "$w/no-$2"
}
reject 'func ambiguous(t []int,s []string,n int){s[1/n]+=rhs(t,s)}' inner-divisor 'slice store mixes calls with potentially trapping operands'
reject 'func NotYet(s []int){s[0]+=8}' integer 'only simple slice-index assignment'
echo 'PASS: checked Go += address staging, 18 matching normal/negative/nil/bounds/RHS-trap traces per Rust build and stale-value control'
