#!/usr/bin/env bash
# The exact stock internal unit file; the separate stdout examples have their own verifier.
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [candidate]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
gr=$(cd -- "$(go env GOROOT)" && pwd -P)
sys=$(rustc --print sysroot)/bin
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
cleanup() {
 if [[ -d "$w/go" && ! -L "$w/go" ]]; then find -P "$w/go" -type d -exec chmod u+w -- {} +; fi
 rm -rf -- "$w"
}
trap cleanup EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
for path in cargo rustc rustdoc; do ln -s "$sys/$path" "$w/tools/$path"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on native Rust PATH' >&2; exit 1
fi
profile=go1.26.3-linux-amd64-v1-heap
heap=-gcflags=all=-d=variablemakethreshold=0
stock=(encoding/hex/hex.go encoding/hex/hex_test.go)
(cd "$gr/src"; sha256sum -c "$d/oracle/stock-hex/SHA256SUMS")
GOROOT="$gr" go test -p 1 "$heap" -count=1 -run '^Test' -v encoding/hex >"$w/go.units"
# Keep the tested package private without copying the full Go toolchain.
# The installed compiler and unchanged standard dependency files are read
# through symlinks. Only the isolated example file is moved out of scope.
mkdir -p "$w/go/src/encoding"
for f in "$gr"/*; do if [[ "${f##*/}" != src ]]; then ln -s "$f" "$w/go/${f##*/}"; fi; done
for f in "$gr/src"/*; do if [[ "${f##*/}" != encoding ]]; then ln -s "$f" "$w/go/src/${f##*/}"; fi; done
for f in "$gr/src/encoding"/*; do if [[ "${f##*/}" != hex ]]; then ln -s "$f" "$w/go/src/encoding/${f##*/}"; fi; done
cp -a -- "$gr/src/encoding/hex" "$w/go/src/encoding/hex"
for x in "$w/go" "$w/go/src" "$w/go/src/encoding" "$w/go/src/encoding/hex"; do
 [[ -d $x && ! -L $x && $(cd -- "$x" && pwd -P) == "$x" ]]
done
for x in "${stock[@]}" encoding/hex/example_test.go; do cmp "$gr/src/$x" "$w/go/src/$x"; done
chmod u+w "$w/go/src/encoding/hex"
mv -- "$w/go/src/encoding/hex/example_test.go" "$w/unselected-example_test.go"
selected=(TestEncode TestEncodeToString TestDecode TestDecodeString TestDecodeErr TestDecodeStringErr TestDecoderErr TestDumper TestDumper_doubleclose TestDumper_earlyclose TestDump TestEncoderDecoder)
printf '%s\n' "${selected[@]}" | LC_ALL=C sort >"$w/selected"
sed -n 's/^--- PASS: \(Test[^ ]*\) .*$/\1/p' "$w/go.units" | LC_ALL=C sort | cmp - "$w/selected"
stock() { GOROOT="$w/go" "$c" translate --source "$w/go/src" --stock-stdlib --package ./encoding/hex --tests unit-examples --append-profile "$profile" --postprocess none "$@"; }
stock --out "$w/crate"
stock --out "$w/twin"
diff -rq "$w/crate" "$w/twin"
python3 -I - "$w" "$gr" <<'PY'
import hashlib,json,sys
from pathlib import Path
w,g=map(Path,sys.argv[1:])
r=w/'crate'
want=set((w/'selected').read_text().splitlines())
sel=json.loads((r/'go2rust-test-selection.json').read_text())
assert sel['mode']=='unit-examples' and sel['package']=='encoding/hex'
assert {x['name'] for x in sel['roots'] if x['selected']}==want
assert not [x for x in sel['roots'] if x['kind']=='unit' and not x['selected']]
assert all(x['go']=='encoding/hex/hex_test.go' and x['line']>0 for x in sel['roots'])
assert json.loads((r/'go2rust-copybuffer-profile.json').read_text())['dispatch']=='plain-buffered'
man=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go']:x['role'] for x in man['files']}=={'encoding/hex/hex.go':'production','encoding/hex/hex_test.go':'test'}
for row in man['files']:
    source=(g/'src'/row['go']).read_bytes()
    assert hashlib.sha256(source).hexdigest()==row['sha256']
    assert row['rust']=='src/ported/'+row['go'].removesuffix('.go')+'.rs'
    assert (r/row['rust']).is_file()
assert not list(r.rglob('*.go'))
PY
for mode in debug release; do
 flags=()
 if [[ $mode == release ]]; then flags=(--release); fi
 PATH="$w/tools" cargo test --lib --offline --locked "${flags[@]}" --manifest-path "$w/crate/Cargo.toml" >"$w/$mode.units" 2>"$w/$mode.cargo"
 sed -n 's/^test .*::g_\(Test[^ ]*\) .* ok$/\1/p' "$w/$mode.units" | LC_ALL=C sort | cmp - "$w/selected"
 grep -q '^test result: ok\. 12 passed; 0 failed; 0 ignored;' "$w/$mode.units"
done

# Go diagnostics from a mutant can interleave with libtest's per-test
# progress line. Independently require Cargo's failure exit at the caller,
# then compare libtest's final failure-name list and exact failure count.
assert_native_mutant_failures() {
 local log=$1 actual
 shift
 actual=$(awk -v expected="$#" '
   /^failures:$/ { listing=1; names=""; count=0; next }
   listing && /^    [^[:space:]]+$/ {
     names=names substr($0,5) "\n"; count++; next
   }
   /^test result: / {
     summaries++
     if (listing && count==expected &&
         $0 ~ ("^test result: FAILED\\. 0 passed; " expected " failed; 0 ignored;")) {
       printf "%s", names; valid++
     }
     listing=0
   }
   END { if (summaries!=1 || valid!=1) exit 1 }
 ' "$log")
 printf '%s\n' "$actual" | LC_ALL=C sort | cmp - <(printf '%s\n' "$@" | LC_ALL=C sort)
}

# The new original encoder/decoder test must detect broken stream output.
# Corrupt the actual live write path, and check the exact emitted original.
cp -a -- "$w/twin" "$w/stream-mutated"
python3 -I - "$w/stream-mutated/src/go_io.rs" <<'PYSTREAM'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
needle = "dst.write(buf.view(Some(0), Some(hi), None))"
assert s.count(needle) == 1
p.write_text(s.replace(needle, "dst.write(Slice::make(hi, None))", 1))
PYSTREAM
name=$(sed -n 's/^test \(.*::g_TestEncoderDecoder\) .* ok$/\1/p' "$w/debug.units")
[[ -n $name ]]
rc=0
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/stream-mutated/Cargo.toml" -- "$name" --exact >"$w/stream-mutant" 2>&1 || rc=$?
[[ $rc == 101 ]]
assert_native_mutant_failures "$w/stream-mutant" "$name"

# The original decode unit must check the inherited table plus the appended
# uppercase row. Corrupt just that row in an isolated generated crate.
cp -a "$w/twin" "$w/extended-mutant"
python3 -I - "$w/extended-mutant/src/ported/encoding/hex/hex_test.rs" <<'MUTANT'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
lines=s.splitlines(keepends=True)
loc=[i for i,l in enumerate(lines) if "_g_rows.push" in l and "[(248u8)," in l]
assert len(loc)==1
i=loc[0]
lines[i]=lines[i].replace("[(248u8),","[(249u8),",1)
p.write_text(''.join(lines))
MUTANT
test_name=$(sed -n 's/^test \(.*::g_TestDecode\) .* ok$/\1/p' "$w/debug.units")
[[ -n $test_name ]]
rc=0
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/extended-mutant/Cargo.toml" -- "$test_name" --exact >"$w/extended-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
assert_native_mutant_failures "$w/extended-mutant.log" "$test_name"

# Show the native test actually rejects a broken byte fixture.
python3 -I - "$w/crate/src/ported/encoding/hex/hex_test.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text(); marker='::literal(vec![(103u8)])'
assert s.count(marker)==1
p.write_text(s.replace(marker,'::literal(vec![(102u8)])',1))
PY
# --exact needs the full generated name; use the same root actually run above.
test_name=$(sed -n 's/^test \(.*::g_TestDecodeString\) .* ok$/\1/p' "$w/debug.units")
[[ -n $test_name ]]
rc=0
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/crate/Cargo.toml" -- "$test_name" --exact >"$w/mutant" 2>&1 || rc=$?
[[ $rc == 101 ]]
assert_native_mutant_failures "$w/mutant" "$test_name"

# Independently mutate the production encoder. Check all three named
# original roots that exercise this encoder, not a Cargo substring filter.
python3 -I - "$w/crate/src/ported/encoding/hex/hex.rs" <<'PYMUT'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text(); start=s.index('pub fn g_Encode(')
end=s.index('pub fn g_AppendEncode(',start)
body=s[start:end]; marker='[48,49,50,51,52,53,54,55,56,57,97,98,99,100,101,102,]'
assert body.count(marker)==2
p.write_text(s[:start]+body.replace(marker, marker.replace('[48,','[71,'),1)+s[end:])
PYMUT
for root in TestEncode TestEncodeToString TestEncoderDecoder; do
 name=$(awk -v suffix="::g_$root" '$1=="test" && $2 ~ (suffix "$") && $NF=="ok" {print $2}' "$w/debug.units")
 [[ -n $name && $name != *$'\n'* ]]
 rc=0
 log="$w/encoder-mutant-$root"
 PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/crate/Cargo.toml" -- "$name" --exact >"$log" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 assert_native_mutant_failures "$log" "$name"
done

# The original Dump test must exercise the actual production output.
cp -a -- "$w/twin" "$w/dump-mutated"
python3 -I - "$w/dump-mutated/src/ported/encoding/hex/hex.rs" <<'PYDUMP'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('pub fn g_Dump(')
i=s.index(' -> crate::go_string::Str {',a)+len(' -> crate::go_string::Str {')
p.write_text(s[:i]+'\nreturn crate::go_string::Str::new(b"wrong dump");\n'+s[i:])
PYDUMP
name=$(sed -n 's/^test \(.*::g_TestDump\) .* ok$/\1/p' "$w/debug.units")
[[ -n "$name" ]]
rc=0
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/dump-mutated/Cargo.toml" -- "$name" --exact >"$w/dump-mutant" 2>&1 || rc=$?
[[ $rc == 101 ]]
assert_native_mutant_failures "$w/dump-mutant" "$name"

# The original multi-stride test must observe the trailing bytes flushed by Close.
cp -R "$w/twin" "$w/dumper-mutated"
python3 - "$w/dumper-mutated/src/ported/encoding/hex/hex_test.rs" <<'PYDUMPER'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
start=s.index('fn g_TestDumper()')
stop=s.index('fn g_TestDumper_doubleclose()',start)
block=s[start:stop]
needle='((g_dumper).clone()).close();'
assert block.count(needle)==1
p.write_text(s[:start]+block.replace(needle,'// deliberately omit trailing flush',1)+s[stop:])
PYDUMPER
name=$(sed -n 's/^test \(.*::g_TestDumper\) .* ok$/\1/p' "$w/debug.units")
[[ -n $name ]]
rc=0
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/dumper-mutated/Cargo.toml" -- "$name" --exact >"$w/dumper-mutant" 2>&1 || rc=$?
[[ $rc == 101 ]]
assert_native_mutant_failures "$w/dumper-mutant" "$name"

# Typed fixture literal, exact error identity, lexical shadow, and unsafe-use controls.
mkdir -p "$w/fixtures"
printf 'module fixture.example/hexunits\n\ngo 1.26.3\n' >"$w/fixtures/go.mod"
for name in writes escape fake cap nonconstant diagnostic; do
 mkdir -p "$w/fixtures/$name"
 printf 'package %s\n' "$name" >"$w/fixtures/$name/p.go"
done
for name in writes escape fake cap nonconstant forwardedwrite returned captured recursive slots; do
 mkdir -p "$w/fixtures/$name"
 decl="var rows = []row{{[]byte{9}}}"
 helpers=""
 case $name in
  writes) body='r.data[0] = 2' ;;
  escape) body='b := r.data; clear(b)' ;;
  fake) helpers='func equal(a, b []byte) bool { a[0] = 7; return true }'; body='_ = equal(r.data, []byte{9})' ;;
  cap) body='b := r.data[:cap(r.data)]; b[0] = 2' ;;
  nonconstant) helpers='func allocate() []byte { return []byte{9} }'; decl='var rows = []row{{allocate()}}'; body='_ = len(r.data)' ;;
  forwardedwrite) helpers='func store(x []byte){x[0]=7}; func f(x []byte){store(x)}'; body='f(r.data)' ;;
  returned) helpers='func escape(x []byte) []byte{return x}'; body='b:=escape(r.data); b[0]=7' ;;
  captured) helpers='func closed(x []byte)int{f:=func()int{return len(x)};return f()}'; body='_ = closed(r.data)' ;;
  recursive) helpers='func rec(x []byte,n int)int{if n==0{return len(x)};return rec(x,n-1)}'; body='_ = rec(r.data,1)' ;;
  slots) helpers='func f(read,write []byte){if len(read)>0{write[0]=4}}'; body='f(r.data,r.data)' ;;
 esac
 cat >"$w/fixtures/$name/table_test.go" <<GO
package $name
import "testing"
type row struct { data []byte }
$helpers
$decl
func TestRow(t *testing.T) {
 for _, r := range rows { $body }
}
GO
 (cd "$w/fixtures"; GOROOT="$gr" go test -p 1 "./$name") >/dev/null
 rc=0
 GOROOT="$gr" "$c" translate --source "$w/fixtures" --package "./$name" --postprocess none --out "$w/refuse-$name" >"$w/$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/refuse-$name && ! -L $w/refuse-$name ]]
 if ! grep -Eq 'nested byte (test row permits|table requires)' "$w/$name.log"; then
  cat "$w/$name.log" >&2; exit 1
 fi
done
# Unrelated argument slots may be writable, but each fixture-backed slot
# must be proved all the way into the selected qualified Go dependency.
mkdir -p "$w/fixtures"/{readonly,readonlylib}
printf 'package readonly\n' >"$w/fixtures/readonly/doc.go"
cat >"$w/fixtures/readonlylib/fold.go" <<'GO'
package readonlylib
func Fold(dst, b []byte) (n int) {
 for _, part := range (b) { n += int(part) }
 if len(b) != 0 { dst[0] = byte(n) }
 return n + cap((b))
}
GO
cat >"$w/fixtures/readonly/readonly_test.go" <<'GO'
package readonly
import ("testing"; lib "fixture.example/hexunits/readonlylib")
type row struct { data []byte; want int }
var rows=[]row{{[]byte{0xff,1},258},{nil,0},{[]byte{},0}}
func forward(dst, b []byte)int{return lib.Fold(dst,(b))}
func TestForwarded(t *testing.T){
 for i,r:=range rows{
  dst:=[]byte{77}
  if got:=forward(dst,(r.data));got!=r.want{t.Fatal("forwarded bytes changed")}
  if i==0 {if dst[0]!=0{t.Fatal("distinct destination was not updated")}} else if dst[0]!=77{t.Fatal("nil/empty input changed destination")}
 }
}
GO
(cd "$w/fixtures"; GOROOT="$gr" go test -p 1 -count=1 -v ./readonly) >"$w/readonly.go"
grep -Fq -- '--- PASS: TestForwarded' "$w/readonly.go"
GOROOT="$gr" "$c" translate --source "$w/fixtures" --package ./readonly --tests unit-examples --postprocess none --out "$w/readonly"
for mode in debug release; do
  flags=(); if [[ $mode == release ]]; then flags=(--release); fi
  PATH="$w/tools" cargo test --lib --offline --locked "${flags[@]}" --manifest-path "$w/readonly/Cargo.toml" >"$w/readonly-$mode" 2>&1
  grep -Fq '1 passed; 0 failed; 0 ignored;' "$w/readonly-$mode"
done
cat >"$w/fixtures/diagnostic/table_test.go" <<'GO'
package diagnostic
import ("bytes"; "errors"; "testing")
type row struct { data []byte; text string }
var rows = []row{{[]byte{0, 0xff}, "ok"}, {nil, "nil"}, {[]byte{}, "empty"}}
var first = errors.New("same")
var second = errors.New("same")
var checks = []struct { err error }{{first}}
func TestFixture(t *testing.T) {
 for i, r := range rows {
  if i == 0 && (!bytes.Equal(r.data, []byte{0, 0xff}) || len(r.data) != 2 || cap(r.data) != 2 || r.data[1] != 0xff) { t.Fatal("fixture data lost") }
  if i != 0 && len(r.data) != 0 { t.Fatal("expected empty bytes") }
 }
 rows := 99
 if rows != 99 { t.Fatal("lexical shadow failed") }
 expected := first
 for _, r := range checks {
  first := r.err
  if first != expected || first == second { t.Fatal("lost error identity") }
  first = second
  if first == expected || r.err != expected { t.Fatal("local rebinding changed the fixture") }
 }
}
func TestQuote(t *testing.T) {
 for _, r := range rows { t.Errorf("RG-DUMP %#v %#v", r.text, r.data) }
 for _, s := range []string{"n\n", "é", "\xff", "\ufeff"} { t.Errorf("RG-QUOTE %#v", s) }
}
GO
(cd "$w/fixtures"; GOROOT="$gr" go test -p 1 -run '^TestFixture$' ./diagnostic) >/dev/null
rc=0
(cd "$w/fixtures"; GOROOT="$gr" go test -p 1 -run '^TestQuote$' ./diagnostic) >"$w/quote.go" 2>&1 || rc=$?
[[ $rc == 1 ]]
GOROOT="$gr" "$c" translate --source "$w/fixtures" --package ./diagnostic --postprocess none --out "$w/probe"
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/probe/Cargo.toml" -- g_TestFixture >"$w/probe-ok" 2>&1
grep -q '^test result: ok\. 1 passed; 0 failed; 0 ignored;' "$w/probe-ok"
rc=0
PATH="$w/tools" cargo test --quiet --lib --offline --locked --manifest-path "$w/probe/Cargo.toml" -- g_TestQuote --nocapture >"$w/quote.rust" 2>&1 || rc=$?
[[ $rc == 101 ]]
sed -n 's/^.*\(RG-\(DUMP\|QUOTE\) .*\)$/\1/p' "$w/quote.go" >"$w/quote.rows"
[[ $(wc -l <"$w/quote.rows") == 7 ]]
grep '^RG-\(DUMP\|QUOTE\) ' "$w/quote.rust" | cmp - "$w/quote.rows"
# Activate each new fixture mechanism in isolation. Go calls Mark before
# the division trap. Ordinary eager Rust would otherwise change that trace.
mkdir -p "$w/fixtures"/{orderbyte,ordererror,observer}
for name in orderbyte ordererror; do
 cat >"$w/fixtures/$name/p.go" <<GO
package $name
func Mark(b []byte) int { b[0] = 7; return 1 }
func Run(b []byte, d int) int { return 10/d + Mark(b) }
GO
done
cat >"$w/fixtures/orderbyte/p_test.go" <<'GO'
package orderbyte
import "testing"
type row struct { data []byte }
var rows = []row{{[]byte{9}}}
func TestFixture(t *testing.T) {
 for _, r := range rows { if len(r.data) != 1 { t.Fatal("wrong bytes") } }
}
GO
cat >"$w/fixtures/ordererror/p_test.go" <<'GO'
package ordererror
import ("testing"; "errors")
var first = errors.New("x")
var rows = []struct { err error }{{first}}
func TestFixture(t *testing.T) {
 for _, r := range rows { v := r.err; if v != first { t.Fatal("wrong error") } }
}
GO
cat >"$w/fixtures/observer/observer_test.go" <<'GO'
package observer
import (
 "testing"
 "fixture.example/hexunits/orderbyte"
 "fixture.example/hexunits/ordererror"
)
func check(t *testing.T, run func([]byte,int) int) {
 b := []byte{0}
 defer func(){
  if recover() == nil || b[0] != 7 { t.Fatal("expected mutation before division trap", b) }
 }()
 run(b,0)
}
func TestObserver(t *testing.T) { check(t, orderbyte.Run); check(t, ordererror.Run) }
GO
(cd "$w/fixtures"; GOROOT="$gr" go test -p 1 ./orderbyte ./ordererror ./observer) >/dev/null
for name in orderbyte ordererror; do
 rc=0
 GOROOT="$gr" "$c" translate --source "$w/fixtures" --package "./$name" --postprocess none --out "$w/refuse-$name" >"$w/$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/refuse-$name && ! -L $w/refuse-$name ]]
 if ! grep -Fq 'binary operands mix calls with potentially trapping operands' "$w/$name.log"; then
  cat "$w/$name.log" >&2; exit 1
 fi
done
if [[ -n ${HEX_UNITS_ARCHIVE:-} ]]; then
 mkdir -- "$HEX_UNITS_ARCHIVE"
 cp -a "$w/twin/." "$HEX_UNITS_ARCHIVE/"
fi
if [[ -n ${HEX_UNITS_RECEIPTS:-} ]]; then
 mkdir -- "$HEX_UNITS_RECEIPTS"
 cp -- "$w/"{go.units,debug.units,release.units,selected,stream-mutant,extended-mutant.log,mutant,encoder-mutant-TestEncode,encoder-mutant-TestEncodeToString,encoder-mutant-TestEncoderDecoder,dump-mutant,dumper-mutant,quote.rows} "$HEX_UNITS_RECEIPTS/"
fi
echo 'PASS: all 12 stock Hex units in Go, 12 original units in Go-free Rust debug/release, uppercase row, encoder, dump, fixture, flush and streaming mutants rejected, 10 atomic fixture and 2 trap/effect refusals, 7 exact byte/string diagnostic lines'
