#!/usr/bin/env bash
# Pin the complete genuine Go by Example For command and a branch/order witness.
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 BASELINE CANDIDATE PINNED_FOR_GO FRESH_OUTPUT" >&2; exit 2; }
base=$(realpath -e "$1"); candidate=$(realpath -e "$2"); original=$(realpath -e "$3")
mkdir "$4"; out=$(realpath "$4")
root=$(cd "$(dirname "$0")/../.."; pwd)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{home,rust-only,side-effects,upstream}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
for compiler in "$base" "$candidate"; do
  [[ $(go version -m "$compiler" | sed -n '1s/.*[[:space:]]//p') == go1.26.3 ]]
done
# github.com/mmcgrana/gobyexample @ 0383d41ee84bd75e07cd5603944af1613477f421.
printf '%s  %s\n' 33b19fa2ec287be6b6e31837a4bd1db0bf2dbfe6cbd6b9f95479f5cfe001443a "$original" | sha256sum -c
cp "$original" "$w/upstream/for.go"
cp "$root/oracle/readable-integer-layout/main.go.in" "$w/side-effects/main.go"
sys=$(rustc --print sysroot)/bin
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/rust-only/$name"; done
for name in cc gcc ar as ld; do ln -s "$(realpath -e "$(command -v "$name")")" "$w/rust-only/$name"; done
if PATH="$w/rust-only" command -v go >/dev/null; then exit 1; fi
for check in upstream side-effects; do
  src="$w/$check"; dir="$out/$check"
  mkdir "$dir"
  printf 'module example.invalid/range-layout/%s\n\ngo 1.26.3\n' "$check" >"$src/go.mod"
  (cd "$src"; go build -p 1 -buildvcs=false -o "$w/$check-go" .)
  timeout 10s "$w/$check-go" >"$dir/go.stdout"
  translate() {
    local compiler=$1 dest=$2
    shift 2
    "$compiler" translate --source "$src" --package . --tests omit --postprocess none --out "$dest" "$@"
  }
  translate "$base" "$w/$check-old-default"
  translate "$candidate" "$dir/default"
  diff -rq "$w/$check-old-default" "$dir/default"
  translate "$base" "$dir/readable-before" --rust-layout readable
  translate "$candidate" "$dir/readable" --rust-layout readable
  translate "$candidate" "$w/$check-repeat" --rust-layout readable
  diff -rq "$dir/readable" "$w/$check-repeat"
  python3 -I -B - "$dir" "$check" <<'PY'
from pathlib import Path
import json
import re
import sys

if not __debug__:
    raise SystemExit("Python assertions are required")

d, check = Path(sys.argv[1]), sys.argv[2]
a, b = d/"readable-before", d/"readable"
receipt = json.loads((b/"go2rust-rust-layout.json").read_text())
assert receipt["schema"] == "go2rust-rust-layout/v1" and receipt["layout"] == "readable"
file, = receipt["files"]
rs = Path(file["rust"])
def files(path):
    return {f.relative_to(path):f.read_bytes() for f in path.rglob("*") if f.is_file()}
old, new = files(a), files(b)
assert old.keys() == new.keys()
assert {p for p in old if old[p] != new[p]} == {rs}
before, after = old[rs].decode(), new[rs].decode()
def labels(s):
    return set(re.findall(r"(?m)^\s*'(go_loop_\d+):", s))
if check == "upstream":
    assert before.count("let _grange:") == 2 and before.count("for _gri in") == 2
    assert "_grange" not in after and "_gri" not in after
    assert len(re.findall(r"\bfor mut \w+ in 0i64\.\.", after)) == 2
    assert len(labels(before)) == 3 and len(labels(after)) == 2 and labels(after) < labels(before)
else:
    ids = {r["rust_name"]:r["go_name"] for r in receipt["symbols"] if r["kind"] == "function"}
    def funcs(s):
        marks = list(re.finditer(r"(?m)^(?:pub(?:\((?:crate|super|self)\))?\s+)?fn ([A-Za-z_]\w*)\(", s))
        return {ids[m[1]]:s[m.end():marks[i+1].start() if i+1 < len(marks) else len(s)]
                for i,m in enumerate(marks) if m[1] in ids}
    oldf, newf = funcs(before), funcs(after)
    for name in ("shadow", "noBinding", "local", "typed", "nested"):
        assert "_grange" in oldf[name] and "_grange" not in newf[name], name
        assert "_gri" not in newf[name], name
    assert "for _ in 0i64.." in newf["noBinding"] and not labels(newf["noBinding"])
    assert re.search(r"\bfor mut \w+ in 0i64\.\.", newf["shadow"]) and not labels(newf["shadow"])
    assert re.search(r"\bfor mut \w+ in 0u8\.\.", newf["typed"])
    assert oldf["writeBack"] == newf["writeBack"]
    for name in ("local", "nested"):
        keep, = labels(newf[name])
        assert keep in labels(oldf[name])
        assert all(op+" '"+keep+";" in newf[name] for op in ("break", "continue"))
    assert len(labels(oldf["nested"])) == 2
    trace = (d/"go.stdout").read_bytes().splitlines()
    assert sum(row.startswith(b"result ") for row in trace) == 11
    for tag in (b"shadow-bound", b"unused-bound", b"outer-bound"):
        assert [row for row in trace if row.startswith(tag+b" ")] == [tag+b" "+str(n).encode() for n in range(-2,9)]
    assert trace[-1] == b"wide 6"
PY
  for layout in default readable-before readable; do
    target="$w/target-$check-$layout"
    for mode in debug release; do
      flags=(); [[ $mode == debug ]] || flags+=(--release)
      env -i PATH="$w/rust-only" HOME="$w/home" CARGO_HOME="$w/home/.cargo" CARGO_TARGET_DIR="$target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
        "$w/rust-only/cargo" build --quiet --offline --locked --manifest-path "$dir/$layout/Cargo.toml" "${flags[@]}"
      timeout 10s env -i PATH="$w/rust-only" "$target/$mode/go2rust-output" >"$dir/$layout-$mode.stdout"
      cmp "$dir/go.stdout" "$dir/$layout-$mode.stdout"
    done
  done
done
echo 'PASS: legacy identity, deterministic readable range, actual upstream For and signed/typed bound, shadow, post-binding mutation, and branch oracles'
