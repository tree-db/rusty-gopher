#!/usr/bin/env bash
# Translate the unchanged stock sort.Find example and a separate positive callback trace.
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
example_sha=c65e8f2f0dab440d8f27a42c27199279f37256d4ef276863a7fd556529f4274d
sort_sha=78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686
printf '%s  %s\n%s  %s\n' "$example_sha" "$root/src/sort/example_search_test.go" "$sort_sha" "$root/src/sort/search.go" | sha256sum -c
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
cp -- "$root/src/sort/example_search_test.go" "$w/stock/"
printf 'package sort\n' >"$w/stock/stock.go"
printf 'module example.invalid/stock-sort-find\n\ngo 1.26.3\n' >"$w/stock/go.mod"
printf 'package witness\n' >"$w/witness/witness.go"
printf 'module example.invalid/sort-find-witness\n\ngo 1.26.3\n' >"$w/witness/go.mod"
cat >"$w/witness/example_test.go" <<'GO'
package witness_test

import (
	"fmt"
	order "sort"
)

func measuredLength(rows, calls []int) int {
	calls[0]++
	return len(rows)
}

func Example() {
	rows := []int{1,3,3,5}
	probes, hits, lengths, ready := []int{0,0,0,0}, []int{0}, []int{0}, []int{0}
	hit, found := order.Find(measuredLength(rows,lengths), func(i int) int {
		k := hits[0]
		probes[k] = i
		hits[0]++
		if k == 0 { ready[0] = lengths[0] }
		return 3 - rows[i]
	})
	hitCalls := hits[0]
	lengthCalls := lengths[0]
	lengthBeforeCompare := ready[0]
	fmt.Println("hit:", hit, found, hitCalls, lengthCalls, lengthBeforeCompare)
	fmt.Println(probes)

	inside, insideCalls := []int{0,0,0}, []int{0}
	gap, gapFound := order.Find(len(rows), func(i int) int {
		inside[insideCalls[0]] = i
		insideCalls[0]++
		return 4 - rows[i]
	})
	gapCalls := insideCalls[0]
	fmt.Println("gap:", gap, gapFound, gapCalls)
	fmt.Println(inside)

	tail, tailCalls := []int{0,0}, []int{0}
	end, endFound := order.Find(len(rows), func(i int) int {
		tail[tailCalls[0]] = i
		tailCalls[0]++
		return 7 - rows[i]
	})
	endCalls := tailCalls[0]
	fmt.Println("end:", end, endFound, endCalls)
	fmt.Println(tail)
	// Output:
	// hit: 1 true 4 1 1
	// [2 1 0 1]
	// gap: 3 false 3
	// [2 3 3]
	// end: 4 false 2
	// [2 3]
}
GO
witness_sha=20740da4324a17f84ba21636b0906274fbc5d94ffcfb7367efd7291f9ef06569
printf '%s  %s\n' "$witness_sha" "$w/witness/example_test.go" | sha256sum -c
if [[ $persist == 1 ]]; then
  cp -- "$root/LICENSE" "$evidence/LICENSE-Go"
  cp -- "$w/stock/example_search_test.go" "$evidence/stock/"
  cp -- "$w/witness/example_test.go" "$evidence/witness/"
  printf '%s  src/sort/example_search_test.go\n%s  src/sort/search.go\n' "$example_sha" "$sort_sha" >"$evidence/stock/stdlib-source.sha256"
  printf '%s  example_test.go\n' "$witness_sha" >"$evidence/witness/witness-source.sha256"
fi
run_logged "$evidence/stock/go" go test -p 1 -v -count=1 -run '^ExampleFind$' sort
grep -F -- '--- PASS: ExampleFind (' "$evidence/stock/go.stdout"
[[ ! -s "$evidence/stock/go.stderr" ]]
(cd "$w/witness"; run_logged "$evidence/witness/go" go test -p 1 -v -count=1 -run '^Example$' .)
grep -F -- '--- PASS: Example (' "$evidence/witness/go.stdout"
[[ ! -s "$evidence/witness/go.stderr" ]]
run_translation stock --example-root ExampleFind
run_translation witness --example-root Example
python3 -B - "$w/stock-rust" "$w/witness-rust" "$example_sha" "$sort_sha" "$witness_sha" <<'PY'
import json
from pathlib import Path
import sys
stock, witness = map(Path, sys.argv[1:3])
example_sha, sort_sha, witness_sha = sys.argv[3:]
for crate, roots, digest, basename in (
    (stock, {"ExampleFind"}, example_sha, "example_search_test.go"),
    (witness, {"Example"}, witness_sha, "example_test.go"),
):
    manifest=json.loads((crate/"go2rust-manifest.json").read_bytes())
    [row]=[r for r in manifest["files"] if r["go"]==basename]
    assert row["sha256"]==digest and row["role"]=="test"
    emitted=(crate/row["rust"]).resolve(strict=True)
    assert emitted.is_relative_to(crate/"src") and "crate::go_sort_find::find(" in emitted.read_text()
    selected=json.loads((crate/"go2rust-test-selection.json").read_bytes())["roots"]
    assert {r["name"] for r in selected if r["selected"]}==roots
    profile=json.loads((crate/"go2rust-sort-find-profile.json").read_bytes())
    assert profile=={"source":"src/sort/search.go","sha256":sort_sha,"go_profile":"go1.26.3-linux-amd64-v1"}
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
  for mode in debug release; do
    flags=(); [[ $mode == debug ]] || flags+=(--release)
    (cd "$w/$crate-rust"; run_logged "$evidence/$crate/rust-$mode" \
      build "$w/$crate-target" test --offline --locked --lib --quiet "${flags[@]}")
    grep -F "1 passed; 0 failed" "$evidence/$crate/rust-$mode.stdout"
  done
done
echo 'PASS: unchanged stock sort.Find and separate ordered midpoint, final equality and eager length witness'
