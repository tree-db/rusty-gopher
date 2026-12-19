#!/usr/bin/env bash
set -euo pipefail
[[ $# == 1 ]] || { echo 'usage: replay.sh NEW_OUTPUT' >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd -P)
inputs=$(cd "$here/../keyed-defaults" && pwd -P)
root=$(cd "$here/../../.." && pwd -P)
mkdir -- "$1"; m=$(realpath -e "$1")
(cd "$root";sha256sum -c "$here/SHA256SUMS")
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOTELEMETRY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
export GOCOMPILEDEBUG= GODEBUG=
rust=$(rustc --print sysroot)/bin/rustc
[[ $("$rust" --version|awk '{print $2}') == 1.93.1 && $(go env GOVERSION) == go1.26.3 ]]
python3 -I - "$here/results.json" "$(go env GOROOT)/src" <<'PY'
import hashlib,json,sys
from pathlib import Path
p,g=map(Path,sys.argv[1:])
for name,sha in json.loads(p.read_text())['stock_go_root_file_digests'].items():
 assert hashlib.sha256((g/name).read_bytes()).hexdigest()==sha,name
PY
mkdir "$m/"{apps,alloc,tool,temp}
for k in cc gcc as ar ld;do ln -s "$(realpath "$(command -v "$k")")" "$m/tool/$k";done
if PATH="$m/tool" command -v go >/dev/null; then exit 2;fi
ln -s "$inputs/tapes" "$m/tapes";ln -s "$inputs/expected" "$m/expected"
go build -p 1 -buildvcs=false -trimpath -gcflags=all=-d=variablemakethreshold=0 -o "$m/apps/go" "$here/native-go.go"
rust_native() { env -i PATH="$m/tool" TMPDIR="$m/temp" HOME="$m/temp" "$rust" --edition=2021 -Awarnings -O "$@"; }
for lane in before after; do
 rust_native --crate-name go2rust_output --crate-type rlib "$here/sources/$lane/src/lib.rs" -o "$m/libgo2rust_output.rlib"
 rust_native --extern "go2rust_output=$m/libgo2rust_output.rlib" "$here/native-rust.rs" -o "$m/apps/$lane"
 rust_native --extern "go2rust_output=$m/libgo2rust_output.rlib" "$here/native-rust.rs" --cfg 'feature="count-alloc"' -o "$m/apps/$lane-alloc"
 rm -- "$m/libgo2rust_output.rlib"
done
for lane in go before after; do
 exe="$m/apps/$lane"
 env -i PATH="$m/tool" GOMAXPROCS=1 "$exe" "$m/tapes/differential.hex" check 0 >"$m/$lane.differential"
 cmp "$m/expected/differential.txt" "$m/$lane.differential"
 [[ $lane == go ]] || exe+=-alloc
 env -i PATH="$m/tool" GOMAXPROCS=1 "$exe" "$m/tapes/canonical.hex" alloc-rows 0 >"$m/alloc/canonical-$lane"
done
env -i PATH="$m/tool" GOMAXPROCS=1 "$(command -v python3)" -I "$here/run-paired.py" "$m"
