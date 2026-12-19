#!/usr/bin/env bash
# Existing compiler only; focused differential and rejection controls.
set -euo pipefail
[[ $# == 1 ]] || { echo 'usage: qualify-controls.sh /go2rust' >&2; exit 2; }
cli=$(realpath -e "$1"); here=$(cd "$(dirname -- "$0")"; pwd -P)
w=$(mktemp -d); echo "Forward control receipts: $w"
if [[ ${RG_EULER_KEEP_WORK:-0} != 1 ]]; then trap 'rm -rf -- "$w"' EXIT; fi
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOFLAGS='' GOEXPERIMENT=''
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
rb=$(rustc --print sysroot)/bin; [[ $("$rb/rustc" --version) == 'rustc 1.93.1 '* ]]
cp -a "$here/fixture" "$w/positive"
mkdir "$w/tools" "$w/home" "$w/cargo"
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
env PATH="$w/tools" /bin/sh -c '! command -v go && ! command -v gofmt'
(cd "$w/positive"; go test -mod=readonly -count=1 -p 1 -buildvcs=false -v .) | tee "$w/positive-go.log"
[[ $(grep -c '^--- PASS: TestForward' "$w/positive-go.log") == 2 ]]
t() { "$cli" translate --source "$1" --package . --tests "$2" --stdlib-calls --postprocess none --out "$3"; }
t "$w/positive" unit-examples "$w/native"
t "$w/positive" unit-examples "$w/repeat"
diff -ru "$w/native" "$w/repeat"
python3 -I - "$w/native" <<'PY'
import collections,json,sys
from pathlib import Path
d=Path(sys.argv[1])
s=json.loads((d/'go2rust-stdlib-call-sites.json').read_text())['sites']
assert collections.Counter((x['symbol'],x['go']) for x in s)=={('slices.All','ranges.go'):2,('slices.Values','ranges.go'):4},s
assert b'.to_vec()' not in (d/'src/ported/ranges.rs').read_bytes()
PY
native() {
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/cargo" RUSTC="$rb/rustc" RUSTDOC="$rb/rustdoc" CARGO_INCREMENTAL=0 CARGO_TARGET_DIR="$w/target" \
    RUSTFLAGS=-Awarnings "$rb/cargo" test --offline --locked -j1 "$@"
}
for mode in debug release; do
  a=(); [[ $mode == debug ]] || a=(--release)
  native --manifest-path "$w/native/Cargo.toml" "${a[@]}" --lib > "$w/$mode.log" 2>&1
  grep -E 'test .*g_TestForwardBinding \.\.\. ok$' "$w/$mode.log"
  grep -E 'test .*g_TestForwardHeader \.\.\. ok$' "$w/$mode.log"
  grep -F '2 passed; 0 failed' "$w/$mode.log"
done
cp -a "$w/native" "$w/live-value-mutant"
python3 -I - "$w/live-value-mutant/src/ported/ranges.rs" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('pub fn g_Backing('); j=s.index('pub fn g_ValueBacking(',i)
a='_grange.get(_gri as usize)'
assert s[i:j].count(a)==1
p.write_text(s[:i]+s[i:j].replace(a,'_grange.get(0usize)')+s[j:])
PY
rc=0; native --manifest-path "$w/live-value-mutant/Cargo.toml" --lib g_TestForwardHeader > "$w/live-value-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -E 'test .*g_TestForwardHeader \.\.\. FAILED$' "$w/live-value-mutant.log"
grep -F 'forward range lost live backing' "$w/live-value-mutant.log"

python3 -I - "$w" <<'PY'
import sys
from pathlib import Path
w=Path(sys.argv[1]); head='package refused\nimport "slices"\n'
positive='func Anchor(s []int) { for range slices.Values(s) {} }\n'
cases={
    'saved':('func Run(s []int) { seq:=slices.Values(s); for range seq {} }',False),
    'direct':('func Run(s []int) { slices.Values(s)(func(x int)bool{return x==0}) }',False),
    'assigned':('func Run(s []int) int { var x int; for x=range slices.Values(s){}; return x }',False),
    'element':('func Run(s []bool) { for range slices.Values(s){} }',False),
    'address':('func Run(s []int) *int { for x:=range slices.Values(s){return &x}; return nil }',False),
    'grouped':(positive+'func Sibling(s []int) int { return (len)(s) }',False),
    'order':(positive+'func Side(n *int)int{*n += 1; return *n}\nfunc Trap(s []int) int {var n int; return s[0]+Side(&n)}',False),
    'production-record':('func Run(rows []struct { key int }) { for range slices.Values(rows){} }',False),
    'test-slice-field':('import "testing"\nfunc TestRecord(t *testing.T) { rows:=[]struct{ key []int }{{[]int{1}}}; for r:=range slices.Values(rows){if len(r.key)==0{t.Fatal("missing")}} }',True),
}
for k,(body,test) in cases.items():
    q=w/k
    q.mkdir()
    (q/'go.mod').write_text('module example.invalid/refuse-'+k+'\ngo 1.26\n')
    if test:
        (q/'model.go').write_text('package refused\n')
    (q/('refused_test.go' if test else 'refused.go')).write_text(head+body+'\n')
PY
for k in saved direct assigned element address grouped order production-record test-slice-field; do
 tmode=omit; [[ $k != test-slice-field ]] || tmode=unit-examples
 rc=0; t "$w/$k" "$tmode" "$w/$k-out" > "$w/$k.json" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$k-out" && ! -L "$w/$k-out" ]]
done
python3 -I - "$w" <<'PY'
import json,sys
from pathlib import Path
d=Path(sys.argv[1])
for name,matches in {
   **{k:('generic function values are not lowered',) for k in ('saved','direct','assigned','element','production-record','test-slice-field')},
   'address':('address-taken loop bindings',),
   'grouped':('parenthesized builtin','slices.All/Values direct range'),
   'order':(),
}.items():
    row=json.loads((d/(name+'.json')).read_text())
    assert row['path']==('refused_test.go' if name=='test-slice-field' else 'refused.go'),row
    assert all(pattern in row['detail'] for pattern in matches),row
    if name=='order':
        assert row['detail'] in (
            'separate a map, pointer or slice read from sibling calls into separate statements',
            'slices.All/Values direct range graph mixes calls with potentially trapping operands',
        ),row
PY
echo 'PASS: two focused unit probes, nine atomic refusals, killed live value mutation'
