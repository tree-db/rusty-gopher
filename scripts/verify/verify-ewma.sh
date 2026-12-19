#!/usr/bin/env bash
# Whole original exponentially weighted moving average package with its tests.
set -euo pipefail
cd "$(dirname "$0")/../.."
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$scratch/target"
test "$(go env GOVERSION)" = go1.26.3
cp -R upstream/go-ewma "$scratch/original"
(
    cd "$scratch/original"
    sha256sum --check PINNED_SOURCE_SHA256SUMS
    test "$(go list -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}}' .)" = '[ewma.go] [ewma_test.go] []'
    go test -p 1 -count=1 -v -gcflags=all=-d=variablemakethreshold=0 . >"$scratch/go-tests.log"
)
test "$(grep -c '^--- PASS: Test' "$scratch/go-tests.log")" = 5
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
for dir in one two; do
    "$scratch/go2rust" translate --source "$scratch/original" --package . --tests include \
        --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$scratch/$dir"
done
diff -r "$scratch/one" "$scratch/two"
if test -d generated/ewma; then
    # The documented Cargo runs can leave a root target/ in the archive.
    # Compare every other file, including any nested source named target.
    mkdir "$scratch/archive"
    (
        shopt -s dotglob nullglob
        for entry in generated/ewma/*; do
            if [ "$entry" = generated/ewma/target ] && [ -d "$entry" ]; then continue; fi
            cp -a -- "$entry" "$scratch/archive/"
        done
    )
    diff -r "$scratch/archive" "$scratch/one"
fi
mkdir "$scratch/tools"
for tool in cargo rustc cc as ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
! PATH="$scratch/tools" command -v go
native() {
    PATH="$scratch/tools" RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet \
        --manifest-path "$scratch/one/Cargo.toml" --lib "$@"
}
native >"$scratch/native-debug.log"
native --release >"$scratch/native-release.log"
for log in "$scratch/native-debug.log" "$scratch/native-release.log"; do
    grep -Fq '5 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$log"
done

mkdir -p "$scratch/original/oracle" "$scratch/one/src/bin"
cp oracle/ewma/main.go "$scratch/original/oracle/main.go"
(cd "$scratch/original";go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./oracle) >"$scratch/go.log"
(cd "$scratch/original";go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./oracle --allocations) >"$scratch/go-alloc.log"
mod=$(sed -nE 's/^.*pub mod (p_[0-9a-f]+);$/\1/p' "$scratch/one/src/lib.rs")
variant=$(sed -nE 's/^[[:space:]]*(V_[0-9a-f]+)(.*g_SimpleEWMA.*)$/\1/p' "$scratch/one/src/go_scalar_iface.rs")
test -n "$mod" && test -n "$variant"
sed -e "s/MODULE_SLOT/$mod/" -e "s/SIMPLE_VARIANT/$variant/" oracle/ewma/main.rs.in >"$scratch/one/src/bin/observe.rs"
run_rust() {
    PATH="$scratch/tools" RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet \
        --manifest-path "$scratch/one/Cargo.toml" --bin observe "$@"
}
run_rust >"$scratch/debug.log"
run_rust --release >"$scratch/release.log"
cmp "$scratch/go.log" "$scratch/debug.log"
cmp "$scratch/go.log" "$scratch/release.log"
run_rust --release -- --allocations >"$scratch/rust-alloc.log"
sed 's/^/Go allocations\/warm-op /' "$scratch/go-alloc.log"
sed 's/^/Rust allocations\/warm-op /' "$scratch/rust-alloc.log"

source="$scratch/one/src/ported/ewma.rs"
cp "$source" "$scratch/original.rs"
# A single changed warm-up boundary must fail real original unit tests.
python3 - "$source" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
name="pub const g_WARMUP_SAMPLES"
line=s.splitlines()[next(i for i,line in enumerate(s.splitlines()) if name in line)]
import re
replacement=re.sub(r'\b10(?:u8)?\b','9u8',line)
assert replacement!=line,line
# Go constants are also inlined by the translator at their use sites.
needle="(10u8)"
assert s.count(needle)>=2
s=s.replace(line,replacement).replace(needle,"(9u8)")
p.write_text(s)
PY
if native >"$scratch/wrong-warmup.log" 2>&1; then echo 'wrong warmup survived' >&2; exit 1; fi
grep -Fq 'g_TestVariableEWMAWarmup' "$scratch/wrong-warmup.log"
echo "PASS: 2 original files, 5 unchanged Go and Go-free Rust tests/profile, $(wc -l < "$scratch/go.log") exact state observations/profile, warmup mutant detected"
