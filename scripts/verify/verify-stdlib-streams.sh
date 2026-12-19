#!/usr/bin/env bash
# Native parity for the memory-stream adapters used by the ASCII85 stock tests.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/memorystreams\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func emit(n int, e error, data []byte) {
	fmt.Println(n, e == nil, e == io.EOF, string(data))
}
func write(w io.Writer, p []byte) {
	n, err := w.Write(p)
	emit(n, err, p)
}

func main() {
	bu := new(bytes.Buffer)
	other := bu
	var input io.Reader = other
	var output io.Writer = bu
	mem := make([]byte,3)
	n,e := input.Read(mem[:0])
	emit(n,e,mem[:0])
	n,e = input.Read(mem)
	emit(n,e,mem)
	write(output,[]byte("abcdef"))
	n,e = bu.Read(mem)
	emit(n,e,mem)
	write(output,[]byte("x\x00"))
	n,e = io.ReadFull(input,mem)
	emit(n,e,mem)
	tail := bu.String()
	fmt.Println("tail",tail)
	n,e = input.Read(mem)
	emit(n,e,mem)
	n,e = other.Read(mem)
	emit(n,e,mem)
	write(bu,[]byte("reused"))
	n,e = io.ReadFull(other,mem)
	emit(n,e,mem)
	var missing *bytes.Buffer
	fmt.Println("nil Buffer",missing == nil, missing.String())

	s := &strings.Builder{}
	alias := s
	write(alias,[]byte("a\xff\x00"))
	frozen := s.String()
	write(s,[]byte("b"))
	now := alias.String()
	fmt.Println("snapshots",frozen,now)
	empty := new(strings.Builder)
	fresh := empty.String()
	fmt.Println("new builder",fresh == "")

	reader := strings.NewReader("α\x00\xff!")
	var sr io.Reader=reader
	var sa io.ReaderAt=reader
	n,e=sr.Read(mem[:1])
	emit(n,e,mem)
	n,e=sa.ReadAt(mem,3)
	emit(n,e,mem)
	n,e=reader.Read(mem)
	emit(n,e,mem)
	n,e=reader.Read(mem)
	emit(n,e,mem)
	n,e=reader.Read(mem[:0])
	emit(n,e,mem[:0])
	n,e=reader.ReadAt(mem,-1)
	emit(n,e,mem)
	fmt.Println("negative string offset", e.Error())
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.out"
grep -aFxq '3 true false abc' "$w/go.out"
grep -aFxq '3 true false def' "$w/go.out"
grep -aFxq 'nil Buffer true <nil>' "$w/go.out"
grep -aFxq 'new builder true' "$w/go.out"
grep -aFxq 'negative string offset strings.Reader.ReadAt: negative offset' "$w/go.out"
translate() {
 "$w/rusty" translate --source "$w/go" --out "$w/$1" "${@:2}"
}
translate rust
translate repeat
diff -ru "$w/rust" "$w/repeat"
for mode in debug release;do
 flag=()
 if [[ $mode == release ]];then flag=(--release);fi
 cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml" "${flag[@]}"
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
reject() {
 printf '%s\n' "$1" >"$w/go/main.go"
 (cd "$w/go"; go test -buildvcs=false .)
 if translate reject --postprocess none 2>"$w/diag";then exit 1;fi
 grep -Fq '"code":"unsupported"' "$w/diag"
 grep -Fq "$2" "$w/diag"
 test ! -e "$w/reject"
}
reject 'package p;import "bytes";func F(b *bytes.Buffer)[]byte{return b.Bytes()}' 'unsupported method'
reject 'package p;import "strings";func F(b *strings.Builder)int{return b.Cap()}' 'unsupported method'
reject 'package p;import "strings";func F(b strings.Builder)strings.Builder{return b}' 'non-scalar or named type'
echo 'PASS: exact shared memory streams, EOF and raw bytes, immutable Builder string snapshots, and capability rejections'
