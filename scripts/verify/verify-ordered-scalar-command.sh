#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTRACEBACK=none
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native=(env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings GOTRACEBACK=none "$w/tools/cargo")

fixture() {
  local mode=$1 src="$w/$1"
  mkdir "$src"
  printf 'module example.invalid/ordered-scalar-control\n\ngo 1.26.3\n' >"$src/go.mod"
  {
    cat <<'GO'
package main

var ticks int
var trace string

func tick() int { ticks++; return 0 }
func seen() int { return ticks }

//go:noinline
func before() bool { trace += "left"; return false }

//go:noinline
func after() string { trace += "right"; return "ok" }
GO
    case "$mode" in
      direct) cat <<'GO'
func dormant() int {
    if ticks == 99 { return dormant() }
    return 0
}
GO
        ;;
      indirect) cat <<'GO'
func dormant() int {
    if ticks == 99 { return second() }
    return 0
}
func second() int { return dormant() }
GO
        ;;
      dynamic) cat <<'GO'
func suffix() string { return "" }
func mutate() bool { trace += suffix(); return false }
GO
        ;;
    esac
    cat <<'GO'
func main() {
    if tick() == seen() { panic("integer order") }
    if before() == (after() == "ok") { panic("nested order") }
    if trace != "leftright" { panic("string order") }
GO
    case "$mode" in
      panic) printf '%s\n' '    if trace == "leftright" { panic("expected mixed scalar failure") }';;
      direct|indirect) printf '%s\n' '    if dormant() != 0 { panic("dormant path") }';;
      dynamic) printf '%s\n' '    if mutate() { panic("dynamic path") }';;
      sibling) printf '%s\n' '    if ticks == tick() { panic("sibling path") }';;
    esac
    printf '}\n'
  } >"$src/main.go"
}

for mode in positive panic direct indirect dynamic sibling; do
  fixture "$mode"
  (cd "$w/$mode"; go build -p 1 -trimpath -buildvcs=false -o "$w/$mode.bin" .)
  go_status=0
  "$w/$mode.bin" >"$w/$mode.go.stdout" 2>"$w/$mode.go.stderr" || go_status=$?
  rm -- "$w/$mode.bin"
  test ! -s "$w/$mode.go.stdout"
  if [[ "$mode" == panic ]]; then
    [[ "$go_status" == 2 ]]
    printf 'panic: expected mixed scalar failure\n' | cmp - "$w/$mode.go.stderr"
  else
    [[ "$go_status" == 0 ]]
    test ! -s "$w/$mode.go.stderr"
  fi
  rust="$w/rust-$mode"
  status=0
  "$cli" translate --source "$w/$mode" --package . --tests omit --out "$rust" \
    >"$w/$mode.translate.stdout" 2>"$w/$mode.translate.stderr" || status=$?
  rm -rf -- "$w/$mode"
  case "$mode" in
    positive|panic)
      if [[ "$status" != 0 ]]; then cat "$w/$mode.translate.stderr" >&2; exit 1; fi
      for profile in debug release; do
        opts=()
        if [[ "$profile" == release ]]; then opts+=(--release); fi
        (
          cd "$rust"
          "${native[@]}" build --offline --locked --quiet "${opts[@]}"
        )
        status=0
        env -i PATH="$w/tools" GOTRACEBACK=none "$rust/target/$profile/go2rust-output" \
          >"$w/$mode-$profile.stdout" 2>"$w/$mode-$profile.stderr" || status=$?
        [[ "$status" == "$go_status" ]]
        cmp "$w/$mode.go.stdout" "$w/$mode-$profile.stdout"
        cmp "$w/$mode.go.stderr" "$w/$mode-$profile.stderr"
        printf 'matched mixed scalar %s in %s: exit %s and raw streams\n' "$mode" "$profile" "$status"
      done
      ;;
    direct|indirect|dynamic|sibling)
      [[ "$status" == 2 && ! -e "$rust" ]]
      grep -Fq '"code":"unsupported"' "$w/$mode.translate.stderr"
      if [[ "$mode" == sibling ]]; then
        grep -Fq 'separate mutable package or pointer reads from sibling calls' "$w/$mode.translate.stderr"
      else
        # Refused mixed eligibility leaves ordinary global writes unavailable.
        grep -Fq 'global writes are not lowered' "$w/$mode.translate.stderr"
      fi
      printf 'refused mixed scalar %s without output\n' "$mode"
      ;;
  esac
done
