#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local CARGO_BUILD_JOBS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
c=${1:-"$w/go2rust"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
mkdir -p "$w/go" "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo "unexpected Go executable on the native Rust PATH" >&2
 exit 1
fi
printf 'module example.invalid/sharpquote\n\ngo 1.26.3\n' >"$w/go/go.mod"
printf 'package fixture\n' >"$w/go/doc.go"
cp -- "$d/oracle/sharp-string-slices/tape_test.go.in" "$w/go/tape_test.go"
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v .) >"$w/go.all"
rows() { sed -n 's/^.*\(RGBA-AUDIT .*\)$/\1/p' "$1"; }
rows "$w/go.all" >"$w/go.rows"
test "$(wc -l <"$w/go.rows")" = 4357
grep -Fxq 'RGBA-AUDIT nil []' "$w/go.rows"
grep -Fxq 'RGBA-AUDIT empty []' "$w/go.rows"
grep -Fxq 'RGBA-AUDIT live ["\x00\ufeff" `live`] 7 ["\x00\ufeff" `live`]' "$w/go.rows"
"$c" translate --source "$w/go" --package . --tests unit-examples --postprocess none --out "$w/rust"
for mode in debug release; do
 flags=()
 if [[ $mode == release ]]; then flags=(--release); fi
 PATH="$w/tools" HOME="$w/home" cargo test --quiet --offline --locked --lib "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" -- g_TestTape --nocapture >"$w/$mode.all" 2>&1
 rows "$w/$mode.all" >"$w/$mode.rows"
 cmp -- "$w/go.rows" "$w/$mode.rows"
done
python3 -I - "$w/rust" <<'PY'
from pathlib import Path
import sys
p=next((Path(sys.argv[1])/'src/ported').rglob('tape_test.rs'))
s=p.read_text()
assert '_g_error_line.push(0x60)' in s
p.write_text(s.replace('_g_error_line.push(0x60)','_g_error_line.push(0x22)'))
PY
PATH="$w/tools" HOME="$w/home" cargo test --quiet --offline --locked --lib --manifest-path "$w/rust/Cargo.toml" -- g_TestTape --nocapture >"$w/mutant.all" 2>&1
rows "$w/mutant.all" >"$w/mutant.rows"
if cmp -s -- "$w/go.rows" "$w/mutant.rows"; then echo 'raw quote mutant unexpectedly matched' >&2; exit 1; fi
negative="$w/negative"
mkdir -p "$negative"/{named,array,order,cap,wrapped,production}
cp "$w/go/go.mod" "$negative/go.mod"
for n in named array order cap wrapped; do
  printf 'package %s\n' "$n" >"$negative/$n/doc.go"
  printf 'package %s\nimport "testing"\n' "$n" >"$negative/$n/tape_test.go"
done
cat >>"$negative/named/tape_test.go" <<'GO'
type Texts []string
func TestA(t *testing.T) { t.Logf("%#q", Texts{"x"}) }
GO
cat >>"$negative/array/tape_test.go" <<'GO'
func TestA(t *testing.T) { t.Errorf("%#q", [1]string{"x"}) }
GO
for n in order cap wrapped; do
  printf 'func TestA(t *testing.T) { t.Logf("%%#q", []string{"x"}) }\n' >>"$negative/$n/tape_test.go"
done
cat >>"$negative/order/doc.go" <<'GO'
func touch(b []byte) int { b[0] = 9; return 4 }
func Bad(b []byte, d int) int { return 10/d+touch(b) }
GO
cat >>"$negative/cap/doc.go" <<'GO'
//go:noinline
func Spare(s string) byte { b := []byte(s); b[0] = 7; return b[:4][3]+b[0] }
GO
cat >>"$negative/wrapped/doc.go" <<'GO'
func Wrapped(s []string) int { return (len)(s) }
GO
cat >"$negative/production/p.go" <<'GO'
package production
import "fmt"
func Render(s []string) string { return fmt.Sprintf("%#q", s) }
GO
(cd "$negative"; go test -p 1 -buildvcs=false -run '^$' ./...) >"$w/negative-go"
for n in named array order cap wrapped production; do
  out="$w/denied-$n"
  mode=unit-examples; [[ $n != production ]] || mode=omit
  rc=0
  "$c" translate --source "$negative" --package "./$n" --tests "$mode" --postprocess none --out "$out" >"$w/$n.log" 2>&1 || rc=$?
  if [[ $rc != 2 || -e $out || -L $out ]]; then cat "$w/$n.log" >&2; exit 1; fi
  case "$n" in
    named) want='Logf requires exact builtin scalars';;
    array) want='test %#q requires an exact builtin string or ordinary string slice';;
    order) want='mixes calls with potentially trapping operands';;
    cap) want='dynamic string-to-byte conversion may expose unmodeled slice capacity';;
    wrapped) want='parenthesized builtin is not lowered with sharp string-slice diagnostics';;
    production) want='unsupported format verb';;
  esac
  if ! grep -Fq "$want" "$w/$n.log"; then cat "$w/$n.log" >&2; exit 1; fi
done
printf 'sharp quotes: byte-exact 4,357 Go/Rust diagnostics per native profile, live view, wrong quoting mutant, six atomic scope controls\n'
