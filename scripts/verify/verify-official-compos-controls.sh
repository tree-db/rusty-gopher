#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
rustfmt --version
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{source,tools,home}
printf 'module example.invalid/recordidentity\n\ngo 1.26.3\n' >"$w/source/go.mod"
cat >"$w/source/main.go" <<'GO'
package main

type node struct{ int }
func alloc(v int) *node { return &node{v} }
func main() {
    a := alloc(7)
    b := alloc(7)
    alias := a
    var x, y *node
    println(a.int, a == b, a == alias, a != b, x == y, x == a)
}
GO
cat >"$w/source/main_test.go" <<'GO'
package main

import "testing"

func TestPrivateRecordIdentity(t *testing.T) {
    a := alloc(9)
    b := alloc(9)
    alias := a
    var x, y *node
    if a.int != 9 || a == b || a != alias || x != y || x == a {
        t.Fatal("record pointer identity changed")
    }
}
GO
(cd "$w/source"; go test -count=1 -v . >"$w/go-test.log"; go build -o "$w/go-native" .)
grep -Fq -- '--- PASS: TestPrivateRecordIdentity ' "$w/go-test.log"
"$w/go-native" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
printf '7 false true true true false\n' | cmp - "$w/go.stderr"
rm -- "$w/go-native"
# This record is admitted through the default layout, not the scalar-only readable gate.
"$cli" translate --source "$w/source" --package . --tests include --out "$w/rust-default"
status=0
"$cli" translate --source "$w/source" --package . --tests include --rust-layout readable \
  --out "$w/rust-readable" >"$w/readable.stdout" 2>"$w/readable.stderr" || status=$?
[[ "$status" == 2 && ! -e "$w/rust-readable" ]]
grep -Fxq -- '{"code":"rust-layout","path":"main.go","line":3,"column":6,"detail":"readable layout currently supports ordinary builtin scalar statements"}' "$w/readable.stderr"

# Identical Row values distinguish address comparison from value comparison.
mkdir "$w/table"
printf 'module example.invalid/tablerowidentity\n\ngo 1.26.3\n' >"$w/table/go.mod"
cat >"$w/table/main.go" <<'GO'
package main
type Row struct{ Value int }
var Table = []Row{{11}, {11}}
var Other = []Row{{11}}
func row(i int) *Row { return &Table[i] }
func other(i int) *Row { return &Other[i] }
func main() {
    a := row(0)
    b := row(1)
    again := row(0)
    c := other(0)
    heap := &Row{11}
    var n, m *Row
    println(a == b, a == again, a == c, a == heap, a == n, n == m)
}
GO
(cd "$w/table"; go build -o "$w/table-go" .)
"$w/table-go" >"$w/table.stdout" 2>"$w/table.stderr"
test ! -s "$w/table.stdout"
printf 'false true false false false true\n' | cmp - "$w/table.stderr"
"$cli" translate --source "$w/table" --package . --tests omit --out "$w/rust-table"
rm -rf -- "$w/source" "$w/table"
rm -- "$w/table-go"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native=(env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo")
for mode in default table; do
  for profile in debug release; do
    opts=()
    if [[ "$profile" == release ]]; then opts+=(--release); fi
    tag="$w/$mode-$profile"
    golden="$w/go"
    if [[ "$mode" == table ]]; then golden="$w/table"; fi
    (
      cd "$w/rust-$mode"
      "${native[@]}" run --offline --locked --quiet "${opts[@]}" >"$tag.stdout" 2>"$tag.stderr"
      if [[ "$mode" == default ]]; then "${native[@]}" test --offline --locked --quiet "${opts[@]}" >"$tag.test"; fi
    )
    cmp "$golden.stdout" "$tag.stdout"
    cmp "$golden.stderr" "$tag.stderr"
    if [[ "$mode" == default ]]; then grep -Fq -- '1 passed; 0 failed' "$tag.test"; fi
    printf 'matched %s %s: native stdout/stderr\n' "$mode" "$profile"
  done
done

refuse() {
  local name=$1 detail=$2 status=0
  local src="$w/$name" out="$w/$name-rust"
  mkdir "$src"
  printf 'module example.invalid/recordidentity-refuse\n\ngo 1.26.3\n' >"$src/go.mod"
  cat >"$src/main.go"
  (cd "$src"; go build -o "$w/$name-go" .)
  "$w/$name-go" >/dev/null 2>&1
  "$cli" translate --source "$src" --package . --tests omit --out "$out" >"$w/$name.out" 2>"$w/$name.err" || status=$?
  [[ "$status" == 2 && ! -e "$out" ]]
  grep -Fq -- '"code":"unsupported"' "$w/$name.err"
  grep -Fq -- "$detail" "$w/$name.err"
  printf 'refused %s at expected typed boundary\n' "$name"
}
refuse named 'embedded or tagged field' <<'GO'
package main
type scalar int
type node struct{ scalar }
func main() {}
GO
refuse tagged 'embedded or tagged field' <<'GO'
package main
type node struct{ int `wire:"x"` }
func main() {}
GO
refuse zero-size 'pointer comparison is only with nil' <<'GO'
package main
type node struct{}
func main() {
    a := &node{}
    b := &node{}
    println(a == b)
}
GO

# The stock execution uses a nonzero input. Translation must still refuse
# to move an evaluated comparison call past an unchecked sibling operation.
refuse enclosing-order 'record pointer identity in enclosing operands mixes calls with potentially trapping operands' <<'GO'
package main
type item struct{ number int }
func fresh() *item { println("fresh"); return &item{number: 4} }
func check(d int) bool {
    old := &item{number: 4}
    return (8/d > 2) == (old != fresh())
}
func main() { println(check(2)) }
GO

# The scalar-only readable layout must still support private same-package calls.
bash "$(dirname -- "${BASH_SOURCE[0]}")/verify-readable-private-bridge.sh" "$cli"
