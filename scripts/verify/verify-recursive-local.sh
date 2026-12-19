#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/recursive-local\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/local.go" <<'GO'
package visit
type Graph struct {Edges map[string]map[string]int}
func (g *Graph) Walk(root string, out []string) int {
 at:=0
 seen:=make(map[string]bool)
 add:=0
 var visit func(string)
 visit = func(n string){
  if seen[n] {return}
  seen[n]=true
  edges:=g.Edges[n]
  for k:=range edges {visit(k)}
  out[at]=n
  at++
  add+=1
 }
 visit(root)
 visit(root)
 return at+add
}
func Alias(d []int) int {
 n:=1
 var walk func(int)
 walk=func(depth int){
  if depth==0{return}
  n*=2
  walk(depth-1)
  d[depth]=n
  n++
 }
 walk(3)
 n=25
 walk(1)
 return n
}
type Syntax string
func (s Syntax) Error()string {return string(s)}
func SafeShadow() string {
 x:="outer"
 var visit func(int)
 visit=func(n int){
  if n==0{return}
  x="updated"
  var e error=Syntax("self")
  switch x:=e.(type){case Syntax:_=x;visit(n-1)}
 }
 var e error=Syntax("caller")
 switch x:=e.(type){case Syntax:_=x}
 visit(2)
 switch other:=e.(type){case Syntax:_=other;visit(1)}
 return x
}
GO
cat >"$w/go/local_test.go" <<'GO'
package visit
import "testing"
func TestWalk(t *testing.T) {
 g:=&Graph{Edges:map[string]map[string]int{"top":{"next":1},"next":{"end":1},"end":{"top":1}}}
 out:=make([]string,3)
 if g.Walk("top",out)!=6||out[0]!="end"||out[1]!="next"||out[2]!="top"{t.Fatal("Wrong recursion order")}
 d:=make([]int,4)
 if Alias(d)!=51||d[1]!=50||d[2]!=9||d[3]!=10{t.Fatal("Captured scalar mutation did not stay live")}
 if SafeShadow()!="updated" {t.Fatal("A disjoint case or recursive borrow changed the outer capture")}
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
for model in rust repeat;do
 "$w/rusty" translate --source "$w/go" --package . --out "$w/$model"
done
diff -ru "$w/rust" "$w/repeat"
grep -Fq 'fn _g_recursive_local_' "$w/rust/src/ported/local.rs"
grep -Fq '&mut *_g_recursive_ref_' "$w/rust/src/ported/local.rs"
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
done
# A captured scalar incorrectly copied for one recursive call changes
# parent state even though the emitted Rust is otherwise valid.
python3 - "$w/repeat/src/ported/local.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
pos=s.index("pub fn g_Alias")
tail=s[pos:]
patt=r'&mut \*(_g_recursive_ref_1)'
tail,n=re.subn(patt,r'&mut (*\1).clone()',tail,count=1)
assert n==1
p.write_text(s[:pos]+tail)
PY
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mutant" 2>&1;then exit 1;fi
grep -Fq 'Captured scalar mutation did not stay live' "$w/mutant"
reject(){
 printf 'package visit\n%s\n' "$1" >"$w/go/negative.go"
 (cd "$w/go";go test -run '^$' -buildvcs=false -count=1 .)
 if "$w/rusty" translate --source "$w/go" --package . --out "$w/reject-$2" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq "$3" "$w/diag"
 test ! -e "$w/reject-$2"
}
reject 'func escape() func(int) { var walk func(int);walk=func(n int){if n>0{walk(n-1)}};return walk }' escape 'recursive local may only be directly called after binding'
reject 'func shadow() int {x:=0;var walk func(int);walk=func(n int){if n==0{return};x++;walk(n-1)};{x:=1;walk(x)};return x}' shadow 'recursive local captured bindings cannot be shadowed'
reject 'func implicit(e error)string{x:="outer";var visit func(int);visit=func(n int){if n>0{x="updated";visit(n-1)}};switch x:=e.(type){case Syntax:_=x;visit(1)};return x}' implicit 'recursive local captured bindings cannot be shadowed by a type-switch case'
reject 'func addressed() int {var g Graph;p:=&g;var walk func(int);walk=func(n int){if n==0{return};g.Edges=nil;walk(n-1)};walk(1);return len(p.Edges)}' addressed 'recursive local cannot capture addressed or test bindings'
reject 'func rebind() {var walk func(int);walk=func(n int){if n>0{walk(n-1)}};walk=func(int){};walk(1)}' rebind 'recursive local may only be directly called after binding'
echo 'PASS: typed direct recursive closure with live captured bindings, owned scope/escape guards and stale-capture mutation'
