#!/usr/bin/env bash
# Pure stock ascii helpers: this Go package does not open network connections.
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
f2af00c0c1b74c279c0bd7d1b0054a5440cb4046cbd60292dfc1aa4ada76845e  net/http/internal/ascii/print.go
3ae0de98eaa5f0019349945fe560938f75b0aae108f80e42edfc7914e0458ca0  net/http/internal/ascii/print_test.go
HASH
)
go test -p 1 -count=1 -run '^(TestEqualFold|TestIsPrint)$' -v net/http/internal/ascii >"$out/go.log" 2>&1
grep -F -- '--- PASS: TestEqualFold (' "$out/go.log"
grep -F -- '--- PASS: TestIsPrint (' "$out/go.log"
[[ $(grep -Fc -- '--- PASS: TestEqualFold/' "$out/go.log") == 4 ]]
[[ $(grep -Fc -- '--- PASS: TestIsPrint/' "$out/go.log") == 7 ]]
rc=0
"$compiler" translate --source "$src" --stock-stdlib --package ./net/http/internal/ascii --tests include \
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
source = "net/http/internal/ascii"
assert {(r["go"],r["role"]) for r in files} == {(source+"/print.go","production"),(source+"/print_test.go","test")}
for row in files:
    assert row["sha256"] == hashlib.sha256((stock/row["go"]).read_bytes()).hexdigest()
    assert (crate/row["rust"]).is_file()
assert not list(crate.rglob("*.go"))
body = (crate/next(r["rust"] for r in files if r["role"]=="test")).read_text()
assert body.count("crate::go_subtest::run(") == 2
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
    grep -Eq '^test (.*::)?g_TestEqualFold [.][.][.] ok$' "$out/rust-$profile.log"
    grep -Eq '^test (.*::)?g_TestIsPrint [.][.][.] ok$' "$out/rust-$profile.log"
    grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$out/rust-$profile.log"
done
cp -a "$w/crate" "$out/generated-rust"
echo 'PASS: complete unchanged stock ASCII helper package and both original Go and Go-free Rust tests'
