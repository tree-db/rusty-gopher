#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$d/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
c=${1:?provide the go2rust compiler path}
(cd "$root/upstream/strictjson"; sha256sum --check "$d/SHA256SUMS")
"$c" translate --source "$root/upstream/strictjson" --out "$w/rust"
mod=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir -p "$w/rust/src/bin"
sed "s/MODULE/$mod/" "$d/views.rs.in" >"$w/rust/src/bin/views.rs"
for prof in debug release; do
    opt=(); if [[ "$prof" == release ]]; then opt+=(--release); fi
    CARGO_TARGET_DIR="$w/target" cargo run --quiet --offline --locked --manifest-path "$w/rust/Cargo.toml" "${opt[@]}" --bin views
done
echo "PASS: nine live-view alias, nil, empty and sentinel checks in debug and release"
