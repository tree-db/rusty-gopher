#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../.."; pwd -P)
c=$(realpath "$1"); o=$2;mkdir "$o";o=$(realpath "$o")
w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
mkdir "$w/tools" "$w/home"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for fixture in positive mixed-wrap signed named mixed-wrap-signed padding-limit order snapshot enclosing-snapshot field-snapshot; do
 src="$w/$fixture";mkdir "$src"
 printf '%s\n' 'module example.invalid/formatted-error' 'go 1.26.3' >"$src/go.mod"
 cp "$root/oracle/padded-hex-error/$fixture.go.in" "$src/main.go"
 if [[ $fixture == order ]];then
  cp "$root/oracle/padded-hex-error/order_test.go.in" "$src/order_test.go"
  (cd "$src";go test -run '^TestGoEvaluatesCallBeforeSiblingTrap$' -count=1 -v) >"$o/order-stock.txt"
 else
  (cd "$src";go run .) >"$o/$fixture-stock.txt"
 fi
 rc=0
 "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$o/$fixture-generated" >"$o/$fixture-translation.txt" 2>&1||rc=$?
 if [[ $fixture == positive || $fixture == mixed-wrap ]];then
  [[ $rc == 0 ]]
  "$c" translate --source "$src" --package . --tests omit --postprocess none --out "$w/$fixture-repeat"
  diff -rq "$o/$fixture-generated" "$w/$fixture-repeat"
  if [[ $fixture == mixed-wrap ]];then
   cmp <(printf 'mixed 02: cause\ntrue false\ntrue false true\n') "$o/$fixture-stock.txt"
  fi
 else
  [[ $rc == 2 && ! -e "$o/$fixture-generated" && ! -L "$o/$fixture-generated" ]]
  case $fixture in
   signed) marker='zero-padded hex format requires an exact builtin unsigned integer';;
   named) marker='zero-padded hex format requires an exact builtin unsigned integer';;
   mixed-wrap-signed) cmp <(printf 'mixed -01: cause\ntrue\n') "$o/$fixture-stock.txt"
    marker='zero-padded hex format requires an exact builtin unsigned integer';;
   padding-limit) marker='zero-padded hex format width exceeds 128';;
   # Lowering may have already refused these exact aliasing shapes through
   # the older storage/order guard. Either precise message proves atomic
   # refusal; retain the actual stderr, not an inferred new-guard hit.
   snapshot) cmp <(printf '2a 09\n') "$o/$fixture-stock.txt"
    marker='padded fmt\.Errorf sibling effect needs stable unaddressed lexical scalars or constants|separate a map, pointer or slice read from sibling calls into separate statements';;
   enclosing-snapshot) cmp <(printf '42 09\n') "$o/$fixture-stock.txt"
    marker='padded fmt\.Errorf sibling effect needs stable unaddressed lexical scalars or constants|separate a map, pointer or slice read from sibling calls into separate statements';;
   field-snapshot) cmp <(printf 'effect\n01 09\n') "$o/$fixture-stock.txt"
    marker='padded fmt\.Errorf sibling effect needs stable unaddressed lexical scalars or constants';;
   order) marker='sibling expressions mix calls with potentially trapping operands|mixes calls with potentially trapping operands';;
  esac
  grep -E "$marker" "$o/$fixture-translation.txt"
 fi
 rm -rf "$src"
done
sys="$(rustc --print sysroot)/bin"
for p in cargo rustc rustdoc;do ln -s "$sys/$p" "$w/tools/$p"; done
for p in cc gcc ld as ar;do ln -s "$(command -v "$p")" "$w/tools/$p"; done
if PATH="$w/tools" command -v go >/dev/null;then exit 1;fi
for mode in debug release;do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 for fixture in positive mixed-wrap;do
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$w/target-$fixture" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
     "$w/tools/cargo" run --quiet --offline --locked --manifest-path "$o/$fixture-generated/Cargo.toml" "${flags[@]}" >"$o/$fixture-rust-$mode.txt"
  cmp "$o/$fixture-stock.txt" "$o/$fixture-rust-$mode.txt"
 done
done
for mode in omit unit-examples;do
 rc=0
 "$c" translate --stock-stdlib --source "$(go env GOROOT)/src" --package ./mime/quotedprintable --tests "$mode" \
  --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$o/quoted-$mode" >"$o/quoted-$mode-translation.txt" 2>&1||rc=$?
 if [[ $rc != 0 ]];then [[ $rc == 2 && ! -e "$o/quoted-$mode" && ! -L "$o/quoted-$mode" ]];fi
done
