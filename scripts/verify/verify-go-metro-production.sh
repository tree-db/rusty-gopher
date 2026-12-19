#!/usr/bin/env bash
# Usage: [METRO_COMPILER=/path/to/go2rust] ./verify-go-metro-production.sh [pre-change-go2rust]
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
mkdir "$w"/{go-home,tools,native-home,tmp,results}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${METRO_COMPILER:-"$w/gopher"}
if [[ -z ${METRO_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
src="$d/upstream/go-metro-5059e0b"; oracle="$d/oracle/go-metro"
(cd "$src"; sha256sum -c SHA256SUMS; while read -r blob f; do test "$(git hash-object "$f")" = "$blob"; done <GIT-BLOBS)
(
 cd "$src"
 GOFLAGS=-tags=purego go list -json . >"$w/results/go-list"
 GOFLAGS=-tags=purego go test -p 1 -count=1 -buildvcs=false -v . >"$w/results/original-test"
)
for testname in Test64 Test64RandomInputs Test128 TestHash64MatchesReference; do
 grep -Fq -- "--- PASS: $testname " "$w/results/original-test"
done
translate() {
 local compiler=$1 root=$2 out=$3
 "$compiler" translate --source "$root" --package . --tests omit --postprocess none --out "$out"
}
refuse() {
 local compiler=$1 root=$2 name=$3 diagnostic=$4 rc=0
 translate "$compiler" "$root" "$w/$name" >"$w/results/$name" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$name" ]] || ! grep -Fq "$diagnostic" "$w/results/$name"; then
  cat "$w/results/$name" >&2
  echo "Expected atomic refusal ($name), got $rc" >&2
  exit 1
 fi
}
if [[ -n "$old" ]]; then
 GOFLAGS=-tags=purego refuse "$old" "$src" no-local-array 'only simple array-index assignment'
 grep -Fq '"path":"metro128.go","line":30,"column":4' "$w/results/no-local-array"
fi
refuse "$c" "$src" missing-purego 'cgo and assembly are outside this slice'
GOFLAGS=-tags=purego translate "$c" "$src" "$w/metro"
GOFLAGS=-tags=purego translate "$c" "$src" "$w/repeat"
diff -rq "$w/metro" "$w/repeat"
diff -rq "$w/metro" "$d/generated/go-metro-purego"
python3 -E - "$w/results/go-list" "$src" "$w/metro" <<'PY'
import hashlib,json,pathlib,re,sys
meta,src,r = map(pathlib.Path,sys.argv[1:])
p=json.loads(meta.read_text())
assert p['ImportPath']=='github.com/dgryski/go-metro'
assert p['GoFiles']==['gen.go','metro128.go','metro64.go'],p
assert p['TestGoFiles']==['metro_test.go','ref_test.go']
assert p['IgnoredGoFiles']==['metro_stub.go'] and not p.get('SFiles')
assert set(p['IgnoredOtherFiles'])=={'metro_amd64.s','metro_arm64.s'}
manifest=json.loads((r/'go2rust-manifest.json').read_text())
assert set(manifest['not_selected'])=={'metro_stub.go','metro_test.go','ref_test.go'},manifest
assert len(manifest['files'])==3,manifest
assert {x['go'] for x in manifest['files']}==set(p['GoFiles']),manifest
pub=set()
for row in manifest['files']:
 f=row['go']; g=row['rust']
 assert row['role']=='production' and row['package']==p['ImportPath']
 assert row['sha256']==hashlib.sha256((src/f).read_bytes()).hexdigest(),f
 assert g=='src/ported/'+f.removesuffix('.go')+'.rs',g
 source=(r/g).read_text()
 pub.update(re.findall(r'^pub fn g_([A-Z]\w*)\(',source,re.M))
 if f=='metro64.go':
  assert '.rotate_left(' in source and 'go_std::read_le64' in source,source[:1000]
 if f=='metro128.go':
  assert '.wrapping_add(_g_array_update)' in source and '^ _g_array_update' in source,source[:1000]
assert pub=={'Hash64','Hash64Str','Hash128'},pub
assert not list(r.rglob('*.go'))
provided=set(json.loads((r/'go2rust-stdlib-adapters.json').read_text())['provided'])
assert {'math/bits.RotateLeft64 (native Rust modulo-64 rotation)',
        'encoding/binary.BigEndian/LittleEndian Uint and PutUint (16/32/64)'}<=provided,provided
PY
mkdir -p "$w/original/cmd/metro-oracle" "$w/metro/examples"
cp -R "$src/." "$w/original/"
cp "$oracle/driver.go.in" "$w/original/cmd/metro-oracle/main.go"
(cd "$w/original"; GOFLAGS=-tags=purego go build -p 1 -buildvcs=false -trimpath -o "$w/go-oracle" ./cmd/metro-oracle)
module=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/metro/src/lib.rs")
test -n "$module"
sed "s/@MODULE@/$module/g" "$oracle/driver.rs.in" >"$w/metro/examples/oracle.rs"
python3 -E "$oracle/cases.py" nominal >"$w/results/nominal.cases"
python3 -E "$oracle/cases.py" heldout >"$w/results/heldout.cases"
test "$(wc -l <"$w/results/nominal.cases")" = 7992
test "$(wc -l <"$w/results/heldout.cases")" = 2048
for set in nominal heldout; do
 "$w/go-oracle" <"$w/results/$set.cases" >"$w/results/$set.go"
 test "$(wc -l <"$w/results/$set.go")" = "$(wc -l <"$w/results/$set.cases")"
done

sys=$(rustc --print sysroot)/bin
for bin in cargo rustc rustdoc; do ln -s "$sys/$bin" "$w/tools/$bin"; done
for bin in cc gcc as ar ld; do ln -s "$(command -v "$bin")" "$w/tools/$bin"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on the native Rust PATH' >&2
 exit 1
fi
native() {
 local where=$1; shift
 (cd "$where"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
native_run() { env -i PATH="$w/tools" HOME="$w/native-home" "$@"; }

control="$d/fixtures/local-array-rotate"
(cd "$control"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-control" .)
"$w/go-control" >"$w/results/control.go"
translate "$c" "$control" "$w/control"
python3 -E - "$w/results/control.go" <<'PY'
import pathlib,sys
lines=pathlib.Path(sys.argv[1]).read_text().splitlines()
assert lines[:4]==['2 9223372036854775810 4 3','4611686018427387904','56','109'],lines[:4]
mask=(1<<64)-1
assert len(lines)==84
for s in lines[4:]:
 x,k,val=map(int,s.split())
 a=k%64
 assert val==((x<<a)|(x>>(64-a)))&mask, (x,k,val)
PY
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native "$w/metro" build --offline --locked "${args[@]}" --example oracle >"$w/results/build-$mode" 2>&1 || { cat "$w/results/build-$mode" >&2; exit 1; }
 for set in nominal heldout; do
  native_run "$w/metro/target/$mode/examples/oracle" <"$w/results/$set.cases" >"$w/results/$set.$mode"
  cmp "$w/results/$set.go" "$w/results/$set.$mode"
 done
 native "$w/control" build --offline --locked "${args[@]}" >"$w/results/control-build-$mode" 2>&1 || { cat "$w/results/control-build-$mode" >&2; exit 1; }
 native_run "$w/control/target/$mode/go2rust-output" >"$w/results/control.$mode"
 cmp "$w/results/control.go" "$w/results/control.$mode"
done
(cd "$w/results"; sha256sum -c "$oracle/reference.sha256")

mkdir "$w/probe"
printf 'module example.org/metro-negative\ngo 1.26.0\n' >"$w/probe/go.mod"
for mode in dynamic signed global alias capture rotate-direct rotate-enclosing rotate-hidden; do
 p="$w/probe/main.go"
 printf 'package main\n' >"$p"
 detail='only simple array-index assignment'
 case "$mode" in
  dynamic)
   cat >>"$p" <<'GO'
import "fmt"
func edit(k int) uint64 { v := [2]uint64{3,4}; v[k] += 9; return v[k] }
func main(){fmt.Println(edit(0))}
GO
   ;;
  signed)
   cat >>"$p" <<'GO'
import "fmt"
func main(){ v := [2]int64{3,4}; v[0] += 9; fmt.Println(v[0]) }
GO
   ;;
  global)
   cat >>"$p" <<'GO'
import "fmt"
var v = [2]uint64{3,4}
func main(){ v[0] += 9; fmt.Println(v[0]) }
GO
   ;;
  alias)
   cat >>"$p" <<'GO'
import "fmt"
func edit(q []uint64) uint64 { q[0] = 7; return 9 }
func main(){ v := [2]uint64{3,4}; q := v[:]; v[0] += edit(q); fmt.Println(v[0]) }
GO
   detail='sliced array slot requires a simple indexed store'
   ;;
  capture)
   cat >>"$p" <<'GO'
import "fmt"
func main(){ v := [2]uint64{3,4}; f := func() uint64 { return v[1] }; v[0] += f(); fmt.Println(v[0]) }
GO
   detail='"code":"unsupported"'
   ;;
  rotate-direct)
   cat >>"$p" <<'GO'
import ("fmt"; B "math/bits")
func mark() int {fmt.Println("call reached"); return 1}
func main(){var d int; fmt.Println(B.RotateLeft64(uint64(1/d), mark()))}
GO
   detail='mixes calls with potentially trapping operands'
   ;;
  rotate-enclosing)
   cat >>"$p" <<'GO'
import ("fmt"; B "math/bits")
func mark() uint64 {fmt.Println("call reached"); return 1}
func main(){var d int; fmt.Println(B.RotateLeft64(mark(), -1) + uint64(1/d))}
GO
   detail='mixes calls with potentially trapping operands'
   ;;
  rotate-hidden)
   cat >>"$p" <<'GO'
import "fmt"
func main(){var d uint64; fmt.Println(1/d+reached())}
GO
   cat >"$w/probe/zz_rotate.go" <<'GO'
package main
import ("fmt"; B "math/bits")
func reached() uint64 {fmt.Println("call reached"); return B.RotateLeft64(1,1)}
GO
   detail='bit rotation graph mixes calls with potentially trapping operands'
   ;;
 esac
 (cd "$w/probe"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-probe" .)
 case "$mode" in
  alias)
   "$w/go-probe" >"$w/results/alias.out"
   # The actual Go read/modify/write uses 7, not a stale 3.
   printf '16\n' | cmp - "$w/results/alias.out"
   ;;
  rotate-direct|rotate-enclosing|rotate-hidden)
   if "$w/go-probe" >"$w/results/$mode.stdout" 2>"$w/results/$mode.stderr"; then exit 1; fi
   test -s "$w/results/$mode.stderr"
   grep -Fq 'integer divide by zero' "$w/results/$mode.stderr"
   printf 'call reached\n' | cmp - "$w/results/$mode.stdout"
   printf '%s Go stdout before divide: call reached\n' "$mode"
   ;;
 esac
 refuse "$c" "$w/probe" "negative-$mode" "$detail"
done

# Same cross-file rotate-only graph, but the call and division now belong
# to distinct Go statements and have an unambiguous, matching order.
cat >"$w/probe/main.go" <<'GO'
package main
import "fmt"
func main(){d:=uint64(2); v:=reached(); fmt.Println(10/d+v)}
GO
(cd "$w/probe"; go build -p 1 -buildvcs=false -trimpath -o "$w/go-probe" .)
"$w/go-probe" >"$w/results/rotate-hidden-ordered.go"
printf 'call reached\n7\n' | cmp - "$w/results/rotate-hidden-ordered.go"
translate "$c" "$w/probe" "$w/rotate-ordered"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native "$w/rotate-ordered" build --offline --locked "${args[@]}" >"$w/results/rotate-ordered-build-$mode" 2>&1 ||
  { cat "$w/results/rotate-ordered-build-$mode" >&2; exit 1; }
 native_run "$w/rotate-ordered/target/$mode/go2rust-output" >"$w/results/rotate-ordered.$mode"
 cmp "$w/results/rotate-hidden-ordered.go" "$w/results/rotate-ordered.$mode"
done

echo 'PASS: stock purego GoMetro, all 3 production APIs, 4 original Go-only tests, 10,040 Go/Rust records per profile including 2,048 held out, 84 arithmetic controls, an ordered cross-file rotate call and 9 atomic refusals'
