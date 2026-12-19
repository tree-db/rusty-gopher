#!/usr/bin/env bash
# Cross-language contract checks for Reader and ReaderAt without saferio.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go" "$w/nopath"
printf 'module example.org/readerio\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

func state(e error) string {
	if e == nil {
		return "nil"
	}
	if e == io.EOF {
		return "EOF"
	}
	if e == io.ErrUnexpectedEOF {
		return "unexpected"
	}
	return e.Error()
}

func report(id string, n int, err error, buffer []byte) {
	fmt.Println(id, n, state(err), string(buffer))
}

func main() {
	src := []byte("abcdef")
	p := bytes.NewReader(src[:4])
	alias := p
	r := io.Reader(p)
	rCopy := r
	var at io.ReaderAt = alias
	src[1] = 'Z'
	src = []byte("wrong")
	buf := make([]byte, 2)
	n, err := r.Read(buf)
	report("first", n, err, buf)
	n, err = at.ReadAt(buf, 1)
	report("offset", n, err, buf)
	n, err = rCopy.Read(buf)
	report("next", n, err, buf)
	n, err = p.Read(buf)
	report("at-end", n, err, buf)
	n, err = io.ReadFull(p, buf[:0])
	report("at-end-zero-full", n, err, buf[:0])

	s := io.NewSectionReader(at, 1, 2)
	var sAt io.ReaderAt = s
	var sRead io.Reader = s
	n, err = s.ReadAt(buf, 1)
	report("clipped-at", n, err, buf)
	n, err = sRead.Read(buf[:1])
	report("first-section", n, err, buf)
	n, err = sAt.ReadAt(buf, 0)
	report("offset-section", n, err, buf)
	n, err = s.Read(buf)
	report("partial-section", n, err, buf)
	n, err = s.Read(buf[:0])
	report("zero-section-eof", n, err, buf[:0])
	inner := io.NewSectionReader(sAt, 1, 1)
	n, err = io.ReadFull(inner, buf)
	report("short-full", n, err, buf)
	n, err = io.ReadFull(bytes.NewReader(nil), buf)
	report("no-data", n, err, buf)
	n, err = io.ReadFull(nil, nil)
	report("nil-full-zero", n, err, buf[:0])

	reuse := []byte("abcd")
	overlap := bytes.NewReader(reuse)
	n, err = overlap.Read(reuse[1:])
	report("overlap", n, err, reuse)
	report("still-rebound", 0, nil, src)

	var rn io.Reader
	var ra io.ReaderAt
	var typedB *bytes.Reader
	var typedS *io.SectionReader
	var boxing io.Reader = (*bytes.Reader)(nil)
	rn = boxing
	ra = typedB
	fmt.Println("nil distinction", rn == nil, ra == nil, boxing == nil, typedB == nil, typedS == nil, io.Reader(nil) == nil)
	n, neg := ra.ReadAt(buf, -1)
	report("negative-typed-bytes", n, neg, buf)
	_, neg2 := typedB.ReadAt(buf, -1)
	n, negS := typedS.ReadAt(buf, -1)
	report("negative-typed-section", n, negS, buf)
	dummy := errors.New("EOF")
	fmt.Println("identity", neg == neg2, io.EOF == dummy, io.EOF == io.EOF, io.EOF == io.ErrUnexpectedEOF)
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/stock" .)
"$w/stock" >"$w/stock.out"
grep -Fxq 'first 2 nil aZ' "$w/stock.out"
grep -Fxq 'next 2 nil cd' "$w/stock.out"
grep -Fxq 'short-full 1 unexpected cc' "$w/stock.out"
grep -Fxq 'nil distinction false false false true true true' "$w/stock.out"
grep -Fxq 'identity false false true false' "$w/stock.out"

translate() {
 "$w/rusty" translate --source "$w/go" --out "$w/$1" "${@:2}"
}
build() {
 local flags=()
 if [[ "$2" = release ]];then flags=(--release);fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/$1/Cargo.toml"
}
run() {
 (cd "$w/nopath";env -i PATH="$w/nopath" "$w/$1/target/$2/go2rust-output")
}
translate rust
translate repeat
diff -ru "$w/rust" "$w/repeat"
for mode in debug release;do
 build rust "$mode"
 run rust "$mode" >"$w/rust.out"
 cmp "$w/stock.out" "$w/rust.out"
done
case_test() {
 printf '%s\n' "$1" >"$w/go/main.go"
 (cd "$w/go"; go build -buildvcs=false -o "$w/stock" .)
 if "$w/stock" >"$w/stock.out" 2>"$w/panic.go";then exit 1;fi
 grep -Fq 'nil pointer dereference' "$w/panic.go"
 translate "$2"
 build "$2" debug
 if run "$2" debug >"$w/rust.out" 2>"$w/panic.rs";then exit 1;fi
 grep -Fq "$3" "$w/panic.rs"
 cmp "$w/stock.out" "$w/rust.out"
}
case_test 'package main;import("fmt";"io");func arg()[]byte{fmt.Println("evaluated");return []byte{0}};func main(){var n io.Reader;n.Read(arg())}' nil-iface 'nil Go io.Reader'
case_test 'package main;import("bytes";"fmt";"io");func arg()[]byte{fmt.Println("evaluated");return []byte{0}};func main(){var b *bytes.Reader;var n io.Reader=b;n.Read(arg())}' nil-typed 'nil Go pointer'
case_test 'package main;import("fmt";"io");func off()int64{fmt.Println("evaluated");return -1};func main(){var n io.ReaderAt;n.ReadAt(nil,off())}' nil-at 'nil Go io.ReaderAt'
reject() {
 printf '%s\n' "$1" >"$w/go/main.go"
 (cd "$w/go"; go test -buildvcs=false .)
 if translate rejected --postprocess none 2>"$w/diag";then exit 1;fi
 grep -Fq '"code":"unsupported"' "$w/diag"
 grep -Fq "$2" "$w/diag"
 test ! -e "$w/rejected"
}
reject 'package p;import "io";type Z struct{};func(Z)Read(p []byte)(int,error){return 0,nil};func R()io.Reader{return Z{}}' 'exact supported stdlib reader'
reject 'package p;import "io";func R(a,b io.Reader)bool{return a==b}' 'reader comparison supports only nil'
reject 'package p;import "bytes";func R(b *bytes.Reader)int{return b.Len()}' 'reader supports only Read and ReadAt'
reject 'package p;import "io";type Z struct{R io.ReaderAt}' 'only exact Stream Reader, Writer and WriteCloser fields are lowered'
reject 'package p;import("bytes";"io");func r()(*bytes.Reader,int){return bytes.NewReader(nil),1};func R()(io.Reader,int){return r()}' 'tuple reader conversion requires separate assignments'
echo 'PASS: exact reader counts, data, offsets, sentinel identity, shared position, backing aliasing, typed nil, ordered nil dispatch and unsupported controls'
