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
printf 'module pointercompound\n\ngo 1.26.3\n' >"$src/go.mod"
cat >"$src/main.go" <<'GO'
package main

import "fmt"

type word struct { x uint64; small uint8 }

func change(p *word, count uint64, seed byte) {
	p.x <<= count
	p.x |= uint64(seed)
	p.x &^= 9
	p.x ^= 7
	p.x &= 0xfefefefefefefefe
	p.x >>= uint(0)
	p.small <<= count
	p.small |= seed
	p.small >>= 1
}

func main() {
	for _, width := range []uint64{0, 1, 7, 8, 9, 63, 64, 65, ^uint64(0)} {
		p := &word{x: 0x95e78bb234a0c11f, small: 235}
		alias := p
		change(p, width, byte(87))
		fmt.Println(width, alias.x, p.small)
	}
}
GO
translate() {
 "$c" translate --source "$src" --package . --tests omit --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap --out "$1"
}
go_build() {
 (cd "$src"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/stock" .)
}
go_build
"$w/stock" >"$out/go.stdout"
[[ $(wc -l < "$out/go.stdout") == 9 ]]
translate "$w/rust"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd "$1"; shift; env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$w/target-${PWD##*/}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" run --quiet --offline --locked "$@")
}
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 native "$w/rust" "${f[@]}" >"$out/rust-$mode.stdout" 2>"$out/rust-$mode.stderr"
 cmp "$out/go.stdout" "$out/rust-$mode.stdout"
 [[ ! -s "$out/rust-$mode.stderr" ]]
done
cp "$src/main.go" "$out/original-fixture.go"
# Real nil dereference is still a runtime trap. Do not compare Go/Rust panic
# internals or allow a Rust build error to masquerade as a panic.
cat >"$src/main.go" <<'GO'
package main
import "fmt"
type word struct { x uint64 }
func main() { var p *word; fmt.Println("before"); p.x <<= 8; fmt.Println("after") }
GO
go_build
translate "$w/nil"
rc=0
"$w/stock" >"$out/nil-go.stdout" 2>"$out/nil-go.stderr" || rc=$?
[[ $rc == 2 ]]
grep -Fq 'nil pointer dereference' "$out/nil-go.stderr"
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 rc=0
 native "$w/nil" "${f[@]}" >"$out/nil-$mode.stdout" 2>"$out/nil-$mode.stderr" || rc=$?
 [[ $rc == 101 ]]
 grep -Fq 'nil Go pointer' "$out/nil-$mode.stderr"
 cmp "$out/nil-go.stdout" "$out/nil-$mode.stdout"
done
[[ $(cat "$out/nil-go.stdout") == before ]]
refuse() {
 local id=$1 detail=$2 rc=0
 go_build
 translate "$w/refused-$id" >"$out/refused-$id.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$id" && ! -L "$w/refused-$id" ]]
 grep -Fq "$detail" "$out/refused-$id.log"
}
cat >"$src/main.go" <<'GO'
package main
type word struct { x uint64 }
func signed(p *word, n int) { p.x <<= n }
func main() { signed(new(word), 1) }
GO
refuse signed 'pointer-backed assignment operator not lowered'
cat >"$src/main.go" <<'GO'
package main
type word struct { x uint64 }
func f() uint64 { return 4 }
func main() { p:=new(word); p.x |= f() }
GO
refuse effect 'pointer-backed assignment operator not lowered'
cat >"$src/main.go" <<'GO'
package main
import "fmt"
type word struct { x uint64 }
func main() { p:=new(word); p.x >>= 4; s:="word"; fmt.Println((len)(s)) }
GO
refuse grouped 'stable unsigned pointer-field compounds'
cat >"$src/main.go" <<'GO'
package main
type word struct { x uint64 }
//go:noinline
func spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }
func main() { p:=new(word); p.x >>= 4; _ = spare("a") }
GO
refuse capacity 'unmodeled slice capacity in a graph using stable unsigned pointer-field compounds'
cat >"$src/main.go" <<'GO'
package main
import "fmt"
type word struct { x uint64 }
func effect() uint64 { fmt.Println("sibling"); return 5 }
func main() { p:=new(word); p.x <<= 4; var nilWord *word; fmt.Println(nilWord.x, effect()) }
GO
refuse order 'separate a map, pointer or slice read from sibling calls into separate statements'
echo 'PASS: unsigned pointer-field wide/zero/count boundaries, aliases, Go/Rust nil trap, five atomic refusal controls'
