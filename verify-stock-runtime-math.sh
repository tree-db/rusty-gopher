#!/usr/bin/env bash
# Check the only original Go unit root plus an independent arithmetic tape.
set -euo pipefail
(( $# <= 2 )) || { echo "usage: $0 [candidate] [baseline]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")" && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp,bad}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' && $(rustc --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
gr=$(go env GOROOT)
o="$d/oracle/stock-runtime-math"
(cd "$gr/src"; sha256sum -c "$o/SHA256SUMS"; go test -p 1 -buildvcs=false -count=1 -v internal/runtime/math) >"$w/go.log"
translate() {
 "$1" translate --source "$gr/src" --package ./internal/runtime/math --stdlib-dependency internal/goarch --stock-stdlib \
   --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
if [[ -n "${2:-}" ]]; then
 rc=0; translate "$(realpath -e "$2")" "$w/baseline" >"$w/base.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/baseline" && ! -L "$w/baseline" ]]
 grep -Fq 'nonconstant global table element' "$w/base.log"
fi
translate "$c" "$w/rust"
translate "$c" "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
python3 -I - "$w" "$o" <<'PY'
import hashlib, json, random, re, sys
from pathlib import Path
w, o = map(Path, sys.argv[1:])
assert re.findall(r'^--- PASS: (\w+) ', (w/'go.log').read_text(), re.M) == ['TestMulUintptr']
paths = dict(line.split()[::-1] for line in (o/'SHA256SUMS').read_text().splitlines())
bases = (w/'rust', w/'repeat')
files = json.loads((bases[0]/'go2rust-manifest.json').read_text())['files']
assert len(files)==5 and {row['go']:row['sha256'] for row in files} == paths
for row in files:
    assert row['rust'] == 'src/ported/' + row['go'].removesuffix('.go') + '.rs'
r = json.loads((bases[0]/'go2rust-test-selection.json').read_text())['roots']
assert [(x['name'], x['kind'], x['selected']) for x in r] == [
    ('TestMulUintptr', 'unit', True), ('BenchmarkMulUintptr', 'benchmark', False)]
assert r[1]['reason']=='benchmark workload excluded by --tests unit-examples'
assert not list(bases[0].rglob('*.go'))
rng = random.Random(0xC45E)
mask = 2**64-1
edges = [0,1,2,3,2**16-1,2**16,2**32-1,2**32,2**32+1,2**63-1,2**63,2**63+1,mask-1,mask]
tape = [(a,b,c) for a in edges for b in edges for c in (0,1)]
tape += [(rng.getrandbits(64),rng.getrandbits(64),rng.randrange(2)) for _ in range(2500)]
tape += [(rng.getrandbits(32),rng.getrandbits(32),rng.randrange(2)) for _ in range(1204)]
assert len(tape) == 4096
(w/'tape').write_text(''.join('%d %d %d\n' % row for row in tape))
with (w/'expected').open('w') as f:
    for a,b,c in tape:
        p=a*b; sm=a+b+c
        print(p&mask,int(p>mask),p>>64,p&mask,sm&mask,sm>>64,file=f)
pkg = 'p_'+hashlib.sha256(b'internal/runtime/math').hexdigest()[:16]
(bases[0]/'examples').mkdir()
(bases[0]/'examples/probe.rs').write_text((o/'driver.rs.in').read_text().replace('PKG',pkg))
native = bases[1]/'src/ported/internal/runtime/math/math.rs'
mutated,n = re.subn(r'let mut g_overflow: bool = [^\n]*;', 'let mut g_overflow: bool = false;', native.read_text())
assert n == 1
native.write_text(mutated)
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local src=$1; shift
 (cd "$src"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ $mode == release ]]; then flags+=(--release); fi
 native "$w/rust" test --locked --offline "${flags[@]}" >"$w/$mode.log" 2>&1
 grep -Eq '::g_TestMulUintptr \.\.\. ok$' "$w/$mode.log"
 native "$w/rust" run --locked --offline --quiet "${flags[@]}" --example probe <"$w/tape" >"$w/$mode"
 cmp "$w/expected" "$w/$mode"
done
if native "$w/repeat" test --locked --offline --release >"$w/mutant.log" 2>&1; then
 echo "broken overflow flag was not caught by the original test" >&2; exit 1
fi
grep -Eq '::g_TestMulUintptr \.\.\. FAILED$' "$w/mutant.log"
cat >"$w/bad/go.mod" <<'GO'
module example.org/grouped-unsafe-global
go 1.26.3
GO
cat >"$w/bad/state.go" <<'GO'
package state
func next() uintptr { return 1 }
var a, b = next(), next()
func Read() uintptr { return a + b }
GO
(cd "$w/bad"; go build -p 1 .)
rc=0; "$c" translate --source "$w/bad" --package . --tests omit --postprocess none --out "$w/bad-output" >"$w/bad.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/bad-output" && ! -L "$w/bad-output" ]]
grep -Fq 'only one read-only global binding per declaration' "$w/bad.log"
echo 'PASS: 5 unchanged Go files, original TestMulUintptr and overflow mutant, 4,096 independent arithmetic rows in each Go-free Rust profile, deterministic emission, and atomic refusal of initialized multi-globals.'
