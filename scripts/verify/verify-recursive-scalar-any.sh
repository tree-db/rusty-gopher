#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../..";pwd -P)
compiler=$(realpath "$1");out=$2;mkdir "$out";out=$(realpath "$out")
w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
mkdir "$w/home" "$w/tools"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for name in positive non-scalar named panicking-assertion order snapshot;do
 src="$w/$name";mkdir "$src"
 printf '%s\n' 'module example.invalid/record-payload' 'go 1.26.3' >"$src/go.mod"
 cp "$root/oracle/recursive-scalar-any/$name.go.in" "$src/main.go"
 if [[ $name == order ]];then
   cp "$root/oracle/recursive-scalar-any/order_test.go.in" "$src/order_test.go"
   (cd "$src";go test -v -count=1 -run '^TestEffectBeforePanic$') >"$out/$name-stock.txt"
   grep -Fx effect "$out/$name-stock.txt"
 else
   (cd "$src";go run .) >"$out/$name-stock.txt"
 fi
 rc=0
 "$compiler" translate --source "$src" --package . --tests omit --postprocess none --out "$out/$name-generated" >"$out/$name-translation.txt" 2>&1||rc=$?
 if [[ $name == positive ]];then
   [[ $rc == 0 ]]
   "$compiler" translate --source "$src" --package . --tests omit --postprocess none --out "$w/repeat"
   diff -rq "$out/$name-generated" "$w/repeat"
 else
   [[ $rc == 2 && ! -e "$out/$name-generated" && ! -L "$out/$name-generated" ]]
   case $name in
     panicking-assertion) needle='recursive payload assertion requires a two-result builtin scalar assertion';;
     order) needle='scalar recursive payload graph mixes calls with potentially trapping operands|recursive record graph mixes calls with potentially trapping operands|tuple operands mix calls with potentially trapping operands';;
     snapshot) cmp <(printf '42 9 true\n') "$out/$name-stock.txt"
       needle='scalar recursive payload sibling effect needs stable unaddressed lexical scalars or constants|separate a map, pointer or slice read from sibling calls into separate statements';;
     *) needle='recursive payload dynamic type must be an exact supported builtin scalar or nil';;
   esac
   grep -E "$needle" "$out/$name-translation.txt"
 fi
 rm -rf "$src"
done
sys="$(rustc --print sysroot)/bin"
for p in cargo rustc rustdoc;do ln -s "$sys/$p" "$w/tools/$p";done
for p in cc gcc ld as ar;do ln -s "$(command -v "$p")" "$w/tools/$p";done
! PATH="$w/tools" command -v go
for mode in debug release;do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
   "$w/tools/cargo" run --quiet --offline --locked --manifest-path "$out/positive-generated/Cargo.toml" "${flags[@]}" >"$out/positive-rust-$mode.txt"
 cmp "$out/positive-stock.txt" "$out/positive-rust-$mode.txt"
done
# The original accepted scalar graph verifier is a separate required replay.
go test -v -count=1 container/ring >"$out/ring-original-go.txt"
for mode in omit unit-examples;do
 rc=0
 "$compiler" translate --stock-stdlib --source "$(go env GOROOT)/src" --package ./container/ring --tests "$mode" --postprocess none --out "$out/ring-$mode" >"$out/ring-$mode-translation.txt" 2>&1||rc=$?
 if [[ $rc != 0 ]];then [[ $rc == 2 && ! -e "$out/ring-$mode" && ! -L "$out/ring-$mode" ]];fi
done
