#!/usr/bin/env bash
set -euo pipefail
[[ $# == 1 ]] || { echo 'usage: qualify.sh /exact/go2rust'; exit 2; }
compiler=$(realpath "$1")
p=$(cd "$(dirname "$0")"; pwd -P)
w=$(mktemp -d)
printf 'slice-backed reverse range evidence: %s\n' "$w"
export GOENV=off GOWORK=off GOFLAGS='' GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
go version | grep -Fx 'go version go1.26.3 linux/amd64'
rustc --version | grep -E '^rustc 1\.93\.1 '
cp -a "$p/fixture" "$w/upstream"
mkdir -p "$w/upstream/cmd/probe" "$w/bin" "$w/home"
cp "$p/probe.go.in" "$w/upstream/cmd/probe/main.go"
(
 cd "$w/upstream"
 go test -p 1 -buildvcs=false -v -count=1 .
 go build -p 1 -buildvcs=false -o "$w/go-probe" ./cmd/probe
) | tee "$w/go-original-fixture.log"
"$compiler" translate --source "$w/upstream" --package . --tests unit-examples --stdlib-calls --postprocess none --out "$w/native"
"$compiler" translate --source "$w/upstream" --package . --tests unit-examples --stdlib-calls --postprocess none --out "$w/repeat"
diff -ru "$w/native" "$w/repeat"
python3 - "$w/native" "$w/upstream" "$p/probe.rs.in" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
d,s,r=map(Path,sys.argv[1:])
m=json.loads((d/'go2rust-manifest.json').read_text())
assert {x['go'] for x in m['files']}=={'range.go','range_test.go'},m
for x in m['files']:
 assert hashlib.sha256((s/x['go']).read_bytes()).hexdigest()==x['sha256']
roots=json.loads((d/'go2rust-test-selection.json').read_text())['roots']
assert {(r['name'],r['kind'],r['selected']) for r in roots}=={
 ('TestEarlyReturn','unit',True),('TestRangeSemantics','unit',True)},roots
ledger=json.loads((d/'go2rust-stdlib-call-sites.json').read_text())
rows=ledger.get('sites') or ledger.get('call_sites')
assert isinstance(rows,list) and len(rows)==4,ledger
assert all(x['symbol']=='slices.Backward' and x['go']=='range.go' for x in rows),rows
f=d/'src/ported/range.rs'
text=f.read_text()
assert text.count('(0i64.._grange.len()).rev()')==4 and '.to_vec()' not in text,text
group=re.findall(r'pub mod (p_[0-9a-f]+);',(d/'src/lib.rs').read_text())
assert len(group)==1,group
(d/'src/probe.rs').write_text(r.read_text().replace('__GROUP__',group[0]))
with (d/'Cargo.toml').open('a') as f: f.write('\n[[bin]]\nname="probe"\npath="src/probe.rs"\n')
PY
python3 - "$w/tape" <<'PY'
import random,sys
r=random.Random(284121)
with open(sys.argv[1],'w') as f:
 for i in range(8192):
  n=(0,1,2,3,4,5,6,7,8,9,10,16,31,32,63)[i%15]
  stop=r.randrange(-2,n+2)
  a=[r.choice([0, -9223372036854775808, 9223372036854775807, r.randint(-999,999)]) for _ in range(n)]
  print(n,stop,*a,file=f)
PY
"$w/go-probe" <"$w/tape" >"$w/go.rows"
rustbin=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$rustbin/$n" "$w/bin/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/bin/$n"; done
manifest="$w/native/Cargo.toml"
cargo_native(){
 local command=$1; shift
 env -i HOME="$w/home" PATH="$w/bin" CARGO_HOME="$w/home/.cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 \
  RUSTFLAGS=-Awarnings "$w/bin/cargo" "$command" --offline --manifest-path "$manifest" "$@"
}
for profile in debug release; do
 extra=(); [[ $profile == debug ]] || extra=(--release)
 cargo_native test -q --lib "${extra[@]}" -- --list | tee "$w/$profile.list"
 diff -u <(printf '%s\n' g_TestEarlyReturn g_TestRangeSemantics) <(awk -F'::' '/: test$/ {sub(/: test$/, "", $NF); print $NF}' "$w/$profile.list" | LC_ALL=C sort)
 cargo_native test -q --lib "${extra[@]}" | tee "$w/$profile.log"
 grep -F '2 passed; 0 failed' "$w/$profile.log"
 cargo_native run -q --bin probe "${extra[@]}" <"$w/tape" >"$w/$profile.rows"
 cmp "$w/go.rows" "$w/$profile.rows"
done
cp -a "$w/native/src" "$w/snapshot-mutant-src"
cp "$w/native/Cargo.toml" "$w/snapshot-mutant.toml"
# In a distinct Cargo source tree, replace the captured shallow header with
# a snapshot in AliasTrace only. It must fail the live backing assertion.
mkdir "$w/snapshot-mutant"
mv "$w/snapshot-mutant-src" "$w/snapshot-mutant/src"
mv "$w/snapshot-mutant.toml" "$w/snapshot-mutant/Cargo.toml"
cp "$w/native/Cargo.lock" "$w/snapshot-mutant/"
python3 - "$w/snapshot-mutant/src/ported/range.rs" <<'MUTANT'
from pathlib import Path
import re,sys
f=Path(sys.argv[1]);s=f.read_text()
start=s.index('fn g_AliasTrace')
end=s.index('fn g_once',start)
portion=s[start:end]
body,n=re.subn(r'let _grange = ([^;]+);',
              r'let _grange = crate::go_slice::Slice::literal((\1).to_vec());',
              portion,count=1)
assert n==1
f.write_text(s[:start]+body+s[end:])
MUTANT
manifest="$w/snapshot-mutant/Cargo.toml"
rc=0
cargo_native test -q --lib -- TestRangeSemantics >"$w/mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -E 'g_TestRangeSemantics .*FAILED' "$w/mutant.log"
grep -F 'range did not retain header' "$w/mutant.log"
for kind in stored assigned address grouped element order; do
 mkdir "$w/$kind"
 cp "$p/fixture/go.mod" "$w/$kind/go.mod"
 cp "$p/negative/$kind.go.in" "$w/$kind/refused.go"
 rc=0
 "$compiler" translate --source "$w/$kind" --package . --tests omit --postprocess none --out "$w/$kind-out" >"$w/$kind.json" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$kind-out" && ! -L "$w/$kind-out" ]]
done
python3 - "$w" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
for kind,patterns in {
 'stored':['generic function values are not lowered'],
 'assigned':['generic function values are not lowered'],
 'address':['address-taken loop bindings'],
 'grouped':['parenthesized builtin','slices.Backward direct range'],
 'element':['generic function values are not lowered'],
 'order':[],
}.items():
 d=json.loads((p/f'{kind}.json').read_text())
 assert d['code']=='unsupported' and d['path']=='refused.go' and all(x in d['detail'] for x in patterns),d
 if kind=='order': assert 'potentially trapping operands' in d['detail'] or 'read from sibling calls' in d['detail'],d
PY
test "$(wc -l < "$w/go.rows")" = 8192
echo '8,192 differential inputs per profile, two fixture tests, six atomic controls and killed snapshot mutant'
