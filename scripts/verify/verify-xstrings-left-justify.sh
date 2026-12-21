#!/usr/bin/env bash
# Qualify only the unchanged positive xstrings TestLeftJustify.
set -euo pipefail
[[ $# == 3 ]]
cli=$(realpath -e "$1"); checkout=$(realpath -e "$2")
mkdir -- "$3"; out=$(realpath -e "$3")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/source" "$w/tools" "$w/home"
commit=1040c040a86302c5a4de066f5653bccdff2ecd2f
tree=6177f457372079b3cbfbd04962c714530da153de
[[ $(git --no-replace-objects -C "$checkout" rev-parse HEAD) == "$commit" ]]
[[ $(git --no-replace-objects -C "$checkout" rev-parse 'HEAD^{tree}') == "$tree" ]]
git --no-replace-objects -C "$checkout" archive "$commit" | tee "$out/original-source.tar" | tar -x -C "$w/source"
export GOENV=off GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export CARGO_NET_OFFLINE=true
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
printf 'Upstream commit: %s\nUpstream tree: %s\nCompiler checkout: %s\nCompiler tree: %s\n' \
    "$commit" "$tree" "$(git rev-parse HEAD)" "$(git rev-parse 'HEAD^{tree}')" >"$out/PROVENANCE.txt"
sha256sum "$cli" >>"$out/PROVENANCE.txt"
cp -- "$w/source/LICENSE" "$out/LICENSE-xstrings"
cp -- "$w/source/format_test.go" "$w/source/util_test.go" "$out/"
(cd "$w/source"; go list -json .) >"$out/go-list.json"
(cd "$w/source"; go test -count=1 -run '^TestLeftJustify$' -json .) >"$out/native-go.jsonl"
(cd "$w/source"; go test -count=1 -list '^Test' .) >"$out/go-roots.txt"
python3 -IB - "$out/native-go.jsonl" <<'PY'
import json, sys
from pathlib import Path
rows = [json.loads(line) for line in Path(sys.argv[1]).read_text().splitlines()]
assert [r["Test"] for r in rows if r["Action"] == "pass" and "Test" in r] == ["TestLeftJustify"]
assert not [r for r in rows if r["Action"] in {"skip", "fail"}]
PY
mapfile -t roots < <(grep -E '^Test[A-Za-z0-9_]+$' "$out/go-roots.txt")
[[ ${#roots[@]} -eq 28 ]]
[ "$(printf '%s\n' "${roots[@]}" | grep -xc TestLeftJustify)" -eq 1 ]
omits=()
for name in "${roots[@]}"; do
    if [[ "$name" != TestLeftJustify ]]; then omits+=(--omit-unit-root "$name"); fi
done
status=0
"$cli" translate --source "$w/source" --package . --tests unit-examples \
    "${omits[@]}" --out "$w/generated" >"$out/translate.stdout" 2>"$out/translate.stderr" || status=$?
printf '%s\n' "$status" >"$out/translate.status"
if (( status != 0 )); then
    cat "$out/translate.stderr" >&2
    [[ ! -e "$w/generated" ]]
    exit "$status"
fi
python3 -IB - "$w/source" "$w/generated" "$out" <<'PY'
import hashlib, json, re, sys
from pathlib import Path
source, rust, out = map(Path, sys.argv[1:])
active = json.loads((out / "go-list.json").read_text())
assert active["Name"] == "xstrings"
rows = json.loads((rust / "go2rust-manifest.json").read_text())["files"]
manifest = {r["go"]: r for r in rows}
assert len(manifest) == len(rows)
assert set(manifest) == set(active["GoFiles"]) | set(active["TestGoFiles"])
for leaf, row in manifest.items():
    target = (rust / row["rust"]).resolve(strict=True)
    assert target.is_file() and target.is_relative_to(rust / "src")
    assert row["sha256"] == hashlib.sha256((source / leaf).read_bytes()).hexdigest()
    assert row["role"] == ("test" if leaf in active["TestGoFiles"] else "production")
assert len({r["rust"] for r in rows}) == len(rows)
assert json.loads((rust / "go2rust-postprocess.json").read_text())["mode"] == "fix"
def output(path):
    return (rust / manifest[path]["rust"]).read_text()
assert re.search(r"\bg_Len\s*\(", output("format.go"))
assert re.search(r"\bfn\s+g_Len\s*\(", output("count.go"))
assert re.search(r"\bg_runTestCases\s*\(", output("format_test.go"))
assert re.search(r"\bfn\s+g_runTestCases\s*\(", output("util_test.go"))
PY
cp -R -- "$w/generated" "$out/generated"
rm -r -- "$w/source"
rustbin="$(rustc --print sysroot)/bin"
[[ $("$rustbin/rustc" --version) == 'rustc 1.93.1 '* ]]
for exe in cargo rustc rustdoc; do ln -s "$rustbin/$exe" "$w/tools/$exe"; done
for exe in cc gcc as ar ld; do ln -s "$(command -v "$exe")" "$w/tools/$exe"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
    flags=(); [[ "$profile" != release ]] || flags=(--release)
    (cd "$w/generated"; timeout 90s env -i "PATH=$w/tools" "HOME=$w/home" \
        "CARGO_HOME=$w/home/cargo" CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings \
        cargo test --offline --locked --lib --no-run --message-format=json "${flags[@]}") >"$out/$profile.build.jsonl" 2>"$out/$profile.build.stderr"
    exe=$(python3 -IB -c 'import json,sys; [e]=[x["executable"] for x in map(json.loads,sys.stdin) if x.get("reason")=="compiler-artifact" and x.get("profile",{}).get("test") and x.get("executable")]; print(e)' <"$out/$profile.build.jsonl")
    env -i "$exe" --list --format terse >"$out/$profile.list"
    [[ $(grep -c ': test$' "$out/$profile.list") -eq 1 ]]
    name=$(sed -nE 's/^([[:alnum:]_:]+::g_TestLeftJustify): test$/\1/p' "$out/$profile.list")
    [[ -n "$name" ]]
    env -i "$exe" --exact "$name" >"$out/$profile.stdout" 2>"$out/$profile.stderr"
    test ! -s "$out/$profile.stderr"
    grep -F 'test result: ok. 1 passed; 0 failed; 0 ignored;' "$out/$profile.stdout"
done
