#!/usr/bin/env bash
# Usage: ./verify-external-table-init-repeat.sh go2rust [prior-unfolded-go2rust] [prior-unguarded-index-go2rust] [prior-unbounded-concat-go2rust]
set -euo pipefail
c=$(realpath -e -- "$1")
unfolded=${2:-}
unguarded=${3:-}
unbounded=${4:-}
if [[ -n "$unfolded" ]]; then unfolded=$(realpath -e -- "$unfolded"); fi
if [[ -n "$unguarded" ]]; then unguarded=$(realpath -e -- "$unguarded"); fi
if [[ -n "$unbounded" ]]; then unbounded=$(realpath -e -- "$unbounded"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{tools,native-home,tmp}
export GOENV=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'

python3 -I - "$w" <<'PY'
from pathlib import Path
import sys

w = Path(sys.argv[1])
def fixture(case, code, *, imports='"strings"; "testing"', large=False):
    root = w / (case + '-go')
    sample = root / 'sample'
    sample.mkdir(parents=True)
    (root / 'go.mod').write_text('module example.org/repeatfixture\n\ngo 1.26.0\n')
    (sample / 'sample.go').write_text('package sample\n')
    source = 'package sample_test\nimport (' + imports + ')\n'
    if large:
        source += 'const payload = "' + 'x' * 32768 + '"\n'
    (sample / 'fixture_test.go').write_text(source + code)

zero = ' + '.join(['strings.Repeat(payload, 0)'] * 32)
fixture('zero', '''
type row struct { text string }
var table = []row{}
func init() { for range 4096 { table = append(table, row{''' + zero + '''}) } }
func TestFixture(t *testing.T) {
    if len(table) != 4096 { t.Fatal("row count") }
    for _, r := range table { if r.text != "" { t.Fatal("not empty") } }
}
''', large=True)

fixture('scope', '''
type row struct { text string }
var table = []row{{text: "left" + repeat.Repeat(payload, 0)}}
func init() { for i := range 1 { table = append(table, row{repeat.Repeat(payload, i) + "right"}) } }
var dormant = []row{{"kept"}}
func init() { for range 0 { dormant = append(dormant, row{repeat.Repeat(payload, 1)}) } }
var varying = []row{}
func init() { for i := range 2 { varying = append(varying, row{repeat.Repeat("q", i)}) } }
func TestFixture(t *testing.T) {
    if len(table) != 2 || len(dormant) != 1 || len(varying) != 2 { t.Fatal("row count") }
    for j, r := range table {
        if j == 0 && r.text != "left" || j == 1 && r.text != "right" { t.Fatal("partial folding") }
    }
    for _, r := range dormant { if r.text != "kept" { t.Fatal("zero loop") } }
    for j, r := range varying { if len(r.text) != j { t.Fatal("runtime loop index") } }
}
func TestOrdinary(t *testing.T) {
    if repeat.Repeat("ordinary", 0) != "" { t.Fatal("ordinary repeat") }
}
''', imports='repeat "strings"; "testing"', large=True)

fixture('input-budget', '''
type row struct { text string }
var table = []row{}
func init() { for range 12 { table = append(table, row{strings.Repeat(payload, 2)}) } }
func TestFixture(t *testing.T) {
    if len(table) != 12 { t.Fatal("row count") }
    for _, r := range table { if len(r.text) != 65536 { t.Fatal("width") } }
}
''', large=True)

def sized_fixture(label, expr, width, *, steps=1, extra='', imports='"strings"; "testing"'):
    fixture(label,
        'type row struct { text string }\n'
        'var table = []row{}\n'
        + f'func init() {{ for range {steps} {{ table = append(table, row{{{expr}}}) }} }}\n'
        + 'func TestFixture(t *testing.T) {\n'
        + f' if len(table) != {steps} {{ t.Fatal("row count") }}\n'
        + ' for _, r := range table {\n'
        + f'  if len(r.text) != {width} {{ t.Fatal("width") }}\n'
        + extra + '\n }\n}\n', imports=imports)

# The output fits in 1 MiB, but every right-nested concatenation
# recopies the entire growing right operand in the generated Rust.
nested = 'strings.Repeat("x", 1000000)'
for _ in range(31):
    nested = '"a" + (' + nested + ')'
sized_fixture('concat-nested', nested, 1000031)
# For "a" + Repeat("x", n) the conservative work is 2*n+4.
# Exercise exactly the 1-MiB limit in both generated Str ABIs.
def right(n):
    return f'"a" + strings.Repeat("x", {n})'
sized_fixture('concat-edge', right(524286), 524287)
sized_fixture('concat-edge-shared', right(524286), 524287,
              extra='  if strings.Index(r.text, "x") != 1 { t.Fatal("prefix") }')
sized_fixture('concat-over', right(524287), 524288)
# An individually bounded seed plus one one-byte loop append exceeds the
# combined limit. The test checks the actual distinguishable row widths.
fixture('concat-seed', """
type row struct { text string }
var table = []row{{"a" + strings.Repeat("x", 524286)}}
func init() { for range 1 { table = append(table, row{"b"}) } }
func TestFixture(t *testing.T) {
    if len(table) != 2 { t.Fatal("row count") }
    for i, r := range table {
        if i == 0 && len(r.text) != 524287 || i == 1 && r.text != "b" { t.Fatal("seed and append") }
    }
}
""")
# The raw byte literal is materialized once as []byte and once as Str.
sized_fixture('byte-over', 'string([]byte{' + '255,' * 129 + '})', 129, steps=4096,
              imports='"testing"')
sized_fixture('keyed-byte', 'string([]byte{128:255})', 129, imports='"testing"')

for label, call, body in [
        ('effect-input', 'strings.Repeat(effect(), 0)', 'func effect() string { println("input called"); return "x" }'),
        ('effect-count', 'strings.Repeat("", effect())', 'func effect() int { println("count called"); return 0 }'),
        ('negative-count', 'strings.Repeat("", -1)', '')]:
    fixture(label, '''
type row struct { text string }
var table = []row{}
''' + body + '''
func init() { for range 1 { table = append(table, row{''' + call + '''}) } }
func TestFixture(t *testing.T) { if len(table) != 1 { t.Fatal("row count") } }
''')

fixture('slice-shadow', '''
type row struct { tick int }
var i = []int{42}
var table = []row{}
func init() { for i := range 2 { table = append(table, row{i}) } }
func TestFixture(t *testing.T) {
    if len(table) != 2 { t.Fatal("table length") }
    for j, r := range table { if r.tick != j { t.Fatal("loop binding") } }
}
''', imports='"testing"')
PY

tr() {
 "$1" translate --source "$w/$2-go" --package ./sample --tests unit-examples --postprocess none --out "$w/$3"
}
go_case() { (cd -- "$w/$1-go" && go test -p 1 -buildvcs=false -count=1 -v ./sample); }
refuse() {
 local label=$1 detail=$2 compiler=${3:-$c} status=0
 local dest="$w/rust-$label" log="$w/$label.log"
 tr "$compiler" "$label" "rust-$label" >"$log" 2>&1 || status=$?
 if [[ "$status" != 2 || -e "$dest" || -L "$dest" ]] || ! grep -Fq -- "$detail" "$log"; then
  cat -- "$log" >&2
  printf 'Expected atomic refusal (%s), got status %s\n' "$label" "$status" >&2
  return 1
 fi
 grep -F -- "$detail" "$log"
}

# Fail for a plausible diagnostic with the wrong status or a leftover
# crate (including a dangling symlink). Running the helper in an if
# also exercises it with Bash errexit suppressed inside the function.
cat >"$w/poison" <<'POISON'
#!/usr/bin/env bash
set -euo pipefail
while [[ $# -ge 1 && "$1" != --out ]]; do shift; done
[[ $# == 2 ]]
status=2
case "$POISON_MODE" in
 status) status=1 ;;
 crate) mkdir -- "$2"; : >"$2/Cargo.toml" ;;
 dangling) ln -s -- "$2-missing" "$2" ;;
 *) exit 3 ;;
esac
printf '%s\n' 'appended rows must be total' >&2
exit "$status"
POISON
chmod +x "$w/poison"
for poison in status crate dangling; do
 if POISON_MODE="$poison" refuse effect-input 'appended rows must be total' "$w/poison" >"$w/poison-$poison.log" 2>&1; then
  printf 'Poisoned refusal was accepted: %s\n' "$poison" >&2
  exit 1
 fi
 grep -Fq 'appended rows must be total' "$w/poison-$poison.log"
 case "$poison" in
  status) grep -Fq 'got status 1' "$w/poison-$poison.log" ;;
  crate) grep -Fq 'got status 2' "$w/poison-$poison.log"; test -f "$w/rust-effect-input/Cargo.toml" ;;
  dangling) grep -Fq 'got status 2' "$w/poison-$poison.log"; test -L "$w/rust-effect-input" ;;
 esac
 rm -rf -- "$w/rust-effect-input"
done
echo 'PASS: refusal verifier catches a correct diagnostic with exit 1, a leftover crate, or a dangling destination'

for case in zero scope slice-shadow input-budget effect-input effect-count concat-nested concat-edge concat-edge-shared concat-over concat-seed byte-over keyed-byte; do
 go_case "$case" >"$w/go-$case.log" 2>&1
 grep -Fq -- '--- PASS: TestFixture ' "$w/go-$case.log"
done
grep -Fxq 'input called' "$w/go-effect-input.log"
grep -Fxq 'count called' "$w/go-effect-count.log"
if go_case negative-count >"$w/go-negative-count.log" 2>&1; then exit 1; fi
grep -Fq 'negative Repeat count' "$w/go-negative-count.log"
for case in effect-input effect-count negative-count; do refuse "$case" 'appended rows must be total'; done
refuse input-budget 'fixture row or string byte budget exceeded'
for case in concat-nested concat-over keyed-byte; do refuse "$case" 'appended rows must be total'; done
refuse concat-seed 'initial table rows must be total'
refuse byte-over 'fixture row or string byte budget exceeded'

for case in zero scope slice-shadow concat-edge concat-edge-shared; do tr "$c" "$case" "rust-$case"; done
if [[ -n "$unfolded" ]]; then
 tr "$unfolded" zero old-zero
 tr "$unfolded" input-budget old-input-budget
fi
if [[ -n "$unbounded" ]]; then
 for case in concat-nested concat-over concat-seed byte-over; do tr "$unbounded" "$case" "old-$case"; done
fi
python3 -I - "$w" <<'PY'
from pathlib import Path
import sys
w = Path(sys.argv[1])
file = 'src/ported/sample/fixture_test.rs'
zero = (w / 'rust-zero' / file).read_bytes()
scope = (w / 'rust-scope' / file).read_bytes()
literal = b'120,' * 32768
assert len(zero) <= 5000 and literal not in zero and b'go_string::repeat(' not in zero
assert literal not in scope
# A varying loop count and the ordinary test's zero-count Repeat are
# intentionally unchanged. Only certified empty fixture sites fold.
assert scope.count(b'go_string::repeat(') == 2
assert b'pub struct Str(Rc<Vec<u8>>);' in (w / 'rust-concat-edge/src/go_string.rs').read_bytes()
assert b'pub struct Str(Rc<Vec<u8>>, usize, usize);' in (w / 'rust-concat-edge-shared/src/go_string.rs').read_bytes()
old_nested = w / 'old-concat-nested' / file
if old_nested.is_file():
    lowered = old_nested.read_bytes().split(b'_g_fixture_rows.push(', 1)[1].split(b'\n', 1)[0]
    assert lowered.count(b' + &(') == 31
    assert b'(1000000i64)' in lowered
    print('Confirmed prior compiler admits all 31 right-nested copies (31,000,465 right-operand bytes) plus the seed and byte-snapshot over-budget controls')
old = w / 'old-zero' / file
if old.is_file():
    before = old.read_bytes()
    assert before.count(literal) == 32 and before.count(b'go_string::repeat(') == 32
    print(f'Old Repeat witness emits {len(before):,} Rust bytes; repaired emits {len(zero):,}')
    print('Removed 32 repeated copies of the 32 KiB input from the 4096-step loop (4 GiB modeled input copying)')
PY

# Inspect the actual generated global directly in a separate Rust-only
# assertion, rather than requiring a new Go global-slice read lowering.
cat >>"$w/rust-slice-shadow/src/ported/sample/fixture_test.rs" <<'RUST'

#[test]
fn rust_fixture_kept_slice_global() {
    super::g_i.with(|global| assert_eq!((global.len(), global.get(0)), (1, 42)));
}
RUST
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd -- "$w/$1" || exit 1; shift; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" RUST_MIN_STACK=2097152 \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo test --offline --locked --lib "$@")
}
for profile in debug release; do
 flags=(); [[ $profile != release ]] || flags+=(--release)
 for case in zero scope slice-shadow concat-edge concat-edge-shared; do
  if ! native "rust-$case" "${flags[@]}" >"$w/$case-$profile.log" 2>&1; then
   cat "$w/$case-$profile.log" >&2; exit 1
  fi
  count=1; if [[ $case == scope || $case == slice-shadow ]]; then count=2; fi
  grep -Fq "$count passed; 0 failed" "$w/$case-$profile.log"
  if [[ $case == slice-shadow ]]; then
   grep -Fq 'rust_fixture_kept_slice_global ... ok' "$w/$case-$profile.log"
  fi
 done
done
if [[ -n "$unguarded" ]]; then
 tr "$unguarded" slice-shadow old-slice-shadow
 if native old-slice-shadow >"$w/old-slice-shadow.log" 2>&1; then exit 1; fi
 grep -Fq 'error[E0308]' "$w/old-slice-shadow.log"
 grep -Fq 'for g_i in ' "$w/old-slice-shadow.log"
 echo 'Confirmed prior Go-valid slice shadow fails native compilation at g_i (E0308)'
fi
echo 'PASS: 4096 empty Repeat rows, typed count/zero-loop and slice shadow; 1-MiB concat edge under both Str ABIs in Go/debug/release; nine atomic guards'
