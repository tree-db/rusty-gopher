#!/usr/bin/env bash
set -euo pipefail
bin=$1
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
mkdir "$w/g"
printf 'module example.net/negativecount\n\ngo 1.23\n' > "$w/g/go.mod"
cat > "$w/g/main.go" <<'GO'
package main
import "fmt"
func negative() int {fmt.Println("count");return -1}
func main(){fmt.Println("before");x:=uint8(0);fmt.Println(x<<negative());fmt.Println("after")}
GO
(cd "$w/g"; go build -buildvcs=false -o "$w/original" .)
"$bin" translate --source "$w/g" --out "$w/r"
printf 'before\ncount\n' > "$w/expected"
if "$w/original" >"$w/original.out" 2>"$w/original.err";then exit 1;fi
cmp "$w/expected" "$w/original.out"
for profile in debug release;do
 flags=()
 if [[ "$profile" == release ]];then flags+=(--release);fi
 cargo build --quiet --locked --offline "${flags[@]}" --manifest-path "$w/r/Cargo.toml"
 if "$w/r/target/$profile/go2rust-output" >"$w/rust.out" 2>"$w/rust.err";then exit 1;fi
 cmp "$w/expected" "$w/rust.out"
done
echo 'PASS: negative runtime shift stops after evaluating count in Go and Rust'
