#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
o="$d/oracle/stock-hex"
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P)
trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
# Both stock Go source layouts and observable slice capacities are pinned.
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
gr=$(go env GOROOT); gr=$(cd -- "$gr" && pwd -P); export GOROOT="$gr"
toolhome=$(rustc --print sysroot)/bin
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
compiler=$(realpath -- "$compiler")
heap=go1.26.3-linux-amd64-v1-heap
flag=-d=variablemakethreshold=0
(
 cd "$gr/src"
 sha256sum -c "$o/SHA256SUMS"
 go test -p 1 -count=1 -buildvcs=false "-gcflags=all=$flag" -list '^(Test|Benchmark|Example)' encoding/hex >"$w/go-listed"
 go test -p 1 -count=1 -buildvcs=false "-gcflags=all=$flag" -v encoding/hex >"$w/go-original"
)
gen(){
 "$1" translate --source "$gr/src" --package ./encoding/hex --stock-stdlib --tests "$2" \
 --append-profile "$heap" --postprocess none --out "$3"
}
if [[ -n ${STOCK_HEX_BASELINE:-} ]]; then
 if gen "$STOCK_HEX_BASELINE" omit "$w/old" >"$w/old.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/old"
 grep -Eq '"path":"encoding/hex/hex.go".*"line":73' "$w/old.log"
fi
gen "$compiler" omit "$w/hex"
gen "$compiler" omit "$w/repeated"
diff -rq "$w/hex" "$w/repeated"
diff -rq "$d/generated/go-stock-hex" "$w/hex"
# If native unit coverage advances, this assertion deliberately needs an
# updated coverage receipt rather than silently counting an unrun suite.
if gen "$compiler" unit-examples "$w/unrun-original" >"$w/unit-examples.log" 2>&1; then
 echo 'Requalify original encoding/hex tests before claiming native coverage' >&2
 exit 1
else
 test "$?" = 2
fi
test ! -e "$w/unrun-original"
grep -Eq '"path":"encoding/hex/hex_test.go".*"line":51.*table may only be ranged with fresh local variables' "$w/unit-examples.log"

python3 -E - "$o" "$gr/src" "$w/hex" "$w/go-listed" "$w/go-original" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
o, src, crate, listed, tested = map(Path,sys.argv[1:])
r=json.loads((o/'selection.json').read_text())
assert r['rust_original_test_roots']==[]
def exact(key,n):
    vals=r[key]
    assert len(vals)==len(set(vals))==n,key
    return set(vals)
units=exact('go_unit_roots',12)
examples=exact('go_example_roots',6)
benches=exact('go_benchmark_roots_not_run',4)
listed=re.findall(r'^(?:Test|Example|Benchmark)\w+$',listed.read_text(),re.M)
tested=re.findall(r'^--- PASS: (\w+) ',tested.read_text(),re.M)
assert len(listed)==len(units|examples|benches) and set(listed)==units|examples|benches
assert len(tested)==len(units|examples) and set(tested)==units|examples
m=json.loads((crate/'go2rust-manifest.json').read_text())
f,=m['files']
assert f=={'go':'encoding/hex/hex.go','rust':'src/ported/encoding/hex/hex.rs',
          'package':'encoding/hex','role':'production','sha256':hashlib.sha256((src/f['go']).read_bytes()).hexdigest()}
assert m['not_selected']==['encoding/hex/example_test.go','encoding/hex/hex_test.go']
production=exact('production',12)
assert set(re.findall(r'^func ([A-Z]\w*)\(', (src/f['go']).read_text(), re.M))==production
assert set(re.findall(r'^pub fn g_([A-Z]\w*)\(', (crate/f['rust']).read_text(), re.M))==production|{'Read','Write','Close'}
assert not list(crate.rglob('*.go'))
assert json.loads((crate/'go2rust-append-profile.json').read_text())['profile']=='go1.26.3-linux-amd64-v1-heap'
adapters=json.loads((crate/'go2rust-stdlib-adapters.json').read_text())['provided']
assert {'strings.Builder (addressable zero locals, no value copies)',
        'strings.Builder.Grow (reserved bytes, not exact allocator capacity)',
        'slices.Grow (builtin scalar slices, pinned Go heap capacity)'}<=set(adapters)
PY
test "$(python3 -E "$o/cases.py" "$w/cases")" = '1186 B=760 E=256 N=10 S=160'
cp "$o/probe.go.in" "$w/probe.go"
(cd "$gr/src"; go build -p 1 -buildvcs=false "-gcflags=all=$flag" -o "$w/go-probe" "$w/probe.go")
"$w/go-probe" <"$w/cases" >"$w/go.out"
test "$(wc -l <"$w/go.out")" = 1186
printf '%s  %s\n' '7cba5975ae15e6cf260e385d305ca5dce86a162af93f089a334449ff718eccfe' "$w/go.out" | sha256sum -c
bash "$o/controls.sh" "$compiler" "$w"

# Only the new crates and independent Rust driver are consumed from here.
# Preserve the archive as compared above, with no generated harness edits.
rm -rf -- "$w/control-source" "$w/probe.go"
mkdir -p "$w/hex/examples" "$w/tools" "$w/home/tmp"
mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/hex/src/lib.rs")
test -n "$mod"
sed "s/@HEX@/$mod/g" "$o/probe.rs.in" >"$w/hex/examples/probe.rs"
for x in cargo rustc rustdoc; do ln -s "$toolhome/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native() {
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings cargo "$@")
}
for profile in debug release; do
 flags=(); [[ $profile != release ]] || flags+=(--release)
 native "$w/hex" run --example probe --offline --locked --quiet "${flags[@]}" <"$w/cases" >"$w/rust-$profile.out"
 cmp "$w/go.out" "$w/rust-$profile.out"
 native "$w/rust-control-ok" run --offline --locked --quiet "${flags[@]}" >"$w/rust-control-$profile.out"
 cmp "$w/go-control-ok.out" "$w/rust-control-$profile.out"
 native "$w/rust-control-forwarded" run --offline --locked --quiet "${flags[@]}" >"$w/rust-forwarded-$profile.out"
 cmp "$w/go-control-forwarded.out" "$w/rust-forwarded-$profile.out"
 for failure in grow_negative grow_nil; do
  if native "$w/rust-control-$failure" run --offline --locked --quiet "${flags[@]}" >"$w/rust-$failure-$profile.out" 2>"$w/rust-$failure-$profile.err"; then exit 1; fi
  test "$(head -1 "$w/go-control-$failure.out")" = "$(head -1 "$w/rust-$failure-$profile.out")"
 done
 grep -Fq 'strings.Builder.Grow: negative count' "$w/rust-grow_negative-$profile.err"
 grep -Eqi 'nil (Go )?pointer' "$w/rust-grow_nil-$profile.err"
done
# Canary: an accepted, wrong digit must be observed by the same unedited
# production caller. Run in the private copy, never in the archive.
python3 -E - "$w/hex/src/ported/encoding/hex/hex.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
old='&[48,49,50,51,52,53,54,55,56,57,97,98,99,100,101,102,]'
assert s.count(old)==2
p.write_text(s.replace(old,'&[49,49,50,51,52,53,54,55,56,57,97,98,99,100,101,102,]',1))
PY
native "$w/hex" run --example probe --offline --locked --quiet <"$w/cases" >"$w/mutant.out"
test "$(wc -l <"$w/mutant.out")" = 1186
if cmp -s "$w/go.out" "$w/mutant.out"; then exit 1; fi
if [[ -n ${STOCK_HEX_REPLAY_OUT:-} ]]; then
 mkdir -- "$STOCK_HEX_REPLAY_OUT"
 cp -- "$w"/{go-listed,go-original,unit-examples.log,cases,go.out,rust-debug.out,rust-release.out,mutant.out} "$STOCK_HEX_REPLAY_OUT"
 cp -- "$w"/{go-control-*.out,rust-control-*.out,rust-forwarded-*.out,rust-grow_*.out,rust-grow_*.err,refused-control-*.log} "$STOCK_HEX_REPLAY_OUT"
fi
echo 'PASS: stock encoding/hex, 12 production functions, 1186 byte-exact Go/Rust comparisons in both profiles, 22 atomic negative controls, mutation detected (this production-only replay runs no native original tests)'
