#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/test-callback\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/calc.go" <<'GO'
package calc
type answer struct {private int}
type measured struct {private float64}
type row[T any] struct {in int; out T}
func original(x int) answer {return answer{x+1}}
func wrong(x int) answer {return answer{2*x}}
GO
cat >"$w/go/calc_test.go" <<'GO'
package calc
import ("reflect"; "testing")
var rows=[]row[answer]{{1,answer{2}},{3,answer{4}},{5,answer{6}}}
func helper(t *testing.T, cases []row[answer], f func(int)answer) {
 t.Helper()
 for _,r:=range cases { if !reflect.DeepEqual(f(r.in),r.out) {t.Errorf("row %d mismatch %+v",r.in,r.out)} }
}
func Test1(t *testing.T){helper(t,rows,original)}
func TestEqual(t *testing.T){
 var z float64
 _ = z
 if reflect.DeepEqual(z/z,z/z){t.Errorf("NaN compared equal")}
 n:=measured{z/z};if reflect.DeepEqual(n,n){t.Errorf("record NaN compared equal")}
 if !reflect.DeepEqual(-z,z){t.Errorf("signed zeros differ")}
 if reflect.DeepEqual(answer{1},answer{2}){t.Errorf("private fields differ")}
 if reflect.DeepEqual("\xff","\xfe"){t.Errorf("raw bytes differ")}
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
"$w/rusty" translate --source "$w/go" --package . --out "$w/rust"
cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml"
sed -i 's/helper(t,rows,original)/helper(t,rows,wrong)/' "$w/go/calc_test.go"
if (cd "$w/go";go test -buildvcs=false -count=1 .) >"$w/go-bad" 2>&1; then exit 1; fi
"$w/rusty" translate --source "$w/go" --package . --out "$w/bad-callback"
if cargo test --offline --locked --manifest-path "$w/bad-callback/Cargo.toml" >"$w/rust-bad" 2>&1;then exit 1;fi
for log in "$w/go-bad" "$w/rust-bad";do
 grep -q 'row 3 mismatch' "$log"
 grep -q 'row 5 mismatch' "$log"
 if grep -q 'row 1 mismatch' "$log";then exit 1;fi
done

# A current test may fail nonfatally and then return; a fatal helper must not
# continue either its own body or the caller, nor terminate sibling tests.
cat >"$w/go/calc_test.go" <<'GO'
package calc
import ("fmt";"testing")
func nonfatal(t *testing.T) {t.Errorf("STICKY-ERROR")}
func fatal(t *testing.T){t.Fatalf("FATAL-HELPER");fmt.Println("UNREACHABLE-IN-HELPER")}
func TestEarly(t *testing.T){nonfatal(t);nonfatal(t);return}
func TestFatal(t *testing.T){fatal(t);fmt.Println("UNREACHABLE-IN-CALLER")}
func TestSibling(t *testing.T){fmt.Println("SIBLING-RAN")}
GO
if (cd "$w/go";go test -buildvcs=false -count=1 -v .) >"$w/go-fatal" 2>&1;then exit 1;fi
"$w/rusty" translate --source "$w/go" --package . --out "$w/fatal"
if cargo test --offline --locked --manifest-path "$w/fatal/Cargo.toml" -- --nocapture >"$w/rust-fatal" 2>&1;then exit 1;fi
for log in "$w/go-fatal" "$w/rust-fatal";do
 test "$(grep -c 'STICKY-ERROR' "$log")" -eq 2
 grep -q 'FATAL-HELPER' "$log"
 grep -q 'SIBLING-RAN' "$log"
 if grep -q 'UNREACHABLE-' "$log";then exit 1;fi
done

mkdir "$w/negative"
printf 'module example.org/test-callback-refuse\ngo 1.26.0\n' >"$w/negative/go.mod"
printf 'package example\n' >"$w/negative/main.go"
for c in production tuple pointer distinct stringer stale nil escape root header;do
 rm -f "$w/negative/root_test.go"
 printf 'package example\n' >"$w/negative/main.go"
 case "$c" in
 production) printf 'package example\nimport "reflect";func F()bool{return reflect.DeepEqual(1,1)}\n' >"$w/negative/main.go" ;;
 tuple) src='import("testing";"reflect");func pair()(int,int){return 1,1};func TestA(t *testing.T){_=reflect.DeepEqual(pair())}' ;;
 pointer) src='import("testing";"reflect");func TestA(t *testing.T){x:=0;_=reflect.DeepEqual(&x,&x)}' ;;
 distinct) src='import("testing";"reflect");func TestA(t *testing.T){_=reflect.DeepEqual(int8(1),1)}' ;;
 stringer) src='import("testing";"fmt");type x struct{Y int};func(x)String()string{fmt.Println("side effect");return "custom"};func TestA(t *testing.T){t.Errorf("%+v",x{1})}' ;;
 stale) src='import("testing");func helper(t *testing.T){t.Helper()};func TestA(t *testing.T){u:=t;helper(u)}' ;;
 nil) src='import("testing");func helper(t *testing.T,f func(int)int){_=f(1)};func TestA(t *testing.T){helper(t,nil)}' ;;
 escape) src='import("testing");func helper(t *testing.T,f func(int)int){u:=f;_=u(1)};func identity(x int)int{return x};func TestA(t *testing.T){helper(t,identity)}' ;;
 root) src='import("testing");func TestA(t *testing.T){};func TestB(t *testing.T){TestA(t)}' ;;
 header) src='import "testing";type TT = *testing.T;func TestA(t TT){}' ;;
 esac
 if [[ "$c" != production ]];then printf 'package example\n%s\n' "$src" >"$w/negative/root_test.go";fi
 if [[ "$c" != header ]];then (cd "$w/negative";go test -buildvcs=false -run '^$' .);fi
 if "$w/rusty" translate --source "$w/negative" --out "$w/neg-$c" >"$w/$c" 2>&1;then exit 1;fi
 grep -q '"code":"unsupported"' "$w/$c"
 test ! -e "$w/neg-$c"
done
# Native Go runs these inferred and explicit nested calls. Until the
# specialization pass handles generic bodies, reject instead of emitting an
# undefined Rust helper symbol and leaving a partial workspace.
for call in 'inner(t,x)' 'inner[T](t,x)'; do
 cat >"$w/negative/root_test.go" <<GO
package example
import "testing"
func inner[T ~int](t *testing.T, x T) { if x != 7 { t.Fatal("bad value") } }
func outer[T ~int](t *testing.T, x T) { $call }
func TestNested(t *testing.T) { outer(t, 7) }
GO
 (cd "$w/negative"; go test -buildvcs=false -count=1 -run '^TestNested$' .)
 if "$w/rusty" translate --source "$w/negative" --out "$w/nested" >"$w/nested.log" 2>&1; then exit 1; fi
 grep -q 'generic call has no collected specialization' "$w/nested.log"
 test ! -e "$w/nested"
done
echo 'PASS: ordinary typed callbacks, sticky two-row error forwarding, test-only equality and Go test-header refusals'
