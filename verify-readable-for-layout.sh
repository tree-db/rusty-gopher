#!/usr/bin/env bash
# Verify compatibility and opt-in formatting using two exact compiler binaries.
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 BASELINE CANDIDATE FRESH_OUTPUT" >&2; exit 2; }
base=$(realpath -e "$1")
candidate=$(realpath -e "$2")
mkdir "$3"
out=$(realpath "$3")
root=$(cd "$(dirname "$0")"; pwd)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{go,home,rust-only}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for c in "$base" "$candidate"; do
  [[ $(go version -m "$c" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
done
cp "$root/oracle/readable-for-layout/main.go.in" "$w/go/main.go"
printf 'module example.invalid/readable-for\n\ngo 1.26.3\n' >"$w/go/go.mod"
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/go-bin" .)
timeout 10s "$w/go-bin" >"$out/go.stdout"
[[ $(wc -l <"$out/go.stdout") == 21 ]]
translate() {
  local c=$1 dest=$2
  shift 2
  "$c" translate --source "$w/go" --package . --tests omit --postprocess none --out "$dest" "$@"
}
translate "$base" "$w/default-before"
translate "$candidate" "$out/default"
diff -rq "$w/default-before" "$out/default"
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

folder = Path(sys.argv[1])
receipt = json.loads((folder / "readable/go2rust-rust-layout.json").read_text())
assert receipt["schema"] == "go2rust-rust-layout/v1" and receipt["layout"] == "readable"
source = "main.go"
package = "example.invalid/readable-for"
file, = (r for r in receipt["files"] if r["go"] == source and r["go_package"] == package)
rust_names = {r["rust_name"]: r["go_name"] for r in receipt["symbols"]
              if r["kind"] == "function" and r["go"] == source and r["go_package"] == package}

def functions(mode):
    s = (folder / mode / file["rust"]).read_text()
    marks = list(re.finditer(r"(?m)^(?:pub(?:\(crate\))?\s+)?(?:unsafe\s+)?fn ([A-Za-z_][A-Za-z_0-9]*)\(", s))
    names = rust_names if mode == "readable" else {"g_"+name: name for name in rust_names.values()}
    bodies = {names[m[1]]: s[m.end():marks[i+1].start() if i+1 < len(marks) else len(s)]
              for i, m in enumerate(marks) if m[1] in names}
    assert bodies.keys() == set(rust_names.values()), (mode, bodies.keys())
    return bodies

def labels(body, kind):
    return set(re.findall(r"(?m)^\s*'(go_"+kind+r"_\d+):", body))

before = functions("default")
after = functions("readable")
for name in ("Prime", "NoPost", "ShadowPost", "SwitchBreak"):
    assert labels(before[name], "loop") and labels(before[name], "body"), name
    assert not labels(after[name], "loop") and not labels(after[name], "body"), name
    assert re.search(r"\bwhile\b", after[name]), name
assert before["NoPost"].count("{\n") - after["NoPost"].count("{\n") == 2
assert "'go_switch_" in after["SwitchBreak"]

for name, kind in (("ContinueOnly", "body"), ("BreakOnly", "loop"), ("NestedNamed", "body"), ("NestedNamed", "loop")):
    targets = labels(after[name], kind)
    assert len(targets) == 1 and targets <= labels(before[name], kind), (name, kind, targets)
    assert any("break '"+target+";" in after[name] for target in targets), (name, targets)
    if name == "NestedNamed":
        assert len(labels(before[name], kind)) == 2, (name, kind)

assert not labels(after["ContinueOnly"], "loop")
assert not labels(after["BreakOnly"], "body")
for body in after.values():
    used = set(re.findall(r"\b(?:break|continue)\s+'(go_(?:loop|body)_\d+);", body))
    assert used <= labels(body, "loop") | labels(body, "body"), used
PY
# These legacy language shapes remain outside the initial readable surface.
# The existing verify-loop-labels.sh also exercises real range and closure branches.
guard() {
  local shape=$1 body=$2 refusal=$3 rc=0
  mkdir "$w/$shape"
  cp "$w/go/go.mod" "$w/$shape/go.mod"
  printf 'package main\nfunc main(){ %s }\n' "$body" >"$w/$shape/main.go"
  (cd "$w/$shape"; go build -p 1 -buildvcs=false -o "$w/$shape-bin" .)
  "$candidate" translate --source "$w/$shape" --package . --tests omit --postprocess none --out "$w/$shape-legacy"
  "$candidate" translate --source "$w/$shape" --package . --tests omit --postprocess none --rust-layout readable --out "$w/$shape-read" >"$out/$shape-refusal.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/$shape-read" && ! -L "$w/$shape-read" ]]
  grep -Fq '"code":"rust-layout"' "$out/$shape-refusal.log"
  grep -Fq "$refusal" "$out/$shape-refusal.log"
}
guard range 'sum:=0; for i:=range 3 {sum+=i}; _=sum' 'readable layout currently supports ordinary builtin scalar statements'
guard closure 'f:=func(i int) int{return i+1}; _=f(1)' 'readable layout currently requires builtin scalar bindings'
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/rust-only/$name"; done
for name in cc gcc ar as ld; do ln -s "$(realpath -e "$(command -v "$name")")" "$w/rust-only/$name"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
for mode in debug release; do
  flags=(); [[ $mode == debug ]] || flags+=(--release)
  for layout in default readable; do
    target="$w/target-$layout"
    env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
      "$w/rust-only/cargo" build --quiet --offline --locked --manifest-path "$out/$layout/Cargo.toml" "${flags[@]}"
    timeout 10s env -i PATH="$w/rust-only" "$target/$mode/go2rust-output" >"$out/$layout-$mode.stdout"
    cmp "$out/go.stdout" "$out/$layout-$mode.stdout"
  done
done
echo 'PASS: legacy output byte-identical; readable for labels keep resolved targets only; 21 pinned Go/native Rust rows in both layouts and profiles'
