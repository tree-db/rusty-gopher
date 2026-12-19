#!/usr/bin/env bash
# Replays actual checked-in generated crates from two explicit Git trees.
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd -P)
r=${1:?usage: replay.sh git-dir before-commit after-commit new-results-dir}
base=${2:?}; after=${3:?}; out=${4:?}
[[ ! -e "$out" && ! -L "$out" ]];mkdir "$out";out=$(cd "$out" && pwd -P)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
[[ "$(go version | awk '{print $3,$4}')" == "go1.26.3 linux/amd64" ]]
[[ "$(rustc --version | awk '{print $2}')" == "1.93.1" ]]
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= CGO_ENABLED=0 GOAMD64=v1 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1 CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
for name in go-glob go-version;do
 mkdir "$w/$name" "$out/$name"
 dir="$w/$name"
 for lane in base after;do
  git --no-replace-objects --git-dir "$r" archive "${!lane}" -- "generated/$name" | tar -x -C "$dir"
  mv "$dir/generated/$name" "$dir/$lane"
 done
 if [[ $name == go-glob ]];then
     git --no-replace-objects --git-dir "$r" archive "$base" -- upstream/go-glob-51a8f68 oracle/go-glob/sources.sha256 | tar -x -C "$dir"
     (cd "$dir/upstream/go-glob-51a8f68";sha256sum -c "$dir/oracle/go-glob/sources.sha256")
 fi
 cp "$d/$name/"*.in "$out/$name/"
 python3 -IB "$d/$name/paired.py" "$out/$name" "$dir" | tee "$out/$name/summary.txt"
done
cp "$d/summarize.py" "$out/"
python3 -IB "$out/summarize.py" > "$out/effects.json"
python3 -IB "$out/summarize.py" --check
