#!/usr/bin/env bash
# Translate both unchanged stock extrema examples and an independent positive trace.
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
persist=0; [[ $# != 2 ]] || persist=1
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
  local out=$1 rc=0; shift
  "$@" >"$out.stdout" 2>"$out.stderr" || rc=$?
  printf '%s\n' "$rc" >"$out.exit-status"
  if [[ $rc != 0 ]]; then cat -- "$out.stdout" "$out.stderr" >&2; fi
  return "$rc"
}
run_translation() {
  local cohort=$1 rc=0; shift
  run_logged "$evidence/$cohort/translate" "$candidate" translate --source "$w/$cohort" --package . \
    --tests examples "$@" --postprocess none --out "$w/$cohort-rust" || rc=$?
  if [[ $persist == 1 && -d $w/$cohort-rust ]]; then
    cp -R -- "$w/$cohort-rust" "$evidence/$cohort/crate"
  fi
  return "$rc"
}
cp -- "$root/src/slices/example_test.go" "$w/stock/"
printf 'package slices\n' >"$w/stock/stock.go"
printf 'module example.invalid/stock-record-extrema\n\ngo 1.26.3\n' >"$w/stock/go.mod"
printf 'package witness\n' >"$w/witness/witness.go"
printf 'module example.invalid/record-extrema-witness\n\ngo 1.26.3\n' >"$w/witness/go.mod"
cat >"$w/witness/example_test.go" <<'GO'
package witness_test

import (
	"fmt"
	stock "slices"
)

func Example() {
	type row struct {
		Label string
		Rank int
	}
	low := []row{{"start",10}, {"candidate",4}, {"tie",5}, {"later",9}}
	alias := low[:]
	seen, current, calls := []int{0,0,0}, []int{0,0,0}, []int{0}
	minimum := stock.MinFunc(low, func(a, b row) int {
		k := calls[0]
		seen[k] = a.Rank
		current[k] = b.Rank
		calls[0]++
		if a.Rank == 4 { alias[1] = row{"reread",5} }
		if a.Rank == 5 { alias[1] = row{"backing-new",100} }
		return a.Rank - b.Rank
	})
	fmt.Println("min:", minimum.Label, minimum.Rank)
	fmt.Println(seen)
	fmt.Println(current)
	fmt.Println("backing:", low[1].Rank)

	high := []row{{"start",4}, {"first-top",9}, {"second-top",9}, {"low",2}}
	maximum := stock.MaxFunc[[]row,row](high, func(a, b row) int { return a.Rank - b.Rank })
	fmt.Println("max:", maximum.Label, maximum.Rank)

	one := []row{{"only",7}}
	skipped := []int{0}
	single := stock.MinFunc(one, func(a,b row) int {
		skipped[0]++
		return a.Rank - b.Rank
	})
	fmt.Println("single:", single.Label, single.Rank, skipped[0])
	// Output:
	// min: reread 5
	// [4 5 9]
	// [10 5 5]
	// backing: 100
	// max: first-top 9
	// single: only 7 0
}
GO
witness_sha=774841b504116c3816f26a34aa47069bf5f74aaf23caaef9610a62fa33d39ba9
printf '%s  %s\n' "$witness_sha" "$w/witness/example_test.go" | sha256sum -c
if [[ $persist == 1 ]]; then
  cp -- "$root/LICENSE" "$evidence/LICENSE-Go"
  for cohort in stock witness; do
    cp -- "$w/$cohort/example_test.go" "$evidence/$cohort/example_test.go"
  done
  printf '%s  src/slices/example_test.go\n%s  src/slices/sort.go\n' "$example_sha" "$sort_sha" >"$evidence/stock/stdlib-source.sha256"
  printf '%s  example_test.go\n' "$witness_sha" >"$evidence/witness/witness-source.sha256"
fi
run_logged "$evidence/stock/go" go test -p 1 -v -count=1 -run '^Example(MinFunc|MaxFunc)$' slices
grep -F -- '--- PASS: ExampleMinFunc (' "$evidence/stock/go.stdout"
grep -F -- '--- PASS: ExampleMaxFunc (' "$evidence/stock/go.stdout"
[[ ! -s "$evidence/stock/go.stderr" ]]
(cd "$w/witness"; run_logged "$evidence/witness/go" go test -p 1 -v -count=1 -run '^Example$' .)
grep -F -- '--- PASS: Example (' "$evidence/witness/go.stdout"
[[ ! -s "$evidence/witness/go.stderr" ]]
run_translation stock --example-root ExampleMinFunc --example-root ExampleMaxFunc
run_translation witness --example-root Example
python3 -B - "$w/stock-rust" "$w/witness-rust" "$example_sha" "$sort_sha" "$witness_sha" <<'PY'
import json
from pathlib import Path
import sys
stock, witness = map(Path, sys.argv[1:3])
example_sha, sort_sha, witness_sha = sys.argv[3:]
for crate, roots, digest in ((stock, {"ExampleMinFunc", "ExampleMaxFunc"}, example_sha),
                             (witness, {"Example"}, witness_sha)):
    manifest=json.loads((crate/"go2rust-manifest.json").read_bytes())
    [row]=[r for r in manifest["files"] if r["go"]=="example_test.go"]
    assert row["sha256"]==digest and row["role"]=="test"
    emitted=(crate/row["rust"]).resolve(strict=True)
    assert emitted.is_relative_to(crate/"src") and "crate::go_slices::record_extreme_func(" in emitted.read_text()
    selected=json.loads((crate/"go2rust-test-selection.json").read_bytes())["roots"]
    assert {r["name"] for r in selected if r["selected"]}==roots
    profile=json.loads((crate/"go2rust-slices-sort-profile.json").read_bytes())
    assert profile["go_version"]=="go1.26.3" and profile["go_source_sha256"]["src/slices/sort.go"]==sort_sha
PY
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
  count=1; [[ $crate != stock ]] || count=2
  for mode in debug release; do
    flags=(); [[ $mode == debug ]] || flags+=(--release)
    (cd "$w/$crate-rust"; run_logged "$evidence/$crate/rust-$mode" \
      build "$w/$crate-target" test --offline --locked --lib --quiet "${flags[@]}")
    grep -F "$count passed; 0 failed" "$evidence/$crate/rust-$mode.stdout"
  done
done
echo 'PASS: unchanged stock MinFunc/MaxFunc plus live replacement, first-tie and by-value winner witness'
