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
go test -v -count=1 -run '^Test(CornerCases|New|Link2|Unlink|LinkUnlink|MoveEmptyRing)$' container/ring >"$out/ring-go.txt"
for result in "$out/ring" "$w/repeat"; do
 "$compiler" translate --stock-stdlib --source "$src" --package ./container/ring --tests named-unit --test-file ring_test.go \
   --omit-unit-root TestLink1 --omit-unit-root TestLink3 --postprocess none --out "$result"
done
diff -rq "$out/ring" "$w/repeat"
python3 -I -B - "$out/ring/go2rust-test-selection.json" <<'PYTHON'
import json,sys
with open(sys.argv[1], encoding="utf-8") as stream:
    selection=json.load(stream)
assert {r["name"] for r in selection["roots"] if r["selected"]} == {
    "TestCornerCases", "TestNew", "TestLink2", "TestUnlink", "TestLinkUnlink", "TestMoveEmptyRing"
}
assert len(selection["roots"]) == 8
assert {r["name"] for r in selection["omitted_unit_helpers"]} == {"dump"}
PYTHON
printf 'module example.invalid/fixture\ngo 1.26.3\n' >"$w/fixture/go.mod"
sourcefile="$root/oracle/recursive-zero-local/identity.go.in"
cp "$sourcefile" "$w/fixture/main.go"
(cd "$w/fixture"; go run -buildvcs=false .) >"$out/identity-go.txt"
"$compiler" translate --source "$w/fixture" --package . --tests omit --postprocess none --out "$out/identity"
for shape in copy method-value closed-capture; do
 case "$shape" in
  copy) sed 's/q := \&x/copy := x; q := \&copy/' "$sourcefile" >"$w/fixture/main.go";;
  method-value) sed 's/a := x.Touch()/f := x.Touch; a := f()/' "$sourcefile" >"$w/fixture/main.go";;
  closed-capture) sed 's/a := x.Touch()/a := func() *Node { return x.Touch() }()/' "$sourcefile" >"$w/fixture/main.go";;
 esac
 (cd "$w/fixture"; go run -buildvcs=false .) >"$out/$shape-go.txt"
 rc=0
 "$compiler" translate --source "$w/fixture" --package . --tests omit --postprocess none --out "$out/$shape" >"$out/$shape-refusal.txt" 2>&1||rc=$?
 [[ $rc == 2 && ! -e "$out/$shape" && ! -L "$out/$shape" ]]
done
grep -F 'recursive records require pointer storage (not by-value escape)' "$out/copy-refusal.txt"
grep -F 'recursive records require pointer storage (not by-value escape)' "$out/method-value-refusal.txt"
grep -F 'closure capture of same-type recursive record graph values is not lowered' "$out/closed-capture-refusal.txt"
rm -rf "$w/fixture" "$w/repeat"
for tool in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$tool")" "$w/tools/$tool";done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
printf '0 1\ntrue true false\nfalse\nfalse false\ntrue\n3\n' | cmp - "$out/identity-go.txt"
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 rust_case=ring native test --quiet --offline --locked --manifest-path "$out/ring/Cargo.toml" "${flags[@]}" >"$out/ring-rust-$mode.txt"
 grep -F '6 passed; 0 failed' "$out/ring-rust-$mode.txt"
 rust_case=identity native run --quiet --offline --locked --manifest-path "$out/identity/Cargo.toml" "${flags[@]}" >"$out/identity-rust-$mode.txt"
 cmp "$out/identity-go.txt" "$out/identity-rust-$mode.txt"
done
cp -a "$out/ring" "$w/mutant"
python3 -I -B - "$w/mutant/src/ported/container/ring/ring_test.rs" <<'PYTHON'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
pos=s.index("fn g_TestMoveEmptyRing(")
before,part=s[:pos],s[pos:]
assert part.count("::new_with(Default::default)") == 1
p.write_text(before+part.replace("::new_with(Default::default)","::default()"))
PYTHON
rc=0
rust_case=mutant native test --quiet --offline --locked --manifest-path "$w/mutant/Cargo.toml" g_TestMoveEmptyRing >"$out/mutant.txt" 2>&1||rc=$?
[[ $rc != 0 ]]
grep -F 'nil Go recursive record pointer' "$out/mutant.txt"
