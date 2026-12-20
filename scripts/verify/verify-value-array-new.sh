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
mod() { printf 'module example.invalid/valuearraynew\n\ngo 1.26.3\n' >"$1/go.mod"; }
mod "$w/positive"
cat >"$w/positive/main.go" <<'GO'
package main

func makeValue() [2]int {
    println("evaluate once")
    return [2]int{31, 37}
}

func observe(a [2]int, n int) int { return a[0] + n }

func touch(p *[2]int) int {
    p[0] = 17
    return 6
}

func main() {
    a := [2]int{4, 5}
    p := new(a)
    q := p
    a[0] = 7
    p[1] = 9
    snapshot := *q
    p[0] = 12
    println(snapshot[0], snapshot[1], q[0], q[1], a[0], a[1])
    i := 1
    println(q[i], (*q)[i])
    println(observe(snapshot, touch(q)))
    fromCall := (new)(makeValue())
    println(fromCall[0], fromCall[1])
}
GO
(cd "$w/positive"; go build -p 1 -trimpath -buildvcs=false -o "$w/native" .)
"$w/native" >"$w/go.stdout" 2>"$w/go.stderr"
test ! -s "$w/go.stdout"
printf '4 9 12 9 7 5\n9 9\n10\nevaluate once\n31 37\n' | cmp - "$w/go.stderr"
"$cli" translate --source "$w/positive" --package . --tests omit --out "$w/rust"
# The plain whole-array copy is the only operation that may snapshot.
[[ $(grep -oF 'snapshot_value()' "$w/rust/src/ported/main.rs" | wc -l) == 1 ]]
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
  printf 'matched array new(value) in %s: native Go status and raw streams\n' "$profile"
done

refuse() {
  local mode=$1 src="$w/$1" status=0
  local detail=${2:-'whole array value read requires a proved non-nil new(value) handle'}
  mkdir "$src"
  mod "$src"
  cat >"$src/main.go"
  (cd "$src"; go build -p 1 -o "$w/$mode-go" .)
  # These valid native programs are build controls, not executed panic probes.
  "$cli" translate --source "$src" --package . --tests omit --out "$w/rust-$mode" \
    >"$w/$mode.stdout" 2>"$w/$mode.stderr" || status=$?
  if [[ "$status" != 2 || -e "$w/rust-$mode" ]] ||
      ! grep -Fq '"code":"unsupported"' "$w/$mode.stderr" ||
      ! grep -Fq -- "$detail" "$w/$mode.stderr"; then
    printf 'unexpected array refusal for %s: translator status %s\n' "$mode" "$status" >&2
    cat "$w/$mode.stderr" >&2
    return 1
  fi
  printf 'refused array snapshot %s without output\n' "$mode"
}
refuse rebound <<'GO'
package main
func main() {
    a := [2]int{3, 5}
    p := new(a)
    p = nil
    v := *p
    println(v[0])
}
GO
refuse unknown <<'GO'
package main
func head(p *[2]int) int {
    v := *p
    return v[0]
}
func main() { println(head(new([2]int{3, 5}))) }
GO
refuse addressed <<'GO'
package main
func main() {
    a := [2]int{3, 5}
    p := new(a)
    v := *p
    println(v[0])
    _ = &p
}
GO

refuse sibling 'array new(value) snapshot mixes with a sibling call' <<'GO'
package main

func observe(a [2]int, n int) int { return a[0] + n }

func touch(p *[2]int) int {
    p[0] = 17
    return 6
}

func main() {
    p := new([2]int{4, 5})
    println(observe(*p, touch(p)))
}
GO
