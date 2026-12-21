#!/usr/bin/env bash
# Read-only upstream inputs, offline Go oracle and Go-free Rust replay.
set -euo pipefail
usage() {
    printf 'usage: %s [--snapshot] COMPILER GEO_CHECKOUT WORDWRAP_CHECKOUT FRESH_EVIDENCE\n' "$0" >&2
    printf '       %s [--snapshot] --suite {r1|wordwrap} COMPILER PINNED_CHECKOUT FRESH_EVIDENCE\n' "$0" >&2
    exit 2
}
mode=checkout
if [[ ${1-} == --snapshot ]]; then mode=snapshot; shift; fi
suites=(r1 wordwrap)
if [[ ${1-} == --suite ]]; then
    [[ $# == 5 ]] || usage
    case $2 in
        r1) suites=(r1); geo=$(realpath -e "$4") ;;
        wordwrap) suites=(wordwrap); word=$(realpath -e "$4") ;;
        *) usage ;;
    esac
    cli=$(realpath -e "$3")
    destination=$5
else
    [[ $# == 4 ]] || usage
    cli=$(realpath -e "$1")
    geo=$(realpath -e "$2")
    word=$(realpath -e "$3")
    destination=$4
fi
mkdir -- "$destination"
out=$(realpath -e "$destination")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -- "$w"/{tools,home,tmp,r1,wordwrap}
export GOENV=off GOPROXY=off GOSUMDB=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOOS=linux GOARCH=amd64 GOAMD64=v1 GOEXPERIMENT= CGO_ENABLED=0 GOFLAGS=
export GOMAXPROCS=2 GOTMPDIR="$w/tmp" TMPDIR="$w/tmp"
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
rb="$(rustc --print sysroot)/bin"
[[ $("$rb/rustc" --version | awk '{print $2}') == 1.93.1 ]]
for x in rustc rustdoc cargo; do ln -s "$rb/$x" "$w/tools/$x"; done
for x in cc gcc ld as ar; do ln -s "$(realpath -e "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 2; fi
sha256sum "$cli" >"$out/compiler.sha256"
go version -m "$cli" >"$out/compiler-build-info"
printf 'source admission: %s\n' "$mode" >"$out/source-pins.txt"
: >"$out/source-blob-verification.txt"
verify_blob() {
    local expected=$1 path=$2
    [[ $(git hash-object "$path") == "$expected" ]]
    printf '%s  %s\n' "$expected" "${path#"$w/"}"
}
for name in "${suites[@]}"; do
    case $name in
        r1)
            if [[ $mode == checkout ]]; then
                [[ $(git --no-replace-objects -C "$geo" rev-parse HEAD) == 70ef4d6e12e6a77c408690240f6883eba715ea42 ]]
                [[ $(git --no-replace-objects -C "$geo" rev-parse HEAD:r1) == 5ae6cedd1a97bee5bbe83442a5d86481ed4a0a1d ]]
            fi
            [[ $(find "$geo/r1" -maxdepth 1 -name '*.go' | wc -l) == 3 ]]
            mkdir -- "$w/r1/r1"
            cp -- "$geo"/{go.mod,go.sum} "$w/r1"
            cp -- "$geo/r1"/{doc.go,interval.go,interval_test.go} "$w/r1/r1"
            printf 'Geo: 70ef4d6e12e6a77c408690240f6883eba715ea42/r1\n' >>"$out/source-pins.txt"
            {
                verify_blob 11d4df8499e78a0611f204d368b66ee2e7002260 "$w/r1/go.mod"
                verify_blob 138514096d4cdd6f4e51632dca8b5b36dc0117a0 "$w/r1/go.sum"
                verify_blob c6b65c0e03e9ceff178f2d55e1ab11b4fffa81d8 "$w/r1/r1/doc.go"
                verify_blob 6dde1036da59509f2cbdf047f2bcd6fa2340ef19 "$w/r1/r1/interval.go"
                verify_blob 224a4044868058cb4605d289e934d25bffe5f317 "$w/r1/r1/interval_test.go"
            } >>"$out/source-blob-verification.txt"
            ;;
        wordwrap)
            if [[ $mode == checkout ]]; then
                [[ $(git --no-replace-objects -C "$word" rev-parse HEAD) == ecf0936a077a4bd73a1cc2ac5c370f2b55618d62 ]]
                [[ $(git --no-replace-objects -C "$word" rev-parse 'HEAD^{tree}') == ff2d2960695db21be25eebdbbd87437f78263486 ]]
            fi
            [[ $(find "$word" -maxdepth 1 -name '*.go' | wc -l) == 2 ]]
            cp -- "$word"/{go.mod,wordwrap.go,wordwrap_test.go} "$w/wordwrap"
            printf 'Wordwrap: ecf0936a077a4bd73a1cc2ac5c370f2b55618d62\n' >>"$out/source-pins.txt"
            {
                verify_blob 431d615d47abee20e8321982b84e77078fa67922 "$w/wordwrap/go.mod"
                verify_blob f7bedda3882896007b74a661c5d69b2b220f5fbe "$w/wordwrap/wordwrap.go"
                verify_blob 98010eb6a3471d6d9f39311a1fd152ff64efe4ff "$w/wordwrap/wordwrap_test.go"
            } >>"$out/source-blob-verification.txt"
            ;;
    esac
done

for name in "${suites[@]}"; do
    pkg=.
    if [[ $name == r1 ]]; then pkg=./r1; fi
    input="$w/$name"
    report="$out/$name"
    rust="$w/$name-rust"
    mkdir -- "$report"
    (cd "$input"; timeout 40s go test -mod=readonly -p=1 -count=1 -json "$pkg") \
        >"$report/go.jsonl" 2>"$report/go.stderr"
    "$cli" translate --source "$input" --package "$pkg" --tests unit-examples --postprocess none --out "$rust" \
        >"$report/translate.stdout" 2>"$report/translate.stderr"
    python3 -IB - "$name" "$input" "$rust" "$report" <<'PY'
import hashlib, json, sys
from pathlib import Path

name = sys.argv[1]
source, rust, report = map(Path, sys.argv[2:])
expected = ({
    "TestIsEmpty", "TestCenter", "TestLength", "TestIntervalContains", "TestIntervalOperations",
    "TestIntersection", "TestUnion", "TestAddPoint", "TestClampPoint", "TestExpanded",
    "TestIntervalString", "TestApproxEqual",
} if name == "r1" else {"TestWrapString"})
go = [json.loads(line) for line in (report / "go.jsonl").read_text().splitlines()]
assert {line["Test"] for line in go if line["Action"] == "pass" and "Test" in line} == expected
assert not [row for row in go if row["Action"] in {"skip", "fail"}]
manifest = json.loads((rust / "go2rust-manifest.json").read_bytes())
paths = {str(p.relative_to(source)) for p in source.rglob("*.go")}
assert {row["go"] for row in manifest["files"]} == paths
assert len(manifest["files"]) == len(paths)
for row in manifest["files"]:
    p = row["go"]
    assert row["role"] == ("test" if p.endswith("_test.go") else "production"), row
    assert row["sha256"] == hashlib.sha256((source / p).read_bytes()).hexdigest(), row
    assert row["rust"] == "src/ported/" + p.removesuffix(".go") + ".rs", row
    assert (rust / row["rust"]).is_file(), row
assert not list(rust.rglob("*.go"))
selection = json.loads((rust / "go2rust-test-selection.json").read_bytes())
assert len(selection["roots"]) == len(expected)
assert {r["name"] for r in selection["roots"] if r["selected"] and r["kind"] == "unit"} == expected
(report / "expected-roots").write_text("\n".join(sorted(expected)) + "\n")
PY
    cp -- "$rust"/{go2rust-manifest.json,go2rust-test-selection.json} "$report/"
    rm -r -- "$input"
    for profile in debug release; do
        opt=()
        if [[ $profile == release ]]; then opt=(--release); fi
        (cd "$rust"; timeout 90s env -i "PATH=$w/tools" "HOME=$w/home" "CARGO_HOME=$w/home/cargo" \
            "TMPDIR=$w/tmp" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
            cargo test --offline --locked --lib "${opt[@]}" -- --test-threads=1) \
            >"$report/$profile.stdout" 2>"$report/$profile.stderr"
        python3 -IB - "$report" "$profile" <<'PY'
import re, sys
from pathlib import Path
out = Path(sys.argv[1])
text = (out / (sys.argv[2]+".stdout")).read_text()
want = (out / "expected-roots").read_text().splitlines()
names = re.findall(r"^test (?:[^\n]+::)?g_(\w+) \.\.\. ok$", text, re.M)
assert sorted(names) == want, (names, want)
assert f"{len(want)} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in text, text
PY
    done
    echo "PASS: $name unchanged package, $(wc -l <"$report/expected-roots") original Go and Rust debug/release roots"
done
