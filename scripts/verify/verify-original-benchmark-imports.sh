#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/gopher"}
if [[ $# -eq 0 ]]; then (cd -- "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
agni="$d/upstream/levenshtein-v120"
eaxis="$d/upstream/levenshtein-eaxis-6175ac1"
(cd -- "$agni"; sha256sum -c SHA256SUMS)
python3 -I - "$agni" "$eaxis" <<'PY'
from pathlib import Path
import hashlib, sys
def objecthash(typ, b):
    return hashlib.sha1(typ.encode() + b' ' + str(len(b)).encode() + b'\0' + b).hexdigest()
for base, tree in [(Path(sys.argv[1]),'f37948d236f095ea37cb0faedd8253430c9d2a6d'),
                   (Path(sys.argv[2]),'76db9caed0589d0b59f69bc8c6145e5959137aa2')]:
    entries=[line.split() for line in (base/'CANONICAL-ROOT').read_text().splitlines()]
    gofiles={n for _,_,n in entries if n.endswith('.go')}
    assert gofiles == {p.name for p in base.glob('*.go')} == {'levenshtein.go','levenshtein_test.go'}
    b=bytearray()
    for mode,h,name in sorted(entries,key=lambda e:e[2]+('/' if e[0]=='040000' else '')):
        if mode=='100644':
            assert objecthash('blob',(base/name).read_bytes())==h
        b.extend(mode.lstrip('0').encode()+b' '+name.encode()+b'\0'+bytes.fromhex(h))
    assert objecthash('tree',bytes(b))==tree
PY
mkdir -p "$w"/{modern-selected,second-selected,arbo,trifles/leven,agni121}
for src in "$agni" "$eaxis"; do
 if [[ "$src" == "$agni" ]]; then selected="$w/modern-selected"; else selected="$w/second-selected"; fi
 cp -- "$src/"{levenshtein.go,levenshtein_test.go,go.mod,go.sum} "$selected/"
done
cp -- "$agni/vendor/github.com/arbovm/levenshtein/"{levenshtein.go,LICENSE} "$w/arbo/"
cp -- "$agni/vendor/github.com/dgryski/trifles/leven/leven.go" "$w/trifles/leven/"
cp -- "$agni/vendor/github.com/dgryski/trifles/LICENSE" "$w/trifles/"
cp -- "$agni/"{levenshtein.go,go.mod,License.txt} "$w/agni121/"
cat >"$w/arbo/go.mod" <<'MOD'
module github.com/arbovm/levenshtein

go 1.21
MOD
cat >"$w/trifles/go.mod" <<'MOD'
module github.com/dgryski/trifles

go 1.21
MOD
cat >>"$w/modern-selected/go.mod" <<'MOD'

replace github.com/arbovm/levenshtein v0.0.0-20160628152529-48b4e1c0c4d0 => ../arbo

replace github.com/dgryski/trifles v0.0.0-20230903005119-f50d829f2e54 => ../trifles
MOD
cat >>"$w/second-selected/go.mod" <<'MOD'

replace github.com/agnivade/levenshtein v1.2.1 => ../agni121

replace github.com/arbovm/levenshtein v0.0.0-20160628152529-48b4e1c0c4d0 => ../arbo

replace github.com/dgryski/trifles v0.0.0-20240922021506-5ecb8eeff266 => ../trifles
MOD

# Original source tree is untouched; only the temporary copy of its go.mod
# has an offline replacement appendix. Test the archived vendor graph too.
for f in levenshtein.go levenshtein_test.go go.sum; do
 cmp "$agni/$f" "$w/modern-selected/$f"
 cmp "$eaxis/$f" "$w/second-selected/$f"
done
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
gotest() { (cd "$1"; go test -buildvcs=false -p 1 "$flag" -count=1 -v .); }
gotest "$agni" >"$w/modern-vendored-go.log"
gotest "$w/modern-selected" >"$w/modern-offline-go.log"
gotest "$w/second-selected" >"$w/eaxis-go.log"
for log in modern-vendored-go modern-offline-go; do
 [[ "$(grep -c '^--- PASS:' "$w/$log.log")" == 2 ]]
 grep -F -- '--- PASS: TestSanity ' "$w/$log.log"
 grep -F -- '--- PASS: TestUnicode ' "$w/$log.log"
done
for n in TestComputeDistance TestComputeDistanceUnicode FuzzComputeDistanceDifferent FuzzComputeDistanceEqual; do grep -F -- "--- PASS: $n " "$w/eaxis-go.log"; done
translate() { "$c" translate --source "$1" --package . --tests unit-examples --append-profile "$profile" --postprocess none --out "$2"; }
translate "$w/modern-selected" "$w/rust"
translate "$w/modern-selected" "$w/twin"
diff -rq "$w/rust" "$w/twin"
translate "$w/second-selected" "$w/eaxis-rust"
translate "$w/second-selected" "$w/eaxis-twin"
diff -rq "$w/eaxis-rust" "$w/eaxis-twin"
python3 -I - "$w/eaxis-twin" "$eaxis" "$w/agni121" <<'PYEXACT'
import hashlib, json, sys
from pathlib import Path
r,u,dep=map(Path,sys.argv[1:])
m=json.loads((r/'go2rust-manifest.json').read_text())
assert {(f['go'],f['role'],f['rust']) for f in m['files']}=={
    ('levenshtein.go','production','src/ported/levenshtein.rs'),
    ('levenshtein_test.go','test','src/ported/levenshtein_test.rs')}
for f in m['files']:
    assert f['sha256']==hashlib.sha256((u/f['go']).read_bytes()).hexdigest()
    assert (r/f['rust']).is_file()
selection=json.loads((r/'go2rust-test-selection.json').read_text())
roots={(row['kind'],row['name']):row['selected'] for row in selection['roots']}
assert len(roots)==len(selection['roots'])==8
assert roots=={('unit','TestComputeDistance'):True,('unit','TestComputeDistanceUnicode'):True,
               ('benchmark','BenchmarkComputeDistance'):False,
               ('benchmark','BenchmarkComputeDistanceWithThreshold'):False,
               ('benchmark','BenchmarkCompetitors'):False,
               ('benchmark','BenchmarkCompetitorsWithThreshold'):False,
               ('fuzz','FuzzComputeDistanceDifferent'):False,('fuzz','FuzzComputeDistanceEqual'):False}
edges={row['import_path']:row for row in selection['omitted_benchmark_imports']}
assert len(edges)==len(selection['omitted_benchmark_imports'])==3
assert set(edges)=={'github.com/agnivade/levenshtein','github.com/arbovm/levenshtein','github.com/dgryski/trifles/leven'}
proof=edges['github.com/agnivade/levenshtein']
assert proof['go']=='levenshtein_test.go' and proof['go_version']=='go1.26.3'
assert proof['stock_test_harness_imports']==['unicode/utf8']
source,=proof['dependency_go']
assert source['file']=='levenshtein.go' and source['sha256']==hashlib.sha256((dep/'levenshtein.go').read_bytes()).hexdigest()
assert not any('stock_test_harness_imports' in edge for path,edge in edges.items() if path!='github.com/agnivade/levenshtein')
assert not list(r.rglob('*.go'))
PYEXACT
python3 -I - "$w" "$agni" <<'PY'
from pathlib import Path
import hashlib, json, sys
w,u=map(Path,sys.argv[1:])
r=w/'twin'; doc=json.loads((r/'go2rust-test-selection.json').read_text())
m=json.loads((r/'go2rust-manifest.json').read_text())
assert {(f['go'],f['role'],f['rust']) for f in m['files']}=={
 ('levenshtein.go','production','src/ported/levenshtein.rs'),
 ('levenshtein_test.go','test','src/ported/levenshtein_test.rs')}
for f in m['files']:
    assert f['sha256']==hashlib.sha256((u/f['go']).read_bytes()).hexdigest()
    assert (r/f['rust']).is_file()
units={'TestSanity':True,'TestUnicode':True,'BenchmarkSimple':False,'BenchmarkAll':False}
assert len(doc['roots'])==4 and {root['name']:root['selected'] for root in doc['roots']}==units
edges={edge['import_path']:edge for edge in doc['omitted_benchmark_imports']}
assert len(edges)==2 and set(edges)=={'github.com/arbovm/levenshtein','github.com/dgryski/trifles/leven'}
for path,edge in edges.items():
    f,=edge['dependency_go']
    assert edge['go']=='levenshtein_test.go' and edge['go_version']=='go1.26.3'
    assert f['sha256']==hashlib.sha256((u/'vendor'/path/f['file']).read_bytes()).hexdigest()
assert not list(r.rglob('*.go'))
PY
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go unexpectedly on native PATH' >&2; exit 1; fi
rm -rf -- "$w/"{modern-selected,second-selected,arbo,trifles,agni121}
for cfg in debug release; do
 opts=(); [[ $cfg != release ]] || opts=(--release)
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib "${opts[@]}" > "$w/modern-rust-$cfg.log"
 grep -F 'g_TestSanity ... ok' "$w/modern-rust-$cfg.log"
 grep -F 'g_TestUnicode ... ok' "$w/modern-rust-$cfg.log"
 grep -F '2 passed; 0 failed; 0 ignored' "$w/modern-rust-$cfg.log"
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --manifest-path "$w/eaxis-rust/Cargo.toml" --offline --locked --lib "${opts[@]}" > "$w/eaxis-rust-$cfg.log"
 grep -F 'g_TestComputeDistance ... ok' "$w/eaxis-rust-$cfg.log"
 grep -F 'g_TestComputeDistanceUnicode ... ok' "$w/eaxis-rust-$cfg.log"
 grep -F '2 passed; 0 failed; 0 ignored' "$w/eaxis-rust-$cfg.log"
done
if [[ -n ${BENCH_IMPORT_EVIDENCE:-} ]]; then
 parent=$(cd -- "$(dirname -- "$BENCH_IMPORT_EVIDENCE")" && pwd -P)
 out="$parent/$(basename -- "$BENCH_IMPORT_EVIDENCE")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.original-bench-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 mkdir "$stage/upstream-go"
 cp -a -- "$agni" "$eaxis" "$stage/upstream-go/"
 cp -a -- "$w/twin" "$stage/generated-rust"
 cp -a -- "$w/eaxis-twin" "$stage/eaxis-generated-rust"
 cp -- "$w/"{modern-vendored-go,modern-offline-go,eaxis-go,eaxis-rust-debug,eaxis-rust-release,modern-rust-debug,modern-rust-release}.log "$stage/"
 mv -nT -- "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: all 4 original agnivade/eaxis unit roots in Go and Go-free Rust debug/release, with exact dependency witnesses; eaxis fuzz seeds pass in Go only, workload roots remain explicit omissions'
