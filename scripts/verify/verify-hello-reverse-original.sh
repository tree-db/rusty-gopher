#!/usr/bin/env bash
# Verify the complete original hello/reverse package at golang/example 7f05d217867b2af52b0a28c6d1c91df97e1b5b39.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BUILT_GO2RUST UPSTREAM_HELLO_MODULE FRESH_EVIDENCE_DIR" >&2; exit 2; }
compiler=$(realpath -e "$1")
src=$(realpath -e "$2")
mkdir -- "$3"
out=$(realpath -e "$3")
mkdir -p -- "$out"/{path,home,tmp}
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$out/tmp" GOTMPDIR="$out/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
(cd "$src"; sha256sum -c <<'HASH'
871d21b1a308c410ed106ac91e69eb0a1d4870350c776aa92816854e371c6641  go.mod
b7c16bdd747b3decc81aaa59dbc0b77cadb2ee1b7e941f661155da3e4cc6d7c2  hello.go
85ae2b79687ba3a7b1475e9d859e830f0f85c1da716594fdb8ffbe9afdd2b6f9  reverse/example_test.go
4910698348676d13ee171255cef9b2414f22d97635619377ada81c93843699a1  reverse/reverse.go
1311adf3bca22a04146ead37a3b10f67a0c4ecf8b1a5bfa0e793c3e540662025  reverse/reverse_test.go
HASH
) >"$out/sources.log"
[[ $(cd "$src"; go list -mod=readonly -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}}' ./reverse) == '[reverse.go] [reverse_test.go] [example_test.go]' ]]
sha256sum "$compiler" >"$out/compiler.sha256"
go version -m "$compiler" >"$out/compiler-build-info"
(cd "$src"; go test -mod=readonly -p=1 -count=1 -v ./reverse) >"$out/go.log" 2>&1
for root in TestString ExampleString; do grep -Fq -- "--- PASS: $root (" "$out/go.log"; done
for crate in generated-rust repeat; do
    "$compiler" translate --source "$src" --package ./reverse --tests unit-examples \
        --postprocess none --out "$out/$crate" >"$out/$crate.log" 2>&1
done
diff -rq -- "$out/generated-rust" "$out/repeat"
python3 -IB - "$src" "$out/generated-rust" <<'PY'
import hashlib, json, sys
from pathlib import Path
source, crate = map(Path, sys.argv[1:])
manifest = json.loads((crate / "go2rust-manifest.json").read_bytes())
roles = {"reverse/reverse.go": "production", "reverse/reverse_test.go": "test", "reverse/example_test.go": "test"}
assert len(manifest["files"]) == len(roles)
assert manifest["not_selected"] is None
for row in manifest["files"]:
    assert roles.pop(row["go"]) == row["role"]
    assert row["sha256"] == hashlib.sha256((source / row["go"]).read_bytes()).hexdigest()
    assert row["rust"] == "src/ported/" + row["go"].removesuffix(".go") + ".rs"
    assert (crate / row["rust"]).is_file()
selection = json.loads((crate / "go2rust-test-selection.json").read_bytes())
assert selection["package"] == "golang.org/x/example/hello/reverse"
assert [(r["name"], r["kind"], r["selected"]) for r in selection["roots"]] == [
    ("ExampleString", "example", True), ("TestString", "unit", True)]
assert not list(crate.rglob("*.go"))
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$out/path/$x"; done
for x in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$x")")" "$out/path/$x"; done
! PATH="$out/path" command -v go
for profile in debug release; do
    opts=(); [[ $profile != release ]] || opts+=(--release)
    (cd "$out/generated-rust"; env -i PATH="$out/path" HOME="$out/home" TMPDIR="$out/tmp" \
        CARGO_HOME="$out/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_TARGET_DIR="$out/target" \
        cargo test --offline --locked --lib "${opts[@]}") >"$out/rust-$profile.log" 2>&1
    for root in TestString ExampleString; do grep -Eq "^test (.*::)?g_$root [.][.][.] ok$" "$out/rust-$profile.log"; done
    grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$out/rust-$profile.log"
done
echo 'PASS: both original Go roots and all three file mappings in stock Go and Go-free Rust debug/release'
