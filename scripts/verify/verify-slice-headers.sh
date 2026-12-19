#!/usr/bin/env bash
# Probe the generic lowering independently of cmd/internal/quoted.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/sliceheader\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main

import (
	"flag"
	"fmt"
	"strings"
)

type Words []string

var _ flag.Value = (*Words)(nil)

func (w *Words) Set(s string) error {
	*w = Words{s}
	return nil
}
func (w *Words) String() string {
	if w == nil { return "(nil)" }
	return strings.Join(*w, " ")
}

type List []int

func (v List) Size() int { return len(v) }
func (v *List) Clip(lo, hi int) { *v = (*v)[lo:hi:hi] }
func (v *List) Fresh() { *v = List{998} }
func (v *List) Zero() { *v = nil }

func main() {
	xs := List{10, 20, 30, 40}
	p := &xs
	q := p
	old := *p
	q.Clip(1, 3)
	xs[0] = 77
	fmt.Println(xs.Size(), cap(xs), old.Size(), cap(old), old[1], (*p)[0], (*q)[1])
	xs.Fresh()
	fmt.Println(xs[0], (*p)[0], (*q)[0], old[1])
	q.Zero()
	fmt.Println(xs == nil, p == nil, *q == nil, old[1])
	*p = List{}
	fmt.Println(xs == nil, len(*q), cap(xs))
	r := new(List)
	r.Fresh()
	fmt.Println((*r)[0])
	var words Words
	_ = words.Set("alpha")
	save := words
	_ = words.Set("beta")
	var missing *Words
	oldWord := save[0]
	fmt.Println(words.String(), oldWord, missing.String())
	fmt.Println(strings.Contains("\xff\x00",""), strings.Contains("\xff\x00","\xff"),
		strings.Contains("\xff\x00","�"), strings.Contains("","x"), strings.Contains("ab\xff","b\xff"))
	fmt.Println(fmt.Sprintf("%c%c%c%c%c%c%c", 65, 0x1f4a0, -1, 0xd800, 0x110000, uint64(1<<32+65), 0x10ffff))
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/stock" .)
"$w/stock" >"$w/go.out"
grep -qx '2 2 4 4 77 77 30' "$w/go.out"
grep -qx '998 998 998 77' "$w/go.out"
grep -qx 'true false true 77' "$w/go.out"
grep -qx 'false 0 0' "$w/go.out"
grep -qx 'beta alpha (nil)' "$w/go.out"
grep -qx 'true true false false true' "$w/go.out"
"$w/rusty" translate --source "$w/go" --out "$w/rust"
for mode in debug release; do
 flags=(); if [[ $mode == release ]];then flags+=(--release);fi
 cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml" "${flags[@]}"
 env -i PATH=/usr/bin:/bin "$w/rust/target/$mode/go2rust-output" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done

# The RHS executes even when the destination is nil; no RefCell borrow may
# begin earlier and suppress its observable effects.
cat >"$w/go/main.go" <<'GO'
package main
import "fmt"
type List []int
func notice() List {fmt.Println("rhs before nil header");return List{3}}
func main(){var p *List;*p=notice()}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/panic" .)
if "$w/panic" >"$w/go.out" 2>"$w/go.err"; then exit 1; fi
grep -qx 'rhs before nil header' "$w/go.out"
grep -q 'nil pointer dereference' "$w/go.err"
"$w/rusty" translate --source "$w/go" --out "$w/nil"
cargo build --offline --locked --manifest-path "$w/nil/Cargo.toml"
if "$w/nil/target/debug/go2rust-output" >"$w/rust.out" 2>"$w/rust.err"; then exit 1; fi
cmp "$w/go.out" "$w/rust.out"
grep -q 'nil Go pointer' "$w/rust.err"

reject() {
 printf '%s\n' "$1" >"$w/go/main.go"
 (cd "$w/go"; go test -buildvcs=false -count=1 .)
 if "$w/rusty" translate --source "$w/go" --out "$w/rejected" --postprocess none 2>"$w/diag"; then exit 1; fi
 grep -Fq '"code":"unsupported"' "$w/diag"
 grep -Fq "$2" "$w/diag"
 test ! -e "$w/rejected"
}
reject 'package bad;type S []int;func change(p *S)int{*p=nil;return 1};func F(p *S)int{return len(*p)+change(p)}' 'separate a map, pointer or slice read'
reject 'package bad;type S []int;func F(v S)*S{return &v}' 'address-taken loop bindings'
reject 'package bad;import ("flag";"fmt");type S []string;func(s *S)Set(x string)error{return nil};func(s *S)String()string{return ""};func makeS()*S{fmt.Println("effect");return nil};var _ flag.Value=makeS()' 'only one read-only global binding'
reject 'package bad;import "flag";func F(v flag.Value)string{return v.String()}' 'non-scalar or named type'
echo 'PASS: named slice pointers preserve aliasing and old headers, RHS before nil trap, byte Contains, %c and fail-closed witnesses'
