#!/usr/bin/env bash
# Check the actual compiler, generated code shape, and observable alias/panic order.
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_BUILD_JOBS=1
unset CARGO_TARGET_DIR
compiler=${1:-"$tmp/go2rust"}
if [[ $# == 0 ]]; then (cd "$root"; go build -p 1 -buildvcs=false -trimpath -o "$compiler" .); fi
compiler=$(realpath "$compiler")
src="$root/oracle/fixed-byte-append"
cp -a "$src/source" "$tmp/go"
for name in a b; do
 "$compiler" translate --source "$tmp/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$tmp/$name"
done
diff -rq "$tmp/a" "$tmp/b"
python3 - "$tmp/a/src/ported/operation.rs" <<'PY'
import pathlib,re,sys
s = pathlib.Path(sys.argv[1]).read_text()
def body(name): return re.search(r'^pub fn g_'+name+r'\b.*?^}',s,re.M|re.S).group()
for name in ('Stage','Fixed16','Int','StageInt','Rune','Int32Direct','RuneIndex','StageRune'):
 assert 'append_borrowed_values(&[' in body(name), name
for name in ('Wide17','Int64','IntPair','Empty','RunePair','UInt32'):
 assert 'append_values(vec![' in body(name), name
for name in ('Spread','RuneSpread'):
 assert '.append_slice(' in body(name), name
PY
mkdir -p "$tmp/go/cmd/probe" "$tmp/a/src/bin"
cp "$src/go.in" "$tmp/go/cmd/probe/main.go"
(cd "$tmp/go"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./cmd/probe) >"$tmp/go.out"
[[ $(wc -l < "$tmp/go.out") == 285 ]]
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$tmp/a/src/lib.rs")
test -n "$mod"
sed "s/MODULE/$mod/g" "$src/rust.in" > "$tmp/a/src/bin/check.rs"
for profile in debug release; do
 flags=(); if [[ $profile == release ]]; then flags=(--release); fi
 (cd "$tmp/a"; cargo build -q --locked --offline "${flags[@]}" --bin check)
 env -i PATH=/usr/bin:/bin "$tmp/a/target/$profile/check" >"$tmp/rust.out"
 cmp "$tmp/go.out" "$tmp/rust.out"
done
# A bad refactor that stages the two writes one at a time must be caught,
# including when the last argument panics. Mutate a staging call, not the oracle.
python3 - "$tmp/a/src/ported/operation.rs" <<'PY'
import pathlib,re,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
match=re.search(r'(\.append_borrowed_values\(&\[)(crate::p_[a-f0-9]+::g_value\([^\n]*?\)), (crate::p_[a-f0-9]+::g_value\([^\n]*?\))\], 1, false\)',s)
assert match is not None
p.write_text(s[:match.start()]+match[1]+match[2]+'], 1, false).append_borrowed_values(&['+match[3]+'], 1, false)'+s[match.end():])
PY
(cd "$tmp/a"; cargo build -q --locked --offline --bin check)
env -i PATH=/usr/bin:/bin "$tmp/a/target/debug/check" >"$tmp/mutant.out"
if cmp -s "$tmp/go.out" "$tmp/mutant.out"; then echo 'early store mutant survived' >&2; exit 1; fi
echo "PASS: fixed-byte append: 285 exact alias/order/growth/trap records per profile; byte/int/rune cutoffs, distinct uint32 and spread controls, early store mutant rejected"
