#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
t=$(mktemp -d); trap 'rm -rf -- "$t"' EXIT
cd "$root"
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOENV=off
c=${STRCASE_COMPILER:-"$t/compiler"}
if [[ -z ${STRCASE_COMPILER:-} ]]; then go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$c" .; fi
(cd benchmarks/strcase-byte-range/probe; go test -p 1 -count=1 .)
"$c" translate --source benchmarks/strcase-byte-range/probe --package . --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$t/rust"
test "$(grep -Fc '_grange.bytes().iter().copied().enumerate()' "$t/rust/src/ported/bytes.rs")" -eq 3
grep -Fq '.to_vec()' "$t/rust/src/ported/bytes.rs"
(cd "$t/rust"; export CARGO_TARGET_DIR="$t/target" CARGO_HOME="$t/cargo" CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings; cargo test --offline --locked --lib; cargo test --offline --locked --lib --release)
