#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 GOMAXPROCS=1 CGO_ENABLED=0 GOWORK=off GOENV=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# -eq 0 ]]; then (cd -- "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -- "$c")
u="$d/upstream/go-lttb-cf56b75"
(cd -- "$u"; sha256sum -c SHA256SUMS)
python3 -I - "$u" <<'PYTREE'
from pathlib import Path
import hashlib, sys
u = Path(sys.argv[1])
pins = dict(reversed(line.split()) for line in (u / 'GIT-BLOBS').read_text().splitlines())
assert set(pins) == {'README', 'bench_test.go', 'lttb.go', 'lttb_test.go'}
assert {f.name for f in u.glob('*.go')} == {'bench_test.go', 'lttb.go', 'lttb_test.go'}
def object_hash(kind, raw):
    return hashlib.sha1(kind.encode() + b' ' + str(len(raw)).encode() + b'\0' + raw).hexdigest()
payload = bytearray()
for name, expected in sorted(pins.items()):
    actual = object_hash('blob', (u / name).read_bytes())
    assert actual == expected, name
    payload.extend(b'100644 ' + name.encode() + b'\0' + bytes.fromhex(actual))
assert object_hash('tree', payload) == 'e72d3d9e54632a7c07a82c565b1b8afbe6b7b127'
assert object_hash('blob', (u / 'LICENSE').read_bytes()) == 'f35c67b9a2f1459000ba94d6a7ade0c7f21b29bc'
PYTREE
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
cp -a -- "$u" "$w/upstream"
(cd -- "$w/upstream"; go test -p 1 "$flag" -count=1 -v .) > "$w/go-test.log"
[[ "$(grep -c '^--- PASS:' "$w/go-test.log")" == 1 ]]
grep -F -- '--- PASS: TestPointSelectionWithZeroArea' "$w/go-test.log"
for out in rust twin; do
 "$c" translate --source "$w/upstream" --package . --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/$out"
done
diff -rq -- "$w/rust" "$w/twin"
python3 -I - "$w" <<'PY'
from pathlib import Path
import hashlib, json, sys
w = Path(sys.argv[1])
r = w / 'rust'
m = json.loads((r / 'go2rust-manifest.json').read_text())
assert {(f['go'], f['role']) for f in m['files']} == {('lttb.go', 'production'), ('lttb_test.go', 'test'), ('bench_test.go', 'test')}
assert len(m['files']) == 3 and not m['not_selected']
assert b'g_BenchmarkLTTB' not in (r / 'src/ported/bench_test.rs').read_bytes()
for f in m['files']:
    assert f['sha256'] == hashlib.sha256((w / 'upstream' / f['go']).read_bytes()).hexdigest()
    assert (r / f['rust']).is_file()
roots = json.loads((r / 'go2rust-test-selection.json').read_text())['roots']
assert len(roots) == 2
unit, = [x for x in roots if x['selected']]
benchmark, = [x for x in roots if not x['selected']]
assert (unit['name'],unit['kind'],unit['go']) == ('TestPointSelectionWithZeroArea','unit','lttb_test.go')
assert (benchmark['name'],benchmark['kind'],benchmark['go'],benchmark['reason']) == (
    'BenchmarkLTTB','benchmark','bench_test.go','benchmark workload excluded by --tests unit-examples')
assert not list(r.rglob('*.go'))
PY
bench_rc=0
"$c" translate --source "$w/upstream" --package . --bench-replay 7 --append-profile "$profile" --postprocess none --out "$w/unsupported-benchmark" > "$w/benchmark-frontier.log" 2>&1 || bench_rc=$?
[[ $bench_rc == 2 && ! -e "$w/unsupported-benchmark" && ! -L "$w/unsupported-benchmark" ]]
grep -F 'passing a global record table requires a proven range-only slice formal' "$w/benchmark-frontier.log"

mkdir -p "$w/upstream/cmd/probe" "$w/rust/src/bin"
cp "$d/oracle/go-lttb/probe.go.in" "$w/upstream/cmd/probe/main.go"
(cd "$w/upstream"; go build -p 1 "$flag" -trimpath -buildvcs=false -o "$w/go-probe" ./cmd/probe)
python3 -I - "$d" "$w" <<'PY'
from pathlib import Path
import hashlib, sys
d,w=map(Path,sys.argv[1:])
name = 'p_' + hashlib.sha256(b'github.com/dgryski/go-lttb').hexdigest()[:16]
s = (d/'oracle/go-lttb/probe.rs.in').read_text()
(w/'rust/src/bin/probe.rs').write_text(s.replace('__PACKAGE__',name))
PY
python3 -I "$d/oracle/go-lttb/cases.py" "$w/input"
"$w/go-probe" < "$w/input" > "$w/go-rows"
[[ "$(wc -l < "$w/go-rows")" == 4096 ]]

mkdir -p "$w/witness" "$w/denied" "$w/ordered"
for x in witness denied ordered; do
 printf 'module example.invalid/lttb-%s\n\ngo 1.26\n' "$x" > "$w/$x/go.mod"
done
printf 'package p\ntype Point struct {X float64}\n' > "$w/witness/p.go"
cat > "$w/witness/p_test.go" <<'GO'
package p
import ("reflect"; "testing")
func TestEquality(t *testing.T) {
    var nilPoints []Point
    empty := []Point{}
    if reflect.DeepEqual(nilPoints, empty) || !reflect.DeepEqual(nilPoints,nilPoints) || !reflect.DeepEqual(empty, make([]Point,0)) { t.Fatal("nil versus empty") }
    zero := float64(0)
    nan := zero / zero
    values := []Point{{nan}, {nan}}
    if !reflect.DeepEqual(values[0:1],values[0:1:1]) || reflect.DeepEqual(values[0:1],values[1:2]) || reflect.DeepEqual(values,[]Point{{nan},{nan}}) || reflect.DeepEqual(values,values[:1]) { t.Fatal("identity or IEEE element comparison") }
    signed := []Point{{-zero}}
    if !reflect.DeepEqual(signed,[]Point{{zero}}) || reflect.DeepEqual(signed,[]Point{{1}}) {t.Fatal("signed zero or distinct finite values")}
}
GO
printf 'package p\ntype A struct{X int};type B struct{X int}\n' > "$w/denied/p.go"
cat > "$w/denied/p_test.go" <<'GO'
package p
import ("reflect"; "testing")
func TestDifferentTypes(t *testing.T) { if reflect.DeepEqual([]A{{1}},[]B{{1}}){t.Fatal("distinct types")}}
GO
cat > "$w/ordered/p.go" <<'GO'
package p
type Point struct{ X int }
func mark(b []byte) int { b[0]=7; return 1 }
func BadOrder(divisor int, b []byte) int {return 10/divisor + mark(b)}
GO
cat > "$w/ordered/p_test.go" <<'GO'
package p
import ("reflect"; "testing")
func TestActualGoOrder(t *testing.T) {
    if !reflect.DeepEqual([]Point{{1}},[]Point{{1}}){t.Fatal("values")}
    b:=[]byte{0}
    defer func(){if recover()==nil || b[0]!=7 {t.Fatal("Go skipped the effect before the trap")}}()
    BadOrder(0,b)
}
GO
for x in witness denied ordered; do
 (cd "$w/$x"; go test -count=1 .)
done
"$c" translate --source "$w/witness" --package . --tests unit-examples --postprocess none --out "$w/witness-rust"
for x in denied ordered; do
 rc=0
 "$c" translate --source "$w/$x" --package . --tests unit-examples --postprocess none --out "$w/$x-rust" > "$w/$x.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/$x-rust && ! -L $w/$x-rust ]]
done
grep -F 'test DeepEqual requires identical scalar' "$w/denied.log"
grep -F 'mix calls with potentially trapping operands' "$w/ordered.log"

sys="$(rustc --print sysroot)/bin"
mkdir -- "$w/tools" "$w/home"
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly present on native PATH' >&2; exit 1
fi
rm -rf -- "$w/upstream" "$w/witness" "$w/denied" "$w/ordered"
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
 native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/rust-$profile-test.log"
 grep -F 'g_TestPointSelectionWithZeroArea ... ok' "$w/rust-$profile-test.log"
 native test --manifest-path "$w/witness-rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/witness-$profile-test.log"
 grep -F 'g_TestEquality ... ok' "$w/witness-$profile-test.log"
 native run --manifest-path "$w/rust/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/input" > "$w/rust-$profile-rows"
 cmp "$w/go-rows" "$w/rust-$profile-rows"
done
python3 -I - "$w/rust/src/ported/lttb.rs" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text()
needle='let mut g_maxArea: f64 = f64::from_bits(0xbff0000000000000_u64);'
assert s.count(needle)==1
p.write_text(s.replace(needle,'let mut g_maxArea: f64 = 0.0;',1))
PY
rc=0
native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -F 'g_TestPointSelectionWithZeroArea ... FAILED' "$w/mutant.log"
grep -F 'want [{0 0}' "$w/mutant.log"

if [[ -n ${LTTB_REPLAY_OUT:-} ]]; then
  out=$LTTB_REPLAY_OUT
  parent=$(cd -- "$(dirname -- "$out")" && pwd -P)
  out="$parent/$(basename -- "$out")"
  [[ ! -e "$out" && ! -L "$out" ]]
  stage=$(mktemp -d "$parent/.lttb-proof.XXXXXXXX")
  trap 'rm -rf -- "$w" "$stage"' EXIT
  cp -a -- "$w/twin" "$stage/generated-rust"
  cp -a -- "$u" "$stage/upstream-go"
  cp -- "$w/go-test.log" "$w/rust-debug-test.log" "$w/rust-release-test.log" "$w/benchmark-frontier.log" "$stage/"
  mv -nT -- "$stage" "$out"
  [[ ! -e "$stage" ]]
fi
sha256sum "$w/go-rows" | cut -d' ' -f1
echo 'PASS: full pre-golden LTTB tree; all original units in Go and Go-free Rust debug/release; sole benchmark explicitly excluded; 4096 exact cases per profile; regression mutation detected'
