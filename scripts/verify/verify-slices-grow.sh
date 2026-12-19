#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOEXPERIMENT=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -buildvcs=false -o "$compiler" .); fi
mkdir -p "$w/go" "$w/tools" "$w/home/tmp"
cp -R "$d/upstream/go-slices-grow/." "$w/go"
(cd "$w/go"; sha256sum -c SHA256SUMS)
goroot=$(go env GOROOT)
python3 - "$goroot/src/slices/example_test.go" "$w/go/official/example_test.go" <<'PY'
import hashlib,sys
from pathlib import Path
orig, local = [Path(p).read_bytes() for p in sys.argv[1:]]
assert hashlib.sha256(orig).hexdigest() == '8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2'
start = orig.index(b'func ExampleGrow() {')
end = orig.index(b'\n}\n', start) + 3
assert local[local.index(b'func ExampleGrow() {'):] == orig[start:end]
PY
heap=go1.26.3-linux-amd64-v1-heap
flag=-d=variablemakethreshold=0
go test -p 1 -count=1 -v "-gcflags=all=$flag" -run '^(TestGrow|ExampleGrow)$' slices
(cd "$w/go"; go test -p 1 -count=1 "-gcflags=all=$flag" ./official)
for out in example repeat; do
 "$compiler" translate --source "$w/go" --package ./official --append-profile "$heap" --postprocess none --out "$w/$out"
done
diff -rq "$w/example" "$w/repeat"
diff -rq "$w/example" "$d/generated/go-slices-grow"
mkdir -p "$w/go/probe" "$w/go/cmd/oracle"
o="$d/oracle/slices-grow"
cp "$o/"*.go "$w/go/probe/"
cp "$o/driver.go.in" "$w/go/cmd/oracle/main.go"
python3 "$o/cases.py" >"$w/cases"
test "$(wc -l <"$w/cases")" = 3288
for m in heap noinline; do
 option=$heap; gf=$flag
 if [[ $m = noinline ]]; then option+=-noinline; gf+=' -l'; fi
 (cd "$w/go"; go test -p 1 -count=1 "-gcflags=all=$gf" ./probe; go build -p 1 -buildvcs=false "-gcflags=all=$gf" -o "$w/go-$m" ./cmd/oracle)
 "$w/go-$m" <"$w/cases" >"$w/go-$m.out"
 "$compiler" translate --source "$w/go" --package ./probe --append-profile "$option" --postprocess none --out "$w/rust-$m"
 mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/rust-$m/src/lib.rs")
 test -n "$mod"
 mkdir -p "$w/rust-$m/src/bin"
 sed "s/PACKAGE/$mod/" "$o/driver.rs" >"$w/rust-$m/src/bin/probe.rs"
done
cmp "$w/go-heap.out" "$w/go-noinline.out"
test "$(sha256sum "$w/go-heap.out" | cut -d' ' -f1)" = 457f3ab2545c9e31ae5b384afc135ff0456e6dcc3244470f50fee1068a6527f5
python3 - "$w/go" "$w/example" "$w/rust-heap" "$w/rust-noinline" <<'PY'
import hashlib,json,sys
from pathlib import Path
source,example,heap,noinline=map(Path,sys.argv[1:])
for out, expected in [(example,{'official/example_test.go':'test'}), (heap,{'probe/core.go':'production','probe/core_test.go':'test'}), (noinline,{'probe/core.go':'production','probe/core_test.go':'test'})]:
    manifest=json.loads((out/'go2rust-manifest.json').read_bytes())
    assert {f['go']:f['role'] for f in manifest['files']}==expected
    for f in manifest['files']:
        assert f['rust']=='src/ported/'+f['go'][:-3]+'.rs'
        assert (out/f['rust']).is_file()
        assert hashlib.sha256((source/f['go']).read_bytes()).hexdigest()==f['sha256']
    assert 'slices.Grow' in (out/'go2rust-stdlib-adapters.json').read_text()
    grow=json.loads((out/'go2rust-slices-grow-profile.json').read_bytes())
    upstream='8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf'
    assert grow['go_sha256']==upstream and (out/grow['capacity_profile']).is_file()
PY
for dir in negative huge sibling record funcvalue capacity; do mkdir -p "$w/go/$dir"; done
for power in negative huge; do
 n=-1; [[ $power != huge ]] || n=9223372036854775807
 cat >"$w/go/$power/main.go" <<GO
package main
import ("fmt";"slices")
func request() int {fmt.Println("request evaluated"); return $n}
func main() {_ = slices.Grow([]byte{9},request())}
GO
done
cat >"$w/go/sibling/main.go" <<'GO'
package main
import ("fmt";"slices")
func request() int {fmt.Println("request before unordered bounds trap"); return 8}
func grow(views [][]byte, i int) []byte {return slices.Grow(views[i],request())}
func main() {_ = grow(nil,0)}
GO
cat >"$w/go/record/main.go" <<'GO'
package main
import "slices"
type Row struct{X int}
func main(){ _=slices.Grow([]Row{{1}},8) }
GO
cat >"$w/go/funcvalue/main.go" <<'GO'
package main
import "slices"
func main(){ g:= slices.Grow[[]byte,byte]; _=g(nil,8) }
GO
cat >"$w/go/capacity/main.go" <<'GO'
package main
import "slices"
func reserve(b []byte)[]byte {return slices.Grow(b,16)}
func Bad(s string)int {b:=[]byte(s);return cap(b)}
func main(){_=reserve(nil)}
GO
for unit in negative huge sibling record funcvalue capacity; do
 (cd "$w/go"; go build -p 1 -buildvcs=false "-gcflags=all=$flag" -o "$w/$unit-go" "./$unit")
done
for unit in negative huge sibling; do
 if "$w/$unit-go" >"$w/$unit-go.log" 2>&1; then exit 1; fi
done
grep -Fq 'cannot be negative' "$w/negative-go.log"
grep -Eq '(make[sS]lice: len out of range|growslice: len out of range)' "$w/huge-go.log"
test "$(head -1 "$w/sibling-go.log")" = 'request before unordered bounds trap'
grep -Fq 'index out of range' "$w/sibling-go.log"
for unit in negative huge; do
 "$compiler" translate --source "$w/go" --package "./$unit" --append-profile "$heap" --postprocess none --out "$w/$unit-rust"
done
for unit in sibling record funcvalue capacity; do
 if "$compiler" translate --source "$w/go" --package "./$unit" --append-profile "$heap" --postprocess none --out "$w/rejected" >"$w/$unit-rejected" 2>&1; then echo "unexpectedly admitted $unit" >&2; exit 1; fi
 test ! -e "$w/rejected"
done
grep -Eq 'slices.Grow.*mixes calls|separate a map, pointer or slice read' "$w/sibling-rejected"
grep -Fq 'requires a supported slice of builtin scalars' "$w/record-rejected"
grep -Fq 'generic function values are not lowered' "$w/funcvalue-rejected"
grep -Fq 'dynamic string-to-byte conversion' "$w/capacity-rejected"
if "$compiler" translate --source "$w/go" --package ./official --postprocess none --out "$w/rejected" >"$w/no-profile" 2>&1; then exit 1; fi
grep -Fq 'slices.Grow requires the pinned --append-profile' "$w/no-profile"
test ! -e "$w/rejected"
if GOCOMPILEDEBUG=variablemakethreshold=128 "$compiler" translate --source "$w/go" --package ./official --append-profile "$heap" --postprocess none --out "$w/rejected" >"$w/debug-profile" 2>&1; then exit 1; fi
grep -Fq 'slices.Grow requires empty GOCOMPILEDEBUG' "$w/debug-profile"
test ! -e "$w/rejected"
# Rendering a Go slice before the next argument is evaluated would print stale elements.
mkdir -p "$w/go/lateprint"
cat >"$w/go/lateprint/example_test.go" <<'GO'
package lateprint

import "fmt"

func touch(s []int) int {
	s[0] = 9
	return 7
}

func Example() {
	s := []int{1}
	fmt.Println(s, touch(s))
	// Output: [9] 7
}
GO
(cd "$w/go"; go test -p 1 -count=1 -run '^Example$' ./lateprint)
if "$compiler" translate --source "$w/go" --package ./lateprint --append-profile "$heap" --postprocess none --out "$w/lateprint" >"$w/lateprint-refused" 2>&1; then
 echo "Example fmt.Println must not render a slice before later arguments" >&2; exit 1
fi
grep -Fq 'Example stdout integer slice requires a single fmt.Println argument' "$w/lateprint-refused"
test ! -e "$w/lateprint"

# No original source or Go tool is available during native builds or replay.
rm -rf "$w/go"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo "$@")
}
for build in debug release; do
 args=(); [[ $build != release ]] || args+=(--release)
 native "$w/example" test --offline --locked --lib "${args[@]}" >"$w/example-$build.log"
 grep -Fq 'g_ExampleGrow ... ok' "$w/example-$build.log"
 for m in heap noinline; do
  native "$w/rust-$m" test --offline --locked --lib "${args[@]}" >"$w/probe-$m-$build.log"
  grep -Fq 'g_TestGrowSpare ... ok' "$w/probe-$m-$build.log"
  native "$w/rust-$m" run --offline --locked --quiet --bin probe "${args[@]}" <"$w/cases" >"$w/rust-$m-$build.out"
  cmp "$w/go-$m.out" "$w/rust-$m-$build.out"
 done
 for unit in negative huge; do
  if native "$w/$unit-rust" run --offline --locked --quiet "${args[@]}" >"$w/$unit-$build" 2>&1; then exit 1; fi
  test "$(head -1 "$w/$unit-$build")" = 'request evaluated'
 done
 grep -Fq 'cannot be negative' "$w/negative-$build"
 grep -Fq 'growslice: len out of range' "$w/huge-$build"
done
if [[ ${GROW_BENCH:-0} = 1 ]]; then
 python3 - "$w/go-heap" "$w/rust-heap/target/release/probe" <<'PY'
import os, statistics, subprocess, sys, time
if hasattr(os,'sched_getaffinity'):
    os.sched_setaffinity(0,{min(os.sched_getaffinity(0))})
for mode,n in [('reuse',3000000),('grow',200000)]:
    shared=None; times={k: [] for k in ['Go','Rust release']}
    progs=list(zip(times,sys.argv[1:]))
    for i in range(8):
        for k,p in (progs if i%2==0 else progs[::-1]):
            start=time.perf_counter_ns()
            got=subprocess.check_output([p,'--bench-'+mode])
            elapsed=time.perf_counter_ns()-start
            if shared is None:
                shared=got
            assert shared==got
            if i:
                times[k].append(elapsed/n)
    for k,v in times.items():
        print(f'{mode}, {k}: {statistics.median(v):.2f} ns/item ({min(v):.2f}–{max(v):.2f}, 7 runs, checksum {shared.decode().strip()})')
PY
fi
rt="$w/rust-heap/src/go_slice.rs"
sed -i 's/dst.extend_from_slice(\&self.store.as_ref().unwrap().borrow()\[self.off..self.off+self.cap\]);/dst.extend_from_slice(\&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.len]);/' "$rt"
if native "$w/rust-heap" test --offline --locked --lib >"$w/mutant.log" 2>&1; then exit 1; fi
grep -Fq 'must grow after the argument and copy old spare values' "$w/mutant.log"
echo 'PASS: exact stock ExampleGrow, 3,288 Go/native backing+capacity rows in both profiles and Rust build modes, panic/order controls, and spare-copy mutation detected'
