#!/usr/bin/env bash
# Usage: [INT_EXTREMA_COMPILER=/path/to/go2rust] ./verify-integer-extrema.sh [pre-change-go2rust]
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
c=${INT_EXTREMA_COMPILER:-"$w/gopher"}
if [[ -z ${INT_EXTREMA_COMPILER:-} ]]; then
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
cp -R "$d/fixtures/integer-extrema" "$w/go"
if [[ -n "$old" ]]; then
 refuse "$old" before 'unsupported builtin min' "$w/go"
fi
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v .; go build -p 1 -buildvcs=false -trimpath -o "$w/original" .) >"$w/results/go.test"
grep -Fq -- '--- PASS: TestIntegerExtrema' "$w/results/go.test"
"$w/original" >"$w/results/original"
for dst in rust again; do "$c" translate --source "$w/go" --postprocess none --out "$w/$dst"; done
diff -rq "$w/rust" "$w/again"
python3 -E - "$w" <<'PY'
import hashlib,json,pathlib,sys
p=pathlib.Path(sys.argv[1])
gen=p/"rust"
manifest=json.loads((gen/"go2rust-manifest.json").read_text())
entries=manifest["files"]
assert len(entries)==2 and {(e["go"],e["role"]) for e in entries}=={
 ("main.go","production"),("main_test.go","test")},entries
for e in entries:
 assert e["rust"]=="src/ported/"+e["go"].removesuffix(".go")+".rs",e
 assert (gen/e["rust"]).is_file(),e
 assert hashlib.sha256((p/"go"/e["go"]).read_bytes()).hexdigest()==e["sha256"],e
mask=(1<<64)-1
triples=[(0,mask,1<<63),((1<<63)-1,1<<63,(1<<63)-1),(0,0,0),(127,128,255)]
s=613
for _ in range(513):
 row=[]
 for _ in range(3):
  s=(s*2862933555777941757+3037000493)&mask
  row.append(s)
 triples.append(row)
want=[]
for triple in triples:
 line=[]
 for bits,signed in [(8,True),(16,True),(32,True),(64,True),(64,True),
                    (8,False),(16,False),(32,False),(64,False),(64,False)]:
  values=[x%(1<<bits) for x in triple]
  if signed: values=[v-(1<<bits) if v>>(bits-1) else v for v in values]
  line.extend([str(min(values)),str(max(values))])
 want.append(" ".join(line))
want.extend(["left","middle","right","lower","unary","10 -2","2 -127 9223372036854775808 3 -7"])
assert len(want)==524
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

printf 'module example.org/extrema-refusal\ngo 1.26.0\n' >"$w/probe/go.mod"
for mode in float64 nan string named generic direct-order min-order hidden-order; do
 detail='runtime builtin max requires exact builtin integers'
 case "$mode" in
  float64) src='func main(){var d float64=4;_=max(d,0)}';;
  nan) src='func main(){var z float64;d:=z/z;_=max(3,d)}';;
  string) src='func main(){var s string="a";_=max(s,"b")}';;
  named) src='type integer int;func main(){var n integer=3;_=max(n,2)}';;
  generic) src='func f[T int](n T)T{return max(n,T(2))};func main(){_=f(1)}';detail='calls inside generic function bodies are not lowered';;
  direct-order) src='import "fmt";func mark()int{fmt.Println("called");return 3};func main(){var d int;fmt.Println(max(1/d,mark()))}';detail='mixes calls with potentially trapping operands';;
  min-order) src='import "fmt";func mark()int{fmt.Println("called");return 3};func main(){var d int;fmt.Println(min(1/d,mark()))}';detail='mixes calls with potentially trapping operands';;
  hidden-order)
   src='import "fmt";func main(){var d int;fmt.Println(1/d+mark())}'
   cat >"$w/probe/z_helper.go" <<'GO'
package main
import "fmt"
func mark() int {fmt.Println("called"); n:=3; return max(n,0)}
GO
   detail='integer min/max graph mixes calls with potentially trapping operands'
   ;;
 esac
 printf 'package main\n%s\n' "$src" >"$w/probe/main.go"
 (cd "$w/probe"; go build -p 1 -buildvcs=false -o "$w/probe-go" .)
 if [[ "$mode" == *-order ]]; then
  if "$w/probe-go" >"$w/results/$mode.go" 2>"$w/results/$mode.err"; then exit 1; fi
  printf 'called\n' | cmp - "$w/results/$mode.go"
  grep -Fq 'integer divide by zero' "$w/results/$mode.err"
 fi
 refuse "$c" "negative-$mode" "$detail" "$w/probe"
done
echo 'PASS: 524 Go/Rust/Python lines per native profile across 10 integer types, 1 direct translated unit, 8 atomic refusals'
