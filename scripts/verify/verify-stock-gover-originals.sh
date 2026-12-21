#!/usr/bin/env bash
# Replay the complete pinned Go toolchain-version core and all five original unit roots.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 BUILT_GO2RUST FRESH_EVIDENCE_DIR" >&2; exit 2; }
compiler=$(realpath -e "$1")
mkdir -- "$2"; out=$(realpath -e "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p -- "$w"/{home,only-rust,tmp}
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
src="$(go env GOROOT)/src"
(cd "$src"; sha256sum -c <<'HASH'
676d41a053ac52e7dbb95c0a6581d17ffe98a1b170f7e826b1a2c2e746186ba5  internal/gover/gover.go
c1d3c0d4e0c27b363b5b52a870f3e56b09ec7d5ccd4543463722987e9145a2b9  internal/gover/gover_test.go
HASH
)
roots=(TestCompare TestParse TestLang TestIsLang TestIsValid)
go test -p 1 -count=1 -gcflags=all=-d=variablemakethreshold=0 -v internal/gover >"$out/go.log" 2>&1
for root in "${roots[@]}"; do grep -F -- "--- PASS: $root (" "$out/go.log"; done
[[ $(grep -c '^--- PASS: Test' "$out/go.log") == 5 ]]
rc=0
"$compiler" translate --source "$src" --stock-stdlib --package ./internal/gover --tests include --append-profile go1.26.3-linux-amd64-v1-heap \
    --postprocess none --out "$w/crate" >"$out/translate.log" 2>&1 || rc=$?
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
source = "internal/gover"
assert {(r["go"],r["role"]) for r in files} == {(source+"/gover.go","production"),(source+"/gover_test.go","test")}
for row in files:
    assert row["sha256"] == hashlib.sha256((stock/row["go"]).read_bytes()).hexdigest()
    assert (crate/row["rust"]).is_file()
assert not list(crate.rglob("*.go"))
assert json.loads((crate/"go2rust-stock-stdlib.json").read_bytes()) == {"go":"go1.26.3","packages":[source]}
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
    grep -Fq '5 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$out/rust-$profile.log"
done
cp -a "$w/crate" "$out/generated-rust"
echo 'PASS: complete unchanged stock internal/gover package and all five original Go and Go-free Rust tests'
