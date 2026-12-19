#!/usr/bin/env bash
# Uses a supplied exact compiler, never builds one.
set -euo pipefail
(( $# == 1 )) || { echo 'usage: verify-mixed-byte-error-rows.sh /path/to/go2rust' >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath -e "$1")
gr=$(cd -- "$(GOENV=off go env GOROOT)" && pwd -P)
sys=$(rustc --print sysroot)/bin
modcache=$(GOENV=off go env GOMODCACHE)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{go-profile,native-tools,home}
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' GOEXPERIMENT='' GOMAXPROCS=1 GOMODCACHE="$modcache" GOROOT="$gr" HOME="$w/home"
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
for tool in cc gcc as ld ar; do
 ln -s "$(realpath -e "$(command -v "$tool")")" "$w/native-tools/$tool"
done
if PATH="$w/native-tools" command -v go > /dev/null; then exit 1; fi
profile=go1.26.3-linux-amd64-v1-heap
flag=-gcflags=all=-d=variablemakethreshold=0
gen() {
 "$c" translate --source "$w/$1" --package . --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/$1-native"
}
fixture() {
 mkdir "$w/$1"
 for f in go.mod keys.go keys_test.go; do
  cp "$d/oracle/mixed-byte-error-rows/$f.in" "$w/$1/$f"
 done
}
run_rust() {
 local case=$1 cfg=$2; shift 2
 local flags=()
 if [[ $cfg == release ]]; then flags=(--release); fi
 (cd "$w/$case-native"; env -i HOME="$w/home" PATH="$w/native-tools" RUSTC="$sys/rustc" RUSTDOC="$sys/rustdoc" CARGO_TARGET_DIR="$w/target-$case" "$sys/cargo" test --offline -j1 --lib "${flags[@]}" -- "$@")
}
require_root_failed() {
 # The Go compatibility logger can write between libtest's "test ... "
 # prefix and its FAILED marker. Match the exact qualified failure
 # entry and stdout section instead of assuming they share that line.
 local failed
 failed=$(sed -n 's/^---- \([^ ]*::g_TestReject\) stdout ----$/\1/p' "$1")
 [[ -n $failed && $failed != *$'\n'* ]]
 grep -Fxq "    $failed" "$1"
 grep -Eq '^test result: FAILED\. 0 passed; 1 failed; 0 ignored; 0 measured; 0 filtered out;' "$1"
}
fixture original
(cd "$w/original"; go test -p 1 -buildvcs=false "$flag" -run '^TestReject$' -count=1 -v .) >"$w/original-go.log"
[[ $(grep -c '^    --- PASS: TestReject/' "$w/original-go.log") == 3 ]]
gen original
python3 -I - "$w/original-native/src/ported/keys_test.rs" <<'PYORDER'
from pathlib import Path
import sys
leaf = Path(sys.argv[1]).read_text()
root = leaf[leaf.index("fn g_TestReject("):]
snap = root.index("Slice::literal((")
bound = root.index(".view(", snap)
append = root.index(".append_slice(", bound)
assert "g_marker" in root[snap:bound]
assert "slice bound out of range" in root[bound:append]
assert ".append_values(" in root[append:] or ".append_borrowed_values(" in root[append:]
PYORDER
for mode in debug release; do
 run_rust original "$mode" --test-threads=1 >"$w/original-$mode.log" 2>&1
 grep -Eq 'test .+g_TestReject \.\.\. ok' "$w/original-$mode.log"
done

# Same error text is not interchangeable with the original singleton.
fixture identity
sed -i 's/key: marker\[:\], want: badWhole/key: marker[:], want: badOther/' "$w/identity/keys_test.go"
(cd "$w/identity"; go test -p 1 -buildvcs=false "$flag" -run '^$' .) >"$w/identity-go-build.log"
gen identity
for mode in debug release; do
 rc=0
 run_rust identity "$mode" --test-threads=1 >"$w/identity-$mode.log" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 require_root_failed "$w/identity-$mode.log"
 grep -Fq 'wrong error bad key vs bad key' "$w/identity-$mode.log"
done

# A real dynamic subslice must still trap after the earlier static row and
# before the later private append; acceptance must not replace the bound.
fixture bounds
sed -i 's/data := \[\]byte{7, 255, 1}/var data []byte/' "$w/bounds/keys_test.go"
rc=0
(cd "$w/bounds"; go test -p 1 -buildvcs=false "$flag" -run '^TestReject$' .) >"$w/bounds-go.log" 2>&1 || rc=$?
[[ $rc == 1 ]]
grep -Fq 'slice bounds out of range' "$w/bounds-go.log"
gen bounds
rc=0
run_rust bounds debug --test-threads=1 >"$w/bounds-debug.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
require_root_failed "$w/bounds-debug.log"
grep -Fq 'slice bound out of range' "$w/bounds-debug.log"

for k in mutate address escape alias effect before globals dynamicerr production; do fixture "$k"; done
sed -i '/func rejectAppend(dst, b \[\]byte) (\[\]byte, error) {/a\	b[0] = 42' "$w/mutate/keys.go"
sed -i '/func rejectAppend(dst, b \[\]byte) (\[\]byte, error) {/a\	_ = \&b[0]' "$w/address/keys.go"
sed -i '/func rejectAppend(dst, b \[\]byte) (\[\]byte, error) {/a\	dst = b' "$w/escape/keys.go"
sed -i 's/append(append(\[\]byte(nil), data...), 0)/append(data, 0)/' "$w/alias/keys_test.go"
sed -i 's/append(append(\[\]byte(nil), data...), 0)/observe(data)/' "$w/effect/keys_test.go"
sed -i 's/key: marker\[:\]/key: observe(marker[:])/' "$w/before/keys_test.go"
for k in effect before; do printf '\nfunc observe(b []byte) []byte { b[0]++; return b }\n' >>"$w/$k/keys_test.go"; done
printf '\nfunc mutateGlobal() { marker[0] = 1 }\n' >>"$w/globals/keys.go"
sed -i 's/want: badWhole/want: errors.New("bad key")/' "$w/dynamicerr/keys_test.go"
printf '\nfunc ArrayView() []byte { return marker[:] }\n' >>"$w/production/keys.go"

for k in mutate address escape alias effect before globals dynamicerr production; do
 # Require Go validity independently; some negatives intentionally panic if executed.
 (cd "$w/$k"; go test -p 1 -buildvcs=false "$flag" -run '^$' .) >"$w/$k-go.log" 2>&1
 rc=0
 gen "$k" >"$w/$k-refusal.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/$k-native && ! -L $w/$k-native ]]
 grep -Fq '"code":"unsupported"' "$w/$k-refusal.log"
 src=keys_test.go
 why='bytes.Compare graph mixes calls with potentially trapping operands'
 case $k in
  address) src=keys.go; why='scalar address requires an admitted local variable or parameter' ;;
  globals) src=keys.go; why='global writes are not lowered' ;;
  production) src=keys.go; why='reslicing requires supported slice' ;;
 esac
 grep -Fq "\"path\":\"$src\"" "$w/$k-refusal.log"
 grep -Fq "\"detail\":\"$why\"" "$w/$k-refusal.log"
done
for k in grouped-row grouped-neighbor grouped-consumer shadow-bad shadow-good; do fixture "$k"; done
sed -i '/prefix := /a\			_ = (len)(row.key)' "$w/grouped-row/keys_test.go"
sed -i '/prefix := /a\			_ = ((cap))(prefix)' "$w/grouped-neighbor/keys_test.go"
sed -i 's/if len(b) < 3/if ((len))(b) < 3/' "$w/grouped-consumer/keys.go"
for k in grouped-row grouped-neighbor grouped-consumer; do
 (cd "$w/$k"; go test -p 1 -buildvcs=false "$flag" -run '^$' .) >"$w/$k-go.log" 2>&1
 rc=0
 gen "$k" >"$w/$k-refusal.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e $w/$k-native && ! -L $w/$k-native ]]
 src=keys_test.go
 if [[ $k == grouped-consumer ]]; then src=keys.go; fi
 grep -Fq "\"path\":\"$src\"" "$w/$k-refusal.log"
 grep -Fq 'parenthesized builtin is not lowered with local mixed byte/error test rows' "$w/$k-refusal.log"
done
# A real function with a builtin spelling is not that builtin. Ordinary
# grouped scalar use remains valid; an actual mutating function in the byte
# slot must not pass merely because its name looks like len or cap.
printf '\nfunc cap(n int) int { return n+1 }\n' >>"$w/shadow-good/keys_test.go"
sed -i '/prefix := /a\			if (cap)(7) != 8 { t.Fatal("wrong shadowed function") }' "$w/shadow-good/keys_test.go"
(cd "$w/shadow-good"; go test -p 1 -buildvcs=false "$flag" -run '^TestReject$' -v .) >"$w/shadow-good-go.log" 2>&1
gen shadow-good
run_rust shadow-good debug --test-threads=1 >"$w/shadow-good-debug.log" 2>&1
grep -Eq '^test [^ ]*::g_TestReject \.\.\. ok$' "$w/shadow-good-debug.log"
printf '\nfunc cap(b []byte) int { b[0]++; return 0 }\n' >>"$w/shadow-bad/keys_test.go"
sed -i '/prefix := /a\			_ = (cap)(row.key)' "$w/shadow-bad/keys_test.go"
(cd "$w/shadow-bad"; go test -p 1 -buildvcs=false "$flag" -run '^$' .) >"$w/shadow-bad-go.log" 2>&1
rc=0
gen shadow-bad >"$w/shadow-bad-refusal.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e $w/shadow-bad-native && ! -L $w/shadow-bad-native ]]
grep -Fq '"code":"unsupported"' "$w/shadow-bad-refusal.log"
! grep -Fq 'parenthesized builtin is not lowered' "$w/shadow-bad-refusal.log"
grep -Fq '"path":"keys_test.go"' "$w/shadow-bad-refusal.log"
grep -Fq '"detail":"bytes.Compare graph mixes calls with potentially trapping operands"' "$w/shadow-bad-refusal.log"

# A Go local may shadow a package error in the same file. Its Rust leaf
# cannot bind the same spelling as a thread_local static, so only rename
# that leaf static and preserve the package-facing symbol. A cross-file
# local named like a different singleton must not trigger any rename.
fixture leaf-shadow
cat >>"$w/leaf-shadow/keys.go" <<'GO'

func shadowSameLeaf() (int, error) {
 original := badWhole
 badWhole := 7
 return badWhole, original
}
GO
python3 -I - "$w/leaf-shadow/keys_test.go" <<'PYSHADOW'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
a = "func TestReject(t *testing.T) {"
assert s.count(a) == 1
p.write_text(s.replace(a, a + """
    n, shadowErr := shadowSameLeaf()
    if n != 7 || !errors.Is(shadowErr, badWhole) {
        t.Fatal("same-leaf shadow changed error identity")
    }
    {
        badEndian := 9
        if badEndian != 9 {
            t.Fatal("cross-leaf shadow changed local value")
        }
    }
"""))
PYSHADOW
(cd "$w/leaf-shadow"; go test -p 1 -buildvcs=false "$flag" -run '^TestReject$' -v .) >"$w/leaf-shadow-go.log" 2>&1
[[ $(grep -c '^    --- PASS: TestReject/' "$w/leaf-shadow-go.log") == 3 ]]
gen leaf-shadow
leaf="$w/leaf-shadow-native/src/ported/keys.rs"
grep -Fq 'static _g_test_error_global_g_badWhole:' "$leaf"
grep -Fq 'let mut g_badWhole: i64' "$leaf"
grep -Fq 'static g_badEndian:' "$leaf"
if grep -Fq '_g_test_error_global_g_badEndian' "$leaf"; then
 echo 'Unexpected rename for a cross-file lexical shadow' >&2; exit 1
fi
grep -RFq '_g_test_error_global_g_badWhole as g_badWhole' "$w/leaf-shadow-native/src/groups"
for mode in debug release; do
 run_rust leaf-shadow "$mode" --test-threads=1 >"$w/leaf-shadow-$mode.log" 2>&1
 grep -Eq '^test [^ ]*::g_TestReject \.\.\. ok$' "$w/leaf-shadow-$mode.log"
done

echo 'PASS: bounded local mixed byte/error rows; raw static bytes, exact identity mutant, dynamic subslice panic, separate lexical shadows and thirteen Go-valid fail-closed proofs'
