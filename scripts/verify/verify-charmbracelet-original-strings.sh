#!/usr/bin/env bash
# Replay all original tests in Charmbracelet's independent exp/strings module.
# Usage: bash scripts/verify/verify-charmbracelet-original-strings.sh CLI CHECKOUT EVIDENCE_DIR
set -euo pipefail
[[ $# == 3 ]]
cli=$(realpath -e "$1")
checkout=$(realpath -e "$2")
mkdir -- "$3"
out=$(realpath -e "$3")
top=$(cd "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/source" "$w/path" "$w/home" "$w/blank"

commit=33beb0ebb156ea96a16ed48066198205fb5100a1
tree=6bd3850b603c47873f92c1566f64a30a25243ddf
module=exp/strings
module_tree=bf1f22dd2be19708c9517c48242d7f236ca0ad4d
python3 -IB "$top/scripts/verify/materialize-pinned-checkout.py" "$checkout" \
    "$commit" "$tree" "$module" "$module_tree" "$out/upstream.tar" "$out/upstream-roster.json"
tar -xf "$out/upstream.tar" -C "$w/source"
src="$w/source/$module"
cp "$w/source/LICENSE" "$out/LICENSE-charmbracelet"
verifier_metadata=$(python3 -IB "$top/scripts/verify/materialize-pinned-checkout.py" --metadata "$top")
read -r verifier_commit verifier_tree <<<"$verifier_metadata"
printf 'Upstream commit: %s\nUpstream tree: %s\nModule path: %s\nModule tree: %s\nVerifier checkout: %s\nVerifier tree: %s\n' \
    "$commit" "$tree" "$module" "$module_tree" \
    "$verifier_commit" "$verifier_tree" >"$out/PROVENANCE.txt"
sha256sum "$cli" "$0" >>"$out/PROVENANCE.txt"
go version -m "$cli" >>"$out/PROVENANCE.txt"
printf "Source custody: pinned physical checkout v1 (upstream-roster.json)\nTranslation postprocess: none\n" >>"$out/PROVENANCE.txt"

export GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export CARGO_NET_OFFLINE=true
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
(cd "$src"; go list -json .) >"$out/go-list.json"
(cd "$src"; go test -count=1 -json .) >"$out/native-go.jsonl"
python3 -IB - "$out/native-go.jsonl" <<'PY'
import json, sys
from pathlib import Path
rows = [json.loads(line) for line in Path(sys.argv[1]).read_text().splitlines()]
passes = [r["Test"] for r in rows if r["Action"] == "pass" and "Test" in r]
assert not any(r["Action"] in {"fail", "skip"} for r in rows)
assert sorted(n for n in passes if "/" not in n) == [
    "TestContainsAny", "TestEnglishJoin", "TestSpokenLanguageJoin"
]
assert len(passes) == len(set(passes)) == 13
assert sum(n.startswith("TestContainsAny/") for n in passes) == 10
PY

status=0
"$cli" translate --source "$src" --package . --tests unit-examples --postprocess none --out "$w/rust" \
    >"$out/translate.stdout" 2>"$out/translate.stderr" || status=$?
printf '%s\n' "$status" >"$out/translate.status"
if (( status != 0 )); then
    cat "$out/translate.stderr" >&2
    [[ ! -e "$w/rust" ]]
    exit "$status"
fi

python3 -IB - "$out/go-list.json" "$src" "$w/rust" <<'PY'
import hashlib, json, sys
from pathlib import Path
datafile, source, output = map(Path, sys.argv[1:])
go = json.loads(datafile.read_text())
assert go["ImportPath"] == "github.com/charmbracelet/x/exp/strings"
assert set(go["GoFiles"]) == {"contains.go", "join.go"}
assert set(go["TestGoFiles"]) == {"contains_test.go", "join_test.go"}
assert not go.get("XTestGoFiles")
rows = json.loads((output / "go2rust-manifest.json").read_text())["files"]
by_source = {r["go"]: r for r in rows}
assert len(by_source) == len(rows) == 4
assert len({r["rust"] for r in rows}) == 4
assert set(by_source) == set(go["GoFiles"]) | set(go["TestGoFiles"])
for leaf, row in by_source.items():
    target = (output / row["rust"]).resolve(strict=True)
    assert target.is_file() and target.is_relative_to((output / "src").resolve())
    assert row["sha256"] == hashlib.sha256((source / leaf).read_bytes()).hexdigest()
    assert row["role"] == ("test" if leaf in go["TestGoFiles"] else "production")
PY
cp -R -- "$w/rust" "$out/generated"
rm -r -- "$w/source"

rustbin="$(rustc --print sysroot)/bin"
[[ $("$rustbin/rustc" --version) == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$rustbin/$tool" "$w/path/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/path/$tool"; done
if PATH="$w/path" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
    flags=()
    [[ "$profile" != release ]] || flags=(--release)
    (cd "$w/rust"; timeout 90s env -i "PATH=$w/path" "HOME=$w/home" \
        "CARGO_HOME=$w/home/cargo" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 \
        CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo test --offline --locked --lib --no-run \
        --message-format=json "${flags[@]}") >"$out/$profile.build.jsonl" 2>"$out/$profile.build.stderr"
    exe=$(python3 -IB - "$out/$profile.build.jsonl" <<'PY'
import json, sys
from pathlib import Path
rows = [json.loads(line) for line in Path(sys.argv[1]).read_text().splitlines()]
[exe] = [r["executable"] for r in rows if r.get("reason") == "compiler-artifact"
         and r.get("profile", {}).get("test") and r.get("executable")]
print(exe)
PY
)
    (cd "$w/blank"; timeout 90s env -i PATH=/nonexistent "$exe" --list --format terse) >"$out/$profile.list"
    python3 -IB - "$out/$profile.list" <<'PY'
import sys
from pathlib import Path
lines = Path(sys.argv[1]).read_text().splitlines()
tests = [line.removesuffix(": test").split("::")[-1] for line in lines if line.endswith(": test")]
assert sorted(tests) == ["g_TestContainsAny", "g_TestEnglishJoin", "g_TestSpokenLanguageJoin"]
assert not any(line.endswith(": benchmark") for line in lines)
PY
    (cd "$w/blank"; timeout 90s env -i PATH=/nonexistent "$exe" --test-threads=1) >"$out/$profile.stdout" 2>"$out/$profile.stderr"
    test ! -s "$out/$profile.stderr"
    grep -E '^test result: ok\. 3 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out;' "$out/$profile.stdout"
done
