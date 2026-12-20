#!/usr/bin/env bash
# Go 1.26.3: eight original functional path tests and all eight Examples.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 GO2RUST FRESH_OUTPUT" >&2; exit 2; }
compiler=$(realpath -e "$1")
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,only-rust,tmp}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
s="$(go env GOROOT)/src"
(cd "$s"; sha256sum -c <<'HASH'
0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959  path/match.go
0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c  path/path.go
d3c7f291142cfa966055df68b5d55950adca0572f9dc3814b5e8f1b7cf8c43d5  path/path_test.go
5ce72aa4b38bff290034cb14afb43f2f4d213b71aebaa5f23eb5888fe8003ef0  path/match_test.go
0bd713d2717fecbbeabc8996711cdc7675d39c5e0cf8be1fff1302616e6d7594  path/example_test.go
HASH
)
skip='^TestCleanMallocs$'
GOFLAGS=-gcflags=all=-d=variablemakethreshold=0 go test -p 1 -v -count=1 -skip "$skip" path >"$out/original-go.log" 2>&1
for d in "$out/native" "$w/repeat"; do
    "$compiler" translate --source "$s" --stock-stdlib --package ./path --append-profile go1.26.3-linux-amd64-v1-heap --tests unit-examples --omit-unit-root TestCleanMallocs --postprocess none --out "$d" >"$out/translate.log" 2>&1 || { cat "$out/translate.log" >&2; exit 2; }
done
diff -rq "$out/native" "$w/repeat"
python3 -I -B - "$s" "$out" <<'PY'
import hashlib, json, re, sys
from pathlib import Path
root,out=map(Path,sys.argv[1:]); native=out/"native"
files={r["go"]:r for r in json.loads((native/"go2rust-manifest.json").read_bytes())["files"]}
want={"path/match.go":"production","path/path.go":"production","path/path_test.go":"test","path/match_test.go":"test","path/example_test.go":"test"}
assert set(files)==set(want)
for path,r in files.items():
    assert r["role"]==want[path]
    assert r["sha256"]==hashlib.sha256((root/path).read_bytes()).hexdigest()
    assert (native/r["rust"]).is_file()
selection=json.loads((native/"go2rust-test-selection.json").read_bytes())
assert selection["mode"]=="unit-examples" and selection["package"]=="path"
roots=selection["roots"]
original={m for path in want if want[path]=="test" for m in re.findall(r"^func ((?:Test|Example)\w+)\(",(root/path).read_text(),re.M)}
omitted={"TestCleanMallocs"}
known_units={"TestBase","TestClean","TestDir","TestExt","TestIsAbs","TestJoin","TestMatch","TestSplit"}
known_examples={"ExampleBase","ExampleClean","ExampleDir","ExampleExt","ExampleIsAbs","ExampleJoin","ExampleMatch","ExampleSplit"}
assert original == known_units | known_examples | omitted
assert len(original-omitted)==16
assert {r["name"] for r in roots if r["selected"]}==original-omitted
assert {r["name"] for r in roots if not r["selected"] and r["name"] in original}==omitted
passed=set(re.findall(r"^--- PASS: (\w+)",(out/"original-go.log").read_text(),re.M))
assert len(passed)==16
assert passed==original-omitted
(out/"roots.txt").write_text("".join(r+"\n" for r in sorted(passed)))
PY
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/only-rust/$t"; done
for t in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$t")")" "$w/only-rust/$t"; done
! PATH="$w/only-rust" command -v go
for mode in debug release; do
    opts=(); if [[ $mode == release ]]; then opts+=(--release); fi
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$w/target" \
        "$w/only-rust/cargo" test --offline --locked --manifest-path "$out/native/Cargo.toml" --lib "${opts[@]}" >"$out/rust-$mode.log" 2>&1
    grep -F '16 passed; 0 failed; 0 ignored' "$out/rust-$mode.log"
    python3 -I -B - "$out/roots.txt" "$out/rust-$mode.log" <<'PY'
import re,sys
from pathlib import Path
w, r = map(Path, sys.argv[1:])
expected=set(w.read_text().splitlines())
found=set(re.findall(r"^test (?:\w+::)*g_((?:Test|Example)\w+) \.\.\. ok$",r.read_text(),re.M))
assert len(found)==16
assert found==expected,(found-expected,expected-found)
PY
done
printf 'PASS: 16 original functional path roots, Go and both Go-free Rust profiles; TestCleanMallocs excluded by name\n'
