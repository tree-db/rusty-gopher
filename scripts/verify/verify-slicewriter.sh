#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd);w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
test "$(go env GOVERSION)" = go1.26.3
stock=$(go env GOROOT)/src/internal/coverage/slicewriter
check() { (cd "$1"; printf '%s\n' 'cbbb7afa787408e79ede968a9501fb22ebcba49a1dbe95d8dbfc1abc8e37b324  slicewriter.go' '9160b52453edd6c8ec00c33193928511d0ac6994a28d40191fc1f414610c2811  slw_test.go' | sha256sum -c); }
check "$stock";check "$d/upstream/go-slicewriter"
goflag=-gcflags=all=-d=variablemakethreshold=0
go test -buildvcs=false "$goflag" -count=1 -run '^TestSliceWriter$' internal/coverage/slicewriter
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/internal/coverage/slicewriter"
printf 'module gopher.example/slicewriter-replay\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-slicewriter/"*.go "$w/go/internal/coverage/slicewriter/"
for out in rust repeat;do "$w/rusty" translate --source "$w/go" --package ./internal/coverage/slicewriter --tests unit --test-file slw_test.go --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$out";done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/slicewriter" ]];then diff -ru "$w/rust" "$d/generated/slicewriter";fi
cp "$d/oracle/slicewriter/go.go" "$w/go/main.go"
(cd "$w/go";go build -buildvcs=false "$goflag" -o "$w/oracle-go" .)
"$w/oracle-go" >"$w/go.out"; test "$(wc -l <"$w/go.out")" -eq 54
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg";mkdir -p "$w/rust/src/bin";sed "s/PKG as sw/$pkg as sw/" "$d/oracle/slicewriter/rust.rs" >"$w/rust/src/bin/oracle.rs"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags+=(--release);fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" -- --list >"$w/list"
 test "$(grep -c '::g_TestSliceWriter: test' "$w/list")" -eq 1
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 cargo build --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml" --bin oracle
 env -i PATH=/usr/bin:/bin "$w/rust/target/$profile/oracle" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
# Knock out both the alias snapshot and disjoint-store writes; the stock
# Writer test exercises the disjoint branch after the optimization.
python3 - "$w/rust/src/go_slice.rs" <<'PY_MUTANT'
from pathlib import Path
import re,sys
f=Path(sys.argv[1]);s=f.read_text()
lo=s.index("    pub fn copy_from(")
hi=s.index("\n}",lo)
body,n=re.subn(r'\.clone_from_slice\(&vals(?:\[[^\]]+\])?\);',
              '.clone_from_slice(&vec![T::default(); n]);',s[lo:hi])
assert n==2
f.write_text(s[:lo]+body+s[hi:])
PY_MUTANT
if cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml" --lib >"$w/mutant" 2>&1;then exit 1;fi
grep -q 'g_TestSliceWriter .*FAILED' "$w/mutant"
grep -Fq 'bad read at 0 got 0 want 1' "$w/mutant"
echo 'PASS: stock unchanged TestSliceWriter, native debug/release, 54 byte-identical records, copy mutation caught'
