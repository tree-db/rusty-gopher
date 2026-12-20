#!/usr/bin/env bash
set -euo pipefail
if [[ $# != 2 ]]; then
  echo 'Usage: verify-gbe-benchmark-loop.sh EXISTING_GO2RUST EXACT_UPSTREAM_MAIN_TEST_GO' >&2
  exit 2
fi
compiler=$(realpath -- "$1")
original=$(realpath -- "$2")
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 GOTELEMETRY=off
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 CARGO_NET_OFFLINE=true
test "$(go env GOVERSION)" = go1.26.3
sysroot=$(rustc --print sysroot)
rustc="$sysroot/bin/rustc"
cargo="$sysroot/bin/cargo"
test "$("$rustc" --version | awk '{print $2}')" = 1.93.1
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
mkdir "$w/original" "$w/observe" "$w/tools" "$w/home" "$w/cargo"
for tool in cc gcc as ar ld; do
  if loc=$(command -v "$tool"); then ln -s "$(realpath -- "$loc")" "$w/tools/$tool"; fi
done
native() (
  export PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/cargo" RUSTC="$rustc"
  unset CARGO_ENCODED_RUSTFLAGS RUSTFLAGS RUSTC_WRAPPER RUSTC_WORKSPACE_WRAPPER
  if command -v go >/dev/null; then echo 'Go unexpectedly available to Cargo' >&2; exit 1; fi
  "$cargo" "$@"
)
printf 'module example.invalid/gobyexample/testing-and-benchmarking\n\ngo 1.26.3\n' >"$w/original/go.mod"
cp -- "$original" "$w/original/main_test.go"
printf '%s  %s\n' 4070ecf5d264e90d2d8ddb6f456e7d8430562fe804961de80690a340ab44a17e "$w/original/main_test.go" | sha256sum --check --strict -
test "$(git hash-object --no-filters -- "$w/original/main_test.go")" = 334ec5ba2824c4a1a2fb43da28669d94ac9f8e4a
# Only assert names and counts, never native timing metrics.
(cd "$w/original"; go test -p 1 -buildvcs=false -count=1 -v -run '^TestIntMin(Basic|TableDriven)$' .) >"$w/original.go.units"
(cd "$w/original"; go test -p 1 -buildvcs=false -count=1 -run '^$' -bench '^BenchmarkIntMin$' -benchtime=3x .) >"$w/original.go.work"
grep -Eq '^--- PASS: TestIntMinBasic [(]' "$w/original.go.units"
grep -Eq '^--- PASS: TestIntMinTableDriven [(]' "$w/original.go.units"
test "$(grep -c '^    --- PASS: TestIntMinTableDriven/' "$w/original.go.units")" = 5
grep -Eq '^BenchmarkIntMin(-[0-9]+)?[[:space:]]+3[[:space:]]+' "$w/original.go.work"
translate() {
  local source=$1 count=$2 out=$3; shift 3
  local post=()
  if [[ -n ${RG_BENCH_LOOP_POSTPROCESS:-} ]]; then post=(--postprocess "$RG_BENCH_LOOP_POSTPROCESS"); fi
  "$compiler" translate --source "$source" --package . --tests include --bench-replay "$count" "${post[@]}" --out "$out" "$@"
}
translate "$w/original" 3 "$w/translated"
python3 -I - "$w/translated" <<'PY'
import json
import sys
from pathlib import Path
out = Path(sys.argv[1])
manifest = json.loads((out / "go2rust-manifest.json").read_text())
receipt = json.loads((out / "go2rust-benchmark-replay.json").read_text())
assert (out / "src/lib.rs").is_file() and not (out / "src/main.rs").exists()
assert manifest["files"][0]["go"] == "main_test.go", manifest
assert len(manifest["files"]) == 1, manifest
assert receipt["iterations"] == 3 and len(receipt["roots"]) == 1, receipt
root = receipt["roots"][0]
assert root["name"] == "BenchmarkIntMin" and root["go"] == "main_test.go" and root["reset_timer_markers"] == 0, receipt
PY
printf 'module example.invalid/loop-witness\n\ngo 1.26.3\n' >"$w/observe/go.mod"
cat >"$w/observe/main_test.go" <<'GO'
package main

import "testing"

func BenchmarkWitness(b *testing.B) {
	count, total := 0, 0
	for b.Loop() {
		count++
		if count%2 == 0 {
			continue
		}
		total += count
	}
	if count != 3 || total != 4 {
		panic("wrong observed iterations")
	}
}
GO
(cd "$w/observe"; go test -p 1 -buildvcs=false -count=1 -run '^$' -bench '^BenchmarkWitness$' -benchtime=3x .) >"$w/observe.go.work"
grep -Eq '^BenchmarkWitness(-[0-9]+)?[[:space:]]+3[[:space:]]+' "$w/observe.go.work"
translate "$w/observe" 3 "$w/observed-rust"
translate "$w/observe" 4 "$w/different-count-rust"
for profile in debug release; do
  flags=(); if [[ "$profile" == release ]]; then flags+=(--release); fi
  export CARGO_TARGET_DIR="$w/target-original-$profile"
  native test --offline --locked --lib --manifest-path "$w/translated/Cargo.toml" "${flags[@]}" -- --test-threads=1 >"$w/units-$profile" 2>&1 || { cat "$w/units-$profile"; exit 1; }
  grep -Eq '^test .*::g_TestIntMinBasic \.\.\. ok$' "$w/units-$profile"
  grep -Eq '^test .*::g_TestIntMinTableDriven \.\.\. ok$' "$w/units-$profile"
  grep -Eq '^test .*::g_BenchmarkIntMin \.\.\. ignored' "$w/units-$profile"
  grep -Eq '^test result: ok\. 2 passed; 0 failed; 1 ignored;' "$w/units-$profile"
  native test --offline --locked --lib --manifest-path "$w/translated/Cargo.toml" "${flags[@]}" -- --ignored --test-threads=1 >"$w/original-work-$profile" 2>&1 || { cat "$w/original-work-$profile"; exit 1; }
  grep -Eq '^test .*::g_BenchmarkIntMin \.\.\. ok$' "$w/original-work-$profile"
  grep -Eq '^test result: ok\. 1 passed; 0 failed; 0 ignored;.*2 filtered out;' "$w/original-work-$profile"
  CARGO_TARGET_DIR="$w/target-observe-$profile" native test --offline --locked --lib --manifest-path "$w/observed-rust/Cargo.toml" "${flags[@]}" -- --ignored --test-threads=1 >"$w/count-$profile" 2>&1 || { cat "$w/count-$profile"; exit 1; }
  grep -Eq '^test .*::g_BenchmarkWitness \.\.\. ok$' "$w/count-$profile"
  rc=0
  CARGO_TARGET_DIR="$w/target-mismatch-$profile" native test --offline --locked --lib --manifest-path "$w/different-count-rust/Cargo.toml" "${flags[@]}" -- --ignored --test-threads=1 >"$w/mismatch-$profile" 2>&1 || rc=$?
  [[ "$rc" == 101 ]] || { cat "$w/mismatch-$profile"; exit 1; }
  grep -Eq '^test .*::g_BenchmarkWitness \.\.\. FAILED$' "$w/mismatch-$profile"
  grep -Fxq 'wrong observed iterations' "$w/mismatch-$profile"
done
for kind in break mixed nested; do
  d="$w/$kind"
  mkdir "$d"
  cp "$w/observe/go.mod" "$d"
  printf 'package main\nimport "testing"\n' >"$d/main_test.go"
  case "$kind" in
    break) body='for b.Loop(){break}'; reason='requires a completed fixed loop';;
    mixed) body='for b.Loop(){_ = b.N}'; reason='does not mix benchmark control methods or B.N';;
    nested) body='if true { for b.Loop(){} }'; reason='one top-level for b.Loop()';;
  esac
  printf 'func BenchmarkBad(b *testing.B){ %s }\n' "$body" >>"$d/main_test.go"
  (cd "$d"; go test -p 1 -buildvcs=false -run '^$' . >/dev/null)
  rc=0
  translate "$d" 3 "$w/rejected-$kind" >"$w/refusal-$kind" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$w/rejected-$kind" ]] || { cat "$w/refusal-$kind"; exit 1; }
  grep -Fq "$reason" "$w/refusal-$kind"
done
echo 'PASS: unchanged two original unit roots and explicit BenchmarkIntMin, live iteration witness, reached mismatch and three deliberate refusals; no timing comparison'
