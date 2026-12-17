#!/usr/bin/env bash
# Allocation-call diagnostic, not a timing benchmark.
set -euo pipefail
if [[ $# -lt 1 || $# -gt 2 ]]; then
    echo "usage: $0 BASELINE_GO2RUST [OPTIMIZED_GO2RUST]" >&2
    exit 2
fi
here=$(cd -- "$(dirname -- "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
baseline=$(realpath "$1")
optimized=${2:-"$w/optimized"}
if [[ $# == 2 ]]; then optimized=$(realpath "$optimized"); fi
export LC_ALL=C GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR RUSTFLAGS
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
mkdir -p "$w/go/cmd/measure" "$w/empty"
cp "$root/upstream/go-kr-text/"*.go "$w/go/"
(cd "$w/go"; sha256sum -c "$here/SHA256SUMS" >&2)
printf 'module github.com/kr/text\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$here/bench.go.in" "$w/go/cmd/measure/main.go"
(cd "$w/go"; go build -p 1 -pgo=off -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l' \
    -o "$w/native-go" ./cmd/measure)
if [[ $# == 1 ]]; then
    (cd "$root"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -trimpath \
        -gcflags=example.invalid/go2rust=-l -o "$optimized" .)
fi
for version in baseline optimized; do
    bin=$baseline
    if [[ $version == optimized ]]; then bin=$optimized; fi
    "$bin" translate --source "$w/go" --package . --tests unit --test-file indent_test.go \
        --test-file wrap_test.go --append-profile go1.26.3-linux-amd64-v1-heap-noinline \
        --postprocess none --out "$w/$version-rust" >&2
    indent="$w/$version-rust/src/ported/indent.rs"
    if [[ $version == baseline ]]; then needle='append_values(vec![g_c]'; else needle='append_values([g_c]'; fi
    grep -Fq "$needle" "$indent"
    mkdir "$w/$version-rust/src/bin"
    cp "$here/bench.rs" "$w/$version-rust/src/bin/measure.rs"
    cargo build --release --locked --offline --manifest-path "$w/$version-rust/Cargo.toml" --bin measure >&2
    (cd "$w/empty"; env -i PATH= "$w/$version-rust/target/release/measure") >"$w/rust-$version.out"
done
(cd "$w/empty"; env -i PATH= "$w/native-go") >"$w/go.out"
python3 - "$w" <<'PY'
from pathlib import Path
import sys

root = Path(sys.argv[1])
print("implementation\tblock\tallocator_calls_per_op\toutput_bytes\tbyte_sum")
for name in ("go", "rust-baseline", "rust-optimized"):
    rows = (root / f"{name}.out").read_text().splitlines()
    assert len(rows) == 3
    for i, row in enumerate(rows, 1):
        allocs, size, checksum = row.split()
        assert (size, checksum) == ("4608", "425984")
        print(name, i, allocs, size, checksum, sep="\t")
PY
