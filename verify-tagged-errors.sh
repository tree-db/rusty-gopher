#!/usr/bin/env bash
# Ensure tagged named-int errors are not silently flattened to their messages.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/taggederrors\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import (
	"errors"
	"fmt"
	"io"
)

type Position int64
type Size int64
func (p Position) Error() string { return "EOF" }
func (s Size) Error() string { return "EOF" }

func pos(x int64) error { return Position(x) }

func label(err error) int64 {
	switch val := err.(type) {
	case Position:
		return int64(val)
	case Size:
		return int64(val)+100
	case nil:
		return -1
	default:
		return -2
	}
}

func announced() error {
	fmt.Println("type switch evaluated")
	return Size(9)
}

type source struct {
	code Position
}

func (s *source) Read(buf []byte)(int,error) {
	buf[0]=44
	return 1,s.code
}

func main() {
	a := pos(7)
	b := pos(7)
	c := pos(8)
	var other error = Size(7)
	boxed := error(Position(9))
	sameText := errors.New("EOF")
	formatted := fmt.Errorf("%v",a)
	fmt.Println("equality",a==b,a==c,a==other,a==Position(7),a==io.EOF,sameText==io.EOF,formatted==a)
	fmt.Println("scope", label(a),label(other),label(nil),label(io.EOF),label(boxed))
	fmt.Println("display",a.Error(),fmt.Sprintf("|%v|",other),io.EOF.Error(),fmt.Sprintf("|%v|",error(nil)))
	v,ok := a.(Position)
	wrong,matches := a.(Size)
	plain := boxed.(Position)
	fmt.Println("assert",int64(v),ok,int64(wrong),matches,int64(plain))
	switch ev := announced().(type) {
	default:
		fmt.Println("BAD DEFAULT")
	case Size:
		n:=int64(ev)
		fmt.Println("typed",n)
	}

	r := &source{code: Position(12)}
	buf := make([]byte,4)
	n, e := io.ReadFull(r,buf)
	code := label(e)
	fmt.Println("partial",n,code,buf[0],e==io.EOF)
	n, e = io.ReadFull(r,buf[:1])
	fmt.Println("full",n,e==nil)
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/bin" .)
"$w/bin" >"$w/go.out"
grep -Fxq 'equality true false false true false false false' "$w/go.out"
grep -Fxq 'scope 7 107 -1 -2 9' "$w/go.out"
grep -Fxq 'assert 7 true 0 false 9' "$w/go.out"
grep -Fxq 'partial 1 12 44 false' "$w/go.out"
grep -Fxq 'full 1 true' "$w/go.out"
test "$(grep -c 'type switch evaluated' "$w/go.out")" -eq 1
translate() { "$w/rusty" translate --source "$w/go" --out "$w/$1" "${@:2}"; }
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
reject 'package p;import "fmt";type Code int64;func(c Code)Error()string{fmt.Println(c==0);return ""};func F()error{return Code(0)}' 'conversion from unsupported concrete value'
reject 'package p;type Code int64;func(c *Code)Error()string{return ""};' 'method requires a non-generic named struct'
reject 'package p;type Code int64;func(c Code)Error()string{return ""};func F(e error){_=e.(interface{Error()string})}' 'type assertions require an error and a supported named scalar error target'
reject 'package p;type C int64;type D int64;func(c C)Error()string{return ""};func(d D)Error()string{return ""};func F(e error){switch e.(type){case C,D:}}' 'scalar error switch supports one exact type per case'
echo 'PASS: named int64 error value identity, type assertions and switches, once-only evaluation, I/O propagation, and refusal boundaries'
