#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
c=${1:?provide absolute compiler path}
mkdir "$w/go"; printf 'module example.test/cursor\ngo 1.26.0\n' > "$w/go/go.mod"
cp "$d/control.go.in" "$w/go/cursor.go"
"$c" translate --source "$w/go" --postprocess none --out "$w/rs"
test "$(grep -c 'with_values(|mut _g_byte_cursor' "$w/rs/src/ported/cursor.rs")" = 3
mkdir -p "$w/go/cmd/ref" "$w/rs/src/bin";cp "$d/control-driver.go.in" "$w/go/cmd/ref/main.go"
mod=$(sed -n 's/.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rs/src/lib.rs")
test -n "$mod";sed "s/MODULE/$mod/" "$d/control-driver.rs.in" >"$w/rs/src/bin/controls.rs"
(cd "$w/go";go run -buildvcs=false ./cmd/ref) >"$w/expected"
test "$(wc -l <"$w/expected")" = 1177
for profile in debug release; do
 arg=(); if [[ "$profile" == release ]];then arg+=(--release);fi
 CARGO_TARGET_DIR="$w/target" cargo run --quiet --offline --locked --manifest-path "$w/rs/Cargo.toml" "${arg[@]}" --bin controls > "$w/actual"
 cmp "$w/expected" "$w/actual"
done
echo 'PASS: 1,177 native Go/Rust view, alias, mutation, capacity, nil and precise panic records per profile'
