#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
test "$#" -eq 1 || { echo 'usage: verify-string-ascii-runes.sh <compiled go2rust>' >&2; exit 2; }
compiler=$(realpath "$1")
fixture="$root/oracle/range-runes"
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOEXPERIMENT= CGO_ENABLED=0 GOMAXPROCS=1
export CARGO_HOME="$w/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
python3 "$fixture/tape.py" > "$w/tape"
test "$(wc -l < "$w/tape")" = 10451
for mode in owned shared; do
    dir="$w/$mode"
    mkdir -p "$dir/go" "$dir/driver/cmd/verify"
    printf 'module example.invalid/rangerunes\n\ngo 1.26\n' > "$dir/go/go.mod"
    cp "$fixture/range.go.in" "$dir/go/range.go"
    if [[ "$mode" == shared ]]; then cp "$fixture/shared.go.in" "$dir/go/shared.go"; fi
    cp -a "$dir/go/." "$dir/driver/"
    cp "$fixture/go-driver.go.in" "$dir/driver/cmd/verify/main.go"
    (cd "$dir/driver"; go run "${flags[@]}" ./cmd/verify < "$w/tape") >"$dir/go-output"
    "$compiler" translate --source "$dir/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$dir/rust"
    if [[ "$mode" == shared ]]; then
        grep -Fq 'Str(Rc<Vec<u8>>, usize, usize)' "$dir/rust/src/go_string.rs"
    else
        grep -Fq 'Str(Rc<Vec<u8>>);' "$dir/rust/src/go_string.rs"
    fi
    pkg=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$dir/rust/src/lib.rs")
    test -n "$pkg"
    mkdir "$dir/rust/src/bin"
    sed "s/PACKAGE/$pkg/g" "$fixture/native.rs.in" >"$dir/rust/src/bin/verify.rs"
    for profile in debug release; do
        args=()
        [[ "$profile" != release ]] || args+=(--release)
        (cd "$dir/rust"; RUSTFLAGS=-Awarnings cargo build --offline --locked "${args[@]}" --bin verify)
        (cd "$dir/rust"; env PATH=/nonexistent "target/$profile/verify" <"$w/tape") >"$dir/rust-$profile"
        cmp "$dir/go-output" "$dir/rust-$profile"
    done
done
cmp "$w/owned/go-output" "$w/shared/go-output"
echo "PASS: $(wc -l < "$w/tape") complete Go/Rust scalar and byte-offset histories/profile on both string ABIs"
