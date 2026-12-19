#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
stage=''
trap 'if [[ -n $stage ]]; then rm -rf -- "$stage"; fi; rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local CARGO_BUILD_JOBS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
src="$d/upstream/sortorder-edc3fa9"
(cd "$src"; sha256sum -c SHA256SUMS
 while read -r sha f; do test "$(git hash-object "$f")" = "$sha"; done <GIT-BLOBS
 go test -p 1 -buildvcs=false -count=1 -run '^Test' -v .) >"$w/go.all"
printf '%s\n' TestNaturalCompare TestNaturalCompareSlices TestNaturalLess TestStringSort >"$w/wanted"
sed -n 's/^--- PASS: \(Test[^ ]*\) .*$/\1/p' "$w/go.all" | LC_ALL=C sort | cmp - "$w/wanted"
for sub in less greater equal; do grep -Fq -- "--- PASS: TestNaturalCompare/$sub " "$w/go.all"; done
mkdir -p "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo "unexpected Go executable on the native Rust PATH" >&2
 exit 1
fi
for n in rust twin; do
 "$c" translate --source "$src" --package . --tests unit-examples --postprocess none --out "$w/$n"
done
diff -rq -- "$w/rust" "$w/twin"
python3 -I - "$w/rust" "$src" <<'PY'
from pathlib import Path
import json,hashlib,sys
r,src=map(Path,sys.argv[1:])
m=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go'] for x in m['files']}=={'doc.go','natsort.go','natsort_test.go'}
for f in m['files']:
    n=f['go']
    assert f['sha256']==hashlib.sha256((src/n).read_bytes()).hexdigest()
    assert f['role']==('test' if n.endswith('_test.go') else 'production')
    assert f['rust']=='src/ported/'+n.removesuffix('.go')+'.rs'
    assert (r/f['rust']).is_file()
l=json.loads((r/'go2rust-test-selection.json').read_text())
assert l['mode']=='unit-examples' and l['package']=='github.com/fvbommel/sortorder'
assert {f['name'] for f in l['roots'] if f['selected']}=={'TestStringSort','TestNaturalCompare','TestNaturalCompareSlices','TestNaturalLess'}
assert {f['name'] for f in l['roots'] if not f['selected']}=={'BenchmarkStdStringSort','BenchmarkNaturalStringSort','BenchmarkStdStringLess','BenchmarkNaturalLess'}
assert len(l['roots'])==8 and all(x['go']=='natsort_test.go' for x in l['roots'])
assert {f['name'] for f in l['omitted_benchmark_fixture_graph']}=={'testSet','generator','generator.NextInt','generator.NextString'}
q=l['omitted_benchmark_imports']
assert len(q)==1 and q[0]['go']=='natsort_test.go' and q[0]['import_path']=='math/rand'
assert q[0]['init_proof']=='already in the ordinary Go testing dependency closure'
test=(r/'src/ported/natsort_test.rs').read_text()
assert 'benchmark' not in test.lower()
assert 'RGBA-AUDIT' not in test and '_g_error_line.push(0x60)' in test
assert not set(r.glob('src/*rand*'))
PY
for mode in debug release; do
  flags=(); if [[ $mode == release ]]; then flags=(--release); fi
  PATH="$w/tools" HOME="$w/home" cargo test --offline --locked --lib "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" >"$w/$mode.all" 2>&1
  sed -n 's/^test .*::g_\(Test[^ ]*\) .* ok$/\1/p' "$w/$mode.all" | LC_ALL=C sort | cmp - "$w/wanted"
done
python3 -I - "$w/rust/src/ported/natsort.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
expr=r'(pub fn g_NaturalCompare\([^\n]+\) -> i64 \{\n)'
s,n=re.subn(expr,r'\1return 0i64;\n',s,count=1)
assert n==1
p.write_text(s)
PY
rc=0
PATH="$w/tools" HOME="$w/home" cargo test --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" >"$w/mutant.all" 2>&1 || rc=$?
test "$rc" = 101
grep -Eq '^test .*::g_TestNaturalCompare \.\.\. FAILED$' "$w/mutant.all"
(cd "$src"; sha256sum -c SHA256SUMS >/dev/null)
if [[ -n ${SORTORDER_UNITS_OUTPUT:-} ]]; then
 out=$(realpath -m -- "$SORTORDER_UNITS_OUTPUT")
 [[ ! -e $out && ! -L $out && -d $(dirname -- "$out") ]]
 stage=$(mktemp -d -- "$(dirname -- "$out")/.sortorder-units.XXXXXXXX")
 mkdir "$stage/payload"
 cp -a -- "$w/twin" "$stage/payload/generated-rust"
 cp -- "$w/go.all" "$w/debug.all" "$w/release.all" "$w/mutant.all" "$stage/payload/"
 mv -nT -- "$stage/payload" "$out"
 [[ ! -e $stage/payload && ! -L $stage/payload && -d $out && ! -L $out ]]
fi
printf 'Sortorder: four unchanged semantic units are native in both Rust profiles, four benchmarks are explicitly excluded, comparator mutant detected\n'
