#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
compiler=$(realpath "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/tools" "$w/home" "$w/fixture"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
src=$(go env GOROOT)/src
go test -v -count=1 -run '^Test(New|Link2|Unlink|LinkUnlink)$' container/ring >"$out/ring-go.txt"
for result in "$out/ring" "$w/repeat"; do
 "$compiler" translate --stock-stdlib --source "$src" --package ./container/ring --tests named-unit --test-file ring_test.go \
   --omit-unit-root TestCornerCases --omit-unit-root TestLink1 --omit-unit-root TestLink3 --omit-unit-root TestMoveEmptyRing \
   --postprocess none --out "$result"
done
diff -rq "$out/ring" "$w/repeat"
python3 -I -B - "$out/ring/go2rust-test-selection.json" <<'PYTHON'
import json,sys
with open(sys.argv[1], encoding="utf-8") as stream:
    selection=json.load(stream)
assert {r["name"] for r in selection["roots"] if r["selected"]} == {"TestNew","TestLink2","TestUnlink","TestLinkUnlink"}
assert len(selection["roots"]) == 8
assert {r["name"] for r in selection["omitted_unit_helpers"]} == {"dump"}
PYTHON
printf 'module example.invalid/fixture\ngo 1.26.3\n' >"$w/fixture/go.mod"
cp "$root/oracle/recursive-test-helper-snapshot/node.go.in" "$w/fixture/node.go"
cp "$root/oracle/recursive-test-helper-snapshot/node_test.go.in" "$w/fixture/node_test.go"
(cd "$w/fixture"; go test -v -count=1) >"$out/observe-go.txt"
"$compiler" translate --source "$w/fixture" --package . --tests include --postprocess none --out "$out/observe"
sed -i 's/observe(i)+2, 5/observe(i)+2, observe(4)/' "$w/fixture/node_test.go"
(cd "$w/fixture"; go test -v -count=1) >"$out/double-go.txt"
rc=0
"$compiler" translate --source "$w/fixture" --package . --tests include --postprocess none --out "$out/double" >"$out/double-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/double" && ! -L "$out/double" ]]
grep -F 'scalar recursive payload sibling effect needs stable unaddressed lexical scalars or constants' "$out/double-refusal.txt"
rm -rf "$w/fixture" "$w/repeat"
for tool in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$tool")" "$w/tools/$tool";done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
grep -E '^(nested|helper) ' "$out/observe-go.txt" >"$out/observations-go.txt"
printf 'nested 3\nhelper 6 5\n' | cmp - "$out/observations-go.txt"
grep -E '^(nested|helper) ' "$out/double-go.txt" >"$out/double-observations-go.txt"
printf 'nested 3\nnested 4\nhelper 6 5\n' | cmp - "$out/double-observations-go.txt"
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 rust_case=ring native test --quiet --offline --locked --manifest-path "$out/ring/Cargo.toml" "${flags[@]}" >"$out/ring-rust-$mode.txt"
 grep -F '4 passed; 0 failed' "$out/ring-rust-$mode.txt"
 rust_case=observe native test --quiet --offline --locked --manifest-path "$out/observe/Cargo.toml" "${flags[@]}" -- --nocapture >"$out/observe-rust-$mode.txt"
 grep -F '1 passed; 0 failed' "$out/observe-rust-$mode.txt"
 grep -E '^(nested|helper) ' "$out/observe-rust-$mode.txt" >"$out/observations-rust-$mode.txt"
 cmp "$out/observations-go.txt" "$out/observations-rust-$mode.txt"
done
cp -a "$out/ring" "$w/mutant"
python3 -I -B - "$w/mutant/src/ported/container/ring/ring_test.rs" <<'PYTHON'
import pathlib,re,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
pattern=r"(fn g_sumN[^\n]*-> i64 \{\n)(return [^\n]*;)"
s,count=re.subn(pattern,r"\g<1>return 0i64;",s)
assert count==1
p.write_text(s)
PYTHON
rc=0
rust_case=mutant native test --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml" g_TestNew >"$out/mutant.txt" 2>&1||rc=$?
[[ $rc != 0 ]]
grep -F 'forward ring sum = 1; expected 0' "$out/mutant.txt"
