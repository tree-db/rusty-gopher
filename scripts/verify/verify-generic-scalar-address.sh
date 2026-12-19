#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.."; pwd)
p="$d/upstream/goutil-ptr-571c72f"
o="$d/oracle/generic-scalar-address"
w=$(mktemp -d)
stage=
trap 'rm -rf -- "$w"; if [[ -n "$stage" ]]; then rm -rf -- "$stage"; fi' EXIT
out=
if [[ -n ${GENERIC_SCALAR_ADDRESS_OUTPUT:-} ]]; then
 out=$GENERIC_SCALAR_ADDRESS_OUTPUT
 mkdir -p -- "$(dirname -- "$out")"
 parent=$(cd -- "$(dirname -- "$out")" && pwd -P)
 out="$parent/$(basename -- "$out")"
 if [[ -e "$out" || -L "$out" ]]; then
  echo "archive destination already exists: $out" >&2
  exit 1
 fi
fi
export GOENV=off GOWORK=off GOFLAGS= GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
unset GOEXPERIMENT GODEBUG
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
test "$(rustc --version | cut -d' ' -f2)" = 1.93.1
while read -r expected f; do
 test "$(git hash-object "$p/$f")" = "$expected"
done < "$o/blobs.txt"
test "$(find "$p/x/ptr" -type f -printf '%f\n' | LC_ALL=C sort | paste -sd ' ')" = 'ptr.go ptr_test.go'
c=${1:-"$w/translator"}
if [[ -z ${1:-} ]]; then (cd "$d"; go build -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
(cd "$p"; go test -p 1 -buildvcs=false -count=1 -v ./x/ptr) > "$w/original-go.log"
for r in TestOf TestLegacyHelpers; do grep -F -- "--- PASS: $r " "$w/original-go.log"; done
for n in native repeat; do
 "$c" translate --source "$p" --package ./x/ptr --tests unit-examples --postprocess none --out "$w/$n"
done
diff -ru "$w/native" "$w/repeat"
if [[ -d "$d/generated/goutil-ptr" ]]; then diff -ru "$d/generated/goutil-ptr" "$w/native"; fi
"$c" translate --source "$p" --package ./x/ptr --tests omit --postprocess none --out "$w/production"
python3 - "$p" "$w" <<'PY'
import hashlib,json,sys
from pathlib import Path
p,w=map(Path,sys.argv[1:])
for mode, given in [('native',{'ptr.go':'production','ptr_test.go':'test'}),
                    ('production',{'ptr.go':'production'})]:
    files=json.loads((w/mode/'go2rust-manifest.json').read_text())['files']
    if {Path(f['go']).name:f['role'] for f in files} != given or len(files)!=len(given):
        raise SystemExit(f'wrong file map in {mode}')
    for f in files:
        if f['sha256'] != hashlib.sha256((p/f['go']).read_bytes()).hexdigest():
            raise SystemExit('source hash mismatch')
        if f['rust'] != 'src/ported/'+str(Path(f['go']).with_suffix('.rs')) or not (w/mode/f['rust']).stat().st_size:
            raise SystemExit('missing file-for-file Rust output')
    if list((w/mode).rglob('*.go')):
        raise SystemExit('unexpected Go source in generated crate')
roots=json.loads((w/'native/go2rust-test-selection.json').read_text())['roots']
if sorted((r['name'],r['kind'],r['selected']) for r in roots)!=[
    ('TestLegacyHelpers','unit',True),('TestOf','unit',True)]:
    raise SystemExit('original roots missing or skipped')
PY
grep -q 'pub fn g_Of<T:' "$w/production/src/ported/x/ptr/ptr.rs"
grep -q 'g_Of,g_Int,g_String,g_Bool' "$w/production"/src/groups/*/mod.rs
mkdir -p "$w/tools" "$w/home" "$w/probe/p" "$w/probe/observe" "$w/probe/print" "$w/probe/diag"
r=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$r/$n" "$w/tools/$n"; done
for n in cc gcc ar as ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go leaked into native tool PATH' >&2; exit 1; fi
native() {
 local project=$1; shift
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" "$@" --manifest-path "$w/$project/Cargo.toml"
}
printf 'module check.test/fresh-pointer\ngo 1.26\n' > "$w/probe/go.mod"
cp "$p/x/ptr/ptr.go" "$w/probe/p/ptr.go"
cp "$o/observe.go.in" "$w/probe/observe/observe.go"
cp "$o/main.go.in" "$w/probe/print/main.go"
(cd "$w/probe"; go run ./print) > "$w/oracle.go"
grep -qx 'true true false 1 -3 1 10 20 true true true 255' "$w/oracle.go"
"$c" translate --source "$w/probe" --package ./observe --tests omit --postprocess none --out "$w/observer"
mkdir -p "$w/observer/src/bin"
cp "$o/main.rs" "$w/observer/src/bin/observe.rs"
cat > "$w/probe/diag/diag_test.go" <<'GO'
package diag

import (
    "testing"
    api "check.test/fresh-pointer/p"
)
func TestDiagnostic(t *testing.T) {
    var empty *int
    a := api.Of(3)
    b := api.Of(3)
    alias := a
    t.Fatalf("observed pointers: %v / %v / %v / %v", a, alias, b, empty)
}
GO
if (cd "$w/probe"; go test -count=1 -v ./diag) > "$w/diag.go" 2>&1; then
 echo 'forced Go diagnostic did not fail' >&2; exit 1
fi
"$c" translate --source "$w/probe" --package ./diag --tests unit-examples --postprocess none --out "$w/diagnostic"
for profile in debug release; do
 opts=(); [[ $profile == debug ]] || opts=(--release)
 native native test --quiet --offline --locked --lib "${opts[@]}" > "$w/native-$profile.log" 2>&1
 grep -F '2 passed; 0 failed; 0 ignored' "$w/native-$profile.log"
 native production check --quiet --offline --locked --lib "${opts[@]}"
 native observer run --quiet --offline --locked "${opts[@]}" > "$w/oracle.$profile"
 cmp "$w/oracle.go" "$w/oracle.$profile"
 if native diagnostic test --quiet --offline --locked --lib "${opts[@]}" > "$w/diag.$profile" 2>&1; then
  echo 'forced Rust diagnostic did not fail' >&2; exit 1
 fi
done
python3 - "$w/diag.go" "$w/diag.debug" "$w/diag.release" <<'PY'
from pathlib import Path
import re,sys
for f in map(Path,sys.argv[1:]):
    found=re.findall(r'observed pointers: (0x[\da-f]+) / (0x[\da-f]+) / (0x[\da-f]+) / (<nil>)',f.read_text())
    if len(found)!=1:
        raise SystemExit(f'{f}: missing native scalar diagnostic')
    a,b,c,_=found[0]
    if int(a,16)==0 or int(c,16)==0 or a!=b or a==c:
        raise SystemExit(f'{f}: wrong live alias/fresh-slot address relationship')
PY
cp -a "$w/native" "$w/mutant"
rm -rf "$w/mutant/target"
sed -i 's/Ptr::new(value) }/Ptr::default() }/' "$w/mutant/src/ported/x/ptr/ptr.rs"
if native mutant test --quiet --offline --locked --lib > "$w/mutant.log" 2>&1; then
 echo 'removed-slot mutation survived' >&2; exit 1
fi
grep -F 'Of[int] failed, got: <nil>' "$w/mutant.log"
negative() {
 local pkg=$1 expected=$2
 shift 2
 mkdir "$w/probe/$pkg"
 cat > "$w/probe/$pkg/negative.go"
 (cd "$w/probe"; go test -p 1 -buildvcs=false "./$pkg") > "$w/$pkg.go.log" 2>&1
 refused "$pkg" omit "$expected"
}
refused() {
 local pkg=$1 mode=$2 expected=$3 rc=0 target="$w/refuse-$1"
 "$c" translate --source "$w/probe" --package "./$pkg" --tests "$mode" --postprocess none --out "$target" > "$w/$pkg.refused" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$target" || -L "$target" ]]; then
  echo "expected atomic translator refusal (exit 2) for $pkg, got $rc" >&2
  exit 1
 fi
 grep -F -- "$expected" "$w/$pkg.refused"
}
negative aggregate 'generic fresh address constructor requires one exact builtin scalar' <<'GO'
package aggregate
import p "check.test/fresh-pointer/p"
func Probe() bool { return p.Of([]int{1}) != nil }
GO
negative named 'generic fresh address constructor requires one exact builtin scalar' <<'GO'
package named
import p "check.test/fresh-pointer/p"
type named int
func Probe() bool { return p.Of(named(1)) != nil }
GO
negative float32 'generic fresh address constructor requires one exact builtin scalar' <<'GO'
package float32
import p "check.test/fresh-pointer/p"
func Probe() bool { return p.Of(float32(1)) != nil }
GO
negative firstclass 'generic function values are not lowered' <<'GO'
package firstclass
import p "check.test/fresh-pointer/p"
func Probe() bool { f := p.Of[int]; return f(1) != nil }
GO
negative constraint 'generic function must be a private local function' <<'GO'
package constraint
func Of[T ~int](v T) *T { return &v }
func Probe() bool { return Of(1) != nil }
GO
negative body 'generic function must be a private local function' <<'GO'
package body
func Of[T any](v T) *T { other := v; return &other }
func Probe() bool { return Of(1) != nil }
GO
negative fmtpointer 'format' <<'GO'
package fmtpointer
import "fmt"
func Probe(v *int) string { return fmt.Sprintf("%v", v) }
GO
# Immediate dereference does not necessarily set the old scalar-pointer
# graph flag. This Go-valid call observes spare conversion capacity anyway.
mkdir "$w/probe/hidden-cap" "$w/probe/hidden-cap-run" "$w/probe/diagnostic-cap"
cat > "$w/probe/hidden-cap/hidden.go" <<'GO'
package hiddencap

func Fresh[T any](v T) *T { return &v }
func fill(b []byte, v byte) { b[0] = v }
func Observe(s string) byte {
    b := []byte(s)
    fill(b, 0xfe)
    return *Fresh(b[:4][3] + b[0])
}
GO
cat > "$w/probe/hidden-cap-run/main.go" <<'GO'
package main
import (
    "fmt"
    "os"
    h "check.test/fresh-pointer/hidden-cap"
)
func main() { fmt.Println(h.Observe(os.Args[1])) }
GO
(cd "$w/probe"; go run -gcflags='all=-l -d=variablemakethreshold=0' ./hidden-cap-run abc) > "$w/hidden-cap.go"
grep -qx 254 "$w/hidden-cap.go"
refused hidden-cap omit 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using exported generic fresh scalar addresses'
# The second graph contains no generic declaration. Just its selected test
# uses the newly admitted bare inline pointer formatting.
sed -e 's/^package hiddencap$/package diagnosticcap/' -e '/^func Fresh/d' \
    -e 's/\*Fresh(b\[:4\]\[3\] + b\[0\])/b[:4][3] + b[0]/' \
    "$w/probe/hidden-cap/hidden.go" > "$w/probe/diagnostic-cap/hidden.go"
cat > "$w/probe/diagnostic-cap/diagnostic_test.go" <<'GO'
package diagnosticcap
import "testing"

func TestFatalPointer(t *testing.T) {
    a := 2
    if a != 2 { t.Fatalf("unexpected value: %v", &a) }
}
GO
(cd "$w/probe"; go test -p 1 -buildvcs=false -count=1 ./diagnostic-cap) > "$w/diagnostic-cap.go"
refused diagnostic-cap unit-examples 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
if [[ -n "$out" ]]; then
 stage=$(mktemp -d "$parent/.scalar-address.XXXXXXXX")
 for project in native production observer diagnostic; do
  cp -a "$w/$project" "$stage/$project"
  rm -rf "$stage/$project/target"
 done
 cp "$w/"{original-go.log,native-debug.log,native-release.log,oracle.go,oracle.debug,oracle.release,diag.go,diag.debug,diag.release,mutant.log} "$stage/"
 move_rc=0
 mv -nT -- "$stage" "$out" || move_rc=$?
 if [[ $move_rc != 0 || -e "$stage" || -L "$stage" ]]; then
  if [[ -e "$out" || -L "$out" ]]; then
   echo "archive destination appeared while publishing: $out" >&2
  else
   echo "could not publish archive: $out" >&2
  fi
  exit 1
 fi
 stage=
fi
echo 'PASS: 2 original Go units in Go-free Rust debug/release, exported production-only ABI, deterministic full source map, cross-package pointer identity, native diagnostic shape, live-slot mutation, and 9 atomic refusal controls.'
