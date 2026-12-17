#!/usr/bin/env bash
# Pinned Go recovery can see an earlier function panic, not a delayed sibling trap.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go"
printf 'module example.org/dag-operand-order\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/support.go" <<'GO'
package fixture
type Syntax string
func (s Syntax) Error() string { return string(s) }
func failInt() int { panic(Syntax("named failure")) }
func failError() error { panic(Syntax("named failure")) }
func value(x int) int { return x }
func noError() error { return nil }
GO
catch='defer func(){e:=recover();switch e:=e.(type){case nil:return;case Syntax:err=e;default:panic(e)}}()'
case_probe() {
 local name=$1 imports=$2 typ=$3 arg=$4 body=$5 diagnostic=$6 helper=${7-}
 cat >"$w/go/case.go" <<GO
package fixture
$imports
$helper
func Checked(x $typ) (out int,err error) {
 $catch
 out=42
 $body
}
GO
 cat >"$w/go/case_test.go" <<GO
package fixture
import "testing"
func TestGoOrder(t *testing.T) {
 got,err:=Checked($arg)
 if got!=42||err!=Syntax("named failure"){t.Fatal("lost the named failure or committed the return")}
}
GO
 (cd "$w/go";go test -buildvcs=false -count=1 .)
 if "$w/gopher" translate --source "$w/go" --package . --out "$w/refuse-$name" >"$w/log-$name" 2>&1;then
  echo "accepted unresolved ordering: $name" >&2;exit 1
 fi
 grep -Fq "$diagnostic" "$w/log-$name"
 test ! -e "$w/refuse-$name"
}
ret='recovered return mixes calls with potentially trapping operands'
cmp='integer cmp.Compare mixes calls with potentially trapping operands'
rec='recursive call mixes calls with potentially trapping operands'
case_probe return-div '' '[]int' nil 'return 10/len(x),failError()' "$ret"
case_probe return-byte '' string '""' 'return int(x[0]),failError()' "$ret"
case_probe cmp-div 'import "cmp"' '[]int' nil 'out=cmp.Compare(10/len(x),failInt());return' "$cmp"
case_probe cmp-byte 'import "cmp"' string '""' 'out=cmp.Compare(int(x[0]),failInt());return' "$cmp"
case_probe native-recursive-byte '' string '""' 'walkByte(x);return' "$rec" '
func walkByte(x string){
 var walk func(int,int)
 walk=func(n,k int){if n>0{walk(n-1,k)}}
 walk(int(x[0]),failInt())
}'
case_probe native-recursive-div '' '[]int' nil 'walkDiv(x);return' "$rec" '
func walkDiv(x []int){
 var walk func(int,int)
 walk=func(n,k int){if n>0{walk(n-1,k)}}
 walk(10/len(x),failInt())
}'
cat >"$w/go/case.go" <<GO
package fixture
import "cmp"
func SafeExplicit(s string)(out int,err error){
 $catch
 return cmp.Compare[int](value(int(s[0])),value(5)),noError()
}
func SafeTuple(s string)(out int,err error){
 $catch
 return value(int(s[0])),noError()
}
func SafeRecursive(s string) int{
 seen:=0
 var walk func(int,int)
 walk=func(n,k int){seen+=n+k;if n>0{walk(n-1,k)}}
 walk(value(int(s[0])),value(0))
 return seen
}
GO
cat >"$w/go/case_test.go" <<'GO'
package fixture
import "testing"
func TestSequencedOperands(t *testing.T){
 n,e:=SafeExplicit("\x03")
 if n!=-1||e!=nil{t.Fatal("static type application is not a trapping index")}
 n,e=SafeTuple("\x03")
 if n!=3||e!=nil||SafeRecursive("\x03")!=6 {t.Fatal("prerequisites of earlier calls must remain admitted")}
}
GO
(cd "$w/go";go test -buildvcs=false -count=1 .)
"$w/gopher" translate --source "$w/go" --package . --out "$w/pass"
for mode in debug release;do
 flags=();[[ $mode == debug ]] || flags+=(--release)
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/pass/Cargo.toml"
done
echo 'PASS: six pinned Go panic-order counterexamples are refused atomically; typed static and already sequenced calls pass in both Rust build profiles'
