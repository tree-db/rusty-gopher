#!/usr/bin/env bash
# Full original go-toposort suite and separate normal integer-map witnesses.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 COMPILER PINNED_DONOR_CHECKOUT NEW_EVIDENCE" >&2; exit 2; }
compiler=$(realpath -e -- "$1")
checkout=$(realpath -e -- "$2")
mkdir -- "$3"
report=$(realpath -e -- "$3")
work=$(mktemp -d)
phase=setup
finish() {
    status=$?
    printf '%s\t%s\n' "$phase" "$status" >"$report/status.tsv"
    rm -rf -- "$work"
}
trap finish EXIT
mkdir -- "$work"/{original,witness,tmp,modcache,tools,home}
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOEXPERIMENT= GOFLAGS=
export GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOMAXPROCS=2 GOTMPDIR="$work/tmp" TMPDIR="$work/tmp" GOMODCACHE="$work/modcache"
unset GOCOMPILEDEBUG GODEBUG GOCACHEPROG
go version >"$report/go-version.txt"
[[ $(cat "$report/go-version.txt") == 'go version go1.26.3 linux/amd64' ]]
rustbin="$(rustc --print sysroot)/bin"
"$rustbin/rustc" -vV >"$report/rustc-version.txt"
grep -Fxq 'release: 1.93.1' "$report/rustc-version.txt"
grep -Fxq 'host: x86_64-unknown-linux-gnu' "$report/rustc-version.txt"
for tool in cargo rustc rustdoc; do ln -s -- "$rustbin/$tool" "$work/tools/$tool"; done
for tool in cc gcc ld as ar; do ln -s -- "$(realpath -e -- "$(command -v "$tool")")" "$work/tools/$tool"; done
if PATH="$work/tools" command -v go >/dev/null; then exit 2; fi
sha256sum -- "$compiler" >"$report/compiler.sha256"
go version -m "$compiler" >"$report/compiler-build-info.txt"

phase=donor
pin=9be86dbd762f98b5b9a4eca110a3f40ef31d0375
tree=2973fb81d73d020f7db4648762d3527ceca4c61a
[[ $(git --no-replace-objects -C "$checkout" rev-parse HEAD) == "$pin" ]]
[[ $(git --no-replace-objects -C "$checkout" rev-parse 'HEAD^{tree}') == "$tree" ]]
git --no-replace-objects -C "$checkout" archive "$pin" | tar -xf - -C "$work/original"
printf '%s %s\n' "$pin" "$tree" >"$report/donor-tree.txt"
cat >"$report/donor-blobs.txt" <<'PINS'
a6a5866ad99dfaa86f1a1529707041c1e3768c53  .travis.yml
7e8f5cc0d9d055974f99d2b475c319b1cd054c25  LICENSE
cea1197d86aa3e11c170b73e11e55b5304514cfd  README.md
270ca64512c6f5b94862127957312ab4b6e86abb  toposort.go
c835650eeb70102cafb0690cf2052c024dc68590  toposort_test.go
PINS
check_donor() {
    while read -r digest file; do
        [[ $(git hash-object --no-filters "$work/original/$file") == "$digest" ]] || return 2
    done <"$report/donor-blobs.txt"
}
check_donor
cp -- "$work/original/LICENSE" "$report/LICENSE.upstream"
# The upstream predates modules. The only new file in its private copy is
# this build metadata. All of the original source remains present.
printf 'module github.com/philopon/go-toposort\n\ngo 1.26.3\n' >"$work/original/go.mod"
cp -- "$work/original/go.mod" "$report/added-harness-only.go.mod"
printf 'module example.org/integer-map-step\n\ngo 1.26.3\n' >"$work/witness/go.mod"
cat >"$work/witness/steps.go" <<'GO'
package mapstep

func tracedMap(m map[string]int) map[string]int {
    m["trace"] = m["trace"]*10 + 1
    return m
}

func tracedKey(m map[string]int, s string) string {
    m["trace"] = m["trace"]*10 + 2
    return s
}

func Update(m map[string]int) {
    tracedMap(m)[tracedKey(m, "fresh")]++
    tracedMap(m)[tracedKey(m, "existing")]--
    m["freshDown"]--
}

func UpdateWords(m map[int]uint8) {
    m[4]++
    m[5]--
}
GO
cat >"$work/witness/steps_test.go" <<'GO'
package mapstep

import "testing"

func TestMapStep(t *testing.T) {
    m := map[string]int{"existing": 8}
    alias := m
    Update(m)
    if alias["trace"] != 1212 ||
        alias["fresh"] != 1 || alias["existing"] != 7 || alias["freshDown"] != -1 {
        t.Fatal("wrong order, duplicate operand evaluation, or detached entry update")
    }
    u := map[int]uint8{4: 255}
    UpdateWords(u)
    z, present := u[4]
    if !present || z != 0 || u[5] != 255 {
        t.Fatal("integer map step must wrap in the destination width and keep membership")
    }
}
GO
mkdir -- "$report/ordinary-witness-source"
cp -- "$work/witness"/{go.mod,steps.go,steps_test.go} "$report/ordinary-witness-source/"

for suite in original witness; do
    input="$work/$suite"
    evidence="$report/$suite"
    rust="$work/rust-$suite"
    mkdir -- "$evidence"
    phase="$suite-go"
    (cd -- "$input"; timeout 90s go test -mod=readonly -gcflags=all=-d=variablemakethreshold=0 \
        -p=1 -count=1 -json .) >"$evidence/go.jsonl" 2>"$evidence/go.stderr"
    phase="$suite-translate"
    timeout 90s "$compiler" translate --source "$input" --package . --tests unit-examples \
        --append-profile go1.26.3-linux-amd64-v1-heap --rust-layout legacy --postprocess none \
        --out "$rust" >"$evidence/translate.stdout" 2>"$evidence/translate.stderr"
    cp -- "$rust"/go2rust-*.json "$evidence/"
    mkdir -- "$evidence/generated"
    cp -a -- "$rust"/{Cargo.toml,Cargo.lock,src} "$evidence/generated/"
    phase="$suite-originals-and-mapping"
    python3 -IB - "$suite" "$input" "$rust" "$evidence" <<'PY'
import hashlib
import json
import sys
from pathlib import Path

suite = sys.argv[1]
source, rust, evidence = map(Path, sys.argv[2:])
if suite == "original":
    prod, test = "toposort.go", "toposort_test.go"
    package = "github.com/philopon/go-toposort"
    roots = {"TestDuplicatedNode", "TestRemoveNotExistEdge", "TestWikipedia", "TestCycle"}
    steps = 2
else:
    prod, test = "steps.go", "steps_test.go"
    package = "example.org/integer-map-step"
    roots = {"TestMapStep"}
    steps = 5
events = [json.loads(line) for line in (evidence / "go.jsonl").read_text().splitlines()]
assert not any(row["Action"] in {"fail", "skip"} for row in events), events
passed = [row["Test"] for row in events if row["Action"] == "pass" and "Test" in row]
assert len(passed) == len(roots) and set(passed) == roots, passed
assert [row["Package"] for row in events if row["Action"] == "pass" and "Test" not in row] == [package]
assert {p.name for p in source.glob("*.go")} == {prod, test}
manifest = json.loads((rust / "go2rust-manifest.json").read_bytes())
assert len(manifest["files"]) == 2 and {row["go"] for row in manifest["files"]} == {prod, test}, manifest
for row in manifest["files"]:
    filename = row["go"]
    assert row["sha256"] == hashlib.sha256((source / filename).read_bytes()).hexdigest(), row
    assert row["package"] == package and row["role"] == ("test" if filename == test else "production"), row
    target = "src/ported/" + filename.removesuffix(".go") + ".rs"
    assert row["rust"] == target and (rust / target).is_file(), row
selection = json.loads((rust / "go2rust-test-selection.json").read_bytes())
assert selection["mode"] == "unit-examples" and len(selection["roots"]) == len(roots)
assert all(row["selected"] and row["go"] == test and row["kind"] == "unit" for row in selection["roots"])
assert {row["name"] for row in selection["roots"]} == roots, selection
assert not list(rust.rglob("*.go"))
body = (rust / "src/ported" / (prod.removesuffix(".go") + ".rs")).read_text()
assert body.count("let _g_map_step_host = ") == steps, body
assert body.count("_g_map_step_host.put(_g_map_step_key, _g_map_step_value)") == steps, body
(evidence / "original-roots.json").write_text(json.dumps(sorted(roots)) + "\n")
PY
    if [[ $suite == original ]]; then check_donor; fi
    rm -r -- "$input"

    for profile in debug release; do
        phase="$suite-rust-$profile"
        args=()
        if [[ $profile == release ]]; then args=(--release); fi
        (cd -- "$rust"; timeout 90s env -i "PATH=$work/tools" "HOME=$work/home" "CARGO_HOME=$work/home/cargo" \
            "TMPDIR=$work/tmp" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 \
            "$work/tools/cargo" test --offline --locked --lib "${args[@]}" -- --test-threads=1) \
            >"$evidence/$profile.stdout" 2>"$evidence/$profile.stderr"
        python3 -IB - "$evidence" "$profile" <<'PY'
import json
import re
import sys
from pathlib import Path

evidence, profile = Path(sys.argv[1]), sys.argv[2]
roots = set(json.loads((evidence / "original-roots.json").read_bytes()))
log = (evidence / (profile + ".stdout")).read_text()
got = re.findall(r"^test (?:[^\n]+::)?g_(\w+) \.\.\. ok$", log, re.M)
assert len(got) == len(roots) and set(got) == roots, log
assert f"test result: ok. {len(roots)} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in log, log
PY
    done
done
phase=complete
echo 'PASS: all four unchanged go-toposort originals and one independent integer-map witness in Go and both Go-free Rust profiles'
