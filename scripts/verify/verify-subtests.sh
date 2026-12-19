#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/subtests\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package cases\n' >"$w/go/cases.go"
src="$w/go/cases_test.go"
native() { (cd "$w/go"; go test -buildvcs=false -count=1 -v .); }
translate() { "$w/rusty" translate --source "$w/go" --out "$w/$1"; }
rust() {
 local flags=()
 if [[ "$2" == release ]]; then flags=(--release); fi
 cargo test --offline --locked --manifest-path "$w/$1/Cargo.toml" "${flags[@]}" -- --nocapture
}
cat >"$src" <<'GO'
package cases
import("fmt";"reflect";"sort";"testing")
func caseName(s string) string { fmt.Println("NAME",s);return s }
func TestRows(t *testing.T){
 var nils []string
 if reflect.DeepEqual(nils,[]string{}) || !reflect.DeepEqual(nils,nils) {t.Fatal("nil versus empty")}
 if reflect.DeepEqual([]string{"\xff"},[]string{"\xfe"}) {t.Fatal("raw byte distinction")}
 shared := []string{"left","right"}
 visits:=0
 for _, row:=range []struct{name string; got,want []string}{
  {name:"nil",got:nil},
  {name:"empty",got:[]string{},want:[]string{}},
  {name:"copy",got:shared[1:],want:[]string{"right"}},
 }{
  ok:=t.Run(caseName(row.name),func(child *testing.T){
   visits++
   if !reflect.DeepEqual(row.got,row.want) {child.Errorf("got %q; want %q",row.got,row.want)}
   if len(row.got)==0 {return}
   if !child.Run("nested",func(t *testing.T){ v:=row.got; v[0]="changed" }) {child.Fatal("unexpected failure")}
  })
  if !ok {t.Fatal("child status")}
 }
 if visits!=3 || shared[1]!="changed" {t.Fatal("lost synchronous effect")}
 if sort.Search(4,func(i int)bool{return i>=2})!=2 {t.Fatal("ordinary Search rejected")}
}
GO
native >"$w/pass-go" 2>&1
translate pass
translate repeat
diff -ru "$w/pass" "$w/repeat"
cargo build --offline --locked --manifest-path "$w/pass/Cargo.toml"
for mode in debug release; do
 rust pass "$mode" >"$w/pass-$mode" 2>&1 || { cat "$w/pass-$mode"; exit 1; }
 cmp <(grep '^NAME ' "$w/pass-go") <(grep '^NAME ' "$w/pass-$mode")
 test "$(grep -c '^NAME ' "$w/pass-$mode")" -eq 3
done

cat >"$src" <<'GO'
package cases
import("fmt";"testing")
func fail(t *testing.T) {t.Helper();t.Fatalf("CHILD-FATAL %d", 17);fmt.Println("NEVER-A")}
func TestFailures(t *testing.T) {
 a:=t.Run("parent",func(child *testing.T){
  if child.Run("fatal-helper",func(t *testing.T){fail(t);fmt.Println("NEVER-B")}) {fmt.Println("NEVER-C")}
  fmt.Println("CONTINUED-PARENT")
 })
 b:=t.Run("plain",func(t *testing.T){t.Fatal("PLAIN-FATAL");fmt.Println("NEVER-D")})
 c:=t.Run("error",func(t *testing.T){t.Errorf("VALUES %q",[]string{"a b","\xff"});fmt.Println("CONTINUED-ERROR")})
 d:=t.Run("last",func(t *testing.T){fmt.Println("SIBLING")})
 fmt.Println("RESULTS",a,b,c,d)
}
GO
if native >"$w/fail-go" 2>&1;then exit 1;fi
translate fail
for mode in debug release;do
 if rust fail "$mode" >"$w/fail-$mode" 2>&1;then exit 1;fi
done
for f in "$w/fail-go" "$w/fail-debug" "$w/fail-release";do
 grep -Fq 'CHILD-FATAL 17' "$f"
 grep -Fq 'PLAIN-FATAL' "$f"
 grep -Fq 'VALUES ["a b" "\xff"]' "$f"
 grep -q 'CONTINUED-PARENT' "$f"
 grep -q 'CONTINUED-ERROR' "$f"
 grep -q 'SIBLING' "$f"
 grep -q 'RESULTS false false false true' "$f"
 if grep -q 'NEVER-' "$f";then exit 1;fi
done

# A user panic, even with the old fatal spelling, must not merely fail one child.
cat >"$src" <<'GO'
package cases
import("fmt";"testing")
func TestPanic(t *testing.T){
 t.Run("panic",func(t *testing.T){panic("Go test Fatalf")})
 fmt.Println("PANIC-WAS-SWALLOWED")
}
GO
if native >"$w/panic-go" 2>&1;then exit 1;fi
translate panics
for mode in debug release;do
 if rust panics "$mode" >"$w/panic-$mode" 2>&1;then exit 1;fi
done
for f in "$w/panic-go" "$w/panic-debug" "$w/panic-release";do
 grep -Fq 'Go test Fatalf' "$f"
 if grep -q 'PANIC-WAS-SWALLOWED' "$f";then exit 1;fi
done
# Stock Go calls the callback before loading x for Println; a direct Rust
# call would print 3 true instead of 4 true. No partial output is acceptable.
cat >"$src" <<'GO'
package cases
import("fmt";"testing")
func TestOrder(t *testing.T){
 x:=3
 fmt.Println("MIXED",x,t.Run("order",func(c *testing.T){x++}))
}
GO
native >"$w/order" 2>&1
grep -Fxq 'MIXED 4 true' "$w/order"
if translate reject-order >"$w/order-reject" 2>&1;then exit 1;fi
grep -q 'store the Run result separately' "$w/order-reject"
test ! -e "$w/reject-order"

# A standalone return inside the Search predicate does not sequence the
# outer addition. Stock Go loads x after the Run, while Rust would load it
# before Search and wrongly pass the test. Nested Run-in-Run above still passes.
cat >"$src" <<'GO'
package cases
import("sort";"testing")
func TestNestedOrder(t *testing.T) {
 x:=3
 if x+sort.Search(1,func(i int)bool{
  return t.Run("order",func(c *testing.T){x++})
 })!=3{t.Fatal("SEARCH-ORDER")}
}
GO
if native >"$w/search-order" 2>&1;then exit 1;fi
grep -Fq 'SEARCH-ORDER' "$w/search-order"
if translate reject-search-order >"$w/search-reject" 2>&1;then exit 1;fi
grep -Fq 'testing.T.Run inside a non-Run callback is not lowered' "$w/search-reject"
test ! -e "$w/reject-search-order"

for tc in parallel capture indirect named wrapper;do
 case "$tc" in
 parallel) code='t.Run("par",func(c *testing.T){c.Parallel()})' ;;
 capture) code='t.Run("bad",func(c *testing.T){t.Helper()})' ;;
 indirect) code='helper:=func(){t.Helper()};t.Run("bad",func(c *testing.T){helper()})' ;;
 named) code='helper:=func(c *testing.T){c.Helper()};t.Run("bad",helper)' ;;
 wrapper) code='helper:=func(){t.Run("child",func(c *testing.T){c.Helper()})};helper()' ;;
 esac
 printf 'package cases\nimport "testing"\nfunc TestNo(t *testing.T){%s}\n' "$code" >"$src"
 native >"$w/reject-go" 2>&1
 if translate "reject-$tc" >"$w/reject" 2>&1;then exit 1;fi
 grep -q '"code":"unsupported"' "$w/reject"
 test ! -e "$w/reject-$tc"
done
echo 'PASS: synchronous Run, nested typed failures, panic propagation, nil and quoted string slices, direct and callback sibling-order guards, and five unsupported controls'
