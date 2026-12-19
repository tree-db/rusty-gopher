#!/usr/bin/env bash
set -euo pipefail
r=$(cd "$(dirname -- "$0")/../.." && pwd -P);p=$r/oracle/pgx-index-byte;w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
envc=${1:-"$w/compiler"};if (($#==0));then (cd "$r";go build -p 1 -buildvcs=false -trimpath -o "$envc" .);fi;c=$(realpath "$envc");export GOENV=off GOFLAGS= GOWORK=off GOPROXY=off CGO_ENABLED=0 GOTOOLCHAIN=local CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR RUSTFLAGS
cp -a "$p/source" "$w/source";mkdir -p "$w/source/cmd/obs";cp "$p/go-extra.in" "$w/source/cmd/obs/main.go";(cd "$w/source";go run -p 1 ./cmd/obs) >"$w/go"
"$c" translate --source "$w/source" --package . --tests omit --postprocess none --out "$w/native"
m=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$w/native/src/lib.rs");[[ -n "$m" ]];mkdir "$w/native/examples";sed "s/MODULE/$m/g" "$p/rs-extra.in" >"$w/native/examples/check.rs"
for mode in debug release;do f=();[[ $mode != release ]]||f+=(--release);(cd "$w/native";cargo run --offline --locked --quiet "${f[@]}" --example check) >"$w/$mode";cmp "$w/go" "$w/$mode";done
echo "$(wc -l <"$w/go") exact all-byte/view/first-match/alias rows per native Rust profile."
