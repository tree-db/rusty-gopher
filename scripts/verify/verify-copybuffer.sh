#!/usr/bin/env bash
# Actual deterministic CLI, paired Go/Rust receipts, typed fail-closed controls.
set -euo pipefail
(( $# == 1 )) || { echo "usage: $0 /path/to/existing-candidate" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath -e "$1")
gr=$(go env GOROOT)
sys=$(rustc --print sysroot)/bin
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
fixture="$w/fixture"
cp -a -- "$d/oracle/copybuffer/fixture" "$fixture"
(cd "$fixture"; go build -buildvcs=false -p 1 -gcflags=all=-d=variablemakethreshold=0 -o "$w/go" ./oracle)
"$w/go" >"$w/go.rows"
[[ $(wc -l <"$w/go.rows") == 63 ]]
rc=0; "$w/go" empty >"$w/go-empty" 2>&1 || rc=$?
[[ $rc == 2 ]]
grep -Fq 'empty buffer in CopyBuffer' "$w/go-empty"
translate() {
 GOROOT="$gr" "$c" translate --source "$fixture" --package "./$1" --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
translate lane "$w/crate"
translate lane "$w/twin"
diff -rq "$w/crate" "$w/twin"
test -z "$(find "$w/crate" -name '*.go' -print -quit)"
mkdir "$w/crate/src/bin"
module=$(python3 -I - "$w/crate" <<'PYID'
from pathlib import Path
import hashlib,json,sys
p=Path(sys.argv[1])
rows=json.loads((p/'go2rust-manifest.json').read_text())['files']
assert len(rows)==1 and rows[0]['go']=='lane/lane.go'
mod='p_'+hashlib.sha256(rows[0]['package'].encode()).hexdigest()[:16]
assert f'pub mod {mod};' in (p/'src/lib.rs').read_text()
print(mod)
PYID
)
sed "s/PORT_MODULE/$module/" "$d/oracle/copybuffer/check.rs" >"$w/crate/src/bin/check.rs"
for mode in debug release; do
 args=(); [[ $mode != release ]] || args+=(--release)
 PATH="$w/tools" cargo build --offline --locked "${args[@]}" --manifest-path "$w/crate/Cargo.toml"
 "$w/crate/target/$mode/check" >"$w/$mode.rows"
 cmp "$w/go.rows" "$w/$mode.rows"
 rc=0; "$w/crate/target/$mode/check" empty >"$w/$mode-empty" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 grep -Fq 'empty buffer in CopyBuffer' "$w/$mode-empty"
done
# Each of these compiles in Go. Opaque interfaces and real optional
# methods must not reach the ordinary-loop adapter or leave output.
for name in opaque readerfast writerfast rebind projectionescape order capacity sentinel grouped; do
 mkdir "$fixture/$name"
 printf 'package %s\nimport ("io"; "strings")\n' "$name" >"$fixture/$name/controls.go"
 cat >>"$fixture/$name/controls.go" <<'GO'
type source struct{}
func (r *source) Read(p []byte)(int,error){return 0,io.EOF}
type sink struct{}
func (w *sink) Write(p []byte)(int,error){return len(p),nil}
func fresh() io.Reader { return &source{} }
func ping() io.Reader { return &source{} }
GO
 case "$name" in
 opaque) extra='func Run(r io.Reader) { io.CopyBuffer(&sink{}, r, nil) }'; want='requires endpoints proved free';;
 readerfast) extra='func Run() { io.CopyBuffer(&sink{}, strings.NewReader("x"), nil) }'; want='requires endpoints proved free';;
 writerfast) extra='func (w *sink) ReadFrom(r io.Reader)(int64,error){return 1,nil}; func Run(){io.CopyBuffer(&sink{}, &source{}, nil)}'; want='requires endpoints proved free';;
 rebind) extra='func Run(set bool) { r:=fresh(); if set {r=strings.NewReader("x")}; io.CopyBuffer(&sink{}, r, nil) }'; want='requires endpoints proved free';;
 projectionescape) extra='func Run() { r:=struct{io.Reader}{strings.NewReader("x")}; _=r.Reader; io.CopyBuffer(&sink{}, r, nil) }'; want='anonymous records support only plain scalar fields';;
 order) extra='func Run(p []byte, i int) { io.CopyBuffer(&sink{}, struct{io.Reader}{ping()}, p[:i]) }'; want='proved buffered io.CopyBuffer graph mixes calls with potentially trapping operands';;
 capacity) extra=$'func Run() { io.CopyBuffer(&sink{}, &source{}, nil) }\n//go:noinline\nfunc Spare(s string)byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }'; want='dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using proved buffered io.CopyBuffer';;
 sentinel) extra='func Run() error { return io.ErrShortWrite }'; want='io.ErrShortWrite requires a proved buffered io.CopyBuffer graph';;
 grouped) extra='func Run(s []byte) int { io.CopyBuffer(&sink{}, &source{}, nil); return (len)(s) }'; want='parenthesized builtin is not lowered with proved buffered io.CopyBuffer: len';;
 esac
 if [[ $name != readerfast && $name != rebind && $name != projectionescape ]]; then
  sed -i 's/import ("io"; "strings")/import "io"/' "$fixture/$name/controls.go"
 fi
 printf '%s\n' "$extra" >>"$fixture/$name/controls.go"
 (cd "$fixture"; go build -buildvcs=false -p 1 "./$name")
 if [[ $name == capacity ]]; then
  mkdir "$fixture/caporacle"
  cat >"$fixture/caporacle/main.go" <<'GOCAP'
package main
import "example.com/copybuffer-fixture/capacity"
func main(){ if capacity.Spare("x") != 7 { panic("spare-capacity oracle did not observe 7") } }
GOCAP
  (cd "$fixture"; go run -buildvcs=false -p 1 -gcflags=all=-d=variablemakethreshold=0 ./caporacle)
 fi
 rc=0; translate "$name" "$w/refused-$name" >"$w/deny-$name" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/refused-$name && ! -L $w/refused-$name ]]
 grep -Fq "\"path\":\"$name/controls.go\"" "$w/deny-$name"
 grep -Fq "$want" "$w/deny-$name"
done
if [[ -n ${COPYBUFFER_ARCHIVE:-} ]]; then
 mkdir -p "$COPYBUFFER_ARCHIVE"
 cp -a "$w/twin" "$COPYBUFFER_ARCHIVE/generated"
 cp "$w/go.rows" "$w/"{debug,release}.rows "$w/"{go,debug,release}-empty "$w"/deny-* "$COPYBUFFER_ARCHIVE/"
fi
echo 'PASS: 63 matched Go/Rust streamed receipts per profile, nil/default and empty panic, stored/inline masking of real optional fast paths, exact non-EOF identity and short/invalid-write/precedence, nine atomic refusals'
