#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION)" = go1.26.3
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"; printf 'module example.org/switch-flow\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/ops.go" <<'GO'
package flow
func tick(trace []int, slot, value int) int {
 trace[slot]++
 return value
}
func dispatch(trace []int, n int) int {
 v:=0
 switch tag:=tick(trace,0,n);tag {
 case tick(trace,1,1),tick(trace,2,2):
  v+=2
  fallthrough
 default:
  v+=6
  fallthrough
 case tick(trace,3,3):
  v+=10
 case tick(trace,4,4):
  v+=20
  break
 }
 return v
}
func noDefault(n int) int {
 v:=0
 switch n {
 case 1:
  v+=1
  fallthrough;;
 case 2:
  v+=2
 }
 return v
}
func scoped(n int) int {
 v,out:=20,0
 switch n {
 case 0:
  v:=5
  out+=v
  fallthrough
 default:
  out+=v
 }
 return out
}
func guard(n int) int {
 v:=0
 switch {
 case n==0:
  v+=1
  fallthrough
 case n==2:
  v+=2
 default:
  v+=4
 }
 return v
}
func loop() int {
 out:=0
 for i:=0;i<3;i++ {
  switch i {
  case 0: out+=1;fallthrough
  case 1: out+=10;continue
  case 2: fallthrough
  default: out+=100;break
  }
  out+=1000
 }
 return out
}
func nested(n int) int {
 out:=0
 switch n {
 case 0:
  switch n {case 0: out+=3;fallthrough;default:out+=1;break}
  out+=20
  fallthrough
 default:
  out+=40
 }
 return out
}
func terminal(s string) int {
 switch s {
 case "a":fallthrough
 default:return 79
 }
}
func compound(n,divisor int64)(int64,int64) {
 q,r:=n,n
 q/=divisor
 r%=divisor
 return q,r
}
GO
cat >"$w/go/ops_test.go" <<'GO'
package flow
import "testing"
func check(t *testing.T,n,want,mask int) {
 trace:=make([]int,5)
 v:=dispatch(trace,n)
 got:=trace[0]+10*trace[1]+100*trace[2]+1000*trace[3]+10000*trace[4]
 if v!=want || got!=mask { t.Errorf("dispatch mismatch n=%d val=%d trace=%d",n,v,got) }
}
func TestFlow(t *testing.T) {
 check(t,1,18,11)
 check(t,2,18,111)
 check(t,3,10,1111)
 check(t,4,20,11111)
 check(t,99,16,11111)
 if noDefault(1)!=3 || noDefault(2)!=2 || noDefault(3)!=0 {t.Fatalf("no-default fallthrough")}
 if scoped(0)!=25 || scoped(1)!=20 {t.Fatalf("lexical case scope")}
 if guard(0)!=3 || guard(2)!=2 || guard(1)!=4 {t.Fatalf("tagless switch")}
 if loop()!=1121 {t.Fatalf("break and continue follow the enclosing target")}
 if nested(0)!=64 || nested(1)!=40 {t.Fatalf("nested switch")}
 if terminal("a")!=79 || terminal("else")!=79 {t.Fatalf("terminal switch")}
}
func TestIntegerCompound(t *testing.T) {
 q,r:=compound(-9223372036854775808,-1)
 if q!=-9223372036854775808||r!=0{t.Fatalf("signed integer overflow edge")}
 q,r=compound(-7,3)
 if q!=-2||r!=-1{t.Fatalf("signed quotient/remainder")}
 q,r=compound(7,3)
 if q!=2||r!=1{t.Fatalf("positive quotient/remainder")}
}
GO
(cd "$w/go"; go test -buildvcs=false -count=1 .)
for out in rust repeat;do
 "$w/rusty" translate --source "$w/go" --package . --out "$w/$out"
done
diff -ru "$w/rust" "$w/repeat"
for mode in debug release; do
 flags=(); if [[ "$mode" = release ]]; then flags=(--release);fi
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml"
done
# A superficially plausible dispatch executes only the chosen body rather
# than continuing into case 2. The test must detect that in native Rust.
python3 - "$w/repeat/src/ported/ops.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text(); old='if _g_switch_entry <= 2 {'
assert old in s
p.write_text(s.replace(old,'if _g_switch_entry == 2 {',1))
PY
if cargo test --offline --locked --lib --manifest-path "$w/repeat/Cargo.toml" >"$w/mutant" 2>&1; then exit 1;fi
grep -Fq 'dispatch mismatch' "$w/mutant"
# Type switches are deliberately not treated as expression switches.
cat >>"$w/go/ops.go" <<'GO'
func TypeDispatch() int {
 switch v:=any(4).(type) {case int: return v;default: return -1}
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
if "$w/rusty" translate --source "$w/go" --package . --out "$w/no-type-switch" >"$w/diag" 2>&1; then exit 1;fi
grep -Eq 'statement \*ast.TypeSwitchStmt|type switches require the supported Go scalar error subset' "$w/diag"
test ! -e "$w/no-type-switch"
# Unchanged ASCII85 now has its own acceptance and streaming replay; do not
# encode the historical io.Writer/variadic-helper refusal here.
echo 'PASS: switch fallthrough and local integer division/remainder, with mutation and general-interface refusal'
