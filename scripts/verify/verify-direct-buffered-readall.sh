#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 COMPILER FRESH_OUTPUT" >&2; exit 2; }
c=$(realpath -e "$1")
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{src,home,tools}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
src="$w/src"
printf 'module readallcase\n\ngo 1.26.3\n' >"$src/go.mod"
cat >"$src/main.go" <<'GO'
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

type count struct { n int }
type observed struct {
	br *bufio.Reader
	calls int
	lastLen int
	lastCap int
	stop error
}

func start(src *bytes.Reader, times *count, stop error) *observed {
	times.n++
	return &observed{br: bufio.NewReaderSize(src, 16), stop: stop}
}

func (r *observed) Read(p []byte) (int, error) {
	if r == nil {
		p[0] = 88
		return 1, io.EOF
	}
	r.calls++
	r.lastLen = len(p)
	r.lastCap = cap(p)
	if len(p) > 7 { p = p[:7] }
	n, err := r.br.Read(p)
	if r.stop != nil && n != 0 { return n, r.stop }
	return n, err
}

func main() {
	times := new(count)
	input := strings.Repeat("a\x00b\xffc\nd", 150)
	seed := make([]byte, len(input))
	copy(seed, []byte(input))
	base := bytes.NewReader(seed)
	r := start(base, times, nil)
	alias := r
	seed[0] = 90
	data, err := io.ReadAll(r)
	fmt.Println(len(data), cap(data), data[0], data[3], data[len(data)-1], err == nil)
	fmt.Println(alias.calls, alias.lastLen, alias.lastCap, times.n)
	early := errors.New("EOF")
	first, fault := io.ReadAll(start(bytes.NewReader(seed), times, early))
	fmt.Println(len(first), first[0], fault == early, times.n)
	empty, noerr := io.ReadAll(start(bytes.NewReader(nil), times, nil))
	fmt.Println(len(empty), cap(empty), empty == nil, noerr == nil)
	var typedNil *observed
	final, eof := io.ReadAll(typedNil)
	fmt.Println(len(final), final[0], eof == nil)
	// Exercise the pre-existing io.Reader dispatch in the same runtime.
	old, olderr := io.ReadAll(bytes.NewReader(seed))
	fmt.Println(len(old), cap(old), old[0], olderr == nil)
}
GO
stock() { (cd "$src"; go "$@" -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 .); }
stock run >"$out/go.stdout"
translate() {
 "$c" translate --source "$src" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$1"
}
translate "$out/generated" >"$out/translate.log"
grep -Fq 'synchronous local buffered Read method' "$out/generated/go2rust-stdlib-adapters.json"
[[ $(grep -RhFc 'go_io::read_all_with(' "$out/generated/src/ported" | awk '{n+=$1}END{print n}') == 4 ]]
[[ $(grep -RhFc 'go_io::read_all(' "$out/generated/src/ported" | awk '{n+=$1}END{print n}') == 1 ]]
if grep -R -Fq 'Reader::from_fn(' "$out/generated/src/ported"; then exit 1; fi
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 (cd "$out/generated"; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --quiet --offline --locked "${f[@]}") >"$out/rust-$mode.stdout" 2>"$out/rust-$mode.stderr"
 cmp "$out/go.stdout" "$out/rust-$mode.stdout"
 [[ ! -s "$out/rust-$mode.stderr" ]]
done
cp "$src/main.go" "$out/original-fixture.go"
# Letting the pointer become an ordinary storable io.Reader must still run the
# previous leaf-ownership check. This is valid Go, not an ill-typed control.
sed -i 's/data, err := io.ReadAll(r)/var escaped io.Reader = r; data, err := io.ReadAll(escaped)/' "$src/main.go"
stock run >"$out/escaped-go.stdout"
cmp "$out/go.stdout" "$out/escaped-go.stdout"
rc=0
translate "$w/escaped" >"$out/escaped.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/escaped" && ! -L "$w/escaped" ]]
grep -Fq 'native bufio local callbacks require leaf-owned I/O receivers' "$out/escaped.log"
echo 'PASS: direct and existing ReadAll, windows, error identity, typed nil, aliasing and one-time receiver evaluation in native Go and Go-free Rust debug/release'
