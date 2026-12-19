#!/usr/bin/env bash
# Verify the unchanged conformance table and real stdout Example as test roots.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
arch=${UNISEG_ORIGINAL:-"$d/upstream/go-uniseg"}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
(
 cd "$arch"; sha256sum -c SHA256SUMS
 test "$(git hash-object doc.go)" = 60c737d7b3e1a4d9c07f010d219f6c6c69bed244
 test "$(git hash-object grapheme.go)" = 207157f5e4cf28192f049a4b5c7a7c1846d83360
 test "$(git hash-object grapheme_test.go)" = 3125434f4a38f5604090e4d1e0c4b05e22fa18c5
 test "$(git hash-object properties.go)" = a75ab588399b64aad4ef75a44cd017aab2e4fd71
)
mkdir -p "$w"/{go,tools,home/tmp}
cp "$arch/"{go.mod,doc.go,grapheme.go,grapheme_test.go,properties.go} "$w/go/"
roots=(ExampleGraphemes TestBytes TestCount TestEarly TestLate TestPositions TestReset TestSimple TestStr)
printf '%s\n' "${roots[@]}" | LC_ALL=C sort >"$w/roots"
flags=(-p 1 -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l')
(cd "$w/go"; go test "${flags[@]}" -v -count=1 .) >"$w/go-native"
awk '/^--- PASS:/ { print $3 }' "$w/go-native" | LC_ALL=C sort | cmp - "$w/roots"
helper=${UNISEG_COMPILER:-"$w/gopher"}
if [[ -z ${UNISEG_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$helper" .)
fi
for out in rust repeat;do
 "$helper" translate --source "$w/go" --package . --tests include \
 --append-profile go1.26.3-linux-amd64-v1-heap-noinline --postprocess none --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq --exclude=target "$d/generated/uniseg" "$w/rust"
python3 - "$w/rust" "$w/go" <<'PY'
import json,sys,hashlib
from pathlib import Path
rust,go=map(Path,sys.argv[1:])
m=json.loads((rust/'go2rust-manifest.json').read_bytes())
assert len(m['files'])==4 and not m['not_selected']
expected={'doc.go':'production','grapheme.go':'production','properties.go':'production','grapheme_test.go':'test'}
assert {r['go']:r['role'] for r in m['files']} == expected
for file in m['files']:
    assert file['rust']=='src/ported/'+file['go'][:-3]+'.rs'
    assert (rust/file['rust']).is_file()
    assert hashlib.sha256((go/file['go']).read_bytes()).hexdigest()==file['sha256']
assert '#[cfg(test)] mod go_example;' in (rust/'src/lib.rs').read_text()
assert (rust/'src/go_example.rs').is_file()
PY
rm -r "$w/go"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
native rust build --offline --locked --lib
for profile in debug release;do
 args=();if [[ "$profile" == release ]]; then args+=(--release);fi
 native rust test --offline --locked --lib "${args[@]}" >"$w/$profile-native" 2>&1
 grep -Fq '9 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out' "$w/$profile-native"
 sed -n 's/^test .*::g_\([a-zA-Z]*\) \.\.\. ok$/\1/p' "$w/$profile-native" | LC_ALL=C sort | cmp - "$w/roots"
done

# Record visits in a new emitted copy. The checked-in Rust and original Go
# test data stay intact, and success depends on entering all 622 row bodies.
p="$w/repeat/src/ported/grapheme_test.rs"
cp "$p" "$w/original-rust-test"
python3 - "$p" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='let mut g_testNum = _gri;\n'
assert s.count(a)==1
p.write_text(s.replace(a,a+'eprintln!("RG_ORIGINAL_VISIT {}",g_testNum);\n'))
PY
for profile in debug release;do
 args=();if [[ "$profile" == release ]]; then args+=(--release);fi
 native repeat test --offline --locked --lib "${args[@]}" g_TestSimple -- --nocapture >"$w/$profile-visits" 2>&1
 grep -Fq '1 passed; 0 failed' "$w/$profile-visits"
 grep -oE 'RG_ORIGINAL_VISIT [0-9]+' "$w/$profile-visits" | awk '{print $2}' | cmp - <(seq 0 621)
done
cp "$w/original-rust-test" "$p"
# Change actual Example input in a copied emitted body, not its expected text.
python3 - "$p" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('fn g_ExampleGraphemes()')
b=s.index('std::thread_local!',a);example=s[a:b]
src='&[240,159,145,141,240,159,143,188,33,]'
assert example.count(src)==1
p.write_text(s[:a]+example.replace(src,src.replace('188,33','188,63'))+s[b:])
PY
if native repeat test --offline --locked --lib g_ExampleGraphemes >"$w/bad-example" 2>&1;then exit 1;fi
grep -Fq 'Go Example stdout differs' "$w/bad-example"
cp "$w/original-rust-test" "$p"
# A real CRLF state error must be detected by the unchanged original table.
python3 - "$w/repeat/src/ported/grapheme.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='[1i64, 3i64] => ([0i64, 0i64, 30i64], true),'
assert s.count(a)==1
p.write_text(s.replace(a,a.replace('0i64, 0i64,','0i64, 1i64,')))
PY
if native repeat test --offline --locked --lib g_TestSimple >"$w/bad-data" 2>&1;then exit 1;fi
grep -Fq '::g_TestSimple ... FAILED' "$w/bad-data"
grep -Fq 'Test case' "$w/bad-data"
printf '%s\n' 'PASS: all four unchanged go-uniseg v0.2.0 Go files mapped; eight original tests plus real stdout Example pass in Go and both Go-free Rust profiles; 622 observed conformance rows/profile, independent stdout and CRLF faults detected'
