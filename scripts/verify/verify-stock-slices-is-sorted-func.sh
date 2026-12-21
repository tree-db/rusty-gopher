#!/usr/bin/env bash
# An already-built candidate is required. Positive original and witness only.
set -euo pipefail
[[ $# == 1 ]]
candidate=$(realpath -e -- "$1")
[[ -x $candidate ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" -V)" == 'rustc 1.93.1 '* ]]
root=$(go env GOROOT)
example_sha=8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2
sort_sha=e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df
printf '%s  %s\n%s  %s\n' "$example_sha" "$root/src/slices/example_test.go" "$sort_sha" "$root/src/slices/sort.go" | sha256sum -c
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{stock,witness,rust-only,home}
go test -p 1 -v -count=1 -run '^ExampleIsSortedFunc$' slices >"$w/native-stock.log" 2>"$w/native-stock.stderr"
grep -F -- '--- PASS: ExampleIsSortedFunc (' "$w/native-stock.log"
[[ ! -s "$w/native-stock.stderr" ]]
cp -- "$root/src/slices/example_test.go" "$w/stock/"
printf 'package slices\n' >"$w/stock/stock.go"
printf 'module example.invalid/is-sorted-func-original\n\ngo 1.26.3\n' >"$w/stock/go.mod"
printf 'module example.invalid/is-sorted-func-witness\n\ngo 1.26.3\n' >"$w/witness/go.mod"
cat >"$w/witness/main.go" <<'GO'
package main

import (
    "fmt"
    seq "slices"
    "strings"
)

func main() {
    a:=[]string{"z","b","c","d"}
    observed:=[]string{"unused","unused","unused","unused","unused","unused"}
    calls:=[]int{0}
    result:=seq.IsSortedFunc(a,func(current,previous string)int{
        slot:=2*calls[0]
        observed[slot]=current
        observed[slot+1]=previous
        calls[0]++
        if current=="d" { a[1]="zz"; return 8 }
        if current<previous { return -9 }
        return 0
    })
    fmt.Println(result,calls[0],observed[0],observed[1],observed[2],observed[3],observed[4],observed[5],a[1])

    ties:=[]string{"A","A","B"}
    closed:=seq.IsSortedFunc[[]string,string](ties,func(current,previous string)int{
        if current==previous { return 0 }
        return 7
    })
    raw:=[]string{"\x7f","\xfe","\xff"}
    rawSorted:=seq.IsSortedFunc(raw,func(current,previous string)int{return strings.Compare(current,previous)})
    fmt.Println(closed,rawSorted)

    var none []string
    one:=[]string{"one"}
    skipped:=[]int{0}
    emptyOK:=seq.IsSortedFunc(none,func(a,b string)int{skipped[0]++; return 0})
    singleOK:=seq.IsSortedFunc(one,func(a,b string)int{skipped[0]++; return 0})
    fmt.Println(emptyOK,singleOK,skipped[0])
}
GO
(cd "$w/witness"; go run -p 1 .) >"$w/native-witness.out" 2>"$w/native-witness.err"
[[ ! -s "$w/native-witness.err" ]]
printf 'false 2 d c c zz unused unused zz\ntrue true\ntrue true 0\n' | cmp -- - "$w/native-witness.out"
"$candidate" translate --source "$w/stock" --package . --tests examples --example-root ExampleIsSortedFunc --postprocess none --out "$w/stock-rust"
"$candidate" translate --source "$w/witness" --package . --tests omit --postprocess none --out "$w/witness-rust"
python3 -B - "$w/stock-rust" "$w/witness-rust" "$example_sha" "$sort_sha" <<'PY'
import json
from pathlib import Path
import sys
stock, witness = map(Path, sys.argv[1:3])
example_sha, sort_sha = sys.argv[3:]
manifest=json.loads((stock/"go2rust-manifest.json").read_bytes())
[row]=[r for r in manifest["files"] if r["go"]=="example_test.go"]
assert row["sha256"]==example_sha and row["role"]=="test"
emitted=(stock/row["rust"]).resolve(strict=True)
assert emitted.is_relative_to(stock/"src") and "crate::go_slices::is_sorted_func(" in emitted.read_text()
selected=json.loads((stock/"go2rust-test-selection.json").read_bytes())["roots"]
assert [r["name"] for r in selected if r["selected"]]==["ExampleIsSortedFunc"]
for crate in (stock,witness):
    profile=json.loads((crate/"go2rust-slices-sort-profile.json").read_bytes())
    assert profile["go_version"]=="go1.26.3" and profile["go_source_sha256"]["src/slices/sort.go"]==sort_sha
PY
# Only remove private packaging copies, never the real GOROOT source.
rm -r -- "$w/stock" "$w/witness"
for tool in rustc rustdoc cargo; do ln -s -- "$sys/$tool" "$w/rust-only/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(command -v "$tool")" "$w/rust-only/$tool"; done
! PATH="$w/rust-only" command -v go
build() {
  local target=$1; shift
  env -i PATH="$w/rust-only" HOME="$w/home" CARGO_TARGET_DIR="$target" CARGO_HOME="$w/home/cargo" \
    CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_NET_OFFLINE=true "$w/rust-only/cargo" "$@"
}
for mode in debug release; do
  flags=(); [[ $mode == debug ]] || flags+=(--release)
  (cd "$w/stock-rust"; build "$w/stock-target" test --offline --locked --lib --quiet "${flags[@]}") >"$w/stock-$mode.log" 2>"$w/stock-$mode.build"
  grep -F '1 passed; 0 failed' "$w/stock-$mode.log"
  (cd "$w/witness-rust"; build "$w/witness-target" build --offline --locked --quiet "${flags[@]}") >"$w/witness-$mode.build" 2>&1
  env -i PATH="$w/rust-only" HOME="$w/home" "$w/witness-target/$mode/go2rust-output" >"$w/witness-$mode.out" 2>"$w/witness-$mode.err"
  cmp -- "$w/native-witness.out" "$w/witness-$mode.out"
  cmp -- "$w/native-witness.err" "$w/witness-$mode.err"
done
echo 'PASS: unchanged stock IsSortedFunc plus live comparator-order witness'
