#!/usr/bin/env bash
# Fresh build and untimed correctness assertion per process; no timing gate.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd -P)
b=${1:?usage: replay.sh git-dir before-commit after-commit new-out}
base=${2:?}; after=${3:?}; out=${4:?}
[[ ! -e "$out" && ! -L "$out" ]]; mkdir "$out"; out=$(cd "$out" && pwd -P)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
[[ "$(go version | awk '{print $3,$4}')" == "go1.26.3 linux/amd64" ]]
[[ "$(rustc --version | awk '{print $2}')" == "1.93.1" ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings GOMAXPROCS=2
unset CARGO_TARGET_DIR
for l in base after; do
 git --no-replace-objects --git-dir "$b" archive "${!l}" -- generated/strictjson | tar -x -C "$w"
 mv "$w/generated/strictjson" "$w/$l"
done
git --no-replace-objects --git-dir "$b" archive "$base" -- upstream/strictjson | tar -x -C "$w"
mv "$w/upstream/strictjson" "$w/original"
cp "$d/"{benchmark.py,driver.go.in,driver.rs.in} "$out/"
python3 -IB "$out/benchmark.py" "$out" "$w" | tee "$out/summary.txt"
