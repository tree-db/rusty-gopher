#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
(cd "$d/fixtures/namedresult"; go test -buildvcs=false ./...)
for dir in rust repeat; do "$w/go2rust" translate --source "$d/fixtures/namedresult" --out "$w/$dir"; done
diff -ru "$w/rust" "$w/repeat"
cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline
cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline --release
echo "PASS: named and blank result slots, implicit zero, naked and explicit returns, local shadowing"
