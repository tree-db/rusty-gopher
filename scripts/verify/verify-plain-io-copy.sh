#!/usr/bin/env bash
# Exact real io.Copy qualification; no selected upstream root is rewritten.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 COMPILER FRESH_OUTPUT" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
p="$d/oracle/plain-io-copy"
c=$(realpath -e "$1")
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
f="$w/fixture"; mkdir -p "$f"/{lane,oracle} "$w"/{home,tools}
printf 'module example.com/plain-io-copy\n\ngo 1.26.3\n' >"$f/go.mod"
cp "$p/lane.go.in" "$f/lane/lane.go"
cp "$p/oracle.go.in" "$f/oracle/main.go"
(cd "$f"; go run -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 ./oracle) >"$out/go.rows"
[[ $(wc -l <"$out/go.rows") == 32 ]]
grep -Fqx '0 0 6 0 3 32768 32768 2 3 32768 559' "$out/go.rows"
[[ $(tail -n 2 "$out/go.rows") == $'5 0 5\n3 0 1' ]]
translate() {
 "$c" translate --source "$f" --package "./$1" --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
translate lane "$w/rust"; translate lane "$w/twin"
diff -rq "$w/rust" "$w/twin"
[[ ! -e "$w/rust/go2rust-copybuffer-profile.json" ]]
cp -a "$w/twin" "$out/generated"; rm -r -- "$w/twin"
module=$(python3 -I -B - "$w/rust" "$(go env GOROOT)" <<'PY'
import hashlib, json, sys
from pathlib import Path
d, g = map(Path, sys.argv[1:])
m=json.loads((d/'go2rust-manifest.json').read_text())['files']
r=json.loads((d/'go2rust-copy-profile.json').read_text())
assert len(m)==1 and m[0]['go']=='lane/lane.go'
assert r=={'source':'io/io.go','sha256':hashlib.sha256((g/'src/io/io.go').read_bytes()).hexdigest(),'dispatch':'plain-default-buffer'}
assert not list(d.rglob('*.go'))
print('p_'+hashlib.sha256(m[0]['package'].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PORT_MODULE/$module/" "$p/check.rs.in" >"$w/rust/src/bin/check.rs"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd "$w/rust"; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@" )
}
for mode in debug release; do
 args=(); [[ $mode != release ]] || args+=(--release)
 native run --offline --locked --quiet "${args[@]}" --bin check >"$out/$mode.rows"
 cmp "$out/go.rows" "$out/$mode.rows"
done
python3 -I -B - "$w/rust/src/go_io.rs" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text(); old='buf = Slice::make(32 * 1024, None);'
assert s.count(old)==1
p.write_text(s.replace(old,'buf = Slice::make(16, None);',1))
PY
native run --offline --locked --quiet --release --bin check >"$out/short-scratch-mutant.rows"
grep -Fqx '0 0 6 0 3 16 16 2 3 16 559' "$out/short-scratch-mutant.rows"
for n in opaque sourcefast sinkfast limited rebound order grouped capacity; do
 mkdir "$f/$n"
 case "$n" in
 sourcefast|rebound) imports='import ("io"; "strings")';;
 order) imports='import ("fmt"; "io")';;
 *) imports='import "io"';;
 esac
 printf 'package %s\n%s\n' "$n" "$imports" >"$f/$n/control.go"
 cat >>"$f/$n/control.go" <<'GO'
type source struct{ v int }
func (r *source) Read(p []byte)(int,error){return 0,io.EOF}
type sink struct{ v int }
func (w *sink) Write(p []byte)(int,error){return len(p),nil}
func fresh() io.Reader { return &source{} }
GO
 want='io.Copy requires endpoints proved free of WriterTo and ReaderFrom'
 case "$n" in
 opaque) extra='func Run(r io.Reader) { io.Copy(&sink{}, r) }';;
 sourcefast) extra='func Run() { io.Copy(&sink{}, strings.NewReader("x")) }';;
 sinkfast) extra='func (w *sink) ReadFrom(r io.Reader)(int64,error){return 1,nil}; func Run(){io.Copy(&sink{}, &source{})}';;
 limited) extra='func Run() { io.Copy(&sink{}, &io.LimitedReader{R: &source{}, N: 8}) }';;
 rebound) extra='func Run(set bool) { r:=fresh(); if set {r=strings.NewReader("x")}; io.Copy(&sink{}, r) }';;
 order) extra='func mark() int {fmt.Println("reached"); return 1}; func Run(divisor int) {io.Copy(&sink{v:10/divisor}, &source{v:mark()})}'; want='proved buffered io.Copy graph mixes calls with potentially trapping operands';;
 grouped) extra='func Run(s string) int { io.Copy(&sink{}, &source{}); return (len)(s) }'; want='parenthesized builtin is not lowered with proved buffered io.Copy: len';;
 capacity) extra=$'func Run() { io.Copy(&sink{}, &source{}) }\n//go:noinline\nfunc Spare(s string)byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }'; want='dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using proved buffered io.Copy';;
 esac
 printf '%s\n' "$extra" >>"$f/$n/control.go"
 (cd "$f"; go build -p 1 -buildvcs=false "./$n")
 rc=0; translate "$n" "$w/refused-$n" >"$out/refused-$n.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$n" && ! -L "$w/refused-$n" ]]
 grep -Fq "\"path\":\"$n/control.go\"" "$out/refused-$n.log"
 grep -Fq "$want" "$out/refused-$n.log"
done
echo 'PASS: 32 Go/native Rust rows per profile, typed optional dispatch, default scratch mutant, and eight atomic refusals'
