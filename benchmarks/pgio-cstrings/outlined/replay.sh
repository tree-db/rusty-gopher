#!/usr/bin/env bash
# Optional timing; never a CI gate. Take both generated crates from Git.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd -P); root=$(cd "$d/../../.." && pwd -P)
base=${1:?usage: replay.sh base-commit candidate-commit new-out}; after=${2:?}; out=${3:?}
[[ ! -e "$out" && ! -L "$out" ]]; mkdir "$out"; out=$(cd "$out" && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
[[ "$(go version | awk '{print $3,$4}')" == "go1.26.3 linux/amd64" ]]
[[ "$(rustc --version | awk '{print $2}')" == "1.93.1" ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
folder=generated/jackc-pgx-pgio-all; u=upstream/jackc-pgx-pgio-e2af963
git --no-replace-objects -C "$root" archive "$base" -- "$u" | tar -x -C "$w"
go="$w/$u"; (cd "$go"; sha256sum -c SHA256SUMS)
mkdir -p "$go/cmd/bench"; cp "$d/driver.go.in" "$go/cmd/bench/main.go"
(cd "$go"; go build -p=1 -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-lane" ./cmd/bench)
for lane in base after; do
 git --no-replace-objects -C "$root" archive "${!lane}" -- "$folder" | tar -x -C "$w"
 mv "$w/$folder" "$w/$lane"; mkdir -p "$w/$lane/src/bin"; cp "$d/driver.rs.in" "$w/$lane/src/bin/paired.rs"
 (cd "$w/$lane"; cargo build --release --offline --locked --quiet --bin paired)
done
python3 -IB "$d/paired.py" "$out" "$w" | tee "$out/summary.txt"
