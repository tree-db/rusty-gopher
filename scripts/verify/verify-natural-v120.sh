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
p="$d/oracle/natural-v120"
u="$w/pristine"
cp -a -- "$d/upstream/natural-v120" "$u"
[[ -z "$(find "$u" ! -type f ! -type d -print -quit)" ]]
(cd "$u";sha256sum -c SHA256SUMS)
python3 -I - "$u" <<'PY'
import hashlib,sys
from pathlib import Path
u=Path(sys.argv[1])
expected={'LICENSE','README.md','.github/workflows/test.yml','example_test.go','go.mod','natsort.go','natsort_test.go'}
attrs={'GIT-BLOBS','SHA256SUMS','SOURCE.md'}
f={name:sha for sha,name in (x.split() for x in (u/'GIT-BLOBS').read_text().splitlines())}
assert set(f)==expected and {p.relative_to(u).as_posix() for p in u.rglob('*') if p.is_file()}==expected|attrs
def oid(k,b):return hashlib.sha1(f'{k} {len(b)}'.encode()+b'\0'+b).digest()
def tree(d):
    rows=[]
    for p in sorted(d.iterdir(),key=lambda p:p.name+'/' if p.is_dir() else p.name):
        rel=p.relative_to(u).as_posix(); name=p.name.encode()
        if p.is_dir():
            rows.append(b'40000 '+name+b'\0'+tree(p))
        elif rel not in attrs:
            blob=oid('blob',p.read_bytes())
            assert blob.hex()==f[rel]
            rows.append(b'100644 '+name+b'\0'+blob)
    return oid('tree',b''.join(rows))
assert tree(u).hex()=='ef631b1d91a6633d96f91ba17fb1ababe65f161f'
PY
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
translate(){
 "$c" translate --source "$1" --package "$2" --tests "$3" --postprocess none --append-profile "$profile" --out "$4"
}
cp -a -- "$u" "$w/source"
(cd "$w/source";go test -p 1 -count=1 "$flag" -v .) > "$w/original-go.log"
for letter in a b;do
 translate "$w/source" . omit "$w/production-$letter"
 translate "$w/source" . unit-examples "$w/original-$letter"
done
diff -rq "$w/production-a" "$w/production-b"
diff -rq "$w/original-a" "$w/original-b"
python3 -I - "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w=Path(sys.argv[1]);u=w/'pristine'
names={'TestCompareLess','TestCompareGreater','TestCompareEqual','Example','ExampleLess','ExampleCompare'}
log=(w/'original-go.log').read_text()
assert set(re.findall(r'^--- PASS: (\w+)',log,re.M))==names
subtests=re.findall(r'^    --- PASS: TestCompare(?:Less|Greater|Equal)/(\S+)',log,re.M)
assert len(subtests)==28
(w/'go-subtests.txt').write_text(''.join(x+'\n' for x in sorted(subtests)))
for scope,expected in [('production',{'natsort.go'}),('original',{'natsort.go','natsort_test.go','example_test.go'})]:
    d=w/(scope+'-a');m=json.loads((d/'go2rust-manifest.json').read_text())
    assert len(m['files'])==len(expected) and {entry['go'] for entry in m['files']}==expected
    for entry in m['files']:
        assert (d/entry['rust']).is_file()
        assert entry['sha256']==hashlib.sha256((u/entry['go']).read_bytes()).hexdigest()
        assert entry['role']==('production' if entry['go']=='natsort.go' else 'test')
    assert not list(d.rglob('*.go'))
    if scope=='original':
        roots=json.loads((d/'go2rust-test-selection.json').read_text())['roots']
        assert {t['name'] for t in roots if t['selected']}==names
        excluded=[t for t in roots if not t['selected']]
        assert len(excluded)==5 and all(t['kind']=='benchmark' for t in excluded)
        adapters=json.loads((d/'go2rust-stdlib-adapters.json').read_text())['provided']
        assert 'slices.SortFunc (exact Go 1.26.3, named compiled string/int comparator)' in adapters
PY

mkdir -p "$w/source/cmd/oracle" "$w/source/adapter" "$w/sort-contract/callbacks"
cp "$p/probe.go.in" "$w/source/cmd/oracle/main.go"
cp "$p/adapter.go.in" "$w/source/adapter/wrap.go"
(cd "$w/source";go build -p 1 -trimpath -buildvcs=false "$flag" -o "$w/go-probe" ./cmd/oracle)
translate "$w/source" ./adapter omit "$w/probe"
sym=$(python3 -I -c 'import hashlib;print("p_"+hashlib.sha256(b"github.com/maruel/natural/adapter").hexdigest()[:16])')
grep -Fq -- "pub mod $sym;" "$w/probe/src/lib.rs"
mkdir -p "$w/probe/src/bin"
sed "s/__PACKAGE__/$sym/" "$p/probe.rs.in" > "$w/probe/src/bin/probe.rs"
python3 -I "$p/cases.py" > "$w/input"
"$w/go-probe" < "$w/input" > "$w/go-tape"
[[ "$(wc -l < "$w/go-tape")" == 74457 ]]

printf 'module example.org/order-contract\ngo 1.26.0\n' > "$w/sort-contract/go.mod"
cp "$p/sortmain.go.in" "$w/sort-contract/main.go"
cp "$p/sortcmp.go.in" "$w/sort-contract/callbacks/compare.go"
(cd "$w/sort-contract";go run -p 1 -buildvcs=false "$flag" .) > "$w/go-sort-tape"
[[ "$(grep -c '^window ' "$w/go-sort-tape")" == 11 ]]
[[ "$(wc -l < "$w/go-sort-tape")" == 3095 ]]
(cd "$w";sha256sum -c "$p/EXPECTED-TAPES.sha256")
translate "$w/sort-contract" . omit "$w/callbacks"

mkdir "$w/control"
printf 'module example.org/order-controls\ngo 1.26.0\n' > "$w/control/go.mod"
reject(){
 local name="$1" expected="$2" rc=0
 (cd "$w/control";go test -p 1 -count=1 "$flag" .) > "$w/$name-go.log"
 translate "$w/control" . omit "$w/failure-$name" > "$w/failure-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/failure-$name" || -L "$w/failure-$name" ]] || ! grep -Fq -- "$expected" "$w/failure-$name.log";then
   printf 'Wrong refusal %s (exit %s):\n' "$name" "$rc" >&2
   cat "$w/failure-$name.log" >&2
   return 1
 fi
}
mkshape(){
 case "$1" in
  strings) cat <<'GO'
package control
import x "strings"
func New(a, b string) int { return (x.Compare)(a, b) }
GO
  ;;
  callback) cat <<'GO'
package control
import x "slices"
func cmp(a, b int) int { return a - b }
func New(v []int) { x.SortFunc(v, (cmp)) }
GO
  ;;
 esac
}
for kind in strings callback;do
 label='strings.Compare';[[ "$kind" == strings ]] || label='named slices.SortFunc'
 mkshape "$kind" > "$w/control/p.go"
 cat >> "$w/control/p.go" <<'GO'
func Mark(b []byte) int { b[0] = 9; return 1 }
func Probe(d int, b []byte) int { return 10 / d + Mark(b) }
GO
 reject "$kind-order" "$label graph mixes calls with potentially trapping operands"
 mkshape "$kind" > "$w/control/p.go"
 cat >> "$w/control/p.go" <<'GO'
//go:noinline
func Spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }
GO
 reject "$kind-capacity" "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using $label"
 for op in len cap;do
  mkshape "$kind" > "$w/control/p.go"
  printf 'func Bound(s string) int { return (%s)([]byte(s)) }\n' "$op" >> "$w/control/p.go"
  reject "$kind-paren-$op" "parenthesized builtin is not lowered with $label"
 done
done
cat > "$w/control/p.go" <<'GO'
package control
import "strings"
func Probe(a, b string, i, j int) int { return strings.Compare(a[i:], b[j:]) }
GO
reject competing-traps 'sequence the two potentially trapping strings.Compare operands'
cat > "$w/control/p.go" <<'GO'
package control
import "slices"
type method struct{}
func (method) Compare(a, b int) int { return a-b }
func Probe(a []int) { slices.SortFunc(a, method{}.Compare) }
GO
reject method-value 'slices.SortFunc requires an inline comparator or a direct compiled package function'
cat > "$w/control/p.go" <<'GO'
package control
import ("slices"; "strings")
func Probe(a []string) { slices.SortFunc(a, strings.Compare) }
GO
reject foreign-function 'slices.SortFunc requires an inline comparator or a direct compiled package function'
cat > "$w/control/p.go" <<'GO'
package control
import "strings"
func Mark(b []byte) int { b[0] = 9; return 1 }
func Probe(d int, b []byte) int {
    if false && strings.Compare("a", "b") > 0 { return 0 }
    return 10/d + Mark(b)
}
GO
reject short-circuit 'strings.Compare graph mixes calls with potentially trapping operands'
cat > "$w/control/p.go" <<'GO'
package control
import "strings"
const n = len([1]func(){func(){strings.Compare("a","b")}})
func Mark(b []byte) int { b[0] = 9; return 1 }
func Probe(d int, b []byte) int { return n + 10/d + Mark(b) }
GO
translate "$w/control" . omit "$w/folded"
[[ ! -e "$w/folded/go2rust-stdlib-adapters.json" ]]

rm -rf -- "$w/source" "$w/control" "$w/sort-contract"
sys=$(rustc --print sysroot)/bin
mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
if PATH="$w/tools" command -v go >/dev/null;then exit 1;fi
native(){
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release;do
 opts=();[[ "$mode" == debug ]] || opts=(--release)
 native test --manifest-path "$w/original-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/original-$mode.log"
 grep -Fq '6 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/original-$mode.log"
 for name in TestCompareLess TestCompareGreater TestCompareEqual Example ExampleLess ExampleCompare;do
   grep -Fq "::g_$name ... ok" "$w/original-$mode.log"
 done
 native run --manifest-path "$w/probe/Cargo.toml" --locked --offline --quiet --bin probe "${opts[@]}" < "$w/input" > "$w/$mode-tape"
 cmp "$w/go-tape" "$w/$mode-tape"
 native run --manifest-path "$w/callbacks/Cargo.toml" --locked --offline --quiet "${opts[@]}" > "$w/$mode-sort-tape"
 cmp "$w/go-sort-tape" "$w/$mode-sort-tape"
done
# Observe all unchanged child closures in a separate instrumented copy.
cp -a "$w/original-b" "$w/observed"
python3 -I - "$w/observed/src/go_subtest.rs" "$w/original-b/src/ported/natsort.rs" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]);s=p.read_text();a='    let failed = Cell::new(false);'
assert s.count(a)==1
p.write_text(s.replace(a,'    eprintln!("OBSERVED CHILD: {}", name);\n'+a))
p=Path(sys.argv[2]);s=p.read_text();a='return (((g_b).clone()).len() as i64).wrapping_neg();'
assert s.count(a)==1
p.write_text(s.replace(a,'return ((g_b).clone()).len() as i64;'))
PY
native test --manifest-path "$w/observed/Cargo.toml" --locked --offline --quiet --lib -- --nocapture --test-threads=1 > "$w/observed.log" 2>&1
sed -n 's/^.*OBSERVED CHILD: //p' "$w/observed.log" | LC_ALL=C sort > "$w/rust-subtests.txt"
cmp "$w/go-subtests.txt" "$w/rust-subtests.txt"
testname=$(sed -n 's/^test \(.*::g_TestCompareLess\) \.\.\. ok$/\1/p' "$w/original-debug.log")
[[ -n "$testname" ]]
rc=0
native test --manifest-path "$w/original-b/Cargo.toml" --locked --offline --lib -- "$testname" --exact > "$w/mutant.log" 2>&1 || rc=$?
[[ "$rc" == 101 ]]
grep -Fq '0 passed; 1 failed; 0 ignored; 0 measured; 5 filtered out' "$w/mutant.log"

if [[ -n "${NATURAL120_REPLAY_OUT:-}" ]];then
 out=$(realpath -m -- "$NATURAL120_REPLAY_OUT")
 [[ ! -e "$out" && ! -L "$out" ]]
 mkdir -p -- "$(dirname -- "$out")"
 stage=$(mktemp -d "$(dirname -- "$out")/.natural120-replay.XXXXXXXX")
 cp -a -- "$u" "$stage/upstream"
 cp -a -- "$p" "$stage/oracle"
 mkdir "$stage/generated" "$stage/receipts"
 rm -rf -- "$w/production-a/target" "$w/original-a/target" "$w/probe/target" "$w/callbacks/target"
 cp -a -- "$w/production-a" "$stage/generated/production"
 cp -a -- "$w/original-a" "$stage/generated/original-tests"
 cp -a -- "$w/probe" "$stage/generated/differential-probe"
 cp -a -- "$w/callbacks" "$stage/generated/named-sort-callback"
 cp -- "$w/"*.log "$w/"*-tape "$w/"*-subtests.txt "$stage/receipts/"
 mv -nT -- "$stage" "$out"
 [[ ! -e "$stage" ]]
 stage=
fi
printf '%s\n' 'natural v1.2.0: all 6 unchanged unit/Example roots and 28 observed children; 74,457 exact API rows/profile, 3,095 exact callback trace records/profile, 12 atomic refusals and baseline mutant confirmed'
