#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/plain-diagnostics\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package diagnostic\n' >"$w/go/plain.go"
src="$w/go/plain_test.go"
native() { (cd "$w/go"; go test -buildvcs=false -count=1 -v .); }
translate() { "$w/rusty" translate --source "$w/go" --out "$w/$1"; }
rust() {
 local opts=()
 if [[ $2 == release ]]; then opts=(--release); fi
 cargo test --offline --locked --manifest-path "$w/$1/Cargo.toml" "${opts[@]}" -- --test-threads=1 --nocapture
}
cat >"$src" <<'GO'
package diagnostic
import "testing"
func TestRecords(t *testing.T) {
 type record struct{text string; at int; found bool}
 original:=record{"stingray",3,true}
 saved:=original
 original.at=9
 rows:=[]record{saved,original}
 sum:=0
 for _, r:=range rows {
  before:=r
  r.at=-3
  sum+=before.at
 }
 if sum!=12 || saved.at!=3 || original.at!=9 || !saved.found {t.Fatal("record copied by reference")}
 {
  type record struct{different string}
  shadow:=record{"shadowed"}
  if shadow.different!="shadowed" {t.Fatal("local record shadowing")}
 }
 if saved.text!="stingray" {t.Fatal("wrong outer record")}
}
GO
native >"$w/valid-go" 2>&1
translate valid
translate again
diff -ru "$w/valid" "$w/again"
for mode in debug release;do
 rust valid "$mode" >"$w/valid-$mode" 2>&1 || { cat "$w/valid-$mode"; exit 1; }
 grep -Fq '1 passed; 0 failed' "$w/valid-$mode"
done

cat >"$src" <<'GO'
package diagnostic
import ("errors";"fmt";"testing")
func label() string {fmt.Println("FIRST EVALUATED");return "Read failed"}
func report() error {fmt.Println("SECOND EVALUATED");return errors.New("raw \xff error")}
func fail(t *testing.T) {t.Helper();t.Fatal(label(),report());fmt.Println("NEVER-FATAL-HELPER")}
func TestMixed(t *testing.T) {
 a:=t.Run("fatal",func(t *testing.T){fail(t);fmt.Println("NEVER-FATAL-CHILD")})
 b:=t.Run("record",func(t *testing.T){
  type placement struct { note string; at int; good bool }
  examples:=[]placement{{"zero",-1,false},{"odd \xfe offset",7,true}}
  for _, e:=range examples {t.Error("Decoder failed for",e)}
  var err error
  t.Error("NIL",nil,err,error(nil))
  fmt.Println("RECORD CONTINUED")
  return
 })
 c:=t.Run("last",func(t *testing.T){fmt.Println("SIBLING ARRIVED")})
 fmt.Println("STATUSES",a,b,c)
}
GO
if native >"$w/mixed-go" 2>&1;then exit 1;fi
translate mixed
for mode in debug release;do
 if rust mixed "$mode" >"$w/mixed-$mode" 2>&1;then exit 1;fi
 grep -Fq '0 passed; 1 failed' "$w/mixed-$mode"
done
for f in "$w/mixed-go" "$w/mixed-debug" "$w/mixed-release";do
 LC_ALL=C grep -aFq "$(printf 'Read failed raw \377 error')" "$f"
 LC_ALL=C grep -aFq "$(printf 'Decoder failed for {odd \376 offset 7 true}')" "$f"
 grep -aFq 'Decoder failed for {zero -1 false}' "$f"
 grep -aFq 'NIL <nil> <nil> <nil>' "$f"
 grep -aFq 'RECORD CONTINUED' "$f"
 grep -aFq 'SIBLING ARRIVED' "$f"
 grep -aFq 'STATUSES false false true' "$f"
 test "$(LC_ALL=C grep -aoE '(FIRST|SECOND) EVALUATED' "$f")" = $'FIRST EVALUATED\nSECOND EVALUATED'
 if grep -aFq 'NEVER-FATAL' "$f";then exit 1;fi
done

cat >"$src" <<'GO'
package diagnostic
import ("fmt";"testing")
func effect() int {fmt.Println("AFTER OPERAND TEXT, BEFORE GO TRAP");return 1}
func TestOrder(t *testing.T) {
 z:=0
 t.Error("unsequenced",3/z,effect())
}
GO
if native >"$w/order-go" 2>&1;then exit 1;fi
grep -Fq 'AFTER OPERAND TEXT, BEFORE GO TRAP' "$w/order-go"
grep -Fq 'integer divide by zero' "$w/order-go"
if translate mixed-trap >"$w/trap-reject" 2>&1;then exit 1;fi
grep -Fq 'separate calls from potentially trapping operands' "$w/trap-reject"
test ! -e "$w/mixed-trap"

cat >"$src" <<'GO'
package diagnostic
import "testing"
type printable struct{n int}
func (p printable) String() string {return "custom"}
func TestMethod(t *testing.T) {t.Error("A",printable{4})}
GO
if native >"$w/method-go" 2>&1;then exit 1;fi
grep -Fq 'A custom' "$w/method-go"
if translate method >"$w/method-reject" 2>&1;then exit 1;fi
grep -Fq 'method-free flat records' "$w/method-reject"
test ! -e "$w/method"

cat >"$src" <<'GO'
package diagnostic
import "testing"
func TestCompound(t *testing.T) {
 type unsupported struct { data []byte }
 v:=unsupported{data:[]byte{1}}
 t.Error("A",v)
}
GO
if native >"$w/compound-go" 2>&1;then exit 1;fi
grep -Fq 'A {[1]}' "$w/compound-go"
if translate compound >"$w/compound-reject" 2>&1;then exit 1;fi
grep -Fq 'local test types require a method-free flat scalar struct' "$w/compound-reject"
test ! -e "$w/compound"

echo 'PASS: local record copies and shadowing; native Go wording and argument order for mixed Fatal/Error; typed failure scope and three refusal controls'
