#!/usr/bin/env bash
# Check Go declaration ownership and the exact generated module scopes.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
prior=${1:-}; if [[ -n $prior ]]; then prior=$(realpath "$prior"); fi
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
test "$(go env GOVERSION)" = go1.26.3
g=${SCALAR_TEST_METHOD_COMPILER:-"$w/gopher"}
if [[ -z ${SCALAR_TEST_METHOD_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$g" .)
fi
module() {
 mkdir "$w/$1"
 printf 'module example.org/methodscope\ngo 1.26.3\n' >"$w/$1/go.mod"
}
translate() {
 "$1" translate --source "$w/$2" --package . --tests "$4" --postprocess none --out "$w/$3"
}
go_pass() {
 (cd "$w/$1"; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/go.log"
 grep -Fq -- '--- PASS: TestGet' "$w/go.log"
}
denied() {
 local id=$1 method=$2
 go_pass "$id"
 if [[ -n $prior ]]; then
  translate "$prior" "$id" "before-$id" include
  grep -Fxq 'pub mod go_scalar_iface;' "$w/before-$id/src/lib.rs"
  grep -Fq "::g_V::g_$method(p.clone())" "$w/before-$id/src/go_scalar_iface.rs"
  grep -Fq "pub fn g_$method(" "$w/before-$id/src/ported/impl_test.rs"
  grep -Ehq '^#\[cfg\(test\)\] #\[path=.*impl_test.rs' "$w/before-$id"/src/groups/*/mod.rs
 fi
 if translate "$g" "$id" "denied-$id" include >"$w/diag" 2>&1;then
  echo "accepted test-only method $method in the shared dispatch" >&2;exit 1
 fi
 grep -Fq "scalar interface box requires a production-defined pointer method for $method" "$w/diag" || { cat "$w/diag";exit 1; }
 test ! -e "$w/denied-$id"
}
module direct_method
cat >"$w/direct_method/core.go" <<'GO'
package probe
type I interface{Get()int}
type V struct{N int}
GO
cat >"$w/direct_method/impl_test.go" <<'GO'
package probe
func(v *V) Get()int{return v.N}
GO
cat >"$w/direct_method/use_test.go" <<'GO'
package probe
import "testing"
func TestGet(t *testing.T){
 var v I = &V{N:5}
 alias:=v
 if alias.Get()!=5 {t.Fatal("dispatch")}
}
GO
denied direct_method Get
translate "$g" direct_method omitted omit
grep -Fq '"pointer_variants": []' "$w/omitted/go2rust-scalar-interfaces.json"
test ! -e "$w/omitted/src/ported/impl_test.rs"
# A direct test-only method call does not enter the shared dispatch.
cp -a "$w/direct_method" "$w/concrete"
sed -i 's/var v I = /v:=/' "$w/concrete/use_test.go"
go_pass concrete
translate "$g" concrete concrete-ported include
grep -Fq '"pointer_variants": []' "$w/concrete-ported/go2rust-scalar-interfaces.json"

module several_methods
cat >"$w/several_methods/core.go" <<'GO'
package probe
type I interface{Get()int; Value()int}
type V struct{N int}
func(v *V) Get()int{return v.N}
GO
cat >"$w/several_methods/impl_test.go" <<'GO'
package probe
//line definitions.go:13
func(v *V) Value()int{return v.N+1}
GO
cat >"$w/several_methods/use_test.go" <<'GO'
package probe
import "testing"
func TestGet(t *testing.T){
 var v I = &V{N:5}
 alias:=v
 if alias.Get()!=5 || alias.Value()!=6 {t.Fatal("both slots")}
}
GO
denied several_methods Value

module production
mkdir "$w/production/contract"
cat >"$w/production/contract/iface.go" <<'GO'
package contract
type I interface{Get()int}
GO
cat >"$w/production/core.go" <<'GO'
package probe
import "example.org/methodscope/contract"
type V struct{N int}
func Read(i contract.I)int{return i.Get()}
GO
cat >"$w/production/impl.go" <<'GO'
package probe
func(v *V) Get()int{return v.N}
GO
cat >"$w/production/use_test.go" <<'GO'
package probe
import ("testing"; "example.org/methodscope/contract")
func TestGet(t *testing.T){
 var v contract.I = &V{N:7}
 alias:=v
 if Read(alias)!=7 {t.Fatal("production method boxed only by tests")}
}
GO
go_pass production
translate "$g" production production-ported include
grep -Fq 'pub fn g_Get' "$w/production-ported/src/ported/impl.rs"
grep -Ehq '^#\[path=.*ported/impl.rs' "$w/production-ported"/src/groups/*/mod.rs
grep -Fq 'g_V::g_Get(p.clone())' "$w/production-ported/src/go_scalar_iface.rs"
grep -Fq '*example.org/methodscope.V' "$w/production-ported/go2rust-scalar-interfaces.json"
echo 'PASS: Go-valid test-only slots refuse atomically, while direct test calls and production methods boxed only by tests retain correct emitted scopes'
