#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../..";pwd -P)
c=$(realpath "$1");o=$2;mkdir "$o";o=$(realpath "$o")
w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
oracle="$root/oracle/recursive-any-callback"
export GOENV=off GOFLAGS= GOWORK=off GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 GOMAXPROCS=1 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR CARGO_ENCODED_RUSTFLAGS RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc;do ln -s "$sys/$n" "$w/tools/$n";done
for n in cc gcc ld as ar;do ln -s "$(command -v "$n")" "$w/tools/$n";done
! PATH="$w/tools" command -v go
native() { env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
scope=${RG_RING_CALLBACK_SCOPE:-all}
[[ $scope == all || $scope == stock || $scope == fixture ]]
if [[ $scope == all || $scope == stock ]];then
 goroot=$(go env GOROOT)
 (cd "$goroot/src/container/ring"; sha256sum -c "$oracle/ring-source.sha256") >"$o/stock-source-check.txt"
 go test -v -count=1 container/ring >"$o/stock-original-go.txt"
 rc=0
 "$c" translate --stock-stdlib --source "$goroot/src" --package ./container/ring --tests unit-examples --postprocess none --out "$o/stock-original-rust" >"$o/stock-original-rust-translation.txt" 2>&1||rc=$?
 echo "$rc" >"$o/stock-original-rust-admission"
 if [[ $rc != 0 ]];then [[ $rc == 2 && ! -e "$o/stock-original-rust" && ! -L "$o/stock-original-rust" ]];fi
 "$c" translate --stock-stdlib --source "$goroot/src" --package ./container/ring --tests omit --postprocess none --out "$o/stock-generated" >"$o/stock-translation.txt" 2>&1
 "$c" translate --stock-stdlib --source "$goroot/src" --package ./container/ring --tests omit --postprocess none --out "$w/stock-repeat"
 diff -rq "$o/stock-generated" "$w/stock-repeat"
 rm -rf "$w/stock-repeat"
 cp "$oracle/ring-api.go.in" "$w/reference.go"
 go run "$w/reference.go" >"$o/stock-go.txt"
 rm "$w/reference.go"
 mkdir -p "$w/consumer/src"
 cat >"$w/consumer/Cargo.toml" <<TOML
[package]
name = "stock-ring-callback-replay"
version = "0.0.0"
edition = "2021"
[dependencies]
go2rust-output = { path = "$o/stock-generated" }
TOML
 group=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);/\1/p' "$o/stock-generated/src/lib.rs")
 [[ $group =~ ^p_[a-f0-9]{16}$ ]]
 sed "s/PACKAGE_GROUP/$group/" "$oracle/ring-api.rs.in" >"$w/consumer/src/main.rs"
 native generate-lockfile --manifest-path "$w/consumer/Cargo.toml" --offline
 for mode in debug release;do
   flags=();[[ $mode == debug ]]||flags+=(--release)
   native run --quiet --manifest-path "$w/consumer/Cargo.toml" --locked --offline "${flags[@]}" >"$o/stock-rust-$mode.txt"
   cmp "$o/stock-go.txt" "$o/stock-rust-$mode.txt"
 done
 if [[ $rc == 0 ]];then
   for mode in debug release;do
     flags=();[[ $mode == debug ]]||flags+=(--release)
     native test --quiet --manifest-path "$o/stock-original-rust/Cargo.toml" --locked --offline "${flags[@]}" >"$o/stock-original-rust-$mode.txt"
   done
 fi
 rm -rf "$w/target"
 example_rc=0
 "$c" translate --stock-stdlib --source "$goroot/src" --package ./container/ring --tests examples \
   --example-root ExampleRing_Len \
   --postprocess none --out "$o/stock-selected-examples" >"$o/stock-selected-examples-translation.txt" 2>&1||example_rc=$?
 printf '%s\n' "$example_rc" >"$o/stock-selected-examples-admission"
 if [[ $example_rc == 0 ]];then
   for mode in debug release;do
     flags=();[[ $mode == debug ]]||flags+=(--release)
     native test --quiet --manifest-path "$o/stock-selected-examples/Cargo.toml" --locked --offline "${flags[@]}" >"$o/stock-selected-examples-rust-$mode.txt"
   done
 else
   [[ $example_rc == 2 && ! -e "$o/stock-selected-examples" && ! -L "$o/stock-selected-examples" ]]
 fi
 rm -rf "$w/target"
fi
if [[ $scope == all || $scope == fixture ]];then
 for name in positive nil-effect escape defer capture-addressed;do
   src="$w/$name";mkdir "$src"
   printf '%s\n' 'module example.invalid/scoped-callback' 'go 1.26.3' >"$src/go.mod"
   cp "$oracle/$name.go.in" "$src/main.go"
   if [[ $name == nil-effect ]];then
     if (cd "$src";go run .) >"$o/$name-stock.txt" 2>"$w/go-nil-stderr";then exit 1;fi
     grep -F 'panic: runtime error:' "$w/go-nil-stderr" >/dev/null
     cmp <(printf 'prepared\n') "$o/$name-stock.txt"
   else
     (cd "$src";go run .) >"$o/$name-stock.txt"
   fi
   rc=0
   "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$o/$name-generated" >"$o/$name-translation.txt" 2>&1||rc=$?
   if [[ $name == positive || $name == nil-effect ]];then
     [[ $rc == 0 ]]
     "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$w/fixture-repeat"
     diff -rq "$o/$name-generated" "$w/fixture-repeat"
     rm -rf "$src" "$w/fixture-repeat"
     for mode in debug release;do
       flags=();[[ $mode == debug ]]||flags+=(--release)
       if [[ $name == nil-effect ]];then
         if native run --quiet --manifest-path "$o/$name-generated/Cargo.toml" --offline --locked "${flags[@]}" \
           >"$o/$name-rust-$mode.txt" 2>"$w/rust-nil-stderr";then exit 1;fi
         grep -F 'call of nil Go function' "$w/rust-nil-stderr" >/dev/null
       else
         native run --quiet --manifest-path "$o/$name-generated/Cargo.toml" --offline --locked "${flags[@]}" >"$o/$name-rust-$mode.txt"
       fi
       cmp "$o/$name-stock.txt" "$o/$name-rust-$mode.txt"
     done
     rm -rf "$w/target"
   else
     [[ $rc == 2 && ! -e "$o/$name-generated" && ! -L "$o/$name-generated" ]]
     case $name in
       escape) marker='recursive payload callback formal is only usable in direct synchronous calls';;
       defer) marker='recursive payload callback method requires synchronous invocation';;
       capture-addressed) marker='recursive payload callback capture requires an unaddressed builtin scalar local';;
     esac
     grep -F "$marker" "$o/$name-translation.txt"
     rm -rf "$src"
   fi
 done
fi
