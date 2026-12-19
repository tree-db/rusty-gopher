#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir -p "$w/go/cmd/probe"
printf 'module example.org/rg/byte-search\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/search.go" <<'GO'
package search
import (
 "bytes"
 "strings"
)
var marker = []byte("\n-- ")
var end = []byte(" --")
func Marker(data []byte) (int,bool,int,int) {
 return bytes.Index(data,marker),bytes.HasSuffix(data,end),len(marker),cap(end)
}
func Ops(data,pattern []byte) (int,bool,[]byte,[]string,string) {
 // Stage these independent reads so the fixture tests byte/view semantics,
 // not the separately checked call and conversion operand-order subset.
 i:=bytes.Index(data,pattern)
 match:=bytes.HasSuffix(data,pattern)
 suffix:=bytes.TrimSuffix(data,pattern)
 parts:=strings.SplitAfter(string(data),string(pattern))
 trim:=strings.TrimSpace(string(data))
 return i,match,suffix,parts,trim
}
func RawSplit(s,sep string) []string{return strings.SplitAfter(s,sep)}
func RawTrim(s string) string{return strings.TrimSpace(s)}
func CompareViews(s string) bool{
 parts:=strings.SplitAfter(s,"\n")
 a:=strings.TrimSpace(parts[0])
 m:=map[string]int{}
 m[a]=3
 return a=="key"&&m["key"]==3&&a+"?"=="key?"&&a<"key!"
}
GO
cat >"$w/go/search_test.go" <<'GO'
package search
import "testing"
func TestBytes(t *testing.T){
 i,ok,n,c:=Marker([]byte("x\n-- a --"))
 if i!=1||!ok||n!=4||c!=3 {t.Fatal("readonly markers")}
 b:=make([]byte,4,8)
 b[0]=5
 i,ok,out,_,_:=Ops(b,[]byte{0,0,0})
 if i!=1||!ok||len(out)!=1||cap(out)!=8 {t.Fatal("trim footprint")}
 out[0]=99
 if b[0]!=99 {t.Fatal("trim must alias input")}
 _,_,out,a,_:=Ops(nil,nil)
 if out!=nil||a==nil||len(a)!=0||cap(a)!=0 {t.Fatal("nil and empty differ")}
 a=RawSplit("left\nright\n","\n")
 if len(a)!=3||cap(a)!=3||a[0]!="left\n"||a[1]!="right\n"||a[2]!=""{t.Fatal("lost separators or trailing empty")}
 a=RawSplit("é\xff\xe2","\x00")
 if len(a)!=1||a[0]!="é\xff\xe2"{t.Fatal("changed bytes")}
 a=RawSplit("é\xff\xe2","")
 if len(a)!=3||a[0]!="é"||a[1]!="\xff"||a[2]!="\xe2"{t.Fatal("wrong malformed UTF-8 width")}
 if RawTrim("\u00a0\na\xff\ufeff\u2009")!="a\xff\ufeff"{t.Fatal("trimmed nonspace or changed bytes")}
 if !CompareViews(" key \nrest"){t.Fatal("view ordering, equality or string concat")}
}
GO
cat >"$w/go/cmd/probe/main.go" <<'GO'
package main
import("bufio";"encoding/hex";"fmt";"os";"strings";search "example.org/rg/byte-search")
func spec(s string) []byte{
 if s=="_"{return nil}
 if s=="x"{return make([]byte,0,3)}
 b,err:=hex.DecodeString(s)
 if err!=nil{panic(err)}
 a:=make([]byte,len(b),len(b)+3)
 copy(a,b)
 return a
}
func main(){
 scan:=bufio.NewScanner(os.Stdin)
 for scan.Scan(){
  p:=strings.Fields(scan.Text())
  a,b:=spec(p[0]),spec(p[1])
  i,m,out,strings,trim:=search.Ops(a,b)
  r,j,w,c:=search.Marker(a)
  fmt.Printf("%d %t %d %d %t %x %d %d %t %x %d %t %d %d",i,m,len(out),cap(out),out==nil,out,len(strings),cap(strings),strings==nil,trim,r,j,w,c)
  for _,x:=range strings{fmt.Printf(" %x",x)}
  if len(a)>0{
   a[0]^=0xff
   fmt.Printf(" alias=%02x",out[:cap(out)][0])
  }
  fmt.Println()
 }
 if e:=scan.Err();e!=nil{panic(e)}
}
GO
python3 - <<'PY' >"$w/input"
import random
r=random.Random(3981)
sep=[None,b"",b"\n",b"::",b"\xff",b" --",b"a", "é".encode(),b"\0",b"aba"]
src=[None, b"",b"left\nright\n",b"<::>::",b"x\n-- a --",b"\x00a",b"\xff\xff",b"aabaabaaa",b"\xe2\x82",b"\x80\xcc\xff","é\u2028界".encode()]
white = "\t\n\v\f\r \u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000"
for c in white + "\ufeff\u180e\u200b":
 b=c.encode()
 src.extend([b,b+b"hello"+b,b+b"\xff"+b,b+b"\xef\xbf\xbd"+b])
enc=lambda x: "_" if x is None else x.hex() or "x"
for a in src:
 for b in sep:
  print(enc(a),enc(b))
for _ in range(1227):
 a=r.randbytes(r.randint(1,96))
 b=r.choice([None,b"",r.randbytes(r.randint(1,16)),a[:r.randint(1,len(a))],a[-r.randint(1,len(a)):]])
 print(enc(a),enc(b))
PY
(cd "$w/go";go test -buildvcs=false -count=1 .;go run -buildvcs=false ./cmd/probe <"$w/input" >"$w/go.out")
for dst in rust repeat;do
 "$w/gopher" translate --source "$w/go" --package . --out "$w/$dst"
done
diff -ru "$w/rust" "$w/repeat"
sym=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))["files"]
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PACKAGE as p/$sym as p/" >"$w/rust/src/bin/probe.rs" <<'RS'
use go2rust_output::{go_slice::Slice,go_string::Str,PACKAGE as p};
use std::{fmt::Write,io::{self,BufRead}};
fn spec(s:&str)->Slice<u8>{
 if s=="_"{return Slice::default();}
 if s=="x"{return Slice::make(0,Some(3));}
 let out=Slice::make(s.len()/2,Some(s.len()/2+3));
 for i in 0..s.len()/2{out.set(i,u8::from_str_radix(&s[2*i..2*i+2],16).unwrap());}
 out
}
fn hex(bytes:&[u8])->String{let mut out=String::new();for b in bytes{write!(&mut out,"{b:02x}").unwrap();}out}
fn main(){
 let orig=Str::new(b" first\nsecond \n");
 let base=orig.bytes().as_ptr();
 let parts=p::g_RawSplit(orig.clone(),Str::new(b"\n"));
 assert_eq!(base,parts.get(0).bytes().as_ptr(),"split copied first payload");
 assert_eq!(base.wrapping_add(7),parts.get(1).bytes().as_ptr(),"split copied second payload");
 let short=p::g_RawTrim(parts.get(1));
 assert_eq!(short.bytes().as_ptr(),base.wrapping_add(7),"trim copied payload");
 let suffix=short+&Str::new(b"?");
 assert_eq!(suffix.bytes(),b"second?");
 assert_eq!(orig.bytes(),b" first\nsecond \n","concat touched shared backing");
 for row in io::stdin().lock().lines(){
  let row=row.unwrap();
  let p:Vec<_>=row.split_ascii_whitespace().collect();
  let (a,b)=(spec(p[0]),spec(p[1]));
  let(i,m,out,strings,trim)=p::g_Ops(a.clone(),b);
  let(r,j,w,c)=p::g_Marker(a.clone());
  print!("{i} {m} {} {} {} {} {} {} {} {} {r} {j} {w} {c}",out.len(),out.cap(),out.is_nil(),hex(&out.to_vec()),strings.len(),strings.cap(),strings.is_nil(),hex(trim.bytes()));
  for x in strings.to_vec(){print!(" {}",hex(x.bytes()));}
  if a.len()>0{
   a.set(0,a.get(0)^0xff);
   print!(" alias={:02x}",out.view(None,Some(out.cap() as usize),None).get(0));
  }
  println!();
 }
}
RS
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --bin probe --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/nonexistent "$w/rust/target/$mode/probe" <"$w/input" > "$w/$mode"
 cmp "$w/go.out" "$w/$mode"
done
# An old may-copy string view still generates valid Rust and exact content,
# but the pointer witness must catch its unintended cloning cost.
cp -r "$w/rust/src/bin" "$w/repeat/src"
python3 - "$w/repeat/src/go_string.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='Self(self.0.clone(), self.1 + lo, self.1 + hi)'
assert s.count(a)==1
p.write_text(s.replace(a,'Self::new(&self.bytes()[lo..hi])'))
PY
cargo build --offline --locked --bin probe --manifest-path "$w/repeat/Cargo.toml"
if env -i PATH=/nonexistent "$w/repeat/target/debug/probe" < "$w/input" >"$w/mut" 2>"$w/mut.err";then exit 1;fi
grep -Fq 'split copied first payload' "$w/mut.err"
reject(){
 printf 'package search\n%s\n' "$1" >"$w/go/negative.go"
 (cd "$w/go";go test -run '^$' -buildvcs=false -count=1 .)
 if "$w/gopher" translate --source "$w/go" --package . --out "$w/blocked-$2" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq 'global table must be used in a read-only operation' "$w/diag"
 test ! -e "$w/blocked-$2"
}
reject 'func change(){marker[0]=88}' mutable
reject 'func escaped()[]byte {return marker}' escape
reject 'import "bytes";func escapedAlias()[]byte{return bytes.TrimSuffix(marker,end)}' trim-alias
printf 'PASS: %s exact Go/Rust byte-string results per profile, shared backing witness and mutant, nil/cap/alias and refusal checks\n' "$(wc -l <"$w/go.out")"
