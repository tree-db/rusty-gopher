#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{positive,negative,tools,home}
for lane in positive negative; do
  printf 'module example.invalid/named-slice-header\n\ngo 1.26.3\n' >"$w/$lane/go.mod"
done
cat >"$w/positive/main.go" <<'GO'
package main

type tape []int

func (a tape) Length() int { return (len)((a)) }

type lengthView interface{ Length() int }

func once(a tape) tape {
    println("receiver once")
    return a
}

func main() {
    s := tape{3, 5, 7}
    var boxed lengthView = s
    s = s[:1]
    var empty tape
    var boxedNil lengthView = empty
    saved := boxed.Length()
    zeros := boxedNil.Length()
    direct := tape.Length(once(s))
    addressed := (*tape).Length(&s)
    println(saved, direct, addressed, boxedNil == nil, zeros)
}
GO
(cd "$w/positive"; go build -p 1 -o "$w/native" .)
"$w/native" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
printf 'receiver once\n3 1 1 false 0\n' | cmp - "$w/go.stderr"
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
  printf 'matched boxed named slice header in %s: native Go status and raw streams\n' "$profile"
done

cat >"$w/negative/main.go" <<'GO'
package main

type tape []int
func (a tape) Length() int { return len(a) + 1 }
type lengthView interface{ Length() int }

func main() {
    var boxed lengthView = tape{3,5,7}
    println(boxed.Length())
}
GO
(cd "$w/negative"; go build -p 1 -o "$w/negative-go" .)
status=0
"$cli" translate --source "$w/negative" --package . --tests omit --out "$w/rust-negative" \
  >"$w/negative.stdout" 2>"$w/negative.stderr" || status=$?
[[ "$status" == 2 && ! -e "$w/rust-negative" ]]
grep -Fq '"code":"unsupported"' "$w/negative.stderr"
grep -Fq 'scalar interface boxing requires an exact supported struct pointer' "$w/negative.stderr"
printf 'refused named slice method outside the exact length witness\n'

mkdir "$w/unknown-pointer"
printf 'module example.invalid/unknown-slice-pointer\n\ngo 1.26.3\n' >"$w/unknown-pointer/go.mod"
cat >"$w/unknown-pointer/main.go" <<'GO'
package main

type tape []int
func (a tape) Length() int { return len(a) }

func main() {
    var p *tape
    // Type-check this valid Go call without executing a nil dereference.
    println((*tape).Length(p))
}
GO
(cd "$w/unknown-pointer"; go build -p 1 -o "$w/unknown-go" .)
status=0
"$cli" translate --source "$w/unknown-pointer" --package . --tests omit --out "$w/rust-unknown" \
  >"$w/unknown.stdout" 2>"$w/unknown.stderr" || status=$?
[[ "$status" == 2 && ! -e "$w/rust-unknown" ]]
grep -Fq '"code":"unsupported"' "$w/unknown.stderr"
grep -Fq 'named slice pointer method expression requires the address of a local slice slot' "$w/unknown.stderr"
printf 'refused pointer method expression without a proved addressable header\n'

mkdir "$w/mixed-format"
printf 'module example.invalid/mixed-slice-format\n\ngo 1.26.3\n' >"$w/mixed-format/go.mod"
cat >"$w/mixed-format/main.go" <<'GO'
package main

import "fmt"

type lens interface{ Length() int }

type row struct{ N int }
func (r row) Length() int { return r.N }

type tape []int
func (t tape) Length() int { return len(t) }

func main() {
    var x lens = row{3}
    fmt.Println(x)
    x = tape{5}
    println(x.Length())
}
GO
(cd "$w/mixed-format"; go build -p 1 -o "$w/mixed-format-go" .)
status=0
"$cli" translate --source "$w/mixed-format" --package . --tests omit --out "$w/rust-mixed-format" \
  >"$w/mixed-format.stdout" 2>"$w/mixed-format.stderr" || status=$?
if [[ "$status" != 2 || -e "$w/rust-mixed-format" ]] ||
    ! grep -Fq '"code":"unsupported"' "$w/mixed-format.stderr" ||
    ! grep -Fq 'record-value interface stdout does not dispatch named slice value variants' "$w/mixed-format.stderr"; then
  printf 'unexpected mixed record/slice formatting status %s\n' "$status" >&2
  cat "$w/mixed-format.stderr" >&2
  exit 1
fi
printf 'refused mixed record/slice interface formatting without output\n'
