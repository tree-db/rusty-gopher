#!/usr/bin/env bash
# Usage: [BYTE_SUFFIX_COMPILER=/path/to/go2rust] ./verify-guarded-byte-suffix.sh [pre-proof-go2rust]
set -euo pipefail
if [[ $- == *x* && -z ${BASH_XTRACEFD:-} ]]; then
 exec {trace_fd}>&2
 BASH_XTRACEFD=$trace_fd
fi
d=$(cd "$(dirname "$0")/../.." && pwd -P)
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{go-home,tools,native-home,tmp,results,probe}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${BYTE_SUFFIX_COMPILER:-"$w/gopher"}
if [[ -z ${BYTE_SUFFIX_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on the native Rust PATH' >&2
 exit 1
fi
native() {
 local output=$1; shift
 (cd "$w/$output"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
run_native() { env -i PATH="$w/tools" HOME="$w/native-home" "$1"; }
refuse() {
 local binary=$1 mode=$2 detail=$3 dir=$4 rc=0
 "$binary" translate --source "$dir" --postprocess none --out "$w/$mode" >"$w/results/$mode" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$mode" ]] || ! grep -Fq "$detail" "$w/results/$mode"; then
  cat "$w/results/$mode" >&2
  echo "Expected atomic refusal ($mode), got $rc" >&2
  return 1
 fi
}
cp -R "$d/fixtures/guarded-byte-suffix" "$w/go"
if [[ -n "$old" ]]; then
 refuse "$old" before 'generic byte-indexed graph mixes calls with potentially trapping operands' "$w/go"
fi
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v .; go build -p 1 -buildvcs=false -trimpath -o "$w/original" .) >"$w/results/go.test"
grep -Fq -- '--- PASS: TestWordWindow' "$w/results/go.test"
"$w/original" >"$w/results/original"
for dst in rust again; do "$c" translate --source "$w/go" --postprocess none --out "$w/$dst"; done
diff -rq "$w/rust" "$w/again"
python3 -E - "$w" <<'PY'
import hashlib,json,pathlib,sys
p=pathlib.Path(sys.argv[1])
gen=p/"rust"
entries=json.loads((gen/"go2rust-manifest.json").read_text())["files"]
assert len(entries)==2 and {(e["go"],e["role"]) for e in entries}=={
 ("main.go","production"),("main_test.go","test")},entries
for e in entries:
 assert e["rust"]=="src/ported/"+e["go"].removesuffix(".go")+".rs",e
 assert (gen/e["rust"]).is_file(),e
 assert hashlib.sha256((p/"go"/e["go"]).read_bytes()).hexdigest()==e["sha256"],e
spec=json.loads((gen/"go2rust-specializations.json").read_text())
assert {(s["function"],tuple(s["go_type_args"])) for s in spec}=={
 ("packet",("[]uint8",)),("packet",("string",))},spec
want=[]
for n in range(72):
 for mode in range(3):
  data=bytearray(n)
  if mode==1:
   data=bytearray((n*9+i*17)&255 for i in range(n))
  if mode==2 and n: data[-1]=128
  a=n>16 and all(data[i]<128 for i in (0,7,8,15))
  edge=n>16 and all(data[i]<128 for i in (0,7,9,16))
  k=0
  while n-k>32 and all(data[k+i]<128 for i in (0,7,8,15,16,23,24,31)):
   k+=32
  want.append(f'{n} {mode} {str(a).lower()} {str(a).lower()} {str(edge).lower()} {n-k} {n-k}')
assert len(want)==216
assert (p/"results/original").read_text().splitlines()==want
PY
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native rust test --offline --locked "${args[@]}" >"$w/results/$mode.test" 2>&1 ||
  { cat "$w/results/$mode.test" >&2; exit 1; }
 grep -Fq 'test result: ok. 1 passed' "$w/results/$mode.test"
 native rust build --offline --locked "${args[@]}" >"$w/results/$mode.build" 2>&1 ||
  { cat "$w/results/$mode.build" >&2; exit 1; }
 run_native "$w/rust/target/$mode/go2rust-output" >"$w/results/$mode"
 cmp "$w/results/original" "$w/results/$mode"
done

printf 'module example.org/byte-suffix-refusal\ngo 1.26.0\n' >"$w/probe/go.mod"
cat >"$w/head" <<'GO'
package main
import "fmt"
func packet[T string|[]byte](p T)uintptr{return uintptr(p[0]) | uintptr(p[7])<<56}
GO
for mode in inadequate different-header disjunction shadow-len dynamic-offset bounded-window non-total side-effect capture read-capture stale; do
 detail='generic byte-indexed graph mixes calls with potentially trapping operands'
 case "$mode" in
  inadequate) src='func main(){p:=make([]byte,9);fmt.Println(len(p)>8 && (packet(p)|packet(p[8:]))==0)}';;
  different-header) src='func main(){p:=[]byte{0};q:=make([]byte,17);fmt.Println(len(q)>16 && (packet(p)|packet(p[8:]))==0)}';;
  disjunction) src='func main(){p:=[]byte{0};fmt.Println(len(p)>16 || (packet(p)|packet(p[8:]))==0)}';;
  shadow-len) src='func len(x []byte)int{_=x;return 17};func main(){p:=[]byte{0};fmt.Println(len(p)>16 && (packet(p)|packet(p[8:]))==0)}';;
  dynamic-offset) src='func main(){p:=make([]byte,17);k:=8;fmt.Println(len(p)>16 && (packet(p)|packet(p[k:]))==0)}';;
  bounded-window) src='func main(){p:=make([]byte,17);fmt.Println(len(p)>16 && (packet(p)|packet(p[8:16]))==0)}';;
  non-total)
   src='func checked[T string|[]byte](p T)uintptr{return uintptr(p[0]/p[1])};func main(){p:=make([]byte,17);fmt.Println(len(p)>16 && (checked(p)|checked(p[8:]))==0)}'
   ;;
  side-effect) src='func changed(p []byte)uintptr{fmt.Println("called");p[8]=128;return 0};func main(){p:=make([]byte,17);fmt.Println(len(p)>16 && (changed(p)|packet(p[8:]))==128)}';;
  capture) src='func main(){p:=make([]byte,17);shorten:=func()uintptr{fmt.Println("called");p=p[:0:0];return 0};fmt.Println(len(p)>16 && (shorten()|packet(p[8:]))==0)}';detail='inline Search cannot rebind a captured variable';;
  read-capture) src='func main(){p:=make([]byte,17);retained:=func()byte{return p[0]};fmt.Println(len(p)>16 && (packet(p)|packet(p[8:]))==0);fmt.Println(retained())}';;
  stale) src='func main(){p:=make([]byte,17);if len(p)>16{p=p[:0:0];fmt.Println(packet(p)|packet(p[8:]))}}';;
 esac
 cat "$w/head" >"$w/probe/main.go"
 printf '%s\n' "$src" >>"$w/probe/main.go"
 (cd "$w/probe"; go build -p 1 -buildvcs=false -o "$w/probe-go" .)
 if [[ "$mode" == side-effect ]]; then
  "$w/probe-go" >"$w/results/changed.go"
  printf 'called\ntrue\n' | cmp - "$w/results/changed.go"
 fi
 if [[ "$mode" == capture ]]; then
  if "$w/probe-go" >"$w/results/capture.go" 2>"$w/results/capture.err"; then exit 1; fi
  printf 'called\n' | cmp - "$w/results/capture.go"
  grep -Fq 'slice bounds out of range' "$w/results/capture.err"
 fi
 refuse "$c" "negative-$mode" "$detail" "$w/probe"
done
echo 'PASS: 216 exact Go/Rust/Python rows per profile, 1 translated unit, 11 atomic negatives, guarded word tails in byte slices and strings'
