#!/usr/bin/env bash
set -euo pipefail
usage() {
 echo 'Usage: ./verify-stock-utf8.sh [--original-test-gate packet-56|external-table-init] [compiled-go2rust]' >&2
 exit 2
}
gate=''
if [[ ${1:-} == --original-test-gate ]]; then
 (( $# >= 2 )) || usage
 gate=$2
 case "$gate" in packet-56|external-table-init) ;; *) usage ;; esac
 shift 2
fi
(( $# <= 1 )) || usage
[[ ${1:-} != -* ]] || usage
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
o="$d/oracle/stock-utf8"
u="$d/upstream/go-stock-utf8"
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P)
trap 'rm -rf -- "$w"' EXIT

export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off
export GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
gr=$(go env GOROOT); gr=$(cd -- "$gr" && pwd -P); export GOROOT="$gr"
compiler=${1:-"$w/gopher"}
if (( $# == 0 )); then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
compiler=$(realpath -- "$compiler")
profile=go1.26.3-linux-amd64-v1-heap
oracle_flag=-gcflags=all=-d=variablemakethreshold=0

# Both the exact archived originals and the actual Go oracle are pinned.
(cd "$u"; sha256sum -c SHA256SUMS)
(cd "$gr/src"; sha256sum -c "$u/SHA256SUMS")
for f in utf8.go utf8_test.go example_test.go; do
 cmp "$u/unicode/utf8/$f" "$gr/src/unicode/utf8/$f"
done

translate() {
 "$compiler" translate --source "$gr/src" --package ./unicode/utf8 --stock-stdlib --tests "$1" \
  --append-profile "$profile" --postprocess none --out "$2"
}

# Exact snapshots of how much original test lowering was available at two
# known compiler revisions. This is a separate diagnostic-only replay: a
# future compiler advancing to another gate does not invalidate the
# production archive or retroactively add original roots to its evidence.
if [[ -n "$gate" ]]; then
 rc=0
 translate unit-examples "$w/native-original-tests" >"$w/rust-original-refusal.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/native-original-tests" || -L "$w/native-original-tests" ]]; then
  cat -- "$w/rust-original-refusal.log" >&2
  echo "Expected atomic original-test refusal for $gate, got status $rc" >&2
  exit 1
 fi
 python3 -I - "$gate" "$w/rust-original-refusal.log" <<'PY_NEW'
import json
from pathlib import Path
import sys
gate, path = sys.argv[1:]
line, detail = {
    'packet-56': (492, 'external test init is not lowered'),
    'external-table-init': (636, 'external test init is not lowered: want one bounded integer range'),
}[gate]
actual = json.loads(Path(path).read_text())
expected = {'code': 'external-test-root', 'path': 'unicode/utf8/utf8_test.go',
            'line': line, 'column': 1, 'detail': detail}
assert actual == expected, (actual, expected)
PY_NEW
 if [[ -n ${STOCK_UTF8_REPLAY_OUT:-} ]]; then
  mkdir -- "$STOCK_UTF8_REPLAY_OUT"
  cp -- "$w/rust-original-refusal.log" "$STOCK_UTF8_REPLAY_OUT/"
 fi
 echo "PASS: stock Unicode UTF-8 original tests, exact atomic refusal for $gate"
 exit 0
fi

test "$(rustc --version | awk '{print $2}')" = 1.93.1
test "$(rustc -vV | awk '$1=="host:" {print $2}')" = x86_64-unknown-linux-gnu
toolhome=$(rustc --print sysroot)/bin
(
 cd "$gr/src"
 go test -p 1 -buildvcs=false -count=1 "$oracle_flag" -list '^(Test|Example|Benchmark)' unicode/utf8
) >"$w/go-listed"
(
 cd "$gr/src"
 go test -p 1 -buildvcs=false -count=1 "$oracle_flag" -run '^(Test|Example)' -v unicode/utf8
) >"$w/go-original"

translate omit "$w/utf8"
translate omit "$w/repeat"
diff -rq "$w/utf8" "$w/repeat"
diff -rq "$d/generated/go-stock-utf8" "$w/utf8"

python3 -I - "$o" "$u" "$w" "$profile" "$oracle_flag" <<'PY'
import hashlib
import json
import re
import sys
from pathlib import Path
oracle, upstream, work = map(Path, sys.argv[1:4])
profile, oracle_flag = sys.argv[4:]
selection = json.loads((oracle / 'selection.json').read_text())
assert selection['rust_original_test_roots'] == []

def exact(key, count):
    values = selection[key]
    assert len(values) == len(set(values)) == count, key
    return set(values)

units = exact('go_unit_roots', 15)
examples = exact('go_example_roots', 16)
benchmarks = exact('go_benchmark_roots_not_run', 33)
listed = re.findall(r'^(?:Test|Example|Benchmark)\w+$', (work / 'go-listed').read_text(), re.M)
passed = re.findall(r'^--- PASS: (\w+) ', (work / 'go-original').read_text(), re.M)
assert len(listed) == 64 and set(listed) == units | examples | benchmarks
assert len(passed) == 31 and set(passed) == units | examples

crate = work / 'utf8'
source = 'unicode/utf8/utf8.go'
target = 'src/ported/unicode/utf8/utf8.rs'
raw_go = (upstream / source).read_bytes()
manifest = json.loads((crate / 'go2rust-manifest.json').read_text())
assert manifest == {
    'schema': 'go2rust-manifest/v1',
    'files': [{'go': source, 'rust': target, 'package': 'unicode/utf8',
               'role': 'production', 'sha256': hashlib.sha256(raw_go).hexdigest()}],
    'not_selected': ['unicode/utf8/example_test.go', 'unicode/utf8/utf8_test.go'],
}, manifest
raw_rust = (crate / target).read_text()
functions = exact('production_functions', 15)
assert set(re.findall(r'^func ([A-Z]\w*)\(', raw_go.decode(), re.M)) == functions
assert set(re.findall(r'^pub fn g_([A-Z]\w*)\(', raw_rust, re.M)) == functions
constants = exact('production_constants', 4)
assert set(re.findall(r'^\t([A-Z]\w*)\s*=', raw_go.decode(), re.M)) == constants
assert set(re.findall(r'^pub const g_([A-Z]\w*):', raw_rust, re.M)) == constants
assert not list(crate.rglob('*.go'))
append = json.loads((crate / 'go2rust-append-profile.json').read_text())
assert append['profile'] == profile and append['oracle_go_flag'] == oracle_flag
stock = json.loads((crate / 'go2rust-stock-stdlib.json').read_text())
assert stock == {'go': 'go1.26.3', 'packages': ['unicode/utf8']}
specializations = json.loads((crate / 'go2rust-specializations.json').read_text())
assert len(specializations) == 2
assert {(s['package'], s['function'], *s['go_type_args']) for s in specializations} == {
    ('unicode/utf8', 'word', 'string'), ('unicode/utf8', 'word', '[]uint8'),
}
PY

python3 -I "$o/cases.py" "$w/cases.txt" "$w/held.txt" >"$w/case-counts"
cp -- "$o/probe.go.in" "$w/probe.go"
(cd "$gr/src"; go build -p 1 -buildvcs=false "$oracle_flag" -o "$w/probe-go" "$w/probe.go")
for tape in cases held; do "$w/probe-go" <"$w/$tape.txt" >"$w/go-$tape.out"; done
(cd "$w"; sha256sum -c "$o/SHA256SUMS")
test "$(wc -l <"$w/cases.txt")" -eq 75239
test "$(wc -l <"$w/held.txt")" -eq 3213
test "$(wc -l <"$w/go-cases.out")" -eq 75239
test "$(wc -l <"$w/go-held.out")" -eq 3213
rm -- "$w/probe.go" "$w/probe-go"

# A fresh Cargo example links the generated library. No Go binary, original
# source files, old target/ directory or inherited Rust config are required.
mkdir -p "$w/utf8/examples" "$w/tools" "$w/native-home/tmp"
pkg=$(sed -n 's|^.*groups/\(p_[0-9a-f]\{16\}\)/mod.rs.*$|\1|p' "$w/utf8/src/lib.rs")
test "$pkg" = p_b80db920fbbb25c9
sed "s/@PKG@/$pkg/g" "$o/probe.rs.in" >"$w/utf8/examples/parity.rs"
for x in cargo rustc rustdoc; do
 test -x "$toolhome/$x"
 ln -s -- "$toolhome/$x" "$w/tools/$x"
done
for x in cc gcc as ar ld; do ln -s -- "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then
 echo 'Go appeared on the native replay PATH' >&2; exit 1
fi
native() {
 (cd "$w/utf8"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/native-home/tmp" \
  CARGO_HOME="$w/native-home/cargo" CARGO_TARGET_DIR="$w/build" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$@")
}
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native cargo build --example parity --offline --locked --quiet "${flags[@]}"
 for tape in cases held; do
  native "$w/build/$mode/examples/parity" <"$w/$tape.txt" >"$w/rust-$mode-$tape.out"
  cmp "$w/go-$tape.out" "$w/rust-$mode-$tape.out"
 done
done

# Direct negative control: changing ValidRune to reject the maximum Unicode
# scalar is caught by the unmodified native caller on a known one-row tape.
# Mutate only the fresh scratch crate, not the verified source archive.
python3 -I - "$w/utf8/src/ported/unicode/utf8/utf8.rs" <<'PY'
from pathlib import Path
import sys
path = Path(sys.argv[1])
prefix, marker, body = path.read_text().partition('pub fn g_ValidRune(')
assert marker and body.count('(g_r <= (1114111i32))') == 1
path.write_text(prefix + marker + body.replace('(g_r <= (1114111i32))', '(g_r <= (1114110i32))'))
PY
test "$(grep -Fx 'R 1114111 8' "$w/cases.txt" | wc -l)" -eq 1
paste "$w/cases.txt" "$w/go-cases.out" | awk -F '\t' '$1=="R 1114111 8" {print $2}' >"$w/mutant-expected.out"
native cargo build --example parity --offline --locked --quiet
printf 'R 1114111 8\n' | native "$w/build/debug/examples/parity" >"$w/mutant-actual.out"
test "$(wc -l <"$w/mutant-actual.out")" -eq 1
grep -Fq 'R 4 true ' "$w/mutant-expected.out"
grep -Fq 'R 4 false ' "$w/mutant-actual.out"

if [[ -n ${STOCK_UTF8_REPLAY_OUT:-} ]]; then
 mkdir -- "$STOCK_UTF8_REPLAY_OUT"
 cp -- "$w"/{case-counts,cases.txt,held.txt,go-*.out,rust-*.out,go-listed,go-original,mutant-*.out} "$STOCK_UTF8_REPLAY_OUT/"
fi
cat "$w/case-counts"
echo 'PASS: stock Unicode UTF-8, all 15 production functions, 78,452 Go/Rust comparisons in each native profile, mutation detected; 31 original roots verified in Go (no native original tests counted)'
