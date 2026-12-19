#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
t=$(mktemp -d); trap 'rm -rf -- "$t"' EXIT
cd "$root"; export GOWORK=off GOENV=off GOTOOLCHAIN=local GOPROXY=off
c=${1:-"$t/compiler"}
if [[ $# == 0 ]]; then go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .; fi
(cd benchmarks/path-join/probe; go test -p 1 -gcflags=all=-d=variablemakethreshold=0 -count=1 .)
"$c" translate --source benchmarks/path-join/probe --package . --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$t/crate"
test "$(grep -Fc '.append_borrowed_values(' "$t/crate/src/ported/join.rs")" -eq 3
(cd "$t/crate"; export CARGO_TARGET_DIR="$t/target" CARGO_HOME="$t/cargo" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings; cargo test --offline --locked --lib; cargo test --offline --locked --lib --release)
