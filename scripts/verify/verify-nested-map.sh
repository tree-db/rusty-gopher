#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/cmd/oracle"
printf 'module example.org/rg/maplayer\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/graph.go" <<'GO'
package maplayer

type Graph struct{neighbors map[string]map[string]int}

func New() *Graph {
 return &Graph{neighbors:map[string]map[string]int{"a":{"b":3,"a":-1}, "empty":{}, "nil":nil}}
}
func (g *Graph) Edge(from,to string) (int,bool) {
 n,ok:=g.neighbors[from][to]
 return n,ok
}
func (g *Graph) Row(from string) (map[string]int,bool) {
 row,ok:=g.neighbors[from]
 return row,ok
}
func (g *Graph) Add(from,to string, n int) {
 if g.neighbors[from]==nil {
  g.neighbors[from]=make(map[string]int)
 }
 g.neighbors[from][to]=n
}
func (g *Graph) Drop(from string) { delete(g.neighbors,from) }
func (g *Graph) Clear(from string) { clear(g.neighbors[from]) }
func (g *Graph) Isolated(a string) int {return len(g.neighbors[a])}
func (g *Graph) Replace(from string, row map[string]int) {g.neighbors[from]=row}
GO
cat >"$w/go/stages.go" <<'GO'
package maplayer

func rowMade(n int) map[string]int {
 a:=map[string]int{}
 a["k"]=n
 return a
}
func (g *Graph) ReplaceMade(from string, n int) {
 row:=rowMade(n)
 g.Replace(from,row)
}
func (g *Graph) BreakAbsent(trace []int) {
 row,ok:=g.Row("never-seen")
 if ok {panic("unexpected row")}
 row["value"] = next(trace)
}
func next(trace []int) int {
 trace[0] = 18
 return 12
}
GO
cat >"$w/go/graph_test.go" <<'GO'
package maplayer

import "testing"

func TestTree(t *testing.T) {
 g:=New()
 a,ok:=g.Row("a")
 if !ok || a["a"]!=-1 || a["b"]!=3 { t.Fatal("row lost") }
 z,present:=g.Row("nil")
 if !present || z!=nil{t.Fatal("explicit nil differs from a missing row")}
 _,present=g.Row("absent")
 if present {t.Fatal("unexpected row")}
 empty,present:=g.Row("empty")
 if !present||empty==nil||len(empty)!=0{t.Fatal("empty differs from nil")}
 g.Add("a","b",17)
 if a["b"]!=17 {t.Fatal("inner alias detached")}
 g.ReplaceMade("a",21)
 if a["b"]!=17 {t.Fatal("replace overwrote alias")}
 g.Drop("a")
 v,ok:=g.Edge("a","k")
 if v!=0||ok {t.Fatal("absent leaf must read zero plus false")}
 g.Replace("new",a)
 g.Clear("new")
 if len(a)!=0 {t.Fatal("clearing an alias must be visible")}
 g.Add("nil","k",23)
 v,ok=g.Edge("nil","k")
 if v!=23||!ok {t.Fatal("could not fill nil row")}
}
GO
cat >"$w/go/cmd/oracle/main.go" <<'GO'
package main

import (
 "fmt"
 model "example.org/rg/maplayer"
)
func main(){
 g:=model.New()
 words:=[]string{"a","b","c","empty","nil","absent","π",""}
 kept:=make([]map[string]int,len(words))
 r:=uint64(0x4551)
 for turn:=0;turn<1392;turn++{
  r^=r<<13;r^=r>>7;r^=r<<17
  a,b:=int(r%8),int((r>>19)%8);from,to:=words[a],words[b]
  switch (r>>31)%8{
  case 0:g.Add(from,to,turn+1)
  case 1:g.Drop(from)
  case 2:g.Clear(from)
  case 3:kept[b],_=g.Row(from)
  case 4:if kept[b]!=nil {kept[b][to]=-turn}
  case 5:g.Replace(from,kept[b])
  case 6:g.ReplaceMade(from,turn)
  }
  row,found:=g.Row(from);n,ok:=g.Edge(from,to)
  fmt.Printf("%d %t %t %d %d %t %d %d %t\n",turn,found,row==nil,g.Isolated(from),n,ok,len(kept[b]),kept[b][to],kept[b]==nil)
 }
 t:=make([]int,1)
 defer func(){if recover()==nil{panic("expected nil map store")};fmt.Println("trap",t[0])}()
 g.BreakAbsent(t)
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .;go run -buildvcs=false ./cmd/oracle) >"$w/gotest"
tail -n +2 "$w/gotest" >"$w/go.out"
test "$(tail -1 "$w/go.out")" = 'trap 18'
"$w/rusty" translate --source "$w/go" --package . --out "$w/rust"
sym=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))["files"]
assert sorted((r["go"],r["role"])for r in m)==[("graph.go","production"),("graph_test.go","test"),("stages.go","production")]
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$sym/g" >"$w/rust/src/bin/maplayer.rs" <<'RS'
use go2rust_output::{go_map::Map,go_slice::Slice,go_string::Str};
use go2rust_output::PORTPKG::{g_New,g_Graph};
fn main(){
 let g=g_New();
 let words=["a","b","c","empty","nil","absent","π",""].map(|s|Str::new(s.as_bytes()));
 let mut kept:[Map<Str,i64>;8]=Default::default();
 let mut r=0x4551u64;
 for turn in 0..1392 {
  r^=r<<13;r^=r>>7;r^=r<<17;
  let (a,b)=((r%8)as usize,((r>>19)%8)as usize);
  let (from,to)=(&words[a],&words[b]);
  match (r>>31)%8 {
   0=>g_Graph::g_Add(g.clone(),from.clone(),to.clone(),turn+1),
   1=>g_Graph::g_Drop(g.clone(),from.clone()),
   2=>g_Graph::g_Clear(g.clone(),from.clone()),
   3=>kept[b]=g_Graph::g_Row(g.clone(),from.clone()).0,
   4=>if !kept[b].is_nil(){kept[b].put(to.clone(),-turn)},
   5=>g_Graph::g_Replace(g.clone(),from.clone(),kept[b].clone()),
   6=>g_Graph::g_ReplaceMade(g.clone(),from.clone(),turn),
   _=>{}
  }
  let (row,found)=g_Graph::g_Row(g.clone(),from.clone());
  let (n,ok)=g_Graph::g_Edge(g.clone(),from.clone(),to.clone());
  let len=g_Graph::g_Isolated(g.clone(),from.clone());
  println!("{turn} {found} {} {len} {n} {ok} {} {} {}",row.is_nil(),kept[b].len(),kept[b].get(to),kept[b].is_nil());
 }
 let t=Slice::literal(vec![0]);
 let res=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||g_Graph::g_BreakAbsent(g,t.clone())));
 assert!(res.is_err());
 println!("trap {}",t.get(0));
}
RS
for mode in debug release;do
 flags=();if [[ $mode = release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --bin maplayer --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/nonexistent "$w/rust/target/$mode/maplayer" >"$w/$mode" 2>"$w/$mode-trap"
 cmp "$w/go.out" "$w/$mode"
done
# A detached map read ('clone' reconstructs the inner store) remains well
# typed yet breaks aliases, so the runtime oracle must detect the regression.
python3 - "$w/rust/src/go_map.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
n='#[derive(Clone, Debug)]'
assert s.count(n)==1
s=s.replace(n,'#[derive(Debug)]')
i=s.index('impl<K,V> Default') if 'impl<K,V> Default' in s else s.index('impl<K, V> Default')
s=s[:i]+'''impl<K:Clone,V:Clone> Clone for Map<K,V> {
 fn clone(&self)->Self {
  Self(self.0.as_ref().map(|m|Rc::new(RefCell::new(m.borrow().clone()))))
 }
}\n'''+s[i:]
p.write_text(s)
PY
if cargo test --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -Fq 'g_TestTree ... FAILED' "$w/mutant"
reject(){
 printf 'package maplayer\n%s\n' "$1" >"$w/go/negative.go"
 (cd "$w/go";go test -run '^$' -buildvcs=false -count=1 .)
 if "$w/rusty" translate --source "$w/go" --package . --out "$w/no-$2" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq "$3" "$w/diag"
 test ! -e "$w/no-$2"
}
reject 'func deep() map[int]map[int]map[int]int {return nil}' depth 'only two map layers'
reject 'func call(g *Graph) string {g.Drop("a");return "x"};func order(g *Graph){g.neighbors["a"][call(g)]=5}' order 'separate a map, pointer or slice read from sibling calls'
reject 'var packageNested=map[string]map[string]int{"x":{"y":1}}' static 'global map values must be scalars'
reject 'func element() map[string]int {return nil};func dynamic() map[string]map[string]int{return map[string]map[string]int{"x":element()}}' dynamic 'nested map literals require constant keys'
echo 'PASS: two-layer typed maps, 1,392 multi-file Go/native Rust state observations per profile, nil/store order and controls'
