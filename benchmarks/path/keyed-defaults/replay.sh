#!/usr/bin/env bash
# Optional fresh timings; historical records stay untouched.
set -euo pipefail
[[ $# == 2 ]] || { echo 'usage: bash replay.sh REPO_ROOT NEW_OUTPUT (Linux/amd64, CPU 7)' >&2; exit 2; }
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
repo=$(realpath -e -- "$1")
out=$2
python3 -I "$here/audit-paired.py" "$here"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
rust="$(rustc --print sysroot)/bin/rustc"
test "$("$rust" --version | awk '{print $2}')" = 1.93.1
python3 -I - "$here/endpoints.json" "$(go env GOROOT)/src" <<'PY'
import hashlib,json,sys
from pathlib import Path
manifest,src=map(Path,sys.argv[1:])
for name,expected in json.loads(manifest.read_text())["go"].items():
    assert hashlib.sha256((src/name).read_bytes()).hexdigest()==expected, name
PY
mkdir -- "$out"
out=$(realpath -e -- "$out")
python3 -I "$here/materialize-path.py" --repo "$repo" --out "$out/source"
cp -a -- "$here"/{tapes,expected} "$out/"
mkdir "$out"/{apps,alloc}
go build -p 1 -buildvcs=false -trimpath -o "$out/apps/go" "$here/native-go.go"
for lane in before after; do
  "$rust" --edition=2021 -Awarnings -O --crate-name go2rust_output --crate-type rlib "$out/source/$lane/src/lib.rs" -o "$out/libgo2rust_output.rlib"
  args=(--edition=2021 -Awarnings -O --extern "go2rust_output=$out/libgo2rust_output.rlib" "$here/native-rust.rs")
  "$rust" "${args[@]}" -o "$out/apps/$lane"
  "$rust" "${args[@]}" --cfg 'feature="count-alloc"' -o "$out/apps/$lane-alloc"
done
rm -- "$out/libgo2rust_output.rlib"
for lane in go before after; do
  exe="$out/apps/$lane"
  "$exe" "$out/tapes/differential.hex" check 0 >"$out/$lane.differential"
  cmp "$out/expected/differential.txt" "$out/$lane.differential"
  [[ $lane == go ]] || exe+=-alloc
  "$exe" "$out/tapes/canonical.hex" alloc-rows 0 >"$out/alloc/canonical-$lane"
done
python3 -I "$here/run-paired.py" "$out"
python3 -I "$here/audit-paired.py" "$out"
