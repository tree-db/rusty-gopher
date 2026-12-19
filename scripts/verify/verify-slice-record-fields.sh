#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
stock_target="$w/target-stock"
mutant_target="$w/target-mutant"
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
profile=go1.26.3-linux-amd64-v1-heap
goflag=-gcflags=all=-d=variablemakethreshold=0
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/cmd/oracle"
printf 'module example.org/rg/rulelist\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/rules.go" <<'GO'
package rulelist

type Rule struct{ Mark int; Left []string; Right []byte }

func New(mark int) Rule {return Rule{Mark:mark,Left:[]string{"α","β"},Right:[]byte{10,20,30}}}
func Add(m []Rule, r Rule) []Rule {return append(m,r)}
func AddAll(m,tail []Rule) []Rule {return append(m,tail...)}
func Read(m []Rule) int {
 n:=0
 for _, r := range m {n+=r.Mark + len(r.Left)+len(r.Right)}
 return n
}
func Modify(m []Rule, mark int, a byte) {
 r:=m[0]
 r.Left[1]="different"
 r.Right[0]=a
 r.Mark=mark
 r.Left=append(r.Left,"addition")
}
func Report(start, stop int) []int {
 m:=make([]Rule,start)
 result:=make([]int,stop+1)
 result[0]=cap(m)
 var empty Rule
 for i:=0;i<stop;i++{
  m=Add(m,empty)
  result[i+1]=cap(m)
 }
 return result
}
GO
cat >"$w/go/rules_test.go" <<'GO'
package rulelist
import "testing"
func TestValueSemantics(t *testing.T) {
 s:=make([]Rule,0,4)
 r:=New(11)
 s=Add(s,r)
 dst:=AddAll(s,s)
 Modify(dst,30,99)
 if r.Left[1]!="different" || s[0].Right[0]!=99 || s[0].Mark!=11 || len(s[0].Left)!=2 {t.Fatal("rule headers and scalar were not independently copied")}
 if dst[1].Right[0]!=99 || Read(dst)!=32 {t.Fatal("append spread lost nested alias")}
 extra:=Add(dst,Rule{})
 if extra[2].Left!=nil || extra[2].Right!=nil {t.Fatal("slice fields must use Go nil zero values")}
}
GO
cat >"$w/go/cmd/oracle/main.go" <<'GO'
package main
import("fmt";r "example.org/rg/rulelist")
func main() {
 for start:=0;start<125;start++{
  a:=r.Report(start,1128)
  var prev int
  for i,v:=range a {
   if i==0||prev!=v {fmt.Printf("%d %d %d\n",start,i,v)}
   prev=v
  }
 }
}
GO
(cd "$w/go";go test -buildvcs=false "$goflag" -count=1 .;go run -buildvcs=false "$goflag" ./cmd/oracle >"$w/go.out")
"$w/rusty" translate --source "$w/go" --package . --append-profile "$profile" --out "$w/rust"
sym=$(python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))["files"]
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORTPKG/$sym/g" >"$w/rust/src/bin/capacity.rs" <<'RS'
use go2rust_output::PORTPKG::g_Report;
fn main() {
 for start in 0..125 {
  let a=g_Report(start,1128);
  let mut last=0;
  for (i,v) in a.to_vec().into_iter().enumerate(){
   if i==0||last!=v{println!("{start} {i} {v}");}
   last=v;
  }
 }
}
RS
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 cargo test --offline --locked --target-dir "$stock_target" "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked --target-dir "$stock_target" "${flags[@]}" --bin capacity --manifest-path "$w/rust/Cargo.toml"
 env -i PATH=/nonexistent "$stock_target/$mode/capacity" >"$w/$mode"
 cmp "$w/go.out" "$w/$mode"
done
cp "$w/rust/src/ported/rules.rs" "$w/rules.correct.rs"
python3 - "$w/rust/src/ported/rules.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
replacement,n=re.subn(r'56, true',r'56, false',s)
assert n==2,n
p.write_text(replacement)
PY
cargo build --offline --locked --target-dir "$mutant_target" --bin capacity --manifest-path "$w/rust/Cargo.toml"
env -i PATH=/nonexistent "$mutant_target/debug/capacity" >"$w/mutant.out"
if cmp -s "$w/go.out" "$w/mutant.out";then exit 1;fi
cat >>"$w/go/rules.go" <<'GO'
type Unlifted struct{ Nested [][]int }
func Unsupported() []Unlifted {return []Unlifted{}}
GO
(cd "$w/go";go test -buildvcs=false "$goflag" -count=1 .)
if "$w/rusty" translate --source "$w/go" --package . --append-profile "$profile" --out "$w/no-deep" >"$w/diag" 2>&1;then exit 1;fi
grep -Fq 'non-scalar or named type: []int' "$w/diag"
test ! -e "$w/no-deep"
printf 'PASS: shared record slice fields, nil and spread semantics, %s exact Go capacity transitions per profile, wrong scan-class mutant and deep field refusal\n' "$(wc -l <"$w/go.out")"
