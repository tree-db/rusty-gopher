#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
stage=
cleanup(){ rm -rf -- "$w"; if [[ -n "$stage" ]];then rm -rf -- "$stage";fi; }
trap cleanup EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]];then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi
c=$(realpath -- "$c")
p="$d/oracle/buf-readerat"
u="$w/pristine"
cp -a -- "$d/upstream/avvmoto-buf-readerat-a17c8cb" "$u"
[[ -z "$(find "$u" ! -type f ! -type d -print -quit)" ]]
(cd "$u"; sha256sum -c SHA256SUMS)
python3 -I - "$u" <<'PY'
import hashlib,sys
from pathlib import Path
u=Path(sys.argv[1])
known={name:sha for sha,name in (x.split() for x in (u/'GIT-BLOBS').read_text().splitlines())}
assert set(known)=={'.travis.yml','LICENSE','README.md','bufra.go','bufra_test.go','example_test.go'}
assert {p.name for p in u.iterdir()}==set(known)|{'GIT-BLOBS','SHA256SUMS','SOURCE.md','go.mod'}
def oid(k,b):return hashlib.sha1((k+' '+str(len(b))).encode()+bytes([0])+b).digest()
rows=[]
for name,sha in sorted(known.items()):
    blob=oid('blob',(u/name).read_bytes())
    assert blob.hex()==sha
    rows.append(b'100644 '+name.encode()+bytes([0])+blob)
assert oid('tree',b''.join(rows)).hex()=='9ea9e56ed9f5c4166927f1ef5e001d2857bf5691'
PY
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
translate(){
 local src="$1" mode="$2" out="$3"; shift 3
 "$c" translate --source "$src" --package . --tests "$mode" --postprocess none --append-profile "$profile" --out "$out" "$@"
}
cp -a -- "$u" "$w/source"
cp -a -- "$u" "$w/units"
# The runner supports external stdout examples in examples mode; use the
# exact same production and internal test bytes in an explicit unit view.
rm -- "$w/units/example_test.go"
(cd "$w/source"; go test -p 1 -count=1 "$flag" -v .) > "$w/upstream-go.log"
for stageid in a b;do
 translate "$w/source" omit "$w/production-$stageid"
 translate "$w/units" unit-examples "$w/tests-$stageid"
 translate "$w/source" examples "$w/examples-$stageid" --example-root ExampleBufReaderAt_readAt
done
for mode in production tests examples;do diff -rq "$w/$mode-a" "$w/$mode-b";done
python3 -I - "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w=Path(sys.argv[1]);u=w/'pristine'
units={'TestNew','TestReadAtAndRenewCache','TestReadAt'}
example={'ExampleBufReaderAt_readAt'}
assert set(re.findall(r'^--- PASS: ((?:Test|Example)\w+)',(w/'upstream-go.log').read_text(),re.M))==units|example
files={'production':{'bufra.go'},'tests':{'bufra.go','bufra_test.go'},'examples':{'bufra.go','bufra_test.go','example_test.go'}}
for mode,names in files.items():
    r=w/(mode+'-a')
    m=json.loads((r/'go2rust-manifest.json').read_text())
    assert {f['go'] for f in m['files']}==names and len(m['files'])==len(names)
    assert not list(r.rglob('*.go'))
    for f in m['files']:
        assert hashlib.sha256((u/f['go']).read_bytes()).hexdigest()==f['sha256']
        assert (r/f['rust']).is_file()
        assert f['role']==('production' if f['go']=='bufra.go' else 'test')
    if mode!='production':
        roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
        want=units if mode=='tests' else units|example
        assert {t['name'] for t in roots}==want and len(roots)==len(want)
        assert {t['name'] for t in roots if t['selected']}==(units if mode=='tests' else example)
        assert {t['kind'] for t in roots if t['selected']}==({'unit'} if mode=='tests' else {'example'})
PY
mkdir -p "$w/source/cmd/probe"
cp "$p/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go build -p 1 -trimpath -buildvcs=false "$flag" -o "$w/go-probe" ./cmd/probe)
seeds=(921858 813687)
for seed in "${seeds[@]}";do
 python3 -I "$p/cases.py" "$seed" > "$w/input-$seed"
 "$w/go-probe" < "$w/input-$seed" > "$w/go-$seed"
 [[ "$(wc -l < "$w/go-$seed")" == 4096 ]]
 for kind in ok eof panic fault other-eof;do grep -Fq " $kind " "$w/go-$seed";done
done
(cd "$w"; sha256sum -c <<'HASHES'
36943049cc619a8b500a816bf3030d07f1f9b2c7a8a74985c22f2ca98e4e040f  go-921858
ae6691dec3c3eb907e72b8bc291f353bdab71fef7410a2d9888fb82b0f39275c  go-813687
HASHES
)
mkdir "$w/qualified-source"
cp "$u/go.mod" "$w/qualified-source/"
cp "$p/qualified/p.go.in" "$w/qualified-source/p.go"
cp "$p/qualified/p_test.go.in" "$w/qualified-source/p_test.go"
(cd "$w/qualified-source"; go test -p 1 -count=1 "$flag" -v .) > "$w/qualified-go.log"
grep -Fq -- '--- PASS: TestParenthesizedMethodWithBareBuiltin' "$w/qualified-go.log"
translate "$w/qualified-source" unit-examples "$w/qualified-native"
mkdir -p "$w/qualified-source/cmd/order" "$w/qualified-native/src/bin"
cp "$p/qualified/order.go.in" "$w/qualified-source/cmd/order/main.go"
qsym=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$w/qualified-native/src/lib.rs")
[[ "$qsym" =~ ^p_[0-9a-f]{16}$ ]]
sed "s/__PACKAGE__/$qsym/" "$p/qualified/order.rs.in" > "$w/qualified-native/src/bin/order.rs"
(cd "$w/qualified-source"; go run -p 1 -buildvcs=false "$flag" ./cmd/order) > "$w/qualified-order-go.log"
cat > "$w/qualified-order-expected" <<'EXPECTED'
plain-oob bounds
plain-nil nil
staged-oob bounds
record-nil nil 9
same-owner 2 8 9 true
same-owner-nil nil
EXPECTED
cmp "$w/qualified-order-expected" "$w/qualified-order-go.log"
mkdir "$w/blank-source"
cp "$u/go.mod" "$w/blank-source/"
cp "$p/blank/p.go.in" "$w/blank-source/p.go"
cp "$p/blank/p_test.go.in" "$w/blank-source/p_test.go"
(cd "$w/blank-source"; go test -p 1 -count=1 "$flag" -v .) > "$w/blank-go.log"
grep -Fq -- '--- PASS: TestBlankReaderAtTypeDoesNotActivateGraph' "$w/blank-go.log"
translate "$w/blank-source" unit-examples "$w/blank-native"
rm -rf -- "$w/source" "$w/units" "$w/qualified-source" "$w/blank-source"
sys=$(rustc --print sysroot)/bin
mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
if PATH="$w/tools" command -v go >/dev/null;then exit 1;fi
native(){
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
r="$w/production-a"
sym=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$r/src/lib.rs")
[[ "$sym" =~ ^p_[0-9a-f]{16}$ ]]
mkdir "$r/src/bin"
sed "s/__PACKAGE__/$sym/" "$p/probe.rs.in" > "$r/src/bin/probe.rs"
for mode in debug release;do
 opts=(); if [[ "$mode" == release ]];then opts=(--release);fi
 native test --manifest-path "$w/tests-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/units-$mode.log"
 grep -Fq '3 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/units-$mode.log"
 for name in TestNew TestReadAtAndRenewCache TestReadAt;do grep -Fq "::g_${name} ... ok" "$w/units-$mode.log";done
 native test --manifest-path "$w/examples-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/examples-$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/examples-$mode.log"
 grep -Fq '::g_ExampleBufReaderAt_readAt ... ok' "$w/examples-$mode.log"
 native test --manifest-path "$w/qualified-native/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/qualified-$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/qualified-$mode.log"
 grep -Fq '::g_TestParenthesizedMethodWithBareBuiltin ... ok' "$w/qualified-$mode.log"
 native run --manifest-path "$w/qualified-native/Cargo.toml" --quiet --locked --offline --bin order "${opts[@]}" > "$w/qualified-order-$mode.log"
 cmp "$w/qualified-order-go.log" "$w/qualified-order-$mode.log"
 native test --manifest-path "$w/blank-native/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/blank-$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/blank-$mode.log"
 grep -Fq '::g_TestBlankReaderAtTypeDoesNotActivateGraph ... ok' "$w/blank-$mode.log"
 native build --manifest-path "$r/Cargo.toml" --locked --offline --bin probe "${opts[@]}"
 for seed in "${seeds[@]}";do
  "$r/target/$mode/probe" < "$w/input-$seed" > "$w/$mode-$seed"
  cmp "$w/go-$seed" "$w/$mode-$seed"
 done
done
m="$w/tests-b/src/ported/bufra.rs"
python3 -I - "$m" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='return ((g_e).wrapping_sub(g_s), (g_err).clone());'
assert s.count(needle)==1
p.write_text(s.replace(needle,'return (0i64, (g_err).clone());'))
PY
# The generated libtest name is fully qualified; derive it rather than
# relying on a short filter (which also matches TestReadAtAndRenewCache).
name=$(sed -n 's/^test \(.*::g_TestReadAt\) \.\.\. ok$/\1/p' "$w/units-debug.log")
[[ -n "$name" ]]
rc=0
native test --manifest-path "$w/tests-b/Cargo.toml" --locked --offline --lib -- "$name" --exact > "$w/mutant.log" 2>&1 || rc=$?
[[ "$rc" == 101 ]]
grep -Fq '0 passed; 1 failed; 0 ignored; 0 measured; 2 filtered out' "$w/mutant.log"
mkdir "$w/control"
cp "$u/go.mod" "$w/control/go.mod"
reject(){
 local name="$1" expected="$2" rc=0
 cp "$p/control/$name.go.in" "$w/control/p.go"
 (cd "$w/control"; go test -p 1 -count=1 "$flag" .) > "$w/$name-go.log"
 translate "$w/control" omit "$w/failure-$name" > "$w/failure-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/failure-$name" || -L "$w/failure-$name" ]] || ! grep -Fq -- "$expected" "$w/failure-$name.log";then
   printf 'Wrong refusal %s (exit %s):\n' "$name" "$rc" >&2
   cat "$w/failure-$name.log" >&2
   return 1
 fi
}
reject mutating-getter 'separate a map, pointer or slice read from sibling calls'
reject cross-receiver 'ReaderAt field graph mixes calls with potentially trapping operands'
reject independent-trap 'ReaderAt field graph mixes calls with potentially trapping operands'
reject bad-divisor 'ReaderAt field graph mixes calls with potentially trapping operands'
reject writer-to 'reader supports only Read and ReadAt'
reject rebind 'I/O interface fields require constructor initialization'
reject capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
for b in len cap;do
 reject "paren-$b-alone" "parenthesized builtin is not lowered with ReaderAt fields: $b"
 reject "paren-$b-pair" "parenthesized builtin is not lowered with ReaderAt fields: $b"
done
reject paren-copy 'parenthesized builtin is not lowered with ReaderAt fields: copy'
receiver_error='separate a potentially trapping ReaderAt receiver from independently trapping arguments'
# Check which trap Go exposes before rejecting this ambiguity. Do not
# rebuild the entire Go stdlib with -l: disable inlining in the fixture.
check_receiver_trap(){
 local name="$1" n="$2" trap="$3"
 cp "$p/control/$name.go.in" "$w/control/p.go"
 sed -e "s/__N__/$n/" -e "s/__TRAP__/$trap/" "$p/control/receiver-trap-test.go.in" > "$w/control/p_test.go"
 (cd "$w/control";go test -p 1 -count=1 -v "$flag" .) > "$w/$name-go-trap.log"
 (cd "$w/control";go test -p 1 -count=1 -v "$flag" '-gcflags=github.com/avvmoto/buf-readerat=-l -d=variablemakethreshold=0' .) > "$w/$name-noninline-go-trap.log"
 for mode in go noninline-go;do grep -Fq -- '--- PASS: TestGoReceiverChronology' "$w/$name-$mode-trap.log";done
 rm -- "$w/control/p_test.go"
 reject "$name" "$receiver_error"
}
check_receiver_trap receiver-slice 4 'runtime error: slice bounds out of range [4:1]'
check_receiver_trap receiver-divide 0 'runtime error: integer divide by zero'
reject receiver-other-owner "$receiver_error"
reject nested-inner-order 'ReaderAt field graph mixes calls with potentially trapping operands'
reject nested-cross-trap 'ReaderAt field graph mixes calls with potentially trapping operands'
reject nested-cross-mutation 'separate a map, pointer or slice read from sibling calls'
if [[ -n "${READERAT_REPLAY_OUT:-}" ]];then
 out=$(realpath -m -- "$READERAT_REPLAY_OUT")
 [[ ! -e "$out" && ! -L "$out" ]]
 mkdir -p -- "$(dirname -- "$out")"
 stage=$(mktemp -d "$(dirname -- "$out")/.buf-readerat-replay.XXXXXXXX")
 cp -a -- "$u" "$stage/upstream"
 cp -a -- "$p" "$stage/oracle"
 mkdir "$stage/generated" "$stage/receipts"
 rm -rf -- "$w/production-a/target" "$w/tests-a/target" "$w/examples-a/target" "$w/qualified-native/target" "$w/blank-native/target"
 cp -a -- "$w/production-a" "$stage/generated/production"
 cp -a -- "$w/tests-a" "$stage/generated/units"
 cp -a -- "$w/examples-a" "$stage/generated/examples"
 cp -a -- "$w/qualified-native" "$stage/generated/qualification"
 cp -a -- "$w/blank-native" "$stage/generated/blank-control"
 cp -- "$w/"*.log "$w/"go-[0-9]* "$w/"debug-[0-9]* "$w/"release-[0-9]* "$stage/receipts/"
 mv -nT -- "$stage" "$out"
 [[ ! -e "$stage" ]]
 stage=
fi
printf '%s\n' 'buf-readerat: all three originals + external Example passed in Go and Rust debug/release; 8,192 state transitions/profile; named atomic refusals and cached-return mutant confirmed'
