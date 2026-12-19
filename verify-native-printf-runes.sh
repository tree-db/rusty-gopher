#!/usr/bin/env bash
# Run only the pinned deterministic lesson and a reviewed scalar-format probe.
set -euo pipefail
[[ $# == 2 || $# == 3 ]] || { echo 'usage: verify-native-printf-runes.sh GO2RUST PINNED_STRINGS_AND_RUNES_GO [EVIDENCE]' >&2; exit 2; }
compiler=$(realpath -e -- "$1")
original=$(realpath -e -- "$2")
evidence=${3:-}
if [[ -n $evidence ]]; then [[ ! -e $evidence && ! -L $evidence ]]; fi
[[ -x "$compiler" ]]
printf '%s  %s\n' 'c368cb6e9c99f57b3a35a9f22730811a653d076c6eac36f3956ff65ac20d1c01' "$original" | sha256sum -c --strict -
[[ $(git hash-object --no-filters -- "$original") == 9501c8a94f1eaff197972e27d3dfe996a89fdcaf ]]
unset GOCACHEPROG GODEBUG GOCOMPILEDEBUG RUSTC RUSTFLAGS CARGO_ENCODED_RUSTFLAGS CARGO_TARGET_DIR CARGO_HOME
# Only use a caller's trusted local Go cache helper when explicitly requested.
# As with GOCACHEPROG, the value may be a command with arguments.
if [[ -n ${RG_NATIVE_PRINTF_GOCACHEPROG:-} ]]; then
  export GOCACHEPROG="$RG_NATIVE_PRINTF_GOCACHEPROG"
fi
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTELEMETRY=off RUSTUP_AUTO_INSTALL=0
[[ $(go env GOVERSION) == go1.26.3 && $(rustc --version | awk '{print $2}') == 1.93.1 ]]
# The transpiler's Unicode formatting table comes from its build-time Go.
[[ $(go version -m "$compiler" | awk 'NR == 1 { version=$NF } END { print version }') == go1.26.3 ]] ||
  { echo 'verifier requires a go2rust binary built with Go 1.26.3' >&2; exit 2; }
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)
for tool in cargo rustc rustdoc; do ln -s "$sys/bin/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 2; fi
module() {
  mkdir "$w/$1"
  printf 'module example.invalid/printf-runes/%s\n\ngo 1.26.3\n' "$1" >"$w/$1/go.mod"
}
translate() { timeout 35s "$compiler" translate --source "$w/$1" --package . --tests omit --postprocess none --out "$w/$1-rust"; }
compare() {
  local name=$1 profile
  local -a flags
  (cd "$w/$name"; timeout 40s go run -p 1 -buildvcs=false .) >"$w/$name-go.stdout" 2>"$w/$name-go.stderr"
  translate "$name"
  [[ -f "$w/$name-rust/src/main.rs" ]]
  if [[ "$name" == release ]]; then cmp "$original" "$w/release/strings-and-runes.go"; fi
  rm -rf -- "$w/$name"
  [[ ! -e "$w/$name" && ! -L "$w/$name" ]]
  for profile in debug release; do
    flags=(); [[ "$profile" == debug ]] || flags+=(--release)
    (cd "$w/$name-rust"; timeout 35s env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-$profile" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet "${flags[@]}") >"$w/$name-$profile.stdout" 2>"$w/$name-$profile.stderr"
    cmp "$w/$name-go.stdout" "$w/$name-$profile.stdout"
    cmp "$w/$name-go.stderr" "$w/$name-$profile.stderr"
    rm -rf -- "$w/target-$profile"
  done
}
module release
cp -- "$original" "$w/release/strings-and-runes.go"
compare release
grep -Fxq 'Len: 18' "$w/release-go.stdout"
grep -Fxq 'Rune count: 6' "$w/release-go.stdout"
module scalar
cat >"$w/scalar/main.go" <<'GO'
package main

import f "fmt"

func effect(label string) int { f.Println(label); return 9 }

func main() {
	f.Printf("%x %x %#U %d %c %s %q %t %%\n", uint8(255), uint64(1<<63), 'ส', -42, 'κ', "x\xff", "x\xff", true)
	f.Printf("codepoints: %c %c %c | %#U %#U %#U\n", -1, 0xD800, uint64(1<<32)+'A', -1, 'κ', '\n')
	f.Printf("%d %d\n", effect("first"), effect("second"))
	f.Printf("no final newline")
}
GO
compare scalar
python3 -I - "$w/scalar-go.stdout" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]).read_bytes()
assert b"ff 8000000000000000 U+0E2A" in p
assert b"x\xff" in p and b'"x\\xff"' in p
assert "codepoints: � � � | U+FFFFFFFFFFFFFFFF U+03BA 'κ' U+000A\n".encode() in p
assert p.endswith(b"\nfirst\nsecond\n9 9\nno final newline")
PY
refuse() {
  local name=$1 why=$2 rc=0
  (cd "$w/$name"; timeout 40s go build -p 1 -buildvcs=false -o "$w/go-valid-$name" .)
  rm -- "$w/go-valid-$name"
  translate "$name" >"$w/$name.diag" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$w/$name-rust" && ! -L "$w/$name-rust" ]] || { cat "$w/$name.diag"; exit 1; }
  python3 -I - "$w/$name.diag" "$why" <<'PY'
import json,sys
from pathlib import Path
r=json.loads(Path(sys.argv[1]).read_text())
assert r['code']=='unsupported' and sys.argv[2] in r['detail'], r
PY
}
module dynamic
cat >"$w/dynamic/main.go" <<'GO'
package main
import "fmt"
func main() { s := "%d"; fmt.Printf(s, 1) }
GO
refuse dynamic 'formatted calls require a constant format'
module defined
cat >"$w/defined/main.go" <<'GO'
package main
import "fmt"
type symbol uint8
func main() { fmt.Printf("%x", symbol(12)) }
GO
refuse defined 'requires exact builtin formatting operands'
module signed
cat >"$w/signed/main.go" <<'GO'
package main
import "fmt"
func main() { fmt.Printf("%x", -1) }
GO
refuse signed '%x requires an exact builtin unsigned integer'
module observed
cat >"$w/observed/main.go" <<'GO'
package main
import "fmt"
func main() { n, e := fmt.Printf("%d", 7); _ = e; fmt.Println(n) }
GO
refuse observed 'nonlocal selector or field/method'
module grouped
cat >"$w/grouped/main.go" <<'GO'
package main
import "fmt"
func main() { s := "abc"; _ = (len)(s); fmt.Printf("%s", s) }
GO
refuse grouped 'parenthesized builtin is not lowered with native literal fmt.Printf stdout: len'
module capacity
cat >"$w/capacity/main.go" <<'GO'
package main
import "fmt"
//go:noinline
func fromInput(s string) byte { b := []byte(s); b[0] = 7; return b[:4][3] + b[0] }
func main() { fmt.Printf("%d", fromInput("abc")) }
GO
refuse capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using native literal fmt.Printf stdout'
module order
cat >"$w/order/main.go" <<'GO'
package main
import "fmt"
func effect() int { fmt.Println("effect"); return 0 }
func later(d int) int { return 3/d + effect() }
func main() { fmt.Printf("%d", later(1)) }
GO
refuse order 'mixes calls with potentially trapping operands'
if [[ -n $evidence ]]; then
  mkdir -- "$evidence"
  cp -a -- "$w/release-rust" "$evidence/generated"
  mkdir -- "$evidence/receipts"
  cp -- "$w/"*.stdout "$w/"*.stderr "$w/"*.diag "$evidence/receipts/"
fi
echo 'PASS: pinned unchanged Strings and Runes; exit stdout/stderr match byte-for-byte in Go-free Rust debug/release; seven valid-Go no-output refusals.'
