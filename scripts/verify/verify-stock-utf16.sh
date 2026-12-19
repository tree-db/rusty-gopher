#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
gr=$(go env GOROOT)
o="$d/oracle/stock-utf16"
heap=go1.26.3-linux-amd64-v1-heap
goflag=-gcflags=all=-d=variablemakethreshold=0
translate() {
 "$compiler" translate --source "$gr/src" --package ./unicode/utf16 --stock-stdlib --append-profile "$heap" --postprocess none "$@"
}
(cd "$gr/src"; go test -p 1 -buildvcs=false -count=1 -v unicode/utf16) >"$w/official-go.log"
test "$(grep -c '^--- PASS:' "$w/official-go.log")" = 9
for mode in include unit-examples; do
 if translate --tests "$mode" --out "$w/tests-$mode" >"$w/tests-$mode.log" 2>&1; then
  echo "Original test support changed: update the verifier to replay it" >&2; exit 1
 else test "$?" = 2; fi
 test ! -e "$w/tests-$mode"
done
grep -Fq 'external benchmark requires explicit --bench-replay: BenchmarkDecodeValidASCII' "$w/tests-include.log"
grep -Fq 'unsupported import internal/testenv' "$w/tests-unit-examples.log"
for out in rust repeat; do
 translate --tests omit --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
if [[ -d "$d/generated/go-stock-utf16" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-utf16" "$w/rust"
fi
python3 -E - "$gr/src" "$w/rust" <<'PY'
import hashlib, json, re, sys
from pathlib import Path
g, r = map(Path, sys.argv[1:])
rel = "unicode/utf16/utf16.go"
source = g/rel
pinned = "6b8b3037015f41351d4a323513b57b8ac90caa69f69be31eaf02ca2a4632d0cd"
assert hashlib.sha256(source.read_bytes()).hexdigest() == pinned
dest = "src/ported/unicode/utf16/utf16.rs"
m = json.loads((r/"go2rust-manifest.json").read_text())
assert m["files"] == [{"go": rel, "rust":dest, "package":"unicode/utf16", "role":"production", "sha256":pinned}]
assert set(m["not_selected"]) == {"unicode/utf16/export_test.go", "unicode/utf16/utf16_test.go"}
names = {"IsSurrogate", "DecodeRune", "EncodeRune", "RuneLen", "Encode", "Decode", "AppendRune"}
assert set(re.findall(r"^func ([A-Z]\w*)\(", source.read_text(), re.M)) == names
assert set(re.findall(r"^pub fn g_([A-Z]\w*)\(", (r/dest).read_text(), re.M)) == names
assert not list(r.rglob("*.go"))
assert json.loads((r/"go2rust-append-profile.json").read_text())["oracle_go_flag"] == "-gcflags=all=-d=variablemakethreshold=0"
PY
cp "$o/probe.go.in" "$w/probe.go"
(cd "$gr/src"; go build -p 1 -buildvcs=false "$goflag" -o "$w/go-probe" "$w/probe.go")
rows=$(python3 -E "$o/cases.py" "$w/tape" "$w/counts.json")
test "$rows" = 86105
"$w/go-probe" <"$w/tape" >"$w/go.out"
printf '%s  %s\n' '19c679673d9d6ab493fa0910e560174efc45d598ded698a8c90113cebc064715' "$w/go.out" | sha256sum -c
test "$(wc -l <"$w/go.out" | tr -d ' ')" = "$rows"

if [[ -n ${STOCK_UTF16_ARCHIVE:-} ]]; then
 mkdir -p "$STOCK_UTF16_ARCHIVE/generated-rust"
 cp -a "$w/rust/." "$STOCK_UTF16_ARCHIVE/generated-rust/"
fi
mkdir -p "$w/rust/src/bin" "$w/tools" "$w/home/tmp"
python3 -E - "$o/probe.rs.in" "$w/rust/src/bin/probe.rs" <<'PY'
import hashlib, sys
from pathlib import Path
src, dst = map(Path, sys.argv[1:])
dst.write_text(src.read_text().replace("__UTF16__", "p_"+hashlib.sha256(b"unicode/utf16").hexdigest()[:16]))
PY
sys=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go; then exit 1; fi
rm -- "$w/probe.go"
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 native run --offline --locked --quiet --bin probe "${flags[@]}" <"$w/tape" >"$w/rust-$mode.out"
 cmp "$w/go.out" "$w/rust-$mode.out"
done

# A wrong replacement return passes on valid surrogate pairs; require the malformed path to fail parity.
printf 'P 0 0\n' | "$w/go-probe" >"$w/mutant-go.out"
file="$w/rust/src/ported/unicode/utf16/utf16.rs"
python3 -E - "$file" <<'PY'
import sys
from pathlib import Path
p = Path(sys.argv[1])
s = p.read_text()
assert s.count("return (65533i32);") == 1
p.write_text(s.replace("return (65533i32);", "return (65534i32);", 1))
PY
printf 'P 0 0\n' | native run --offline --locked --quiet --bin probe >"$w/mutant-rust.out"
grep -Fxq 'P 65533' "$w/mutant-go.out"
grep -Fxq 'P 65534' "$w/mutant-rust.out"
if [[ -n ${STOCK_UTF16_ARCHIVE:-} ]]; then
 mkdir -p "$STOCK_UTF16_ARCHIVE/receipts"
 cp "$w"/{official-go.log,tests-include.log,tests-unit-examples.log,counts.json,go.out,rust-debug.out,rust-release.out,mutant-go.out,mutant-rust.out} "$STOCK_UTF16_ARCHIVE/receipts/"
fi
printf 'PASS: all 7 untouched UTF-16 production functions, %s records per Go-free Rust profile, 9 original tests in Go only\n' "$rows"
