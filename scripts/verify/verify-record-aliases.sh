#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go"
printf 'module example.org/recordaliases\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import "fmt"

func bytes(x struct{ X byte }) struct{ X uint8 } {
	return x
}

func runes(x struct{ X rune }) struct{ X int32 } {
	return x
}

func last(xs []struct{ X byte }) uint8 {
	var n struct{ X uint8 }
	for _, n = range xs {}
	return n.X
}

func main() {
	fmt.Println(last([]struct{ X byte }{{2},{7}}))
	fmt.Println(bytes(struct{ X byte }{255}).X, runes(struct{ X rune }{-123}).X)
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/go-run" .)
"$w/go-run" >"$w/go.out" 2>&1
"$w/rusty" translate --source "$w/go" --out "$w/rust"
for profile in debug release; do
 flags=(); if [[ "$profile" = release ]]; then flags=(--release); fi
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 "$w/rust/target/$profile/go2rust-output" >"$w/rust.out" 2>&1
 cmp "$w/go.out" "$w/rust.out"
done
echo 'PASS: Go-identical byte/uint8 and rune/int32 records compile and match in Rust debug and release'

# Go can assign between a named and an unnamed record with identical fields.
# Rust cannot directly move an iteration value across those nominal types.
for direction in named anonymous; do
 src='struct{ X int }'; dst=N
 if [[ "$direction" = anonymous ]]; then src=N; dst='struct{ X int }'; fi
 cat >"$w/go/main.go" <<GO
package main
type N struct{ X int }
func F(xs []$src) int {
 var n $dst
 for _, n = range xs {}
 return n.X
}
func main() {}
GO
 (cd "$w/go"; go build -buildvcs=false -o "$w/go-run" .)
 if "$w/rusty" translate --source "$w/go" --postprocess none --out "$w/reject" >"$w/log" 2>&1; then exit 1; fi
 grep -Fq '"code":"unsupported"' "$w/log"
 grep -Fq 'mixed named and anonymous record range assignment' "$w/log"
 test ! -e "$w/reject"
done
echo 'PASS: mixed named/anonymous range value assignments rejected before publication in either direction'
