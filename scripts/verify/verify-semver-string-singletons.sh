#!/usr/bin/env bash
set -euo pipefail
(( $# == 1 )) || { echo 'usage: verify-semver-string-singletons.sh /path/to/go2rust' >&2; exit 2; }
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath -e -- "$1")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/"{home,tools,tmp}
export HOME="$w/home" TMPDIR="$w/tmp" GOENV=off GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 GOFLAGS= GOEXPERIMENT= CGO_ENABLED=0 GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
toolchain=$(rustc --print sysroot)/bin
[[ "$("$toolchain/rustc" --version | awk '{print $2}')" == 1.93.1 ]]
for exe in cargo rustc rustdoc; do ln -s "$toolchain/$exe" "$w/tools/$exe"; done
for exe in cc gcc as ar ld; do ln -s "$(realpath -e -- "$(command -v "$exe")")" "$w/tools/$exe"; done
if PATH="$w/tools" command -v go; then
  echo "Go unexpectedly on native PATH" >&2; exit 1
fi
trans() { "$c" translate --source "$1" --package "$2" --tests "$3" --postprocess none --out "$4" "${@:5}"; }
native() {
  local src=$1; shift
  (cd "$src"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/tmp" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@" --offline --locked)
}
s="$root/upstream/go-mod-semver-dc121ce"
(cd "$s"; sha256sum -c SHA256SUMS
 while read -r hash path; do [[ $(git hash-object "$path") == "$hash" ]]; done < GIT-BLOBS
 go test -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -v ./semver) >"$w/semver.go"
[[ $(grep -c '^--- PASS: Test' "$w/semver.go") = 9 ]]
grep -F -- '--- PASS: TestSort' "$w/semver.go"
semver() { trans "$s" ./semver unit-examples "$1" --append-profile go1.26.3-linux-amd64-v1-heap "${@:2}"; }
# No append profile: the separately scoped full Shuffle adapter must not change this default admission.
rc=0; trans "$s" ./semver unit-examples "$w/full" >"$w/full.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/full" && ! -L "$w/full" ]]
grep -F 'unsupported import math/rand' "$w/full.log"
semver "$w/semver" --omit-unit-root TestSort
semver "$w/semver-twin" --omit-unit-root TestSort
diff -rq "$w/semver" "$w/semver-twin"
python3 -I - "$w/semver" "$s" >"$w/semver-roots" <<'PY'
from pathlib import Path
import json, hashlib, sys
out, src=map(Path,sys.argv[1:])
roots=json.loads((out/'go2rust-test-selection.json').read_text())['roots']
wanted={'TestIsValid','TestCanonical','TestMajor','TestMajorMinor','TestPrerelease','TestBuild','TestCompare','TestMax'}
assert {r['name'] for r in roots if r['selected']}==wanted
assert {r['name'] for r in roots if not r['selected']}=={'TestSort','BenchmarkCompare'}
assert next(r for r in roots if r['name']=='TestSort')['reason']=='original unit explicitly omitted by --omit-unit-root'
manifest=json.loads((out/'go2rust-manifest.json').read_text())['files']
assert {r['go'] for r in manifest}=={'semver/semver.go','semver/semver_test.go'}
for r in manifest:
    assert r['sha256']==hashlib.sha256((src/r['go']).read_bytes()).hexdigest()
    assert (out/r['rust']).is_file()
print(*sorted(wanted),sep='\n')
PY
for name in Count LastIndex; do grep -F "strings.$name (single-byte constant)" "$w/semver/go2rust-stdlib-adapters.json"; done

fixture="$root/fixtures/strings-single-byte"
trans "$fixture" . unit-examples "$w/fixture"
cp -a "$fixture" "$w/go"
mkdir -p "$w/go/cmd/probe"
cp "$root/oracle/strings-single-byte/probe.go.in" "$w/go/cmd/probe/main.go"
(cd "$w/go"; go test -p 1 -count=1 -v .) >"$w/fixture.go"
grep -F -- '--- PASS: TestSingleByteStringOps' "$w/fixture.go"
python3 -I - >"$w/input" <<'PY'
import random
rng=random.Random(731791)
for s in (b'',b'.',b'..',b'\0',b'\xff',b'\x80',b'\xc0\xaf','Āé💡'.encode(),bytes(range(256))):
    print(s.hex())
for x in range(256):
    for y in range(256):
        print(bytes((x,y)).hex())
for length in (7,23,64,129,509,4096):
    for _ in range(12):
        print(rng.randbytes(length).hex())
PY
(cd "$w/go"; go run -p 1 -buildvcs=false ./cmd/probe) <"$w/input" >"$w/expected"
[[ $(wc -l <"$w/expected") == 65617 ]]
rm -rf -- "$w/go"
module_key=$(printf '%s' 'replay.invalid/single-byte-string-ops' | sha256sum | cut -c1-16)
mkdir "$w/fixture/examples"
sed "s/PACKAGE_MODULE/p_$module_key/" "$root/oracle/strings-single-byte/probe.rs.in" >"$w/fixture/examples/probe.rs"
for profile in debug release; do
  flags=(); [[ "$profile" != release ]] || flags+=(--release)
  native "$w/semver" test --lib "${flags[@]}" >"$w/semver-$profile" 2>&1
  sed -n 's/^test .*::g_\(Test[^ ]*\) .* ok$/\1/p' "$w/semver-$profile" | LC_ALL=C sort | cmp - "$w/semver-roots"
  grep -F '8 passed; 0 failed; 0 ignored;' "$w/semver-$profile"
  native "$w/fixture" test --lib "${flags[@]}" >"$w/fixture-$profile" 2>&1
  grep -F '1 passed; 0 failed; 0 ignored;' "$w/fixture-$profile"
  native "$w/fixture" run --example probe "${flags[@]}" <"$w/input" >"$w/$profile"
  cmp "$w/expected" "$w/$profile"
done
sed -i 's/\.rposition(/.position(/' "$w/semver-twin/src/go_string_cursor.rs"
rc=0; native "$w/semver-twin" test --lib g_TestMajorMinor >"$w/mutant.log" 2>&1 || rc=$?
[[ "$rc" == 101 ]]
grep -E '^test .*::g_TestMajorMinor \.\.\. FAILED$' "$w/mutant.log"

refuse() {
  local name=$1 why=$2 rc=0
  mkdir "$w/$name"; cp "$fixture/go.mod" "$w/$name/go.mod"
  cat >"$w/$name/control.go"
  trans "$w/$name" . omit "$w/out-$name" >"$w/$name.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/out-$name" && ! -L "$w/out-$name" ]]
  grep -F -- "$why" "$w/$name.log"
}
refuse empty 'nonlocal selector or field/method' <<'GO'
package control
import "strings"
func Count(s string) int { return strings.Count(s,"") }
GO
refuse unicode-needle 'nonlocal selector or field/method' <<'GO'
package control
import "strings"
func Last(s string) int { return strings.LastIndex(s,"é") }
GO
refuse dynamic 'nonlocal selector or field/method' <<'GO'
package control
import "strings"
func Count(s, sep string) int { return strings.Count(s,sep) }
GO
refuse hidden-trap 'byte-string cursor graph mixes calls with potentially trapping operands' <<'GO'
package control
import "strings"
func tap(s string, seen []int) int { seen[0] = 3; return strings.Count(s,".") }
func Window(s string, n int, seen []int) (int,int) { return tap(s,seen), 8/n }
GO

# The independent review exposed a legal Go input that formerly emitted an
# unresolved Rust g_len. Reuse its exact source, preserving the Go baseline,
# and refuse it before output both in-file and across file emission order.
grouped="$root/oracle/strings-single-byte/grouped-builtin"
for kind in exact earlier-file; do
  g="$w/grouped-$kind"; mkdir "$g"
  cp "$grouped/go.mod.in" "$g/go.mod"
  cp "$grouped/proof_test.go.in" "$g/proof_test.go"
  if [[ $kind == exact ]]; then
    cp "$grouped/proof.go.in" "$g/proof.go"
  else
    sed '/^func Wrapped(/d' "$grouped/proof.go.in" >"$g/proof.go"
    { printf 'package scope\n'; grep '^func Wrapped(' "$grouped/proof.go.in"; } >"$g/a_first.go"
  fi
  (cd "$g"; go test -p 1 -count=1 -v .) >"$w/grouped-$kind.go"
  grep -F -- '--- PASS: TestOracle' "$w/grouped-$kind.go"
  rc=0
  trans "$g" . unit-examples "$w/grouped-$kind-out" >"$w/grouped-$kind.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/grouped-$kind-out" && ! -L "$w/grouped-$kind-out" ]]
  grep -F 'parenthesized builtin is not lowered with single-byte string operations: len' "$w/grouped-$kind.log"
done

mkdir "$w/shadow"
cp "$fixture/go.mod" "$w/shadow/go.mod"
cat >"$w/shadow/use.go" <<'GO'
package shadow
import "strings"
func len(s string) int { return 61 }
func Use() (int, int) { return (len)("abc"), strings.Count("..x", ".") }
GO
cat >"$w/shadow/use_test.go" <<'GO'
package shadow
import "testing"
func TestShadowed(t *testing.T) {
    a,b := Use()
    if a != 61 || b != 2 { t.Fatal("grouped call is a user function") }
}
GO
(cd "$w/shadow"; go test -p 1 -count=1 -v .) >"$w/shadow.go"
grep -F -- '--- PASS: TestShadowed' "$w/shadow.go"
trans "$w/shadow" . unit-examples "$w/shadow-rust"
native "$w/shadow-rust" test --lib >"$w/shadow.log" 2>&1
grep -F '1 passed; 0 failed; 0 ignored;' "$w/shadow.log"

mkdir -p "$w/fake/strings"
printf 'module replay.invalid/fake-string\n\ngo 1.26.0\n' >"$w/fake/go.mod"
cat >"$w/fake/strings/local.go" <<'GO'
package strings
func Count(s, p string) int { return 81 }
func LastIndex(s, p string) int { return 39 }
GO
cat >"$w/fake/use.go" <<'GO'
package fake
import "replay.invalid/fake-string/strings"
func Use() (int,int) { return strings.Count("...", "."), strings.LastIndex("...", ".") }
GO
cat >"$w/fake/use_test.go" <<'GO'
package fake
import "testing"
func TestOrdinary(t *testing.T) {
    a,b := Use()
    if a!=81 || b!=39 { t.Fatal("not the local package"); }
}
GO
trans "$w/fake" . unit-examples "$w/fake-rust"
[[ ! -e "$w/fake-rust/src/go_string_cursor.rs" ]]
native "$w/fake-rust" test --lib >"$w/fake.log" 2>&1
grep -F '1 passed; 0 failed; 0 ignored;' "$w/fake.log"
echo 'PASS: eight selected original semver units in both native profiles; TestSort Go-only; 65,617 raw records/profile; wrong last index detected and scope controls pass'
