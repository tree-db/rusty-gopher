#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/tagged-tests\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/fault.go" <<'GO'
package tagged
import "strconv"
type fault int64
func (e fault) Error() string {return "tagged \xff error "+strconv.FormatInt(int64(e),10)}
func tagged(n int64) error {return fault(n)}
GO
cat >"$w/go/fault_test.go" <<'GO'
package tagged
import ("errors";"fmt";"testing")
func match(t *testing.T, format string, args ...any) bool {
 t.Helper()
 return args[0]==args[1]
}
func check(t *testing.T, format string, args ...any) bool {
 t.Helper()
 if args[0]!=args[1] {
  t.Errorf(format,args...)
  return false
 }
 return true
}
func TestCompare(t *testing.T) {
 a:=tagged(7)
 b:=tagged(7)
 other:=tagged(8)
 text:=errors.New("tagged \xff error 7")
 var missing error
 if !match(t,"%v %v",a,b) ||
  match(t,"%v %v",a,other) ||
  match(t,"%v %v",a,text) ||
  !match(t,"%v %v",text,text) ||
  match(t,"%v %v",text,errors.New("tagged \xff error 7")) ||
  !match(t,"%v %v",missing,error(nil)) ||
  match(t,"%v %v",a,nil) {
  t.Fatal("wrong dynamic error identity")
 }
}
func TestFormatting(t *testing.T) {
 a:=t.Run("packet",func(c *testing.T){
  if check(c,"PACKET %v vs %v",tagged(1),tagged(2)) {c.Fatal("mislabeled equality")}
  fmt.Println("PACKET CONTINUED")
 })
 b:=t.Run("plainfatal",func(c *testing.T){
  c.Fatal("PLAIN FATAL",tagged(3))
  fmt.Println("LOST FATAL")
 })
 d:=t.Run("plainerror",func(c *testing.T){
  c.Error("PLAIN ERROR",tagged(4))
  fmt.Println("ERROR CONTINUED")
 })
 fmt.Println("STATUSES",a,b,d)
}
GO
if (cd "$w/go";go test -buildvcs=false -count=1 -v .) >"$w/go.log" 2>&1;then exit 1;fi
grep -q '^--- PASS: TestCompare' "$w/go.log"
"$w/rusty" translate --source "$w/go" --out "$w/rust"
"$w/rusty" translate --source "$w/go" --out "$w/repeat"
diff -ru "$w/rust" "$w/repeat"
test -f "$w/rust/src/go_error.rs"
grep -Fq 'l.same(r)' "$w/rust/src/go_test_packet.rs"
for mode in debug release;do
 opts=()
 if [[ $mode == release ]]; then opts=(--release); fi
 if cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml" "${opts[@]}" -- --test-threads=1 --nocapture >"$w/$mode.log" 2>&1;then exit 1;fi
 grep -q '1 passed; 1 failed' "$w/$mode.log" || { cat "$w/$mode.log";exit 1; }
done
for log in "$w/go.log" "$w/debug.log" "$w/release.log";do
 for text in 'STATUSES false false false' 'PACKET CONTINUED' 'ERROR CONTINUED' \
 "$(printf 'PACKET tagged \377 error 1 vs tagged \377 error 2')" \
 "$(printf 'PLAIN FATAL tagged \377 error 3')" "$(printf 'PLAIN ERROR tagged \377 error 4')";do
  LC_ALL=C grep -aFq "$text" "$log" || { cat "$log";exit 1; }
 done
 if grep -aFq 'LOST FATAL' "$log";then exit 1;fi
done
# Secondary instrumentation checks that text rendering is lazy. The native
# accepted Error() subset is total and side-effect free, so inject a witness
# only into the separate generated replay, after verifying it byte-identical.
python3 - "$w/repeat/src/go_error.rs" <<'PY2'
from pathlib import Path
import re,sys
p=Path(sys.argv[1])
s,n=re.subn(r'(Self::Int\s*\{\s*id,\s*value\s*\}\s*=>\s*)render\(\*id, \*value\),',
            r'\1{ eprintln!("FAULT-TEXT {}", *value); render(*id, *value) },', p.read_text())
assert n == 1,n
p.write_text(s)
PY2
for mode in debug release;do
 opts=()
 if [[ $mode == release ]]; then opts=(--release); fi
 if cargo test --offline --locked --manifest-path "$w/repeat/Cargo.toml" "${opts[@]}" -- --test-threads=1 --nocapture >"$w/instrument-$mode.log" 2>&1;then exit 1;fi
 log="$w/instrument-$mode.log"
 grep -q '1 passed; 1 failed' "$log" || { cat "$log";exit 1; }
 test "$(LC_ALL=C grep -aoE 'FAULT-TEXT [0-9]+' "$log")" = $'FAULT-TEXT 1\nFAULT-TEXT 2\nFAULT-TEXT 3\nFAULT-TEXT 4'
done
echo 'PASS: tagged Go errors work in variadic and plain test diagnostics; comparisons never render Error()'
