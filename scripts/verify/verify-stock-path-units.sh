#!/usr/bin/env bash
# Original stock roots, explicit omission, and test-selection controls.
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [candidate]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
gr=$(go env GOROOT); gr=$(cd -- "$gr" && pwd -P)
sys="$(rustc --print sysroot)/bin"
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOROOT="$gr" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
for path in cargo rustc rustdoc; do ln -s "$sys/$path" "$w/tools/$path"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
! PATH="$w/tools" command -v go
go test -v -count=1 path >"$w/go-all"
go test -v -count=1 -run '^(Test(Base|Clean|Dir|Ext|IsAbs|Join|Match|Split)|Example.*)$' path >"$w/go-semantic"
grep -Fxq -- '--- PASS: TestCleanMallocs (0.00s)' "$w/go-all" || grep -Fq -- '--- PASS: TestCleanMallocs ' "$w/go-all"
gen() {
 local out=$1; shift
 "$c" translate --source "$gr/src" --package ./path --stock-stdlib --tests unit-examples \
  --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$out" "$@"
}
refusal() {
 local out=$1 reason=$2; shift 2
 local rc=0
 "$@" >"$w/$out.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/$out" || -L "$w/$out" ]] || ! grep -Fq -- "$reason" "$w/$out.log"; then
  cat "$w/$out.log" >&2; exit 1
 fi
}
gen tree --omit-unit-root TestCleanMallocs
gen twin --omit-unit-root TestCleanMallocs
diff -rq "$w/tree" "$w/twin"
gen default
refusal unknown 'not a registered Go unit' gen unknown --omit-unit-root TestUnlisted
refusal duplicate 'duplicate requested omitted Go unit' gen duplicate --omit-unit-root TestCleanMallocs --omit-unit-root TestCleanMallocs
refusal wrong-mode '--omit-unit-root requires --tests unit-examples' "$c" translate --source "$gr/src" --package ./path \
 --stock-stdlib --tests omit --omit-unit-root TestCleanMallocs --out "$w/wrong-mode" --postprocess none
python3 -E - "$gr/src" "$w/tree" "$w/go-all" "$w/go-semantic" <<'PY'
from pathlib import Path
import hashlib,json,re,sys
src,tree,all_go,selected_go=map(Path,sys.argv[1:])
want_units={"Test"+name for name in ("Base","Clean","Dir","Ext","IsAbs","Join","Match","Split")}
want_examples={name.replace("Test","Example",1) for name in want_units}
def passed(p): return set(re.findall(r'^--- PASS: ((?:Test|Example)\w+) ', p.read_text(), re.M))
assert passed(all_go)==want_units|want_examples|{"TestCleanMallocs"}
assert passed(selected_go)==want_units|want_examples
ledger=json.loads((tree/"go2rust-test-selection.json").read_text())
assert ledger["package"]=="path" and ledger["mode"]=="unit-examples",ledger
assert len(ledger["roots"])==19
chosen={r["name"] for r in ledger["roots"] if r["selected"]}
assert chosen==passed(selected_go), (chosen,passed(selected_go))
omitted={r["name"]:r for r in ledger["roots"] if not r["selected"]}
assert set(omitted)=={"TestCleanMallocs","BenchmarkJoin","BenchmarkMatch"},omitted
alloc=omitted["TestCleanMallocs"]
assert alloc["go"]=="path/path_test.go" and alloc["line"]==79 and alloc["kind"]=="unit",alloc
assert alloc["package"].startswith("path_test") and alloc["reason"]=="original unit explicitly omitted by --omit-unit-root",alloc
man=json.loads((tree/"go2rust-manifest.json").read_text())
expected={
 "path/match.go":"0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959",
 "path/path.go":"0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c",
 "path/match_test.go":"5ce72aa4b38bff290034cb14afb43f2f4d213b71aebaa5f23eb5888fe8003ef0",
 "path/path_test.go":"d3c7f291142cfa966055df68b5d55950adca0572f9dc3814b5e8f1b7cf8c43d5",
 "path/example_test.go":"0bd713d2717fecbbeabc8996711cdc7675d39c5e0cf8be1fff1302616e6d7594"}
assert set(expected)=={r["go"] for r in man["files"]}
for row in man["files"]:
    name=row["go"]
    assert hashlib.sha256((src/name).read_bytes()).hexdigest()==row["sha256"]==expected[name]
    assert row["rust"]=="src/ported/"+name[:-3]+".rs",row
    assert row["role"]==("test" if name.endswith("_test.go") else "production")
assert not list(tree.rglob("*.go"))
PY
mkdir -p "$w/controls"/{ambiguous,caller,mutating,initializer,diagnostic}
printf 'module fixture.example/stockpathunits\n\ngo 1.26.3\n' >"$w/controls/go.mod"
for pkg in ambiguous caller mutating initializer diagnostic; do
 printf 'package %s\n' "$pkg" >"$w/controls/$pkg/a.go"
done
for kind in ambiguous ambiguous_test; do
 printf 'package %s\nimport "testing"\nfunc TestDup(t *testing.T){}\n' "$kind" >"$w/controls/ambiguous/${kind}_test.go"
done
cat >"$w/controls/caller/caller_test.go" <<'GO'
package caller
import "testing"
func TestRemoved(t *testing.T){}
func TestCallsRemoved(t *testing.T){TestRemoved(t)}
GO
cat >"$w/controls/mutating/mutate_test.go" <<'GO'
package mutating
import "testing"
type row struct { p []string }
var inputs=[]row{{[]string{"before"}}}
func mutate(v ...string){v[0]="after"}
func TestMutate(t *testing.T){
 for _,r:=range inputs{mutate(r.p...)}
 for _,r:=range inputs{if r.p[0]!="after"{t.Fatal("not changed")}}
}
GO
cat >"$w/controls/initializer/error_test.go" <<'GO'
package initializer
import ("errors"; "testing")
type row struct{ err error }
func makeError()error{return errors.New("made")}
var inputs=[]row{{makeError()}}
func TestError(t *testing.T){
 for _,r:=range inputs{if r.err==nil{t.Fatal("nil")}}
}
GO
cat >"$w/controls/diagnostic/diag_test.go" <<'GO'
package diagnostic
import "testing"
func TestQuoteAndHex(t *testing.T){
 for i,s:=range []string{"plain","", "a\tb", "a\x60b", "a\nb", "\x00", "\x7f", "\xff", "\xfeff", "\ufeff", "é", "\u0085", "\ufffd"} {
  t.Errorf("CHECK %d %#q %02x",i,s,uint16(i+3))
 }
}
GO
for p in ambiguous caller mutating initializer; do (cd "$w/controls"; go test -count=1 -v "./$p") >"$w/control-$p-go"; done
control(){
 local pkg=$1 out=$2; shift 2
 "$c" translate --source "$w/controls" --package "./$pkg" --tests unit-examples --postprocess none --out "$w/$out" "$@"
}
refusal ambiguous-rust 'ambiguous requested omitted Go unit' control ambiguous ambiguous-rust --omit-unit-root TestDup
refusal caller-rust 'retained code references skipped test root' control caller caller-rust --omit-unit-root TestRemoved
refusal mutate-rust 'nested string test row permits only' control mutating mutate-rust
refusal init-rust 'flat error table requires' control initializer init-rust
control diagnostic diagnostic-rust
if (cd "$w/controls"; go test -count=1 -v ./diagnostic) >"$w/go-diagnostic.log" 2>&1; then
 echo 'diagnostic negative unexpectedly passed in Go' >&2; exit 1
fi
native(){
 local path=$1; shift
 (cd "$w/$path"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 \
    CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings GOMAXPROCS=1 "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); if [[ $mode == release ]]; then args+=(--release); fi
 native tree test --locked --offline --lib "${args[@]}" >"$w/path-$mode.log" 2>&1
 grep -Fq '16 passed; 0 failed; 0 ignored' "$w/path-$mode.log"
 native default test --locked --offline --lib "${args[@]}" >"$w/path-full-$mode.log" 2>&1
 python3 -E - "$w/go-all" "$w/path-full-$mode.log" <<'PYROOTS'
from collections import Counter
from pathlib import Path
import re,sys
go,rust=map(lambda p: Path(p).read_text(),sys.argv[1:])
native=Counter(re.findall(r'^--- PASS: ((?:Test|Example)\w+) ',go,re.M))
translated=Counter(re.findall(r'^test .*::g_(\w+) \.\.\. ok$',rust,re.M))
assert len(native)==sum(native.values())==17 and translated==native
assert '17 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' in rust
PYROOTS
 if native diagnostic-rust test --locked --offline --lib "${args[@]}" >"$w/diag-$mode.log" 2>&1; then
  echo 'diagnostic negative unexpectedly passed in Rust' >&2; exit 1
 fi
 python3 -E - "$w/go-diagnostic.log" "$w/diag-$mode.log" <<'PY'
from pathlib import Path
import sys
def tape(p):
 return [line[line.index(b"CHECK "):] for line in Path(p).read_bytes().split(b"\n") if b"CHECK " in line]
a,b=map(tape,sys.argv[1:])
assert len(a)==13 and a==b,(a,b)
PY
done
if [[ -n ${PATH_UNITS_OUTPUT:-} ]]; then
 mkdir -p "$PATH_UNITS_OUTPUT"/{generated-rust,receipts}
 cp -a "$w/twin/." "$PATH_UNITS_OUTPUT/generated-rust/"
 cp "$w"/{go-all,go-semantic,go-diagnostic.log,diag-debug.log,diag-release.log,path-debug.log,path-release.log,path-full-debug.log,path-full-release.log,unknown.log,duplicate.log,wrong-mode.log,ambiguous-rust.log,caller-rust.log,mutate-rust.log,init-rust.log} "$PATH_UNITS_OUTPUT/receipts/"
fi
echo 'PASS: 17 unchanged Path roots in Go and both Go-free Rust profiles, plus the 16-root explicit omission projection, format and selection controls.'
