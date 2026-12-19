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
if [[ $# == 0 ]];then (cd "$d";go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi
c=$(realpath -- "$c")
p="$d/oracle/natural-v100"
u="$w/pristine"
cp -a -- "$d/upstream/natural-v100" "$u"
[[ -z "$(find "$u" ! -type f ! -type d -print -quit)" ]]
(cd "$u";sha256sum -c SHA256SUMS)
python3 -I - "$u" <<'PY'
import hashlib,sys
from pathlib import Path
u=Path(sys.argv[1])
expected={'LICENSE','README.md','example_test.go','go.mod','natsort.go','natsort_test.go'}
f={name:sha for sha,name in (x.split() for x in (u/'GIT-BLOBS').read_text().splitlines())}
assert set(f)==expected and {p.name for p in u.iterdir()}==expected|{'GIT-BLOBS','SHA256SUMS','SOURCE.md'}
def oid(k,b):return hashlib.sha1(f'{k} {len(b)}'.encode()+b'\0'+b).digest()
rows=[]
for name,sha in sorted(f.items()):
    blob=oid('blob',(u/name).read_bytes())
    assert blob.hex()==sha
    rows.append(b'100644 '+name.encode()+b'\0'+blob)
assert oid('tree',b''.join(rows)).hex()=='b6b5c5f1a711e1a5c2da5a8addf8f55b170e5f1f'
PY
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
translate(){
 "$c" translate --source "$1" --package . --tests "$2" --postprocess none --append-profile "$profile" --out "$3"
}
cp -a -- "$u" "$w/source"
(cd "$w/source";go test -p 1 -count=1 "$flag" -v .) > "$w/upstream-go.log"
for stageid in a b;do
 translate "$w/source" omit "$w/production-$stageid"
 translate "$w/source" unit-examples "$w/tests-$stageid"
done
for mode in production tests;do diff -rq "$w/$mode-a" "$w/$mode-b";done
python3 -I - "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w=Path(sys.argv[1]);u=w/'pristine'
selected={'TestLessLess','TestLessNot','Example'}
assert set(re.findall(r'^--- PASS: ((?:Test|Example)\w*)',(w/'upstream-go.log').read_text(),re.M))==selected
files={'production':{'natsort.go'},'tests':{'natsort.go','natsort_test.go','example_test.go'}}
for mode,names in files.items():
    r=w/(mode+'-a');m=json.loads((r/'go2rust-manifest.json').read_text())
    assert {f['go'] for f in m['files']}==names and len(m['files'])==len(names)
    assert not list(r.rglob('*.go'))
    for f in m['files']:
        assert hashlib.sha256((u/f['go']).read_bytes()).hexdigest()==f['sha256']
        assert (r/f['rust']).is_file()
        assert f['role']==('production' if f['go']=='natsort.go' else 'test')
    adapters=json.loads((r/'go2rust-stdlib-adapters.json').read_text())
    assert 'strconv.ParseUint (base 10, bit size 64)' in adapters['provided']
    if mode=='tests':
        roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
        assert {t['name'] for t in roots if t['selected']}==selected
        excluded=[t for t in roots if not t['selected']]
        assert len(excluded)==5 and all(t['kind']=='benchmark' for t in excluded)
PY
mkdir -p "$w/source/cmd/probe"
cp "$p/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source";go build -p 1 -trimpath -buildvcs=false "$flag" -o "$w/go-probe" ./cmd/probe)
python3 -I "$p/cases.py" > "$w/input"
"$w/go-probe" < "$w/input" > "$w/go-tape"
[[ "$(grep -c '^C ' "$w/go-tape")" == 9281 && "$(grep -c '^P ' "$w/go-tape")" == 8225 ]]
(cd "$w";printf '%s\n' '6ce27787da0b12b13a30dc11ec89c30520599c034023d36320bde1ff45b7388d  go-tape' | sha256sum -c)
mkdir "$w/controls"
cp "$u/go.mod" "$w/controls/go.mod"
printf 'package control\n' > "$w/controls/p.go"
cp "$p/control/rows-positive.go.in" "$w/controls/p_test.go"
(cd "$w/controls";go test -p 1 -count=1 "$flag" -v .) > "$w/rows-positive-go.log"
grep -Fq -- '--- PASS: TestLocalConstRows' "$w/rows-positive-go.log"
translate "$w/controls" unit-examples "$w/rows-positive"
reject(){
 local name="$1" mode="$2" expected="$3" rc=0
 (cd "$w/controls";go test -p 1 -count=1 "$flag" .) > "$w/$name-go.log"
 translate "$w/controls" "$mode" "$w/failure-$name" > "$w/failure-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/failure-$name" || -L "$w/failure-$name" ]] || ! grep -Fq -- "$expected" "$w/failure-$name.log";then
   printf 'Wrong refusal %s (exit %s):\n' "$name" "$rc" >&2
   cat "$w/failure-$name.log" >&2
   return 1
 fi
}
for name in rows-alias rows-capture rows-nested;do
 cp "$p/control/$name.go.in" "$w/controls/p_test.go"
 reject "$name" unit-examples 'string array rows require a private constant test table used directly by range'
done
cp "$p/control/rows-dynamic.go.in" "$w/controls/p_test.go"
reject rows-dynamic unit-examples 'non-scalar or named type: [2]string'
go_only_control(){
 local name="$1" source="$2" name_in_log="$3"
 cp "$p/control/$source.go.in" "$w/controls/oracle_test.go"
 (cd "$w/controls";go test -p 1 -count=1 "$flag" -v .) > "$w/$name-oracle-go.log"
 grep -Fq -- "--- PASS: $name_in_log" "$w/$name-oracle-go.log"
 rm -- "$w/controls/oracle_test.go"
}
cp "$p/control/rows-positive.go.in" "$w/controls/p_test.go"
cp "$p/control/rows-order.go.in" "$w/controls/p.go"
go_only_control rows-order rows-order-go-test TestOriginalPanicOrder
reject rows-order unit-examples 'constant string array row graph mixes calls with potentially trapping operands'
# The same ordinary production graph must remain unchanged when no such
# test is selected, even though its original test file is present.
translate "$w/controls" omit "$w/rows-omitted"
cp "$p/control/rows-capacity.go.in" "$w/controls/p.go"
go_only_control rows-capacity rows-capacity-go-test TestOriginalCapacity
reject rows-capacity unit-examples 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using constant string array test rows'
rm -- "$w/controls/p_test.go"
cp "$p/control/decimal-capacity.go.in" "$w/controls/p.go"
go_only_control decimal-capacity rows-capacity-go-test TestOriginalCapacity
reject decimal-capacity omit 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using decimal ParseUint'
for builtin in len cap;do
 printf 'package control\nimport "strconv"\nfunc Parse(s string) (uint64,error){return strconv.ParseUint(s,10,64)}\nfunc Bound(s string) int{return (%s)([]byte(s))}\n' "$builtin" > "$w/controls/p.go"
 reject "decimal-paren-$builtin" omit "parenthesized builtin is not lowered with decimal ParseUint: $builtin"
done
cp "$p/control/rows-positive.go.in" "$w/controls/p_test.go"
for builtin in len cap;do
 printf 'package control\nfunc Bound(s string) int{return (%s)([]byte(s))}\n' "$builtin" > "$w/controls/p.go"
 reject "rows-paren-$builtin" unit-examples "parenthesized builtin is not lowered with constant string array test rows: $builtin"
done
rm -- "$w/controls/p_test.go"
for name in decimal-width decimal-dynamic;do
 cp "$p/control/$name.go.in" "$w/controls/p.go"
 reject "$name" omit 'ParseUint requires constant base 16 and bit size 16 or constant base 10 and bit size 64'
done
cp "$p/control/decimal-order.go.in" "$w/controls/p.go"
reject decimal-order omit 'decimal ParseUint graph mixes calls with potentially trapping operands'
cp "$p/control/decimal-folded.go.in" "$w/controls/p.go"
translate "$w/controls" omit "$w/decimal-folded"
[[ ! -e "$w/decimal-folded/go2rust-stdlib-adapters.json" ]]
cp "$p/control/decimal-tagged.go.in" "$w/controls/p.go"
(cd "$w/controls";go run -p 1 -trimpath -buildvcs=false "$flag" .) > "$w/decimal-tagged-go.log"
cmp "$p/control/decimal-tagged.want" "$w/decimal-tagged-go.log"
translate "$w/controls" omit "$w/decimal-tagged"
for name in decimal-chain-is decimal-chain-unwrap;do
 cp "$p/control/$name.go.in" "$w/controls/p.go"
 reject "$name" omit 'wrapped error graphs cannot use a legacy ParseUint or fixture ReadFile adapter which elides Go error causes'
done
rm -rf -- "$w/source" "$w/controls"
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
 opts=();[[ "$mode" == debug ]] || opts=(--release)
 native test --manifest-path "$w/tests-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/tests-$mode.log"
 grep -Fq '3 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/tests-$mode.log"
 for name in TestLessLess TestLessNot Example;do grep -Fq "::g_${name} ... ok" "$w/tests-$mode.log";done
 native test --manifest-path "$w/rows-positive/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/rows-$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/rows-$mode.log"
 grep -Fq '::g_TestLocalConstRows ... ok' "$w/rows-$mode.log"
 native run --manifest-path "$r/Cargo.toml" --locked --offline --quiet --bin probe "${opts[@]}" < "$w/input" > "$w/$mode-tape"
 cmp "$w/go-tape" "$w/$mode-tape"
 native run --manifest-path "$w/decimal-tagged/Cargo.toml" --locked --offline --quiet "${opts[@]}" > "$w/decimal-tagged-$mode.log"
 cmp "$w/decimal-tagged-go.log" "$w/decimal-tagged-$mode.log"
done
python3 -I - "$w/tests-b/src/ported/natsort.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1])
s,n=re.subn(r'(return .*g_an.*) < (.*g_bn.*;)',r'\1 > \2',p.read_text())
assert n==1
p.write_text(s)
PY
name=$(sed -n 's/^test \(.*::g_TestLessLess\) \.\.\. ok$/\1/p' "$w/tests-debug.log")
[[ -n "$name" ]]
rc=0
native test --manifest-path "$w/tests-b/Cargo.toml" --locked --offline --lib -- "$name" --exact > "$w/mutant.log" 2>&1 || rc=$?
[[ "$rc" == 101 ]]
grep -Fq '0 passed; 1 failed; 0 ignored; 0 measured; 2 filtered out' "$w/mutant.log"
if [[ -n "${NATURAL_REPLAY_OUT:-}" ]];then
 out=$(realpath -m -- "$NATURAL_REPLAY_OUT")
 [[ ! -e "$out" && ! -L "$out" ]]
 mkdir -p -- "$(dirname -- "$out")"
 stage=$(mktemp -d "$(dirname -- "$out")/.natural-replay.XXXXXXXX")
 cp -a -- "$u" "$stage/upstream"
 cp -a -- "$p" "$stage/oracle"
 mkdir "$stage/generated" "$stage/receipts"
 rm -rf -- "$w/production-a/target" "$w/tests-a/target" "$w/rows-positive/target" "$w/decimal-tagged/target"
 cp -a -- "$w/production-a" "$stage/generated/production"
 cp -a -- "$w/tests-a" "$stage/generated/original-tests"
 cp -a -- "$w/rows-positive" "$stage/generated/row-control"
 cp -a -- "$w/decimal-tagged" "$stage/generated/tagged-error-control"
 cp -- "$w/"*.log "$w/"*-tape "$stage/receipts/"
 mv -nT -- "$stage" "$out"
 [[ ! -e "$stage" ]]
 stage=
fi
printf '%s\n' 'natural v1.0.0: two unchanged unit roots and stdout Example passed (Go and Rust debug/release); 17,506 byte-exact comparisons/profile, 16 atomic refusals, mixed tagged-error ABI and numeric-sort mutant confirmed'
