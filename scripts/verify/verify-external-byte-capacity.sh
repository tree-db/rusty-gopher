#!/usr/bin/env bash
# Go-valid capacity observations in newly admitted external test graphs.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
gopher=${EXTERNAL_CAPACITY_COMPILER:-"$w/gopher"}
if [[ -z ${EXTERNAL_CAPACITY_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$gopher" .)
fi
module() {
 mkdir -p "$w/$1/core"
 printf 'module example.org/capacity-proof\ngo 1.26.0\n' >"$w/$1/go.mod"
 printf 'package core\nfunc Public() int {return 7}\n' >"$w/$1/core/core.go"
}
# Avoid depending on the optimizer's treatment of an inlined converter:
# material branching keeps the exact returning conversion outside its inline
# budget without directives or forcing a different build profile.
write_converter() {
 printf 'func %s(s string) []byte {\n' "$1"
 for n in {40..51}; do printf ' if len(s)==%s {s="%s"}\n' "$n" "$n"; done
 printf ' return []byte(s)\n}\n'
}
go_test() { (cd "$w/$1";shift;go test -p 1 -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 -v "$@" ./core); }
translate() {
 local src=$1 out=$2;shift 2
 "$gopher" translate --source "$w/$src" --out "$w/$out" --package ./core --tests include --bench-replay 7 --postprocess none "$@"
}
refuse() {
 local src=$1 detail=$2; shift 2
 if translate "$src" "$src-rust" "$@" >"$w/$src.rust.log" 2>&1; then
  echo "unexpectedly emitted unqualified capacity ($src)" >&2;exit 1
 else test "$?" = 2; fi
 grep -Fq "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using $detail" "$w/$src.rust.log"
 test ! -e "$w/$src-rust"
}
module projection
{
 cat <<'GO'
package core_test
import "testing"
type row struct{s string}
var rows = []row{{"abc"}}
var payload = []byte(rows[len(rows)-1].s)
GO
 write_converter unchecked
 cat <<'GO'
func TestUnchecked(t *testing.T) {
 got:=cap(unchecked("abc"))
 if len(payload)!=3 || got!=8 {t.Fatalf("escaped string capacity: got %d; want 8",got)}
}
func BenchmarkFixture(b *testing.B) {
 for i:=0;i<b.N;i++{if len(payload)!=3 {b.Fatal("projected bytes changed")}}
}
GO
} >"$w/projection/core/core_test.go"
go_test projection -run '^TestUnchecked$' -bench '^BenchmarkFixture$' -benchtime=7x >"$w/projection.go.log"
grep -Fq -- '--- PASS: TestUnchecked ' "$w/projection.go.log"
awk '/^BenchmarkFixture[[:space:]]+/ {if ($2==7) ok=1} END {exit !ok}' "$w/projection.go.log"
refuse projection 'an escaped projected test byte fixture' --append-profile go1.26.3-linux-amd64-v1-heap

# There is no projected fixture or unit-test root. The benchmark's ordinary
# imported library contains the conversion, so the guard must cover graph
# dependencies rather than only the new test function.
module workload
write_converter Escaped >>"$w/workload/core/core.go"
cat >"$w/workload/core/core_test.go" <<'GO'
package core_test
import("testing";"example.org/capacity-proof/core")
func BenchmarkUnchecked(b *testing.B) {
 for i:=0;i<b.N;i++ {
  if cap(core.Escaped("abc"))!=8 {b.Fatal("escaped string capacity did not match Go's 8")}
 }
}
GO
go_test workload -run '^$' -bench '^BenchmarkUnchecked$' -benchtime=7x >"$w/workload.go.log"
awk '/^BenchmarkUnchecked[[:space:]]+/ {if ($2==7) ok=1} END {exit !ok}' "$w/workload.go.log"
refuse workload 'an external benchmark workload'

# A supported operation which can observe only length still lowers in the
# exact external-workload shapes. The check is not a blanket ban on casts.
module length
cat >"$w/length/core/core.go" <<'GO'
package core
func Count(s string)int {return len([]byte(s))}
GO
cat >"$w/length/core/core_test.go" <<'GO'
package core_test
import("testing";"example.org/capacity-proof/core")
func BenchmarkLength(b *testing.B) {
 for i:=0;i<b.N;i++{if core.Count("abc")!=3 {b.Fatal("logical length changed")}}
}
GO
go_test length -run '^$' -bench '^BenchmarkLength$' -benchtime=7x >"$w/length.go.log"
awk '/^BenchmarkLength[[:space:]]+/ {if ($2==7) ok=1} END {exit !ok}' "$w/length.go.log"
translate length length-rust
mkdir -p "$w/tools" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
rm -r "$w/length"
for mode in debug release;do
 pars=();[[ $mode != release ]]||pars+=(--release)
 (cd "$w/length-rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
   CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" test --offline --locked --lib "${pars[@]}" -- --ignored) >"$w/$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored' "$w/$mode.log"
done
echo 'PASS: native escaped capacity 8 refuses atomically for both new external graph admissions; length-only conversion remains exact in both Go-free Rust profiles'
