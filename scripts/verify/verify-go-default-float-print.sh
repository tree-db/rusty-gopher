#!/usr/bin/env bash
# Requires an already-built candidate and the pinned Go by Example checkout.
set -euo pipefail
[[ $# == 2 ]]
c=$(realpath -e -- "$1")
upstream=$(realpath -e -- "$2")
[[ -x $c ]]
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTC RUSTDOC RUSTFLAGS
[[ $(go env GOVERSION) == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
(
 cd "$upstream"
 sha256sum -c <<'SUM'
184c9425f256879118cb4a155f81d1ba4cd0112bfcbdd3509c8a3da37d0ca80b  examples/values/values.go
d3b6ade3b908390119d598380867844f91805992b2b8285ba52043ac8cecf050  examples/constants/constants.go
SUM
)
module() {
 mkdir "$w/$1"
 printf 'module example.org/floating%s\n\ngo 1.26.3\n' "$1" >"$w/$1/go.mod"
}
replay() {
 local key=$1; shift
 local src="$w/$key" out="$w/rust-$key"
 "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$out" "$@"
 [[ -f $out/go2rust-go-shortest-float-profile.json ]]
 [[ -f $out/LICENSE-Go && -f $out/PATENTS-Go ]]
 cmp "$d/licenses/go-1.26.3/LICENSE" "$out/LICENSE-Go"
 cmp "$d/licenses/go-1.26.3/PATENTS" "$out/PATENTS-Go"
 (cd "$src"; go run .) >"$w/go-$key"
 for mode in debug release; do
   args=(); [[ $mode == debug ]] || args+=(--release)
   PATH="$w/tools" HOME="$w/home" cargo run --offline --locked --quiet "${args[@]}" --manifest-path "$out/Cargo.toml" >"$w/rust-$key-$mode"
   cmp "$w/go-$key" "$w/rust-$key-$mode"
 done
}
refuse() {
 local key=$1 text=$2 rc=0
 "$c" translate --source "$w/$key" --package . --tests omit --postprocess none --out "$w/rust-$key" >"$w/reject-$key" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/rust-$key && ! -L $w/rust-$key ]]
 grep -Fq -- "$text" "$w/reject-$key"
}
for key in values constants edges grouped order selectedtest; do module "$key"; done
cp "$upstream/examples/values/values.go" "$w/values/"
cp "$upstream/examples/constants/constants.go" "$w/constants/"
cp "$d/oracle/go-default-float-print/edges.go.in" "$w/edges/edges.go"
replay values
replay edges
refuse constants 'host math.Sin requires --allow-host-trig'
# This is an opt-in host trig comparison for the one unmodified example,
# not an assertion that Rust host sin matches all values on Go.
if [[ ${VERIFY_CONSTANTS_HOST_TRIG:-0} == 1 ]]; then replay constants --allow-host-trig; fi
cat >"$w/grouped/a_earlier.go" <<'GO'
package main

func earlier(s string) int { return ((len))(s) }
GO
cat >"$w/grouped/z_main.go" <<'GO'
package main

import "fmt"

func main() { fmt.Println(1.25, earlier("z")) }
GO
(cd "$w/grouped"; go test -run '^$' .)
refuse grouped 'parenthesized builtin is not lowered with native default floating stdout formatting: len'
cat >"$w/order/a_earlier.go" <<'GO'
package main
func poke(b []byte) int { b[0] = 7; return 3 }
func earlier(n int, b []byte) int { return 10/n + poke(b) }
GO
cat >"$w/order/a_earlier_test.go" <<'GO'
package main
import "testing"
func TestGoOrder(t *testing.T) {
 b := []byte{0}
 defer func() {
  if v := recover(); v == nil || b[0] != 7 {
   t.Fatalf("panic=%v mutation=%d", v, b[0])
  }
 }()
 earlier(0, b)
}
GO
cat >"$w/order/z_main.go" <<'GO'
package main
import "fmt"
func main() { fmt.Println(1.25) }
GO
(cd "$w/order"; go test -run '^TestGoOrder$' .)
refuse order 'native default floating stdout formatting mixes calls with potentially trapping operands'
# The loader parses selected same-package test files into the ordinary
# package. A type-checked float Println in such a physical file must not
# activate the production fence in an earlier non-test leaf. The selected
# original test still receives exactly its prior unsupported diagnostic.
cat >"$w/selectedtest/a_earlier.go" <<'GO'
package scope
func Earlier(s string) int { return (len)(s) }
GO
cat >"$w/selectedtest/z_float_test.go" <<'GO'
package scope
import ("fmt"; "testing")
func TestSelected(t *testing.T) { fmt.Println(1.25) }
GO
(cd "$w/selectedtest"; go test -run '^TestSelected$' .)
rc=0
"$c" translate --source "$w/selectedtest" --package . --tests unit-examples --postprocess none --out "$w/rust-selectedtest" >"$w/reject-selectedtest" 2>&1 || rc=$?
[[ $rc == 2 && ! -e $w/rust-selectedtest && ! -L $w/rust-selectedtest ]]
grep -Fq 'z_float_test.go' "$w/reject-selectedtest"
grep -Fq 'Go binary64 formatting not lowered' "$w/reject-selectedtest"

if [[ -n ${GO_SHORTEST_FLOAT_ORACLE:-} ]]; then
 module tape
 oracle=$(realpath -e -- "$GO_SHORTEST_FLOAT_ORACLE")
 cp "$d/oracle/go-default-float-print/tape.go.in" "$w/tape/tape.go"
 "$c" translate --source "$w/tape" --package . --tests omit --postprocess none --out "$w/rust-tape"
 group=$(sed -n 's/.* pub mod \(p_[a-f0-9]*\);/\1/p' "$w/rust-tape/src/lib.rs")
 [[ $group =~ ^p_[a-f0-9]+$ ]]
 mkdir "$w/rust-tape/src/bin"
 sed "s/::GROUP::/::$group::/" "$d/oracle/go-default-float-print/drive-tape.rs.in" >"$w/rust-tape/src/bin/replay.rs"
 want=$("$oracle" | awk 'NF==3 { print $3 }' | sha256sum)
 for mode in debug release; do
  flags=(); [[ $mode == debug ]] || flags+=(--release)
  PATH="$w/tools" HOME="$w/home" cargo build --offline --locked --quiet "${flags[@]}" --bin replay --manifest-path "$w/rust-tape/Cargo.toml"
  got=$("$oracle" | PATH="$w/tools" "$w/rust-tape/target/$mode/replay" 2>"$w/tape-$mode-counts" | sha256sum)
  [[ $want == "$got" ]]
  printf '%s: %s %s\n' "$mode" "$(cat "$w/tape-$mode-counts")" "$got"
 done
fi
echo 'Values and edge fixtures: exact Go vs Rust in both profiles; Constants default trig, early grouped/trap calls and selected-test leakage checked'
