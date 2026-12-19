#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
root=$(cd "${1:?provide full golang.org/x/text@v0.34.0 module path}" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
goflag=-gcflags=all=-d=variablemakethreshold=0
(
 cd "$root"
 printf '%s\n' 'b14cd183aa7f94f7c46a55eb110506efc0ee535ffedfc38d68a4c3d1e25277b3  internal/stringset/set.go' '3f5ac5c72d6fb18f8b0d4f0bd8697fd67ad50a411b693cfa3a3e7f31633eece2  internal/stringset/set_test.go' | sha256sum -c
 go test -buildvcs=false "$goflag" -count=1 -v ./internal/stringset
)
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
for out in rust repeat;do "$w/go2rust" translate --source "$root" --package ./internal/stringset --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$out"; done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/stringset" ]];then diff -ru "$w/rust" "$d/generated/stringset";fi
mkdir -p "$w/go/internal/stringset" "$w/rust/src/bin"
install -m 0644 "$root/internal/stringset/"*.go "$w/go/internal/stringset/"
printf 'module golang.org/x/text\ngo 1.26.0\n' > "$w/go/go.mod"
cp "$d/oracle/stringset/go.go" "$w/go/main.go"
(cd "$w/go"; go build -buildvcs=false "$goflag" -o "$w/oracle-go" .)
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg"
sed "s/SET as set/$pkg as set/" "$d/oracle/stringset/rust.rs" > "$w/rust/src/bin/oracle.rs"
"$w/oracle-go" >"$w/go.out"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags+=(--release);fi
 cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline "${flags[@]}"
 cargo run --manifest-path "$w/rust/Cargo.toml" --locked --offline "${flags[@]}" --bin oracle >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
test "$(tail -2 "$w/go.out")" = $'B 1 65535 65535\nP true'
sed -i 's/(v.clone(), true)/(v.clone(), false)/' "$w/rust/src/go_map.rs"
if cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline --lib >"$w/mutant" 2>&1; then exit 1;fi
grep -q 'g_TestStringSet .*FAILED' "$w/mutant"
echo "PASS: unchanged upstream TestStringSet; $(wc -l < "$w/go.out") identical records, including capacity, saved snapshots and overflow; duplicate check mutation detected"
