#!/usr/bin/env bash
# The same Rust source file participates in both Cargo's normal and test targets.
# Exercise real rustfix: testing the raw generated tree alone misses this regression.
set -euo pipefail
[[ $# == 1 || $# == 2 ]] || { echo "usage: $0 CANDIDATE [LEGACY_BASELINE]" >&2; exit 2; }
compiler=$(realpath -e "$1")
baseline=${2:+$(realpath -e "$2")}
root=$(cd "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
cp -R "$root/oracle/readable-private-bridge/module" "$w/go"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
go version; rustc --version; cargo --version
(cd "$w/go"; go test -count=1 -v ./...) | tee "$w/go-tests"
for t in TestPrimes TestAcrossFiles TestExternal; do grep -q "^--- PASS: $t " "$w/go-tests"; done

# Remove Go and user Cargo config from the Rust stage; do NOT silence rustc
# warnings with RUSTFLAGS=-Awarnings, since that disables rustfix suggestions.
mkdir -p "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc ar as ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
cargo_native() {
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" \
    CARGO_TARGET_DIR="$w/target-$kind" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 \
    "$w/tools/cargo" "$@" --locked --offline --manifest-path "$out/Cargo.toml"
}
translate() {
  "$1" translate --source "$w/go" --package "$pkg" --tests include \
    --rust-layout "$2" --postprocess "$3" --out "$4"
}
for kind in bin lib; do
  if [[ $kind == bin ]]; then pkg=.; want=(test_primes); else pkg=./primeutil; want=(test_across_files test_external); fi
  out="$w/$kind"
  translate "$compiler" readable none "$out"
  if [[ -n $baseline ]]; then
    translate "$baseline" legacy none "$w/$kind-legacy-before"
    translate "$compiler" legacy none "$w/$kind-legacy-after"
    diff -rq "$w/$kind-legacy-before" "$w/$kind-legacy-after"
  fi
  cargo_native fix --allow-no-vcs --all-targets
  cargo_native check --all-targets
  for mode in debug release; do
    args=(); [[ $mode == debug ]] || args+=(--release)
    cargo_native test "${args[@]}" >"$w/results"
    for t in "${want[@]}"; do grep -E "^test [^ ]+::$t \.\.\. ok$" "$w/results"; done
  done
  if [[ $kind == lib ]]; then
    # A different Go package in the same generated Rust crate must not gain access.
    # Merely checking privacy from another Rust crate would miss pub(crate) leaks.
    cp "$out/src/lib.rs" "$w/lib-before-probe.rs"
    for probe in 'from_sibling(1)' 'test_only(1)' 'HIDDEN_LIMIT'; do
      name=${probe%%(*}
      cp "$w/lib-before-probe.rs" "$out/src/lib.rs"
      printf '\nmod outsider { fn probe() { let _ = crate::primeutil::%s; } }\n' "$probe" >>"$out/src/lib.rs"
      if cargo_native check --all-targets >"$w/private-negative" 2>&1; then
        echo "FAIL: same-crate outsider can access $name" >&2; exit 1
      fi
      # Each negative is a separate build: one private item cannot hide a leak in another.
      grep -E '^error\[E0603\]: (function|constant)( import)? `'"$name"'` is private' "$w/private-negative" | head -n 1
    done
    cp "$w/lib-before-probe.rs" "$out/src/lib.rs"
  fi
  # Also cover the full user-facing postprocessing pipeline if rustfmt is installed.
  if command -v rustfmt >/dev/null && cargo fmt --version >/dev/null 2>&1; then
    out="$w/$kind-postprocessed"
    translate "$compiler" readable fix "$out"
    cargo_native test >"$w/results"
    for t in "${want[@]}"; do grep -E "^test [^ ]+::$t \.\.\. ok$" "$w/results"; done
  else
    echo 'rustfmt unavailable: tested real cargo fix/check, not cargo fmt'
  fi
done
echo 'PASS: private aliases survive rustfix without escaping the Go package'
