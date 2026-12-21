#!/usr/bin/env bash
# Exact original Kubernetes apimachinery duration package and separate unit witness.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 COMPILER PINNED_APIMACHINERY_CHECKOUT NEW_EVIDENCE" >&2; exit 2; }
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

phase=upstream-source
commit=7164e39885ced1e843757da6423a337f6eae75f7
tree=97c38618c899c1a5657e567e7bf1067052e59ee8
[[ $(git --no-replace-objects -C "$checkout" rev-parse HEAD) == "$commit" ]]
[[ $(git --no-replace-objects -C "$checkout" rev-parse 'HEAD^{tree}') == "$tree" ]]
[[ $(git --no-replace-objects -C "$checkout" rev-parse 'HEAD:pkg/util/duration') == 83ba681d2869c73c7ae9f0440685f5feca74019e ]]
git --no-replace-objects -C "$checkout" archive "$commit" LICENSE go.mod go.sum pkg/util/duration |
    tar -xf - -C "$original"
printf '%s %s\n' "$commit" "$tree" >"$report/source-tree.txt"
cat >"$report/source-blobs.txt" <<'PINS'
d645695673349e3947e8e5ae42332d0ac3164cd7  LICENSE
dd899aefef4ce8629786c9af1607f6ee1cc9e639  go.mod
24fdaa76cff9dda29829f5e05abf30976d43a57d  go.sum
a20136a4e5d51c6f731e94c5030b448b5d27ffa0  pkg/util/duration/duration.go
ae56b08567c4a3e7a868294ea6af7d29666d5245  pkg/util/duration/duration_test.go
PINS
check_upstream() {
    while read -r digest file; do
        [[ $(git hash-object --no-filters "$original/$file") == "$digest" ]] || return 2
    done <"$report/source-blobs.txt"
}
check_upstream
cp -- "$original/LICENSE" "$report/LICENSE.upstream"

phase=ordinary-witness
cat >"$witness/go.mod" <<'MODULE'
module example.org/duration-witness

go 1.26.3
MODULE
cat >"$witness/units.go" <<'GO'
package unitwitness

import "time"

func Units(nanos int64) (float64, float64, float64) {
    d := time.Duration(nanos)
    return d.Seconds(), d.Minutes(), d.Hours()
}
GO
cat >"$witness/units_test.go" <<'GO'
package unitwitness

import "testing"

func TestNativeDurationUnits(t *testing.T) {
    rows := []struct {
        nanos int64
        sec, min, hr float64
    }{
        {0, 0.0, 0.0, 0.0},
        {1, 0x1.12e0be826d695p-30, 0x1.2533fe68fd3d2p-36, 0x1.38bffe4ddaebep-42},
        {-1, -0x1.12e0be826d695p-30, -0x1.2533fe68fd3d2p-36, -0x1.38bffe4ddaebep-42},
        {9007199254741001, 0x1.12e0be826d69ap+23, 0x1.2533fe68fd3d7p+17, 0x1.38bffe4ddaec3p+11},
        {-9007199254741001, -0x1.12e0be826d69ap+23, -0x1.2533fe68fd3d7p+17, -0x1.38bffe4ddaec3p+11},
        {10799999999999, 0x1.517fffffffddap+13, 0x1.67ffffffffdb6p+7, 0x1.7fffffffffd8ep+1},
        {-10799999999999, -0x1.517fffffffddap+13, -0x1.67ffffffffdb6p+7, -0x1.7fffffffffd8ep+1},
        {9223372036854775807, 0x1.12e0be826d695p+33, 0x1.2533fe68fd3d2p+27, 0x1.38bffe4ddaebep+21},
        {-9223372036854775808, -0x1.12e0be826d695p+33, -0x1.2533fe68fd3d2p+27, -0x1.38bffe4ddaebep+21},
    }
    for _, row := range rows {
        sec, min, hr := Units(row.nanos)
        if sec != row.sec || min != row.min || hr != row.hr {
            t.Errorf("unexpected native Duration unit rounding for %d ns", row.nanos)
        }
    }

    // Show that these ordinary values really discriminate against a
    // cast-the-whole-duration-first implementation of all three units.
    large := int64(9007199254741001)
    if float64(large)/1e9 == 0x1.12e0be826d69ap+23 ||
        float64(large)/60e9 == 0x1.2533fe68fd3d7p+17 {
        t.Fatal("the seconds/minutes witness must distinguish cast-first")
    }
    justBeforeThreeHours := int64(10799999999999)
    if float64(justBeforeThreeHours)/3600e9 == 0x1.7fffffffffd8ep+1 {
        t.Fatal("the hours witness must distinguish cast-first")
    }
}
GO
mkdir -- "$report/ordinary-witness-source"
cp -- "$witness"/{go.mod,units.go,units_test.go} "$report/ordinary-witness-source/"

for suite in original witness; do
    phase="$suite-go"
    input="$work/$suite"
    replay="$report/$suite"
    rust="$work/rust-$suite"
    package=.
    if [[ $suite == original ]]; then package=./pkg/util/duration; fi
    mkdir -- "$replay"
    (cd "$input"; timeout 60s go test -p=1 -count=1 -json "$package") \
        >"$replay/go.jsonl" 2>"$replay/go.stderr"
    if [[ $suite == original ]]; then check_upstream; fi
    python3 -IB - "$replay" "$suite" <<'PY'
import collections
import json
import sys
from pathlib import Path

out, suite = Path(sys.argv[1]), sys.argv[2]
if suite == "original":
    children = {"TestHumanDuration": 10, "TestHumanDurationBoundaries": 37, "TestShortHumanDurationBoundaries": 19}
    roots, package = set(children), "k8s.io/apimachinery/pkg/util/duration"
else:
    children, roots, package = {}, {"TestNativeDurationUnits"}, "example.org/duration-witness"
events = [json.loads(line) for line in (out / "go.jsonl").read_text().splitlines()]
assert not any(e["Action"] in {"fail", "skip"} for e in events), events
passed = [e["Test"] for e in events if e["Action"] == "pass" and "Test" in e]
assert len(passed) == len(set(passed)), passed
assert {x for x in passed if "/" not in x} == roots, passed
actual = collections.Counter(x.partition("/")[0] for x in passed if "/" in x)
assert actual == children, actual
assert [e["Package"] for e in events if e["Action"] == "pass" and "Test" not in e] == [package], events
(out / "go-original-roots-and-children.json").write_text(json.dumps({
    "roots": sorted(roots), "actual_passed_children": dict(sorted(actual.items())),
}, indent=2) + "\n")
PY

    phase="$suite-translate"
    # Translation certifies the stock blank-GOFLAGS binary64 profile.
    # The Go reference above still runs with GOFLAGS=-mod=readonly.
    if GOFLAGS= timeout 60s "$compiler" translate --source "$input" --package "$package" --tests unit-examples \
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
    source, test, pack = (
        "pkg/util/duration/duration.go", "pkg/util/duration/duration_test.go", "k8s.io/apimachinery/pkg/util/duration",
    )
    roots = {"TestHumanDuration", "TestHumanDurationBoundaries", "TestShortHumanDurationBoundaries"}
    method_sites = 5
else:
    source, test, pack = "units.go", "units_test.go", "example.org/duration-witness"
    roots = {"TestNativeDurationUnits"}
    method_sites = 3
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
assert {r["name"] for r in selection["roots"]} == roots, selection
assert all(r["go"] == test and r["selected"] and r["kind"] == "unit" for r in selection["roots"]), selection
assert not list(rust.rglob("*.go"))
prod = (rust / ("src/ported/" + source.removesuffix(".go") + ".rs")).read_text()
test_body = (rust / ("src/ported/" + test.removesuffix(".go") + ".rs")).read_text()
assert prod.count("let _g_duration_ns: i64") == method_sites, prod
if suite == "original":
    assert test_body.count("crate::go_subtest::run(") == 3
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
want = ({"TestHumanDuration", "TestHumanDurationBoundaries", "TestShortHumanDurationBoundaries"}
        if suite == "original" else {"TestNativeDurationUnits"})
text = (out / (profile + ".stdout")).read_text()
names = re.findall(r"^test (?:[^\n]+::)?g_(\w+) \.\.\. ok$", text, re.M)
assert len(names) == len(want) and set(names) == want, text
assert f"{len(want)} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in text, text
PY
    done
done
phase=complete
echo 'PASS: unchanged apimachinery duration roots and independent native signed unit witness in Go and Go-free Rust debug/release'
