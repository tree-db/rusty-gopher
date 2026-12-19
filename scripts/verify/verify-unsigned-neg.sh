#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
gor=$(go env GOROOT)
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
up="$d/upstream/go-unsigned-neg"
oracle="$d/oracle/unsigned-neg"
(
 cd "$gor"
 printf '%s\n' \
   '69b7c4e93cb66a660e1b91f9ef369d79c2e3a9f74668d69ca8285ebb2d52395d  test/fixedbugs/issue9604.go' \
   '694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2  src/math/bits/bits.go' \
   '1341283973609b16798176456337e3a0cbff9bfb32f79673a45197223471d7c6  src/math/bits/bits_errors.go' \
   'c4cb4a05dab6d395d9d51720893a42f0a9d1cdf8a0c2383d87268e49acb73f7f  src/math/bits/bits_tables.go' |
   sha256sum -c
 cd src; go test -p 1 -buildvcs=false -count=1 -v math/bits encoding/base32 encoding/base64
) >"$w/official-go.log"
cmp "$up/issue9604/issue9604.go" "$gor/test/fixedbugs/issue9604.go"
cmp "$up/bits/bits_tables.go" "$gor/src/math/bits/bits_tables.go"
cmp "$up/LICENSE" "$gor/LICENSE"
python3 - "$up/bits/trailing_zeros.go" "$gor/src/math/bits/bits.go" <<'PY'
from pathlib import Path
import sys
part,full=(Path(s).read_bytes() for s in sys.argv[1:])
notice,rest=part.split(b'\n\n',1)
assert notice==full.split(b'\n\n',1)[0]
assert rest.startswith(b'package bits\n\n')
size,section=rest[len(b'package bits\n\n'):].split(b'// --- TrailingZeros ---',1)
assert size==full[full.index(b'const uintSize'):full.index(b'// --- LeadingZeros ---')]
assert b'// --- TrailingZeros ---'+section==full[full.index(b'// --- TrailingZeros ---'):full.index(b'// --- OnesCount ---')].rstrip()+b'\n'
PY

# Real full package status is not the same as the isolated function witness.
# Allow a later compiler to make more progress without fixing a blocker in place.
for mode in omit include; do
 if "$compiler" translate --source "$gor/src" --package ./math/bits --stock-stdlib --tests "$mode" \
   --postprocess none --out "$w/stock-$mode" >"$w/stock-$mode.log" 2>&1; then
   test -f "$w/stock-$mode/go2rust-manifest.json"
 else
   test "$?" = 2
   test ! -e "$w/stock-$mode"
   if grep -Fq 'unsigned unary minus' "$w/stock-$mode.log"; then exit 1; fi
 fi
 cat "$w/stock-$mode.log"
done

# The unchanged, entire upstream issue9604 program is its own generated
# executable; the other crate uses real trailing-zero code and emits test files.
cp -a "$up" "$w/exe-in"
mkdir "$w/lib-in"
cp -a "$up/go.mod" "$up/bits" "$oracle/widths" "$w/lib-in/"
(cd "$w/exe-in"; go run -buildvcs=false ./issue9604) >"$w/original-program.out"
test ! -s "$w/original-program.out"
(cd "$w/lib-in"; go test -count=1 -p 1 -buildvcs=false -v ./...) >"$w/go-unit.log"
test "$(grep -c '^--- PASS:' "$w/go-unit.log")" = 3
for x in rust repeated; do
 mkdir "$w/$x"
 "$compiler" translate --source "$w/exe-in" --package ./issue9604 --postprocess none --out "$w/$x/issue9604"
 "$compiler" translate --source "$w/lib-in" --postprocess none --out "$w/$x/trailing-zero"
done
diff -rq "$w/rust" "$w/repeated"
if [[ -d "$d/generated/go-unsigned-neg" ]]; then
 diff -rq --exclude=target "$d/generated/go-unsigned-neg" "$w/rust"
fi
python3 - "$w/rust" "$w/exe-in" "$w/lib-in" <<'PY'
import hashlib,json,sys
from pathlib import Path
r,exe,lib=map(Path,sys.argv[1:])
for name,root,wanted in (
    ('issue9604',exe,{'issue9604/issue9604.go'}),
    ('trailing-zero',lib,{'bits/bits_tables.go','bits/trailing_zeros.go','widths/negative.go','widths/negative_test.go'}),
):
    out=r/name
    manifest=json.loads((out/'go2rust-manifest.json').read_text())
    assert {row['go'] for row in manifest['files']}==wanted
    for row in manifest['files']:
        assert hashlib.sha256((root/row['go']).read_bytes()).hexdigest()==row['sha256']
        assert row['rust']=='src/ported/'+row['go'][:-3]+'.rs'
        assert (out/row['rust']).is_file()
reg=(r/'issue9604/src/ported/issue9604/issue9604.rs').read_text()
assert reg.count('.wrapping_neg()')==1
src=(r/'trailing-zero/src/ported/bits/trailing_zeros.rs').read_text()
assert src.count('.wrapping_neg()')==3
PY
cp "$oracle/probe.go.in" "$w/lib-in/probe.go"
(cd "$w/lib-in"; go build -p 1 -buildvcs=false -o "$w/go-probe" .)
test "$(python3 "$oracle/cases.py" "$w/tape" "$w/expected")" = 76078
printf '%s  %s\n' '88ad19024cd83656e1e271b11313fa2bc3b182229c17135afa24901a0449df53' "$w/expected" | sha256sum -c
"$w/go-probe" <"$w/tape" >"$w/go-result"
cmp "$w/expected" "$w/go-result"

# The candidate did not convert the codec globals into silent Rust consts.
for p in public-codec-globals eager-unused-panic; do
 cp "$oracle/globals/$p.go.in" "$w/$p.go"
 (cd "$gor/src"; go build -p 1 -buildvcs=false -o "$w/$p" "$w/$p.go")
done
"$w/public-codec-globals" >"$w/codec-go.log"
grep -Fxq 'base32 reassigned standard CO======' "$w/codec-go.log"
grep -Fxq 'base32 saved aliases share pointee CO======' "$w/codec-go.log"
grep -Fxq 'base64 raw read first after pointee mutation +/8' "$w/codec-go.log"
grep -Fxq 'base64 hypothetical lazy derivation -_8' "$w/codec-go.log"
grep -Fxq 'base64 saved alias survives nil rebinding -_8=' "$w/codec-go.log"
if "$w/eager-unused-panic" >"$w/eager-go.log" 2>&1; then exit 1; fi
test "$(head -1 "$w/eager-go.log")" = 'initializer ran before main'
grep -Fq 'panic: unused initializer' "$w/eager-go.log"
if grep -Fq 'main ran' "$w/eager-go.log"; then exit 1; fi
mkdir "$w/eager-in"
cp "$up/go.mod" "$w/eager-in/"
cp "$w/eager-unused-panic.go" "$w/eager-in/main.go"
if "$compiler" translate --source "$w/eager-in" --postprocess none --out "$w/eager-rust" >"$w/eager-denied.log" 2>&1; then
 echo 'effectful pointer initializer unexpectedly admitted without eager replay' >&2
 exit 1
else test "$?" = 2
fi
test ! -e "$w/eager-rust"

# Keep the type-checker gate for an invalid unsigned constant expression.
mkdir "$w/invalid-in"
printf 'module example.org/unsigned-constant\n\ngo 1.26.0\n' >"$w/invalid-in/go.mod"
printf '%s\n' 'package constant' 'const Bad = -uint16(1)' >"$w/invalid-in/constant.go"
if "$compiler" translate --source "$w/invalid-in" --postprocess none --out "$w/invalid-rust" >"$w/invalid.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/invalid-rust"
grep -Eq 'constant -1.*overflows uint16' "$w/invalid.log"

# Bank the pristine emitted crates and hash manifest before adding the
# external Rust comparator or taking its output. No original Go is on PATH or
# in either generated workspace for these native runs.
if [[ -n "${UNSIGNED_NEG_ARCHIVE:-}" ]]; then
 mkdir -p "$UNSIGNED_NEG_ARCHIVE/generated-rust"
 cp -a "$w/rust/." "$UNSIGNED_NEG_ARCHIVE/generated-rust/"
fi
mkdir -p "$w/rust/trailing-zero/src/bin" "$w/tools" "$w/home/tmp"
python3 - "$oracle/probe.rs.in" "$w/rust/trailing-zero/src/bin/probe.rs" <<'PY'
from pathlib import Path
import hashlib,sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
for pkg in ('bits','widths'):
    h=hashlib.sha256(('example.org/unsigned-neg/'+pkg).encode()).hexdigest()[:16]
    s=s.replace('__'+pkg.upper()+'__','p_'+h)
dst.write_text(s)
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
rm -r "$w/lib-in" "$w/exe-in" "$w/eager-in" "$w/invalid-in"
native() {
 local crate=$1; shift
 (cd "$w/rust/$crate"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 native issue9604 run --offline --locked --quiet "${flags[@]}" >"$w/program-$mode.out"
 cmp "$w/original-program.out" "$w/program-$mode.out"
 native trailing-zero test --offline --locked --lib "${flags[@]}" >"$w/rust-$mode-tests.log" 2>&1
 grep -Fq '3 passed; 0 failed; 0 ignored' "$w/rust-$mode-tests.log"
 native trailing-zero run --offline --locked --quiet "${flags[@]}" --bin probe <"$w/tape" >"$w/rust-$mode-result"
 cmp "$w/expected" "$w/rust-$mode-result"
done

# A plausible incorrect lowering, bitwise complement, must trip the
# unmodified Go regression as emitted by the compiler.
f="$w/rust/issue9604/src/ported/issue9604/issue9604.rs"
cp "$f" "$w/issue9604-clean"
python3 - "$f" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
needle='.wrapping_neg()'
assert s.count(needle)==1
p.write_text(s.replace(needle, '.wrapping_neg().wrapping_sub(1)'))
PY
if native issue9604 run --offline --locked --quiet >"$w/mutant.log" 2>&1; then exit 1; fi
grep -Fq -- '-uint16(0xffff) != 1' "$w/mutant.log"
cp "$w/issue9604-clean" "$f"
if [[ -n "${UNSIGNED_NEG_ARCHIVE:-}" ]]; then
 mkdir -p "$UNSIGNED_NEG_ARCHIVE/receipts"
 cp "$w"/{official-go.log,stock-omit.log,stock-include.log,original-program.out,go-unit.log,tape,expected,go-result,rust-debug-result,rust-release-result,program-debug.out,program-release.out,rust-debug-tests.log,rust-release-tests.log,codec-go.log,eager-go.log,eager-denied.log,invalid.log,mutant.log} "$UNSIGNED_NEG_ARCHIVE/receipts/"
 cp "$w/rust/trailing-zero/src/bin/probe.rs" "$UNSIGNED_NEG_ARCHIVE/receipts/rust-oracle.rs"
fi
echo 'PASS: unchanged issue9604 executable, three emitted unit tests, 76,078 rows per Go-free Rust profile, and native mutation control'
