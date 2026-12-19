#!/usr/bin/env bash
# Replay the actual unchanged original ordering root; not a replacement fixture.
set -euo pipefail
[[ $# == 4 && ( "$1" == frontier || "$1" == native ) ]] ||
  { printf 'usage: %s {frontier|native} BASELINE CANDIDATE FRESH_OUTPUT\n' "$0" >&2; exit 2; }
phase="$1"; old="$(realpath -e -- "$2")"; new="$(realpath -e -- "$3")"
mkdir -- "$4"; out="$(realpath -e -- "$4")"
repo="$(cd -- "$(dirname -- "$0")/../.." && pwd -P)"
src="$repo/upstream/treedb-mvcc"
w="$(mktemp -d)"; trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go/internal/mvcckey,tools,home}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off GOSUMDB=off GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
# This narrow, existing upstream view does not include the package's goleak
# TestMain, golden fixture, benchmarks or fuzz tests. It includes ALL unit
# functions in unchanged codec_test.go (including the ordering root).
files=(go.mod go.sum internal/mvcckey/codec.go internal/mvcckey/read_batch.go internal/mvcckey/codec_test.go)
for f in "${files[@]}"; do
  awk -v file="$f" '$2 == file { print; n++ } END { if (n != 1) exit 1 }' "$repo/oracle/mvcc-units/SHA256SUMS"
  cp -- "$src/$f" "$w/go/$f"
done > "$w/pinned"
[[ "$(wc -l < "$w/pinned")" == 5 ]]
(cd "$w/go"; sha256sum -c "$w/pinned") >"$out/pin.log"
cp -- "$w/pinned" "$out/INPUTS.sha256"
order=TestEncodedOrderingMatchesLogicalKeyAscendingTimestampDescending
(cd "$w/go"; go test -p 1 -buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0 -run '^Test' -v ./internal/mvcckey) >"$out/go-original.log" 2>&1
[[ "$(sed -n 's/^--- PASS: \(Test[^ ]*\) .*$/\1/p' "$out/go-original.log" | wc -l)" == 9 ]]
grep -F -- "--- PASS: $order " "$out/go-original.log" >/dev/null
flags=(--source "$w/go" --package ./internal/mvcckey --tests unit-examples --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none)
expect_refusal() {
  local bin="$1" path="$2" which="$3" rc=0
  "$bin" translate "${flags[@]}" --out "$w/$path" >"$out/$path.log" 2>&1 || rc=$?
  [[ "$rc" == 2 && ! -e "$w/$path" && ! -L "$w/$path" ]]
  python3 -I -B - "$out/$path.log" "$which" <<'PY'
from pathlib import Path
import json
import sys
p, which = sys.argv[1:]
d=json.loads(Path(p).read_text())
checks = {
 "rand": (70, "native legacy Rand local cannot escape, rebind, or use unsupported methods"),
 "record": (62, "local test types require a method-free flat scalar struct"),
}
line,detail=checks[which]
if (d["code"], d["path"], d["line"], d["detail"]) != (
    "unsupported", "internal/mvcckey/codec_test.go", line, detail
):
    raise SystemExit(f"unexpected first reported blocker: {d}")
PY
}
expect_refusal "$old" baseline-refusal rand
if [[ "$phase" == frontier ]]; then
  expect_refusal "$new" next-refusal record
  printf '%s\n' 'Unchanged original passes Go; compiler advanced from seeded RNG to lexical byte-slice record, not a native test pass.'
  exit 0
fi
"$new" translate "${flags[@]}" --out "$out/native"
"$new" translate "${flags[@]}" --out "$w/repeat"
diff -rq "$out/native" "$w/repeat"
python3 -I -B - "$out/native" "$w/go" "$order" <<'PY'
from hashlib import sha256
from pathlib import Path
import json
import sys
if not __debug__:
    raise SystemExit("assertions required")
out, src = map(Path,sys.argv[1:3])
roots = json.loads((out/"go2rust-test-selection.json").read_text())
rows = roots["roots"]
assert roots["mode"] == "unit-examples" and roots["package"] == "treedb.dev/internal/mvcckey"
assert len(rows) == 9 and all(row["kind"] == "unit" and row["selected"] for row in rows)
assert sys.argv[3] in {row["name"] for row in rows}
files=json.loads((out/"go2rust-manifest.json").read_text())["files"]
assert len(files) == 3 and {f["go"] for f in files} == {"internal/mvcckey/"+f for f in ("codec.go","read_batch.go","codec_test.go")}
for row in files:
    assert sha256((src/row["go"]).read_bytes()).hexdigest() == row["sha256"]
    assert (out/row["rust"]).is_file()
assert not list(out.rglob("*.go"))
PY
rm -rf -- "$w/go"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for variant in debug release; do
  mode=()
  if [[ "$variant" == release ]]; then mode+=(--release); fi
  env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" TMPDIR="$w" \
    CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$w/target" RUSTFLAGS=-Awarnings \
    "$w/tools/cargo" test --lib --offline --locked --manifest-path "$out/native/Cargo.toml" "${mode[@]}" >"$out/rust-$variant.log" 2>&1
  grep -F '9 passed; 0 failed; 0 ignored' "$out/rust-$variant.log" >/dev/null
  grep -Eq "^test .*::g_$order \.\.\. ok$" "$out/rust-$variant.log"
done
# Mutate just the ordered physical slice's swap in the actual emitted
# original test. Both callbacks are still invoked. The independent logical
# sort must then disagree with the incorrectly untouched physical ordering.
cp -a -- "$out/native" "$w/mutant"
python3 -I -B - "$w/mutant/src/ported/internal/mvcckey/codec_test.rs" "$order" <<'PYTHON'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
fn="fn g_"+sys.argv[2]+"("
if s.count(fn) != 1:
    raise SystemExit("missing unique original test body")
lo=s.index(fn)
hi=s.find("#[test]",lo)
if hi<0:
    hi=len(s)
body=s[lo:hi]
swap="_g_indexed_sorted.sort_swap(i as usize, j as usize)"
if body.count(swap) != 2:
    raise SystemExit("missing the original test's two typed live sort dispatches")
split=body.rindex(swap)
body=body[:split]+body[split:].replace(swap,"()",1)
p.write_text(s[:lo]+body+s[hi:])
PYTHON
root=$(sed -n "s/^test \(.*::g_$order\) \.\.\. ok$/\1/p" "$out/rust-debug.log")
[[ $(printf '%s\n' "$root" | grep -c .) == 1 ]]
rc=0
env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" TMPDIR="$w" \
  CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$w/target-mutant" RUSTFLAGS=-Awarnings \
  "$w/tools/cargo" test --lib --offline --locked --manifest-path "$w/mutant/Cargo.toml" -- "$root" --exact >"$out/rust-order-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
# Fatalf writes raw stderr, which may appear between libtest's name and
# FAILED. Still require the single exact root, its own diagnostic and
# the exact one-failed/eight-filtered summary, not any failing process.
python3 -I -B - "$out/rust-order-mutant.log" "$root" <<'PYTHON'
import re
import sys
from pathlib import Path
log=Path(sys.argv[1]).read_text()
root=sys.argv[2]
lines=log.splitlines()
prefix=f"test {root} ... "
headers=[(i,line) for i,line in enumerate(lines) if line.startswith("test ") and " ... " in line]
if len(headers)!=1 or not headers[0][1].startswith(prefix):
    raise SystemExit("mutant ran an unexpected root")
i,header=headers[0]
detail=r"order mismatch at [0-9]+: logical=\([0-9a-f]*,[0-9]+\) physical=\([0-9a-f]*,[0-9]+\)"
if header != prefix+"FAILED":
    if not re.fullmatch(re.escape(prefix)+detail, header) or lines[i+1:i+2]!=["FAILED"]:
        raise SystemExit("unexpected mutant result marker")
if len(re.findall(r"(?m)(?:^| \.\.\. )"+detail+r"$",log))!=1:
    raise SystemExit("the exact ordering mismatch was not observed")
if lines.count("    "+root)!=1:
    raise SystemExit("mutant failure summary did not name the exact original test")
if len(re.findall(r"(?m)^test result: FAILED\. 0 passed; 1 failed; 0 ignored; 0 measured; 8 filtered out;",log))!=1:
    raise SystemExit("unexpected mutant test counts")
PYTHON
printf '%s\n' 'All nine unchanged codec_test.go roots, including real TreeDB encoding/order workload, passed on native Go and Go-free Rust debug/release; the original ordering root killed a no-swap mutant.'
