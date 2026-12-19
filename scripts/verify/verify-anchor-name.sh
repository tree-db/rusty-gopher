#!/usr/bin/env bash
# Usage: ./verify-anchor-name.sh [--quick] [candidate-go2rust] [pre-feature-go2rust]
set -euo pipefail
full=1; if [[ ${1:-} == --quick ]]; then full=0; shift; fi
if (( $# > 2 )); then echo 'Usage: ./verify-anchor-name.sh [--quick] [candidate-go2rust] [pre-feature-go2rust]' >&2; exit 2; fi
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
u="$d/upstream/anchor-name-v100"; o="$d/oracle/anchor-name"
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp,config,tools,native-home/tmp,go-parity/oracle}
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/config"
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOENV=off
export GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
[[ $(rustc -vV | awk '$1=="host:" {print $2}') == x86_64-unknown-linux-gnu ]]
goroot=$(go env GOROOT); goroot=$(cd -- "$goroot" && pwd -P); export GOROOT="$goroot"
compiler=${1:-"$w/gopher"}; old=${2:-}
if (( $# == 0 )); then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
compiler=$(realpath -e -- "$compiler"); if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
translate() {
 local bin=$1 source=$2 tests=$3 out=$4; shift 4
 "$bin" translate --source "$source" --package . --tests "$tests" --postprocess none --out "$out" "$@"
}
refuse() {
 local bin=$1 source=$2 control=$3 detail=$4 rc=0; shift 4
 translate "$bin" "$source" omit "$w/rejected-$control" "$@" >"$w/refused-$control.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/rejected-$control" || -L "$w/rejected-$control" ]] || ! grep -Fq "$detail" "$w/refused-$control.log"; then
  cat -- "$w/refused-$control.log" >&2
  echo "Expected atomic $control refusal, status $rc" >&2
  exit 1
 fi
}
profile=(--append-profile go1.26.3-linux-amd64-v1-heap)
(cd "$u"; sha256sum -c SHA256SUMS; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/original-go.log"
for n in ExampleCreate ExampleCreate_two; do grep -Fq -- "--- PASS: $n " "$w/original-go.log"; done
if [[ -n "$old" ]]; then refuse "$old" "$u" old 'nonlocal selector or field/method' "${profile[@]}"; fi

# Use a minimal Go-valid function to test scope independently of append policy.
mkdir "$w/scope"; printf 'module example.org/unicode-scope\n\ngo 1.26\n' >"$w/scope/go.mod"
cat >"$w/scope/scope.go" <<'GO'
package scope
import stdUnicode "unicode"
func UpperIsLetter() bool { return stdUnicode.IsLetter('A') }
GO
(cd "$w/scope"; GOFLAGS=-mod=mod go test -p 1 -buildvcs=false .) >"$w/flags-go.log"
GOFLAGS=-mod=mod refuse "$compiler" "$w/scope" flags 'with empty GOFLAGS and GOEXPERIMENT'

# Target package source, not only the compiler's own bundled data, is pinned.
# Overlay-like private GOROOT using symlinks for everything except one copied
# actual source. Go loads and compiles this valid source before our guard wins.
thin="$w/goroot-drift"; mkdir -p "$thin/src/unicode"
for f in "$goroot"/*; do [[ ${f##*/} == src ]] || ln -s -- "$f" "$thin/${f##*/}"; done
for f in "$goroot/src"/*; do [[ ${f##*/} == unicode ]] || ln -s -- "$f" "$thin/src/${f##*/}"; done
for f in "$goroot/src/unicode"/*; do [[ ${f##*/} == graphic.go ]] || ln -s -- "$f" "$thin/src/unicode/${f##*/}"; done
cp -- "$goroot/src/unicode/graphic.go" "$thin/src/unicode/graphic.go"
printf '\n// Valid input outside the pinned source profile.\n' >>"$thin/src/unicode/graphic.go"
(cd "$w/scope"; GOROOT="$thin" go test -p 1 -count=1 -buildvcs=false .) >"$w/drift-go.log"
GOROOT="$thin" refuse "$compiler" "$w/scope" drift 'target Go Unicode source differs: unicode/graphic.go'
rm -- "$thin/src/unicode/graphic.go"
ln -s -- "$goroot/src/unicode/graphic.go" "$thin/src/unicode/graphic.go"
printf 'package unicode\n\nconst extraPinnedProfileWitness = true\n' >"$thin/src/unicode/extra_go2rust_profile.go"
(cd "$w/scope"; GOROOT="$thin" go test -p 1 -count=1 -buildvcs=false .) >"$w/extra-go.log"
GOROOT="$thin" refuse "$compiler" "$w/scope" extra 'target Go Unicode production file set differs'

# Hidden effects across an evaluated call and a potentially trapping sibling
# are not silently reordered. Observe real pinned Go output before its trap.
mkdir "$w/order"; printf 'module example.org/unicode-order\n\ngo 1.26\n' >"$w/order/go.mod"
cat >"$w/order/main.go" <<'GO'
package main
import ("fmt"; "unicode")
func observe() int {
 if unicode.IsLetter('A') { fmt.Println("call reached before division") }
 return 1
}
func main() { var d int; fmt.Println(1/d + observe()) }
GO
(cd "$w/order"; go build -p 1 -buildvcs=false -o "$w/go-order" .)
if "$w/go-order" >"$w/order-out.log" 2>"$w/order-trap.log"; then exit 1; fi
grep -Fxq 'call reached before division' "$w/order-out.log"
grep -Fq 'integer divide by zero' "$w/order-trap.log"
refuse "$compiler" "$w/order" order 'Unicode rune graph mixes calls with potentially trapping operands'

# A likewise named local package is simply translated, never replaced by the
# native adapter. This does not populate the Unicode compatibility manifest.
mkdir -p "$w/shadow/fake"; printf 'module example.org/unicode-shadow\n\ngo 1.26\n' >"$w/shadow/go.mod"
cat >"$w/shadow/fake/fake.go" <<'GO'
package fake
func IsLetter(r rune) bool { return r == '1' }
GO
cat >"$w/shadow/shadow.go" <<'GO'
package shadow
import unicode "example.org/unicode-shadow/fake"
func Recognize() bool { return unicode.IsLetter('1') }
GO
translate "$compiler" "$w/shadow" omit "$w/shadow-rust"
[[ ! -e "$w/shadow-rust/go2rust-unicode-rune.json" ]]
grep -Fq '::g_IsLetter(' "$w/shadow-rust/src/ported/shadow.rs"
translate "$compiler" "$u" omit "$w/production" "${profile[@]}"
translate "$compiler" "$u" unit-examples "$w/rust" "${profile[@]}"
translate "$compiler" "$u" unit-examples "$w/repeated" "${profile[@]}"
diff -rq "$w/rust" "$w/repeated"; diff -rq "$d/generated/anchor-name" "$w/rust"
cmp -- "$w/production/src/ported/main.rs" "$w/rust/src/ported/main.rs"
cmp -- "$w/production/src/go_unicode_rune.rs" "$w/rust/src/go_unicode_rune.rs"
python3 -I - "$u" "$w/rust" "$goroot/src" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
u,r,g=map(Path,sys.argv[1:]); m=json.loads((r/'go2rust-manifest.json').read_text())
assert len(m['files'])==2 and {(x['go'],x['role']) for x in m['files']}=={('main.go','production'),('main_test.go','test')},m
for x in m['files']:
 assert hashlib.sha256((u/x['go']).read_bytes()).hexdigest()==x['sha256'],x
 assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs' and (r/x['rust']).is_file(),x
assert not list(r.rglob('*.go'))
tests=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
assert len(tests)==2 and {x['name'] for x in tests if x['selected']}=={'ExampleCreate','ExampleCreate_two'},tests
assert all(x['kind']=='example' and x['go']=='main_test.go' for x in tests),tests
manifest=json.loads((r/'go2rust-stdlib-adapters.json').read_text())
assert manifest['provided']==['unicode.IsLetter','unicode.IsNumber','unicode.ToLower'],manifest
data=json.loads((r/'go2rust-unicode-rune.json').read_text())
assert (data['go_toolchain'],data['go_unicode_version'])==('go1.26.3','15.0.0'),data
assert data['go_source_sha256']=={f'unicode/{name}':hashlib.sha256((g/f'unicode/{name}').read_bytes()).hexdigest() for name in ('casetables.go','digit.go','graphic.go','letter.go','tables.go')},data
code=(r/'src/go_unicode_rune.rs').read_text()
for table, name in zip(data['generated_tables'],('GO_LETTER_RANGES','GO_NUMBER_RANGES','GO_SIMPLE_LOWER'),strict=True):
 rust_table=re.search(rf'const {name}: &\[\(i32,i32,i32\)\] = &\[\n.*?\n\];\n',code,re.S)[0]
 assert hashlib.sha256(rust_table.encode()).hexdigest()==table['sha256'] and rust_table.count('\n')==table['ranges']+2,table
PY

cp -- "$u"/{go.mod,main.go} "$w/go-parity/"; cp -- "$o/go-oracle.go.in" "$w/go-parity/oracle/main.go"
(cd "$w/go-parity"; go build -p 1 -buildvcs=false -o "$w/oracle-go" ./oracle)
python3 -I "$o/cases.py" "$w/mixed-cases.txt" "$w/mutation-case.txt" >"$w/case-counts.log"
"$w/oracle-go" <"$w/mixed-cases.txt" >"$w/go-mixed.txt"
"$w/oracle-go" <"$w/mutation-case.txt" >"$w/go-mutant-control.txt"
[[ $(wc -l <"$w/go-mixed.txt") == 4620 ]]
if (( full )); then
 "$w/oracle-go" --runes >"$w/go-unicode.bin"; [[ $(wc -c <"$w/go-unicode.bin") == 12260897 ]]
 (cd "$w"; sha256sum -c "$o/SHA256SUMS")
else
 (cd "$w"; grep -v '  go-unicode.bin$' "$o/SHA256SUMS" | sha256sum -c)
fi
mkdir "$w/rust/examples"; sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then echo 'Go appeared on the native test PATH' >&2; exit 1; fi
pkg=$(sed -n 's|^.*groups/\(p_[0-9a-f]\{16\}\)/mod.rs.*$|\1|p' "$w/production/src/lib.rs"); test -n "$pkg"
sed "s/@PKG@/$pkg/" "$o/rust-oracle.rs.in" >"$w/rust/examples/parity.rs"
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/native-home/tmp" \
   CARGO_HOME="$w/native-home/cargo" CARGO_TARGET_DIR="$w/native-home/target" CARGO_BUILD_JOBS=1 \
   CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$@")
}
for mode in debug release; do
 flags=(); [[ "$mode" != release ]] || flags=(--release)
 native cargo test --offline --locked --lib "${flags[@]}" >"$w/original-rust-$mode.log" 2>&1
 grep -Fq '2 passed; 0 failed; 0 ignored' "$w/original-rust-$mode.log"
 for n in ExampleCreate ExampleCreate_two; do grep -Fq "::g_$n ... ok" "$w/original-rust-$mode.log"; done
 native cargo build --offline --locked --quiet --example parity "${flags[@]}"
 native "$w/native-home/target/$mode/examples/parity" <"$w/mixed-cases.txt" >"$w/rust-$mode-mixed.txt"
 cmp -- "$w/go-mixed.txt" "$w/rust-$mode-mixed.txt"
 if (( full )); then
  native "$w/native-home/target/$mode/examples/parity" --runes >"$w/rust-$mode-unicode.bin"
  cmp -- "$w/go-unicode.bin" "$w/rust-$mode-unicode.bin"
 fi
done
python3 -I - "$w/rust/src/go_unicode_rune.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text(); a='pub(crate) fn is_number(r: i32) -> bool {'; assert s.count(a)==1
p.write_text(s.replace(a,a+'\n    if r == 0xB2 { return false; }',1))
PY
native cargo build --offline --locked --example parity --quiet
native "$w/native-home/target/debug/examples/parity" <"$w/mutation-case.txt" >"$w/rust-mutated.txt"
grep -Fxq c2b2 "$w/go-mutant-control.txt"; grep -Fxq -- '-' "$w/rust-mutated.txt"
if [[ -n ${ANCHOR_REPLAY_OUT:-} ]]; then
 mkdir -- "$ANCHOR_REPLAY_OUT"
 cp -- "$w"/{case-counts.log,original-go.log,original-rust-*.log,refused-*.log,mixed-cases.txt,go-mixed.txt,rust-*-mixed.txt,rust-mutated.txt,order-out.log,order-trap.log,flags-go.log,drift-go.log,extra-go.log} "$ANCHOR_REPLAY_OUT/"
 if (( full )); then cp -- "$w"/*unicode.bin "$ANCHOR_REPLAY_OUT/"; fi
fi
cat "$w/case-counts.log"
if (( full )); then echo '1,114,627 signed Unicode rune records matched per native Rust profile'; fi
echo 'PASS: two unchanged original anchor-name examples, checked Unicode source/data provenance, malformed input parity, atomic controls, mutant detected'
