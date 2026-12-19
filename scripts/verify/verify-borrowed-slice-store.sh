#!/usr/bin/env bash
# Keep the eligible borrowed header separate from live Go backing borrows.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
if [[ ${BORROWED_STORE_KEEP_TMP:-0} == 1 ]];then echo "Retaining replay directory: $w";else trap 'rm -rf "$w"' EXIT;fi
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/compiler" .)
mkdir -p "$w/go/cmd/probe" "$w/empty"
printf 'module example.org/store-borrow\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/store.go" <<'GO'
package store

type Named []byte
type Holder struct { Data []byte }

func LocalAlias(d []byte, i int, x uint16) byte {
	half := d[1:]
	alias := half
	half[i] = byte(33 + x%85)
	return alias[i]
}

func NamedFallback(d Named, i int, v byte) { d[i] = v }
func FieldFallback(h *Holder, i int, v byte) { h.Data[i] = v }
func ReadFallback(d []byte) { d[1] = d[0] }

func index(log []byte, i int) int { log[0] = log[0]*10 + 1; return i }
func value(log []byte) byte { log[0] = log[0]*10 + 2; return 99 }
func Effect(d, log []byte, i int) { d[index(log,i)] = value(log) }

func PureDivide(d []byte, i, v int) { d[i] = byte(12 / v) }
func PureBounds(d []byte, i int) { d[i] = byte(i) }
GO
cat >"$w/go/cmd/probe/main.go" <<'GO'
package main

import (
	"fmt"
	"strings"

	s "example.org/store-borrow"
)

func fault(name string, d, log []byte, f func()) {
	defer func(){
		r:=recover()
		msg:=fmt.Sprint(r)
		var kind string
		if strings.Contains(msg,"divide by zero"){kind="division"}else if strings.Contains(msg,"index out of range"){kind="bounds"}else{ panic("unexpected: "+msg) }
		fmt.Printf("%s;%s;%x;%x\n",name,kind,d,log)
	}()
	f()
}

func main(){
	d:=[]byte{10,20,30,40}
	v:=s.LocalAlias(d,1,151)
	fmt.Printf("alias;%d;%x\n",v,d)
	s.NamedFallback(s.Named(d),3,91)
	s.FieldFallback(&s.Holder{Data:d},1,87)
	s.ReadFallback(d)
	fmt.Printf("fallback;%x\n",d)
	mark:=[]byte{0}
	fault("effect-oob",d,mark,func(){s.Effect(d,mark,-1)})
	mark[0]=0
	fault("effect-nil",nil,mark,func(){s.Effect(nil,mark,0)})
	fault("divide-priority",nil,nil,func(){s.PureDivide(nil,-1,0)})
	fault("divide-store-trap",nil,nil,func(){s.PureDivide(nil,-1,3)})
	fault("pure-negative",d,nil,func(){s.PureBounds(d,-1)})
	fault("pure-nil",nil,nil,func(){s.PureBounds(nil,0)})
}
GO
(cd "$w/go";go build -buildvcs=false -o "$w/go-run" ./cmd/probe)
"$w/go-run" >"$w/expected"
"$w/compiler" translate --source "$w/go" --package . --out "$w/rust"
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg"
r="$w/rust/src/ported/store.rs"
python3 - "$r" <<'PY'
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
for fn,name in (("LocalAlias","g_half"),("PureDivide","g_d"),("PureBounds","g_d")):
    block=re.search(r'pub fn g_'+fn+r'\b(.*?)(?=\npub fn|\Z)',s,re.S).group()
    assert 'let _g_slice_target = &'+name+';' in block,fn
    assert block.index("_g_slice_ix")<block.index("_g_slice_rhs")<block.index("_g_slice_target.set"),fn
for fn in ("NamedFallback","FieldFallback","ReadFallback","Effect"):
    block=re.search(r'pub fn g_'+fn+r'\b(.*?)(?=\npub fn|\Z)',s,re.S).group()
    assert "let _g_slice_target = &" not in block,fn
    assert "let _g_slice_target" in block, (fn,block)
    assert ".clone()" in block,(fn,block)
PY
mkdir -p "$w/rust/src/bin"
sed "s/MODULE as s/$pkg as s/" >"$w/rust/src/bin/test.rs" <<'RS'
use go2rust_output::{go_ptr::Ptr,go_slice::Slice,MODULE as s};
use std::fmt::Write;
use std::panic::{catch_unwind,AssertUnwindSafe};

fn hex(d: &Slice<u8>) -> String {
    let mut h=String::new();
    for v in d.to_vec() { write!(&mut h,"{v:02x}").unwrap(); }
    h
}

fn fault(name:&str,d:&Slice<u8>,log:&Slice<u8>,f:impl FnOnce()){
    let e=catch_unwind(AssertUnwindSafe(f)).expect_err("must trap");
    let msg=e.downcast_ref::<&str>().copied().or_else(||e.downcast_ref::<String>().map(String::as_str)).unwrap();
    let kind=if msg.contains("divide by zero") {"division"} else if msg.contains("index out of range") {"bounds"} else {panic!("unexpected {msg}")};
    println!("{name};{kind};{};{}",hex(d),hex(log));
}

fn main(){
    let d=Slice::literal(vec![10,20,30,40]);
    let v=s::g_LocalAlias(d.clone(),1,151);
    println!("alias;{v};{}",hex(&d));
    s::g_NamedFallback(d.clone(),3,91);
    s::g_FieldFallback(Ptr::new(s::g_Holder{g_Data:d.clone()}),1,87);
    s::g_ReadFallback(d.clone());
    println!("fallback;{}",hex(&d));
    let marks=Slice::literal(vec![0u8]);
    let nil=Slice::<u8>::default();
    fault("effect-oob",&d,&marks,||s::g_Effect(d.clone(),marks.clone(),-1));
    marks.set(0,0);
    fault("effect-nil",&nil,&marks,||s::g_Effect(nil.clone(),marks.clone(),0));
    fault("divide-priority",&nil,&nil,||s::g_PureDivide(nil.clone(),-1,0));
    fault("divide-store-trap",&nil,&nil,||s::g_PureDivide(nil.clone(),-1,3));
    fault("pure-negative",&d,&nil,||s::g_PureBounds(d.clone(),-1));
    fault("pure-nil",&nil,&nil,||s::g_PureBounds(nil.clone(),0));
}
RS
run_clean() { (cd "$w/empty";env -i PATH="$w/empty" "$@"); }
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --bin test --manifest-path "$w/rust/Cargo.toml"
 run_clean "$w/rust/target/$mode/test" >"$w/$mode.out" 2>"$w/$mode.err"
 cmp "$w/expected" "$w/$mode.out"
done
# Wrongly copying bytes rather than borrowing the header must lose the alias.
# Evaluating the outer store check before the call must lose the RHS marker.
cp "$r" "$w/stock.rs"
for mutation in detach early;do
 python3 - "$w/stock.rs" "$r" "$mutation" <<'PY'
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
if sys.argv[3]=="detach":
    old="let _g_slice_target = &g_half;"
    assert s.count(old)==1
    s=s.replace(old,"let _g_slice_target = crate::go_slice::Slice::literal(g_half.to_vec());")
else:
    i=s.index("pub fn g_Effect(")
    j=s.index("\npub fn", i+1)
    a=s[i:j]
    assert a.count("let _g_slice_rhs =")==1
    a=a.replace("let _g_slice_rhs =", 'let _g_early = usize::try_from(_g_slice_ix).expect("slice index out of range");let _g_slice_rhs =')
    s=s[:i]+a+s[j:]
Path(sys.argv[2]).write_text(s)
PY
 cargo build --offline --locked --bin test --manifest-path "$w/rust/Cargo.toml"
 run_clean "$w/rust/target/debug/test" >"$w/$mutation.out" 2>"$w/$mutation.err"
done
python3 - "$w/expected" "$w/detach.out" "$w/early.out" <<'PY'
from pathlib import Path
import sys
a,b,c=[Path(x).read_text().splitlines() for x in sys.argv[1:]]
assert len(a)==len(b)==len(c)==8
assert [i for i,(x,y) in enumerate(zip(a,b)) if x!=y] == [0,1,2,6]
assert [i for i,(x,y) in enumerate(zip(a,c)) if x!=y] == [2]
assert 'bounds;0a0a635b;0c' in a[2] and c[2].endswith(';01')
PY
cat >"$w/go/no_order.go" <<'GO'
package store
func Unsupported(d, log []byte, v int){d[7/v] = value(log)}
GO
(cd "$w/go";go test -buildvcs=false -run '^$' .)
if "$w/compiler" translate --source "$w/go" --package . --out "$w/unsafe-order" >"$w/unsupported" 2>&1;then exit 1;fi
grep -q 'slice store mixes calls with potentially trapping operands' "$w/unsupported"
test ! -e "$w/unsafe-order"
echo 'PASS: borrowed local stores preserve shared bytes, skip fields/calls/other reads, and retain nil/bounds/division order; both mutation controls caught'
