#!/usr/bin/env bash
# Verify all nine untouched external unit tests and six fixed-count workloads.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
d=${XXH32_COMPILER_SOURCE:-$d}
stock=${XXH32_STOCK:-"$d/upstream/go-lz4-xxh32"}
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
cp -a "$stock" "$w/go"; (cd "$w/go"; sha256sum --check PINNED_SOURCE_SHA256SUMS)
flag=-gcflags=all=-d=variablemakethreshold=0
test "$(cd "$w/go";go list -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}} {{.SFiles}}' ./internal/xxh32)" = \
 '[xxh32zero.go xxh32zero_other.go] [] [xxh32zero_test.go] []'
(cd "$w/go";go test -p 1 -buildvcs=false "$flag" -v -count=1 ./internal/xxh32) >"$w/go-tests"
units=(TestNil TestUnaligned TestZeroBlockSize TestZeroChecksum TestZeroData TestZeroReset TestZeroSize TestZeroSplitData TestZeroSum)
benchmarks=(Benchmark_CRC32 Benchmark_Fnv32 Benchmark_XXH32 Benchmark_XXH32Unaligned Benchmark_XXH32_Checksum Benchmark_XXH32_ChecksumUnaligned)
printf '%s\n' "${units[@]}" | LC_ALL=C sort >"$w/units"
printf '%s\n' "${benchmarks[@]}" | LC_ALL=C sort >"$w/workloads"
awk '/^--- PASS: Test/{print $3}' "$w/go-tests" | LC_ALL=C sort | cmp - "$w/units"
(cd "$w/go";go test -p 1 -buildvcs=false "$flag" -run '^$' -bench '^Benchmark_' -benchtime=7x -count=1 ./internal/xxh32) >"$w/go-bench"
awk '/^Benchmark_/ {sub(/-[0-9]+$/,"",$1); print $1,$2}' "$w/go-bench" | LC_ALL=C sort |
 cmp - <(sed 's/$/ 7/' "$w/workloads")
gopher=${XXH32_COMPILER:-"$w/gopher"}
if [[ -z ${XXH32_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$gopher" .)
fi
translate(){ "$gopher" translate --source "$w/go" --package ./internal/xxh32 --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none "$@"; }
if translate --test-byte-capacity --out "$w/plain" >"$w/no-optin" 2>&1;then
 echo "original workloads were accepted without an explicit fixed count" >&2;exit 1
else test "$?" -eq 2;fi
grep -Fq 'external benchmark requires explicit --bench-replay: Benchmark_XXH32' "$w/no-optin"
test ! -e "$w/plain"
if translate --bench-replay 7 --out "$w/unsafe-default" >"$w/no-capacity" 2>&1;then
 echo "dynamic capacity guard accepted an unqualified local conversion" >&2;exit 1
else test "$?" -eq 2;fi
grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/no-capacity"
test ! -e "$w/unsafe-default"
for target in rust repeat;do translate --test-byte-capacity --bench-replay 7 --out "$w/$target";done
diff -rq "$w/rust" "$w/repeat"
snapshot="$d/generated/lz4-xxh32"
test -d "$snapshot"
diff -rq --exclude=target "$snapshot" "$w/rust"
python3 - "$w/rust" "$w/go" "$w/workloads" <<'PY'
import hashlib,json,sys
from pathlib import Path
r,g,n=map(Path,sys.argv[1:])
expected=set(n.read_text().splitlines())
j=json.loads((r/'go2rust-manifest.json').read_text())
parts={'xxh32zero.go':'production','xxh32zero_other.go':'production','xxh32zero_test.go':'test'}
assert {Path(x['go']).name:x['role'] for x in j['files']}==parts
for x in j['files']:
    assert 'internal/xxh32/' in x['go']
    assert x['rust']=='src/ported/'+x['go'][0:-3]+'.rs'
    assert (r/x['rust']).is_file()
    assert hashlib.sha256((g/x['go']).read_bytes()).hexdigest()==x['sha256']
p='github.com/pierrec/lz4/v4/internal/xxh32'
external=p+'_test ['+p+'.test]'
assert j['test_only_packages']==[external]
assert j['not_selected']==['internal/xxh32/xxh32zero_arm.go']
assert not (r/'src/ported/internal/xxh32/xxh32zero_arm.rs').exists()
b=json.loads((r/'go2rust-benchmark-replay.json').read_text())
assert 'no timing' in b['scope'] and b['iterations']==7 and {x['name'] for x in b['roots']}==expected
assert all(x['go']=='internal/xxh32/xxh32zero_test.go' and x['package']==external and x['reset_timer_markers']==0 for x in b['roots'])
assert len(b['roots'])==6
caps=json.loads((r/'go2rust-test-byte-capacity.json').read_text())
assert caps['profile']=='go1.26.3-linux-amd64-v1-heap'
assert caps['diagnostic_flag'].startswith('-gcflags='+p+'=')
length='zero-copy-classified-length'
assert len(caps['sites'])==5
assert {(x['line'],x['column']):x['cap_rule'] for x in caps['sites']}=={
    (51,11):length, (66,11):length, (80,11):'nonescaping-temp32-or-heap',
    (92,11):length, (103,20):length,
}
for x in caps['sites']:
    assert x['file']=='internal/xxh32/xxh32zero_test.go'
    assert hashlib.sha256((g/x['file']).read_bytes()).hexdigest()==x['go_sha256']
PY
mkdir -p "$w/tools" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
rm -r "$w/go"
native() { (cd "$w/$1";shift;env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"); }
native rust build --offline --locked --lib
for mode in debug release;do
 pars=();[[ $mode != release ]]||pars+=(--release)
 native rust test --offline --locked --lib "${pars[@]}" >"$w/$mode.tests"
 grep -Fq '9 passed; 0 failed; 6 ignored' "$w/$mode.tests"
 sed -n 's/^test .*::g_\(Test[A-Za-z]*\) \.\.\. ok$/\1/p' "$w/$mode.tests" | LC_ALL=C sort | cmp - "$w/units"
 native rust test --offline --locked --lib "${pars[@]}" -- --ignored --list >"$w/$mode.names"
 python3 - "$w/$mode.names" "$w/rust/go2rust-benchmark-replay.json" <<'PY'
from pathlib import Path
import json,sys
obs={s.removesuffix(': test') for s in Path(sys.argv[1]).read_text().splitlines() if s.endswith(': test')}
expected={r['rust_test'] for r in json.loads(Path(sys.argv[2]).read_text())['roots']}
assert obs==expected
PY
 native rust test --offline --locked --lib "${pars[@]}" -- --ignored >"$w/$mode.bench"
 grep -Fq '6 passed; 0 failed; 0 ignored; 0 measured; 9 filtered out' "$w/$mode.bench"
done
# Instrument a separate emitted copy so no original Go, stored output, or
# workload assertions are modified. The original CPU/timing harness is not
# replicated; this checks actual fixed-count Rust loop entry.
python3 - "$w/repeat/src/ported/internal/xxh32/xxh32zero_test.rs" "$w/workloads" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
for name in Path(sys.argv[2]).read_text().splitlines():
    a=s.index('fn g_'+name+'()')
    z=s.find('#[test]',a)
    if z<0:z=len(s)
    body=s[a:z]
    loop=re.search(r'while\s*\((g_[in]) < _g_bench_n\)\s*\{',body)
    assert loop is not None,name
    v=loop[1]
    body,count=re.subn(r"('go_body_\d+: \{\n)",r'\1eprintln!("RG_XXH_LOOP '+name+r'={}",'+v+r');\n',body)
    assert count==1,name
    s=s[:a]+body+s[z:]
p.write_text(s)
PY
for mode in debug release;do
 pars=();[[ $mode != release ]]||pars+=(--release)
 native repeat test --offline --locked --lib "${pars[@]}" -- --ignored --nocapture --test-threads=1 >"$w/$mode.trace" 2>&1
 echo "Verified $mode fixed-count visits:"
 python3 - "$w/$mode.trace" "$w/workloads" <<'PY'
from pathlib import Path
import collections,re,sys
d=collections.defaultdict(list)
for name,i in re.findall(r'RG_XXH_LOOP (Benchmark_[A-Za-z0-9_]+)=(\d+)',Path(sys.argv[1]).read_text()):
    d[name].append(int(i))
assert d=={name:list(range(7)) for name in Path(sys.argv[2]).read_text().splitlines()},dict(d)
for name in sorted(d):
    print(f'{name}: {len(d[name])} ordered entries')
PY
done
# Real registered input checks in the original test must catch a wrong
# checksum, without changing its original vectors or expected hex.
sed -i 's/374761393u32/374761395u32/g' "$w/repeat/src/ported/internal/xxh32/xxh32zero.rs"
grep -Fq 374761395u32 "$w/repeat/src/ported/internal/xxh32/xxh32zero.rs"
if native repeat test --offline --locked --lib g_TestZeroData >"$w/wrong-hash" 2>&1;then exit 1;fi
grep -E 'got [[:xdigit:]]+; want [[:xdigit:]]+' "$w/wrong-hash"
echo 'PASS: 2 untouched production and 1 external Go test file; all 9 original tests and 6 fixed-count workloads in Go and Go-free Rust; exactly 7 visits each profile, checksum mutation caught; no timing comparison'
