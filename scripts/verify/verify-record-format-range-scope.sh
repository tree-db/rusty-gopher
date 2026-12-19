#!/usr/bin/env bash
# These are ordinary, Go-valid record operations; never publish broken Rust.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
prior=${2:-}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
module() {
 mkdir "$w/$1"
 printf 'module example.org/recordformatscope\ngo 1.26.3\n' >"$w/$1/go.mod"
}
translate() {
 "$1" translate --source "$w/$2" --package . --tests include --postprocess none --out "$w/$3"
}
native_go() {
 (cd "$w/$1"; go build -p 1 -buildvcs=false .; go test -p 1 -buildvcs=false -count=1 .)
}
check_refusal() {
 key=$1; rust_error=$2; reason=$3
 if [[ -n "$prior" ]]; then
   translate "$prior" "$key" "prior-$key"
   if cargo check --lib --locked --offline --manifest-path "$w/prior-$key/Cargo.toml" >"$w/prior-$key.log" 2>&1; then
     echo "prior compiler did not reproduce $rust_error for $key" >&2
     exit 1
   fi
   grep -Fq "error[$rust_error]" "$w/prior-$key.log" || { cat "$w/prior-$key.log" >&2; exit 1; }
   echo "Prior emitted $rust_error for $key"
 fi
 if translate "$compiler" "$key" "rejected-$key" >"$w/$key.log" 2>&1; then
   echo "unexpectedly published unqualified $key" >&2
   exit 1
 fi
 test ! -e "$w/rejected-$key"
 grep -Fq "$reason" "$w/$key.log" || { cat "$w/$key.log" >&2; exit 1; }
}
module direct
cat >"$w/direct/p.go" <<'GO'
package scope
import "fmt"
type P struct{ X string }
func Text(p P) string { return fmt.Sprintf("%s", p) }
GO
cat >"$w/direct/p_test.go" <<'GO'
package scope
import ("fmt"; "testing")
//line p.go:1000
func (p P) String() string { return fmt.Sprintf("test:%s", p.X) }
func TestDirect(t *testing.T) {
 if Text(P{X:"v"}) != "test:v" { t.Fatal("test-only method not in native test method set") }
}
GO
native_go direct
check_refusal direct E0599 'format supports exact builtin scalars'
module transitive
cat >"$w/transitive/p.go" <<'GO'
package scope
import "fmt"
type P struct{ X string }
type Q struct{ X string }
func (p P) Project() Q { return Q{X:p.X} }
func (p P) String() string { return fmt.Sprintf("p=%s", p.Project()) }
func Text(p P) string { return fmt.Sprintf("%s", p) }
GO
cat >"$w/transitive/p_test.go" <<'GO'
package scope
import ("fmt"; "testing")
func (q Q) String() string { return fmt.Sprintf("test:%s", q.X) }
func TestTransitive(t *testing.T) {
 if Text(P{X:"v"}) != "p=test:v" { t.Fatal("transitive test method not seen") }
}
GO
native_go transitive
check_refusal transitive E0599 'format supports exact builtin scalars'
module array
cat >"$w/array/p.go" <<'GO'
package scope
type P struct{ X int }
func Last(a [2]P) int {
 var p struct{ X int }
 for _, p = range a {}
 return p.X
}
GO
cat >"$w/array/p_test.go" <<'GO'
package scope
import "testing"
func TestArray(t *testing.T) {
 if Last([2]P{{2},{7}}) != 7 { t.Fatal("valid mixed record assignment has wrong result") }
}
GO
native_go array
check_refusal array E0308 'mixed named and anonymous record range assignment is not lowered'

module positive
cat >"$w/positive/p.go" <<'GO'
package scope
import "fmt"
type P struct{ X string }
type Q struct{ X string }
type R struct{ X string }
func (p P) String() string { return fmt.Sprintf("prod:%s", p.X) }
func Text(p P) string { return fmt.Sprintf("%s", p) }
func Last(a [2]P) string {
 var p P
 for _, p = range a {}
 return p.X
}
func Use(a [2]P) string {
 var result string
 for _, p := range a { result += p.X }
 var i int
 for i, _ = range a {}
 return fmt.Sprintf("%s/%d", result, i)
}
GO
cat >"$w/positive/p_test.go" <<'GO'
package scope
import ("fmt"; "testing")
func (q Q) Project() R { return R{X:q.X} }
func (q Q) String() string { return fmt.Sprintf("q=%s", q.Project()) }
func (r R) String() string { return fmt.Sprintf("test:%s", r.X) }
func TestQualified(t *testing.T) {
 if Text(P{X:"v"}) != "prod:v" { t.Fatal("production Stringer changed") }
 if fmt.Sprintf("%s", Q{X:"v"}) != "q=test:v" { t.Fatal("test-local formatted accessors changed") }
 if (Q{X:"w"}).String() != "q=test:w" { t.Fatal("direct test-only call changed") }
 a := [2]P{{"a"},{"b"}}
 if Last(a) != "b" || Use(a) != "ab/1" { t.Fatal("ordinary named array range changed") }
}
GO
native_go positive
translate "$compiler" positive positive-rust
cargo check --lib --locked --offline --manifest-path "$w/positive-rust/Cargo.toml"
for mode in debug release; do
 args=(); if [[ "$mode" == release ]]; then args+=(--release); fi
 cargo test --quiet --lib --locked --offline "${args[@]}" --manifest-path "$w/positive-rust/Cargo.toml" >"$w/test-$mode.log" 2>&1 ||
   { cat "$w/test-$mode.log" >&2; exit 1; }
 grep -Fq '1 passed; 0 failed' "$w/test-$mode.log"
done
echo 'PASS: production and direct/transitive test-local formatting, named array binding, and atomic refusals of two test-scope leaks and the nominal array range mismatch'
