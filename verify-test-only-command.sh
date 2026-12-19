#!/usr/bin/env bash
set -euo pipefail
if [[ $# != 2 ]]; then
  echo 'Usage: verify-test-only-command.sh EXISTING_GO2RUST EXACT_UPSTREAM_MAIN_TEST_GO' >&2
  exit 2
fi
compiler=$(realpath -- "$1")
source=$(realpath -- "$2")
test -x "$compiler"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 GOTELEMETRY=off
test "$(go env GOVERSION)" = go1.26.3
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
# Resolve the real toolchain only after invoking a possibly symlinked rustup
# proxy by its normal basename in the user's original environment.
sysroot=$(rustc --print sysroot)
rustc="$sysroot/bin/rustc"
cargo="$sysroot/bin/cargo"
test -x "$cargo"
test "$("$rustc" --version | awk '{print $2}')" = 1.93.1
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
mkdir "$w/go" "$w/tools" "$w/home" "$w/cargo"
for tool in cc gcc as ar ld; do
  if loc=$(command -v "$tool"); then ln -s "$(realpath -- "$loc")" "$w/tools/$tool"; fi
done
native() (
  export PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/cargo" RUSTC="$rustc"
  unset CARGO_ENCODED_RUSTFLAGS RUSTFLAGS RUSTC_WRAPPER RUSTC_WORKSPACE_WRAPPER
  if command -v go >/dev/null; then echo 'Go unexpectedly available to Cargo' >&2; exit 1; fi
  "$cargo" "$@"
)
mod='example.invalid/gobyexample/testing-and-benchmarking'
printf 'module %s\n\ngo 1.26.3\n' "$mod" >"$w/go/go.mod"
cp -- "$source" "$w/go/main_test.go"
digest=4070ecf5d264e90d2d8ddb6f456e7d8430562fe804961de80690a340ab44a17e
printf '%s  %s\n' "$digest" "$w/go/main_test.go" | sha256sum --check --strict -
test "$(git hash-object --no-filters -- "$w/go/main_test.go")" = 334ec5ba2824c4a1a2fb43da28669d94ac9f8e4a
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v -run '^TestIntMin(Basic|TableDriven)$' .) >"$w/oracle"
translate() {
  local mode=$1 src=$2 out=$3; shift 3
  "$compiler" translate --source "$src" --package . --tests "$mode" --postprocess none --out "$out" "$@"
}
translate unit-examples "$w/go" "$w/rust"
translate unit-examples "$w/go" "$w/repeated"
diff -ru "$w/rust" "$w/repeated"
python3 -E - "$w/oracle" "$w/rust" "$mod" "$digest" <<'PY'
import json, re, sys
from pathlib import Path
oracle, out, module, sha = sys.argv[1:]
g = Path(oracle).read_text()
r = Path(out)
assert set(re.findall(r'^--- PASS: (Test\S+)', g, re.M)) == {'TestIntMinBasic', 'TestIntMinTableDriven'}, g
assert re.findall(r'^    --- PASS: TestIntMinTableDriven/(\S+)', g, re.M) == ['0,1','1,0','2,-2','0,-1','-1,0'], g
assert (r/'src/lib.rs').is_file() and not (r/'src/main.rs').exists()
assert re.search(r'#\[cfg\(test\)\] #\[path=.*\] pub mod p_', (r/'src/lib.rs').read_text())
m = json.loads((r/'go2rust-manifest.json').read_text())
assert m['test_only_packages'] == [module], m
assert m['files'] == [{'go':'main_test.go','rust':'src/ported/main_test.rs','package':module,'role':'test','sha256':sha}], m
sel = json.loads((r/'go2rust-test-selection.json').read_text())
assert sel['mode'] == 'unit-examples' and sel['package'] == module
assert [(x['name'],x['kind'],x['selected'],x['go']) for x in sel['roots']] == [('TestIntMinBasic','unit',True,'main_test.go'),('TestIntMinTableDriven','unit',True,'main_test.go'),('BenchmarkIntMin','benchmark',False,'main_test.go')], sel
assert sel['roots'][-1]['reason'] == 'benchmark workload excluded by --tests unit-examples'
leaf = (r/'src/ported/main_test.rs').read_text()
assert 'pub fn g_IntMin(' in leaf and 'BenchmarkIntMin' not in leaf
assert 'crate::go_subtest::run(' in leaf
PY
for profile in debug release; do
  flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
  export CARGO_TARGET_DIR="$w/target-$profile"
  native check --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" "${flags[@]}"
  native test --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" "${flags[@]}" -- --test-threads=1 >"$w/pass-$profile" 2>&1 || { cat "$w/pass-$profile"; exit 1; }
  grep -Eq '^test .*::g_TestIntMinBasic \.\.\. ok$' "$w/pass-$profile"
  grep -Eq '^test .*::g_TestIntMinTableDriven \.\.\. ok$' "$w/pass-$profile"
  grep -Eq '^test result: ok\. 2 passed; 0 failed; 0 ignored;' "$w/pass-$profile"
done
# Mutate only the generated comparison; both original roots and all five
# named subtests must report failure, never merely a Cargo compile error.
cp -a "$w/rust" "$w/mutated"
python3 -E - "$w/mutated/src/ported/main_test.rs" <<'PY'
import sys
from pathlib import Path
p = Path(sys.argv[1]); src = p.read_text()
assert src.count('if (g_a < g_b) {') == 1
p.write_text(src.replace('if (g_a < g_b) {', 'if (g_a > g_b) {', 1))
PY
for profile in debug release; do
  flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
  export CARGO_TARGET_DIR="$w/mutant-$profile"
  rc=0
  native test --offline --locked --lib --manifest-path "$w/mutated/Cargo.toml" "${flags[@]}" -- --nocapture --test-threads=1 >"$w/mutant-log-$profile" 2>&1 || rc=$?
  [[ "$rc" == 101 ]] || { cat "$w/mutant-log-$profile"; exit 1; }
  python3 -E - "$w/mutant-log-$profile" <<'PY'
import re, sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
assert re.search(r'^test result: FAILED\. 0 passed; 2 failed; 0 ignored;', s, re.M), s
for test in ('Basic','TableDriven'):
    assert re.search(r'^    \S+::g_TestIntMin'+test+r'$', s, re.M), s
assert re.findall(r'Go subtest failed: ([^\r\n]+)', s) == ['0,1','1,0','2,-2','0,-1','-1,0'], s
PY
done
refuse() {
  local out=$1 mode=$2 src=$3 code=$4 reason=$5 rc=0; shift 5
  translate "$mode" "$src" "$w/$out" "$@" >"$w/refusal-$out" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$w/$out" && ! -L "$w/$out" ]] || { cat "$w/refusal-$out"; exit 1; }
  python3 -E - "$w/refusal-$out" "$code" "$reason" <<'PY'
import json, sys
from pathlib import Path
log, code, detail = sys.argv[1:]
r=json.loads(Path(log).read_text())
assert r['code']==code and detail in r['detail'], r
PY
}
refuse include-benchmark include "$w/go" benchmark-replay 'original benchmark roots require explicit --bench-replay'
refuse file-unit unit "$w/go" test-file 'selected file mixes unit tests with benchmark BenchmarkIntMin' --test-file main_test.go
cp -a "$w/go" "$w/ref-helper"
printf 'package main\nvar heldBenchmark = BenchmarkIntMin\n' >"$w/ref-helper/retained_test.go"
refuse held unit-examples "$w/ref-helper" test-selection 'retained code references skipped test root BenchmarkIntMin'
cp -a "$w/go" "$w/ref-init"
printf 'package main\nimport "testing"\nfunc TestMain(m *testing.M) {}\n' >"$w/ref-init/harness_test.go"
refuse custom-harness unit-examples "$w/ref-init" test-harness 'TestMain(*testing.M) is not modeled'
mkdir "$w/ref-wrapped"
cp "$w/go/go.mod" "$w/ref-wrapped/go.mod"
cat >"$w/ref-wrapped/main_test.go" <<'GO'
package main

import "testing"

func TestWrapped(t *testing.T) {
	s := "abc"
	if (len)(s) != 3 {
		t.Fatal("wrong length")
	}
}
GO
(cd "$w/ref-wrapped"; go test -p 1 -buildvcs=false -count=1 -v -run '^TestWrapped$' .) >"$w/oracle-wrapped"
grep -Eq '^--- PASS: TestWrapped [(]' "$w/oracle-wrapped"
refuse include-no-command include "$w/ref-wrapped" commands 'main not found'
refuse grouped-builtin unit-examples "$w/ref-wrapped" unsupported 'parenthesized builtin is not lowered with test-only Go commands: len'
# Go 1.26.3's mutable nonconstant conversion can expose zeroed spare
# bytes through a reslice without calling cap. Check actual behavior first.
mkdir "$w/ref-capacity"
cp "$w/go/go.mod" "$w/ref-capacity/go.mod"
cat >"$w/ref-capacity/main_test.go" <<'GO'
package main

import "testing"

//go:noinline
func fromInput(s string) byte {
	b := []byte(s)
	b[0] = 7
	return b[:4][3] + b[0]
}

func TestReslice(t *testing.T) {
	if got := fromInput("abc"); got != 7 {
		t.Fatal("reslice must expose the zeroed fourth byte")
	}
}
GO
(cd "$w/ref-capacity"; go test -p 1 -buildvcs=false -count=1 -v -run '^TestReslice$' .) >"$w/oracle-capacity"
grep -Eq '^--- PASS: TestReslice [(]' "$w/oracle-capacity"
refuse dynamic-byte-capacity unit-examples "$w/ref-capacity" unsupported 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using test-only Go commands'
# Use the same arithmetic helper in the compiler input and in the Go
# oracle. Recover only in the oracle so unsupported recovery cannot mask
# a missing compiler guard on the call/division expression.
mkdir "$w/ref-order"
cp "$w/go/go.mod" "$w/ref-order/go.mod"
cat >"$w/ref-order/main_test.go" <<'GO'
package main

import (
	"fmt"
	"testing"
)

//go:noinline
func sideEffect() int {
	fmt.Println("ORDER-EFFECT-BEFORE-DIVIDE")
	return 1
}

//go:noinline
func divideAfterEffect(d int) int {
	return 3/d + sideEffect()
}

func TestOrderSafe(t *testing.T) {
	if divideAfterEffect(1) != 4 {
		t.Fatal("incorrect helper result")
	}
}
GO
cp -a "$w/ref-order" "$w/oracle-order-src"
cat >"$w/oracle-order-src/recovery_test.go" <<'GO'
package main

import (
	"fmt"
	"testing"
)

func TestObservedTrap(t *testing.T) {
	defer func() {
		p := recover()
		if p == nil || fmt.Sprint(p) != "runtime error: integer divide by zero" {
			t.Fatalf("expected divide by zero, got %v", p)
		}
		t.Log("ORDER-TRAP-RECOVERED")
	}()
	_ = divideAfterEffect(0)
}
GO
(cd "$w/oracle-order-src"; go test -p 1 -buildvcs=false -count=1 -v -run '^TestObservedTrap$' .) >"$w/oracle-order"
awk '/^ORDER-EFFECT-BEFORE-DIVIDE$/ { effect=NR }
     /ORDER-TRAP-RECOVERED$/ { recovery=NR }
     END { exit !(effect && recovery > effect) }' "$w/oracle-order"
grep -Eq '^--- PASS: TestObservedTrap [(]' "$w/oracle-order"
refuse sibling-trap-order unit-examples "$w/ref-order" unsupported 'binary operands mix calls with potentially trapping operands'
cp -a "$w/go" "$w/ref-production"
printf 'package main\nfunc notMain() {}\n' >"$w/ref-production/ordinary.go"
refuse missing-command unit-examples "$w/ref-production" commands 'main not found'
cp -a "$w/go" "$w/real-command"
printf 'package main\nfunc main() {}\n' >"$w/real-command/ordinary.go"
translate unit-examples "$w/real-command" "$w/real-command-rust"
test -f "$w/real-command-rust/src/main.rs" && test ! -e "$w/real-command-rust/src/lib.rs" || exit 1
export CARGO_TARGET_DIR="$w/target-command"
native run --offline --locked --manifest-path "$w/real-command-rust/Cargo.toml"
cmp "$source" "$w/go/main_test.go"
printf '%s\n' 'Verified 2 original Go and Go-free Rust roots (five named subtest branches), deliberate mutant, and nine refusals.'
