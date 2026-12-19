#!/usr/bin/env bash
# Candidate-only replay. This does not claim the unchanged Enums lesson.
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
source_at() {
 mkdir "$w/$1"
 printf 'module example.invalid/table/%s\n\ngo 1.26.3\n' "$1" >"$w/$1/go.mod"
}
translate() {
 timeout 45s "$compiler" translate --source "$w/$1" --package . --tests omit --postprocess none --out "$w/$1-rust"
}
source_at accepted
cat >"$w/accepted/main.go" <<'GO'
package main

import "fmt"

type Kind int
type Bits uint64

const (
 sample Kind = iota - 1
 blank
 other
)

var names = map[Kind]string{sample:"raw\x00\xff", blank:"", other:"last"}
var unsigned = map[Bits]string{0:"low", ^Bits(0):"high"}

func name(k Kind) (string, bool) {
 v, found := (names)[k]
 return v, found
}

func key(k Kind) Kind { fmt.Println("observe key"); return k }

func main() {
 fmt.Println((names)[sample])
 found, yes := name(blank)
 fmt.Println(found, yes)
 absent, no := name(99)
 fmt.Println(absent, no)
 fmt.Println(names[key(other)])
 fmt.Println(unsigned[^Bits(0)])
 names := map[Kind]string{other:"shadow"}
 fmt.Println(names[other])
 fmt.Println(peer())
}
GO
cat >"$w/accepted/peer.go" <<'GO'
package main

func peer() string {
 unsigned := "cross-leaf"
 return unsigned
}
GO
(cd "$w/accepted"; timeout 45s go run -p 1 -buildvcs=false .) >"$w/go.stdout" 2>"$w/go.stderr"
[[ ! -s "$w/go.stderr" ]]
python3 -I - "$w/go.stdout" <<'PY'
from pathlib import Path
import sys
want = b"raw\x00\xff\n true\n false\nobserve key\nlast\nhigh\nshadow\ncross-leaf\n"
if Path(sys.argv[1]).read_bytes() != want:
    raise SystemExit("unexpected native Go control")
PY
translate accepted
python3 -I - "$w/accepted-rust" <<'PYTHON'
from pathlib import Path
import sys
root = Path(sys.argv[1]) / "src"
leaf = (root / "ported/main.rs").read_text()
peer = (root / "ported/peer.rs").read_text()
groups = "".join(g.read_text() for g in (root / "groups").glob("*/mod.rs"))
want = [
    "static _g_static_nominal_string_map_g_names:" in leaf,
    "_g_static_nominal_string_map_g_names as g_names" in groups,
    "static g_unsigned:" in leaf,
    "_g_static_nominal_string_map_g_unsigned" not in leaf + groups,
    "let mut g_names:" in leaf,
    "let mut g_unsigned:" in peer,
]
if not all(want):
    raise SystemExit("bad leaf/reexport or cross-leaf names")
PYTHON
rm -rf -- "$w/accepted"
for profile in debug release; do
  flags=()
  if [[ $profile == release ]]; then flags+=(--release); fi
  (cd "$w/accepted-rust"; timeout 45s env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --offline --locked --quiet "${flags[@]}") >"$w/$profile.stdout" 2>"$w/$profile.stderr"
  cmp "$w/go.stdout" "$w/$profile.stdout"
  cmp "$w/go.stderr" "$w/$profile.stderr"
  rm -rf -- "$w/accepted-rust/target"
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
scenario() {
 source_at "$1"
 printf 'package main\nimport "fmt"\ntype K int\nvar labels = map[K]string{1:"one"}\nfunc lookup(k K) string { return labels[k] }\n' >"$w/$1/main.go"
 cat >>"$w/$1/main.go"
}
scenario alias <<'GO'
func main(){ alias := labels; alias[1] = "changed"; fmt.Println(lookup(1)) }
GO
refuse alias 'static global maps support range only'
scenario directstore <<'GO'
func main(){ (labels)[1] = "changed"; fmt.Println(lookup(1)) }
GO
refuse directstore 'static global maps support range only'
scenario rangestore <<'GO'
func main(){ for _, (labels)[1] = range []string{"changed"} {}; fmt.Println(lookup(1)) }
GO
refuse rangestore 'static global maps support range only'
scenario longrange <<'GO'
func main(){ for k := range labels { fmt.Println(lookup(k)) } }
GO
refuse longrange 'static global maps support range only'
scenario grouped <<'GO'
func main(){ s := lookup(1); fmt.Println((len)(s)) }
GO
refuse grouped 'parenthesized builtin is not lowered with private nominal integer string map lookup: len'
scenario cap <<'GO'
//go:noinline
func fromInput(s string) byte { b := []byte(s); b[0] = 7; return b[:4][3] + b[0] }
func main(){ fmt.Println(fromInput(lookup(1))) }
GO
refuse cap 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
scenario trap <<'GO'
func effect() string { fmt.Println("observe"); return lookup(1) }
func count(d int) string { return "x"[3/d:]+effect() }
func main(){ fmt.Println(count(1)) }
GO
refuse trap 'mixes calls with potentially trapping operands'
printf '%s\n' 'PASS: nominal integer literal lookup raw/default/miss/value/alias/order, including seven valid-Go no-output refusals.'
