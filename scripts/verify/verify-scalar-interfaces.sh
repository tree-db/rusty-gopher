#!/usr/bin/env bash
# Test general scalar method interfaces, shared pointers and operation order.
set -euo pipefail
cd "$(dirname "$0")/../.."
repo=$PWD
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$scratch/target"
test "$(go env GOVERSION)" = go1.26.3
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
translate() {
    "$scratch/go2rust" translate --source "$1" --package . --tests omit \
        --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
translate "$repo/fixtures/scalar-interfaces" "$scratch/native"
(cd fixtures/scalar-interfaces && go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./cmd/observe) >"$scratch/go.log"
grep -Fqx 'invoke 0 true 0 true 34' "$scratch/go.log"
grep -Fqx 'invoke 1 false -4 false 34' "$scratch/go.log"
grep -Fqx 'invoke 2 false 104 false 34' "$scratch/go.log"
grep -Fqx 'float 4022000000000000 401c000000000000 4035000000000000 7ff0000000000000 7' "$scratch/go.log"
mkdir -p "$scratch/native/src/bin" "$scratch/tools"
mod=$(sed -nE 's/^.*pub mod (p_[0-9a-f]+);$/\1/p' "$scratch/native/src/lib.rs")
test -n "$mod"
sed "s/MODULE_SLOT/$mod/" fixtures/scalar-interfaces/observe.rs.in >"$scratch/native/src/bin/observe.rs"
python3 - "$scratch/native/go2rust-scalar-interfaces.json" <<'PY'
import json,sys
x=json.load(open(sys.argv[1]))
assert len(x)==1
assert set(x[0]['pointer_variants'])=={'*example.invalid/scalariface.Plus','*example.invalid/scalariface.Twice'}
assert set(x[0]['methods'])=={'Step(int) int','Value() int'}
PY
for tool in cargo rustc cc as ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
! PATH="$scratch/tools" command -v go
run_rust() {
    PATH="$scratch/tools" RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet \
        --manifest-path "$scratch/native/Cargo.toml" "$@" --bin observe
}
run_rust >"$scratch/debug.log"
run_rust --release >"$scratch/release.log"
cmp "$scratch/go.log" "$scratch/debug.log"
cmp "$scratch/go.log" "$scratch/release.log"
# Substitute only the target for one real dynamic call. The original tagged
# variant shape stays valid, so the failure cannot be a compilation failure.
dispatch="$scratch/native/src/go_scalar_iface.rs"
sed 's/::g_Step(p.clone(), a0)/::g_Value(p.clone())/g' "$dispatch" >"$scratch/dispatch-mutant.rs"
dispatch_cmp=0
cmp -s "$dispatch" "$scratch/dispatch-mutant.rs" || dispatch_cmp=$?
if [ "$dispatch_cmp" -ne 1 ]; then
    echo "dispatch mutation must change the generated source (cmp exit $dispatch_cmp)" >&2
    exit 1
fi
mv "$scratch/dispatch-mutant.rs" "$dispatch"
run_rust >"$scratch/wrong-target.log"
dispatch_cmp=0
cmp -s "$scratch/go.log" "$scratch/wrong-target.log" || dispatch_cmp=$?
if [ "$dispatch_cmp" -ne 1 ]; then
    echo "dispatch mutant must change parity (cmp exit $dispatch_cmp)" >&2
    exit 1
fi
reject() {
    local name=$1 expected=$2
    mkdir -p "$scratch/$name"
    printf 'module example.invalid/%s\n\ngo 1.26.3\n' "$name" >"$scratch/$name/go.mod"
    cat >"$scratch/$name/p.go"
    (cd "$scratch/$name" && go test -p 1 -gcflags=all=-d=variablemakethreshold=0 >/dev/null)
    if translate "$scratch/$name" "$scratch/$name-out" >"$scratch/$name.log" 2>&1; then
        echo "unexpected admission $name" >&2;exit 1
    fi
    grep -Fq "$expected" "$scratch/$name.log"
    test ! -e "$scratch/$name-out"
}
reject non_scalar 'type declaration is not a struct' <<'GO'
package f
type I interface{ Set([]byte) }
GO
reject value_receiver 'needs an exact direct pointer method' <<'GO'
package f
type I interface{ Get() int }
type V struct {n int}
func (v V) Get() int {return v.n}
func F(v *V) I {return v}
GO
reject retain_record 'retaining a scalar interface in a record field' <<'GO'
package f
type I interface{ Get() int }
type V struct{ Retained I }
GO
reject retain_impl 'cannot retain a pointer, interface, or aggregate field' <<'GO'
package f
type I interface{ Get() int }
type V struct{ data []int }
func (v *V) Get() int {return len(v.data)}
func F(v *V) I {return v}
GO
reject compare_dynamic 'scalar interface comparison is only with nil' <<'GO'
package f
type I interface{ Get() int }
func F(a,b I) bool {return a==b}
GO
reject tuple_box 'tuple conversion to a scalar interface requires separate assignments' <<'GO'
package f
type I interface{ Get() int }
type V struct{ n int }
func(v *V) Get()int{return v.n}
func v()(*V,int){return &V{},1}
func F()(I,int){return v()}
GO
reject unordered 'scalar interface sibling expressions mix calls' <<'GO'
package f
type I interface{ Get() int }
func F(v I, d int)(int,int){return 1/d,v.Get()}
GO
reject capacity_iface 'unmodeled slice capacity in a graph using closed scalar interfaces' <<'GO'
package f
type I interface{ Get() int }
type V struct{ n int }
func(v *V) Get()int{return v.n}
func F(s string)(I,[]byte){return &V{},[]byte(s)}
GO
reject capacity_float 'unmodeled slice capacity in a graph using binary64 pointer field updates' <<'GO'
package f
type V struct{ n float64 }
func F(v *V,s string)[]byte{v.n+=1;return []byte(s)}
GO
for n in helper_scalar helper_float; do
    mkdir -p "$scratch/$n"
    cat >"$scratch/$n/oracle_test.go" <<'GO'
package f
import "testing"
func TestGoEvaluatesCall(t *testing.T) {
    trace:=[]int{0}
    defer func(){if recover()==nil || trace[0]!=8 {t.Fatalf("pinned order trace=%d",trace[0])}}()
    F(0,trace)
}
GO
done
reject helper_scalar 'scalar-interface or binary64 field-update graph mixes calls' <<'GO'
package f
type I interface{Step(int)int}
type A struct{v int}
func(a *A) Step(n int)int{a.v+=n;return a.v}
func mark(t []int)int{t[0]=8;return 1}
func helper(t []int)int{var v I=&A{};return v.Step(mark(t))}
func F(d int,t []int)(int,int){return 1/d,helper(t)}
GO
reject helper_float 'scalar-interface or binary64 field-update graph mixes calls' <<'GO'
package f
type A struct{v float64}
func mark(t []int) float64{t[0]=8;return 1.0}
func helper(t []int)int{a:=&A{};a.v+=mark(t);return 1}
func F(d int,t []int)(int,int){return 1/d,helper(t)}
GO
grep -Fqx 'sequenced true 34' "$scratch/go.log"
echo "PASS: $(wc -l < "$scratch/go.log") observations per Go-free native profile, one detected wrong dynamic method, and 11 valid-Go scope refusals"
