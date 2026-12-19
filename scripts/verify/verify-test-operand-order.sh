#!/usr/bin/env bash
# Exact Go test diagnostic and packet evaluation-order regressions.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOAMD64=v1
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
export RUSTFLAGS=-Awarnings
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$d";go build -buildvcs=false -trimpath -o "$w/compiler" .)
mkdir -p "$w/go" "$w/empty"
printf 'module example.org/test-operand-order\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package packet\n' >"$w/go/package.go"
src="$w/go/packet_test.go"
native() { (cd "$w/go";go test -buildvcs=false -vet=off -count=1 -v .); }
translate() { "$w/compiler" translate --source "$w/go" --package . --postprocess none --out "$w/$1"; }

fixture() {
    local mode=$1
    printf 'package packet\n' >"$src"
    case "$mode" in
      packing|nested|indexing|shift) printf 'import ("fmt";"testing")\n' >>"$src";;
      *) printf 'import "testing"\n' >>"$src";;
    esac
    case "$mode" in
    fatal) cat >>"$src" <<'GO'
func equal(t *testing.T, f string, v ...any) bool {return v[0]==v[1]}
func stop(t *testing.T, f string, v ...any) bool {t.Fatal("STOP-WAS-CALLED");return true}
func TestProbe(t *testing.T) {d:=0;_=equal(t,"%v %v",1/d,stop(t,""))}
GO
    ;;
    packing) cat >>"$src" <<'GO'
func report(t *testing.T, f string, v ...any) {t.Errorf(f,v...)}
func effect() int {fmt.Println("EFFECT-BEFORE-DIVIDE");return 1}
func TestProbe(t *testing.T){d:=0;report(t,"%v %v",3/d,effect())}
GO
    ;;
    nested) cat >>"$src" <<'GO'
func report(t *testing.T, f string, v ...any) {t.Errorf(f,v...)}
func sum(x,y int) int {return x+y}
func effect() int {fmt.Println("EFFECT-BEFORE-DIVIDE");return 1}
func TestProbe(t *testing.T){d:=0;report(t,"%v",sum(3/d,effect()))}
GO
    ;;
    indexing) cat >>"$src" <<'GO'
func nextIndex() int {fmt.Println("EFFECT-BEFORE-INDEX");return 0}
func equal(t *testing.T, f string,v ...any) bool {i:=9;return v[i]==v[nextIndex()]}
func TestProbe(t *testing.T) {_=equal(t,"%v %v",4,4)}
GO
    ;;
    pureindex) cat >>"$src" <<'GO'
//go:noinline
func nextIndex(z int) int {return 1/z}
func equal(t *testing.T, f string,v ...any) bool {i:=9;d:=0;return v[i]==v[nextIndex(d)]}
func TestProbe(t *testing.T) {_=equal(t,"%v %v",4,4)}
GO
    ;;
    shift) cat >>"$src" <<'GO'
func effect() int {fmt.Println("EFFECT-BEFORE-SHIFT");return 1}
func TestProbe(t *testing.T){n:=-1;t.Error("SHIFT",1<<n,effect())}
GO
    ;;
    field) cat >>"$src" <<'GO'
type row struct{x int}
func change(r *row)int {r.x=2;return 0}
func TestProbe(t *testing.T){r:=row{1};t.Error("FIELD",r.x,change(&r))}
GO
    ;;
    esac
}

for mode in fatal packing nested indexing pureindex shift field; do
    fixture "$mode"
    if native >"$w/$mode.go" 2>&1; then
      echo "unexpected Go test pass: $mode" >&2;exit 1
    fi
    case "$mode" in
      fatal) grep -Fq 'STOP-WAS-CALLED' "$w/$mode.go"
             if grep -Fq 'integer divide by zero' "$w/$mode.go";then exit 1;fi
             reason='test packet arguments mix calls' ;;
      packing|nested) grep -Fq 'EFFECT-BEFORE-DIVIDE' "$w/$mode.go"
                      grep -Fq 'integer divide by zero' "$w/$mode.go"
                      reason='test packet arguments mix calls' ;;
      indexing) grep -Fq 'EFFECT-BEFORE-INDEX' "$w/$mode.go"
                grep -Fq 'index out of range' "$w/$mode.go"
                reason='read from sibling calls' ;;
      pureindex) grep -Fq 'integer divide by zero' "$w/$mode.go"
                 if grep -Fq 'index out of range' "$w/$mode.go";then exit 1;fi
                 reason='test packet comparison mixes calls' ;;
      shift) grep -Fq 'EFFECT-BEFORE-SHIFT' "$w/$mode.go"
             grep -Fq 'negative shift amount' "$w/$mode.go"
             reason='potentially trapping operands in test diagnostics' ;;
      field) grep -Fq 'FIELD 2 0' "$w/$mode.go"
             reason='read from sibling calls' ;;
    esac
    if translate "$mode" >"$w/$mode.translate" 2>&1; then
      echo "unresolved Go ordering accepted: $mode" >&2;exit 1
    fi
    grep -Fq "$reason" "$w/$mode.translate" || { cat "$w/$mode.translate" >&2;exit 1; }
    test ! -e "$w/$mode"
done

cat >"$src" <<'GO'
package packet
import ("fmt";"testing")
func effect(label string) int {fmt.Println("CALL",label);return 1}
func number(v int) int { fmt.Println("CALL single");return v }
func report(t *testing.T, f string, v ...any) {t.Errorf(f,v...)}
func equal(t *testing.T, f string,v ...any) bool {
    return v[len(v)-2]==v[len(v)-1] && v[0]==v[1]
}
type row struct{x int}
func change(r *row)int {r.x=2;return 0}
func TestSafe(t *testing.T){
    n:=uint(2)
    x:=3
    d:=2
    t.Error("UNSIGNED",x<<n,effect("unsigned"))
    t.Error("CONSTANT",x<<2,effect("constant"))
    report(t,"PACKET %v %v",effect("first"),effect("second"))
    t.Error("SINGLE",number(12/d))
    r:=row{1}
    changed:=change(&r)
    t.Error("FIELD STAGED",r.x,changed)
    fmt.Println("EQUALITY",equal(t,"%v %v",2,2))
}
GO
if native >"$w/safe.go" 2>&1;then exit 1;fi
translate safe
for mode in debug release; do
    opt=()
    if [[ $mode == release ]]; then opt=(--release); fi
    if (cd "$w/empty";cargo test --quiet --offline --locked --manifest-path "$w/safe/Cargo.toml" "${opt[@]}" -- --nocapture --test-threads=1) >"$w/safe.$mode" 2>&1; then exit 1;fi
    grep -Fq '0 passed; 1 failed' "$w/safe.$mode"
done
for log in "$w/safe.go" "$w/safe.debug" "$w/safe.release"; do
    for result in 'UNSIGNED 12 1' 'CONSTANT 12 1' 'PACKET 1 1' 'SINGLE 6' 'FIELD STAGED 2 0' 'EQUALITY true'; do
      grep -Fq "$result" "$log" || { cat "$log" >&2; exit 1; }
    done
    grep -aoE 'CALL (unsigned|constant|first|second|single)' "$log" > "$w/calls"
    printf 'CALL unsigned\nCALL constant\nCALL first\nCALL second\nCALL single\n' | cmp - "$w/calls"
done
# A direct pointer receiver may be nil, but evaluating the selector does not
# dereference it. A callback used as the method's argument executes first;
# a later sibling call must not execute if the actual method body traps.
cat >"$src" <<'GO'
package packet
import ("fmt";"testing")
type row struct{x int}
func (p *row) take(x int) int {return p.x+x}
func effect(label string) int {fmt.Println(label);return 2}
func report(t *testing.T, f string, v ...any) {t.Errorf(f,v...)}
func TestNilPointerMethod(t *testing.T){
    var p *row
    report(t,"%v %v",p.take(effect("DIRECT-ARG-EVALUATED")),effect("LATE-ARG-EVALUATED"))
}
GO
if native >"$w/method.go" 2>&1;then exit 1;fi
translate method
for mode in debug release; do
    opt=()
    if [[ $mode == release ]]; then opt=(--release); fi
    if (cd "$w/empty";cargo test --quiet --offline --locked --manifest-path "$w/method/Cargo.toml" "${opt[@]}" -- --nocapture --test-threads=1) >"$w/method.$mode" 2>&1; then exit 1;fi
done
for log in "$w/method.go" "$w/method.debug" "$w/method.release"; do
    grep -Fq 'DIRECT-ARG-EVALUATED' "$log"
    grep -Eiq 'nil( Go)? pointer' "$log"
    if grep -Fq 'LATE-ARG-EVALUATED' "$log"; then exit 1; fi
done

# A value method invoked through a nil pointer still requires an actual
# implicit dereference; do not silently treat it as the direct-pointer case.
cat >"$src" <<'GO'
package packet
import ("fmt";"testing")
type row struct{x int}
func (p row) get() int {return p.x}
func other() int {fmt.Println("OTHER-EFFECT");return 0}
func report(t *testing.T, f string, v ...any) {t.Errorf(f,v...)}
func TestValueMethod(t *testing.T){
    var p *row
    report(t,"%v %v",p.get(),other())
}
GO
if native >"$w/value.go" 2>&1;then exit 1;fi
grep -Fiq 'nil pointer' "$w/value.go"
if translate value >"$w/value.translate" 2>&1;then exit 1;fi
grep -Fq 'test packet arguments mix calls' "$w/value.translate"
test ! -e "$w/value"
echo 'PASS: pinned Go trap/alias refusals; ordinary packet effects, direct pointer method ordering, and safe unsigned/constant shifts match in Rust debug/release'
