#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOEXPERIMENT=  GOMAXPROCS=2 CGO_ENABLED=0
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 2 -buildvcs=false -o "$compiler" .); fi
mkdir -p "$w/input" "$w/tools" "$w/home/tmp" "$w/no-module"
cp -R "$d/upstream/go-slices-sort-ordered/." "$w/input"
(cd "$w/input"; sha256sum -c SHA256SUMS)
goroot=$(go env GOROOT)
python3 - "$goroot" "$w/input/official/ordered.go" <<'PY'
from pathlib import Path
import hashlib, sys
root, fixture = map(Path, sys.argv[1:])
source = (root/'src/sort/sort.go').read_bytes()
assert hashlib.sha256(source).hexdigest() == '100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1'
ordered = (root/'src/slices/sort.go').read_bytes()
assert hashlib.sha256(ordered).hexdigest() == 'e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df'
original = tuple(line for line in source.splitlines() if line.startswith((b'func Ints(', b'func Strings(')))
assert len(original) == 2
assert tuple(line for line in fixture.read_bytes().splitlines() if line.startswith(b'func ')) == original
PY
(cd "$w/no-module"; go test -p 1 -count=1 -run '^ExampleSort$' slices)
(cd "$w/input"; go test -p 1 -count=1 -buildvcs=false ./...; go build -p 1 -buildvcs=false -o "$w/go-replay" ./cmd/replay)
"$w/go-replay" > "$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 25440
test "$(wc -c <"$w/go.out")" -eq 219972
test "$(sha256sum "$w/go.out" | cut -d' ' -f1)" = 500e1ef16a57124806130984e3fb28373b8f8045bb30c1a31e29a43c78b70ba5
for name in rust again; do
 "$compiler" translate --source "$w/input" --package ./cmd/replay --postprocess none --out "$w/$name"
done
# Compare every generated file except Cargo's root build artifacts.
python3 - "$w/input" "$w/rust" "$w/again" "$d/generated/go-slices-sort-ordered" <<'PY'
from pathlib import Path
import hashlib, json, sys
src, fresh, again, archive = map(Path,sys.argv[1:])
def files(root):
    return {p.relative_to(root): p.read_bytes() for p in root.rglob('*')
            if p.relative_to(root).parts[0] != 'target' and p.is_file()}
assert files(fresh) == files(again) == files(archive)
m=json.loads((fresh/'go2rust-manifest.json').read_text())
assert {p['go']:p['role'] for p in m['files']}=={
   'cmd/replay/main.go':'production','cmd/replay/main_test.go':'test','official/ordered.go':'production'}
for p in m['files']:
    assert p['rust']=='src/ported/'+p['go'][:-3]+'.rs'
    assert (fresh/p['rust']).is_file()
    assert hashlib.sha256((src/p['go']).read_bytes()).hexdigest()==p['sha256']
assert 'slices.Sort (in-place builtin integer and raw byte-string order)' in (fresh/'go2rust-stdlib-adapters.json').read_text()
runtime=(fresh/'src/go_slice.rs').read_text()
assert 'store[self.off..self.off+self.len].sort_unstable();' in runtime
assert 'pub fn go_heap_cap' not in runtime
PY

for kind in float named funcvalue ambiguous capacity shadow; do mkdir -p "$w/input/$kind"; done
cat > "$w/input/float/main.go" <<'GO'
package main
import "slices"
func main(){ slices.Sort([]float64{2, 1}) }
GO
cat > "$w/input/named/main.go" <<'GO'
package main
import "slices"
type Price int
func main(){ slices.Sort([]Price{2, 1}) }
GO
cat > "$w/input/funcvalue/main.go" <<'GO'
package main
import "slices"
func main(){ f:=slices.Sort[[]int,int]; f([]int{2, 1}) }
GO
cat > "$w/input/ambiguous/main.go" <<'GO'
package main
import("fmt";"slices")
//go:noinline
func mark() int { fmt.Println("before divide"); return 1 }
//go:noinline
func order(b []int, z int) { slices.Sort(b[10/z+mark():]) }
func main(){ order([]int{2, 1},0) }
GO
cat > "$w/input/capacity/main.go" <<'GO'
package main
import("fmt";"slices")
func order(s string) int { b:=[]byte(s); slices.Sort(b); return cap(b) }
func main(){ fmt.Println(order("qb")) }
GO
cat > "$w/input/shadow/main.go" <<'GO'
package main
import "fmt"
type holder struct{ N int }
func (h holder) Sort(x []int) { x[0] = h.N }
func main(){ slices := holder{7}; x:=[]int{4,3}; slices.Sort(x); a:=x[0]; b:=x[1]; fmt.Println(a,b) }
GO
(cd "$w/input"; go build -p 1 -buildvcs=false ./float ./named ./funcvalue ./ambiguous ./capacity ./shadow)
set +e
(cd "$w/input"; go run -p 1 -buildvcs=false ./ambiguous) >"$w/ambiguous-go.out" 2>"$w/ambiguous-go.err"
trap_result=$?
set -e
test "$trap_result" -ne 0
grep -Fxq 'before divide' "$w/ambiguous-go.out"
grep -Fq 'integer divide by zero' "$w/ambiguous-go.err"
refuse() {
 if "$compiler" translate --source "$w/input" --package "./$1" --postprocess none --out "$w/denied-$1" >"$w/diag-$1" 2>&1; then
  printf '%s\n' "unexpectedly translated $1" >&2; exit 1
 fi
 grep -Fq "$2" "$w/diag-$1" || { cat "$w/diag-$1" >&2; exit 1; }
 test ! -e "$w/denied-$1"
}
refuse float 'slices.Sort requires a supported slice of builtin integers or strings'
refuse named 'slices.Sort requires a supported slice of builtin integers or strings'
refuse funcvalue 'generic function values are not lowered'
refuse ambiguous 'slices.Sort adapter arguments mix calls with potentially trapping operands'
refuse capacity 'conversion'
"$compiler" translate --source "$w/input" --package ./shadow --postprocess none --out "$w/shadow"
test ! -e "$w/shadow/go2rust-stdlib-adapters.json"
! grep -q 'sort_ordered' "$w/shadow/src/go_slice.rs"
(cd "$w/input"; go run -p 1 -buildvcs=false ./shadow) >"$w/shadow-go.out"
rm -rf "$w/input"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo "$@")
}
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native "$w/rust" test --offline --locked "${flags[@]}" > "$w/$mode.tests"
 grep -Fq '4 passed; 0 failed' "$w/$mode.tests"
 native "$w/rust" run --quiet --offline --locked "${flags[@]}" > "$w/$mode.out"
 cmp "$w/go.out" "$w/$mode.out"
 native "$w/shadow" run --quiet --offline --locked "${flags[@]}" >"$w/$mode.shadow"
 cmp "$w/shadow-go.out" "$w/$mode.shadow"
done
python3 - "$w/again/src/go_slice.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
needle='store[self.off..self.off+self.len].sort_unstable();'
assert s.count(needle)==1
p.write_text(s.replace(needle,'store[self.off..self.off+self.len].sort_unstable_by(|a,b|b.cmp(a));'))
PY
if native "$w/again" test --offline --locked >"$w/mutant.log" 2>&1; then exit 1; fi
grep -Fq 'incorrect signed comparison' "$w/mutant.log"
echo 'PASS: stock Ints and Strings declarations, 4 Go/native tests, raw 25,440-line replay in both Rust builds, 5 admission refusals, shadow control, reversed-order mutation caught'
