#!/usr/bin/env bash
# A user's prior Cargo run is not part of the preserved Rust sources.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
source "$d/oracle/dag-corpus/archive-tree.sh"
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
copy_dag_archive_tree "$d/generated/dag" "$w/pristine"
cp -a -- "$w/pristine" "$w/dirty"
mkdir -p "$w/dirty/target/debug"
printf 'artifact from cargo test\n' >"$w/dirty/target/debug/example"
copy_dag_archive_tree "$w/dirty" "$w/checked"
test ! -e "$w/checked/target"
diff -ru "$w/pristine" "$w/checked"

edit=src/ported/internal/dag/parse.rs
printf '\n// deliberately changed source\n' >>"$w/dirty/$edit"
mkdir "$w/dirty/src/target"
printf 'a nested directory is source input, not Cargo cache\n' >"$w/dirty/src/target/keep.rs"
copy_dag_archive_tree "$w/dirty" "$w/drift"
grep -Fq 'deliberately changed source' "$w/drift/$edit"
cmp "$w/dirty/src/target/keep.rs" "$w/drift/src/target/keep.rs"
if diff -ru "$w/pristine" "$w/drift" >"$w/diff"; then
    echo 'Archive check accepted deliberately changed Rust sources' >&2; exit 1
fi
grep -Fq 'deliberately changed source' "$w/diff"
test -f "$w/dirty/target/debug/example"
printf 'PASS: only the default top-level Cargo cache is ignored; changed Rust and nested target inputs are detected\n'
