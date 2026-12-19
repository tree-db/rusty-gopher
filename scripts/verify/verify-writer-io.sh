#!/usr/bin/env bash
# Differential checks of the typed I/O bridge independent of encoding/ascii85.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/writerio\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import (
	"errors"
	"fmt"
	"io"
)

type counter struct {
	output []byte
	n      int
	closed bool
	signal error
}

func (c *counter) Write(p []byte) (int, error) {
	if c == nil {
		return len(p), io.EOF
	}
	if c.closed {
		return 0, c.signal
	}
	n := copy(c.output[c.n:], p)
	c.n += n
	return n, c.signal
}

func (c *counter) Close() error {
	if c == nil {
		return nil
	}
	c.closed = true
	return c.signal
}

type forward struct { w io.Writer }

func (f *forward) Write(p []byte) (int, error) { return f.w.Write(p) }

func makeWriter(data []byte, signal error) io.WriteCloser {
	return &counter{output: data, signal: signal}
}

func record(n int, err error, marker error, data []byte) {
	fmt.Println(n, err == marker, string(data))
}

type source struct{
	s []byte
	at int
}

func (s *source) Read(p []byte) (int, error) {
	// Limit every read to one byte and give EOF alongside the final one.
	if s.at == len(s.s) {
		return 0, io.EOF
	}
	p[0] = s.s[s.at]
	s.at += 1
	n := s.at
	last := len(s.s)
	if n == last {
		return 1, io.EOF
	}
	return 1, nil
}
type readForward struct{ r io.Reader }
func (f *readForward) Read(dst []byte) (int, error) { return f.r.Read(dst) }

func payload() []byte {
	fmt.Println("second call")
	return []byte("ZYX")
}

func receiver(dst []byte, e error) io.WriteCloser {
	fmt.Println("first call")
	return makeWriter(dst,e)
}

func main() {
	backing := []byte("abcde")
	wanted := errors.New("partial")
	first := receiver(backing[1:4:4], wanted)
	second := first
	var plain io.Writer = first
	n, err := first.Write(payload())
	record(n, err, wanted, backing)
	n, err = plain.Write(backing[:2])
	record(n, err, wanted, backing)
	err = second.Close()
	fmt.Println("close marker", err == wanted)
	n, err = first.Write([]byte("never"))
	record(n, err, wanted, backing)
	n, err = plain.Write([]byte("never"))
	record(n, err, wanted, backing)

	data := []byte("def")
	next:= &counter{output: data}
	var relayed io.Writer = &forward{w:next}
	n, err = relayed.Write(data[1:])
	record(n, err, nil, data)
	n, err = next.Write([]byte("pq"))
	record(n, err, nil, data)

	var zero io.WriteCloser
	var nilWriter io.Writer = zero
	var typedNil *counter
	var boxed io.WriteCloser = typedNil
	var cast io.Writer = boxed
	fmt.Println("nil", zero == nil, nilWriter == nil, boxed == nil, cast == nil)
	n, err = cast.Write([]byte("xyz"))
	record(n, err, io.EOF, data)
	err = boxed.Close()
	fmt.Println("typed nil Close", err==nil)

	input := []byte("sun")
	raw := &source{s: input}
	var adapted io.Reader = &readForward{r:raw}
	var alias io.Reader = raw
	buf := make([]byte,2)
	n, err = io.ReadFull(adapted,buf)
	record(n, err,nil,buf)
	n, err = io.ReadFull(alias,buf)
	record(n, err,io.ErrUnexpectedEOF,buf)
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.out"
grep -Fxq 'first call' "$w/go.out"
grep -Fxq 'second call' "$w/go.out"
grep -Fxq '3 true aZYXe' "$w/go.out"
grep -Fxq 'close marker true' "$w/go.out"
grep -Fxq '0 true aZYXe' "$w/go.out"
grep -Fxq '2 true eff' "$w/go.out"
grep -Fxq '1 true efp' "$w/go.out"
grep -Fxq 'nil true true false false' "$w/go.out"
grep -Fxq '3 true efp' "$w/go.out"
grep -Fxq '2 true su' "$w/go.out"
grep -Fxq '1 true nu' "$w/go.out"
translate() {
 "$w/rusty" translate --source "$w/go" --out "$w/$1" "${@:2}"
}
translate rust
translate replicate
diff -ru "$w/rust" "$w/replicate"
for mode in debug release;do
 flag=()
 if [[ $mode == release ]];then flag=(--release);fi
 cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml" "${flag[@]}"
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
# A nil dynamic receiver is called only after its arguments have been evaluated.
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt";"io")
func arg()[]byte{fmt.Println("argument");return []byte{1}}
func main(){var w io.Writer;w.Write(arg())}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/go-bin" .)
if "$w/go-bin" >"$w/go.out" 2>"$w/go.err";then exit 1;fi
grep -Fxq 'argument' "$w/go.out"
grep -Fq 'nil pointer dereference' "$w/go.err"
translate nil
cargo build --offline --locked --manifest-path "$w/nil/Cargo.toml"
if "$w/nil/target/debug/go2rust-output" >"$w/rust.out" 2>"$w/rust.err";then exit 1;fi
cmp "$w/go.out" "$w/rust.out"
grep -Fq 'nil Go io.Writer' "$w/rust.err"
reject() {
 printf '%s\n' "$1" >"$w/go/main.go"
 (cd "$w/go"; go test -buildvcs=false .)
 if translate reject --postprocess none 2>"$w/diag";then exit 1;fi
 grep -Fq '"code":"unsupported"' "$w/diag"
 grep -Fq "$2" "$w/diag"
 test ! -e "$w/reject"
}
reject 'package p;import "io";type s struct{};func(s)Write(b []byte)(int,error){return 0,nil};func F()io.Writer{return &s{}}' 'direct pointer-receiver'
reject 'package p;import "io";type s struct{W io.Writer};func F(a,b s)bool{return a==b}' 'record comparison with reader/writer fields'
reject 'package p;import "io";func F(w io.WriteCloser)bool{return w!=w}' 'comparison supports only nil'
reject 'package p;import "io";func F(w io.WriteCloser)error{f:=w.Close;return f()}' 'method values and method expressions'
echo 'PASS: exact streaming local pointer boxing, write/close state and aliases, partial count+error, callback order, nil distinctions and scoped refusal'
