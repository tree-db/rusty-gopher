#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d"; go build -buildvcs=false -o "$w/go2rust" .)
(cd "$d/fixtures/pointer";go test -buildvcs=false ./...;go run -buildvcs=false ./cmd/demo >"$w/go.out")
"$w/go2rust" translate --source "$d/fixtures/pointer" --out "$w/rust"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags+=(--release);fi
 cargo test --locked --offline --manifest-path "$w/rust/Cargo.toml" "${flags[@]}"
 cargo run --locked --offline --manifest-path "$w/rust/Cargo.toml" "${flags[@]}" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
cp -a "$d/fixtures/pointer" "$w/nil"
printf 'package main\nimport "example.org/ptrport/record"\nfunc main(){record.NilWrite(nil)}\n' >"$w/nil/cmd/demo/main.go"
if (cd "$w/nil";go run -buildvcs=false ./cmd/demo) >"$w/go.nil" 2>"$w/go.err";then exit 1;fi
"$w/go2rust" translate --source "$w/nil" --out "$w/nil-rs"
if cargo run --locked --offline --manifest-path "$w/nil-rs/Cargo.toml" >"$w/rs.nil" 2>"$w/rs.err";then exit 1;fi
cmp "$w/go.nil" "$w/rs.nil"
test "$(cat "$w/go.nil")" = 'rhs before nil write'
grep -q 'nil pointer dereference' "$w/go.err"; grep -q 'nil Go pointer' "$w/rs.err"
mkdir "$w/negative"; printf 'module example.org/ptrrejection\ngo 1.26\n' >"$w/negative/go.mod"
reject(){
 printf '%s\n' "$1" >"$w/negative/main.go"
 (cd "$w/negative"; go test -buildvcs=false ./...)
 if "$w/go2rust" translate --source "$w/negative" --out "$w/invalid" 2>"$w/diag";then exit 1;fi
 grep -Fq "$2" "$w/diag"; test ! -e "$w/invalid"
}
reject 'package negative;type S struct{N int};func change(p *S)int{p.N=3;return 1};func f(p *S)int{return p.N+change(p)}' 'separate a map, pointer or slice read'
reject 'package negative;type S struct{N int};type T struct{S S};func f(p *T)*S{return &p.S}' 'address requires a local struct slot'
reject 'package negative;func f(x int){g:=func(){_=x};x=4;g()}' 'captures a reassigned binding'
reject 'package negative;func f(){g:=func(){};_=g}' 'can only be called directly'
echo 'PASS: shared pointer slots, copied dereference, rhs-before-store and nil trap, lexical closures and negative guards'
