#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
gr=$(go env GOROOT)
o="$d/oracle/stock-math-bits"
(cd "$gr/src"; go test -p 1 -count=1 -buildvcs=false -v math/bits) >"$w/official-go.log"
test "$(grep -c '^--- PASS:' "$w/official-go.log")" = 62
(cd "$gr/src"; go list -deps -export -test -buildvcs=false -json math/bits) >"$w/mixed-go-list.json"
python3 "$o/mixed_graph.py" "$w/mixed-go-list.json" >"$w/mixed-graph.txt"
for p in rust repeated; do
 "$compiler" translate --source "$gr/src" --package ./math/bits --stock-stdlib --tests omit --postprocess none --out "$w/$p"
done
diff -rq "$w/rust" "$w/repeated"
if [[ -d "$d/generated/go-stock-math-bits" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-math-bits" "$w/rust"
fi
python3 - "$gr/src" "$w/rust" "$o" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
g,r,o=map(Path,sys.argv[1:])
man=json.loads((r/'go2rust-manifest.json').read_text())
p=json.loads((r/'go2rust-stock-arithmetic.json').read_text())
files={'math/bits/bits.go','math/bits/bits_errors.go','math/bits/bits_tables.go'}
assert {f['go'] for f in man['files']}==files
assert set(p['go_source_sha256'])==files|{'runtime/panic.go','runtime/error.go'}
for f,sha in p['go_source_sha256'].items():
    assert hashlib.sha256((g/f).read_bytes()).hexdigest()==sha
for f in man['files']:
    assert f['role']=='production' and f['sha256']==p['go_source_sha256'][f['go']]
    assert f['rust']=='src/ported/'+f['go'][:-3]+'.rs' and (r/f['rust']).is_file()
a=(r/'src/ported/math/bits/bits.rs').read_text()
names=set(re.findall(r'^func ([A-Z]\w*)\(', (g/'math/bits/bits.go').read_text(), re.M))
assert len(names)==49
assert set(re.findall(r'^pub fn g_([A-Z]\w*)\(', a, re.M))==names
assert set(re.findall(r'\bbits\.([A-Z]\w*)\(', (o/'probe.go.in').read_text()))==names
assert set(re.findall(r'\bg_([A-Z]\w*)\b', (o/'probe.rs.in').read_text()))==names|{'UintSize'}
assert 'ArithmeticPanic::Overflow' in a and 'ArithmeticPanic::DivideByZero' in a
assert (r/'src/ported/math/bits/bits_errors.rs').read_text().count('Original pinned Go runtime error alias')==2
assert not list(r.rglob('*.go'))
PY

# Exercise exactly what the full original test path still requires. Neither
# a rebuilt dependency remap nor a unit-file filter may silently claim the
# original external files have been checked in native Rust.
if "$compiler" translate --source "$gr/src" --package ./math/bits --stock-stdlib --tests include \
   --postprocess none --out "$w/full-original" >"$w/full-original.log" 2>&1; then
 echo 'Mixed test support changed; replace this expected refusal with the actual native original test replay' >&2
 exit 1
else test "$?" = 2
fi
test ! -e "$w/full-original"
grep -Fxq '{"code":"external-test-root","path":"math/bits/bits_test.go","line":5,"column":1,"detail":"external benchmark requires explicit --bench-replay: BenchmarkLeadingZeros"}' "$w/full-original.log"
if "$compiler" translate --source "$gr/src" --package ./math/bits --stock-stdlib --tests unit --test-file export_test.go \
   --postprocess none --out "$w/unit-original" >"$w/unit-original.log" 2>&1; then
 echo 'Stock mixed unit selection changed; replace this check with the appropriate explicit native test replay' >&2
 exit 1
else test "$?" = 2
fi
test ! -e "$w/unit-original"
grep -Fq 'external tests require an explicitly selected library in --tests include mode' "$w/unit-original.log"

# The same alias file outside the canonical toolchain root retains the
# ordinary refusal. A Go build selecting or altering any pinned source or
# a different architecture profile cannot get this scoped translation.
mkdir -p "$w/lookalike"
cp "$gr/src/math/bits/bits_errors.go" "$w/lookalike/"
printf 'module example.org/not-the-go-toolchain\n\ngo 1.26.0\n' >"$w/lookalike/go.mod"
printf '%s\n' 'package bits' 'func Overflow() {panic(overflowError)}' >"$w/lookalike/probe.go"
if "$compiler" translate --source "$w/lookalike" --postprocess none --out "$w/lookalike-out" >"$w/lookalike.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/lookalike-out"
grep -Fq 'dot and side-effect imports' "$w/lookalike.log"
for p in v2 bootstrap; do
 vars=()
 if [[ "$p" == v2 ]]; then vars=(GOAMD64=v2); else vars=(GOFLAGS=-tags=compiler_bootstrap); fi
 if env "${vars[@]}" "$compiler" translate --source "$gr/src" --package ./math/bits --stock-stdlib --tests omit \
   --postprocess none --out "$w/profile-$p" >"$w/profile-$p.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/profile-$p"
 grep -Fq '"code":"stock-arithmetic"' "$w/profile-$p.log"
done
fake="$w/altered-go"
mkdir -p "$fake/src"/{math/bits,runtime}
cp "$gr/VERSION" "$fake/"
cp "$gr/src/go.mod" "$fake/src/"
cp "$gr/src"/math/bits/{bits.go,bits_errors.go,bits_tables.go} "$fake/src/math/bits/"
cp "$gr/src"/runtime/{panic.go,error.go} "$fake/src/runtime/"
# Go module-cache sources may be read-only; only the mutation copy needs writing.
chmod u+w "$fake/src/runtime/error.go"
printf '\n// The source text no longer has the certified identity.\n' >>"$fake/src/runtime/error.go"
if GOROOT="$fake" "$compiler" translate --source "$fake/src" --package ./math/bits --stock-stdlib --tests omit \
   --postprocess none --out "$w/altered" >"$w/altered.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/altered"
grep -Fq 'source identity mismatch: runtime/error.go' "$w/altered.log"

cp "$o/probe.go.in" "$w/probe.go"
(cd "$gr/src"; go build -p 1 -buildvcs=false -o "$w/go-probe" "$w/probe.go")
test "$(python3 "$o/cases.py" "$w/tape" "$w/expected" "$w/counts.json")" = 52173
printf '%s  %s\n' 'dd0f8da393831b0ba07441deee7b8b36e47f8469c94f36591ca3fb94797de58b' "$w/expected" | sha256sum -c
"$w/go-probe" <"$w/tape" >"$w/go-result" 2>"$w/go-stderr"
test ! -s "$w/go-stderr"
cmp "$w/expected" "$w/go-result"

if [[ -n ${STOCK_BITS_ARCHIVE:-} ]]; then
 mkdir -p "$STOCK_BITS_ARCHIVE/generated-rust"
 cp -a "$w/rust/." "$STOCK_BITS_ARCHIVE/generated-rust/"
fi
mkdir -p "$w/rust/src/bin" "$w/rust/tests" "$w/tools" "$w/home/tmp"
python3 - "$o" "$w/rust" <<'PY'
from pathlib import Path
import hashlib,sys
o,r=map(Path,sys.argv[1:])
bits='p_'+hashlib.sha256(b'math/bits').hexdigest()[:16]
for source, dest in [('probe.rs.in','src/bin/probe.rs'),('public_callers.rs.in','tests/public_callers.rs')]:
    (r/dest).write_text((o/source).read_text().replace('__BITS__',bits))
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
rm -r "$fake" "$w/lookalike" "$w/probe.go"
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS="${NATIVE_RUSTFLAGS:--Awarnings}" "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 native test --offline --locked --test public_callers "${flags[@]}" >"$w/tests-$mode.log" 2>&1
 grep -Fq '3 passed; 0 failed; 0 ignored' "$w/tests-$mode.log"
 native run --offline --locked --quiet --bin probe "${flags[@]}" <"$w/tape" >"$w/rust-$mode-result" 2>"$w/rust-$mode-stderr"
 test ! -s "$w/rust-$mode-stderr"
 cmp "$w/expected" "$w/rust-$mode-result"
done

# Alter only the class of Div32 overflow. Correct values alone cannot
# pass this check: the same unwind now carries the wrong concrete kind.
f="$w/rust/src/ported/math/bits/bits.rs"
cp "$f" "$w/clean-bits"
python3 - "$f" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
assert s.count('ArithmeticPanic::Overflow')==2
p.write_text(s.replace('ArithmeticPanic::Overflow','ArithmeticPanic::DivideByZero',1))
PY
if native test --offline --locked --test public_callers typed_payload_not_a_matching_foreign_string >"$w/mutant.log" 2>&1; then exit 1; fi
grep -Fq 'left: DivideByZero' "$w/mutant.log"
grep -Fq 'right: Overflow' "$w/mutant.log"
cp "$w/clean-bits" "$f"
if NATIVE_RUSTFLAGS='-Awarnings -C panic=abort' native check --offline --locked --lib >"$w/abort.log" 2>&1; then exit 1; fi
grep -Fq 'Stock Go arithmetic panic classification requires Rust panic=unwind' "$w/abort.log"

if [[ -n ${STOCK_BITS_ARCHIVE:-} ]]; then
 mkdir -p "$STOCK_BITS_ARCHIVE"/{receipts,native-caller-tests}
 cp "$w"/{official-go.log,mixed-go-list.json,mixed-graph.txt,full-original.log,unit-original.log,lookalike.log,profile-v2.log,profile-bootstrap.log,altered.log,counts.json,tape,expected,go-result,go-stderr,tests-debug.log,tests-release.log,rust-debug-result,rust-release-result,rust-debug-stderr,rust-release-stderr,mutant.log,abort.log} "$STOCK_BITS_ARCHIVE/receipts/"
 cp "$w/rust/src/bin/probe.rs" "$w/rust/tests/public_callers.rs" "$STOCK_BITS_ARCHIVE/native-caller-tests/"
fi
echo 'PASS: untouched stock math/bits production (49 functions), all 52,173 oracle rows and typed/order-sensitive panic cases in both Go-free Rust profiles; 62 original roots in Go, full mixed selection requires explicit benchmark replay'
