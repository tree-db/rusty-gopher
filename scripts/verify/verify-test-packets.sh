#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/packets\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package packet\n' >"$w/go/package.go"
cat >"$w/go/packet_test.go" <<'GO'
package packet
import ("errors";"testing")
func different(t *testing.T, explanation string, items ...any) bool {
 t.Helper()
 if len(items)==0 {return true}
 if items[len(items)-2]!=items[len(items)-1] {
  t.Errorf(explanation,items...)
  return false
 }
 return true
}
func same(t *testing.T, format string, payload ...any) bool {
 t.Helper()
 return payload[0]==payload[1]
}
func TestEqual(t *testing.T) {
 e:=errors.New("same text")
 var missing error
 var nils []byte
 if !different(t,"") ||
  !different(t,"value %v expected %v",e,e) ||
  !different(t,"value %v expected %v",nil,error(nil)) ||
  !different(t,"value %v expected %v",missing,error(nil)) ||
  !different(t,"value %d expected %d",byte(255),uint8(255)) ||
  !different(t,"value %d expected %d",rune(42),int32(42)) ||
  !different(t,"value %v expected %v",true,true) ||
  !different(t,"value %v expected %v",uint64(1<<64-1),uint64(1<<64-1)) ||
  !same(t,"%s %s","\xff","\xff") ||
  same(t,"%v %v",nils,nil) ||
  same(t,"%v %v",int(1),int64(1)) ||
  same(t,"%v %v",errors.New("same text"),errors.New("same text")) {
  t.Fatal("wrong interface identity")
 }
}
GO
native() { (cd "$w/go"; go test -buildvcs=false -vet=off -count=1 -v .); }
translate() { "$w/rusty" translate --source "$w/go" --out "$w/$1"; }
rust() {
 local opts=()
 if [[ "$2" == release ]]; then opts=(--release); fi
 cargo test --offline --locked --manifest-path "$w/$1/Cargo.toml" "${opts[@]}" -- --test-threads=1 --nocapture
}
native >"$w/equal-go" 2>&1
translate equal
translate equal-again
diff -ru "$w/equal" "$w/equal-again"
# The packet runtime must not be needed by the regular Rust library.
cargo build --offline --locked --manifest-path "$w/equal/Cargo.toml"
for mode in debug release; do
 rust equal "$mode" >"$w/equal-$mode" 2>&1 || { cat "$w/equal-$mode"; exit 1; }
 grep -Fq '1 passed; 0 failed' "$w/equal-$mode"
done

cat >"$w/go/failing_test.go" <<'GO'
package packet
import ("errors";"fmt";"testing")
func touch(src []byte) int {
 src[0]=255
 fmt.Println("MUTATOR EXECUTED")
 return 1
}
func printPacket(t *testing.T, format string, args ...any) {
 t.Helper()
 t.Errorf(format,args...)
}
func TestFailures(t *testing.T) {
 one:=t.Run("type",func(c *testing.T){
  if different(c,"DYNAMIC TYPES %v vs %+v",1,int64(1)){c.Fatal("UNEXPECTED TRUE")}
  fmt.Println("TYPE CONTINUED")
 })
 two:=t.Run("error",func(c *testing.T){
  if different(c,"ERR IDENTITY %v vs %v",errors.New("same text"),errors.New("same text")){c.Fatal("UNEXPECTED TRUE")}
  fmt.Println("ERROR CONTINUED")
 })
 three:=t.Run("bytes",func(c *testing.T){
  data:=[]byte{7}
  if different(c,"%s %% %q got %d want %d","ALIASED",data,touch(data),2){c.Fatal("UNEXPECTED TRUE")}
  var nils []byte
  printPacket(c,"VALUES %v %v %v",nils,[]byte{255,4},nil)
  fmt.Println("BYTES CONTINUED")
 })
 four:=t.Run("sibling",func(c *testing.T){fmt.Println("SIBLING CONTINUED")})
 fmt.Println("STATUSES",one,two,three,four)
}
GO
if native >"$w/fail-go" 2>&1; then exit 1; fi
translate fail
for mode in debug release; do
 if rust fail "$mode" >"$w/fail-$mode" 2>&1; then exit 1; fi
 grep -Fq '1 passed; 1 failed' "$w/fail-$mode"
done
for f in "$w/fail-go" "$w/fail-debug" "$w/fail-release"; do
 for label in 'DYNAMIC TYPES 1 vs 1' 'ERR IDENTITY same text vs same text' \
 'ALIASED % "\xff" got 1 want 2' 'VALUES [] [255 4] <nil>' \
 'TYPE CONTINUED' 'ERROR CONTINUED' 'BYTES CONTINUED' 'SIBLING CONTINUED' 'STATUSES false false false true'; do
  grep -Fq "$label" "$f" || { cat "$f"; exit 1; }
 done
 test "$(grep -c 'MUTATOR EXECUTED' "$f")" -eq 1
 if grep -Fq 'UNEXPECTED TRUE' "$f"; then exit 1; fi
done

cat >"$w/go/failing_test.go" <<'GO'
package packet
import("fmt";"testing")
func TestIncomparable(t *testing.T) {
 t.Run("slice",func(c *testing.T){
  var nils []byte
  _=same(c,"%v %v",nils,[]byte{})
 })
 fmt.Println("PANIC LOST")
}
GO
if native >"$w/panic-go" 2>&1;then exit 1;fi
translate incomparable
for mode in debug release;do
 if rust incomparable "$mode" >"$w/panic-$mode" 2>&1; then exit 1; fi
done
for f in "$w/panic-go" "$w/panic-debug" "$w/panic-release";do
 grep -Fq 'comparing uncomparable type []uint8' "$f"
 if grep -Fq 'PANIC LOST' "$f";then exit 1;fi
done

for tc in dynamic spread formatter escapes named;do
 case "$tc" in
  dynamic) fixture='func TestNo(t *testing.T){s:="%v %v"; _=same(t,s,1,1)}'; reason='constant diagnostic format' ;;
  spread) fixture='func TestNo(t *testing.T){_=same(t,"%v %v",[]any{1,1}...)}'; reason='constant format and direct arguments' ;;
  formatter) fixture='func TestNo(t *testing.T){_=same(t,"%x %v",1,1)}'; reason='unsupported test packet diagnostic format' ;;
  escapes) fixture='func escape(t *testing.T, f string, a ...any) bool {return a[0]==nil}'; reason='test packet may only be used' ;;
  named) fixture='type MyInt int;func TestNo(t *testing.T){_=same(t,"%v %v",MyInt(1),1)}'; reason='test packet arguments must be exact builtin' ;;
 esac
 printf 'package packet\nimport "testing"\n%s\n' "$fixture" >"$w/go/failing_test.go"
 native >"$w/reject-go" 2>&1
 if translate "$tc" >"$w/reject" 2>&1;then exit 1;fi
 grep -q '"code":"unsupported"' "$w/reject"
 grep -Fq "$reason" "$w/reject"
 test ! -e "$w/$tc"
done
echo 'PASS: closed variadic test helpers preserve dynamic scalar/error identity, bool results, aliases, sticky subtest diagnostics and incomparable panics; five unsupported paths reject'
