#!/usr/bin/env bash
# Source-level feature rehearsal; no unchanged Enums completion claim.
set -euo pipefail
[[ $# == 1 ]] || { echo "usage: $0 EXACT_CANDIDATE_GO2RUST" >&2; exit 2; }
compiler=$(realpath -e -- "$1")
[[ -x $compiler ]]
unset GOCACHEPROG GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
if [[ -n ${RG_ENUM_GOCACHEPROG:-} ]]; then export GOCACHEPROG="$RG_ENUM_GOCACHEPROG"; fi
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 GOEXPERIMENT= GOFLAGS= GOWORK=off CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off GOPROXY=off GOSUMDB=off
[[ $(go env GOVERSION) == go1.26.3 && $(go version -m "$compiler" | awk 'NR == 1 { print $NF }') == go1.26.3 ]]
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/tools" "$w/home"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 2; fi
module() {
 mkdir "$w/$1"
 printf 'module example.invalid/nominal-stdout/%s\n\ngo 1.26.3\n' "$1" >"$w/$1/go.mod"
}
translate() {
 timeout 45s "$compiler" translate --source "$w/$1" --package . --tests omit --postprocess none --out "$w/$1-rust"
}
module good
cat >"$w/good/main.go" <<'GO'
package main

import out "fmt"

type status int
type fixed uint64

var names = map[status]string{-1: "unknown\x00\xff", 2: "ready"}
func (s status) String() string { return names[s] }
func (fixed) String() string { return "fixed" }

func left(x status) status { out.Println("left"); return x }
func right(x fixed) fixed { out.Println("right"); return x }
func middle() string { out.Println("middle"); return "term" }

func main() {
 a := status(-1)
 b := status(2)
 var c fixed = ^fixed(0)
 out.Println(left(a), middle(), right(c), b, 17, false)
 out.Println("absent", status(5))
 // An integer verb or explicit coercion is not custom String() dispatch.
 out.Println(int(b))
}
GO
(cd "$w/good"; timeout 45s go run -p 1 -buildvcs=false .) >"$w/go.stdout" 2>"$w/go.stderr"
[[ ! -s "$w/go.stderr" ]]
python3 -I - "$w/go.stdout" <<'PY'
from pathlib import Path
import sys
want = b"left\nmiddle\nright\nunknown\x00\xff term fixed ready 17 false\nabsent \n2\n"
if Path(sys.argv[1]).read_bytes() != want:
    raise SystemExit("unexpected Go oracle")
PY
translate good
# Code-shape control: all three source calls must occur in the saved
# operand phase, not the format or output phase. Then replay executable.
python3 -I - "$w/good-rust/src/ported/main.rs" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1]).read_text().split("fn g_main", 1)[1]
items = ["_g_nominal_print_arg0 = ", "g_left(", "_g_nominal_print_arg1 = ", "g_middle(",
         "_g_nominal_print_arg2 = ", "g_right(", "_g_nominal_print_arg5 = ",
         "let mut _g_nominal_print_out", "_g_scalar_737461747573_537472696e67(",
         "write_all(&_g_nominal_print_out)"]
positions = [p.index(x) for x in items]
if positions != sorted(positions) or len(set(positions)) != len(items):
    raise SystemExit("bad operand/render order")
PY
rm -rf -- "$w/good"
for profile in debug release; do
  flags=()
  if [[ $profile == release ]]; then flags+=(--release); fi
  (cd "$w/good-rust"; timeout 45s env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet "${flags[@]}") >"$w/$profile.stdout" 2>"$w/$profile.stderr"
  cmp "$w/go.stdout" "$w/$profile.stdout"
  cmp "$w/go.stderr" "$w/$profile.stderr"
  rm -rf -- "$w/good-rust/target"
done
refuse() {
 local name=$1 expected=$2 rc=0
 (cd "$w/$name"; timeout 45s go build -p 1 -buildvcs=false -o "$w/native" .)
 rm -- "$w/native"
 translate "$name" >"$w/$name.diag" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/$name-rust" && ! -L "$w/$name-rust" ]] || { cat "$w/$name.diag" >&2; exit 1; }
 python3 -I - "$w/$name.diag" "$expected" <<'PY'
import json
from pathlib import Path
import sys
d = json.loads(Path(sys.argv[1]).read_text())
if d.get("code") != "unsupported" or sys.argv[2] not in d.get("detail", ""):
    raise SystemExit(f"unexpected refusal: {d}")
PY
}
input() {
 module "$1"
 printf 'package main\nimport "fmt"\ntype V int\n' >"$w/$1/main.go"
 cat >>"$w/$1/main.go"
}
input error <<'GO'
func (V) String() string { return "wrong" }
func (V) Error() string { return "Go chooses this" }
func main() { fmt.Println(V(1)) }
GO
refuse error 'formatting named scalars requires Go fmt method dispatch'
input format <<'GO'
func (V) String() string { return "wrong" }
func main() { fmt.Println(V(1)) }
func (V) Format(f fmt.State, verb rune) { f.Write([]byte("Go chooses this")) }
GO
refuse format 'formatting named scalars requires Go fmt method dispatch'
input unsafe_stringer <<'GO'
func (v V) String() string { fmt.Println("observable effect"); return "text" }
func main() { fmt.Println(V(1)) }
GO
refuse unsafe_stringer 'formatting named scalars requires Go fmt method dispatch'
input panicking_stringer <<'GO'
func (v V) String() string { if v == 1 { panic("Go fmt catches this") }; return "text" }
func main() { fmt.Println(V(1)) }
GO
refuse panicking_stringer 'formatting named scalars requires Go fmt method dispatch'
input observed <<'GO'
func (V) String() string { return "text" }
func main() { n, _ := fmt.Println(V(1)); fmt.Println(n) }
GO
refuse observed 'formatting named scalars requires Go fmt method dispatch'
input grouped <<'GO'
func (V) String() string { return "text" }
func main() { fmt.Println(V(1)); s := "abc"; fmt.Println((len)(s)) }
GO
refuse grouped 'parenthesized builtin is not lowered with native total nominal integer Stringer stdout: len'
input capacity <<'GO'
func (V) String() string { return "text" }
//go:noinline
func byteAt(s string) byte { b := []byte(s); b[0] = 7; return b[:4][3] }
func main() { fmt.Println(V(1), byteAt("abc")) }
GO
refuse capacity 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
input sibling <<'GO'
func (V) String() string { return "text" }
func witness() V { fmt.Println("call"); return 1 }
func main() { x := []string{"x"}; n := 0; fmt.Println(witness(), x[n]) }
GO
refuse sibling 'separate a map, pointer or slice read from sibling calls into separate statements'
printf '%s\n' 'PASS: total named integer Stringer stdout, staging/byte parity, eight valid-Go atomic refusal controls.'
