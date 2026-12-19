#!/usr/bin/env bash
# Only the archived Rust project and pinned Go observations are inputs.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
source "$d/oracle/dag-corpus/archive-tree.sh"
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
f="$d/oracle/dag-corpus/recorded"
(cd "$f";sha256sum -c SHA256SUMS)
copy_dag_archive_tree "$d/generated/dag" "$w/native"
sym=$(python3 - "$w/native/go2rust-manifest.json" <<'PY'
import hashlib,json,sys
from pathlib import Path
m=json.load(open(sys.argv[1]))["files"]
expect={"alg.go":"production","parse.go":"production","alg_test.go":"test","parse_test.go":"test"}
assert {Path(x["go"]).name:x["role"] for x in m}==expect
assert all((Path(sys.argv[1]).parent / x["rust"]).is_file() for x in m)
assert len({x["package"] for x in m})==1
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir -p "$w/native/src/bin" "$w/path" "$w/empty" "$w/home"
sed "s/PACKAGE as dg/$sym as dg/" "$d/oracle/dag-corpus/main.rs" >"$w/native/src/bin/dag_corpus.rs"
tool="$(rustc --print sysroot)/bin"
for name in cargo rustc rustdoc;do ln -s "$tool/$name" "$w/path/$name";done
for name in cc gcc ar as ld;do ln -s "$(command -v "$name")" "$w/path/$name";done
if PATH="$w/path" command -v go >/dev/null;then exit 1;fi
native_cargo() {
    cd "$w/native"
    env -i PATH="$w/path" HOME="$w/home" CARGO_HOME="$w/home/cargo" \
      CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 "$w/path/cargo" "$@"
}
for mode in debug release;do
    flags=()
    if [[ "$mode" == release ]];then flags=(--release);fi
    (native_cargo test --offline --locked --lib "${flags[@]}" -- --test-threads=1) >"$w/test-$mode"
    grep -F '4 passed; 0 failed' "$w/test-$mode"
    (native_cargo build --offline --locked --bin dag_corpus "${flags[@]}")
    (cd "$w/empty";env -i PATH="$w/empty" "$w/native/target/$mode/dag_corpus") \
      <"$f/cases.tsv" >"$w/$mode"
    cmp "$f/expected.tsv" "$w/$mode"
done
printf 'PASS: all four original DAG tests and %s exact saved Go observations per native profile with Go absent\n' "$(wc -l <"$f/expected.tsv")"
