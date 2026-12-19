#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
(cd "$d/fixtures/endian"; go test -buildvcs=false ./...)
for dir in rust repeat; do "$w/go2rust" translate --source "$d/fixtures/endian" --out "$w/$dir"; done
diff -ru "$w/rust" "$w/repeat"
mkdir "$w/rust/tests"
cat > "$w/rust/tests/bounds.rs" <<'RS'
use go2rust_output::{go_slice::Slice, go_std::*};
use std::panic::{catch_unwind, AssertUnwindSafe};

#[test]
fn short_put_preserves_parent_and_short_read_panics() {
    let parent=Slice::literal(vec![1,2,3,4,5,6,7,8,9]);
    let short=parent.view(Some(1),Some(8),None);
    assert!(catch_unwind(AssertUnwindSafe(|| put_be64(short.clone(),0))).is_err());
    assert!(catch_unwind(AssertUnwindSafe(|| read_le64(short))).is_err());
    assert_eq!(parent.to_vec(),vec![1,2,3,4,5,6,7,8,9]);
}
RS
cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline
cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline --release
echo "PASS: both endian orders, all three integer sizes, aliases, untouched guards, and short-buffer panic"
