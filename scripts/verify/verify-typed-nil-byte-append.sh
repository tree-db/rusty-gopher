#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOCACHE="$(go env GOCACHE)" GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT=
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 CARGO_BUILD_JOBS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
c=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
prof=go1.26.3-linux-amd64-v1-heap
flag=-gcflags=all=-d=variablemakethreshold=0
tools="$w/tools"
mkdir -p "$tools" "$w/home" "$w/source"
bin=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$bin/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 1; fi
printf 'module example.invalid/typednilappend\n\ngo 1.26.3\n' >"$w/source/go.mod"
cp -- "$d/oracle/mvcc-units/typed-nil-append.go.in" "$w/source/main.go"
(cd "$w/source"; go run "$flag" .) >"$w/go.tape"
test "$(wc -l <"$w/go.tape")" = 4101
awk 'NR<4101 && $6!="true" {bad=1} END {exit bad}' "$w/go.tape"
grep -Fxq '0 0 true 4 8 0 255 true' "$w/go.tape"
"$c" translate --source "$w/source" --package . --append-profile "$prof" --postprocess none --out "$w/rust"
for mode in debug release; do
 opts=(); if [[ "$mode" == release ]]; then opts=(--release); fi
 PATH="$tools" HOME="$w/home" cargo run --quiet --locked --offline "${opts[@]}" --manifest-path "$w/rust/Cargo.toml" >"$w/$mode.tape"
 cmp -- "$w/go.tape" "$w/$mode.tape"
done
# The independent empty/nil header and alias observations must catch a
# deliberately nonnil replacement, not just traverse identical byte loops.
python3 -I - "$w/rust" <<'PY'
from pathlib import Path
import sys
base=Path(sys.argv[1])/'src/ported'
for p in base.rglob('*.rs'):
    s=p.read_text(); anchor='crate::go_slice::Slice::<u8>::default()'
    if anchor in s:
        p.write_text(s.replace(anchor,'crate::go_slice::Slice::<u8>::literal(Vec::new())',1))
        break
else: raise AssertionError('no typed byte nil at the emitted append')
PY
PATH="$tools" HOME="$w/home" cargo run --quiet --locked --offline --manifest-path "$w/rust/Cargo.toml" >"$w/mutant.tape"
if cmp -s -- "$w/go.tape" "$w/mutant.tape"; then echo 'nil-header mutant escaped the tape' >&2; exit 1; fi
neg="$w/negative"
mkdir "$neg"
cp "$w/source/go.mod" "$neg/go.mod"
for key in order dead cap wrapped; do
 mkdir "$neg/$key"
 {
 printf 'package %s\n' "$key"
 if [[ $key == dead ]]; then
  printf 'func Pure(s []byte) bool { return false && len(append([]byte(nil), s...)) > 0 }\n'
 else
  printf 'func Clone(s []byte) []byte { return append([]byte(nil), s...) }\n'
 fi
 case "$key" in
  order|dead) printf 'func Mark(b []byte) int { b[0]=9; return 4 }\nfunc Eval(b []byte,d int) int { return 10/d+Mark(b) }\n';;
  cap) printf '//go:noinline\nfunc Spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }\n';;
  wrapped) printf 'func Wrapped(b []byte) int { return (len)(b) }\n';;
 esac
 } >"$neg/$key/p.go"
done
(cd "$neg"; go test -p 1 -buildvcs=false "$flag" ./...) >"$w/negative.go"
for key in order dead cap wrapped; do
 out="$w/refused-$key"
 rc=0
 "$c" translate --source "$neg" --package "./$key" --append-profile "$prof" --postprocess none --out "$out" >"$w/$key.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $out && ! -L $out ]]
 case "$key" in
  order|dead) want='graph mixes calls with potentially trapping operands';;
  cap) want='dynamic string-to-byte conversion may expose unmodeled slice capacity';;
  wrapped) want='parenthesized builtin is not lowered with typed nil byte append';;
 esac
 grep -Fq "$want" "$w/$key.log"
done
printf 'typed nil byte append: 4,101 exact observations in each Rust profile, nil mutant detected, four valid Go refusals verified\n'
