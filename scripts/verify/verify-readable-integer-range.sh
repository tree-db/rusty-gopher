#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
compiler=$(realpath "$1"); upstream=$(realpath "$2"); mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/tools" "$w/home" "$w/original" "$w/dynamic"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
printf '33b19fa2ec287be6b6e31837a4bd1db0bf2dbfe6cbd6b9f95479f5cfe001443a  %s\n' "$upstream/examples/for/for.go" | sha256sum -c -
cp "$upstream/examples/for/for.go" "$w/original/for.go"
cp "$root/oracle/readable-integer-range/dynamic.go.in" "$w/dynamic/main.go"
for scenario in original dynamic;do
 printf 'module example.invalid/rangeproof\ngo 1.26.3\n' >"$w/$scenario/go.mod"
 (cd "$w/$scenario"; go run -buildvcs=false .) >"$out/$scenario-go.txt"
 for layout in legacy readable;do
  "$compiler" translate --source "$w/$scenario" --package . --tests omit --postprocess none --rust-layout "$layout" --out "$out/$scenario-$layout"
 done
 "$compiler" translate --source "$w/$scenario" --package . --tests omit --postprocess none --rust-layout readable --out "$w/$scenario-repeat"
 diff -rq "$w/$scenario-repeat" "$out/$scenario-readable"
done
python3 -I -B - "$out/dynamic-readable/go2rust-rust-layout.json" "$out/dynamic-readable/src/ported/main.rs" "$out/original-readable/go2rust-rust-layout.json" <<'PYTHON'
import json,pathlib,sys
layout=json.loads(pathlib.Path(sys.argv[1]).read_bytes())
rust=pathlib.Path(sys.argv[2]).read_text()
items=[s for s in layout["symbols"] if s["go_name"]=="j"]
assert len(items)==2 and len({s["rust_name"] for s in items})==2
assert "total_count" in rust and "let _grange: i8 = bound();" in rust
assert "let _grange: u8 = " in rust
assert "g_j" not in rust
original=json.loads(pathlib.Path(sys.argv[3]).read_bytes())
assert len(original["files"]) == 1
row = original["files"][0]
assert row["go"] == "for.go" and row["rust"] == "src/ported/for.rs"
assert row["rust_module"].endswith("::for_"), row
PYTHON
printf 'package main\nfunc main(){ for range "x" {} }\n' >"$w/dynamic/main.go"
(cd "$w/dynamic";go run -buildvcs=false .)
rc=0; "$compiler" translate --source "$w/dynamic" --package . --tests omit --postprocess none --rust-layout readable --out "$out/refused" >"$out/refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/refused" && ! -L "$out/refused" ]]
grep -F 'readable layout currently supports builtin integer range' "$out/refusal.txt"
rm -rf "$w/original" "$w/dynamic" "$w/original-repeat" "$w/dynamic-repeat"
for tool in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$tool")" "$w/tools/$tool";done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 for scenario in original dynamic; do
  for layout in legacy readable; do
   rust_case="$scenario-$layout" native run --quiet --offline --locked --manifest-path "$out/$scenario-$layout/Cargo.toml" "${flags[@]}" >"$out/$scenario-$layout-rust-$mode.txt"
   cmp "$out/$scenario-go.txt" "$out/$scenario-$layout-rust-$mode.txt"
  done
 done
done
