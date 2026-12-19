#!/usr/bin/env bash
# Scope/semantics checks for private dynamic byte conversions in ordinary Go tests.
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
sys="$(rustc --print sysroot)/bin"
mkdir "$w"/{go,home,tools}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$("$sys/rustc" --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]];then (cd "$d";go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi
c=$(realpath -- "$c")
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
if PATH="$w/tools" command -v go >/dev/null;then exit 1;fi
run(){
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
profile=go1.26.3-linux-amd64-v1-heap
flag=-gcflags=all=-d=variablemakethreshold=0
translate() { "$c" translate --source "$w/go" --package . --tests unit-examples --postprocess none --append-profile "$profile" --out "$1"; }
printf 'module example.org/contents-only-tests\ngo 1.26\n' >"$w/go/go.mod"
cat >"$w/go/p.go" <<'GO'
package controls

func value(s string) string { return s }
GO
cat >"$w/go/p_test.go" <<'GO'
package controls

import (
	alias "bytes"
	"testing"
)

var expected = []byte("x\x00\xff")

func TestContents(t *testing.T) {
	b := []byte(value("x\x00\xff"))
	if !alias.Equal((b), expected) || !alias.Equal(expected, b) || len(b) != 3 {
		t.Fatalf("wrong ordinary contents: %s", b)
	}
}

func TestDiagnostic(t *testing.T) {
	b := []byte(value("x\x00\xff"))
	t.Errorf("CONTENTS %s|%s%%", b, expected)
}
GO
(cd "$w/go";go test -p 1 -count=1 "$flag" -run '^TestContents$' .)
rc=0
(cd "$w/go";go test -p 1 -count=1 "$flag" -run '^TestDiagnostic$' .) >"$w/go.log" 2>&1 || rc=$?
[[ "$rc" == 1 ]]
translate "$w/positive"
for mode in debug release;do
 opt=();if [[ "$mode" == release ]];then opt=(--release);fi
 run test --manifest-path "$w/positive/Cargo.toml" --lib --locked --offline "${opt[@]}" -- g_TestContents >"$w/correct-$mode.log"
 grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 1 filtered out' "$w/correct-$mode.log"
 rc=0
 run test --manifest-path "$w/positive/Cargo.toml" --lib --locked --offline "${opt[@]}" -- g_TestDiagnostic >"$w/diagnostic-$mode.log" 2>&1 || rc=$?
 [[ "$rc" == 101 ]]
done
python3 -I - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
expected=[b'CONTENTS x\x00\xff|x\x00\xff%']
for name in ('go.log','diagnostic-debug.log','diagnostic-release.log'):
    rows=[b'CONTENTS '+s.split(b'CONTENTS ',1)[1] for s in (w/name).read_bytes().splitlines() if b'CONTENTS ' in s]
    assert rows==expected,(name,rows)
PY
rm -f -- "$w/go/p_test.go"
cat >"$w/anchor" <<'GO'
package controls

import (
	"bytes"
	"testing"
)

func TestAnchor(t *testing.T) {
	b := []byte(value("ok"))
	if !bytes.Equal(b, []byte("ok")) { panic("wrong bytes") }
}
GO
reject(){
 local id="$1" message="$2" status=0
 (cd "$w/go";go test -p 1 -count=1 "$flag" -run '^TestAnchor$' .) >"$w/go-$id.log"
 translate "$w/refuse-$id" >"$w/refuse-$id.log" 2>&1 || status=$?
 if [[ $status != 2 || -e "$w/refuse-$id" || -L "$w/refuse-$id" ]] || ! grep -Fq -- "$message" "$w/refuse-$id.log";then
   printf 'Wrong refusal %s (%s)\n' "$id" "$status" >&2
   cat "$w/refuse-$id.log" >&2
   return 1
 fi
}
for id in cap spare alias mutate capture;do
 cp -- "$w/anchor" "$w/go/p_test.go"
 case "$id" in
  cap) check='_ = cap(b)';;
  spare) check='_ = b[:4]';;
  alias) check='a := b; _ = len(a)';;
  mutate) check='b[0] = 99';;
  capture) check='t.Run("child", func(child *testing.T) { if len(b) < 1 { panic("empty") } })';;
 esac
 cat >>"$w/go/p_test.go" <<GO
func TestUnsupported(t *testing.T) {
	b := []byte(value("abc"))
	if !bytes.Equal(b, []byte("abc")) { panic("wrong bytes") }
	$check
}
GO
 reject "$id" 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using private contents-only test byte conversions'
done
cp -- "$w/anchor" "$w/go/p_test.go"
cp -- "$w/go/p.go" "$w/plain"
for op in len cap;do
 cp -- "$w/plain" "$w/go/p.go"
 printf 'func Grouped(s string) int {return (%s)([]byte(s))}\n' "$op" >>"$w/go/p.go"
 reject "grouped-$op" 'parenthesized builtin is not lowered with private contents-only test byte conversions'
done
cp -- "$w/plain" "$w/go/p.go"
cat >>"$w/go/p.go" <<'GO'
func Mark(b []byte) int { b[0] = 9; return 1 }
func Ambiguous(d int, b []byte) int { return 10/d + Mark(b) }
GO
reject order 'private contents-only test byte conversion graph mixes calls with potentially trapping operands'
# A separate literal-only comparison has no fresh conversion operand,
# so does not invite the new frozen-fixture receipt.
cp -- "$w/plain" "$w/go/p.go"
cat >"$w/go/p_test.go" <<'GO'
package controls
import ("bytes"; "testing")
var frozen = []byte("ok")
func TestAnchor(t *testing.T) {
    if !bytes.Equal(frozen, []byte("ok")) { panic("wrong bytes") }
}
GO
reject fixture-only 'projected test fixture bytes must be read-only and cannot escape'
printf '%s\n' 'PASS: exact raw Go/Rust diagnostic and frozen byte reads, nine atomic contents-only graph refusals'
