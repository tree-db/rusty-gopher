#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOTOOLCHAIN=local GOPROXY=off
test "$(go env GOARCH):$(go env GOEXPERIMENT):$(go env GOVERSION)" = "amd64::go1.26.3"
export GOWORK=off
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
(cd "$d/upstream/strictjson"; sha256sum -c "$d/oracle/source.sha256"; go test -buildvcs=false -v ./...)
"$w/go2rust" translate --source "$d/upstream/strictjson" --out "$w/rust"
"$w/go2rust" translate --source "$d/upstream/strictjson" --out "$w/repeat"
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/strictjson" ]]; then diff -ru "$d/generated/strictjson" "$w/rust"; fi
for profile in debug release;do
 flags=(); if [[ "$profile" = release ]];then flags+=(--release);fi
 cargo test --locked --offline "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" -- --list > "$w/test-list"
 grep -q 'g_TestValidUnicode: test' "$w/test-list"
 cargo test --locked --offline "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
done
mkdir "$w/go-oracle"; cp "$d/oracle/go.go" "$w/go-oracle/main.go"
cat > "$w/go-oracle/go.mod" <<MOD
module treedb.dev/oracle
go 1.26.0
require treedb.dev/internal/strictjson v0.0.0
replace treedb.dev/internal/strictjson => $d/upstream/strictjson
MOD
(cd "$w/go-oracle";go build -buildvcs=false -o "$w/oracle-go" .)
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg"
mkdir "$w/rust/src/bin"
sed "s/::PKG::/::$pkg::/" "$d/oracle/rust.rs" > "$w/rust/src/bin/oracle.rs"
python3 "$d/oracle/corpus.py" > "$w/corpus"
"$w/oracle-go" < "$w/corpus" > "$w/go.out"
for profile in debug release;do
 flags=(); if [[ "$profile" = release ]];then flags+=(--release);fi
 cargo build --locked --offline "${flags[@]}" --bin oracle --manifest-path "$w/rust/Cargo.toml"
 "$w/rust/target/$profile/oracle" < "$w/corpus" > "$w/rust-$profile.out"
 cmp "$w/go.out" "$w/rust-$profile.out"
done
# Replace generated strict Unicode logic with pure JSON syntax in a disposable tree.
# The untouched translated upstream test must detect both kinds of invalid input.
python3 - "$w/rust/src/ported/valid.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('{',s.index('pub fn g_Valid('))
p.write_text(s[:i+1]+"\nreturn crate::go_std::valid_json(g_raw);\n"+s[i+1:])
PY
if cargo test --locked --offline --manifest-path "$w/rust/Cargo.toml" --lib > "$w/mutation" 2>&1;then exit 1;fi
grep -q 'g_TestValidUnicode .*FAILED' "$w/mutation"
test "$(grep -c 'accepted ' "$w/mutation")" -gt 1
echo "PASS: unchanged upstream Go and generated Rust TestValidUnicode in debug/release, $(wc -l < "$w/corpus") differential inputs, exact re-emission, Unicode-removal control fails"
