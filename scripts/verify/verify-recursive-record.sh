#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../.."; pwd -P)
compiler=$(realpath "$1"); out=$2; mkdir "$out"; out=$(realpath "$out")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/go" "$w/home" "$w/tools"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == "go version go1.26.3 linux/amd64" ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
cp "$root/oracle/recursive-record/witness.go.in" "$w/go/main.go"
printf '%s\n' 'module example.invalid/topology' 'go 1.26.3' >"$w/go/go.mod"
(cd "$w/go"; go run .) >"$out/native-go.txt"
cp "$root/oracle/recursive-record/explicit-deref_test.go.in" "$w/go/explicit-deref_test.go"
(cd "$w/go"; go test -v -count=1 -run '^TestExplicitDereferenceNil$') >"$out/native-go-explicit-deref-nil.txt"
"$compiler" translate --source "$w/go" --package . --tests omit --postprocess none --out "$out/generated"
"$compiler" translate --source "$w/go" --package . --tests omit --postprocess none --out "$w/twin"
diff -rq "$out/generated" "$w/twin"
cmp "$root/internal/compiler/runtime/go_recursive_record.rs" "$out/generated/src/go_recursive_record.rs"
rm -rf "$w/go"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
cp "$root/oracle/recursive-record/probe.rs.in" "$w/probe.rs"
cp "$root/internal/compiler/runtime/go_recursive_record.rs" "$w/"
for mode in debug release;do
 flags=(); optim=(); if [[ $mode == release ]];then flags+=(--release);optim+=(-O);fi
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$w/target"     CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings     "$w/tools/cargo" run --quiet --manifest-path "$out/generated/Cargo.toml" --offline --locked "${flags[@]}" >"$out/native-rust-$mode.txt"
 cmp "$out/native-go.txt" "$out/native-rust-$mode.txt"
 "$w/tools/rustc" --edition=2021 "${optim[@]}" --crate-name recursive_lifecycle "$w/probe.rs" -o "$w/lifecycle-$mode"
 "$w/lifecycle-$mode" >"$out/lifecycle-$mode.txt" 2>"$out/lifecycle-$mode-stderr.txt"
done
for name in grouped-len dynamic-cap type-alias pointer-alias capture;do
 src="$w/$name";mkdir "$src"
 printf '%s\n' 'module example.invalid/recursive-refusal' 'go 1.26.3' >"$src/go.mod"
 cp "$root/oracle/recursive-record/$name.go.in" "$src/main.go"
 (cd "$src";go run .) >"$out/$name-stock.txt"
 rc=0
 "$compiler" translate --source "$src" --package . --tests omit --postprocess none --out "$src-unexpected" >"$out/$name-rust.txt" 2>&1||rc=$?
 [[ $rc == 2 && ! -e "$src-unexpected" && ! -L "$src-unexpected" ]]
 case $name in
   grouped-len) marker='parenthesized builtin is not lowered with same-type recursive record pointers';;
   dynamic-cap) marker='dynamic string-to-byte conversion may expose unmodeled slice capacity';;
   type-alias|pointer-alias) marker='aliases into same-type recursive record graphs are not lowered';;
   capture) marker='closure capture of same-type recursive record graph values is not lowered';;
 esac
 grep -F "$marker" "$out/$name-rust.txt"
done
go test -count=1 -v container/ring >"$out/ring-go-original.txt"
for mode in omit unit-examples;do
 rc=0
 "$compiler" translate --stock-stdlib --source "$(go env GOROOT)/src" --package ./container/ring --tests "$mode" --postprocess none --out "$out/ring-$mode" >"$out/ring-$mode-translation.txt" 2>&1||rc=$?
 if [[ $rc != 0 ]];then [[ $rc == 2 && ! -e "$out/ring-$mode" && ! -L "$out/ring-$mode" ]];fi
done
