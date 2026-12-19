#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOEXPERIMENT=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
(cd "$(go env GOROOT)/src/math"; sha256sum -c <<'PIN'
0118c2cfefb7f3085b6267439fff271843a06eed5445289c260b504c4954d6ed  hypot.go
47046a6828e174a9b0d6fa4607d64602215123f2304b1592fd28635722ae5bf6  hypot_amd64.s
c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94  sqrt.go
PIN
)
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
cp -R "$d/upstream/geo-r1/." "$w/source/"
cp -R "$d/upstream/geo-r2/r2" "$w/source/"
(
 cd "$w/source"
 sha256sum -c "$d/upstream/geo-r1/SHA256SUMS"
 sha256sum -c "$d/upstream/geo-r2/SHA256SUMS"
 test "$(find r2 -maxdepth 1 -type f -name '*.go' | LC_ALL=C sort | paste -sd ' ' -)" = 'r2/doc.go r2/rect.go r2/rect_test.go'
 go test -p 1 -count=1 -v ./r1 ./r2 >"$w/go-tests"
)
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 28
# Compiler-side shared-graph tests check memoization keeps proof limits.
(cd "$d"; go test -p 1 -count=1 -run '^TestRecordProof' .)
compiler=${R2_COMPILER:-"$w/gopher"}
if [[ -z ${R2_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for out in rust repeat; do
 "$compiler" translate --source "$w/source" --package ./r2 --tests include --postprocess none --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq "$d/generated/geo-r2" "$w/rust"
python3 - "$w/source" "$w/rust" <<'PY'
import hashlib, json, pathlib, sys
go, rs = (pathlib.Path(s) for s in sys.argv[1:])
m = json.loads((rs / 'go2rust-manifest.json').read_text())
names = {
    'r1/doc.go': 'production', 'r1/interval.go': 'production',
    'r2/doc.go': 'production', 'r2/rect.go': 'production', 'r2/rect_test.go': 'test'
}
assert {f['go']: f['role'] for f in m['files']} == names
assert m['not_selected'] == ['r1/interval_test.go']
for f in m['files']:
    assert f['rust'] == 'src/ported/' + f['go'][:-3] + '.rs'
    assert (rs / f['rust']).is_file()
    assert hashlib.sha256((go / f['go']).read_bytes()).hexdigest() == f['sha256']
PY
mkdir -p "$w/source/cmd/probe" "$w/rust/src/bin"
cp "$d/oracle/r2/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go build -p 1 -buildvcs=false -o "$w/native-go" ./cmd/probe)
python3 "$d/oracle/r2/cases.py" "$w/cases"
"$w/native-go" <"$w/cases" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 9237
mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust/src/lib.rs" | tail -1)
test -n "$mod"
grep -Fq 'pub use' "$w/rust/src/groups/$mod/mod.rs"
sed "s/PACKAGE/$mod/" "$d/oracle/r2/probe.rs" >"$w/rust/src/bin/probe.rs"
# Original package source is not available when building or running Rust.
rm -rf "$w/source"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/rust" test --offline --locked --lib "${args[@]}" >"$w/test-$mode"
 grep -Fq '16 passed; 0 failed' "$w/test-$mode"
 native "$w/rust" run --offline --locked --quiet --bin probe "${args[@]}" <"$w/cases" >"$w/result-$mode"
 cmp "$w/expected" "$w/result-$mode"
done
printf '9,237 native comparison rows; output SHA256 '
sha256sum "$w/expected" | cut -d' ' -f1
# Optional directional cost on this machine, not a cross-host performance gate.
if [[ ${R2_BENCH:-0} == 1 ]]; then
 python3 - "$w/native-go" "$w/rust/target/release/probe" <<'PYBENCH'
import os, statistics, subprocess, sys, time
go, rust = sys.argv[1:]
# On Linux, avoid cross-core clock/cache movement during this microbenchmark.
if hasattr(os, 'sched_getaffinity'):
    os.sched_setaffinity(0, {min(os.sched_getaffinity(0))})
programs = [('Go', go), ('Rust release', rust)]
rows = {label: [] for label, _ in programs}
digest = None
for i in range(8):
    for label, program in (programs if i % 2 == 0 else programs[::-1]):
        before = time.perf_counter_ns()
        result = subprocess.check_output([program, '--bench-norm'])
        elapsed = time.perf_counter_ns() - before
        if digest is None:
            digest = result
        assert result == digest
        if i > 0:
            rows[label].append(elapsed / 5_000_000)
for label, values in rows.items():
    print(f"{label} 5,000,000 Point.Norm: median {statistics.median(values):.2f} ns/item, {min(values):.2f}–{max(values):.2f}, 7 runs, digest {digest.decode().strip()}")
PYBENCH
fi
# An independent substitution in emitted Vertices must trip the original
# DeepEqual test and leave the expected exact fixed-format diagnostic.
f="$w/rust/src/ported/r2/rect.rs"
cp "$f" "$w/original-rs"
python3 - "$f" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a,b=s.index('pub fn g_Vertices('),s.index('pub fn g_VertexIJ(')
word='_ga[1]'
assert s[a:b].count(word)==1
p.write_text(s[:a]+s[a:b].replace(word, '_ga[0]')+s[b:])
PY
if native "$w/rust" test --offline --locked --lib g_TestVertices -- --nocapture >"$w/mutant" 2>&1; then exit 1; fi
grep -Fq 'Vertices(); got [(0.500000000000, 0.250000000000)' "$w/mutant"
cp "$w/original-rs" "$f"
# Fail closed on new, deliberately out-of-scope cases. go test -c verifies
# well-typed Go, including one test-time init that would panic if run.
mkdir -p "$w/scopes"
printf 'module example.org/record-scope\ngo 1.26.0\n' >"$w/scopes/go.mod"
for dir in effects bounds stringer precedence record_order record_literal record_keyed record_nested record_staged vararg_method vararg_enclosing math_order mixed sqrt_cap record_cap mutates pointer positive; do mkdir "$w/scopes/$dir"; done
cat >"$w/scopes/effects/p_test.go" <<'GO'
package effects
import ("fmt";"testing")
type V struct{ X float64 }
func seed() V { fmt.Println("eager initializer"); return V{2} }
var value = seed()
func TestValue(t *testing.T){ if value.X != 2 {t.Fatal("bad value")} }
GO
cat >"$w/scopes/bounds/p_test.go" <<'GO'
package bounds
import "testing"
type V struct{ X float64 }
func seed(v ...V) V { return v[1] }
var value = seed(V{2})
func TestValue(t *testing.T){ if value.X != 2 {t.Fatal("bad value")} }
GO
cat >"$w/scopes/stringer/p.go" <<'GO'
package stringer
import "fmt"
type V struct{ X int }
func (v V) String() string { fmt.Println("not pure"); return "x" }
func Render(v V) string { return fmt.Sprintf("%s", v) }
GO
cat >"$w/scopes/precedence/p.go" <<'GO'
package precedence
import "fmt"
type V struct{ X int }
func (v V) String() string { return fmt.Sprintf("%d", v.X) }
func (v V) Error() string { return fmt.Sprintf("error:%d", v.X) }
func Render(v V) string { return fmt.Sprintf("%s", v) }
GO
cat >"$w/scopes/record_order/p.go" <<'GO'
package record_order
import "fmt"
type V struct{ X int }
func tick() int { fmt.Println("effect"); return 2 }
func F(a [1]V,i int) int { return a[i].X + tick() }
GO
for dir in record_literal record_keyed record_nested; do
 case "$dir" in
   record_literal) literal='[2]V{{X:1/k}, {X:mark()}}';;
   record_keyed) literal='[2]V{1:{X:1/k}, 0:{X:mark()}}';;
   record_nested) literal='[2]V{{X:1/k,Y:mark()}}';;
 esac
 cat >"$w/scopes/$dir/p.go" <<GO
package main
import "fmt"
type V struct{ X,Y int }
func mark() int {fmt.Println("CALL-BEFORE-TRAP"); return 7}
func F(k int) [2]V {return $literal}
func main() {F(0)}
GO
 # A real Go execution shows that the later lexical call is observable
 # before the earlier arithmetic trap in all three array literal shapes.
 (cd "$w/scopes"; go build -p 1 -buildvcs=false -o "$w/$dir-native-go" "./$dir")
 if "$w/$dir-native-go" >"$w/$dir-native-log" 2>&1; then exit 1; fi
 test "$(head -1 "$w/$dir-native-log")" = CALL-BEFORE-TRAP
 grep -Fq 'integer divide by zero' "$w/$dir-native-log"
done
for dir in vararg_method vararg_enclosing; do
 case "$dir" in
   vararg_method) methods='func(p V) Add(ps ...V) int {return p.X+len(ps)}'; expr='(V{1/k}).Add(V{mark()})';;
   vararg_enclosing) methods='func Add(ps ...V) int {return len(ps)}'; expr='1/k+Add(V{mark()})';;
 esac
 cat >"$w/scopes/$dir/p.go" <<GO
package main
import "fmt"
type V struct{X int}
func mark() int {fmt.Println("CALL-BEFORE-TRAP"); return 7}
$methods
func F(k int) int {return $expr}
func main() {F(0)}
GO
 (cd "$w/scopes"; go build -p 1 -buildvcs=false -o "$w/$dir-native-go" "./$dir")
 if "$w/$dir-native-go" >"$w/$dir-native-log" 2>&1; then exit 1; fi
 test "$(head -1 "$w/$dir-native-log")" = CALL-BEFORE-TRAP
 grep -Fq 'integer divide by zero' "$w/$dir-native-log"
done
cat >"$w/scopes/record_staged/p.go" <<'GO'
package main
import "fmt"
type V struct{ X int }
func mark(label string, x int) int {fmt.Println(label); return x}
func stage(k int) [2]V {
 x:=12/k
 v:=mark("staged",7)
 return [2]V{1:{X:v},0:{X:x}}
}
func lexical() [2]V {return [2]V{1:{X:mark("first",2)},0:{X:mark("second",3)}}}
func(receiver V) Count(v ...V) int {return receiver.X+len(v)}
func main() {
 a:=stage(3)
 fmt.Println(a[0].X,a[1].X)
 b:=lexical()
 fmt.Println(b[0].X,b[1].X)
 r:=V{mark("receiver",8)}
 arg:=V{mark("argument",9)}
 fmt.Println(r.Count(arg))
}
GO
cat >"$w/scopes/math_order/p.go" <<'GO'
package math_order
import ("fmt";"math")
func tick() float64 { fmt.Println("effect"); return 2 }
func F(a [1]float64,x int) float64 { return math.Hypot(a[10/x], tick()) }
GO
cat >"$w/scopes/mixed/p.go" <<'GO'
package mixed
import "math"
func H(x,y float64)float64 {return math.Hypot(x,y)}
func Capacity(s string)int { b:=[]byte(s); return cap(b) }
GO
cat >"$w/scopes/sqrt_cap/p.go" <<'GO'
package sqrt_cap
import "math"
func Root(x float64)float64 {return math.Sqrt(x)}
func Capacity(s string)int { b:=[]byte(s); return cap(b) }
GO
cat >"$w/scopes/record_cap/p.go" <<'GO'
package record_cap
type V struct{X int}
func Make() [2]V {return [2]V{{X:8},{X:9}}}
func Capacity(s string)int { b:=[]byte(s); return cap(b) }
GO
cat >"$w/scopes/mutates/p_test.go" <<'GO'
package mutates
import "testing"
type V struct{ X float64 }
type Pair struct{ R V }
func seed() Pair { return Pair{V{2}} }
var value = seed()
func TestValue(t *testing.T){ value.R.X = 9 }
GO
cat >"$w/scopes/pointer/p.go" <<'GO'
package pointer
type V struct{ X *int }
func F(a ...V) int {return len(a)}
GO
cat >"$w/scopes/positive/p_test.go" <<'GO'
package positive
import ("math";"testing")
type V struct{ X int }
func onlyKind(values ...V) int {
 if values == nil {return -1}
 return cap(values)
}
func store(values ...V) int {
 values[0] = V{12}
 return values[0].X
}
func TestSpecial(t *testing.T) {
 a:= []V{{5}}
 if onlyKind() != -1 {t.Fatal("nil variadic")}
 if onlyKind([]V{}...) != 0 {t.Fatal("non-nil empty variadic")}
 if onlyKind(V{1},V{2}) != 2 {t.Fatal("fresh variadic capacity")}
 got:=store(a[0])
 if got != 12 || a[0].X != 5 {t.Fatal("ordinary variadic shared backing")}
 got=store(a...)
 if got != 12 || a[0].X != 12 {t.Fatal("spread variadic lost shared backing")}
 z:= 1/math.Inf(-1)
 s:=math.Sqrt(z)
 if 1/s != math.Inf(-1) {t.Fatal("lost signed zero")}
 s=math.Sqrt(math.SmallestNonzeroFloat64)
 if s != 0x1p-537 {t.Fatal("lost tiny finite root")}
 s=math.Sqrt(math.Inf(1))
 if s != math.Inf(1) {t.Fatal("infinite sqrt")}
 s=math.Sqrt(-1)
 if s==s {t.Fatal("negative sqrt")}
}
GO
case_denied(){
 local dir=$1 diagnostic=$2
 (cd "$w/scopes"; go test -p 1 -buildvcs=false -c -o "$w/$dir-go" "./$dir") >"$w/$dir-go-log" 2>&1
 if "$compiler" translate --source "$w/scopes" --package "./$dir" --tests include --postprocess none --out "$w/$dir-denied" >"$w/$dir-log" 2>&1; then
  echo "unexpected admission: $dir" >&2; exit 1
 fi
 if ! grep -Fq "$diagnostic" "$w/$dir-log"; then cat "$w/$dir-log" >&2; exit 1; fi
 test ! -e "$w/$dir-denied"
}
case_denied effects 'test value record initializer requires a total, side-effect-free construction'
case_denied bounds 'test value record initializer requires a total, side-effect-free construction'
case_denied stringer 'format supports exact builtin scalars'
case_denied precedence 'format supports exact builtin scalars'
case_denied record_order 'record array sibling expressions mix calls with potentially trapping operands'
for dir in record_literal record_keyed record_nested; do
 case_denied "$dir" 'record array literal mixes calls with potentially trapping operands'
done
case_denied vararg_method 'record variadic call mixes calls with potentially trapping operands'
case_denied vararg_enclosing 'record variadic call in enclosing operands mixes calls with potentially trapping operands'
case_denied math_order 'math.Hypot arguments mix calls with potentially trapping operands'
case_denied mixed 'dynamic string-to-byte conversion'
case_denied sqrt_cap 'dynamic string-to-byte conversion'
case_denied record_cap 'dynamic string-to-byte conversion'
case_denied mutates 'global writes are not lowered'
case_denied pointer 'pointer fields are not lowered'
(cd "$w/scopes"; go run -p 1 -buildvcs=false ./record_staged) >"$w/record-staged-go"
printf 'staged\n4 7\nfirst\nsecond\n3 2\nreceiver\nargument\n9\n' | cmp - "$w/record-staged-go"
"$compiler" translate --source "$w/scopes" --package ./record_staged --tests omit --postprocess none --out "$w/record-staged-rust"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/record-staged-rust" run --offline --locked --quiet "${args[@]}" >"$w/record-staged-$mode"
 cmp "$w/record-staged-go" "$w/record-staged-$mode"
done
(cd "$w/scopes"; go test -p 1 -count=1 ./positive)
"$compiler" translate --source "$w/scopes" --package ./positive --tests include --postprocess none --out "$w/positive-rust"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/positive-rust" test --offline --locked --lib "${args[@]}" >"$w/positive-$mode"
 grep -Fq '1 passed; 0 failed' "$w/positive-$mode"
done
bash "$d/scripts/verify/verify-record-format-range-scope.sh" "$compiler"
bash "$d/scripts/verify/verify-direct-record-array-index.sh" "$compiler"
bash "$d/scripts/verify/verify-nested-anon-record-order.sh" "$compiler"
echo 'PASS: 16 original r2 native tests, 9,237 independent Go/Rust comparison rows in debug and release, original vertex-test mutation detection, 16 fail-closed controls, staged record ordering, and extra variadic/Sqrt edges'
