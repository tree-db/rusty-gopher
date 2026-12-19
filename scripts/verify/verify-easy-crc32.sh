#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
input=$(cd -- "${1:-$d/upstream/easy-crc32}" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
# Run only an isolated snapshot of the pinned files, never the caller's module.
source="$w/pinned-source"
mkdir -p "$source/string/crc32"
for file in go.mod LICENSE string/crc32/crc32.go string/crc32/crc32_test.go; do
 test -f "$input/$file"
 cp -- "$input/$file" "$source/$file"
done
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
(cd "$source"; sha256sum -c "$d/upstream/easy-crc32/SHA256SUMS")
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$source"; go test "${flags[@]}" -count=1 -v ./string/crc32) >"$w/stock-tests"
test "$(grep -c '^--- PASS: TestDo ' "$w/stock-tests")" -eq 1
test "$(grep -c '^    --- PASS: TestDo/' "$w/stock-tests")" -eq 6

mkdir -p "$w/go/string/crc32" "$w/go/cmd/probe" "$w/tools" "$w/home/tmp" "$w/scopes/good" "$w/scopes/bad"
cp "$source/go.mod" "$w/go/"
cp "$source/string/crc32/"*.go "$w/go/string/crc32/"
cp "$d/oracle/easy-crc32/probe.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go build "${flags[@]}" -o "$w/native-go" ./cmd/probe)
python3 - "$w/cases" <<'PY'
from random import Random
from pathlib import Path
import sys

cases=[b"",b" ",b"foo",b"bar",b"baz",b"grldsajkopallkjasd",b"\x00",b"\xff",b"\xc0\x80",
       "空字符串".encode(),"🌺".encode(),b"\x00\xff\xfe",b"a"*32,b"a"*256,b"a"*4096]
rng=Random(88913)
cases += [bytes(rng.randrange(256) for _ in range(rng.randrange(513))) for _ in range(1024)]
Path(sys.argv[1]).write_text("".join(x.hex()+"\n" for x in cases))
PY
"$w/native-go" <"$w/cases" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 1039
compiler=${EASY_CRC_COMPILER:-"$w/gopher"}
if [[ -z ${EASY_CRC_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
append=(--append-profile go1.26.3-linux-amd64-v1-heap)
for out in rust repeat; do
 "$compiler" translate --source "$source" --package ./string/crc32 --tests include "${append[@]}" --postprocess none --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq -x target "$d/generated/easy-crc32" "$w/rust"
python3 - "$w/rust/go2rust-manifest.json" <<'PY'
from pathlib import Path
import json,sys
m=json.loads(Path(sys.argv[1]).read_text())
assert {(x["go"],x["role"]) for x in m["files"]}=={
    ("string/crc32/crc32.go","production"),("string/crc32/crc32_test.go","test")}
assert not m["not_selected"]
PY
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/easy-crc32/probe.rs" >"$w/rust/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local p="$1"
 shift
 (cd "$w/$p"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
   CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}

printf 'module example.org/scopes\ngo 1.26.0\n' >"$w/scopes/go.mod"
for dir in good bad; do printf 'package scope\n' >"$w/scopes/$dir/core.go"; done
cp "$d/oracle/easy-crc32/scope_test.go.in" "$w/scopes/good/scope_test.go"
cp "$d/oracle/easy-crc32/unsupported_test.go.in" "$w/scopes/bad/scope_test.go"
(cd "$w/scopes"; go test "${flags[@]}" -count=1 ./good ./bad) >"$w/native-scope"
"$compiler" translate --source "$w/scopes" --package ./good --tests include --postprocess none --out "$w/scope-rust"
# Distinct, identically spelled named locals in lexical blocks produce
# separate identity keys. Reusing the same local in two fields keeps one
# generic type argument, and reusing the same row matches across declarations.
test "$(grep -c '^pub struct Anon_.*<Local0> {' "$w/scope-rust/src/go_records.rs")" -eq 2
test "$(grep -c '^pub g_L: Local0,$' "$w/scope-rust/src/go_records.rs")" -eq 2
test "$(grep -c '^pub g_R: Local0,$' "$w/scope-rust/src/go_records.rs")" -eq 2
if "$compiler" translate --source "$w/scopes" --package ./bad --tests include --postprocess none --out "$w/scope-denied" >"$w/scope-denied.json" 2>&1; then exit 1; fi
grep -Fq 'local test types require a method-free flat scalar struct' "$w/scope-denied.json"
test ! -e "$w/scope-denied"

for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native rust test --offline --locked --lib "${args[@]}" >"$w/test-$mode"
 grep -Fq '1 passed; 0 failed' "$w/test-$mode"
 native scope-rust test --offline --locked --lib "${args[@]}" >"$w/scope-test-$mode"
 grep -Fq '1 passed; 0 failed' "$w/scope-test-$mode"
 native rust run --offline --locked --quiet --bin probe "${args[@]}" <"$w/cases" >"$w/result"
 cmp "$w/expected" "$w/result"
done

cp "$w/rust/src/go_subtest.rs" "$w/original-subtest"
python3 - "$w/rust/src/go_subtest.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle="    let failed = Cell::new(false);"
assert s.count(needle)==1
# libtest can print the enclosing test's name without a trailing newline.
p.write_text(s.replace(needle,'    println!("\\nVISIT {}", String::from_utf8_lossy(name.bytes()));\n'+needle))
PY
sed -n 's|^    --- PASS: TestDo/\([^ ]*\) (.*|VISIT \1|p' "$w/stock-tests" | LC_ALL=C sort >"$w/expected-visits"
test "$(wc -l <"$w/expected-visits")" -eq 6
for runner in default single; do
 visit_args=()
 [[ "$runner" != single ]] || visit_args+=(--test-threads=1)
 native rust test --offline --locked --lib g_TestDo -- --nocapture "${visit_args[@]}" >"$w/visits-$runner"
 grep '^VISIT ' "$w/visits-$runner" | LC_ALL=C sort >"$w/actual-visits"
 diff -u "$w/expected-visits" "$w/actual-visits"
done
mv "$w/original-subtest" "$w/rust/src/go_subtest.rs"
sed -i 's/0xedb8_8320/0x82f6_3b78/' "$w/rust/src/go_std.rs"
if native rust test --offline --locked --lib g_TestDo -- --nocapture >"$w/mutant" 2>&1; then exit 1; fi
grep -Fq 'Go subtest failed: case-1' "$w/mutant"
echo 'PASS: untouched easy-func unit test and all six subtests, 1,039 exact raw-string checksums/profile, distinct scoped types, nonflat refusal and upstream test catches wrong polynomial'
