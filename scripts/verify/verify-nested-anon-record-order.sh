#!/usr/bin/env bash
# Exact Go/Rust witnesses for operand order in newly admitted nested test rows.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
prior=${2:-}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
translate() {
 "$1" translate --source "$w/go" --package "./$2" --tests include --postprocess none --out "$w/$3"
}
modes=(debug release)
mkdir "$w/go"
printf 'module example.org/anonrecordorder\ngo 1.26.3\n' >"$w/go/go.mod"
for shape in positional keyed nested enclosing helper; do
 mkdir "$w/go/$shape"
 result='int'
 helpers=''
 case "$shape" in
  positional)
   body='r := struct{ P Pair; X int }{Pair{P{1/z}}, mark()}; return r.P.P.X+r.X'
   ;;
  keyed)
   body='r := struct{ P Pair; X int }{P: Pair{P: P{X:1/z}}, X:mark()}; return r.P.P.X+r.X'
   ;;
  nested)
   body='r := struct{ P Pair }{P: Pair{P: P{X:1/z+mark()}}}; return r.P.P.X'
   ;;
  enclosing|helper)
   row='struct{ P Pair; X int }'
   result="(int, $row)"
   if [[ $shape == helper ]]; then
    helpers="func newRow() $row { return $row{Pair{P{3}}, mark()} }"
    body='return 1/z, newRow()'
   else
    body="return 1/z, $row{Pair{P{3}}, mark()}"
   fi
   ;;
 esac
 cat >"$w/go/$shape/order_test.go" <<GO
package order
import ("fmt"; "testing")
type P struct{ X int }
type Pair struct{ P P }
func mark() int { fmt.Println("CALL-BEFORE-TRAP"); return 7 }
$helpers
func witness(z int) $result { $body }
func TestOrder(t *testing.T) { witness(0); t.Fatal("missing panic") }
GO
 (cd "$w/go"; go test -p 1 -buildvcs=false -c -o "$w/$shape-go" "./$shape")
 if "$w/$shape-go" -test.v >"$w/$shape-go.log" 2>&1; then
  echo "missing Go panic: $shape" >&2; exit 1
 fi
 test "$(sed -n '2p' "$w/$shape-go.log")" = CALL-BEFORE-TRAP
 grep -Fq 'integer divide by zero' "$w/$shape-go.log"
 if [[ -n "$prior" ]]; then
  translate "$prior" "$shape" "$shape-prior"
  for mode in "${modes[@]}"; do
   args=(); [[ $mode != release ]] || args+=(--release)
   if cargo test --quiet --locked --offline --lib "${args[@]}"     --manifest-path "$w/$shape-prior/Cargo.toml" -- --nocapture >"$w/$shape-prior-$mode.log" 2>&1; then
    echo "missing prior Rust panic: $shape/$mode" >&2; exit 1
   fi
   grep -Fq 'divide by zero' "$w/$shape-prior-$mode.log"
   if grep -q '^CALL-BEFORE-TRAP$' "$w/$shape-prior-$mode.log"; then
    echo "prior Rust did not reproduce skipped call: $shape/$mode" >&2; exit 1
   fi
  done
 fi
 if translate "$compiler" "$shape" "$shape-refused" >"$w/$shape.log" 2>&1; then
  echo "unexpected publication: $shape" >&2; exit 1
 fi
 grep -Fq 'nested anonymous test record mixes calls with potentially trapping operands' "$w/$shape.log" ||
  { cat "$w/$shape.log" >&2; exit 1; }
 test ! -e "$w/$shape-refused"
done

mkdir "$w/go/safe"
cat >"$w/go/safe/order_test.go" <<'GO'
package order
import ("fmt"; "testing")
type P struct{ X int }
type Pair struct{ P P }
func mark() int { fmt.Println("CONTROL-MARK"); return 7 }
func pass(x int) int { fmt.Println("CONTROL-PASS"); return x }
func staged(z int) int {
 x := 12/z
 r := struct{ P Pair; X int }{X:mark(), P:Pair{P:P{X:x}}}
 return r.X+r.P.P.X
}
func prerequisite(z int) int {
 // pass's argument must finish before pass, which must be called before mark.
 // The operand helper must not turn that required trap into a free trap.
 r := struct{ P Pair; X int }{Pair{P{pass(12/z)}},mark()}
 return r.X+r.P.P.X
}
func TestSafe(t *testing.T) {
 if staged(3) != 11 || prerequisite(3) != 11 { t.Fatal("wrong record") }
}
func TestPrerequisitePanic(t *testing.T) {
 prerequisite(0)
 t.Fatal("missing panic")
}
GO
(cd "$w/go"; go test -p 1 -buildvcs=false -c -o "$w/safe-go" ./safe)
"$w/safe-go" -test.run '^TestSafe$' -test.v >"$w/safe-go.log"
grep '^CONTROL-' "$w/safe-go.log" >"$w/safe-go.trace"
printf 'CONTROL-MARK\nCONTROL-PASS\nCONTROL-MARK\n' | cmp - "$w/safe-go.trace"
if "$w/safe-go" -test.run '^TestPrerequisitePanic$' -test.v >"$w/safe-go-panic.log" 2>&1; then exit 1; fi
grep -Fq 'integer divide by zero' "$w/safe-go-panic.log"
if grep -q '^CONTROL-' "$w/safe-go-panic.log"; then exit 1; fi
translate "$compiler" safe safe-rust
rm -rf "$w/go"
for mode in "${modes[@]}"; do
 args=(); [[ $mode != release ]] || args+=(--release)
 cargo test --quiet --locked --offline --lib "${args[@]}" --manifest-path "$w/safe-rust/Cargo.toml"   g_TestSafe -- --nocapture >"$w/safe-$mode.log" 2>&1 || { cat "$w/safe-$mode.log" >&2; exit 1; }
 grep '^CONTROL-' "$w/safe-$mode.log" | cmp "$w/safe-go.trace" -
 grep -Fq '1 passed; 0 failed' "$w/safe-$mode.log"
 if cargo test --quiet --locked --offline --lib "${args[@]}" --manifest-path "$w/safe-rust/Cargo.toml"   g_TestPrerequisitePanic -- --nocapture >"$w/safe-$mode-panic.log" 2>&1; then exit 1; fi
 grep -Fq 'divide by zero' "$w/safe-$mode-panic.log"
 if grep -q '^CONTROL-' "$w/safe-$mode-panic.log"; then exit 1; fi
done
echo 'PASS: five native Go call-before-panic witnesses refuse atomically; staged and invocation-required nested test-row operands match Rust debug and release'
