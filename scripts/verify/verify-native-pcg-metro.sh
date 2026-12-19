#!/usr/bin/env bash
# Run with Go 1.26.3/amd64 and Rust 1.93.1. Optional prebuilt and baseline.
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,tools,pcg,bad,badcap,badguard,badfixture,sharp,sharp-cap,sharp-safe}
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go env GOVERSION) == go1.26.3 && $(rustc --version | awk '{print $2}') == 1.93.1 ]]
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
source="$d/upstream/go-metro-5059e0b"
translate() {
 local src=$1 out=$2; shift 2
 "$c" translate --source "$src" --package . --postprocess none --out "$out" "$@"
}
refuse() {
 local src=$1 name=$2 expected=$3 rc=0
 shift 3
 translate "$src" "$w/$name" "$@" >"$w/$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$name" && ! -L "$w/$name" ]]
 grep -Fq "$expected" "$w/$name.log"
}
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
cargo_native() {
 local src=$1; shift
 (cd "$src"; env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home"    CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@" --offline --locked)
}

if [[ -n "${2:-}" ]]; then
 status=0
 GOFLAGS=-tags=purego "$(realpath -e "$2")" translate --source "$source" --package . --tests unit-examples --postprocess none --out "$w/old" >"$w/old.log" 2>&1 || status=$?
 [[ $status == 2 && ! -e "$w/old" ]]
 grep -Fq 'global table must be used in a read-only operation' "$w/old.log"
fi
(cd "$source"; sha256sum -c SHA256SUMS; go test -v -count=1 -tags=purego .) >"$w/metro-go"
GOFLAGS=-tags=purego translate "$source" "$w/metro" --tests unit-examples
GOFLAGS=-tags=purego translate "$source" "$w/metro-copy" --tests unit-examples
diff -qr "$w/metro" "$w/metro-copy"
python3 -I - "$source" "$w/metro" <<'PY'
import hashlib, json, sys
from pathlib import Path
source, rust=map(Path,sys.argv[1:])
expected={"gen.go","metro128.go","metro64.go","metro_test.go","ref_test.go"}
files=json.loads((rust/"go2rust-manifest.json").read_text())["files"]
assert {row["go"] for row in files}==expected
for row in files:
    n=row["go"]
    assert row["sha256"]==hashlib.sha256((source/n).read_bytes()).hexdigest()
    assert row["rust"]=="src/ported/"+n.removesuffix(".go")+".rs"
assert not list(rust.rglob("*.go"))
PY
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 cargo_native "$w/metro" test "${flags[@]}" >"$w/metro-$mode.log" 2>&1
 grep -F '4 passed; 0 failed' "$w/metro-$mode.log"
done

for p in pcg bad badcap badguard badfixture sharp sharp-cap sharp-safe; do printf 'module example.invalid/pcg-proof\n\ngo 1.26.3\n' >"$w/$p/go.mod"; done
cat >"$w/pcg/main.go" <<'GO'
package main
import ("math/rand/v2"; "fmt")
func seed(trace []byte, digit byte, s uint64) uint64 { trace[0] = 10*trace[0]+digit; return s }
func main(){
 bounds := []int{1, 2, 7, 256, 4096, 4611686018427387905, 9223372036854775807}
 for s:=uint64(0); s<17; s++ {
  trace:=[]byte{0}
  rng:=rand.New(rand.NewPCG(seed(trace, 1, s), seed(trace, 2, 11400714819323198485*s)))
  control:=rand.New(rand.NewPCG(s^0xffffffffffffffff, s))
  for i:=0; i<193; i++ {
   bound:=bounds[i%len(bounds)]
   a:=rng.Uint64()
   b:=rng.IntN(bound)
   c:=control.Uint64()
   fmt.Println(trace[0],s,i,bound,a,b,c)
  }
 }
}
GO
(cd "$w/pcg"; go run -p 1 .) >"$w/tape-go"
python3 -I - "$w/tape-go" <<'PY'
import sys
M = (1 << 64)-1
def next_word(state):
    state=(state*((2549297995355413924<<64)+4865540595714422341)+((6364136223846793005<<64)+1442695040888963407)) & ((1<<128)-1)
    lo=state & M
    hi=state >> 64
    hi=((hi ^ (hi >> 32))*0xda942042e4dd58b5) & M
    return state,((hi ^ (hi >> 48))*(lo|1))&M
def bounded(state,n):
    global rejected
    while True:
        state,x=next_word(state)
        if n & (n-1)==0: return state,x & (n-1)
        product=x*n
        if product & M >= (1 << 64) % n: return state, product >> 64
        rejected += 1
rejected=0
rows=[]
bounds=[1,2,7,256,4096,4611686018427387905,9223372036854775807]
for s in range(17):
    state=(s<<64)+((11400714819323198485*s) & M)
    control=((s^M)<<64)+s
    for i in range(193):
        n=bounds[i%len(bounds)]
        state,x=next_word(state)
        state,y=bounded(state,n)
        control,z=next_word(control)
        rows.append(f"12 {s} {i} {n} {x} {y} {z}\n")
assert rejected>100 and len(rows)==3281
assert open(sys.argv[1]).read()=="".join(rows)
PY
translate "$w/pcg" "$w/pcg-rust" --tests omit
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 cargo_native "$w/pcg-rust" run --quiet "${flags[@]}" >"$w/tape-$mode"
 cmp "$w/tape-go" "$w/tape-$mode"
done

cat >"$w/bad/main.go" <<'GO'
package main
import "math/rand/v2"
func main(){r:=rand.New(rand.NewPCG(1,2)); leaked:=r; _=leaked.Uint64()}
GO
refuse "$w/bad" denied-pcg 'native PCG local cannot escape, rebind, or use unsupported methods' --tests omit

cat >"$w/badcap/main.go" <<'GO'
package main
import ("math/rand/v2"; "fmt")
func read(b []byte) int {
 if len(b) >= 8 {
  b = b[:1]
  return int(b[:8][7]) + cap(b)
 }
 return 0
}
func use(s string) int { return read([]byte(s)) }
func main(){ r:=rand.New(rand.NewPCG(1,2)); fmt.Println(r.IntN(3),use("01234567")) }
GO
refuse "$w/badcap" denied-cap 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using native math/rand/v2 PCG' --tests omit
sed 's/ + cap(b)//' "$w/badcap/main.go" >"$w/badguard/main.go"
refuse "$w/badguard" denied-guard 'dynamic string-to-byte conversion may expose unmodeled slice capacity' --tests omit

cat >"$w/badfixture/main_test.go" <<'GO'
package fixture
import "testing"
var global = []byte("immutable fixture")
func mutate(a []byte) { a[0]=0 }
func TestMutate(t *testing.T) { mutate(global) }
GO
refuse "$w/badfixture" denied-fixture 'projected test fixture bytes must be read-only and cannot escape' --tests unit-examples

cat >"$w/sharp/main_test.go" <<'GO'
package sharp
import "testing"
func TestPrint(t *testing.T) {
 var nilBytes []byte
 t.Errorf("witness: %#v/%#v/%#v/%#x", nilBytes, []byte{}, []byte{0, 1, 15, 255}, uint64(5))
}
GO
witness='witness: []byte(nil)/[]byte{}/[]byte{0x0, 0x1, 0xf, 0xff}/0x5'
if (cd "$w/sharp"; go test -count=1 .) >"$w/sharp-go" 2>&1; then exit 1; fi
grep -Fq "$witness" "$w/sharp-go"
translate "$w/sharp" "$w/sharp-rust" --tests unit-examples
if cargo_native "$w/sharp-rust" test >"$w/sharp-out" 2>&1; then exit 1; fi
grep -Fq "$witness" "$w/sharp-out"
# %#v is the only newly admitted operation here. It is allowed in the
# safe program, but must not open the rest of a capacity-sensitive graph.
cat >"$w/sharp-cap/main.go" <<'GO'
package sharp
//go:noinline
func capacity(s string) int { b := []byte(s); b[0] = 0; return cap(b) }
GO
cat >"$w/sharp-cap/main_test.go" <<'GO'
package sharp
import "testing"
func TestCapacity(t *testing.T) {
 if got := capacity("xyz"); got != 32 { t.Errorf("bad %#v", []byte{byte(got)}) }
}
GO
(cd "$w/sharp-cap"; go test -count=1 .)
refuse "$w/sharp-cap" denied-sharp-capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using byte slice test formatting' --tests unit-examples
sed 's/b := \[\]byte(s)/b := make([]byte, len(s)); copy(b, []byte(s))/' "$w/sharp-cap/main.go" >"$w/sharp-safe/main.go"
sed 's/got != 32/got != 3/' "$w/sharp-cap/main_test.go" >"$w/sharp-safe/main_test.go"
(cd "$w/sharp-safe"; go test -count=1 .)
translate "$w/sharp-safe" "$w/sharp-safe-rust" --tests unit-examples
cargo_native "$w/sharp-safe-rust" test >"$w/sharp-safe-rust.log" 2>&1
grep -Fq '1 passed; 0 failed' "$w/sharp-safe-rust.log"
echo 'PASS: all 4 unchanged GoMetro unit tests plus 3,281 independent seeded PCG rows per Go-free Rust profile; pointer escape, slice capacity and diagnostic output checked.'
