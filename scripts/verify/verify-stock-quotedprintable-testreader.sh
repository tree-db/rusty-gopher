#!/usr/bin/env bash
# Replay exactly one untouched stock quoted-printable reader test.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 BUILT_GO2RUST FRESH_EVIDENCE_DIR" >&2; exit 2; }
compiler=$(realpath -e -- "$1")
mkdir -- "$2"
out=$(realpath -e -- "$2")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p -- "$w"/{home,only-rust,tmp}
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=off GOSUMDB=off GOMAXPROCS=1 TMPDIR="$w/tmp" GOTMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
stock=$(go env GOROOT)/src
q="$stock/mime/quotedprintable"
files=("$q/reader.go" "$q/writer.go" "$q/reader_test.go")
tests="$q/reader_test.go"
(cd "$stock"; sha256sum -c <<'HASH'
8caa6835cbdea786381063601d021dc775751bf39c5b8d41a965f6370648227b  mime/quotedprintable/reader.go
c180dbcf62cfe6c686698b698883891703bdf93da7d27c722dac85e628683114  mime/quotedprintable/writer.go
47df3df2d7b06a95a5016c3a3189e1bb17aec0f564ce6889ba9dbf1ca68ea8f6  mime/quotedprintable/reader_test.go
HASH
)
root=TestReader
goflag=-gcflags=all=-d=variablemakethreshold=0
go test -p 1 -count=1 "$goflag" -run "^$root$" -v mime/quotedprintable >"$out/canonical-go.log" 2>&1
go test -p 1 -count=1 "$goflag" -run "^$root$" -v "${files[@]}" >"$out/named-go.log" 2>&1
for x in canonical named; do grep -Fq -- "--- PASS: $root " "$out/$x-go.log"; done
# TestExhaustive is a separate exhaustive external-oracle test.
# No cases or mismatch/error assertions within TestReader are removed.
args=(--omit-unit-root TestExhaustive)
status=0
"$compiler" translate --source "$stock" --package ./mime/quotedprintable --stock-stdlib \
    --tests named-unit --test-file reader_test.go "${args[@]}" \
    --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/crate" >"$out/translate.log" 2>&1 || status=$?
if (( status != 0 )); then
    cat "$out/translate.log" >&2
    test ! -e "$w/crate"
    exit "$status"
fi
python3 -I -B - "$stock" "$w/crate" "$root" <<'PY'
import hashlib, json, re, sys
from pathlib import Path
stock, crate = map(Path, sys.argv[1:3])
root = sys.argv[3]
def read(name):
    return json.loads((crate/name).read_bytes())
rel = "mime/quotedprintable/reader_test.go"
rows = read("go2rust-manifest.json")["files"]
assert {(r["go"], r["role"]) for r in rows} == {("mime/quotedprintable/reader.go","production"), ("mime/quotedprintable/writer.go","production"), (rel,"test")}
for row in rows:
    assert row["sha256"] == hashlib.sha256((stock/row["go"]).read_bytes()).hexdigest()
    assert (crate/row["rust"]).is_file()
orig = set(re.findall(r"^func (Test\w+)\(", (stock/rel).read_text(), re.M))
units = [r for r in read("go2rust-test-selection.json")["roots"] if r["kind"]=="unit"]
assert orig == {root, 'TestExhaustive'} and len(units)==2
assert {r["name"] for r in units if not r["selected"]} == orig-{root}
assert [(r["name"],r["go"]) for r in units if r["selected"]] == [(root,rel)]
assert not list(crate.rglob('*.go'))
identity = read('go2rust-named-stock-tests.json')
assert identity['original_package'] == 'mime/quotedprintable'
assert identity['oracle_file_arguments'] == ['reader.go','writer.go','reader_test.go']
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/only-rust/$x"; done
for x in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$x")")" "$w/only-rust/$x"; done
! PATH="$w/only-rust" command -v go
for mode in debug release; do
    opts=()
    if [[ $mode == release ]]; then opts+=(--release); fi
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/.cargo" \
        CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_TARGET_DIR="$w/target" \
        "$w/only-rust/cargo" test --offline --locked --manifest-path "$w/crate/Cargo.toml" --lib "${opts[@]}" >"$out/rust-$mode.log" 2>&1
    grep -Eq "^test (.*::)?g_$root [.][.][.] ok$" "$out/rust-$mode.log"
    grep -Fq '1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$out/rust-$mode.log"
done
mkdir -p "$out/original/mime/quotedprintable" "$out/generated"
cp -- "${files[@]}" "$out/original/mime/quotedprintable/"
cp -- "$(go env GOROOT)/LICENSE" "$out/LICENSE"
cp -R "$w/crate/src" "$out/generated/"
cp "$w/crate/"{Cargo.toml,Cargo.lock,go2rust-*.json} "$out/generated/"
echo "PASS: unchanged stock quotedprintable.$root passed in canonical and named Go, and Go-free Rust debug/release"
