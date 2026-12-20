#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
baseline=$1; compiler=$(realpath -e "$2")
if [[ $baseline != - ]]; then baseline=$(realpath -e "$baseline"); fi
mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{positive,home,tmp,only-rust}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
printf 'module example.invalid/entry-clamp\n\ngo 1.26.3\n' >"$w/positive/go.mod"
cat >"$w/positive/main.go" <<'GO'
package main

import "fmt"

type row struct { x int }
func anchor() int { v := [1]row{{9}}; return v[0].x }
func measure(p, other []byte) int {
    p = p[:len(p):len(p)]
    if p == nil { return -1 }
    if len(p)==0 { return cap(p) }
    return 1000*cap(p)+int(p[0])
}
func samples(s string) int { return measure([]byte(s), []byte{0,1,2}) }
func main() {
    var nilBytes []byte
    nilResult:=measure(nilBytes, nilBytes)
    empty:=samples("")
    malformed:=samples("\xff\x00")
    scratch:=make([]byte,1,6)
    scratch[0]=65
    tail:=scratch[:cap(scratch)]
    tail[2]=255
    withSpare:=measure(scratch, nilBytes)
    v:=anchor()
    fmt.Println(nilResult,empty,malformed,withSpare,tail[2],v)
}
GO
(cd "$w/positive"; go run -p 1 .) >"$out/go.log"
printf '%s\n' '-1 0 2255 1065 255 9' | cmp - "$out/go.log"
if [[ $baseline != - ]]; then
  rc=0
  "$baseline" translate --source "$w/positive" --package . --tests omit --postprocess none --out "$w/baseline" >"$out/before.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/baseline" ]]
  grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$out/before.log"
fi
"$compiler" translate --source "$w/positive" --package . --tests omit --postprocess none --out "$out/native"
for case in pre-cap-read pre-clamp-escape wrong-object; do
    cp -a "$w/positive" "$w/$case"
    python3 - "$w/$case/main.go" "$case" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a="    p = p[:len(p):len(p)]\n"
variants={
 "pre-cap-read":"    if cap(p)>0 { return cap(p) }\n"+a,
 "pre-clamp-escape":"    peer := p\n"+a+"    if len(peer)>0 { return cap(peer) }\n",
 "wrong-object":"    p = p[:len(p):len(other)]\n",
}
s=s.replace(a,variants[sys.argv[2]])
p.write_text(s)
PY
    rc=0
    "$compiler" translate --source "$w/$case" --package . --tests omit --postprocess none --out "$w/$case-out" >"$out/$case.log" 2>&1 || rc=$?
    [[ $rc == 2 && ! -e "$w/$case-out" ]]
    grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$out/$case.log"
done
sys="$(rustc --print sysroot)/bin"
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/only-rust/$tool"; done
for tool in cc gcc ar as ld; do ln -s "$(realpath "$(command -v "$tool")")" "$w/only-rust/$tool"; done
! PATH="$w/only-rust" command -v go
for mode in debug release; do
    flags=(); if [[ $mode == release ]]; then flags+=(--release); fi
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$w/target" RUSTFLAGS=-Awarnings CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 "$w/only-rust/cargo" run --quiet --offline --locked --manifest-path "$out/native/Cargo.toml" "${flags[@]}" >"$out/rust-$mode.log" 2>"$out/build-$mode.log"
    cmp "$out/go.log" "$out/rust-$mode.log"
done
echo 'PASS: typed entry capacity clamp, nil/empty/malformed/tail parity and fail-closed mutations'
