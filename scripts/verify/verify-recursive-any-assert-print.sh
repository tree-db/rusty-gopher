#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
c=$(realpath "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/go" "$w/tools" "$w/home"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
printf 'module example.invalid/assertprint\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$root/oracle/recursive-any-assert-print/command.go.in" "$w/go/main.go"
(cd "$w/go";go run -buildvcs=false .) >"$out/command-go.txt"
"$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$out/command"
for shape in nil mismatch; do
  sed '/p.Value=19/,$d' "$root/oracle/recursive-any-assert-print/command.go.in" >"$w/go/main.go"
  if [[ $shape == mismatch ]]; then printf ' p.Value=int64(19)\n' >>"$w/go/main.go"; fi
  printf '%s\n' ' fmt.Println("before")' ' fmt.Println(observed(p).(int))' '}' >>"$w/go/main.go"
  rc=0
  (cd "$w/go";go run -buildvcs=false .) >"$out/$shape-go.txt" 2>"$out/$shape-go-stderr.txt" || rc=$?
  [[ $rc != 0 ]]
  printf 'before\npayload\n' | cmp - "$out/$shape-go.txt"
  "$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$out/$shape"
done
grep -F 'interface conversion: interface {} is nil, not int' "$out/nil-go-stderr.txt"
grep -F 'interface conversion: interface {} is int64, not int' "$out/mismatch-go-stderr.txt"
sed 's/fmt.Println(observed(p).(int))/fmt.Println("separate",observed(p).(int))/' "$root/oracle/recursive-any-assert-print/command.go.in" >"$w/go/main.go"
(cd "$w/go";go run -buildvcs=false .) >"$out/multiple-go.txt"
rc=0
"$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$out/multiple" >"$out/multiple-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/multiple" && ! -L "$out/multiple" ]]
grep -F 'requires a two-result builtin scalar assertion' "$out/multiple-refusal.txt"
rm -rf "$w/go"
src=$(go env GOROOT)/src
go test -v -count=1 -run '^ExampleRing_(Len|Next|Prev|Do|Move|Link|Unlink)$' container/ring >"$out/ring-go.txt"
for dir in "$out/ring" "$w/repeat";do
 "$c" translate --stock-stdlib --source "$src" --package ./container/ring --tests examples --example-root ExampleRing_Len --example-root ExampleRing_Next --example-root ExampleRing_Prev --example-root ExampleRing_Do --example-root ExampleRing_Move --example-root ExampleRing_Link --example-root ExampleRing_Unlink --postprocess none --out "$dir"
done
diff -rq "$out/ring" "$w/repeat"
python3 -I -B - "$out/ring/go2rust-test-selection.json" <<'PYTHON'
import json, sys
with open(sys.argv[1], encoding="utf-8") as stream:
    roots = json.load(stream)["roots"]
assert len(roots) == 15
assert {r["name"] for r in roots if r["selected"]} == {
    "ExampleRing_" + x for x in ("Len", "Next", "Prev", "Do", "Move", "Link", "Unlink")
}
PYTHON
go test -v -count=1 container/ring >"$out/ring-go-all.txt"
[[ $(grep -Fc -- '--- PASS:' "$out/ring-go-all.txt") == 15 ]]
rc=0
"$c" translate --stock-stdlib --source "$src" --package ./container/ring --tests include --postprocess none --out "$out/ring-all" >"$out/ring-all-refusal.txt" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$out/ring-all" && ! -L "$out/ring-all" ]]
grep -F 'callbacks and test handles cannot be captured in helper closures' "$out/ring-all-refusal.txt" ||
  grep -F '"path":"container/ring/ring_test.go","line":20,"column":3,"detail":"nonlocal selector or field/method"' "$out/ring-all-refusal.txt"
for p in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$p")" "$w/tools/$p";done
! PATH="$w/tools" command -v go
native() { env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for mode in debug release;do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 rust_case=command native run --quiet --offline --locked --manifest-path "$out/command/Cargo.toml" "${flags[@]}" >"$out/command-rust-$mode.txt"
 cmp "$out/command-go.txt" "$out/command-rust-$mode.txt"
 for shape in nil mismatch; do
   rc=0
   rust_case="$shape" native run --quiet --offline --locked --manifest-path "$out/$shape/Cargo.toml" "${flags[@]}" >"$out/$shape-rust-$mode.txt" 2>"$out/$shape-rust-$mode-stderr.txt"||rc=$?
   [[ $rc != 0 ]]
   cmp "$out/$shape-go.txt" "$out/$shape-rust-$mode.txt"
   grep -Fx "$(sed -n 's/^panic: //p' "$out/$shape-go-stderr.txt" | head -1)" "$out/$shape-rust-$mode-stderr.txt"
 done
 rust_case=ring native test --quiet --offline --locked --manifest-path "$out/ring/Cargo.toml" "${flags[@]}" >"$out/ring-rust-$mode.txt"
 grep -F '7 passed; 0 failed' "$out/ring-rust-$mode.txt"
done
