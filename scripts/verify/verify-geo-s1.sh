#!/usr/bin/env bash
# Usage: [GEO_S1_OUTPUT=/dir] ./verify-geo-s1.sh [go2rust]
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [compiler]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
sys=$(rustc --print sysroot)/bin
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}; s="$d/upstream/geo-s1"; o="$d/oracle/geo-s1"
heap=-gcflags=all=-d=variablemakethreshold=0
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
(cd "$s"; sha256sum -c SHA256SUMS; go test -p 1 -buildvcs=false "$heap" -count=1 -v ./s1) >"$w/go.log"
translate() {
 local out=$1; shift
 "$c" translate --source "$s" --package ./s1 --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$out" "$@"
}
rc=0
translate "$w/no-opt-in" >"$w/refused.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/no-opt-in" && ! -L "$w/no-opt-in" ]]
grep -Fq 'requires --allow-host-trig; it is not bit-identical to Go' "$w/refused.log"
# A formatting method that observes mutable package state is not a
# certified pure numeric renderer and must not be implicitly invoked.
mkdir "$w/effectful"
printf 'module example.org/effectful-stringer

go 1.26.3
' >"$w/effectful/go.mod"
cat >"$w/effectful/p.go" <<'GO'
package p

import "strconv"

type angle float64
var live int
func (a angle) String() string {
	return strconv.FormatFloat(float64(live), 'f', 7, 64)
}
GO
cat >"$w/effectful/p_test.go" <<'GO'
package p

import "testing"

func TestState(t *testing.T) { t.Errorf("%v", angle(2)) }
GO
rc=0
"$c" translate --source "$w/effectful" --package . --tests include --postprocess none --out "$w/effectful-rust" >"$w/effect.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/effectful-rust" && ! -L "$w/effectful-rust" ]]
grep -Fq 'format supports exact builtin scalars' "$w/effect.log"
translate "$w/rust" --allow-host-trig
translate "$w/repeat" --allow-host-trig
diff -rq -- "$w/rust" "$w/repeat"
python3 -I - "$s" "$w" "$o" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
s,w,o=map(Path,sys.argv[1:])
pkg='p_'+hashlib.sha256(b'github.com/golang/geo/s1').hexdigest()[:16]
for target in ('rust','repeat'):
    r=w/target
    manifest=json.loads((r/'go2rust-manifest.json').read_text())
    rows=manifest['files']
    assert len(rows)==8 and {x['go'] for x in rows}=={'s1/'+x.name for x in (s/'s1').glob('*.go')}
    assert not manifest['not_selected'] and not (r/'go2rust-test-selection.json').exists()
    assert sum(x['role']=='production' for x in rows)==4
    for x in rows:
        assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs'
        assert x['sha256']==hashlib.sha256((s/x['go']).read_bytes()).hexdigest()
    assert not list(r.rglob('*.go'))
    floats=json.loads((r/'go2rust-float-profile.json').read_text())
    assert floats['host_trig_not_go_bit_identical']==['math.Asin','math.Atan','math.Cos','math.Sin','math.Tan']
    assert {'math.Remainder','math.Nextafter'} <= set(floats['adapters'])
    crate=re.search(r'^name = "([^"]+)"',(r/'Cargo.toml').read_text(),re.M).group(1).replace('-','_')
    (r/'examples').mkdir()
    (r/'examples/probe.rs').write_text((o/'probe.rs.in').read_text().replace('PKG',pkg).replace('go2rust_output',crate))
PY
python3 -I "$o/tape.py" "$w/tape"
cp -R "$s" "$w/go-input"
mkdir -p "$w/go-input/cmd/probe"; cp "$o/probe.go.in" "$w/go-input/cmd/probe/main.go"
(cd "$w/go-input"; go run -p 1 -buildvcs=false "$heap" ./cmd/probe) <"$w/tape" >"$w/expected"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local target=$1; shift
 (cd "$target"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags+=(--release); fi
 native "$w/rust" test --lib --locked --offline "${flags[@]}" >"$w/$profile-test.log" 2>&1
 native "$w/rust" run --locked --offline --quiet "${flags[@]}" --example probe <"$w/tape" >"$w/$profile"
 python3 -I "$o/compare.py" "$w/expected" "$w/$profile"
done
python3 -I - "$w" <<'PY'
import re,sys
from pathlib import Path
w=Path(sys.argv[1])
original=set(re.findall(r'^--- PASS: ((?:Test|Example)\w+) ',(w/'go.log').read_text(),re.M))
assert len(original)==31 and 'ExampleInterval_DirectedHausdorffDistance' in original
for profile in ('debug','release'):
    seen=re.findall(r'^test \S+::g_(\w+) \.\.\. ok$',(w/f'{profile}-test.log').read_text(),re.M)
    assert len(seen)==31 and set(seen)==original
p=w/'repeat/src/ported/s1/interval.rs'
code,n=re.subn(r'(^pub fn g_Contains\(.*?\{\n)',r'\1return false;\n',p.read_text(),flags=re.M)
assert n==1
p.write_text(code)
PY
# Remainder and Nextafter are exact independently of the geometry
# profile: use arbitrary binary64 pairs, including subnormals and ties.
mkdir "$w/edge-source"
printf 'module edge.local/m

go 1.26.3
' >"$w/edge-source/go.mod"
cp "$o/edge.go.in" "$w/edge-source/p.go"
"$c" translate --source "$w/edge-source" --package . --tests omit --postprocess none --out "$w/edge-rust"
pkg=p_$(printf edge.local/m | sha256sum | cut -c1-16)
mkdir "$w/edge-rust/examples"
sed "s/PKG/$pkg/" "$o/edge-probe.rs.in" >"$w/edge-rust/examples/probe.rs"
cp "$o/edge-probe.go.in" "$w/edge-probe.go"
python3 -I "$o/edge-tape.py" >"$w/edge-tape"
(cd "$w"; go run -p 1 -buildvcs=false edge-probe.go) <"$w/edge-tape" >"$w/edge-expected"
native "$w/edge-rust" run --locked --offline --quiet --release --example probe <"$w/edge-tape" >"$w/edge-actual"
[[ $(wc -l <"$w/edge-expected") == 33552 ]]
cmp "$w/edge-expected" "$w/edge-actual"
echo '33,552 independent raw binary64 pair results for Remainder and Nextafter (exact except NaN payloads).'
# Test the exact emitted diagnostic primitive against native Go. Includes
# the deterministic decimal-midpoint cases that differ from uncorrected Rust.
python3 -I "$o/diag-tape.py" >"$w/diag-tape"
cp "$o/diag.go.in" "$w/diag.go"
(cd "$w"; go run -p 1 -buildvcs=false diag.go) <"$w/diag-tape" >"$w/go-diagnostics"
sed -n '/^pub(crate) fn append_test_short_f64/,/^}/p' "$w/rust/src/go_string.rs" >"$w/diag.rs"
cat "$o/diag.rs.in" >>"$w/diag.rs"
env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" "$w/tools/rustc" --edition 2021 -O "$w/diag.rs" -o "$w/diag"
env -i PATH="$w/tools" "$w/diag" <"$w/diag-tape" >"$w/rust-diagnostics"
[[ $(wc -l <"$w/go-diagnostics") == 100007 ]]
cmp "$w/go-diagnostics" "$w/rust-diagnostics"
echo '100,007 byte-identical shortest binary64 diagnostic rows, including decimal midpoint cases.'
if native "$w/repeat" test --lib --locked --offline --release >"$w/mutant.log" 2>&1; then
 echo 'interval membership mutant escaped the original suite' >&2; exit 1
fi
grep -Fq '::g_TestContains ... FAILED' "$w/mutant.log"
if [[ -n ${GEO_S1_OUTPUT:-} ]]; then
 archive=$(realpath -m -- "$GEO_S1_OUTPUT")
 mkdir -p -- "$archive"
 [[ ! -e "$archive/generated-rust" && ! -L "$archive/generated-rust" ]]
 mkdir "$archive/generated-rust"
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$archive/generated-rust"; tar -xf -)
 cp "$w/go.log" "$w/refused.log" "$w/debug-test.log" "$w/release-test.log" "$archive/"
fi
echo 'PASS: all 30 unchanged golang/geo s1 original units and the original stdout example in both Go-free Rust profiles; known-bad membership rejected.'
