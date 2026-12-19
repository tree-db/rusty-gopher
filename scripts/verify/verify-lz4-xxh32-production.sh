#!/usr/bin/env bash
# Independent native digest and streaming oracle for two unchanged Go files.
set -euo pipefail
cd "$(dirname "$0")/../.."
repo=$PWD
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
export GOAMD64=v1 GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$scratch/target"
test "$(go env GOVERSION)" = go1.26.3
cp -R upstream/go-lz4-xxh32 "$scratch/stock"
(cd "$scratch/stock"; sha256sum --check PINNED_SOURCE_SHA256SUMS)
mkdir -p "$scratch/stock/differential" "$scratch/tools"
cp oracle/lz4-xxh32/main.go "$scratch/stock/differential/main.go"
(
    cd "$scratch/stock"
    profile='all=-d=variablemakethreshold=0'
    selection=$(go list -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}} {{.SFiles}}' ./internal/xxh32)
    test "$selection" = '[xxh32zero.go xxh32zero_other.go] [] [xxh32zero_test.go] []'
    go test -p 1 -count=1 -v -gcflags="$profile" ./internal/xxh32 >"$scratch/go-unit.log"
    test "$(grep -c '^--- PASS: Test' "$scratch/go-unit.log")" = 9
    go run -p 1 -gcflags="$profile" ./differential >"$scratch/go.log"
    go run -p 1 -gcflags="$profile" ./differential --allocations >"$scratch/go-alloc.log"
)
grep -Eq '^partial_count 1 1 true true [0-9a-f]{8}$' "$scratch/go.log"
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
for output in check native; do
    "$scratch/go2rust" translate --source "$scratch/stock" --package ./internal/xxh32 \
        --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$scratch/$output"
done
diff -r "$scratch/check" "$scratch/native"
for tool in cargo rustc cc as ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
! PATH="$scratch/tools" command -v go
mod=$(sed -nE 's/^.*pub mod (p_[0-9a-f]+);$/\1/p' "$scratch/native/src/lib.rs")
test -n "$mod"
mkdir -p "$scratch/native/src/bin"
sed "s/MODULE_SLOT/$mod/" oracle/lz4-xxh32/main.rs.in >"$scratch/native/src/bin/observe.rs"
run_rust() {
    PATH="$scratch/tools" RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet \
        --manifest-path "$scratch/native/Cargo.toml" --bin observe "$@"
}
run_rust >"$scratch/debug.log"
run_rust --release >"$scratch/release.log"
cmp "$scratch/go.log" "$scratch/debug.log"
cmp "$scratch/go.log" "$scratch/release.log"
run_rust --release -- --allocations >"$scratch/rust-alloc.log"
sed 's/^alloc /Go allocations\/warm-op /' "$scratch/go-alloc.log"
sed 's/^alloc /Rust allocations\/warm-op /' "$scratch/rust-alloc.log"
# Report an actual bad hash (not just failure to compile the mutated binary).
production="$scratch/native/src/ported/internal/xxh32/xxh32zero.rs"
cp "$production" "$scratch/pristine.rs"
sed -i 's/374761393u32/374761395u32/g' "$production"
if run_rust >"$scratch/mutant-hash.log" 2>&1; then echo 'hash mutant escaped' >&2; exit 1; fi
grep -Fq 'independent one-shot checksum' "$scratch/mutant-hash.log"
# Change only the reported count after partial fills. The hash still matches
# the independent formula; exact stream traces reject this apparent "fix".
python3 - "$scratch/pristine.rs" "$production" <<'PY'
from pathlib import Path
import sys
text = Path(sys.argv[1]).read_text()
begin = text.index('pub fn g_Write(')
end = text.index('pub fn g_updateGo(', begin)
old = text[begin:end]
assert old.count('let mut g_n: i64') == 1
old = old.replace('let mut g_n: i64','let _g_original_count = g_input.len();\nlet mut g_n: i64')
r = old.rindex('return (g_n,')
old = old[:r] + old[r:].replace('return (g_n,','return (_g_original_count,',1)
Path(sys.argv[2]).write_text(text[:begin]+old+text[end:])
PY
run_rust >"$scratch/mutant-count.log"
! cmp -s "$scratch/go.log" "$scratch/mutant-count.log"
grep -Eq '^partial_count 1 16 true true [0-9a-f]{8}$' "$scratch/mutant-count.log"
echo "PASS: $(wc -l < "$scratch/go.log") exact observations per Go-free Rust build, all nine Go roots, two detected defects"
