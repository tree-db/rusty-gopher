#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 COMPILER QUALIFIED_TREE" >&2; exit 2; }
d=$(cd "$(dirname "$0")"; pwd -P)
cli=$(realpath "$1")
repo=$(realpath "$2"); original="$repo/upstream/zyedidia-stack-fa8e326"
w=$(mktemp -d)
echo "phase B replay results: $w"
export GOENV=off GOWORK=off GOFLAGS= GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1
cp -a "$original" "$w/upstream"
while read -r sha f; do
 [[ $(git hash-object "$w/upstream/$f") == "$sha" ]]
done < "$repo/oracle/generic-mutable-records/source.tsv"
for name in callbackproof negative_repeat negative_escape negative_rebound negative_testonly; do
 mkdir -p "$w/upstream/$name"
 sed "s/PACKAGE/$name/" "$d/fixtures/nonnull.go.in" > "$w/upstream/$name/source.go"
 case "$name" in
 callbackproof)
  cp "$d/fixtures/stack_client.go.in" "$w/upstream/$name/source.go"
  cp "$d/fixtures/once_test.go.in" "$w/upstream/$name/check_test.go"
  ;;
 negative_testonly)
  sed -e 's/^package callbackproof$/package negative_testonly/' -e 's/s := newStack()/s := stack.New[int]()/'     "$d/fixtures/once_test.go.in" > "$w/upstream/$name/check_test.go"
  ;;
 negative_repeat) cp "$d/fixtures/repeated_test.go.in" "$w/upstream/$name/check_test.go";;
 *) f=${name#negative_}; cp "$d/fixtures/${f}_test.go.in" "$w/upstream/$name/check_test.go";;
 esac
done
(cd "$w/upstream"; go test -p 1 -buildvcs=false -v -count=1 ./stack ./callbackproof ./negative_repeat ./negative_escape ./negative_rebound ./negative_testonly) > "$w/go-originals.log"
profile=go1.26.3-linux-amd64-v1-heap
for target in stack callbackproof; do
 "$cli" translate --source "$w/upstream" --package "./$target" --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/$target"
done
for target in negative_repeat negative_escape negative_rebound negative_testonly; do
 rc=0
 "$cli" translate --source "$w/upstream" --package "./$target" --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/$target" > "$w/$target.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$target" && ! -L "$w/$target" ]]
done
python3 - "$w" <<'PY'
from pathlib import Path
import hashlib,json,sys
w=Path(sys.argv[1])
for pkg,roots in (('stack',[('Example','example',True),('TestSimple','unit',True)]),('callbackproof',[('TestCallbackOnce','unit',True)])):
 sel=json.loads((w/pkg/'go2rust-test-selection.json').read_text())
 assert sorted((r['name'],r['kind'],r['selected']) for r in sel['roots'])==roots,sel
 mf=json.loads((w/pkg/'go2rust-manifest.json').read_text())
 for r in mf['files']:
  assert hashlib.sha256((w/'upstream'/r['go']).read_bytes()).hexdigest()==r['sha256'],r
 if pkg=='stack':
  assert {r['go'] for r in mf['files']}=={'stack/stack.go','stack/stack_test.go'},mf
for pkg,reason in {
 'negative_repeat':'one synchronous nonescaping',
 'negative_escape':'only usable in a direct call',
 'negative_rebound':'without rebound captures',
 'negative_testonly':'direct compiled zero-argument pointer methods without rebound captures',
}.items():
 diag=json.loads((w/f'{pkg}.log').read_text())
 assert diag.get('code')=='unsupported' and diag.get('path')==f'{pkg}/check_test.go' and reason in diag.get('detail',''),diag
PY
python3 - "$w/callbackproof/src/ported/callbackproof/check_test.rs" <<'MIXED'
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
assert re.search(r'fn g_demand\([^\n]*impl FnOnce\(\) -> bool', s)
assert re.search(r'::g_demand\(&_g_failed, crate::[^:]+::g_namedPredicate\)', s)
assert '::g_demand(&_g_failed, || -> bool {' in s
MIXED
cp -a "$w/callbackproof" "$w/mutant"
mkdir -p "$w/toolbin" "$w/empty-home"
rustbin=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$rustbin/$n" "$w/toolbin/$n"; done
for n in cc gcc ar as ld; do ln -s "$(command -v "$n")" "$w/toolbin/$n"; done
run() { env -i HOME="$w/empty-home" PATH="$w/toolbin" CARGO_HOME="$w/empty-home/.cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings "$w/toolbin/cargo" test -q --offline --lib --manifest-path "$w/$target/Cargo.toml" "${flags[@]}" "$@"; }
for mode in debug release; do
 flags=(); [[ $mode == debug ]] || flags=(--release)
 target=stack
 run -- --list > "$w/upstream-$mode.list"
 diff -u <(printf '%s\n' g_Example g_TestSimple) <(awk -F'::' '/: test$/ {sub(/: test$/, "", $NF); print $NF}' "$w/upstream-$mode.list" | LC_ALL=C sort)
 run > "$w/upstream-$mode.log"; grep -F '2 passed; 0 failed' "$w/upstream-$mode.log"
 target=callbackproof
 run -- --list > "$w/proof-$mode.list"
 diff -u <(printf '%s\n' g_TestCallbackOnce) <(awk -F'::' '/: test$/ {sub(/: test$/, "", $NF); print $NF}' "$w/proof-$mode.list" | LC_ALL=C sort)
 run > "$w/proof-$mode.log"; grep -F '1 passed; 0 failed' "$w/proof-$mode.log"
done
python3 - "$w/mutant/src/ported/callbackproof/check_test.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='let mut g_enabled: bool = false;'
assert s.count(a)==1 and 'impl FnOnce() -> bool' in s
p.write_text(s.replace(a,'let mut g_enabled: bool = true;'))
PY
target=mutant; flags=()
rc=0; run > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -E 'g_TestCallbackOnce .*FAILED' "$w/mutant.log"
grep -F 'nil Go pointer' "$w/mutant.log"
echo "Verified both unchanged upstream native roots; skipped/invoked exactly-once controls; four atomic refusals; nil-path mutant caught."
