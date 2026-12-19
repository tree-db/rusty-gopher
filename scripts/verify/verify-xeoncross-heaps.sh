#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]];then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi
c=$(realpath -- "$c")
p="$d/oracle/xeoncross-go-heap"
u="$w/pristine"
cp -a "$d/upstream/xeoncross-go-heap-8c0dc85" "$u"
[[ -z "$(find "$u" ! -type f ! -type d -print -quit)" ]]
(cd "$u"; sha256sum -c SHA256SUMS)
while read -r sha f;do [[ "$(git hash-object "$u/$f")" == "$sha" ]];done < "$u/GIT-BLOBS"
python3 -I - "$u" <<'PY'
import hashlib,sys
from pathlib import Path
u=Path(sys.argv[1])
known={name:sha for sha,name in (x.split() for x in (u/'GIT-BLOBS').read_text().splitlines())}
assert set(known)=={'LICENSE','README.md','go.mod','benchmark_test.go',
    'maxheap/int_heap.go','maxheap/int_heap_test.go','minheap/int_heap.go','minheap/int_heap_test.go'}
assert {p.relative_to(u).as_posix() for p in u.rglob('*') if p.is_file()}==set(known)|{'GIT-BLOBS','SHA256SUMS','SOURCE.md'}
def oid(k,b):return hashlib.sha1((k+' '+str(len(b))).encode()+bytes([0])+b).digest()
def tree(p):
    rows={}
    for f in p.iterdir():
        if f.is_dir():rows[f.name+'/']=b'40000 '+f.name.encode()+bytes([0])+tree(f)
        else:
            name=f.relative_to(u).as_posix()
            if name in known:
                blob=oid('blob',f.read_bytes())
                assert blob.hex()==known[name]
                rows[f.name]=b'100644 '+f.name.encode()+bytes([0])+blob
    return oid('tree',b''.join(rows[k] for k in sorted(rows)))
assert tree(u).hex()=='98bc74b32a04431f2b4087ae062e03b049be59b3'
PY
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
translate(){ "$c" translate --source "$1" --package "$2" --tests "$3" --postprocess none --append-profile "$profile" --out "$4"; }
cp -a "$u" "$w/go"
(cd "$w/go"; go test -p 1 -count=1 "$flag" -v ./minheap ./maxheap) > "$w/upstream-go.log"
for heap in minheap maxheap;do
 for pair in prod:omit tests:unit-examples;do
  IFS=: read -r kind mode <<<"$pair"
  for stage in a b;do translate "$w/go" "./$heap" "$mode" "$w/$heap-$kind-$stage";done
  diff -rq "$w/$heap-$kind-a" "$w/$heap-$kind-b"
 done
done
for heap in minheap maxheap; do
  # Ignore only Cargo's top-level build tree, not new/changed source or metadata.
  mkdir "$w/$heap-golden"
  (cd "$d/generated/$heap-int-append" && tar --anchored --exclude=./target -cf - .) | tar -xf - -C "$w/$heap-golden"
  diff -rq "$w/$heap-tests-a" "$w/$heap-golden"
done
python3 -I - "$w" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
w=Path(sys.argv[1]);go=w/'go'
assert set(re.findall(r'^--- PASS: (Test\w+)',(w/'upstream-go.log').read_text(),re.M))=={'TestMinHeap','TestMaxHeap'}
for side in ('min','max'):
    h=side+'heap'
    for role in ('prod','tests'):
        r=w/(h+'-'+role+'-a')
        m=json.loads((r/'go2rust-manifest.json').read_text())
        want={(h+'/int_heap.go','production')}
        if role=='tests':want.add((h+'/int_heap_test.go','test'))
        assert {(f['go'],f['role']) for f in m['files']}==want and len(m['files'])==len(want)
        assert not list(r.rglob('*.go'))
        for f in m['files']:
            assert hashlib.sha256((go/f['go']).read_bytes()).hexdigest()==f['sha256']
            assert (r/f['rust']).is_file()
        if role=='tests':
            roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
            assert len(roots)==1 and roots[0]['kind']=='unit' and roots[0]['selected']
            assert roots[0]['name']=='Test'+side.capitalize()+'Heap'
PY
cp -a "$p/fixture" "$w/fixture"
(cd "$w/fixture"; go test -p 1 -count=1 "$flag" -v .) > "$w/fixture-go.log"
grep -Fxq '7 [0 -1 2]' "$w/fixture-go.log"
for stage in a b; do translate "$w/fixture" . unit-examples "$w/fixture-$stage";done
diff -rq "$w/fixture-a" "$w/fixture-b"
mkdir -p "$w/go/cmd/probe"
cp "$p/probe.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go build -p 1 -trimpath -buildvcs=false "$flag" -o "$w/go-probe" ./cmd/probe)
python3 -I "$p/cases.py" "$w/workloads"
for heap in minheap maxheap;do
 "$w/go-probe" "$heap" < "$w/workloads" > "$w/$heap-go-tape"
 [[ "$(wc -l < "$w/$heap-go-tape")" == 16384 ]]
 grep -q ' true 0 |' "$w/$heap-go-tape"
done
(cd "$w"; sha256sum -c <<'HASHES'
cc02fa3a8497435b2e718689f55a1be0c6e2cf241cc9191528d322840121d1d2  minheap-go-tape
54079c8116fcdb9820d3b7c06226f336372edb65db30db2b99c0d0d02d98be51  maxheap-go-tape
HASHES
)
rm -rf -- "$w/go" "$w/fixture"
sys=$(rustc --print sysroot)/bin
mkdir "$w/tools" "$w/home"
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
if PATH="$w/tools" command -v go >/dev/null;then exit 1;fi
native(){
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for heap in minheap maxheap;do
 r="$w/$heap-prod-a"
 sym=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$r/src/lib.rs")
 [[ "$sym" =~ ^p_[0-9a-f]{16}$ ]]
 mkdir "$r/src/bin"
 sed "s/__PACKAGE__/$sym/" "$p/probe.rs.in" > "$r/src/bin/probe.rs"
done
for mode in debug release;do
 opts=(); if [[ "$mode" == release ]];then opts=(--release);fi
 for heap in minheap maxheap;do
  native test --manifest-path "$w/$heap-tests-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/$heap-$mode-original.log"
  grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/$heap-$mode-original.log"
  native run --manifest-path "$w/$heap-prod-a/Cargo.toml" --quiet --locked --offline --bin probe "${opts[@]}" < "$w/workloads" > "$w/$heap-$mode-tape"
  cmp "$w/$heap-go-tape" "$w/$heap-$mode-tape"
 done
 native test --manifest-path "$w/fixture-a/Cargo.toml" --locked --offline --lib "${opts[@]}" > "$w/fixture-$mode.log"
 grep -Fq '2 passed; 0 failed; 0 ignored' "$w/fixture-$mode.log"
 # In normal one-thread mode libtest can prefix stdout with the test name.
 # Quiet filtered one-test output is stable on single- and multi-CPU hosts.
 native test --quiet --manifest-path "$w/fixture-a/Cargo.toml" --locked --offline --lib "${opts[@]}" -- g_TestLiveDiagnostics --nocapture --test-threads=1 > "$w/fixture-$mode-stdout.log"
 grep -Fxq '7 [0 -1 2]' "$w/fixture-$mode-stdout.log"
 grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 1 filtered out' "$w/fixture-$mode-stdout.log"
done
for k in muted-push bad-pop;do cp -a "$w/minheap-tests-b" "$w/$k";done
python3 -I - "$w" <<'PY'
from pathlib import Path
import re,sys
w=Path(sys.argv[1])
p=w/'muted-push/src/ported/minheap/int_heap.rs'
s,n=re.subn(r'^crate::p_[a-f0-9]+::g_up\(.+\);$', '',p.read_text(),flags=re.M)
assert n==1
p.write_text(s)
p=w/'bad-pop/src/ported/minheap/int_heap.rs'
s=p.read_text()
assert s.count('return g_v;')==1
p.write_text(s.replace('return g_v;','return 77i64;'))
PY
for k in muted-push bad-pop;do
 rc=0
 native test --quiet --manifest-path "$w/$k/Cargo.toml" --offline --locked --lib -- g_TestMinHeap --nocapture --test-threads=1 > "$w/$k.log" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 grep -Fq 'g_TestMinHeap' "$w/$k.log"
 grep -Fq '0 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out' "$w/$k.log"
done
grep -Fq 'invalid heap: [3 5 1 4]' "$w/muted-push.log"
grep -Fxq '77 [3 4 5]' "$w/bad-pop.log"

mkdir "$w/control"
cp "$p/fixture/go.mod" "$w/control/go.mod"
reject(){
 local name="$1" mode="$2" expected="$3" rc=0
 (cd "$w/control"; go test -p 1 -count=1 .) > "$w/$name-go.log"
 "$c" translate --source "$w/control" --package . --tests "$mode" --postprocess none --out "$w/failure-$name" > "$w/failure-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/failure-$name" || -L "$w/failure-$name" ]] || ! grep -Fq -- "$expected" "$w/failure-$name.log";then
   printf 'Wrong refusal %s (exit %s):\n' "$name" "$rc" >&2
   cat "$w/failure-$name.log" >&2
   return 1
 fi
}
cat > "$w/control/p.go" <<'GO'
package control
func Set(h *[]int){*h=[]int{5}}
func Mark(s []int)int{s[0]=9;return 2}
func Mixed(d int,s []int)int{return 10/d+Mark(s)}
GO
reject pointer-order omit 'scalar-pointer graph mixes calls with potentially trapping operands'
cat > "$w/control/p.go" <<'GO'
package control
func Set(h *[]int){*h=[]int{5}}
//go:noinline
func Capacity(s string)int{b:=[]byte(s);b[0]=3;return cap(b)}
GO
reject pointer-capacity omit 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
cat > "$w/control/p.go" <<'GO'
package control
func Set(h *[]int64){*h=[]int64{5}}
GO
reject unrelated-pointer omit 'non-scalar or named type: *[]int64'
cat > "$w/control/p.go" <<'GO'
package control
import "reflect"
func Same(a,b []int)bool{return reflect.DeepEqual(a,b)}
GO
reject production-reflection omit 'unsupported import reflect'
echo 'package control' > "$w/control/p.go"
cat > "$w/control/p_test.go" <<'GO'
package control
import ("testing";"reflect")
type Named []int
func TestBad(t *testing.T){if !reflect.DeepEqual(Named{1},Named{1}){t.Fatal("unexpected unequal")}}
GO
reject named-int-slice unit-examples 'test DeepEqual requires identical scalar, flat value record, or plain record array operands'
cat > "$w/control/p_test.go" <<'GO'
package control
import ("testing";"reflect")
func mark(s []int)int{s[0]=9;return 2}
func mixed(d int,s []int)int{return 10/d+mark(s)}
func TestInts(t *testing.T){if !reflect.DeepEqual([]int{1},[]int{1}){t.Fatal("unexpected unequal")}}
GO
reject test-order unit-examples 'mix calls with potentially trapping operands'
cat > "$w/control/p_test.go" <<'GO'
package control
import ("testing";"fmt")
func TestBad(t *testing.T){ _,e:=fmt.Println(2,[]int{3});if e!=nil{t.Fatal(e)} }
GO
reject println-value unit-examples 'non-scalar or named type: []int'
# The specialized e.p.Info exposes substituted int / []int here; the
# legally typed original Go graph does not carry this admission proof.
cat > "$w/control/p.go" <<'GO'
package control
func Mark(v []int)int{v[0]=9;return 2}
func Mixed(d int,v []int)int{return 10/d+Mark(v)}
GO
cat > "$w/control/p_test.go" <<'GO'
package control
import ("fmt";"testing")
func report[T ~int](t *testing.T,v int,k T,a []int){fmt.Println(k,a)}
func TestGenericPrint(t *testing.T){report(t,1,2,[]int{3})}
GO
reject generic-println unit-examples 'concrete integer slice test adapters are not admitted inside generic specializations'
cat > "$w/control/p_test.go" <<'GO'
package control
import "testing"
func report[T ~int](t *testing.T,a []T){if len(a)==0{t.Fatalf("unexpected: %v",a)}}
func TestReport(t *testing.T){report(t,[]int{-3})}
GO
reject generic-fatal unit-examples 'concrete integer slice test adapters are not admitted inside generic specializations'
cat > "$w/control/p_test.go" <<'GO'
package control
import ("reflect";"testing")
func testEqual[T ~int](t *testing.T,a,b []T){if !reflect.DeepEqual(a,b){t.Fatal("unequal")}}
func TestEqual(t *testing.T){testEqual(t,[]int{-3},[]int{-3})}
GO
reject generic-equal unit-examples 'concrete integer slice test adapters are not admitted inside generic specializations'
if [[ -n ${XEON_HEAP_REPLAY_OUT:-} ]];then
 parent=$(cd -- "$(dirname -- "$XEON_HEAP_REPLAY_OUT")" && pwd -P)
 out="$parent/$(basename -- "$XEON_HEAP_REPLAY_OUT")"
 [[ ! -e "$out" && ! -L "$out" ]]
 stage=$(mktemp -d "$parent/.xeon-heap-proof.XXXXXXXX")
 trap 'rm -rf -- "$w" "$stage"' EXIT
 for heap in minheap maxheap;do
  r="$stage/generated-rust-$heap-production"
  mkdir "$r"
  cp -a "$w/$heap-prod-a/Cargo.toml" "$w/$heap-prod-a/Cargo.lock" "$w/$heap-prod-a/"go2rust-*.json "$w/$heap-prod-a/src" "$r/"
  cp -a "$w/$heap-tests-b" "$stage/generated-rust-$heap-original-tests"
 done
 cp -a "$w/fixture-b" "$stage/generated-rust-header-fixture"
 cp -a "$u" "$stage/upstream-go"
 cp "$w/"*.log "$stage/"
 (cd "$w"; sha256sum minheap-go-tape maxheap-go-tape) > "$stage/RESULT-SHA256SUMS"
 mv -nT "$stage" "$out"
 [[ ! -e "$stage" ]]
fi
echo 'PASS: two unchanged Go heap packages and original suites; 32,768 native state and panic-occurrence comparisons/profile; header aliasing, exact diagnostics, restrictions and original-test mutants verified'
