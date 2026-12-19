#!/usr/bin/env bash
# Stock Go 1.26.3, unchanged cmp and external cmp_test.go.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
baseline=$(realpath -e "$1"); candidate=$(realpath -e "$2")
mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,rust-only}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
s="$(go env GOROOT)/src"
(cd "$s"; sha256sum -c <<'HASH'
9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b  cmp/cmp.go
e6b076d02183cec141cd4ede570942623c20e0e5e50604c0b5fea2987a6a2795  cmp/cmp_test.go
HASH
)
go test -p 1 -v -count=1 -run '^ExampleOr$' cmp >"$out/go-original.log"
grep -Fq -- '--- PASS: ExampleOr' "$out/go-original.log"
flags=(--stock-stdlib --source "$s" --package ./cmp --postprocess none)
refuse() {
  local compiler=$1 id=$2 rc=0
  shift 2
  "$compiler" translate "${flags[@]}" --out "$w/$id" "$@" >"$out/$id.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/$id" && ! -L "$w/$id" ]]
  grep -Fq 'unsupported import unsafe' "$out/$id.log"
}
refuse "$baseline" before --tests examples --example-root ExampleOr
refuse "$candidate" complete --tests unit-examples
refuse "$candidate" callback --tests examples --example-root ExampleOr_sort
refuse "$candidate" retained-callback --tests examples --example-root ExampleOr --example-root ExampleOr_sort
"$baseline" translate "${flags[@]}" --tests omit --out "$w/production-before"
"$candidate" translate "${flags[@]}" --tests omit --out "$w/production-after"
diff -rq "$w/production-before" "$w/production-after"
for destination in "$out/pristine" "$w/repeat"; do
 "$candidate" translate "${flags[@]}" --tests examples --example-root ExampleOr --out "$destination"
done
diff -rq "$out/pristine" "$w/repeat"
python3 -I -B - "$s" "$out/pristine" <<'PY'
from pathlib import Path
import hashlib
import json
import re
import sys

if not __debug__:
    raise SystemExit("assertions required")

source, rust = map(Path, sys.argv[1:])
manifest = json.loads((rust/"go2rust-manifest.json").read_bytes())
files = {r["go"]: r for r in manifest["files"]}
assert set(files) == {"cmp/cmp.go", "cmp/cmp_test.go"}
for path, item in files.items():
    assert hashlib.sha256((source/path).read_bytes()).hexdigest() == item["sha256"]
    assert (rust/item["rust"]).is_file()
assert files["cmp/cmp.go"]["role"] == "production"
assert files["cmp/cmp_test.go"]["role"] == "test"
selection = json.loads((rust/"go2rust-test-selection.json").read_bytes())
assert selection["mode"] == "examples" and selection["package"] == "cmp"
assert len(selection["roots"]) == 8
assert [r["name"] for r in selection["roots"] if r["selected"]] == ["ExampleOr"]
assert [r["name"] for r in selection["omitted_closed_example_fixtures"]] == ["negzero", "nonnilptr", "nilptr", "tests"]
test = (rust/files["cmp/cmp_test.go"]["rust"]).read_text()
assert test.count("::g_Or::<crate::go_string::Str>(") == 3
assert "nonnilptr" not in test and "nilptr" not in test
capture = re.findall(r"}, &\[([0-9,]+)\]\);", test)
assert len(capture) == 1
expected = bytes(int(x) for x in capture[0].strip(",").split(","))
assert expected == b"default\nsome text\nsome text"
PY
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/rust-only/$t"; done
for t in cc gcc ar as ld; do ln -s "$(realpath -e "$(command -v "$t")")" "$w/rust-only/$t"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
native() {
 local crate=$1 mode=$2
 shift 2
 env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$w/target-$mode" \
   "$w/rust-only/cargo" test --quiet --offline --locked --manifest-path "$crate/Cargo.toml" --lib "$@" -- g_ExampleOr
}
for mode in debug release; do
 args=()
 [[ $mode != release ]] || args=(--release)
 native "$out/pristine" selected "${args[@]}" >"$out/rust-$mode.log" 2>&1
 grep -Fq '1 passed; 0 failed' "$out/rust-$mode.log"
done
cp -a "$out/pristine" "$w/mutant"
python3 -I -B - "$w/mutant/src/ported/cmp/cmp.rs" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s, sep, or_body = p.read_text().partition("pub fn g_Or<")
assert sep and or_body.count("return _go_generic_2.clone();") == 1
p.write_text(s+sep+or_body.replace("return _go_generic_2.clone();", "return _go_generic_1.clone();"))
PY
rc=0
native "$w/mutant" mutant >"$out/rust-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -Fq 'Go Example stdout differs' "$out/rust-mutant.log"
grep -Eq 'g_ExampleOr.*FAILED' "$out/rust-mutant.log"
echo 'PASS: unchanged external cmp.ExampleOr selects the original generic Or, matches stdout in Go-free native Rust in both profiles, and detects implementation poison'
