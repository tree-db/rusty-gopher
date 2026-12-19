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
go test -v -count=1 container/ring >"$out/ring-go.txt"
[[ $(grep -Fc -- '--- PASS:' "$out/ring-go.txt") == 15 ]]
for result in "$out/ring" "$w/repeat"; do
 "$compiler" translate --stock-stdlib --source "$src" --package ./container/ring --tests unit-examples --postprocess none --out "$result"
done
diff -rq "$out/ring" "$w/repeat"
python3 -I -B - "$out/ring/go2rust-test-selection.json" <<'PYTHON'
import json,sys
with open(sys.argv[1], encoding="utf-8") as stream:
    selection=json.load(stream)
assert selection["mode"] == "unit-examples"
assert {r["name"] for r in selection["roots"] if r["selected"] and r["kind"]=="unit"} == {
    "TestCornerCases", "TestNew", "TestLink1", "TestLink2", "TestLink3", "TestUnlink", "TestLinkUnlink", "TestMoveEmptyRing"
}
assert {r["name"] for r in selection["roots"] if r["selected"] and r["kind"]=="example"} == {
    "ExampleRing_"+name for name in ("Len","Next","Prev","Do","Move","Link","Unlink")
}
assert len(selection["roots"]) == 15
assert {r["name"] for r in selection["omitted_unit_helpers"]} == {"dump"}
PYTHON
printf 'module example.invalid/fixture\ngo 1.26.3\n' >"$w/fixture/go.mod"
cp "$root/oracle/recursive-ring-all/fixture.go.in" "$w/fixture/fixture.go"
cp "$root/oracle/recursive-ring-all/fixture_test.go.in" "$w/fixture/fixture_test.go"
(cd "$w/fixture";go test -v -count=1) >"$out/order-go.txt"
"$compiler" translate --source "$w/fixture" --package . --tests include --postprocess none --out "$out/order"
# Go can take a dynamic pointer expression as the receiver. This shape is
# outside the lexical-handle proof because the receiver has its own call.
sed -i 's/if alias != p.Touch()/if alias != create(0).Touch()/;s/t.Errorf("identity changed")/fmt.Println("different")/' "$w/fixture/fixture_test.go"
(cd "$w/fixture";go test -v -count=1) >"$out/dynamic-go.txt"
rc=0
"$compiler" translate --source "$w/fixture" --package . --tests include --postprocess none --out "$out/dynamic" >"$out/dynamic-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/dynamic" && ! -L "$out/dynamic" ]]
grep -F 'scalar recursive payload sibling effect needs stable unaddressed lexical scalars or constants' "$out/dynamic-refusal.txt"
rm -rf "$w/fixture" "$w/repeat"
for tool in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$tool")" "$w/tools/$tool";done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
grep -Ex '(method|argument|link|helper)' "$out/order-go.txt" >"$out/observations-go.txt"
printf 'method\nargument\nlink\nhelper\n' | cmp - "$out/observations-go.txt"
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 rust_case=ring native test --quiet --offline --locked --manifest-path "$out/ring/Cargo.toml" "${flags[@]}" >"$out/ring-rust-$mode.txt"
 grep -F '15 passed; 0 failed' "$out/ring-rust-$mode.txt"
 rust_case=order native test --quiet --offline --locked --manifest-path "$out/order/Cargo.toml" "${flags[@]}" -- --nocapture >"$out/order-rust-$mode.txt"
 grep -F '1 passed; 0 failed' "$out/order-rust-$mode.txt"
 grep -Ex '(method|argument|link|helper)' "$out/order-rust-$mode.txt" >"$out/observations-rust-$mode.txt"
 cmp "$out/observations-go.txt" "$out/observations-rust-$mode.txt"
done
cp -a "$out/ring" "$w/mutant"
python3 -I -B - "$w/mutant/src/ported/container/ring/ring_test.rs" <<'PYTHON'
import pathlib,re,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
pos=s.index("fn g_TestLink3(")
end=s.index("\n#[test]",pos+1)
a,part,b=s[:pos],s[pos:end],s[end:]
part,n=re.subn(r"crate::p_[a-z0-9]+::g_New\(g_i\)","Default::default()",part)
assert n==1, part
p.write_text(a+part+b)
PYTHON
rc=0
rust_case=mutant native test --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml" g_TestLink3 >"$out/mutant.txt" 2>&1||rc=$?
[[ $rc != 0 ]]
grep -F 'r.Len() == 1; expected 2' "$out/mutant.txt"
