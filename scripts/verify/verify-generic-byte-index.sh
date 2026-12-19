#!/usr/bin/env bash
# Usage: [BYTE_INDEX_COMPILER=/path/to/go2rust] ./verify-generic-byte-index.sh [pre-change-go2rust]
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
goroot=$(go env GOROOT)
utf8="$goroot/src/unicode/utf8/utf8.go"
stock_hash=3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54
printf '%s  %s\n' "$stock_hash" "$utf8" | sha256sum -c
c=${BYTE_INDEX_COMPILER:-"$w/gopher"}
if [[ -z ${BYTE_INDEX_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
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
 local binary=$1 out=$2 detail=$3; shift 3
 local rc=0
 "$binary" translate "$@" --postprocess none --out "$w/$out" >"$w/results/$out" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$out" ]] || ! grep -Fq "$detail" "$w/results/$out"; then
  cat "$w/results/$out" >&2
  echo "Expected an atomic refusal ($out), got $rc" >&2
  return 1
 fi
}
stock_args=(--source "$goroot/src" --stock-stdlib --package ./unicode/utf8 --tests omit --append-profile go1.26.3-linux-amd64-v1-heap)
if [[ -n "$old" ]]; then
 refuse "$old" stock-before 'generic function parameter and result must be a type parameter or exact scalar' "${stock_args[@]}"
 grep -Fq '"path":"unicode/utf8/utf8.go","line":462' "$w/results/stock-before"
fi
# First stop on today's compiler. A later compiler may move past it; this is
# a diagnostic probe, separate from the true native Go/Rust qualification.
stock_rc=0
"$c" translate "${stock_args[@]}" --postprocess none --out "$w/stock-after" >"$w/results/stock-after" 2>&1 || stock_rc=$?
if [[ "$stock_rc" != 0 ]]; then
 test "$stock_rc" = 2
 test ! -e "$w/stock-after"
 if grep -Fq 'generic function parameter and result must be a type parameter or exact scalar' "$w/results/stock-after"; then
  cat "$w/results/stock-after" >&2
  echo 'Untouched stock UTF-8 still stops at its generic word helper' >&2
  exit 1
 fi
fi
cat "$w/results/stock-after"
printf '%s  %s\n' "$stock_hash" "$utf8" | sha256sum -c
go test -p 1 -count=1 unicode/utf8

cp -R "$d/fixtures/generic-byte-index" "$w/go"
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -v .; go build -p 1 -buildvcs=false -trimpath -o "$w/original" .) >"$w/results/go.test"
grep -Fq -- '--- PASS: TestByteIndex' "$w/results/go.test"
"$w/original" >"$w/results/original"
for n in rust again; do "$c" translate --source "$w/go" --postprocess none --out "$w/$n"; done
diff -rq "$w/rust" "$w/again"
python3 -E - "$w" <<'PY'
import hashlib,json,pathlib,sys
p=pathlib.Path(sys.argv[1])
r=p/"rust"
entries=json.loads((r/"go2rust-manifest.json").read_text())["files"]
assert {(e["go"],e["role"]) for e in entries}=={
 ("main.go","production"),("word.go","production"),("word_test.go","test")},entries
for e in entries:
 assert e["rust"]=="src/ported/"+e["go"].removesuffix(".go")+".rs",e
 assert (r/e["rust"]).is_file(),e
 assert hashlib.sha256((p/"go"/e["go"]).read_bytes()).hexdigest()==e["sha256"],e
spec=json.loads((r/"go2rust-specializations.json").read_text())
assert len(spec)==4 and len({e["rust_symbol"] for e in spec})==4,spec
assert {(e["function"],tuple(e["go_type_args"])) for e in spec}=={
 (name,(kind,)) for name in ("lane","byteEnd") for kind in ("[]uint8","string")},spec
leaf=(r/"src/ported/word.rs").read_text()
assert all(leaf.count("fn "+e["rust_symbol"]+"(")==1 for e in spec),spec
s=17
want=[]
for _ in range(257):
 row=bytearray()
 for _ in range(8):
  s=(s*6364136223846793005+1)%(1<<64)
  row.append((s>>48)&255)
 n=str(int.from_bytes(row,"little"))
 want.append(" ".join([n]*4))
want.extend(["18446744073709551615 0 -1 18446744073709551615 127 0 8","0"])
assert (p/"results/original").read_text().splitlines()==want
PY
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native rust test --offline --locked "${args[@]}" >"$w/results/$mode.test" 2>&1 || { cat "$w/results/$mode.test" >&2; exit 1; }
 grep -Fq 'test result: ok. 1 passed' "$w/results/$mode.test"
 native rust build --offline --locked "${args[@]}" >"$w/results/$mode.build" 2>&1 || { cat "$w/results/$mode.build" >&2; exit 1; }
 run_native "$w/rust/target/$mode/go2rust-output" >"$w/results/$mode"
 cmp "$w/results/original" "$w/results/$mode"
done

printf 'module example.org/byte-refusal\ngo 1.26.0\n' >"$w/probe/go.mod"
for mode in tilde named dynamic alias-rebind addressed higher-order exported compound-reading separated-order unsafe-pointer; do
 detail='generic byte indexing requires the exact sequence formal and a constant index'
 case "$mode" in
  tilde) src='func f[T ~string|~[]byte](x T)byte{return x[0]};func main(){_=f("x")}' ;;
  named) src='type other []byte;func f[T string|other](x T)byte{return x[0]};func main(){_=f(other{1})}' ;;
  dynamic) src='func f[T string|[]byte](x T)byte{i:=0;return x[i]};func main(){_=f("x")}' ;;
  alias-rebind) src='func f[T string|[]byte](x T)byte{y:=x;return x[0]+y[1]};func main(){_=f("xy")}';detail='generic byte sequence can only be used as the indexed formal' ;;
  addressed) src='func f[T string|[]byte](x T)byte{b:=x[0];_= &b;return b};func main(){_=f("xy")}';detail='taking addresses in a generic byte-indexed helper is not supported' ;;
  higher-order) src='func f[T string|[]byte](x T)byte{return x[0]};func main(){g:=f[string];_=g("x")}';detail='generic function values are not lowered' ;;
  exported) src='func F[T string|[]byte](x T)byte{return x[0]};func main(){_=F("x")}';detail='generic function must be a private local function' ;;
  compound-reading) src='import "fmt";func f[T string|[]byte](x T)byte{return x[0]};func reached()byte{fmt.Println("entered reached");return f("x")};func main(){var s []byte;fmt.Println(s[0],reached())}'; detail='separate a map, pointer or slice read from sibling calls' ;;
  separated-order) src='import "fmt";func f[T string|[]byte](x T)uintptr{return uintptr(x[0])};func reached()uintptr{fmt.Println("entered reached");return f("x")};func ordered(d uintptr)uintptr{return 1/d + reached()};func main(){_=ordered(0)}';detail='generic byte-indexed graph mixes calls with potentially trapping operands' ;;
  unsafe-pointer) src='import "unsafe";var item byte;func main(){_=uintptr(unsafe.Pointer(&item))}';detail='unsupported import unsafe' ;;
 esac
 printf 'package main\n%s\n' "$src" >"$w/probe/main.go"
 (cd "$w/probe"; go build -p 1 -buildvcs=false -o "$w/probe-go" .)
 if [[ "$mode" == separated-order ]]; then
  if "$w/probe-go" >"$w/results/ordered-go" 2>"$w/results/ordered-error"; then exit 1; fi
  printf 'entered reached\n' | cmp - "$w/results/ordered-go"
  grep -Fq 'integer divide by zero' "$w/results/ordered-error"
 fi
 refuse "$c" "negative-$mode" "$detail" --source "$w/probe"
done
# No generic function appears in these two programs. A numeric uintptr
# can be introduced by the current expression or by a later helper file.
mkdir "$w/word-order"
printf 'module example.org/word-order\ngo 1.26.0\n' >"$w/word-order/go.mod"
legacy=${BYTE_INDEX_BEFORE_ORDER_FIX:-}
if [[ -n "$legacy" ]]; then legacy=$(realpath -e -- "$legacy"); fi
for mode in direct hidden; do
 case "$mode" in
 direct)
  cat >"$w/word-order/main.go" <<'GO'
package main
import "fmt"
func reached() uintptr {fmt.Println("called");return 1}
func main(){var d uintptr;fmt.Println(1/d+reached())}
GO
  ;;
 hidden)
  cat >"$w/word-order/main.go" <<'GO'
package main
import "fmt"
func main(){var d int;fmt.Println(1/d+reached())}
GO
  cat >"$w/word-order/zz_hidden.go" <<'GO'
package main
import "fmt"
func reached() int { word(); return 1 }
func word() {
 var u uintptr = 1
 if u != 0 { fmt.Println("called") }
}
GO
  ;;
 esac
 (cd "$w/word-order"; go build -p 1 -buildvcs=false -o "$w/word-go" .)
 if "$w/word-go" >"$w/results/$mode-word-go" 2>"$w/results/$mode-word-go.err"; then exit 1; fi
 printf 'called\n' | cmp - "$w/results/$mode-word-go"
 grep -Fq 'integer divide by zero' "$w/results/$mode-word-go.err"
 refuse "$c" "word-negative-$mode" 'numeric uintptr graph mixes calls with potentially trapping operands' --source "$w/word-order"
 if [[ -n "$legacy" ]]; then
  "$legacy" translate --source "$w/word-order" --out "$w/word-old-$mode"
  native "word-old-$mode" build --offline --locked >"$w/results/$mode-word-old.build" 2>&1 ||
    { cat "$w/results/$mode-word-old.build" >&2; exit 1; }
  if run_native "$w/word-old-$mode/target/debug/go2rust-output" >"$w/results/$mode-word-old" 2>"$w/results/$mode-word-old.err"; then exit 1; fi
  test ! -s "$w/results/$mode-word-old"
  grep -Fq 'divide by zero' "$w/results/$mode-word-old.err"
 fi
done
rm "$w/word-order/zz_hidden.go"
cat >"$w/word-order/main.go" <<'GO'
package main
import "fmt"
func mark(label string, v uintptr) uintptr {fmt.Println(label);return v}
func main(){
 both := mark("first", ^uintptr(0)) + mark("second", 1)
 fmt.Println(uint64(both))
 a := mark("third", 3)
 d := ^uintptr(0)
 val := d/a
 fmt.Println(uint64(val))
}
GO
(cd "$w/word-order"; go build -p 1 -buildvcs=false -o "$w/word-go" .)
"$w/word-go" >"$w/results/word-go-ok"
printf 'first\nsecond\n0\nthird\n6148914691236517205\n' | cmp - "$w/results/word-go-ok"
"$c" translate --source "$w/word-order" --postprocess none --out "$w/word-ok"
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native word-ok build --offline --locked "${args[@]}" >"$w/results/$mode-word-ok.build" 2>&1 ||
  { cat "$w/results/$mode-word-ok.build" >&2; exit 1; }
 run_native "$w/word-ok/target/$mode/go2rust-output" >"$w/results/$mode-word-ok"
 cmp "$w/results/word-go-ok" "$w/results/$mode-word-ok"
done
for mode in slice string; do
 case "$mode" in
  slice) init='var s []byte';;
  string) init='s := "x"';;
 esac
 printf 'package main\nimport "fmt"\nfunc f[T string|[]byte](x T)byte{return x[1]}\nfunc main(){fmt.Println("before index");%s;_=f(s);fmt.Println("after index")}\n' "$init" >"$w/probe/main.go"
 (cd "$w/probe"; go build -p 1 -buildvcs=false -o "$w/probe-go" .)
 if "$w/probe-go" >"$w/results/trap-go" 2>"$w/results/trap-go.err"; then exit 1; fi
 printf 'before index\n' | cmp - "$w/results/trap-go"
 grep -Fq 'index out of range' "$w/results/trap-go.err"
 "$c" translate --source "$w/probe" --postprocess none --out "$w/trap-$mode"
 for profile in debug release; do
  args=(); [[ "$profile" != release ]] || args=(--release)
  native "trap-$mode" build --offline --locked "${args[@]}" >"$w/results/trap-$mode-$profile.build" 2>&1 ||
    { cat "$w/results/trap-$mode-$profile.build" >&2; exit 1; }
  if run_native "$w/trap-$mode/target/$profile/go2rust-output" >"$w/results/trap-rust" 2>"$w/results/trap-rust.err"; then exit 1; fi
  cmp "$w/results/trap-go" "$w/results/trap-rust"
  grep -Eq 'index out of (range|bounds)' "$w/results/trap-rust.err"
 done
done
echo 'PASS: deterministic mapping, 259 native Go/Rust/Python rows per profile, 1 translated unit, 2 checked traps per profile, 5 ordinary uintptr rows per profile, and 12 atomic refusals'
