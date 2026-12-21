#!/usr/bin/env bash
# Translate an unchanged stock example and an independent positive trace.
# An optional second argument keeps raw evidence in a new directory.
set -euo pipefail
[[ $# == 1 || $# == 2 ]]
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
evidence=${2:-"$w/evidence"}
mkdir -- "$evidence"
evidence=$(realpath -e -- "$evidence")
mkdir "$evidence"/{stock,witness}
{
  printf 'Compiler SHA-256: %s\n' "$(sha256sum "$candidate" | cut -d ' ' -f 1)"
  go version
  "$sys/rustc" --version --verbose
  "$sys/cargo" --version
} >"$evidence/TOOLCHAINS.txt"
run_logged() {
  local out=$1; shift
  if ! "$@" >"$out.stdout" 2>"$out.stderr"; then
    cat -- "$out.stdout" "$out.stderr" >&2
    return 1
  fi
}
run_logged "$evidence/stock/go" go test -p 1 -v -count=1 -run '^ExampleBinarySearchFunc$' slices
grep -F -- '--- PASS: ExampleBinarySearchFunc (' "$evidence/stock/go.stdout"
[[ ! -s "$evidence/stock/go.stderr" ]]
cp -- "$root/src/slices/example_test.go" "$w/stock/"
printf 'package slices\n' >"$w/stock/stock.go"
printf 'module example.invalid/stock-record-binary-search\n\ngo 1.26.3\n' >"$w/stock/go.mod"
printf 'package witness\n' >"$w/witness/witness.go"
printf 'module example.invalid/record-binary-search-witness\n\ngo 1.26.3\n' >"$w/witness/go.mod"
cat >"$w/witness/example_test.go" <<'GO'
package witness_test

import (
	"fmt"
	seq "slices"
	"strings"
)

func Example() {
	type person struct {
		Name string
		Age int
	}
	people := []person{{"Aaron", 1}, {"Bob", 2}, {"Bob", 3}, {"Cora", 4}}
	alias := people[:]
	visited, targets, calls := []int{0,0,0,0}, []int{0,0,0,0}, []int{0}
	at, found := seq.BinarySearchFunc(people, people[2], func(item, target person) int {
		k := calls[0]
		visited[k] = item.Age
		targets[k] = target.Age
		calls[0]++
		if item.Age == 2 {
			alias[1] = person{"Bob", 22}
		}
		if item.Age == 3 {
			alias[2] = person{"Bob", 30}
		}
		return strings.Compare(item.Name, target.Name)
	})
	fmt.Println("hit:", at, found, calls[0])
	fmt.Println(visited)
	fmt.Println(targets)
	first := people[1].Age
	second := people[2].Age
	fmt.Println("backing:", first, second)

	separated := []person{{"A", 1}, {"C", 3}, {"E", 5}}
	gapTrace, gapCalls := []int{0,0,0}, []int{0}
	gap, gapFound := seq.BinarySearchFunc[[]person, person, person](separated, person{"D",9}, func(item, target person) int {
		gapTrace[gapCalls[0]] = item.Age
		gapCalls[0]++
		if item.Name < target.Name { return -7 }
		if item.Name > target.Name { return 9 }
		return 0
	})
	fmt.Println("gap:", gap, gapFound)
	fmt.Println(gapTrace)
	endTrace, endCalls := []int{0,0,0}, []int{0}
	beyond, beyondFound := seq.BinarySearchFunc(separated, person{"Z",0}, func(item, target person) int {
		endTrace[endCalls[0]] = item.Age
		endCalls[0]++
		return strings.Compare(item.Name, target.Name)
	})
	fmt.Println("end:", beyond, beyondFound)
	fmt.Println(endTrace)

	var nilRows []person
	emptyRows := []person{}
	skipped := []int{0}
	nilAt, nilFound := seq.BinarySearchFunc(nilRows, person{"",0}, func(a,b person) int { skipped[0]++; return 0 })
	emptyAt, emptyFound := seq.BinarySearchFunc(emptyRows, person{"",0}, func(a,b person) int { skipped[0]++; return 0 })
	fmt.Println("empty:", nilAt, nilFound, emptyAt, emptyFound, skipped[0])
	// Output:
	// hit: 1 true 4
	// [3 2 1 22]
	// [3 3 3 3]
	// backing: 22 30
	// gap: 2 false
	// [3 5 5]
	// end: 3 false
	// [3 5 0]
	// empty: 0 false 0 false 0
}
GO
(cd "$w/witness"; run_logged "$evidence/witness/go" go test -p 1 -v -count=1 -run '^Example$' .)
grep -F -- '--- PASS: Example (' "$evidence/witness/go.stdout"
[[ ! -s "$evidence/witness/go.stderr" ]]
run_logged "$evidence/stock/translate" "$candidate" translate --source "$w/stock" --package . --tests examples \
  --example-root ExampleBinarySearchFunc --postprocess none --out "$w/stock-rust"
run_logged "$evidence/witness/translate" "$candidate" translate --source "$w/witness" --package . --tests examples \
  --example-root Example --postprocess none --out "$w/witness-rust"
witness_sha=$(sha256sum "$w/witness/example_test.go")
python3 -B - "$w/stock-rust" "$w/witness-rust" "$example_sha" "$sort_sha" "$witness_sha" <<'PY'
import json
from pathlib import Path
import sys
stock, witness = map(Path, sys.argv[1:3])
example_sha, sort_sha, witness_sha = sys.argv[3:]
for crate, root, digest in ((stock, "ExampleBinarySearchFunc", example_sha), (witness, "Example", witness_sha.split()[0])):
    manifest=json.loads((crate/"go2rust-manifest.json").read_bytes())
    [row]=[r for r in manifest["files"] if r["go"]=="example_test.go"]
    assert row["sha256"]==digest and row["role"]=="test"
    emitted=(crate/row["rust"]).resolve(strict=True)
    assert emitted.is_relative_to(crate/"src") and "crate::go_slices::binary_search_func(" in emitted.read_text()
    selected=json.loads((crate/"go2rust-test-selection.json").read_bytes())["roots"]
    assert [r["name"] for r in selected if r["selected"]]==[root]
    profile=json.loads((crate/"go2rust-slices-sort-profile.json").read_bytes())
    assert profile["go_version"]=="go1.26.3" and profile["go_source_sha256"]["src/slices/sort.go"]==sort_sha
PY
if [[ $# == 2 ]]; then
  # Preserve the files independently of the packaged Go modules and Rust build trees.
  for crate in stock witness; do
    cp -- "$w/$crate/example_test.go" "$evidence/$crate/example_test.go"
    cp -R -- "$w/$crate-rust" "$evidence/$crate/crate"
  done
  cp -- "$root/LICENSE" "$evidence/LICENSE-Go"
  printf '%s  src/slices/sort.go\n' "$sort_sha" >"$evidence/stock/stdlib-source.sha256"
fi
# Remove only the private packaging copies before offline Rust testing.
rm -r -- "$w/stock" "$w/witness"
for tool in rustc rustdoc cargo; do ln -s -- "$sys/$tool" "$w/rust-only/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(command -v "$tool")" "$w/rust-only/$tool"; done
! PATH="$w/rust-only" command -v go
build() {
  local target=$1; shift
  env -i PATH="$w/rust-only" HOME="$w/home" CARGO_TARGET_DIR="$target" CARGO_HOME="$w/home/cargo" \
    CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_NET_OFFLINE=true "$w/rust-only/cargo" "$@"
}
for crate in stock witness; do
  for mode in debug release; do
    flags=(); [[ $mode == debug ]] || flags+=(--release)
    (cd "$w/$crate-rust"; run_logged "$evidence/$crate/rust-$mode" \
      build "$w/$crate-target" test --offline --locked --lib --quiet "${flags[@]}")
    grep -F '1 passed; 0 failed' "$evidence/$crate/rust-$mode.stdout"
  done
done
echo 'PASS: unchanged stock BinarySearchFunc plus comparator re-read and by-value target witness'
