#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
c=$(realpath "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/go" "$w/tools" "$w/home"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
printf 'module example.invalid/dynamicprint\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$root/oracle/recursive-any-print/command.go.in" "$w/go/main.go"
(cd "$w/go";go run -buildvcs=false .) >"$out/command-go.txt"
"$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$out/command"
sed -i 's/fmt.Println(n.Value)/fmt.Println(n.Value,n.Value)/g' "$w/go/main.go"
(cd "$w/go";go run -buildvcs=false .) >"$out/multiple-go.txt"
rc=0
"$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$out/multiple" >"$out/multiple-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/multiple" && ! -L "$out/multiple" ]]
grep -F 'non-scalar or named type' "$out/multiple-refusal.txt"
rm -rf "$w/go"
src=$(go env GOROOT)/src
go test -v -count=1 -run '^ExampleRing_(Next|Prev)$' container/ring >"$out/ring-go.txt"
for dir in "$out/ring" "$w/repeat";do
 "$c" translate --stock-stdlib --source "$src" --package ./container/ring --tests examples --example-root ExampleRing_Next --example-root ExampleRing_Prev --postprocess none --out "$dir"
done
diff -rq "$out/ring" "$w/repeat"
for p in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$p")" "$w/tools/$p";done
! PATH="$w/tools" command -v go
native() { env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for mode in debug release;do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 native run --quiet --offline --locked --manifest-path "$out/command/Cargo.toml" "${flags[@]}" >"$out/command-rust-$mode.txt"
 cmp "$out/command-go.txt" "$out/command-rust-$mode.txt"
 native test --quiet --offline --locked --manifest-path "$out/ring/Cargo.toml" "${flags[@]}" >"$out/ring-rust-$mode.txt"
 grep -F '2 passed; 0 failed' "$out/ring-rust-$mode.txt"
done
