#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
root=$(cd "${1:?provide pinned full TreeDB checkout}" && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
goflag=-gcflags=all=-d=variablemakethreshold=0
(
 cd "$root"
 printf '%s\n' 'b506d858b5821e7489c79e1a4d90fff84ee1807bc86e527563322ce22e142775  internal/mvcckey/codec.go' 'd5c1a6f9e4d1ed2c8406d909a53b4fe00e3bae0864e489b2e7945e22104d632b  internal/mvcckey/read_batch.go' | sha256sum -c
 go test -buildvcs=false "$goflag" -count=1 ./internal/mvcckey
)
(cd "$d";go build -buildvcs=false -trimpath -o "$w/go2rust" .)
for out in rust repeat; do "$w/go2rust" translate --source "$root" --package ./internal/mvcckey --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$out";done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/mvcckey" ]];then diff -ru "$w/rust" "$d/generated/mvcckey";fi
jq -e '.files|length==2' "$w/rust/go2rust-manifest.json" >/dev/null
jq -e '.not_selected|length==5' "$w/rust/go2rust-manifest.json" >/dev/null
mkdir -p "$w/go/internal/mvcckey" "$w/rust/src/bin"
install -m0644 "$root/internal/mvcckey/codec.go" "$root/internal/mvcckey/read_batch.go" "$w/go/internal/mvcckey/"
printf 'module treedb.dev\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/mvcc/go.go" "$w/go/main.go"
(cd "$w/go";go build -buildvcs=false "$goflag" -o "$w/oracle-go" .)
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg"
sed "s/PKG as m/$pkg as m/" "$d/oracle/mvcc/rust.rs" >"$w/rust/src/bin/oracle.rs"
"$w/oracle-go" >"$w/go.out"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags+=(--release);fi
 cargo run --manifest-path "$w/rust/Cargo.toml" --locked --offline "${flags[@]}" --bin oracle >"$w/rust.out"
 if ! cmp "$w/go.out" "$w/rust.out";then diff -u "$w/go.out" "$w/rust.out" | head -65;exit 1;fi
done
# Mutate the active timestamp encoding site. Altering put_be64 in the
# standard helper no longer touches this stack-local word.
python3 -IB - "$w/rust/src/ported/internal/mvcckey/codec.rs" <<'MUTATE'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='g_suffix.set((!g_timestamp).to_be_bytes())'
if s.count(old)!=1: raise SystemExit("expected one active timestamp store")
p.write_text(s.replace(old,old.replace("to_be_bytes","to_le_bytes")))
MUTATE
cargo run --manifest-path "$w/rust/Cargo.toml" --locked --offline --bin oracle >"$w/mutant"
if cmp -s "$w/go.out" "$w/mutant";then echo "wrong-endian mutant survived";exit 1;fi
echo "PASS: unchanged production files; $(wc -l < "$w/go.out") equal records in debug/release; wrong timestamp byte order detected. Upstream Go tests ran only in Go."
