#!/usr/bin/env bash
# Compare against main 8161917b (before direct else emission).
# The earlier wrapper-removal experiment used a different baseline and is
# retained with its original verifier in commit 6d3770ab.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
base=$(realpath -e "$1"); candidate=$(realpath -e "$2")
mkdir "$3"; out=$(realpath "$3")
root=$(cd "$(dirname "$0")/../.."; pwd)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{go,home,rust-only}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for compiler in "$base" "$candidate"; do
  [[ $(go version -m "$compiler" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
done
cp "$root/oracle/readable-if-layout/main.go.in" "$w/go/main.go"
printf 'module example.invalid/readable-if\n\ngo 1.26.3\n' >"$w/go/go.mod"
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/go-bin" .)
timeout 10s "$w/go-bin" >"$out/go.stdout"
[[ $(grep -c '^result ' "$out/go.stdout") == 15 ]]
[[ $(grep -c '^left ' "$out/go.stdout") == 15 ]]
[[ $(grep -c '^right ' "$out/go.stdout") == 12 ]]
[[ $(grep -c '^else-init ' "$out/go.stdout") == 6 ]]
[[ $(grep -c '^shadow-init ' "$out/go.stdout") == 15 ]]
translate() {
  local compiler=$1 dest=$2
  shift 2
  "$compiler" translate --source "$w/go" --package . --tests omit --postprocess none --out "$dest" "$@"
}
translate "$base" "$w/default-before"
translate "$candidate" "$out/default"
diff -rq "$w/default-before" "$out/default"
translate "$base" "$out/readable-before" --rust-layout readable
translate "$candidate" "$out/readable" --rust-layout readable
translate "$candidate" "$w/repeat" --rust-layout readable
diff -rq "$out/readable" "$w/repeat"
python3 -I -B - "$out" <<'PY'
from pathlib import Path
import json
import re
import sys

if not __debug__:
    raise SystemExit("Python assertions are required")

out = Path(sys.argv[1])
a, b = out/"readable-before", out/"readable"
receipt = json.loads((b/"go2rust-rust-layout.json").read_bytes())
assert receipt["schema"] == "go2rust-rust-layout/v1" and receipt["layout"] == "readable"
source = "main.go"
pkg = "example.invalid/readable-if"
file, = (r for r in receipt["files"] if r["go"] == source and r["go_package"] == pkg)
paths = lambda d: {p.relative_to(d) for p in d.rglob("*") if p.is_file()}
assert paths(a) == paths(b)
assert {p for p in paths(a) if (a/p).read_bytes() != (b/p).read_bytes()} == {Path(file["rust"])}
ids = {r["rust_name"]: r["go_name"] for r in receipt["symbols"]
       if r["kind"] == "function" and r["go"] == source and r["go_package"] == pkg}
def functions(d):
    raw = (d/file["rust"]).read_text()
    marks = list(re.finditer(r"(?m)^(?:pub(?:\((?:crate|super|self)\))?\s+)?fn ([a-zA-Z_][A-Za-z_0-9]*)\(", raw))
    return {ids[m[1]]: raw[m.end():marks[i+1].start() if i+1 < len(marks) else len(raw)].splitlines()
            for i, m in enumerate(marks) if m[1] in ids}

old, new = functions(a), functions(b)
expected = {"prime": 0, "guard": 1, "scopeCheck": 1, "collision": 0, "loopCheck": 0, "main": 0, "mark": 0}
assert old.keys() == new.keys() == expected.keys()

for name, count in expected.items():
    if not count:
        assert old[name] == new[name], name
        continue
    for brace in ("{", "}"):
        assert old[name].count(brace) - new[name].count(brace) == count, name
    assert [l for l in old[name] if l not in ("{", "}")] == [
        l for l in new[name] if l not in ("{", "}")
    ], name

# The actual initializer scope must still enclose both inner branches.
# In guard it stays inside the outer else, and in scopeCheck it closes
# before control returns to the original parameter.
guard, scope = ("\n".join(new[name]) for name in ("guard", "scopeCheck"))
assert re.search(r'(?m)^else \{\n\{\nlet mut q: i64 = [^\n]*b"else-init"[^\n]*;\nif q > 4 \{$', guard)
assert re.search(r"(?m)^else \{\nout = [^\n]*\bq\b[^\n]*;\n\}\n\}\n\}\nreturn out;$", guard)
init = re.search(r'(?m)^\{\nlet mut (\w+): i64 = [^\n]*b"shadow-init"[^\n]*;\nif \1 > 2 \{$', scope)
assert init
assert f"else {{\nsum = sum.wrapping_add({init[1]});\n}}\n}}\nif sum > 0 {{" in scope
PY
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/rust-only/$name"; done
for name in cc gcc ar as ld; do ln -s "$(realpath -e "$(command -v "$name")")" "$w/rust-only/$name"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
for layout in default readable-before readable; do
  for mode in debug release; do
    flags=(); [[ $mode == debug ]] || flags+=(--release)
    target="$w/target-$layout"
    env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
      "$w/rust-only/cargo" build --quiet --offline --locked --manifest-path "$out/$layout/Cargo.toml" "${flags[@]}"
    timeout 10s env -i PATH="$w/rust-only" "$target/$mode/go2rust-output" >"$out/$layout-$mode.stdout"
    cmp "$out/go.stdout" "$out/$layout-$mode.stdout"
  done
done
echo 'PASS: legacy byte identity; only the two redundant else wrappers removed; initializer scopes preserved; pinned Go/native Rust output matches across all three builds in both profiles'
