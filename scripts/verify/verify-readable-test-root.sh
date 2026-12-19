#!/usr/bin/env bash
# Verify the same original Go test files, in native Go and independent Rust test
# binaries. Compare dispositions and raw markers, not tool-specific envelopes.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
base=$(realpath -e "$1"); candidate=$(realpath -e "$2")
mkdir "$3"; out=$(realpath "$3")
root=$(cd "$(dirname "$0")/../.."; pwd)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{primes,contexts,home,rust-only}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for compiler in "$base" "$candidate"; do
  [[ $(go version -m "$compiler" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
done
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/rust-only/$name"; done
for name in cc gcc ar as ld; do ln -s "$(realpath -e "$(command -v "$name")")" "$w/rust-only/$name"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
for case in primes contexts; do
  src="$w/$case"; dir="$out/$case"
  mkdir "$dir"
  printf 'module example.invalid/readable-test-root/%s\n\ngo 1.26.3\n' "$case" >"$src/go.mod"
  cp "$root/oracle/readable-test-root/${case}_test.go.in" "$src/${case}_test.go"
  printf 'package %s\n' "$case" >"$src/doc.go"
  (cd "$src"; go test -p 1 -buildvcs=false -c -o "$w/$case-go")
  translate() {
    local compiler=$1 dest=$2
    shift 2
    "$compiler" translate --source "$src" --package . --tests include --postprocess none --out "$dest" "$@"
  }
  translate "$base" "$w/$case-old-default"
  translate "$candidate" "$dir/default"
  diff -rq "$w/$case-old-default" "$dir/default"
  layouts=(default)
  if [[ $case == primes ]]; then
    translate "$base" "$dir/readable-before" --rust-layout readable
    translate "$candidate" "$dir/readable" --rust-layout readable
    translate "$candidate" "$w/$case-repeat" --rust-layout readable
    diff -rq "$dir/readable" "$w/$case-repeat"
    layouts+=(readable-before readable)
  else
    rc=0
    translate "$candidate" "$w/$case-readable-denied" --rust-layout readable >"$dir/readable-refusal.log" 2>&1 || rc=$?
    [[ $rc == 2 && ! -e "$w/$case-readable-denied" && ! -L "$w/$case-readable-denied" ]]
    grep -Fq '"code":"rust-layout"' "$dir/readable-refusal.log"
    grep -Fq 'readable layout currently requires builtin scalar function signatures' "$dir/readable-refusal.log"
  fi
  for layout in "${layouts[@]}"; do
    for mode in debug release; do
      flags=(); [[ $mode == debug ]] || flags+=(--release)
      target="$w/target-$case-$layout"
      env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
        "$w/rust-only/cargo" test --quiet --offline --locked --lib --no-run --message-format=json --manifest-path "$dir/$layout/Cargo.toml" "${flags[@]}" >"$w/$case-$layout-$mode.jsonl"
    done
  done
  python3 -I -B "$root/oracle/readable-test-root/check.py" "$case" "$dir" "$w"
done
echo 'PASS: legacy bytes unchanged; native Go/Rust test dispositions, raw diagnostics, continuation and terminal behavior match; specialized legacy controls preserved'
