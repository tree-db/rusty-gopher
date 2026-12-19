#!/usr/bin/env bash
set -euo pipefail
(( $# <= 1 )) || exit 2
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/rg"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
sys=$(rustc --print sysroot)/bin
mkdir -p "$w/tools" "$w/home"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
profile=go1.26.3-linux-amd64-v1-heap
new() {
 mkdir -p "$w/$1"
 printf 'module example.org/live-buffer-test\ngo 1.26.0\n' > "$w/$1/go.mod"
 printf 'package specimen\n' > "$w/$1/buffer.go"
}
new positive
cat >"$w/positive/buffer_test.go" <<'GO'
package specimen
import (
 bx "bytes"
 "io"
 "testing"
)
var fixed = []byte("\xff\x00initial")
func write(w io.Writer, b []byte) { if _, err := w.Write(b); err != nil { panic("write failed") } }
func TestLive(t *testing.T) {
 for i := 0; i < 3; i++ {
  var out bx.Buffer
  want := []byte("\xff\x00initial")
  write(&out, want[:2])
  if bx.Equal((out.Bytes()), fixed) {
   t.Fatal("first chunk should not yet equal full output")
  }
  write(&out, want[2:])
  if !bx.Equal(fixed, out.Bytes()) {
   t.Fatal("append through alias was not observed")
  }
  if i == 2 && !bx.Equal(out.Bytes(), want) {
   t.Fatal("local comparison failed")
  }
 }
}
func TestRaw(t *testing.T) {
 var out bx.Buffer
 write(&out, []byte("\xff\x00"))
 field := "done"
 t.Errorf("buffer-live %d:%s:%s:%%", 3, out.Bytes(), field)
}
type message struct{ tag string }
func TestList(t *testing.T) {
 var out bx.Buffer
 write(&out, []byte("\xff\x00"))
 label := message{tag: "marked"}
 want := []byte("\x03\x04")
 write(&out, want)
 t.Errorf("buffer-list %q+%d -> %v; want %v", label.tag, 3, out.Bytes(), want)
}
GO
(cd "$w/positive"; go test -p 1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestLive$' -count=1 .)
rc=0
(cd "$w/positive"; go test -p 1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestRaw$' -count=1 .) >"$w/go.raw" 2>&1 || rc=$?
[[ $rc == 1 ]]
rc=0
(cd "$w/positive"; go test -p 1 -gcflags=all=-d=variablemakethreshold=0 -run '^TestList$' -count=1 .) >"$w/go.list" 2>&1 || rc=$?
[[ $rc == 1 ]]
"$c" translate --source "$w/positive" --package . --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/rust"
python3 - "$w/rust/go2rust-stdlib-adapters.json" <<'PY'
from pathlib import Path
import sys
assert 'bytes.Buffer.Bytes (aliased byte view, pinned growth)' in Path(sys.argv[1]).read_text()
PY
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --manifest-path "$w/rust/Cargo.toml" --locked --offline --lib "$@"
}
for mode in debug release; do
 args=()
 if [[ $mode == release ]]; then args+=(--release); fi
 native "${args[@]}" -- g_TestLive >"$w/$mode.live" 2>&1
 grep -Fq 'test result: ok. 1 passed; 0 failed;' "$w/$mode.live"
 rc=0; native "${args[@]}" -- g_TestRaw --nocapture >"$w/$mode.raw" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 grep -q 'test result: FAILED. 0 passed; 1 failed;' "$w/$mode.raw"
 rc=0; native "${args[@]}" -- g_TestList --nocapture >"$w/$mode.list" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 grep -q 'test result: FAILED. 0 passed; 1 failed;' "$w/$mode.list"
done
python3 - "$w" <<'PY'
from pathlib import Path
import re, sys
p=Path(sys.argv[1])
for k in ('go','debug','release'):
 vals=re.findall(b'buffer-live [^\n]*', (p/(k+'.raw')).read_bytes())
 assert vals==[b'buffer-live 3:\xff\x00:done:%'], (k,vals)
 vals=re.findall(b'buffer-list [^\n]*', (p/(k+'.list')).read_bytes())
 assert vals==[b'buffer-list "marked"+3 -> [255 0 3 4]; want [3 4]'], (k,vals)
PY

safe='var b bytes.Buffer; b.Write([]byte("x")); want:=[]byte("x"); if !bytes.Equal(want,b.Bytes()) { t.Fatal("bad view") }'
for n in alias reslice mutation cap effectful effectful-list indirect-field equalcall wrongformat capture testshadow order cold-paren default production; do
 new "$n"
 case "$n" in
  alias) body='v:=b.Bytes(); if len(v)!=1 { t.Fatal("length") }' ;;
  reslice) body='if len(b.Bytes()[:0])!=0 { t.Fatal("length") }' ;;
  mutation) body='b.Bytes()[0]=7' ;;
  cap) body='if cap(b.Bytes())<1 { t.Fatal("capacity") }' ;;
  effectful) body='t.Errorf("%s %s",b.Bytes(),Forward(want))' ;;
  effectful-list) body='t.Errorf("%v %v",b.Bytes(),Forward(want))' ;;
  indirect-field) body='type note struct { value string }; v:=&note{value:"x"}; t.Errorf("%q %v",v.value,b.Bytes())' ;;
  equalcall) body='_ = bytes.Equal(b.Bytes(), Forward(want))' ;;
  wrongformat) body='t.Errorf("%q",b.Bytes())' ;;
  capture) body='func(){if !bytes.Equal(want,b.Bytes()) { t.Fatal("capture") }}()' ;;
  testshadow) body='{ t:=new(testing.T); t.Errorf("%s", b.Bytes()) }' ;;
  order) body='' ;;
  cold-paren) body='' ;;
  default) body='' ;;
  production) body='' ;;
 esac
 flags=(--append-profile "$profile")
 if [[ $n == default ]]; then flags=(); fi
 if [[ $n == production ]]; then
  cat >"$w/$n/buffer.go" <<'GO'
package specimen
import "bytes"
func Export() bool {
 var b bytes.Buffer
 b.Write([]byte("x"))
 want:=[]byte("x")
 return bytes.Equal(want,b.Bytes())
}
GO
 fi
 if [[ $n == order ]]; then
  cat >"$w/$n/buffer.go" <<'GO'
package specimen
func Mark(v []int) int { v[0]=9; return 2 }
func Run(d int,v []int) int { return 10/d+Mark(v) }
GO
 fi
 if [[ $n == cold-paren ]]; then
  cat >"$w/$n/buffer.go" <<'GO'
package specimen
func Length(s string) int { return (len)([]byte(s)) }
GO
 fi
 # The capture control's own live case is deliberately obtained through the
 # same lexical local, and no newly admitted consumer appears in its closure.
 cat >"$w/$n/buffer_test.go" <<GO
package specimen
import("bytes";"testing")
func Forward(s []byte) []byte { s[0]='y'; return s }
func TestScope(t *testing.T) { $safe; $body }
GO
 (cd "$w/$n"; go test -p 1 -run '^$' . >/dev/null)
 rc=0; "$c" translate --source "$w/$n" --package . --tests unit-examples "${flags[@]}" --postprocess none --out "$w/no-$n" >"$w/$n.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/no-$n" && ! -L "$w/no-$n" ]]
 case "$n" in
  order) grep -Fq 'mix calls with a possible trap' "$w/$n.log" ;;
  cold-paren) grep -Fq 'parenthesized builtin is not lowered' "$w/$n.log" ;;
  capture) grep -Eq 'bytes.Buffer.Bytes requires|captur|expression .*FuncLit' "$w/$n.log" || { cat "$w/$n.log"; exit 1; } ;;
  testshadow) grep -Eq 'bytes.Buffer.Bytes requires|owned bytes.Buffer.Bytes must be|testing.T' "$w/$n.log" || { cat "$w/$n.log"; exit 1; } ;;
  *) grep -Eq 'bytes.Buffer.Bytes requires|owned bytes.Buffer.Bytes must be' "$w/$n.log" || { cat "$w/$n.log"; exit 1; } ;;
 esac
done
if [[ -n ${BUFFER_CONTENTS_ARCHIVE:-} ]]; then
 mkdir -- "$BUFFER_CONTENTS_ARCHIVE"
 mkdir -- "$BUFFER_CONTENTS_ARCHIVE/generated"
 for item in "$w"/rust/*; do
  [[ ${item##*/} == target ]] || cp -a -- "$item" "$BUFFER_CONTENTS_ARCHIVE/generated/"
 done
 cp -- "$w/"{go.raw,go.list,debug.raw,debug.list,release.raw,release.list,debug.live,release.live} "$w/"*.log "$BUFFER_CONTENTS_ARCHIVE/"
fi
echo 'PASS: exact live writer state and raw/numeric Go/Rust diagnostics; 15 atomic out-of-scope refusals'
