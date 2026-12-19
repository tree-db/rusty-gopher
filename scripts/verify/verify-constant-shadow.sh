#!/usr/bin/env bash
# Usage: [CONSTANT_SHADOW_COMPILER=/path/to/rebuilt/go2rust] ./verify-constant-shadow.sh [known-old-go2rust]
set -euo pipefail
# Keep bash -x out of exact stdout/stderr receipts.
if [[ $- == *x* && -z ${BASH_XTRACEFD:-} ]]; then
 exec {trace_fd}>&2
 BASH_XTRACEFD=$trace_fd
fi
d=$(cd "$(dirname "$0")/../.." && pwd -P)
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go-home,tools,home,tmp,results}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${CONSTANT_SHADOW_COMPILER:-"$w/gopher"}
if [[ -z ${CONSTANT_SHADOW_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
cp -R -- "$d/fixtures/constant-shadow" "$w/go"
inputs() { (cd "$1"; find . -type f -print0 | LC_ALL=C sort -z | xargs -0r sha256sum); }
inputs "$w/go" >"$w/source.before"
(cd "$w/go"; go run -p 1 -buildvcs=false ./witness) >"$w/results/go-witness" 2>&1
test "$(cat "$w/results/go-witness")" = '173 2'
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v ./scope) >"$w/results/go-tests" 2>&1
grep -Fq -- '--- PASS: TestBindings' "$w/results/go-tests"
grep -Fq -- '--- PASS: TestCrossPackage' "$w/results/go-tests"
test "$(grep -c '^--- PASS:' "$w/results/go-tests")" = 2

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local output=$1; shift
 (cd "$w/$output"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
translate() {
 local compiler=$1 output=$2 package=$3 selection=$4
 "$compiler" translate --source "$w/go" --package "./$package" --tests "$selection" --postprocess none --out "$w/$output"
}
if [[ -n "$old" ]]; then
 translate "$old" before-witness witness omit
 if native before-witness check --offline --locked >"$w/results/old-witness" 2>&1; then
  echo 'Old compiler unexpectedly compiles the shadowing witness' >&2
  exit 1
 fi
 grep -Fq 'error[E0530]: let bindings cannot shadow constants' "$w/results/old-witness"
 grep -Fq 'g_s1' "$w/results/old-witness"
 translate "$old" before-scope scope include
 if native before-scope test --offline --locked --lib >"$w/results/old-scope" 2>&1; then
  echo 'Old compiler unexpectedly compiles the shadowing suite' >&2
  exit 1
 fi
 grep -Fq 'error[E0530]: function parameters cannot shadow constants' "$w/results/old-scope"
 grep -Fq 'g_Public' "$w/results/old-scope"
 grep -Fq 'g_Branch' "$w/results/old-scope"
 echo 'Pre-fix native Rust rejects the unchanged witness and typed scope tests'
fi
for n in after repeat; do
 translate "$c" "$n-witness" witness omit
 translate "$c" "$n-scope" scope include
done
diff -rq "$w/after-witness" "$w/repeat-witness"
diff -rq "$w/after-scope" "$w/repeat-scope"
python3 -E - "$w" <<'PY'
import hashlib,json,pathlib,sys
root=pathlib.Path(sys.argv[1])
fixtures={'witness/main.go':('example.invalid/constant-shadow/witness','production'),
 'scope/decls.go':('example.invalid/constant-shadow/scope','production'),
 'scope/other.go':('example.invalid/constant-shadow/scope','production'),
 'scope/scope_test.go':('example.invalid/constant-shadow/scope','test'),
 'scope/cross_test.go':('example.invalid/constant-shadow/scope_test [example.invalid/constant-shadow/scope.test]','test')}
for mode, files in [('witness',{'witness/main.go'}),('scope',set(fixtures)-{'witness/main.go'})]:
 dst=root/('after-'+mode)
 entries=json.loads((dst/'go2rust-manifest.json').read_text())['files']
 assert len(entries)==len(files) and {x['go'] for x in entries}==files
 for e in entries:
  assert (e['package'],e['role'])==fixtures[e['go']], e
  expected='src/ported/'+e['go'].removesuffix('.go')+'.rs'
  assert e['rust']==expected and (dst/expected).is_file(), e
  assert e['sha256']==hashlib.sha256((root/'go'/e['go']).read_bytes()).hexdigest(), e
prefix='p_'+hashlib.sha256(b'example.invalid/constant-shadow/scope').hexdigest()[:16]
dst=root/'after-scope'
leaf=(dst/'src/ported/scope/decls.rs').read_text()
group=(dst/f'src/groups/{prefix}/mod.rs').read_text()
for name in ['g_Public','g_Local','g_Block','g_Result','g_For','g_Branch',
             'g_Receive','g_Plain','u_cea9']:
 assert 'pub const _g_shadowed_const_'+name+':' in leaf, name
 assert '_g_shadowed_const_'+name+' as '+name in group, name
for name in ['g_Across','g_Field','g_Folded']:
 assert 'pub const '+name+':' in leaf, name
 assert '_g_shadowed_const_'+name not in leaf, name
consumer=dst/'src/bin/keep_const_exports.rs'
consumer.parent.mkdir()
consumer.write_text(f'''use go2rust_output::{prefix}::{{g_Public,g_Block,g_Result,g_Across,g_Plain,u_cea9}};
fn main() {{
    let number: i16 = g_Public;
    let block: i64 = g_Block;
    let result: u32 = g_Result;
    assert_eq!((number, block, result, g_Across, g_Plain, u_cea9), (23,-19,40,7,true,8));
}}
''')
PY
inputs "$w/go" >"$w/source.after"
cmp "$w/source.before" "$w/source.after"
inputs "$d/fixtures/constant-shadow" >"$w/source.original"
cmp "$w/source.before" "$w/source.original"
# No Go files remain near the generated Cargo project in either native replay.
rm -rf -- "$w/go"
for mode in debug release; do
 flags=(); [[ "$mode" == debug ]] || flags+=(--release)
 native after-witness run --offline --locked --quiet "${flags[@]}" >"$w/results/rust-witness-$mode" 2>&1
 cmp "$w/results/go-witness" "$w/results/rust-witness-$mode"
 native after-scope test --offline --locked --lib "${flags[@]}" >"$w/results/rust-tests-$mode" 2>&1
 grep -Fq '2 passed; 0 failed' "$w/results/rust-tests-$mode"
 grep -Fq 'TestBindings ... ok' "$w/results/rust-tests-$mode"
 grep -Fq 'TestCrossPackage ... ok' "$w/results/rust-tests-$mode"
 native after-scope run --offline --locked --quiet --bin keep_const_exports "${flags[@]}"
 printf 'PASS %s: Go witness 173 2; both typed scope roots; consumer preserves numeric, boolean and Unicode constant exports\n' "$mode"
done
echo 'PASS: deterministic five file mappings, true cross-file/foreign imports, and unchanged original fixture bytes'
