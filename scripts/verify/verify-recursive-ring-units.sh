#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
compiler=$(realpath "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/tools" "$w/home" "$w/edge" "$w/fixture"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
src=$(go env GOROOT)/src
go test -v -count=1 -run '^Test(Unlink|LinkUnlink)$' container/ring >"$out/ring-go.txt"
for result in "$out/ring" "$w/repeat"; do
 "$compiler" translate --stock-stdlib --source "$src" --package ./container/ring --tests named-unit --test-file ring_test.go \
   --omit-unit-root TestCornerCases --omit-unit-root TestNew --omit-unit-root TestLink1 --omit-unit-root TestLink2 \
   --omit-unit-root TestLink3 --omit-unit-root TestMoveEmptyRing --postprocess none --out "$result"
done
diff -rq "$out/ring" "$w/repeat"
python3 -I -B - "$out/ring/go2rust-test-selection.json" <<'PYTHON'
import json,sys
with open(sys.argv[1], encoding="utf-8") as stream:
    selection=json.load(stream)
assert {r["name"] for r in selection["roots"] if r["selected"]} == {"TestUnlink", "TestLinkUnlink"}
assert len(selection["roots"]) == 8
assert {r["name"] for r in selection["omitted_unit_helpers"]} == {"dump"}
PYTHON
printf 'module example.invalid/edgewitness\ngo 1.26.3\n' >"$w/edge/go.mod"
cp "$root/oracle/recursive-ring-units/edge.go.in" "$w/edge/main.go"
(cd "$w/edge";go run -buildvcs=false .) >"$out/edge-go.txt"
"$compiler" translate --source "$w/edge" --package . --tests omit --postprocess none --out "$out/edge"
sed -i 's/n.Next()==n.next/n.next==n.Next()/g' "$w/edge/main.go"
(cd "$w/edge";go run -buildvcs=false .) >"$out/reversed-go.txt"
rc=0
"$compiler" translate --source "$w/edge" --package . --tests omit --postprocess none --out "$out/reversed" >"$out/reversed-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/reversed" && ! -L "$out/reversed" ]]
grep -F 'separate a map, pointer or slice read from sibling calls' "$out/reversed-refusal.txt"
printf 'module example.invalid/fixture\ngo 1.26.3\n' >"$w/fixture/go.mod"
cp "$root/oracle/recursive-ring-units/node.go.in" "$w/fixture/node.go"
cp "$root/oracle/recursive-ring-units/node_test.go.in" "$w/fixture/node_test.go"
(cd "$w/fixture";go test -count=1 -run '^TestTally$') >"$out/tally-go.txt"
rc=0
(cd "$w/fixture";go test -count=1 -run '^TestDiagnostic$') >"$out/diag-go.txt" 2>&1||rc=$?
[[ $rc != 0 ]]
"$compiler" translate --source "$w/fixture" --package . --tests include --postprocess none --out "$out/fixture"
sed -i 's/sum += p.(int)/sum += p.(int); if sum == 7 { t.Errorf("captured handle") }/' "$w/fixture/node_test.go"
(cd "$w/fixture";go test -count=1 -run '^TestTally$') >"$out/capture-go.txt"
rc=0
"$compiler" translate --source "$w/fixture" --package . --tests include --postprocess none --out "$out/capture" >"$out/capture-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/capture" && ! -L "$out/capture" ]]
grep -F 'recursive payload callback capture requires an unaddressed builtin scalar local' "$out/capture-refusal.txt"
rm -rf "$w/edge" "$w/fixture" "$w/repeat"
for t in rustc rustdoc cargo cc gcc ld as ar; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 rust_case=ring native test --quiet --offline --locked --manifest-path "$out/ring/Cargo.toml" "${flags[@]}" >"$out/ring-rust-$mode.txt"
 grep -F '2 passed; 0 failed' "$out/ring-rust-$mode.txt"
 rust_case=edge native run --quiet --offline --locked --manifest-path "$out/edge/Cargo.toml" "${flags[@]}" >"$out/edge-rust-$mode.txt"
 cmp "$out/edge-go.txt" "$out/edge-rust-$mode.txt"
 rust_case=fixture native test --quiet --offline --locked --manifest-path "$out/fixture/Cargo.toml" "${flags[@]}" g_TestTally >"$out/tally-rust-$mode.txt"
 grep -F '1 passed; 0 failed' "$out/tally-rust-$mode.txt"
 rc=0
 rust_case=fixture native test --quiet --offline --locked --manifest-path "$out/fixture/Cargo.toml" "${flags[@]}" g_TestDiagnostic >"$out/diag-rust-$mode.txt" 2>&1||rc=$?
 [[ $rc != 0 ]]
done
python3 -I -B - "$out"/diag-{go,rust-debug,rust-release}.txt <<'PYTHON'
import pathlib,re,sys
for path in sys.argv[1:]:
    m=re.search(rb'roles=(0x[0-9a-f]+),(0x[0-9a-f]+),(0x[0-9a-f]+),(0x[0-9a-f]+)', pathlib.Path(path).read_bytes())
    assert m, path
    a,alias,b,nil=(int(x,16) for x in m.groups())
    assert a == alias != b and a != 0 and b != 0 and nil == 0, (path,m.group())
PYTHON
# Change only emitted Rust, not the untouched Go source or baseline crate.
cp -a "$out/ring" "$w/mutant"
p="$w/mutant/src/ported/container/ring/ring_test.rs"
python3 -I -B - "$p" <<'PYTHON'
import pathlib,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
assert s.count("g_s.wrapping_add(_g_addend)") == 1
p.write_text(s.replace("g_s.wrapping_add(_g_addend)", "g_s.wrapping_add(0)"))
PYTHON
rc=0
rust_case=mutant native test --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml" g_TestUnlink >"$out/mutant.txt" 2>&1||rc=$?
[[ $rc != 0 ]]
grep -F 'forward ring sum = 0; expected 55' "$out/mutant.txt"
