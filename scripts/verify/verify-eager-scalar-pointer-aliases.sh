#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{positive,tools,home}
mod() { printf 'module example.invalid/eagerscalaraliases\n\ngo 1.26.3\n' >"$1/go.mod"; }
mod "$w/positive"
cat >"$w/positive/a.go" <<'GO'
package main

var secondAlias = alias
var alias = root

func main() {
    *root = 9
    if secondAlias != root || *alias != 9 || *other != 4 {
        panic("scalar package aliases lost")
    }
    (println)(root == alias, root == other, *secondAlias, *other)
}
GO
cat >"$w/positive/z.go" <<'GO'
package main
var root = (new)(4)
var other = new(4)
GO
(cd "$w/positive"; go build -p 1 -trimpath -buildvcs=false -o "$w/native" .)
"$w/native" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
printf 'true false 9 4\n' | cmp - "$w/go.stderr"
"$cli" translate --source "$w/positive" --package . --tests omit --out "$w/rust"
rm -rf -- "$w/positive"
rm -- "$w/native"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for profile in debug release; do
  opts=()
  if [[ "$profile" == release ]]; then opts+=(--release); fi
  (
    cd "$w/rust"
    env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
      "$w/tools/cargo" run --offline --locked --quiet "${opts[@]}" >"$w/$profile.stdout" 2>"$w/$profile.stderr"
  )
  cmp "$w/go.stdout" "$w/$profile.stdout"
  cmp "$w/go.stderr" "$w/$profile.stderr"
  printf 'matched eager scalar pointer aliases in %s: native Go status and raw streams\n' "$profile"
done

refuse() {
  local name=$1 src="$w/$1" status=0
  mkdir "$src"
  mod "$src"
  cat >"$src/main.go"
  (cd "$src"; go build -p 1 -o "$w/$name-go" .)
  "$cli" translate --source "$src" --package . --tests omit --out "$w/rust-$name" \
    >"$w/$name.stdout" 2>"$w/$name.stderr" || status=$?
  [[ "$status" == 2 && ! -e "$w/rust-$name" ]]
  grep -Fq '"code":"unsupported"' "$w/$name.stderr"
  printf 'refused eager package pointer %s without output\n' "$name"
}
refuse rebound <<'GO'
package main
var root = new(4)
var alias = root
func main() { root = new(9); println(*alias) }
GO
refuse dynamic <<'GO'
package main
func input() int { return 4 }
var root = new(input())
var alias = root
func main() { println(*alias) }
GO
