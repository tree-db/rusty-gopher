#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
root=$(cd "${1:?provide full golang.org/x/text@v0.34.0 module path}" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(
 cd "$root"
 printf '%s\n' '97a27a6bfdd26d872e07d051fc27e622e1cd764943350e8bfa9cf0e2e13cc474  internal/tag/tag.go' '64dba9a69bda84f02a3ca73bcf472fbe0a0bfa635405768382669e6fdf20b36b  internal/tag/tag_test.go' | sha256sum -c
 go test -buildvcs=false -count=1 -v ./internal/tag
)
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/go2rust" .)
for out in rust repeat;do "$w/go2rust" translate --source "$root" --package ./internal/tag --out "$w/$out"; done
diff -ru "$w/rust" "$w/repeat"
if [[ -d "$d/generated/tag" ]];then diff -ru "$w/rust" "$d/generated/tag";fi
mkdir -p "$w/go/internal/tag" "$w/rust/src/bin"
install -m 0644 "$root/internal/tag/"*.go "$w/go/internal/tag/"
printf 'module golang.org/x/text\ngo 1.26.0\n' > "$w/go/go.mod"
cp "$d/oracle/tag/go.go" "$w/go/main.go"
(cd "$w/go"; go build -buildvcs=false -o "$w/oracle-go" .)
pkg=$(sed -n 's/^pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$pkg"
sed "s/TAG as tag/$pkg as tag/" "$d/oracle/tag/rust.rs" > "$w/rust/src/bin/oracle.rs"
"$w/oracle-go" >"$w/go.out"
for profile in debug release;do
 flags=(); if [[ $profile == release ]];then flags+=(--release);fi
 cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline "${flags[@]}"
 cargo run --manifest-path "$w/rust/Cargo.toml" --locked --offline "${flags[@]}" --bin oracle >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
test "$(wc -l < "$w/go.out")" -eq 66818
python3 - "$w/rust/src/ported/internal/tag/tag.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
name='pub fn g_FixCase('
i=s.index('{',s.index(name))
p.write_text(s[:i+1]+"\nreturn true;\n"+s[i+1:])
PY
if cargo test --manifest-path "$w/rust/Cargo.toml" --locked --offline --lib >"$w/mutant" 2>&1;then echo "mutation unexpectedly passed";exit 1;fi
grep -q 'g_TestFixCase .*FAILED' "$w/mutant"
test "$(grep -c 'FixCase(' "$w/mutant")" -ge 2
echo "PASS: two unchanged Go tests mapped, 66,818 record comparisons byte-identical in both profiles, broken case-normalizer detected"
