#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/rg/maprange\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/edges.go" <<'GO'
package graph

func Transpose(edges map[string]map[string]int) map[string]map[string]int {
 out:=make(map[string]map[string]int)
 for _, name:=range []string{"a","b","c","d"} { out[name]=make(map[string]int) }
 for from, tos:=range edges {
  for to, weight:=range tos {
   out[to][from]=weight
  }
 }
 return out
}
func total(edges map[string]map[string]int) int {
 n:=0
 for _, values:=range edges {
  for _, weight:=range values {n+=weight}
 }
 return n
}
func captured() (int,int) {
 m:=map[int]int{1:10,2:20,3:30}
 alias:=m
 sum,seen:=0,0
 var k,v int
 for k,v=range m {sum+=k+v; m=map[int]int{7:99};seen++}
 return sum,seen+len(alias)
}
func mutated() (int,int,int) {
 m:=map[int]int{1:10,2:20}
 visits,first,sum:=0,0,0
 for k,v:=range m {
  visits++
  if visits==1 {first=v;m[3-k]=90}
  sum+=v
 }
 return visits,first,sum
}
func removed() (int,int) {
 m:=map[int]int{1:10,2:20,3:30}
 n:=0
 for range m {clear(m); n++}
 return len(m),n
}
func added() (int,int) {
 m:=map[int]int{1:10}
 n:=0
 for k:=range m { if k==1 {m[2]=99};n++ }
 return len(m),n
}
func nilRange() int {
 var nilMap map[int]int
 n:=0
 for range nilMap {n++}
 return n
}
GO
cat >"$w/go/edges_test.go" <<'GO'
package graph
import "testing"
func TestTranspose(t *testing.T){
 x:=map[string]map[string]int{"a":{"b":3,"d":6},"b":{"d":-1},"c":{"b":1},"d":{}}
 out:=Transpose(x)
 if total(out)!=9||len(out["b"])!=2||out["b"]["a"]!=3||out["b"]["c"]!=1||out["d"]["a"]!=6||out["d"]["b"]!=-1||len(out["a"])!=0 {t.Fatal("bad transpose")}
 if total(Transpose(out))!=total(x){t.Fatal("transpose involution")}
}
func TestMutation(t *testing.T){
 sum,n:=captured()
 if sum!=66||n!=6 {t.Fatal("range did not capture the entry map")}
 visits,a,total:=mutated()
 if visits!=2 || (a!=10&&a!=20) || total!=a+90 {t.Fatal("range returned a stale value")}
 left,seen:=removed()
 if left!=0||seen!=1{t.Fatal("range returned a deleted key")}
 left,seen=added()
 if left!=2||seen<1||seen>2{t.Fatal("new entry range contract")}
 if nilRange()!=0{t.Fatal("nil map iterated")}
}
GO
(cd "$w/go";go test -buildvcs=false -count=30 .)
for out in rust repeat;do
 "$w/rusty" translate --source "$w/go" --package . --out "$w/$out"
done
diff -ru "$w/rust" "$w/repeat"
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
done
python3 - "$w/rust/go2rust-map-range.json" <<'PY'
import json,sys
x=json.load(open(sys.argv[1]))
assert x["key_schedule"]=="ascending initial keys"
assert x["values"]=="read immediately before each visit"
PY
# Mutant: replace live lookups by a value snapshot at range entry. An
# identifiably wrong but compilable iterator must fail the mutation tests.
python3 - "$w/repeat/src/ported/edges.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a='for _gri in _grange.keys_at_range_start() {'
b='let (_grvalue, _g_present) = _grange.get_ok(&_gri);'
assert s.count(a)>0 and s.count(a)==s.count(b)
s=s.replace(a, 'for (_gri, _g_snapshot) in _grange.keys_at_range_start().into_iter().map(|k| { let pair = _grange.get_ok(&k); (k,pair) }).collect::<Vec<_>>() {')
p.write_text(s.replace(b,'let (_grvalue, _g_present) = _g_snapshot;'))
PY
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -Fq 'range returned a stale value' "$w/mutant"
cat >>"$w/go/edges.go" <<'GO'
func otherKeys() int {
 m:=map[[2]int]int{{1,2}:7}
 n:=0
 for _,v:=range m{n+=v}
 return n
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
if "$w/rusty" translate --source "$w/go" --package . --out "$w/blocked" >"$w/diag" 2>&1;then exit 1;fi
grep -Fq 'non-scalar or named type: [2]int' "$w/diag"
test ! -e "$w/blocked"
echo 'PASS: local typed map range, allowed order and live mutation semantics; stale-snapshot negative control'
