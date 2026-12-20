#!/usr/bin/env bash
set -euo pipefail
file=${1:?Generated Rust source required}
if [[ ! -f "$file" || ! -r "$file" ]]; then
    printf 'Cannot inspect baseline source: %s\n' "$file" >&2
    exit 2
fi
rc=0
grep -qF 'with_values(|_g_leaf_bytes|' "$file" || rc=$?
case "$rc" in
    0) printf 'Baseline already uses the optimized leaf-byte borrow\n' >&2; exit 1 ;;
    1) exit 0 ;;
    *) printf 'Cannot inspect baseline source: %s\n' "$file" >&2; exit 2 ;;
esac
