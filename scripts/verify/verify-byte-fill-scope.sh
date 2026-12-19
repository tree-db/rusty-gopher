#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P); q=$root/oracle/byte-fill-scope
t=$(mktemp -d);trap 'rm -rf -- "$t"' EXIT
c=${1:-"$t/compiler"}
if (($#==0));then (cd "$root";go build -p 1 -trimpath -buildvcs=false -o "$c" .);fi
c=$(realpath "$c")
export GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR RUSTFLAGS
cp -a "$q/source" "$t/source";mkdir -p "$t/source/cmd/probe";cp "$q/main.go.in" "$t/source/cmd/probe/main.go"
(cd "$t/source";go run -p 1 ./cmd/probe) >"$t/go"
"$c" translate --source "$t/source" --package . --tests omit --postprocess none --out "$t/rust"
f="$t/rust/src/ported/probe.rs"
[[ $(grep -cF '.fill_byte(' "$f") == 1 ]]
sed -n '/pub fn g_Fill(/,/^pub fn /p' "$f"|grep -qF '.fill_byte('
m=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$t/rust/src/lib.rs");[[ -n "$m" ]];mkdir "$t/rust/examples"
sed "s/MODULE/$m/g" "$q/main.rs.in" >"$t/rust/examples/probe.rs"
for prof in debug release;do flags=();[[ $prof == debug ]] || flags+=(--release);(cd "$t/rust";cargo run --quiet --locked --offline "${flags[@]}" --example probe) >"$t/$prof";cmp "$t/go" "$t/$prof";done
test "$(wc -l <"$t/go")" -eq 65
echo '65 exact alias, late-read, panic/partial-write, mutable-header, and effect outcomes per Rust profile.'
