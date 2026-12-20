#!/usr/bin/env bash
# Usage: verify-json-v2-record.sh GO2RUST PINNED_GOBYEXAMPLE_CHECKOUT FRESH_OUTPUT
# Run with stock Go 1.26.3 and Rust 1.93.1 on PATH. No download or Cargo dependency.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST PINNED_GOBYEXAMPLE_CHECKOUT FRESH_OUTPUT" >&2; exit 2; }
cli=$(realpath "$1")
upstream=$(realpath "$2")
mkdir -- "$3"
w=$(realpath "$3")
mkdir "$w"/{witness,projection,upstream,results,tools,tmp}
triple='go version go1.26.3 linux/amd64'
[[ $(go version) == "$triple" && $(rustc --version) == 'rustc 1.93.1 '* ]]
go=$(command -v go)
rust=$(rustc --print sysroot)/bin/rustc
for b in cc gcc as ld; do ln -s "$(command -v "$b")" "$w/tools/$b"; done
native=(env -i "PATH=$w/tools" "HOME=$w" "TMPDIR=$w/tmp" "LC_ALL=C.UTF-8")
export GOENV=off GOFLAGS= GOWORK=off GOEXPERIMENT=jsonv2 GOTOOLCHAIN=local
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
export GOMAXPROCS=2 TMPDIR="$w/tmp"
unset GOCACHEPROG GOCOMPILEDEBUG
test -x "$cli"
pin=0383d41ee84bd75e07cd5603944af1613477f421
git --no-replace-objects -C "$upstream" show "$pin:examples/json/json.go" >"$w/upstream/main.go"
[[ $(sha256sum "$w/upstream/main.go" | cut -d' ' -f1) == 2fc7c85f636a5f22d5480a7bc36262db6891d56890ea257470a8789afdb460a7 ]]
sha256sum "$cli" >"$w/results/compiler.sha256"
printf 'module example.invalid/jsonrecord\n\ngo 1.26.3\n' > "$w/witness/go.mod"
cp "$w/witness/go.mod" "$w/upstream/go.mod"
cp "$w/witness/go.mod" "$w/projection/go.mod"
cat > "$w/witness/main.go" <<'WITNESS'
package main

import (
	"fmt"
	json "encoding/json/v2"
)

type plain struct {
	Page int
	Fruits []string
}

type tagged struct {
	Page int `json:"page"`
	Good bool `json:"ok"`
	Note string `json:"note"`
	Fruits []string `json:"fruits"`
	ignored string
}

func run(n int, good bool, note string, parts []string) {
	a := &plain{Page: n, Fruits: parts}
	x, _ := json.Marshal(a)
	fmt.Println(string(x))
	b := &tagged{Page: n, Good: good, Note: note, Fruits: parts, ignored: "not exported"}
	y, _ := json.Marshal(b)
	fmt.Println(string(y))
}

func main() {
	run(-12, true, "表<&>\n\t\"", []string{"café", "😀", "b\\\"" })
	run(0, false, "", nil)
	run(3, true, "yes", []string{"ok", "\xff", "stop"})
	run(4, false, "\xff", []string{"untouched"})
	var p *plain
	x, _ := json.Marshal(p)
	fmt.Println(string(x))
}
WITNESS
# Keep the two unchanged declarations plus exactly the two original
# record-Marshal blocks. The SHA check below prevents a silent scope drift.
python3 - "$w" <<'PY'
import pathlib, sys
p=pathlib.Path(sys.argv[1])
s=(p/"upstream/main.go").read_text()
a=s[s.index("type response1"):s.index("func main()")]
b=s[s.index("\tres1D :="):s.index("\n\t// Now let's")]
v='package main\n\nimport (\n\t"encoding/json/v2"\n\t"fmt"\n)\n\n'+a+'func main() {\n'+b+'\n}\n'
(p/"projection/main.go").write_text(v)
PY
[[ $(sha256sum "$w/projection/main.go" | cut -d' ' -f1) == ca5d9b8b630cd406c70bb9cef75f8783506a363140a314b78edf2b3429590476 ]]
native_go() {
  local sample=$1
  (cd "$w/$sample" && "$go" build -p 2 -trimpath -buildvcs=false -o "$w/$sample.go-bin" .)
  "${native[@]}" "$w/$sample.go-bin" >"$w/results/$sample.go.stdout" 2>"$w/results/$sample.go.stderr"
}
translate() {
  "$cli" translate --source "$1" --package . --tests omit --postprocess none --out "$2"
}
native_go upstream
[[ $(wc -l < "$w/results/upstream.go.stdout") == 15 ]]
for sample in witness projection; do
  native_go "$sample"
  translate "$w/$sample" "$w/$sample.generated"
  for profile in debug release; do
    opt=(-C opt-level=0 -C debug-assertions=yes -C overflow-checks=yes)
    [[ $profile == debug ]] || opt=(-C opt-level=3 -C debug-assertions=no -C overflow-checks=no)
    "${native[@]}" "$rust" --edition 2021 -Awarnings "${opt[@]}" "$w/$sample.generated/src/main.rs" -o "$w/$sample.$profile-bin"
    "${native[@]}" "$w/$sample.$profile-bin" >"$w/results/$sample.$profile.stdout" 2>"$w/results/$sample.$profile.stderr"
    cmp "$w/results/$sample.go.stdout" "$w/results/$sample.$profile.stdout"
    cmp "$w/results/$sample.go.stderr" "$w/results/$sample.$profile.stderr"
  done
done
[[ $(sha256sum "$w/results/witness.go.stdout" | cut -d' ' -f1) == f88f99ea146f299d0873ac837c1b23f49ba6dd2ad8b1f2137a2ce10671a3fb54 ]]
[[ $(sha256sum "$w/results/projection.go.stdout" | cut -d' ' -f1) == 0a6ad7e1264ff4cf68105fc8f552a42c6c1b3833ba7359b7df68aad4cb2e5b0d ]]
python3 - "$w" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
orig=(p/"projection/main.go").read_text()
mod=(p/"projection/go.mod").read_bytes()
changes={
 "tag-option": ('`json:"page"`','`json:"page,omitzero"`'),
 "tag-duplicate": ('`json:"fruits"`','`json:"page"`'),
 "custom-method": ('func main() {','func (*response2) MarshalJSON() ([]byte,error){ return []byte("null"),nil }\n\nfunc main() {'),
 "use-byte-result": ("fmt.Println(string(res2B))","fmt.Println(len(res2B))"),
 "observable-error": ("res2B, _ := json.Marshal(res2D)","res2B, err := json.Marshal(res2D); if err != nil { panic(err) }"),
}
for key,(a,b) in changes.items():
 assert orig.count(a)==1, key
 d=p/key
 d.mkdir()
 (d/"go.mod").write_bytes(mod)
 (d/"main.go").write_text(orig.replace(a,b))
recursive = '''package main

import (
    "fmt"
    "encoding/json/v2"
)

type node struct {
    Value int
    next *node
}

func main() {
    value := &node{Value: 1}
    out, _ := json.Marshal(value)
    fmt.Println(string(out))
}
'''
for key,body in (
    ("private-self-edge", recursive),
    ("private-self-edge-alias", recursive.replace("type node struct", "type link = *node\n\ntype node struct").replace("next *node", "next link")),
):
 d=p/key
 d.mkdir()
 (d/"go.mod").write_bytes(mod)
 (d/"main.go").write_text(body)
PY
for sample in tag-option tag-duplicate custom-method use-byte-result observable-error private-self-edge private-self-edge-alias; do
  native_go "$sample"
done
for sample in private-self-edge private-self-edge-alias; do
  printf '{"Value":1}\n' | cmp - "$w/results/$sample.go.stdout"
  test ! -s "$w/results/$sample.go.stderr"
done
for sample in tag-option tag-duplicate custom-method use-byte-result observable-error private-self-edge private-self-edge-alias upstream default-go; do
  exp=jsonv2
  src="$w/$sample"
  if [[ $sample == default-go ]]; then exp=; src="$w/projection"; fi
  set +e
  GOEXPERIMENT="$exp" translate "$src" "$w/$sample.refused" >"$w/results/$sample.refusal.stdout" 2>"$w/results/$sample.refusal.stderr"
  rc=$?
  set -e
  [[ $rc == 2 && ! -e "$w/$sample.refused" ]]
  if [[ $sample == default-go ]]; then
    grep -Fq "build constraints exclude all Go files" "$w/results/$sample.refusal.stderr"
  else
    grep -Fq "unsupported import encoding/json/v2" "$w/results/$sample.refusal.stderr"
  fi
done
sha256sum "$w"/results/{projection,witness}.*.stdout
printf '11 exact record oracle rows (9 live, 2 projected); 9 atomic refusals (7 controls, profile off, untouched tutorial).\n'

