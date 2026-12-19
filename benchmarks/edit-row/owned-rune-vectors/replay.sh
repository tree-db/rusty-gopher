#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd -P)
r=${1:?usage: replay.sh git-dir before-commit after-commit new-results-dir}; base=${2:?}; after=${3:?}; out=${4:?}
[[ ! -e "$out" && ! -L "$out" ]];mkdir "$out";out=$(cd "$out" && pwd -P)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
[[ "$(go version | awk '{print $3,$4}')" == "go1.26.3 linux/amd64" ]]
[[ "$(rustc --version | awk '{print $2}')" == "1.93.1" ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings GOMAXPROCS=2
unset CARGO_TARGET_DIR
for lane in base after;do
 git --no-replace-objects --git-dir "$r" archive "${!lane}" -- generated/levenshtein-v102 | tar -x -C "$w"
 mv "$w/generated/levenshtein-v102" "$w/$lane"
done
git --no-replace-objects --git-dir "$r" archive "$base" -- upstream/levenshtein-v102 | tar -x -C "$w"
(cd "$w/upstream/levenshtein-v102";sha256sum -c SHA256SUMS)
cp "$d/"{paired.py,driver.go.in,driver.rs.in} "$out/"
python3 -IB "$out/paired.py" "$out" "$w" | tee "$out/summary.txt"
