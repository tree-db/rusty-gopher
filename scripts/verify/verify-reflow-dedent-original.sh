#!/usr/bin/env bash
# A real pinned reflow package and a separate ordinary WriteByte state witness.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 COMPILER PINNED_REFLOW_CHECKOUT NEW_EVIDENCE" >&2; exit 2; }
compiler=$(realpath -e "$1")
checkout=$(realpath -e "$2")
mkdir -- "$3"
report=$(realpath -e "$3")
work=$(mktemp -d)
phase=setup
finish() {
    status=$?
    printf '%s\t%s\n' "$phase" "$status" >"$report/status.tsv"
    rm -rf -- "$work"
}
trap finish EXIT
mkdir -- "$work"/{original,witness,tools,home,tmp,modcache}
original="$work/original"
witness="$work/witness"

export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOEXPERIMENT=
export GOFLAGS=-mod=readonly GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOPROXY=off GOSUMDB=off GOMODCACHE="$work/modcache"
export GOMAXPROCS=2 GOTMPDIR="$work/tmp" TMPDIR="$work/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
go version >"$report/go-version.txt"
[[ $(cat "$report/go-version.txt") == 'go version go1.26.3 linux/amd64' ]]
rb="$(rustc --print sysroot)/bin"
"$rb/rustc" -vV >"$report/rustc-version.txt"
grep -Fxq 'release: 1.93.1' "$report/rustc-version.txt"
grep -Fxq 'host: x86_64-unknown-linux-gnu' "$report/rustc-version.txt"
for t in rustc rustdoc cargo; do ln -s "$rb/$t" "$work/tools/$t"; done
for t in cc gcc ld as ar; do ln -s "$(realpath -e "$(command -v "$t")")" "$work/tools/$t"; done
if PATH="$work/tools" command -v go >/dev/null; then exit 2; fi
sha256sum "$compiler" >"$report/compiler.sha256"
go version -m "$compiler" >"$report/compiler-build-info.txt"
printf '%s\n' 'default append and package profile; no native Go after Rust generation' >"$report/profile.txt"

phase=upstream-source
commit=602e329532049c9e33fa8c74e352a46fb9486947
tree=e5c74d55fdb5c6929a7c2afaf5a01939a91bca62
[[ $(git --no-replace-objects -C "$checkout" rev-parse HEAD) == "$commit" ]]
[[ $(git --no-replace-objects -C "$checkout" rev-parse 'HEAD^{tree}') == "$tree" ]]
[[ $(git --no-replace-objects -C "$checkout" rev-parse 'HEAD:dedent') == 8226207eae99c74de05174fed806fe5ad27f5685 ]]
git --no-replace-objects -C "$checkout" archive "$commit" LICENSE go.mod go.sum dedent |
    tar -xf - -C "$original"
printf '%s %s\n' "$commit" "$tree" >"$report/source-tree.txt"
cat >"$report/source-blobs.txt" <<'PINS'
8532c45c96fecb893c4bbfa631a82618ccc57975  LICENSE
4f19a6d804fc20af80aae2201b9381e072a6ba68  go.mod
c6190f94bd95597c9d3bd19730310f8fb433ba3e  go.sum
289c07b29f8e6b55335ad037b4fafcccf27090e2  dedent/dedent.go
76c609566dd69083fd0f224f38cf50171765064e  dedent/dedent_test.go
PINS
check_upstream() {
    while read -r digest file; do
        [[ $(git hash-object --no-filters "$original/$file") == "$digest" ]] || return 2
    done <"$report/source-blobs.txt"
}
check_upstream
cp -- "$original/LICENSE" "$report/LICENSE.upstream"
# The selected files have only standard imports. If the pinned Go 1.13
# metadata needs its declared graph, preload it by checksum through the
# canonical Go proxy in CI. The Go oracle and transpiler remain offline.
if [[ ${RG_PREFETCH_REFLOW_MODULES:-0} == 1 ]]; then
    phase=upstream-module-cache
    (cd "$original"; timeout 40s env GOFLAGS= GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org \
        go mod download -modcacherw -json) >"$report/module-prefetch.json" 2>"$report/module-prefetch.stderr"
    check_upstream
fi

phase=ordinary-witness
cat >"$witness/go.mod" <<'MODULE'
module example.org/buffer-write-byte

go 1.26.3
MODULE
cat >"$witness/buffer.go" <<'GO'
package bufferwritebyte

import "bytes"

func Observe(x byte) (string, string, int, bool) {
    var b bytes.Buffer
    e1 := b.WriteByte(x)
    e2 := b.WriteByte(0)
    snapshot := b.String()
    head, readErr := b.ReadByte()
    e3 := b.WriteByte(0xff)
    unread := b.String()
    n := b.Len()
    return snapshot, unread, n, e1 == nil && e2 == nil && readErr == nil && e3 == nil && head == x
}
GO
cat >"$witness/buffer_test.go" <<'GO'
package bufferwritebyte

import "testing"

func TestWriteByteState(t *testing.T) {
    before, unread, n, ok := Observe('Z')
    if !ok || before != "Z\x00" || unread != "\x00\xff" || n != 2 {
        t.Fatal("WriteByte must preserve bytes, snapshots, the live read cursor and nil errors")
    }
    before, unread, n, ok = Observe(0x9d)
    if !ok || before != "\x9d\x00" || unread != "\x00\xff" || n != 2 {
        t.Fatal("WriteByte must preserve all byte values without UTF-8 decoding")
    }
}
GO
mkdir -- "$report/ordinary-witness-source"
cp -- "$witness"/{go.mod,buffer.go,buffer_test.go} "$report/ordinary-witness-source/"

for suite in original witness; do
    phase="$suite-go"
    input="$work/$suite"
    replay="$report/$suite"
    rust="$work/rust-$suite"
    package=.
    if [[ $suite == original ]]; then package=./dedent; fi
    mkdir -- "$replay"
    (cd "$input"; timeout 60s go test -p=1 -count=1 -json "$package") \
        >"$replay/go.jsonl" 2>"$replay/go.stderr"
    if [[ $suite == original ]]; then check_upstream; fi
    python3 -IB - "$replay" "$suite" <<'PY'
import json
import sys
from pathlib import Path
out, suite = Path(sys.argv[1]), sys.argv[2]
root, package = (
    ("TestDedent", "github.com/muesli/reflow/dedent") if suite == "original"
    else ("TestWriteByteState", "example.org/buffer-write-byte")
)
events = [json.loads(line) for line in (out / "go.jsonl").read_text().splitlines()]
assert not any(e["Action"] in {"fail", "skip"} for e in events), events
assert [e["Test"] for e in events if e["Action"] == "pass" and "Test" in e] == [root], events
assert [e["Package"] for e in events if e["Action"] == "pass" and "Test" not in e] == [package], events
PY

    phase="$suite-translate"
    if timeout 60s "$compiler" translate --source "$input" --package "$package" --tests unit-examples \
        --rust-layout legacy --postprocess none --out "$rust" >"$replay/translate.stdout" 2>"$replay/translate.stderr"; then
        cp -- "$rust"/go2rust-*.json "$replay/"
    else
        rc=$?
        cat -- "$replay/translate.stderr" >&2
        exit "$rc"
    fi
    if [[ $suite == original ]]; then check_upstream; fi
    phase="$suite-manifest"
    python3 -IB - "$suite" "$input" "$rust" <<'PY'
import hashlib
import json
import sys
from pathlib import Path

suite, input, rust = sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3])
if suite == "original":
    source, test, pack = "dedent/dedent.go", "dedent/dedent_test.go", "github.com/muesli/reflow/dedent"
    roots = {("TestDedent", "unit", True), ("BenchmarkDedent", "benchmark", False)}
else:
    source, test, pack = "buffer.go", "buffer_test.go", "example.org/buffer-write-byte"
    roots = {("TestWriteByteState", "unit", True)}
assert {str(p.relative_to(input)) for p in input.rglob("*.go")} == {source, test}
manifest = json.loads((rust / "go2rust-manifest.json").read_bytes())
assert len(manifest["files"]) == 2 and {r["go"] for r in manifest["files"]} == {source, test}, manifest
for row in manifest["files"]:
    path = row["go"]
    assert row["sha256"] == hashlib.sha256((input / path).read_bytes()).hexdigest(), row
    assert row["package"] == pack and row["role"] == ("test" if path == test else "production"), row
    assert row["rust"] == "src/ported/" + path.removesuffix(".go") + ".rs", row
    assert (rust / row["rust"]).is_file()
selection = json.loads((rust / "go2rust-test-selection.json").read_bytes())
assert selection["mode"] == "unit-examples"
assert len(selection["roots"]) == len(roots)
assert {(r["name"], r["kind"], r["selected"]) for r in selection["roots"]} == roots, selection
assert all(r["go"] == test for r in selection["roots"]), selection
assert not list(rust.rglob("*.go"))
provided = json.loads((rust / "go2rust-stdlib-adapters.json").read_bytes())["provided"]
assert "bytes.Buffer.WriteByte (capacity-private zero local)" in provided, provided
assert "bytes.Buffer.Bytes (aliased byte view, pinned growth)" not in provided, provided
assert (rust / ("src/ported/" + source.removesuffix(".go") + ".rs")).read_text().count(".write_byte(") == 3
PY
    mkdir -- "$replay/generated"
    cp -R -- "$rust"/{Cargo.toml,Cargo.lock,src} "$replay/generated/"
    rm -r -- "$input"

    for profile in debug release; do
        phase="$suite-rust-$profile"
        args=()
        if [[ "$profile" == release ]]; then args=(--release); fi
        (cd "$rust"; timeout 90s env -i "PATH=$work/tools" "HOME=$work/home" "CARGO_HOME=$work/home/cargo" \
            "TMPDIR=$work/tmp" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
            "$work/tools/cargo" test --offline --locked --lib "${args[@]}" -- --test-threads=1) \
            >"$replay/$profile.stdout" 2>"$replay/$profile.stderr"
        python3 -IB - "$replay" "$suite" "$profile" <<'PY'
import re
import sys
from pathlib import Path
out, suite, profile = Path(sys.argv[1]), sys.argv[2], sys.argv[3]
want = "TestDedent" if suite == "original" else "TestWriteByteState"
text = (out / (profile + ".stdout")).read_text()
assert re.findall(r"^test (?:[^\n]+::)?g_(\w+) \.\.\. ok$", text, re.M) == [want], text
assert "1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in text, text
PY
    done
done
phase=complete
echo 'PASS: untouched reflow/dedent original unit suite (8 cases) and a separate ordinary WriteByte witness in Go and Go-free Rust debug/release'
