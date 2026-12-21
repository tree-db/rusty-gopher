#!/usr/bin/env bash
# Usage: ./verify-stdlib-call-sites.sh [candidate-go2rust] [pre-feature-go2rust]
set -euo pipefail
if (( $# > 2 )); then echo 'Usage: ./verify-stdlib-call-sites.sh [candidate-go2rust] [pre-feature-go2rust]' >&2; exit 2; fi
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home/tmp,tools,config,proof}
export HOME="$w/home" TMPDIR="$w/home/tmp" XDG_CONFIG_HOME="$w/config"
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off
export GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
compiler=${1:-"$w/gopher"}; old=${2:-}
if (( $# == 0 )); then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
compiler=$(realpath -e -- "$compiler"); if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
old_ledger=0
if [[ -n "$old" && $("$old" translate --help 2>&1 || :) == *-stdlib-calls* ]]; then old_ledger=1; fi
ledger=go2rust-stdlib-call-sites.json
heap=go1.26.3-linux-amd64-v1-heap
translate() {
 local bin=$1 source=$2 tests=$3 out=$4; shift 4
 "$bin" translate --source "$source" --package . --tests "$tests" --postprocess none --out "$out" "$@"
}
archive() {
 local module=$1 source=$2 sel=$3 profile=$4 go_flag=$5 expected=$6
 (cd "$source"; sha256sum -c SHA256SUMS; go test -p 1 -count=1 -buildvcs=false "$go_flag" -v .) >"$w/proof/$module-go.log"
 [[ $(grep -c '^--- PASS:' "$w/proof/$module-go.log") == "$expected" ]]
 cp -R -- "$source" "$w/$module-mirror"
 translate "$compiler" "$source" "$sel" "$w/$module-off" --append-profile "$profile"
 translate "$compiler" "$source" "$sel" "$w/$module-on" --append-profile "$profile" --stdlib-calls
 translate "$compiler" "$w/$module-mirror" "$sel" "$w/$module-repeat" --append-profile "$profile" --stdlib-calls
 test ! -e "$w/$module-off/$ledger"
 diff -rq --exclude "$ledger" "$w/$module-off" "$w/$module-on"
 diff -rq "$w/$module-on" "$w/$module-repeat"
 if [[ -n "$old" ]]; then
  translate "$old" "$source" "$sel" "$w/$module-before" --append-profile "$profile"
  diff -rq "$w/$module-before" "$w/$module-off"
  if (( old_ledger )); then
   translate "$old" "$source" "$sel" "$w/$module-older-audit" --append-profile "$profile" --stdlib-calls
   diff -rq --exclude "$ledger" "$w/$module-before" "$w/$module-older-audit"
  fi
 fi
 cp -- "$w/$module-on/$ledger" "$w/proof/$module.json"
}
archive varint "$d/upstream/go-varint-v007" unit-examples "$heap" -gcflags=all=-d=variablemakethreshold=0 9
archive uniseg "$d/upstream/go-uniseg" include "$heap-noinline" '-gcflags=all=-d=variablemakethreshold=0 -l' 9
archive anchor "$d/upstream/anchor-name-v100" unit-examples "$heap" -gcflags=all=-d=variablemakethreshold=0 2

# Observe the actual callers in the unchanged purego production crate.
metro="$d/upstream/go-metro-5059e0b"
(cd "$metro"; sha256sum -c SHA256SUMS; GOFLAGS=-tags=purego go list -json .) >"$w/proof/metro-sources.log"
GOFLAGS=-tags=purego translate "$compiler" "$metro" omit "$w/metro-off"
GOFLAGS=-tags=purego translate "$compiler" "$metro" omit "$w/metro-on" --stdlib-calls
diff -rq "$d/generated/go-metro-purego" "$w/metro-off"
diff -rq --exclude "$ledger" "$w/metro-off" "$w/metro-on"
if [[ -n "$old" ]]; then
 GOFLAGS=-tags=purego translate "$old" "$metro" omit "$w/metro-before"
 diff -rq "$w/metro-before" "$w/metro-off"
fi
cp "$w/metro-on/$ledger" "$w/proof/metro.json"

# The newly shipped natural sort emits native byte cmp calls, but their
# symbols remain unaudited in this independent extension.
sortorder="$d/upstream/sortorder-edc3fa9"
(cd "$sortorder"; sha256sum -c SHA256SUMS) >"$w/proof/sortorder-sources.log"
translate "$compiler" "$sortorder" omit "$w/sortorder-off"
translate "$compiler" "$sortorder" omit "$w/sortorder-on" --stdlib-calls
diff -ru "$d/generated/sortorder" "$w/sortorder-off"
diff -rq --exclude "$ledger" "$w/sortorder-off" "$w/sortorder-on"
if [[ -n "$old" ]]; then
 translate "$old" "$sortorder" omit "$w/sortorder-before"
 diff -rq "$w/sortorder-before" "$w/sortorder-off"
fi
cp "$w/sortorder-on/$ledger" "$w/proof/sortorder.json"

# Exact typed aliases and a read nested in rotation. Fake imports,
# BigEndian and PutUint remain outside the audited subset.
mkdir -p "$w/metro-control"/{fakebits,fakewire}
printf 'module example.org/ledger-metro\n\ngo 1.26\n' >"$w/metro-control/go.mod"
cat >"$w/metro-control/main.go" <<'GO'
package metrocontrol
import (
 wire "encoding/binary"
 rotor "math/bits"
 bits "example.org/ledger-metro/fakebits"
 binary "example.org/ledger-metro/fakewire"
)
func Check() bool {
 buf := []byte{1,2,3,4,5,6,7,8}
 wire.LittleEndian.PutUint16(buf, 513)
 r := rotor.RotateLeft64(wire.LittleEndian.Uint64(buf), 1)
 d := wire.LittleEndian.Uint32(buf)
 c := wire.LittleEndian.Uint16(buf)
 big := wire.BigEndian.Uint16(buf)
 fakeRead := binary.LittleEndian.Uint16(buf)
 fakeRotate := bits.RotateLeft64(1,1)
 return r == 0x100e0c0a08060402 && d == 0x04030201 && c == 513 && big == 258 && fakeRead == 77 && fakeRotate == 88
}
GO
cat >"$w/metro-control/fakebits/fake.go" <<'GO'
package fakebits
func RotateLeft64(x uint64, k int) uint64 { return 88 }
GO
cat >"$w/metro-control/fakewire/fake.go" <<'GO'
package fakewire
type endian uint16
const LittleEndian endian = 77
func (e endian) Uint16(b []byte) uint16 { return uint16(e) }
GO
cat >"$w/metro-control/main_test.go" <<'GO'
package metrocontrol
import (
 wire "encoding/binary"
 rotor "math/bits"
 "testing"
)
func TestRotateAndEndian(t *testing.T) {
 if !Check() { t.Fatal("rotate/read/write/alias mismatch") }
}
func BenchmarkRepeated(b *testing.B) {
 buf := []byte{1,2}
 for i := 0; i < b.N; i++ {
  _ = rotor.RotateLeft64(uint64(wire.LittleEndian.Uint16(buf)), i)
 }
}
GO
(cd "$w/metro-control"; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/proof/metro-control-go.log"
grep -Fq -- '--- PASS: TestRotateAndEndian ' "$w/proof/metro-control-go.log"
translate "$compiler" "$w/metro-control" unit-examples "$w/metro-control-off"
translate "$compiler" "$w/metro-control" unit-examples "$w/metro-control-on" --stdlib-calls
translate "$compiler" "$w/metro-control" include "$w/metro-control-all" --bench-replay 7 --stdlib-calls
diff -rq --exclude "$ledger" "$w/metro-control-off" "$w/metro-control-on"
if [[ -n "$old" ]]; then
 translate "$old" "$w/metro-control" unit-examples "$w/metro-control-before"
 diff -rq "$w/metro-control-off" "$w/metro-control-before"
fi
for target in metro-control-on metro-control-all; do cp "$w/$target/$ledger" "$w/proof/$target.json"; done

# Identical Go selector spelling may refer to a different package. The older
# provided list may include routines that are bundled but never called.
# Keep a hostile marker-shaped Go literal and comment; source and runtime bytes
# must stay unchanged, and physical lines must not come from a //line directive.
mkdir -p "$w/control"/{fakebits,fakeutf}
printf 'module example.org/ledger-control\n\ngo 1.26\n' > "$w/control/go.mod"
cat > "$w/control/main.go" <<'GO'
package ledgercontrol
import (
 "bytes"
 checkbits "math/bits"
 bits "example.org/ledger-control/fakebits"
 utf8 "example.org/ledger-control/fakeutf"
)
// GO2RUST_STDLIB_CALL_SITE:17 is a caller comment, not compiler metadata.
const markerBytes = "\x00GO2RUST_STDLIB_CALL_SITE:17\x00"
func Marker() string { return markerBytes }
func RawByteSearch(a,b []byte) bool { return bytes.Equal(a,b) }
//line /PRIVATE-NOT-A-REAL-SOURCE/generated.go:123
func Score(x uint64) int { return checkbits.Len64(x) + bits.Len64(x) + utf8.RuneCountInString("x") }
GO
cat > "$w/control/fakebits/fake.go" <<'GO'
package fakebits
func Len64(x uint64) int { return 10 }
GO
cat > "$w/control/fakeutf/fake.go" <<'GO'
package fakeutf
func RuneCountInString(s string) int { return 20 }
GO
cat > "$w/control/main_test.go" <<'GO'
package ledgercontrol
import (
 "math/bits"
 "testing"
 "unicode/utf8"
)
func TestTypedAndMarker(t *testing.T) {
 if Marker() != "\x00GO2RUST_STDLIB_CALL_SITE:17\x00" || Score(1) != 31 || bits.Len64(4) != 3 {
  t.Fatal("changed marker or fake function")
 }
}
func BenchmarkRemoved(b *testing.B) { _ = utf8.RuneCountInString("unused test root") }
GO
(cd "$w/control"; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/proof/control-go.log"
translate "$compiler" "$w/control" unit-examples "$w/control-on" --stdlib-calls
translate "$compiler" "$w/control" unit-examples "$w/control-off"
diff -rq --exclude "$ledger" "$w/control-off" "$w/control-on"
"$compiler" translate --source "$w/control" --package . --tests unit-examples --postprocess fmt --stdlib-calls --out "$w/control-fmt"
cmp -- "$w/control-on/$ledger" "$w/control-fmt/$ledger"
translate "$compiler" "$w/control" omit "$w/control-omit" --stdlib-calls
translate "$compiler" "$w/control" include "$w/control-all" --bench-replay 7 --stdlib-calls
cp -- "$w/control-on/$ledger" "$w/proof/control.json"
cp -- "$w/control-fmt/go2rust-postprocess.json" "$w/proof/control-fmt-postprocess.json"
cp -- "$w/control-omit/$ledger" "$w/proof/control-omit.json"
cp -- "$w/control-all/$ledger" "$w/proof/control-all.json"

mkdir "$w/unused"; printf 'module example.org/ledger-unused\n\ngo 1.26\n' >"$w/unused/go.mod"
cat > "$w/unused/unused.go" <<'GO'
package ledgerunused
import "bytes"
func Same(a,b []byte) bool { return bytes.Equal(a,b) }
GO
translate "$compiler" "$w/unused" omit "$w/unused-on" --stdlib-calls
cp -- "$w/unused-on/$ledger" "$w/proof/unused.json"

# No marker/ledger or partial source may escape after a failure in a later
# original file. An existing output directory and its contents are untouched.
cp -R -- "$w/control" "$w/failure-source"
printf 'package ledgercontrol\n\nfunc Unsupported() { go Score(1) }\n' >"$w/failure-source/z_unsupported.go"
(cd "$w/failure-source"; go test -p 1 -count=1 -buildvcs=false -run '^$' .) >"$w/proof/failure-go.log"
rc=0; translate "$compiler" "$w/failure-source" omit "$w/failed-crate" --stdlib-calls >"$w/proof/refusal.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/failed-crate" && ! -L "$w/failed-crate" ]]; grep -Fq 'z_unsupported.go' "$w/proof/refusal.log"
mkdir "$w/preexisting"; printf 'keep me\n' >"$w/preexisting/sentinel"
rc=0; translate "$compiler" "$w/control" omit "$w/preexisting" --stdlib-calls >"$w/proof/preexisting.log" 2>&1 || rc=$?
[[ $rc == 2 ]]; grep -Fxq 'keep me' "$w/preexisting/sentinel"; [[ $(ls -A "$w/preexisting") == sentinel ]]

python3 -I - "$d" "$w" <<'PY'
import collections, json, re, sys
from pathlib import Path
d,w=map(Path,sys.argv[1:]); L='go2rust-stdlib-call-sites.json'
prefix=b'\0GO2RUST_STDLIB_CALL_SITE:'
def loc(file, term):
 text=file.read_bytes().splitlines()
 points=[(i+1,line.index(term)+1) for i,line in enumerate(text) if term in line]
 assert len(points)==1,(file,term,points)
 return points[0]
def row(source, path, word, package, symbol, kind):
 line,column=loc(source/path,word)
 return {'package':package,'go':path,'line':line,'column':column,'symbol':symbol,'kind':kind}
def verify(out, entries):
 root=w/out; data=json.loads((root/L).read_text()); assert data['schema']=='go2rust-stdlib-call-sites/v1'
 assert data['covered_symbols']==covered
 assert data['sites']==entries,(out,data,entries)
 expected=[]
 for name in data['covered_symbols']:
  got=[r for r in entries if r['symbol']==name]
  if got: expected.append({'symbol':name,'kind':got[0]['kind'],'count':len(got)})
 assert data['counts']==expected,(data,expected)
 assert all(prefix not in rs.read_bytes() and b'\0' not in rs.read_bytes() for rs in root.rglob('*.rs'))
 assert '/PRIVATE-NOT-A-REAL-SOURCE' not in (root/L).read_text()
kind='compatibility-shim'; prim='rust-primitive'; bits='math/bits.Len64'; utf='unicode/utf8.RuneCountInString'
rotate='math/bits.RotateLeft64'
le=lambda n: f'encoding/binary.LittleEndian.Uint{n}'
original_covered=[bits,utf,'unicode.IsLetter','unicode.IsNumber','unicode.ToLower']
before_trailing_zeros=original_covered+[rotate,le(16),le(32),le(64)]
before_bit_counts=before_trailing_zeros+['math/bits.TrailingZeros8']
before_rotate32=before_bit_counts+['math/bits.OnesCount8','math/bits.Len']
before_backward=before_rotate32+['math/bits.RotateLeft32']
before_forward=before_backward+['slices.Backward']
before_unicode_categories=before_forward+['slices.All','slices.Values']
before_punct=before_unicode_categories+['unicode.IsLower','unicode.IsUpper','unicode.IsDigit']
before_scripts=before_punct+['unicode.IsPunct']
covered=before_scripts+['unicode.IsSymbol','unicode.Is']
source=d/'upstream/go-varint-v007'; verify('varint-on',[row(source,'varint.go',b'bits.Len64(', 'github.com/multiformats/go-varint',bits,prim)])
source=d/'upstream/go-uniseg'; verify('uniseg-on',[row(source,'grapheme.go',b'utf8.RuneCountInString(', 'github.com/rivo/uniseg',utf,kind)])
source=d/'upstream/anchor-name-v100'; verify('anchor-on',[row(source,'main.go',n.encode()+b'(', 'github.com/shurcooL/sanitized_anchor_name',n,kind) for n in ('unicode.IsLetter','unicode.IsNumber','unicode.ToLower')])
source=w/'control'; pkg='example.org/ledger-control'
a=row(source,'main.go',b'checkbits.Len64(',pkg,bits,prim); b=row(source,'main_test.go',b'bits.Len64(',pkg,bits,prim); c=row(source,'main_test.go',b'utf8.RuneCountInString(',pkg,utf,kind)
verify('control-on',[a,b]); verify('control-fmt',[a,b]); verify('control-all',[a,b,c]); verify('control-omit',[a]); verify('unused-on',[])
assert (w/'unused-on/go2rust-stdlib-adapters.json').exists(), 'bundled runtime manifest should still exist even with zero audited sites'

for name in ('varint','uniseg','anchor'):
 earlier=w/(name+'-older-audit')/L
 if earlier.exists():
  old=json.loads(earlier.read_text()); now=json.loads((w/(name+'-on')/L).read_text())
  assert old['covered_symbols'] in (original_covered,before_trailing_zeros,before_bit_counts,
                                    before_rotate32,before_backward,before_forward,before_unicode_categories,before_punct,before_scripts,covered),old
  old['covered_symbols']=now['covered_symbols']
  assert old==now,(old,now)

# Use Go's own file selection and physical byte positions, not the compiler
# ledger or a scan of ignored Go tests. The verified source hashes pin the
# plain selectors. Count all physical matches, including nested calls.
metro=d/'upstream/go-metro-5059e0b'
logs=(w/'proof'/'metro-sources.log').read_text()
meta=json.loads(logs[logs.index('{'):])
files=meta['GoFiles']
assert files==['gen.go','metro128.go','metro64.go'],meta
assert meta['TestGoFiles']==['metro_test.go','ref_test.go'] and not meta.get('SFiles')
pattern=re.compile(rb'(?<![a-zA-Z0-9_])(bits\.RotateLeft64|binary\.LittleEndian\.Uint(16|32|64))\(')
metrosites=[]
for f in files:
 for i,line in enumerate((metro/f).read_bytes().splitlines(),1):
  for match in pattern.finditer(line):
   symbol=rotate if match[2] is None else le(match[2].decode())
   metrosites.append({'package':meta['ImportPath'],'go':f,'line':i,'column':match.start()+1,
                      'symbol':symbol,'kind':prim if symbol==rotate else kind})
assert collections.Counter(site['symbol'] for site in metrosites)=={rotate:18,le(16):2,le(32):2,le(64):14}
verify('metro-on',metrosites)
assert all(not s['go'].endswith('_test.go') for s in metrosites)
verify('sortorder-on',[])
m=w/'metro-control'; pkg='example.org/ledger-metro'; f='main.go'; t='main_test.go'
mixed=[row(m,f,b'rotor.RotateLeft64(',pkg,rotate,prim)] + [
 row(m,f,f'wire.LittleEndian.Uint{n}('.encode(),pkg,le(n),kind) for n in (64,32,16)]
repeated=[row(m,t,b'rotor.RotateLeft64(',pkg,rotate,prim),
          row(m,t,b'wire.LittleEndian.Uint16(',pkg,le(16),kind)]
verify('metro-control-on',mixed)
verify('metro-control-all',mixed+repeated)
assert 'let _g_bench_n: i64 = 7i64;' in (w/'metro-control-all/src/ported/main_test.rs').read_text()
PY

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then echo 'Go appeared on the native test PATH' >&2; exit 1; fi
native() {
 local out=$1; shift
 (cd "$w/$out"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_TARGET_DIR="$w/$out-target" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$@")
}
for module in varint uniseg anchor control metro-control; do
 case "$module" in varint|uniseg) expected=9 ;; anchor) expected=2 ;; control|metro-control) expected=1 ;; esac
 for mode in debug release; do
  flags=(); [[ "$mode" != release ]] || flags=(--release)
  native "$module-on" cargo test --offline --locked --lib "${flags[@]}" >"$w/proof/$module-$mode.log" 2>&1 || { cat -- "$w/proof/$module-$mode.log"; exit 1; }
  grep -Fq "$expected passed; 0 failed; 0 ignored" "$w/proof/$module-$mode.log" ||
   { cat -- "$w/proof/$module-$mode.log"; exit 1; }
 done
done
for mode in debug release; do
 flags=(); [[ "$mode" != release ]] || flags=(--release)
 native metro-control-all cargo test --offline --locked --lib "${flags[@]}" -- --ignored >"$w/proof/metro-control-fixed-$mode.log" 2>&1 ||
  { cat -- "$w/proof/metro-control-fixed-$mode.log"; exit 1; }
 grep -Fq '1 passed; 0 failed; 0 ignored' "$w/proof/metro-control-fixed-$mode.log" &&
  grep -Fq 'g_BenchmarkRepeated ... ok' "$w/proof/metro-control-fixed-$mode.log" ||
  { cat -- "$w/proof/metro-control-fixed-$mode.log"; exit 1; }
done
if [[ -n ${STDLIB_SITE_REPLAY_OUT:-} ]]; then mkdir -- "$STDLIB_SITE_REPLAY_OUT"; cp -- "$w/proof/"* "$STDLIB_SITE_REPLAY_OUT/"; fi
echo 'PASS: existing five audited symbols, unchanged GoMetro production (18 rotation and 18 endian sites), no non-ledger byte changes, typed aliases and lexical counts, Go-free native debug/release, rustfmt and atomic refusals'
