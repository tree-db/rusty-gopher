#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
source=$(cd "${1:-$d/upstream/geo-r1}" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
(
 cd "$source"; sha256sum -c "$d/upstream/geo-r1/SHA256SUMS"
 test "$(find r1 -maxdepth 1 -type f -name '*.go' | LC_ALL=C sort | paste -sd ' ' -)" = 'r1/doc.go r1/interval.go r1/interval_test.go'
)
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$source"; go test "${flags[@]}" -count=1 -v ./r1) >"$w/go-tests"
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 12
mkdir -p "$w/go/cmd/probe" "$w/go/r1" "$w/tools" "$w/home/tmp"
cp "$source/"{go.mod,go.sum} "$w/go/"
cp "$source/r1/"*.go "$w/go/r1/"
cp "$d/oracle/r1/probe.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go build "${flags[@]}" -o "$w/native-go" ./cmd/probe)
python3 "$d/oracle/r1/cases.py" "$w/cases"
"$w/native-go" <"$w/cases" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 4420
compiler=${R1_COMPILER:-"$w/gopher"}
if [[ -z ${R1_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
append=(--append-profile go1.26.3-linux-amd64-v1-heap)
for out in rust repeat; do
 "$compiler" translate --source "$source" --package ./r1 --tests include "${append[@]}" --postprocess none --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq -x target "$d/generated/geo-r1" "$w/rust"
python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
assert {(x["go"],x["role"]) for x in m["files"]}=={
 ("r1/doc.go","production"),("r1/interval.go","production"),("r1/interval_test.go","test")}
assert not m["not_selected"]
PY
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/r1/probe.rs" >"$w/rust/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native test --offline --locked --lib "${args[@]}" >"$w/test-$mode"
 grep -Fq '12 passed; 0 failed' "$w/test-$mode"
 native run --offline --locked --quiet --bin probe "${args[@]}" <"$w/cases" >"$w/result"
 cmp "$w/expected" "$w/result"
done
cp "$w/rust/src/ported/r1/interval.rs" "$w/original-rs"
python3 - "$w/rust/src/ported/r1/interval.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
lo,hi=s.index("pub fn g_Center("),s.index("pub fn g_Length(")
body=s[lo:hi]
assert body.count("0x3fe0000000000000_u64")==1
p.write_text(s[:lo]+body.replace("0x3fe0000000000000_u64","0x3ff0000000000000_u64")+s[hi:])
PY
if native test --offline --locked --lib g_TestCenter -- --nocapture >"$w/center-mutant" 2>&1; then exit 1; fi
grep -Fq '[0.0000000, 1.0000000].Center() = 1, want 0.5' "$w/center-mutant"
cp "$w/original-rs" "$w/rust/src/ported/r1/interval.rs"
python3 - "$w/rust/src/ported/r1/interval.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
lo,hi=s.index("pub fn g_ContainsInterval("),s.index("pub fn g_InteriorContains(")
body=s[lo:hi]
assert body.count("return true;")==1
p.write_text(s[:lo]+body.replace("return true;","return false;")+s[hi:])
PY
if native test --offline --locked --lib g_TestIntervalOperations -- --nocapture >"$w/contain-mutant" 2>&1; then exit 1; fi
grep -Fq '= false, want true' "$w/contain-mutant"

# Valid Go, but neither effectful package initialization nor arbitrary
# Stringer callbacks may be lowered as a proven static record operation.
mkdir -p "$w/scopes/ctor" "$w/scopes/stringer"
printf 'module example.org/interval-scope\ngo 1.26.0\n' >"$w/scopes/go.mod"
cat > "$w/scopes/ctor/main.go" <<'GO'
package main
import "fmt"
type Pair struct{ L,H float64 }
func seed() Pair {
    fmt.Println("observably eager initialization")
    return Pair{1, 2}
}
var given = seed()
func main(){ fmt.Println("running main") }
GO
cat > "$w/scopes/stringer/value.go" <<'GO'
package stringer
import "fmt"
type X struct{ A int }
func (x X) String() string {
    fmt.Println("arbitrary callback")
    return "user String"
}
GO
cat > "$w/scopes/stringer/value_test.go" <<'GO'
package stringer
import "testing"
func TestOutput(t *testing.T){ t.Errorf("%v", X{1}) }
GO
(cd "$w/scopes"; go run "${flags[@]}" ./ctor) >"$w/ctor-go"
test "$(head -1 "$w/ctor-go")" = "observably eager initialization"
if (cd "$w/scopes"; go test "${flags[@]}" -count=1 ./stringer) >"$w/stringer-go" 2>&1; then exit 1; fi
grep -Fq 'arbitrary callback' "$w/stringer-go"
grep -Fq 'user String' "$w/stringer-go"
if "$compiler" translate --source "$w/scopes" --package ./ctor --tests omit --postprocess none --out "$w/ctor-denied" >"$w/ctor-log" 2>&1; then exit 1; fi
grep -Fq 'global record requires a flat literal with constant fields' "$w/ctor-log"
test ! -e "$w/ctor-denied"
if "$compiler" translate --source "$w/scopes" --package ./stringer --tests include --postprocess none --out "$w/stringer-denied" >"$w/stringer-log" 2>&1; then exit 1; fi
grep -Fq 'format supports exact builtin scalars' "$w/stringer-log"
test ! -e "$w/stringer-denied"
echo 'PASS: all 12 unmodified r1 tests, 4,420 public API differential cases/profile, exact intervals and decimal bytes, two original mutation failures, and two scoped refusals'
