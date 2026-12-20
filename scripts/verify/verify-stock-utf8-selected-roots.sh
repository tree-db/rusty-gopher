#!/usr/bin/env bash
# Go 1.26.3: exactly 29 independent original roots, excluding two named originals.
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 GO2RUST FRESH_OUTPUT" >&2; exit 2; }
compiler=$(realpath -e "$1")
mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,only-rust,tmp}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS RUSTC_WRAPPER CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
s="$(go env GOROOT)/src"
(cd "$s"; sha256sum -c <<'HASH'
3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54  unicode/utf8/utf8.go
e2ead5deda366af6a63227244f4a5f17a4dc7b25d6fc67a6f296809be19225d6  unicode/utf8/utf8_test.go
853d04a131f6593798000093de676637d6a14d01bb514761556d3442f36cd822  unicode/utf8/example_test.go
HASH
)
omits=(TestDecodeRune TestRuneCountNonASCIIAllocation)
args=(); for name in "${omits[@]}"; do args+=(--omit-unit-root "$name"); done
skip="^($(IFS='|'; echo "${omits[*]}"))$"
GOFLAGS=-gcflags=all=-d=variablemakethreshold=0 go test -p 1 -v -count=1 -skip "$skip" unicode/utf8 >"$out/original-go.log" 2>&1
for d in "$out/native" "$w/repeat"; do
    "$compiler" translate --source "$s" --stock-stdlib --package ./unicode/utf8 --append-profile go1.26.3-linux-amd64-v1-heap --tests unit-examples "${args[@]}" --postprocess none --out "$d"
done
diff -rq "$out/native" "$w/repeat"
python3 -I -B - "$s" "$out" <<'PY'
import hashlib, json, re, sys
from pathlib import Path
root,out=map(Path,sys.argv[1:]); native=out/"native"
files={r["go"]:r for r in json.loads((native/"go2rust-manifest.json").read_bytes())["files"]}
want={"unicode/utf8/utf8.go":"production","unicode/utf8/utf8_test.go":"test","unicode/utf8/example_test.go":"test"}
assert set(files)==set(want)
for path,r in files.items():
    assert r["role"]==want[path]
    assert r["sha256"]==hashlib.sha256((root/path).read_bytes()).hexdigest()
    assert (native/r["rust"]).is_file()
selection=json.loads((native/"go2rust-test-selection.json").read_bytes())
assert selection["mode"]=="unit-examples" and selection["package"]=="unicode/utf8"
roots=selection["roots"]
original={m for path in want if want[path]=="test" for m in re.findall(r"^func ((?:Test|Example)\w+)\(",(root/path).read_text(),re.M)}
omitted=set("TestDecodeRune TestRuneCountNonASCIIAllocation".split())
assert len(original)==31
assert len(original-omitted)==29 and {"TestEncodeRune", "TestDecodeSurrogateRune", "TestFullRune", "TestSequencing"} <= original-omitted
assert {r["name"] for r in roots if r["selected"]}==original-omitted
assert {r["name"] for r in roots if not r["selected"] and r["name"] in original}==omitted
passed=set(re.findall(r"^--- PASS: (\w+)",(out/"original-go.log").read_text(),re.M))
assert len(passed)==29 and {"TestEncodeRune", "TestDecodeSurrogateRune", "TestFullRune", "TestSequencing"} <= passed
assert passed==original-omitted
(out/"roots.txt").write_text("".join(r+"\n" for r in sorted(passed)))
PY
sys=$(rustc --print sysroot)/bin
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/only-rust/$t"; done
for t in gcc cc ld as ar; do ln -s "$(realpath -e "$(command -v "$t")")" "$w/only-rust/$t"; done
! PATH="$w/only-rust" command -v go
for mode in debug release; do
    opts=(); if [[ $mode == release ]]; then opts+=(--release); fi
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$w/target" \
        "$w/only-rust/cargo" test --offline --locked --manifest-path "$out/native/Cargo.toml" --lib "${opts[@]}" >"$out/rust-$mode.log" 2>&1
    grep -F '29 passed; 0 failed; 0 ignored' "$out/rust-$mode.log"
    python3 -I -B - "$out/roots.txt" "$out/rust-$mode.log" <<'PY'
import re,sys
from pathlib import Path
w, r = map(Path, sys.argv[1:])
expected=set(w.read_text().splitlines())
found=set(re.findall(r"^test (?:\w+::)*g_((?:Test|Example)\w+) \.\.\. ok$",r.read_text(),re.M))
assert len(found)==29 and {"TestEncodeRune", "TestDecodeSurrogateRune", "TestFullRune", "TestSequencing"} <= found
assert found==expected,(found-expected,expected-found)
PY
done

# The passing original roots do not necessarily render a failing diagnostic.
# Exercise the formatter's bytes explicitly through genuine Go testing.T Errorf.
mkdir "$w/diagnostic"
cat >"$w/diagnostic/go.mod" <<'GO'
module example.invalid/utf-diagnostics

go 1.26.3
GO
printf 'package diagnostics\n' >"$w/diagnostic/diagnostics.go"
cat >"$w/diagnostic/diagnostics_test.go" <<'GO'
package diagnostics

import "testing"

func TestSignedAndRawDiagnostics(t *testing.T) {
    lo, hi := rune(-2147483648), rune(2147483647)
    minus, zero, wide := rune(-7), rune(0), rune(0x10ffff)
    t.Errorf("DIAG: sharp=%#x/%#x/%#x/%#x/%#x", minus, lo, hi, zero, wide)
    t.Errorf("DIAG: padded=%#04x/%#04x/%#04x/%#04x/%#04x", minus, lo, hi, zero, wide)
    t.Errorf("DIAG: unicode=%U/%U/%U/%U/%U", minus, lo, hi, zero, wide)
    var nilBytes []byte
    t.Errorf("DIAG: raw=%#x/%#x/% x/% x", "\x00\xffA", "", []byte{0, 255, 65}, nilBytes)
}
GO
rc=0
(cd "$w/diagnostic"; go test -p 1 -v -count=1 .) >"$out/diagnostic-go.log" 2>&1 || rc=$?
[[ $rc == 1 ]]
"$compiler" translate --source "$w/diagnostic" --package . --tests unit-examples --postprocess none --out "$out/diagnostic"
for mode in debug release; do
    opts=(); if [[ $mode == release ]]; then opts+=(--release); fi
    rc=0
    env -i PATH="$w/only-rust" HOME="$w/home" TMPDIR="$w/tmp" CARGO_HOME="$w/home/.cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings CARGO_TARGET_DIR="$w/target-diagnostic" \
        "$w/only-rust/cargo" test --offline --locked --manifest-path "$out/diagnostic/Cargo.toml" --lib "${opts[@]}" -- --nocapture >"$out/diagnostic-rust-$mode.log" 2>&1 || rc=$?
    [[ $rc == 101 ]]
    grep -F "g_TestSignedAndRawDiagnostics" "$out/diagnostic-rust-$mode.log"
    python3 -I -B - "$out/diagnostic-go.log" "$out/diagnostic-rust-$mode.log" <<'PY'
import re,sys
from pathlib import Path
def diagnostic(path):
    return re.findall(rb"DIAG:[^\r\n]*",Path(path).read_bytes())
go, rust = map(diagnostic,sys.argv[1:])
assert len(go)==4 and rust==go,(go,rust)
PY
done

echo 'PASS: 29 selected original UTF-8 functional roots, native Go and Go-free Rust debug/release; two allocation/byte-capacity-sensitive roots explicitly outside scope'
