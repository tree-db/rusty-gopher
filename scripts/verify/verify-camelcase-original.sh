#!/usr/bin/env bash
# Whole unchanged fatih/camelcase package, explicit pinned heap append profile.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BUILT_GO2RUST PINNED_UPSTREAM_CHECKOUT FRESH_EVIDENCE_DIR" >&2; exit 2; }
compiler=$(realpath -e "$1")
src=$(realpath -e "$2")
[[ $(git -C "$src" rev-parse HEAD) == 556ff7492a5951b9959f0b2bec76cfbd62d0f176 ]]
[[ -z $(git -C "$src" status --porcelain=v1) ]]
mkdir -- "$3"; out=$(realpath -e "$3")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p -- "$w"/{home,only-rust,tmp}
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
(cd "$src"; sha256sum -c <<'HASH'
240f802fd91b1cabe3126514745c285e59b3cc34c19b758169d8044e837ec742  go.mod
49df7b16fb1e527c04770249d5f9533ce8edb715e2766da32b1ec16b0d5e1de9  camelcase.go
2176a5b40d3fc58c7397c5d1382c0ff9bd4d03bad36831cf38be79abbeb48d1f  camelcase_test.go
b2ffbe485b8e503f07853fbdfa79a51b0d2902f9d44e18d913666b6ddde83b57  LICENSE.md
HASH
)
roots=(ExampleSplit)
profile=go1.26.3-linux-amd64-v1-heap
printf 'append_profile=%s\n' "$profile" >"$out/profile"
sha256sum "$compiler" >"$out/compiler.sha256"
go version -m "$compiler" >"$out/compiler-build-info"
cp -- "$src/LICENSE.md" "$out/upstream-LICENSE.md"
(cd "$src"; go test -mod=readonly -p 1 -gcflags=all=-d=variablemakethreshold=0 -count=1 -v .) >"$out/go.log" 2>&1
for root in "${roots[@]}"; do grep -F -- "--- PASS: $root (" "$out/go.log"; done
[[ $(grep -Ec '^--- PASS: (Test|Example)' "$out/go.log") == 1 ]]
rc=0
"$compiler" translate --source "$src" --package . --tests unit-examples \
    --postprocess none --append-profile "$profile" --out "$w/crate" >"$out/translate.log" 2>&1 || rc=$?
if (( rc != 0 )); then
    cat "$out/translate.log" >&2
    [[ "$rc" == 2 && ! -e "$w/crate" && ! -L "$w/crate" ]]
    exit 2
fi
python3 -IB - "$src" "$w/crate" <<'PY'
import hashlib, json, sys
from pathlib import Path
stock, crate = map(Path, sys.argv[1:])
files = json.loads((crate/"go2rust-manifest.json").read_bytes())["files"]
expected = {("camelcase.go","production"),("camelcase_test.go","test")}
assert {(r["go"],r["role"]) for r in files} == expected
assert {r["package"] for r in files} == {"github.com/fatih/camelcase"}
roots = json.loads((crate/"go2rust-test-selection.json").read_bytes())["roots"]
assert [(r["name"],r["kind"],r["selected"]) for r in roots] == [("ExampleSplit","example",True)]
for row in files:
    assert row["sha256"] == hashlib.sha256((stock/row["go"]).read_bytes()).hexdigest()
    assert (crate/row["rust"]).is_file()
assert not list(crate.rglob("*.go"))
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/only-rust/$x"; done
for x in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$x")")" "$w/only-rust/$x"; done
! PATH="$w/only-rust" command -v go
for profile in debug release; do
    opts=(); [[ "$profile" != release ]] || opts+=(--release)
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
        CARGO_INCREMENTAL=0 CARGO_TARGET_DIR="$w/target" "$w/only-rust/cargo" test --offline --locked \
        --manifest-path "$w/crate/Cargo.toml" --lib "${opts[@]}" >"$out/rust-$profile.log" 2>&1
    for root in "${roots[@]}"; do grep -Eq "^test (.*::)?g_$root [.][.][.] ok$" "$out/rust-$profile.log"; done
    grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$out/rust-$profile.log"
done
[[ -z $(git -C "$src" status --porcelain=v1) ]]
cp -a "$w/crate" "$out/generated-rust"
echo 'PASS: complete unchanged camelcase package and all 17 cases of its sole original stdout ExampleSplit in Go and Go-free Rust (explicit heap profile)'
