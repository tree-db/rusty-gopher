#!/usr/bin/env bash
# Complete examples for two independent fixture shapes, not the stock UTF8 suite.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 GO2RUST FRESH_OUTPUT" >&2; exit 2; }
bin=$(realpath "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/src" "$w/tools" "$w/home"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOMAXPROCS=1
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' && $(rustc --version | awk '{print $2}') == 1.93.1 ]]
printf 'module example.invalid/initfrag\n\ngo 1.26.3\n' >"$w/src/go.mod"
printf 'package frag\nfunc Noop() {}\n' >"$w/src/p.go"
cat >"$w/src/p_test.go" <<'GO'
package frag_test
import("fmt"; s "strings")
var first string
var repeated string
func init(){
	const special="\x00\xff"
	var b s.Builder
	for i:=0; b.Len()<8; i++ {
		if i%3==0 { b.WriteString(special) } else { b.WriteString("abc") }
	}
	first=b.String()
	repeated=s.Repeat(special,8/len(special))
}
var second string
var secondRepeat string
func init(){
	const unicodeWord="é"
	var buf s.Builder
	for counter:=0; buf.Len()<3; counter++ {
		if counter%2==0 { buf.WriteString(unicodeWord) } else { buf.WriteString("ab") }
	}
	second=buf.String()
	secondRepeat=s.Repeat(unicodeWord,3/len(unicodeWord))
}
func Example(){
	if first!="\x00\xffabcabc" || repeated!="\x00\xff\x00\xff\x00\xff\x00\xff" || second!="éab" || secondRepeat!="é" {
		panic("initializer bytes did not match")
	}
	fmt.Println("fixture bytes match")
	// Output: fixture bytes match
}
GO
(cd "$w/src"; go test -p 1 -count=1 -run '^Example$' -v .) >"$out/go.log"
grep -F -- '--- PASS: Example ' "$out/go.log"
args=(translate --source "$w/src" --package . --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none)
"$bin" "${args[@]}" --out "$out/native"
"$bin" "${args[@]}" --out "$w/twin"
diff -rq "$out/native" "$w/twin"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags=(--release); fi
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" TMPDIR="$w" \
   CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" test --offline --locked --lib --manifest-path "$out/native/Cargo.toml" "${flags[@]}" >"$out/$profile.log" 2>&1
 grep -E '^test .*g_Example \.\.\. ok$' "$out/$profile.log"
 grep -F '1 passed; 0 failed; 0 ignored' "$out/$profile.log"
done
