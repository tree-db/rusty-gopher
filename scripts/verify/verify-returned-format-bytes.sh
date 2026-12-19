#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 COMPILER FRESH_OUTPUT" >&2; exit 2; }
compiler=$(realpath -e "$1")
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go,rust-only,home}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(go version -m "$compiler" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
printf 'module fmtreturncap\n\ngo 1.26.3\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt";"strings")

//go:noinline
func formatted(s string) []byte { return []byte(fmt.Sprintf("%s", s)) }

func main() {
	spare:=formatted("x")[:8][7]
	fmt.Println("spare",spare)
	raw:=formatted("\xff\x00u")
	fmt.Println("raw",raw[0],raw[1],raw[2])
	for _,n:=range []int{0,1,2,7,8,9,15,16,17,31,32,33,63,64,65,127,128,129,1023,1024,1025,32767,32768,32769} {
		s:=strings.Repeat("X",n)
		a:=formatted(s)
		b:=formatted(s)
		independent:=true
		if n>0 { a[0]=89; independent=b[0]==88 }
		clear:=true
		for _,v:=range a[len(a):cap(a)] { if v!=0 { clear=false } }
		fmt.Println(n,len(a),cap(a),a==nil,clear,independent)
	}
}
GO
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$out/go-default.stdout"
(cd "$w/go"; go run -p 1 -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l' .) >"$out/go-noinline.stdout"
cmp "$out/go-default.stdout" "$out/go-noinline.stdout"
[[ $(wc -l < "$out/go-noinline.stdout") == 26 ]]
grep -Fqx 'spare 0' "$out/go-noinline.stdout"
grep -Fqx 'raw 255 0 117' "$out/go-noinline.stdout"
grep -Fqx '0 0 0 false true true' "$out/go-noinline.stdout"
grep -Fqx '32769 32769 40960 false true true' "$out/go-noinline.stdout"
flags=(--source "$w/go" --package . --tests omit --postprocess none)
for profile in default heap; do
 f=(); [[ $profile == default ]] || f+=(--append-profile go1.26.3-linux-amd64-v1-heap)
 rc=0
 "$compiler" translate "${flags[@]}" "${f[@]}" --out "$w/refused-$profile" >"$out/refused-$profile.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$profile" && ! -L "$w/refused-$profile" ]]
 grep -Fq '"code":"byte-heap-profile","path":"main.go"' "$out/refused-$profile.log"
 grep -Fq 'direct returned fmt.Sprintf bytes require the pinned no-inline append profile' "$out/refused-$profile.log"
done
"$compiler" translate "${flags[@]}" --append-profile go1.26.3-linux-amd64-v1-heap-noinline --out "$out/generated"
grep -Rq 'go_slice::stored_string_bytes' "$out/generated/src/ported"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/rust-only/$x"; done
for x in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$x")")" "$w/rust-only/$x"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
for mode in debug release; do
 f=(); [[ $mode != release ]] || f+=(--release)
 (cd "$out/generated"; env -i HOME="$w/home" PATH="$w/rust-only" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/rust-only/cargo" run --quiet --offline --locked "${f[@]}") >"$out/rust-$mode.stdout" 2>"$out/rust-$mode.stderr"
 cmp "$out/go-noinline.stdout" "$out/rust-$mode.stdout"
 [[ ! -s "$out/rust-$mode.stderr" ]]
done
cp "$w/go/main.go" "$out/original-fixture.go"
echo 'PASS: true spare-capacity reslice, malformed raw bytes, 24 size classes/ownership cases, default and ordinary heap atomic refusals'
