#!/usr/bin/env bash
# Usage: [HEX_EXAMPLES_CACHE=/path/to/private-cache] ./verify-stock-hex-examples.sh [go2rust]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
w=$(cd -- "$w" && pwd -P)
cleanup() {
 if [[ -d "$w/go" && ! -L "$w/go" ]]; then find -P "$w/go" -type d -exec chmod u+w -- {} +; fi
 rm -rf -- "$w"
}
trap cleanup EXIT
mkdir -p "$w"/{home,tools,results,tmp}
export HOME="$w/home" XDG_CONFIG_HOME="$w/home/config" TMPDIR="$w/tmp"
export GOCACHE=${HEX_EXAMPLES_CACHE:-"$w/go-cache"}
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
gr=$(cd -- "$(go env GOROOT)" && pwd -P)
test "$gr" != /
phys(){
 [[ -d "$1" && ! -L "$1" && "$(cd -- "$1" && pwd -P)" = "$1" ]]
}
phys "$gr/src/encoding/hex"
(cd "$gr/src"; sha256sum -c "$d/oracle/stock-hex/SHA256SUMS")
selected=(ExampleEncode ExampleDecode ExampleDecodeString ExampleDump ExampleEncodeToString)
printf '%s\n' "${selected[@]}" | LC_ALL=C sort >"$w/results/selected"
printf '%s\n' "${selected[@]}" ExampleDumper | LC_ALL=C sort >"$w/results/all"
(cd "$gr/src"; go test -p 1 -count=1 -buildvcs=false -run '^Example' -v encoding/hex) >"$w/results/original-all-go"
list_go(){
 sed -n 's/^--- PASS: \(Example[^ ]*\) .*$/\1/p' "$1" | LC_ALL=C sort
}
list_go "$w/results/original-all-go" | cmp - "$w/results/all"

# Only remove the internal test file from the physical PRIVATE view. The
# native witness claims these exact external example roots, not the full
# original test graph. Nothing in the installed toolchain is written.
cp -a --reflink=auto -- "$gr" "$w/go"
for dir in "$w/go" "$w/go/src" "$w/go/src/encoding" "$w/go/src/encoding/hex"; do phys "$dir"; done
find -P "$w/go" -type d -exec chmod u+w -- {} +
for f in hex.go hex_test.go example_test.go; do
 a="$w/go/src/encoding/hex/$f"
 [[ -f "$a" && ! -L "$a" ]]
 cmp "$gr/src/encoding/hex/$f" "$a"
done
mv -T -- "$w/go/src/encoding/hex/hex_test.go" "$w/hex_test.go.unselected"
cmp "$gr/src/encoding/hex/hex_test.go" "$w/hex_test.go.unselected"
pattern=$(IFS='|'; echo "^(${selected[*]})$")
(cd "$w/go/src"; GOROOT="$w/go" go test -p 1 -count=1 -buildvcs=false -run "$pattern" -v encoding/hex) >"$w/results/selected-go"
list_go "$w/results/selected-go" | cmp - "$w/results/selected"
pick=()
for x in "${selected[@]}"; do pick+=(--example-root "$x"); done
stock(){ GOROOT="$w/go" "$c" translate --source "$w/go/src" --package ./encoding/hex --stock-stdlib --tests examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none "$@"; }
stock "${pick[@]}" --out "$w/rust"
stock "${pick[@]}" --out "$w/repeat"
diff -rq "$w/rust" "$w/repeat"
# Keeping the historical five-root snapshot does not exclude the
# newly supported sixth Example from ordinary all-example selection.
stock --out "$w/unscoped" >"$w/results/unscoped.log" 2>&1
python3 -I - "$w/unscoped/go2rust-test-selection.json" "$w/results/all" <<'PYALL'
import json,pathlib,sys
plan=json.loads(pathlib.Path(sys.argv[1]).read_text())
want=pathlib.Path(sys.argv[2]).read_text().splitlines()
assert sorted(r['name'] for r in plan['roots'] if r['selected'])==want
assert not [r for r in plan['roots'] if not r['selected']]
PYALL
if [[ -d "$d/generated/go-stock-hex-selected-examples" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-hex-selected-examples" "$w/rust"
fi
cmp "$d/generated/go-stock-hex/src/ported/encoding/hex/hex.rs" "$w/rust/src/ported/encoding/hex/hex.rs"
(cd "$gr/src"; sha256sum -c "$d/oracle/stock-hex/SHA256SUMS")
python3 -I - "$w" "$gr/src" <<'PY'
import hashlib,json,pathlib,sys
w,g=map(pathlib.Path,sys.argv[1:])
r=w/"rust"
src=json.loads((r/"go2rust-manifest.json").read_text())["files"]
want={"encoding/hex/hex.go":"production","encoding/hex/example_test.go":"test"}
assert len(src)==2 and {row["go"]:row["role"] for row in src}==want, src
for row in src:
    path=row["go"]
    assert row["rust"]=="src/ported/"+path.removesuffix(".go")+".rs"
    assert (r/row["rust"]).is_file()
    assert row["sha256"]==hashlib.sha256((g/path).read_bytes()).hexdigest()
sel=json.loads((r/"go2rust-test-selection.json").read_text())
assert sel["mode"]=="examples" and sel["package"]=="encoding/hex"
expect=set((w/"results/selected").read_text().splitlines())
assert len(sel["roots"])==6 and {x["name"] for x in sel["roots"] if x["selected"]}==expect
skipped=[x for x in sel["roots"] if not x["selected"]]
assert len(skipped)==1 and skipped[0]["name"]=="ExampleDumper" and "--example-root" in skipped[0]["reason"]
PY
if [[ -n ${HEX_EXAMPLES_ARCHIVE:-} ]]; then
 mkdir -- "$HEX_EXAMPLES_ARCHIVE"
 cp -a -- "$w/rust/." "$HEX_EXAMPLES_ARCHIVE/"
fi

# The log adapter intentionally reports a failed native example, never a
# successful output match or a process exit that could kill unrelated tests.
mkdir "$w/fixture"
printf 'module example.org/stdout-roots\ngo 1.26.0\n' >"$w/fixture/go.mod"
cat >"$w/fixture/main.go" <<'GO'
package stdout

func Value() string { return "hello" }
GO
cat >"$w/fixture/example_test.go" <<'GO'
package stdout_test

import (
	"errors"
	"fmt"
	"log"
	"testing"
	"example.org/stdout-roots"
)

func TestOrdinary(t *testing.T) { t.Error("unselected unit ran") }

func ExampleFatal() {
	log.Fatal(errors.New("chosen-failure"))
	fmt.Println("this is never reached")
	// Output:
	// this is never reached
}

func ExampleValue() {
	fmt.Println(stdout.Value())
	// Output:
	// hello
}

func ExampleValue_refs() {
	ExampleValue()
	// Output:
	// hello
}
GO
if (cd "$w/fixture"; go test -p 1 -count=1 -buildvcs=false -run '^ExampleFatal$' .) >"$w/results/fatal-go.log" 2>&1; then exit 1; fi
grep -Fq 'chosen-failure' "$w/results/fatal-go.log"
fixture(){ "$c" translate --source "$w/fixture" --package . --postprocess none "$@"; }
fixture --tests examples --example-root ExampleValue --example-root ExampleFatal --out "$w/fixture-rust"
refuse(){
 local label=$1 needle=$2; shift 2
 local rc=0
 fixture "$@" --out "$w/$label" >"$w/results/$label.log" 2>&1 || rc=$?
 test "$rc" = 2; test ! -e "$w/$label"
 grep -Fq -- "$needle" "$w/results/$label.log" || { cat "$w/results/$label.log" >&2; exit 1; }
}
refuse missing 'not a runnable stdout Example' --tests examples --example-root ExampleMissing
refuse duplicate 'duplicate requested Example' --tests examples --example-root ExampleValue --example-root ExampleValue
refuse reference 'retained code references skipped test root ExampleValue' --tests examples --example-root ExampleValue_refs
refuse wrong-mode '--example-root requires --tests examples' --tests omit --example-root ExampleValue
cat >"$w/fixture/defer_test.go" <<'GO'
package stdout_test

import ("errors"; "fmt"; "log")

func ExampleDeferred() {
	defer fmt.Println("this must not unwind")
	log.Fatal(errors.New("early exit"))
	// Output:
	// missing
}
GO
refuse keeps-defer 'log.Fatal example failure cannot unwind a Go defer' --tests examples --example-root ExampleDeferred
rm -- "$w/fixture/defer_test.go"
cat >"$w/fixture/init_test.go" <<'GO'
package stdout

func init() {} // must not disappear just because only examples were requested
GO
refuse keeps-init 'package init not emitted' --tests examples --example-root ExampleValue
rm -rf -- "$w/fixture"

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native(){
 (cd "$w/$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native rust test --locked --offline "${args[@]}" -- --list >"$w/results/stock-$mode-list"
 sed -n 's/^.*::g_\(Example[^:]*\): test$/\1/p' "$w/results/stock-$mode-list" | LC_ALL=C sort | cmp - "$w/results/selected"
 native rust test --locked --offline "${args[@]}" -- --test-threads=1 >"$w/results/stock-$mode"
 grep -Fq '5 passed; 0 failed' "$w/results/stock-$mode"
 if native fixture-rust test --locked --offline "${args[@]}" -- --test-threads=1 >"$w/results/fatal-$mode" 2>&1; then exit 1; fi
 grep -Fq 'Go Example called log.Fatal: chosen-failure' "$w/results/fatal-$mode"
 grep -Fq '1 passed; 1 failed' "$w/results/fatal-$mode"
done
if [[ -n ${HEX_EXAMPLES_REPLAY_OUT:-} ]]; then
 mkdir -- "$HEX_EXAMPLES_REPLAY_OUT"
 cp -a -- "$w/results/." "$HEX_EXAMPLES_REPLAY_OUT/"
fi
echo 'PASS: five unchanged stock Hex stdout examples and explicit root receipts; Go and Go-free Rust debug/release; no complete test-suite claim'
