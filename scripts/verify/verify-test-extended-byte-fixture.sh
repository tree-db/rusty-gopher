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
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'unexpected Go on native PATH' >&2; exit 1; fi
printf 'module example.invalid/fixtureappend\n\ngo 1.26.3\n' >"$w/go/go.mod"
printf 'package fixture\n' >"$w/go/doc.go"
cat >"$w/go/rows_test.go" <<'GO'
package fixture
import "testing"
type row struct { name string; raw []byte }
var base = []row{{"nil",nil},{"empty",[]byte{}},{"bytes",[]byte{0,255,128}}}
func TestRows(t *testing.T) {
    first := append(base, row{"utf",[]byte{0xe6,0x97,0xa5}}, row{"err",[]byte{0xff,0x60}})
    second := append(base, row{"other",[]byte{3,0}})
    for i,r := range first { t.Logf("FIXTURE-ROW first %d %s %d %q", i, r.name, len(r.raw), string(r.raw)) }
    for i,r := range second { t.Logf("FIXTURE-ROW second %d %s %d %q", i, r.name, len(r.raw), string(r.raw)) }
    for i,r := range base { t.Logf("FIXTURE-ROW base %d %s %d", i, r.name, len(r.raw)) }
    for i,r := range first { t.Logf("FIXTURE-ROW rerange %d %q", i, string(r.raw)) }
}
GO
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v .) >"$w/go.all"
rows() { sed -n 's/^.*\(FIXTURE-ROW .*\)$/\1/p' "$1"; }
rows "$w/go.all" >"$w/go.rows"
test "$(wc -l <"$w/go.rows")" = 17
grep -Fxq 'FIXTURE-ROW first 3 utf 3 "日"' "$w/go.rows"
grep -Fxq 'FIXTURE-ROW first 4 err 2 "\xff`"' "$w/go.rows"
grep -Fxq 'FIXTURE-ROW second 3 other 2 "\x03\x00"' "$w/go.rows"
"$c" translate --source "$w/go" --package . --tests unit-examples --postprocess none --out "$w/rust"
for mode in debug release; do
 flags=(); if [[ $mode == release ]]; then flags=(--release); fi
 PATH="$w/tools" HOME="$w/home" cargo test --quiet --locked --offline --lib "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" -- g_TestRows --nocapture >"$w/$mode.all" 2>&1
 rows "$w/$mode.all" >"$w/$mode.rows"
 cmp "$w/go.rows" "$w/$mode.rows"
done
negative="$w/negative"
mkdir "$negative"
cp "$w/go/go.mod" "$negative/go.mod"
for key in dynamic alias cap captured mutate shadow snapshot order hidden wrapped; do
 mkdir "$negative/$key"
 printf 'package %s\n' "$key" >"$negative/$key/doc.go"
 cat >"$negative/$key/p_test.go" <<GO
package $key
import "testing"
type row struct {name string; raw []byte}
var base = []row{{"old", []byte{7}}}
GO
 if [[ $key == shadow ]]; then
   printf 'func append(v []row, added ...row) []row { return v }\n' >>"$negative/$key/p_test.go"
 fi
 if [[ $key == dynamic ]]; then
   printf 'func data() []byte {return []byte{8}}\n' >>"$negative/$key/p_test.go"
 fi
 {
  printf 'func TestUnit(t *testing.T) {\n'
  if [[ $key == dynamic ]]; then
    printf 'rows := append(base, row{"new",data()})\n'
  else
    printf 'rows := append(base, row{"new",[]byte{8}})\n'
  fi
  case "$key" in
    cap) printf '_ = cap(rows)\n';;
    alias) printf 'alias := rows; for _,r := range alias { t.Log(r.name) }; return\n';;
    captured) printf 'f:=func(){for _,r:=range rows {t.Log(r.name)}}; f(); return\n';;
  esac
  case "$key" in
    alias|captured) printf '}\n';;
    mutate) printf 'for _,r:=range rows { r.raw[0] = 99 }\n}\n';;
    snapshot) printf 'string := func(b []byte) string {b[0]=99; return "x"}; for _,r:=range rows {t.Log(string(r.raw))}\n}\n';;
    *) printf 'for _,r:=range rows { t.Logf("%%q",string(r.raw)) }\n}\n';;
  esac
 } >>"$negative/$key/p_test.go"
done
cat >>"$negative/order/doc.go" <<'GO'
func mark(b []byte) int { b[0] = 9; return 4 }
func Observe(d int, b []byte) int { return 10/d+mark(b) }
GO
cat >>"$negative/hidden/doc.go" <<'GO'
//go:noinline
func Spare(s string) byte { b := []byte(s); b[0] = 7; return b[:4][3]+b[0] }
GO
cat >>"$negative/wrapped/doc.go" <<'GO'
func Wrapped(s []byte) int { return (len)(s) }
GO
(cd "$negative"; go test -p 1 -buildvcs=false -run '^$' ./...) >"$w/negative-go"
for key in dynamic alias cap captured mutate shadow snapshot order hidden wrapped; do
  rc=0; out="$w/refused-$key"
  "$c" translate --source "$negative" --package "./$key" --tests unit-examples --postprocess none --out "$out" >"$w/$key.log" 2>&1 || rc=$?
  if [[ $rc != 2 || -e $out || -L $out ]]; then cat "$w/$key.log" >&2; exit 1; fi
  case "$key" in
    dynamic|alias|cap|captured|shadow) want='table may only be ranged with fresh local variables or safely extended';;
    mutate|snapshot) want='nested byte test row permits only value reads';;
    order) want='calls with potentially trapping operands';;
    hidden) want='unmodeled slice capacity';;
    wrapped) want='parenthesized builtin is not lowered with extended byte test fixtures';;
  esac
  if ! grep -Fq "$want" "$w/$key.log"; then cat "$w/$key.log" >&2; exit 1; fi
done
printf 'extended byte test fixtures: 17 exact rows per native profile, dense copies and immutable snapshots, ten Go-valid atomic refusals\n'
