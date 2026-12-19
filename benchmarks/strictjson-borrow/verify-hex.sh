#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
c=${1:?provide an absolute go2rust compiler path}
mkdir "$w/go"
printf 'module example.test/hexwindow\ngo 1.26.0\n' > "$w/go/go.mod"
cp "$d/hex-controls.go.in" "$w/go/hex.go"
"$c" translate --source "$w/go" --postprocess none --out "$w/rust"
# Leave an owned, observable Go string and a different parse base alone.
s="$w/rust/src/ported/hex.rs"
test "$(grep -c 'with_values(crate::go_std::parse_uint16_hex_bytes)' "$s")" = 3
grep -q 'go_std::parse_uint16_hex(' "$s"
grep -q 'go_std::parse_uint64_decimal(' "$s"
mod=$(sed -n 's/.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir -p "$w/rust/src/bin"
sed "s/MODULE/$mod/" "$d/hex-controls.rs.in" >"$w/rust/src/bin/hex.rs"
for p in debug release; do
    arg=(); if [[ "$p" == release ]]; then arg+=(--release); fi
    CARGO_TARGET_DIR="$w/target" cargo run --quiet --offline --locked --manifest-path "$w/rust/Cargo.toml" "${arg[@]}" --bin hex
done
echo 'PASS: all 65,536 four-digit values, evaluated-once view, owned snapshot/error, base fallback and bound panics, debug and release'
