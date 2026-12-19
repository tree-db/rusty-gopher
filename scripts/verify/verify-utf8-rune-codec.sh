#!/usr/bin/env bash
# Usage: [UTF8_RUNE_REPLAY_OUT=NEW_DIR] ./verify-utf8-rune-codec.sh [candidate] [old-candidate] [pinned-tidwall-match-v1.1.1]
set -euo pipefail
(( $# <= 3 ))
d=$(cd -- "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); w=$(cd "$w" && pwd -P); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,tmp,tools,proof}
sys=$(rustc --print sysroot)/bin
test "$("$sys/rustc" --version | awk '{print $2}')" = 1.93.1
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/config"
export GOENV=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go env GOVERSION)" = go1.26.3
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
c=${1:-"$w/compiler"}; old=${2:-}; actual=${3:-}
if (( $# == 0 )); then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e "$c")
if [[ -n "$old" ]]; then old=$(realpath -e "$old"); fi
tr() {
 local compiler=$1 source=$2 out=$3; shift 3
 "$compiler" translate --source "$source" --package . --postprocess none --out "$out" "$@"
}
native() {
 local crate=$1; shift
 (cd "$crate"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
  "$w/tools/cargo" "$@")
}
if [[ -n "$actual" ]]; then
 actual=$(realpath -e "$actual")
 (
  cd "$actual"
  printf '%s\n' \
   'be83ad53208d03a9fe08c7fac231cabf79422989ef5706bff217bd35104ebf07  LICENSE' \
   '02364e515327d9988d1f6bd37af9c584f8b98d3b4f43f9e1f18e26d76aec0f44  go.mod' \
   '3e3006ae4a50368befa0be55d6c738815c65de7bd96a480f10409e8575dec9e1  match.go' \
   '39910a2c89e588955fd7d22be3dd223d6bf712b76b0468da8a777bf5f4561ee2  match_test.go' | sha256sum -c
  go test -p 1 -count=1 -buildvcs=false -v .
 ) >"$w/proof/match-original-go"
 if [[ -n "$old" ]]; then
  code=0
  tr "$old" "$actual" "$w/match-before" --tests omit >"$w/proof/match-before.log" 2>&1 || code=$?
  [[ "$code" == 2 && ! -e "$w/match-before" && ! -L "$w/match-before" ]]
  grep -Fq '"path":"match.go","line":158,' "$w/proof/match-before.log"
 fi
 for how in default heap; do
  flags=(); if [[ "$how" == heap ]]; then flags=(--append-profile go1.26.3-linux-amd64-v1-heap); fi
  for tests in omit include; do
   label="match-$how-$tests"
   code=0
   tr "$c" "$actual" "$w/$label" --tests "$tests" "${flags[@]}" >"$w/proof/$label.log" 2>&1 || code=$?
   if [[ "$code" == 0 ]]; then
    test -f "$w/$label/src/ported/match.rs"
    test "$tests" != include || test -f "$w/$label/src/ported/match_test.rs"
    for level in debug release; do
     opts=(); if [[ "$level" == release ]]; then opts=(--release); fi
     if [[ "$tests" == omit ]]; then
      native "$w/$label" build --offline --locked --lib "${opts[@]}" >"$w/proof/$label-$level.log" 2>&1 ||
       { cat "$w/proof/$label-$level.log" >&2; exit 1; }
     else
      native "$w/$label" test --offline --locked --lib "${opts[@]}" >"$w/proof/$label-$level.log" 2>&1 ||
       { cat "$w/proof/$label-$level.log" >&2; exit 1; }
      grep -Eq 'test result: ok. [1-9][0-9]* passed; 0 failed' "$w/proof/$label-$level.log"
     fi
    done
    printf '%s: unchanged input passes both native %s profiles\n' "$label" "$tests"
    # Keep any successfully emitted complete app for possible parity follow-up.
    rm -rf "$w/$label/target"
   else
    [[ "$code" == 2 && ! -e "$w/$label" && ! -L "$w/$label" ]]
    printf '%s: %s\n' "$label" "$(cat "$w/proof/$label.log")"
   fi
  done
 done
fi

source="$d/fixtures/utf8-rune-codec"
oracle="$d/oracle/utf8-rune-codec"
(cd "$source"; go test -p 1 -count=1 -buildvcs=false -v .) >"$w/proof/go-tests"
for name in TestLastRuneWidths TestEncodeLiveView; do grep -Fq -- "--- PASS: $name " "$w/proof/go-tests"; done
tr "$c" "$source" "$w/rust" --tests unit-examples
tr "$c" "$source" "$w/rust-repeat" --tests unit-examples
diff -rq "$w/rust" "$w/rust-repeat"
python3 -I - "$source" "$w/rust" <<'PY'
import hashlib, json, sys
from pathlib import Path
src,out=map(Path,sys.argv[1:])
files=json.loads((out/'go2rust-manifest.json').read_text())['files']
assert {x['go'] for x in files}=={'codec.go','codec_test.go'},files
for x in files:
 assert x['sha256']==hashlib.sha256((src/x['go']).read_bytes()).hexdigest()
assert {'unicode/utf8.DecodeLastRuneInString','unicode/utf8.DecodeLastRune','unicode/utf8.EncodeRune'} <= set(json.loads((out/'go2rust-stdlib-adapters.json').read_text())['provided'])
rust=(out/'src/go_utf8_rune.rs').read_text()
for term in ['saturating_sub(4)', '.rposition(', 'raw_rune(', '.with_values(', '.encode_utf8(', '.write_prefix(']:
 assert term in rust,term
assert rust.index('assert!(raw.len()') < rust.index('dst.write_prefix(')
assert (out/'src/ported/codec.rs').read_text().count('::go_utf8_rune::')==7
PY
cp -R "$source" "$w/oracle-go"
mkdir -p "$w/oracle-go/cmd/probe" "$w/rust/src/bin"
cp "$oracle/main.go.in" "$w/oracle-go/cmd/probe/main.go"
(cd "$w/oracle-go"; go build -p 1 -buildvcs=false -o "$w/goprobe" ./cmd/probe)
g=$(basename "$(dirname "$(grep -l '/ported/codec.rs' "$w/rust"/src/groups/*/mod.rs)")")
[[ "$g" =~ ^p_[0-9a-f]+$ ]]
sed "s/@MODULE@/$g/g" "$oracle/main.rs.in" >"$w/rust/src/bin/probe.rs"
python3 -I "$oracle/cases.py" >"$w/tape"
test "$(wc -l <"$w/tape")" = 72257
"$w/goprobe" <"$w/tape" >"$w/proof/results-go"
test "$(wc -l <"$w/proof/results-go")" = 72257
test "$(grep -cE '^0 true 1011121314151617$' "$w/proof/results-go")" -gt 1000
for level in debug release; do
 opts=(); if [[ "$level" == release ]]; then opts=(--release); fi
 native "$w/rust" test --offline --locked --lib "${opts[@]}" >"$w/proof/native-$level.log" 2>&1 ||
  { cat "$w/proof/native-$level.log" >&2; exit 1; }
 grep -Fq '2 passed; 0 failed; 0 ignored' "$w/proof/native-$level.log"
 native "$w/rust" run --offline --locked --quiet --bin probe "${opts[@]}" <"$w/tape" >"$w/proof/results-$level"
 cmp "$w/proof/results-go" "$w/proof/results-$level"
done

mkdir "$w/scope"
printf 'module example.invalid/utf8-rune-scope\n\ngo 1.26.0\n' >"$w/scope/go.mod"
target() { tr "$c" "$w/scope" "$w/$1" --tests omit "${@:2}"; }
refuse() {
 local name=$1 reason=$2 code=0
 (cd "$w/scope"; go build -p 1 -buildvcs=false .)
 target "refused-$name" >"$w/proof/$name.log" 2>&1 || code=$?
 if [[ "$code" != 2 || -e "$w/refused-$name" || -L "$w/refused-$name" ]] ||
    ! grep -Fq -- "$reason" "$w/proof/$name.log"; then
  cat "$w/proof/$name.log" >&2; exit 1
 fi
}
cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
func Last(s string) (rune,int) { return utf8.DecodeLastRuneInString(s) }
GO
target only-string
test ! -e "$w/only-string/src/go_slice.rs"
native "$w/only-string" check --offline --locked >"$w/proof/only-string.log" 2>&1
cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
func Encode(b []byte,r rune) int { return utf8.EncodeRune(b,r) }
GO
target only-encode
if grep -Fq 'fn raw_rune' "$w/only-encode/src/go_string.rs"; then exit 1; fi
native "$w/only-encode" check --offline --locked >"$w/proof/only-encode.log" 2>&1

cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
type B []byte
func Last(b B) (rune,int) { return utf8.DecodeLastRune(b) }
GO
refuse named-read 'UTF-8 rune codec requires an unnamed []byte argument or nil'
cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
type B []byte
func Write(b B,r rune) int { return utf8.EncodeRune(b,r) }
GO
refuse named-write 'UTF-8 rune codec requires an unnamed []byte argument or nil'
cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
func Last(s string,k int) (rune,int) { return utf8.DecodeLastRune([]byte(s)[:k]) }
GO
refuse cap-view 'unmodeled slice capacity in a graph using UTF-8 rune codec adapters'

# A direct EncodeRune call can mutate the destination before Go reaches
# a competing divide trap. Rust's eager left operand would panic before
# the write. Check real Go execution and require the exact graph refusal.
cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
func F(b []byte, k int) int { return 10/k + utf8.EncodeRune(b, 65) }
GO
refuse encode-sibling-order 'UTF-8 rune codec graph mixes calls with potentially trapping operands'
grep -Fxq '{"code":"unsupported","path":"sample.go","line":3,"column":38,"detail":"UTF-8 rune codec graph mixes calls with potentially trapping operands"}' \
 "$w/proof/encode-sibling-order.log"
cat >"$w/scope/sample_test.go" <<'GO'
package scope

import (
	"runtime"
	"strings"
	"testing"
)

func TestEncodeBeforeDivide(t *testing.T) {
	b := []byte{0}
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		F(b, 0)
	}()
	trap, ok := recovered.(runtime.Error)
	if !ok || !strings.Contains(trap.Error(), "integer divide by zero") {
		t.Fatalf("expected integer divide panic, got %v", recovered)
	}
	if b[0] != 65 {
		t.Fatalf("expected EncodeRune to commit byte 65 before the divide panic, got %d", b[0])
	}
	t.Logf("EncodeRune committed byte %d before the divide panic", b[0])
}
GO
(cd "$w/scope"; go test -p 1 -count=1 -buildvcs=false -v -run '^TestEncodeBeforeDivide$' .) \
 >"$w/proof/encode-sibling-go.log"
grep -Fq 'EncodeRune committed byte 65 before the divide panic' "$w/proof/encode-sibling-go.log"
grep -Fq -- '--- PASS: TestEncodeBeforeDivide ' "$w/proof/encode-sibling-go.log"
cp "$w/scope/sample.go" "$w/proof/encode-sibling-source.go"
cp "$w/scope/sample_test.go" "$w/proof/encode-sibling-oracle_test.go"
rm "$w/scope/sample_test.go"

cat >"$w/scope/sample.go" <<'GO'
package scope
import "unicode/utf8"
func Scalar() rune { return utf8.RuneError }
GO
target dormant
test ! -e "$w/dormant/src/go_utf8_rune.rs"
if [[ -n "$old" ]]; then
 tr "$old" "$w/scope" "$w/old-dormant" --tests omit
 diff -rq "$w/old-dormant" "$w/dormant"
fi

echo 'PASS: 72,257 suffix/encode ABI records in both Go-free profiles; two original fixture tests per profile; direct nil, malformed widths, live writes, 4 atomic negatives including EncodeRune/write-before-panic, inactive stability'
if [[ -n "${UTF8_RUNE_REPLAY_OUT:-}" ]]; then
 out=$(realpath -m "$UTF8_RUNE_REPLAY_OUT")
 mkdir "$out"
 mkdir -p "$out"/{rust,go,proof}
 cp -a "$w/rust"/{Cargo.lock,Cargo.toml,src,go2rust-*} "$out/rust/"
 cp -a "$source/." "$out/go/"
 cp "$w/tape" "$out/"
 cp -a "$w/proof/." "$out/proof/"
 for work in "$w"/match-*; do if [[ -d "$work" ]]; then cp -a "$work" "$out/"; fi; done
fi
