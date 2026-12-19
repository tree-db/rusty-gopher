#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/test-logs\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package testlogs\n' >"$w/go/logs.go"
src="$w/go/logs_test.go"
native(){ (cd "$w/go";go test -buildvcs=false -count=1 "$@" .); }
translate(){ "$w/rusty" translate --source "$w/go" --out "$w/$1"; }
rust(){
 local dest=$1 mode=$2;shift 2
 local opts=()
 if [[ "$mode" == release ]];then opts=(--release);fi
 cargo test --offline --locked --manifest-path "$w/$dest/Cargo.toml" "${opts[@]}" -- --test-threads=1 "$@"
}
cat >"$src" <<'GO'
package testlogs
import("fmt";"testing")
func left() string {fmt.Println("LEFT EVALUATED");return "left"}
func right() string {fmt.Println("RIGHT EVALUATED");return "right"}
func edge(t *testing.T, a,b string) {t.Helper();t.Logf("EDGE %s->%s",a,b)}
func TestPass(t *testing.T) {
 ok:=t.Run("edge",func(c *testing.T){
  edge(c,"a","b")
  c.Logf("ORDER %s %s",left(),right())
  var nils []string
  c.Logf("LIST %v vs %+v", []string{"one two","","three"}, nils)
 })
 if !ok {t.Fatal("logging incorrectly failed the child")}
}
GO
native -v >"$w/verbose-go" 2>&1
native >"$w/quiet-go" 2>&1
translate valid
translate repeat
diff -ru "$w/valid" "$w/repeat"
for mode in debug release;do
 rust valid "$mode" --nocapture >"$w/verbose-$mode" 2>&1 || { cat "$w/verbose-$mode";exit 1; }
 rust valid "$mode" >"$w/quiet-$mode" 2>&1 || { cat "$w/quiet-$mode";exit 1; }
 grep -Fq '1 passed; 0 failed' "$w/quiet-$mode"
done
for log in "$w/verbose-go" "$w/verbose-debug" "$w/verbose-release";do
 grep -Fq 'EDGE a->b' "$log"
 grep -Fq 'ORDER left right' "$log"
 grep -Fq 'LIST [one two  three] vs []' "$log"
 test "$(grep -oE '(LEFT|RIGHT) EVALUATED' "$log")" = $'LEFT EVALUATED\nRIGHT EVALUATED'
done
for log in "$w/quiet-go" "$w/quiet-debug" "$w/quiet-release";do
 if grep -Fq 'EDGE a->b' "$log";then exit 1;fi
done

cat >"$src" <<'GO'
package testlogs
import ("fmt";"testing")
func TestFail(t *testing.T) {
 a:=t.Run("failure",func(c *testing.T) {
  raw:=[]string{"odd \xff","","bytes"}
  c.Logf("RAW LOG %v",raw)
  c.Fatalf("want nodes %v, got %+v",raw,[]string{})
  fmt.Println("NEVER AFTER FATAL")
 })
 b:=t.Run("sibling",func(c *testing.T){c.Logf("SIBLING LOG %s","ok")})
 fmt.Println("STATUS",a,b)
}
GO
if native -v >"$w/bad-go" 2>&1;then exit 1;fi
translate bad
for mode in debug release;do
 if rust bad "$mode" --nocapture >"$w/bad-$mode" 2>&1;then exit 1;fi
 grep -Fq '0 passed; 1 failed' "$w/bad-$mode"
done
for log in "$w/bad-go" "$w/bad-debug" "$w/bad-release";do
 LC_ALL=C grep -aFq "$(printf 'RAW LOG [odd \377  bytes]')" "$log"
 LC_ALL=C grep -aFq "$(printf 'want nodes [odd \377  bytes], got []')" "$log"
 grep -aFq 'SIBLING LOG ok' "$log"
 grep -aFq 'STATUS false true' "$log"
 if grep -aFq 'NEVER AFTER FATAL' "$log";then exit 1;fi
done

cat >"$src" <<'GO'
package testlogs
import("fmt";"testing")
func effect() int {fmt.Println("EFFECT BEFORE TRAP");return 1}
func TestOrder(t *testing.T) {
 z:=0
 t.Logf("mix %d %d",1/z,effect())
}
GO
if native -v >"$w/trap-go" 2>&1;then exit 1;fi
grep -Fq 'EFFECT BEFORE TRAP' "$w/trap-go"
grep -Fq 'integer divide by zero' "$w/trap-go"
if translate trap >"$w/trap-reject" 2>&1;then exit 1;fi
grep -Fq 'separate calls from potentially trapping operands' "$w/trap-reject"
test ! -e "$w/trap"

cat >"$src" <<'GO'
package testlogs
import "testing"
type value struct{n int}
func (value) String() string {return "A CUSTOM LOG"}
func TestUnsupported(t *testing.T) {t.Logf("%v",value{9})}
GO
native -v >"$w/method-go" 2>&1
grep -Fq 'A CUSTOM LOG' "$w/method-go"
if translate method >"$w/reject" 2>&1;then exit 1;fi
grep -Fq 'Logf requires exact builtin scalars' "$w/reject"
test ! -e "$w/method"
echo 'PASS: Logf messages and capture, argument order, []string %v and raw bytes, nonfailure/fatal subtest scopes, two refusals'
