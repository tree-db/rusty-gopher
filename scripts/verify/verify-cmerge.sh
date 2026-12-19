#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
# Go refuses overlay targets beneath its active module cache. On a
# downloaded toolchain, the caller's cache may also contain this GOROOT.
export GOMODCACHE="$w/gomodcache"
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
src=$(go env GOROOT)/src
archive="$d/upstream/go-cmerge"
for root in "$src" "$archive/testdata/src"; do
 (cd "$root"; sha256sum -c "$archive/SHA256SUMS")
done
go_flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
go test "${go_flags[@]}" -count=1 -v internal/coverage/cmerge >"$w/native-go-tests"
test "$(grep -c '^--- PASS: Test' "$w/native-go-tests")" -eq 2
cp "$d/oracle/cmerge/stock_probe_test.go.in" "$w/probe_test.go"
python3 - "$src" "$w" <<'PY'
import json,pathlib,sys
s,w=map(pathlib.Path,sys.argv[1:])
s=s/"internal/coverage/cmerge/independent_oracle_test.go"
(w/"overlay.json").write_text(json.dumps({"Replace": {str(s):str(w/"probe_test.go")}}))
PY
# The additional oracle is in a temporary Go overlay. No GOROOT sources
# are written, and the overlay is never used for translation.
go test "${go_flags[@]}" -overlay "$w/overlay.json" -count=1 -v -run '^TestIndependentMergerProbe$' internal/coverage/cmerge >"$w/native-go"
grep '^ROW ' "$w/native-go" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 3078
grep '^ALLOC Go .*per merge; width 4096; final 390$' "$w/native-go"
compiler=${CMERGE_COMPILER:-"$w/gopher"}
if [[ -z ${CMERGE_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for dest in stock repeat; do
 "$compiler" translate --source "$src" --package ./internal/coverage/cmerge --stock-stdlib \
  --stdlib-dependency internal/coverage --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$dest"
done
diff -rq "$w/stock" "$w/repeat"
diff -rq -x target "$d/generated/go-cmerge" "$w/stock"
python3 - "$w/stock" <<'PY'
import json,pathlib,sys
p=pathlib.Path(sys.argv[1])
m=json.loads((p/"go2rust-manifest.json").read_text())
assert {(x["go"],x["role"]) for x in m["files"]}=={
    ("internal/coverage/cmerge/merge.go","production"),
    ("internal/coverage/cmerge/merge_test.go","test"),
    ("internal/coverage/defs.go","production"),
    ("internal/coverage/pkid.go","production")}
assert m["test_only_packages"]==["internal/coverage/cmerge_test [internal/coverage/cmerge.test]"]
PY
mkdir "$w/stock/src/bin" "$w/tools" "$w/home" "$w/home/tmp" "$w/arrays-go"
cp "$d/oracle/cmerge/probe.rs" "$w/stock/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local pkg="$1"; shift
 (cd "$w/$pkg"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
   CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
printf 'module example.org/array-replay\ngo 1.26.0\n' >"$w/arrays-go/go.mod"
cp "$d/oracle/cmerge/arrays.go.in" "$w/arrays-go/main.go"
(cd "$w/arrays-go"; go run "${go_flags[@]}" .) >"$w/array-go.out"
test "$(wc -l <"$w/array-go.out")" -eq 16
translate_array() {
 local out="$1"; shift
 "$compiler" translate --source "$w/arrays-go" --package . --tests omit --postprocess none --out "$w/$out" "$@"
}
append=(--append-profile go1.26.3-linux-amd64-v1-heap)
translate_array array-rust "${append[@]}"
# Independent language-level type identity witness. The older emitter
# produced three mismatched Rust types for these valid Go assignments.
for case in alias named; do
 mkdir "$w/$case-go"
 printf 'module example.org/alias-record-replay\ngo 1.26.0\n' >"$w/$case-go/go.mod"
 printf 'package aliases\n' >"$w/$case-go/core.go"
done
cp "$d/oracle/cmerge/record_alias_test.go.in" "$w/alias-go/record_test.go"
cp "$d/oracle/cmerge/record_named_slice_test.go.in" "$w/named-go/record_test.go"
(cd "$w/alias-go"; go test "${go_flags[@]}" -count=1 -v .) >"$w/alias-go.log"
grep -Fq -- '--- PASS: TestAnonymousRecordSliceAliasIdentity' "$w/alias-go.log"
(cd "$w/named-go"; go test "${go_flags[@]}" -count=1 -v .) >"$w/named-go.log"
grep -Fq -- '--- PASS: TestNamedElementsAreNotBuiltinAliases' "$w/named-go.log"
"$compiler" translate --source "$w/alias-go" --package . --tests include --postprocess none "${append[@]}" --out "$w/alias-rust"
test "$(grep -c '^pub struct Anon_' "$w/alias-rust/src/go_records.rs")" -eq 1
if "$compiler" translate --source "$w/named-go" --package . --tests include --postprocess none "${append[@]}" --out "$w/named-denied" >"$w/named-reject.log" 2>&1; then
 echo "an unsupported named element escaped the anonymous scalar-slice guard" >&2
 exit 1
fi
grep -Fq 'non-scalar or named type: []example.org/alias-record-replay.Octet' "$w/named-reject.log"
test ! -e "$w/named-denied"
for mode in debug release; do
 flags=()
 if [[ "$mode" == release ]]; then flags+=(--release); fi
 native stock test --offline --locked --lib "${flags[@]}" >"$w/tests-$mode"
 grep -Fq '2 passed; 0 failed' "$w/tests-$mode"
 native alias-rust test --offline --locked --lib "${flags[@]}" >"$w/alias-rust-$mode.log"
 grep -Fq '1 passed; 0 failed' "$w/alias-rust-$mode.log"
 native stock run --offline --locked --quiet --bin probe "${flags[@]}" >"$w/actual"
 grep '^ROW ' "$w/actual" >"$w/rows"
 cmp "$w/expected" "$w/rows"
 grep '^ALLOC Rust .*total in 64 merges; width 4096; final 390$' "$w/actual"
 native array-rust run --offline --locked --quiet "${flags[@]}" >"$w/array-rust.out"
 cmp "$w/array-go.out" "$w/array-rust.out"
done

# Keep the original generated test file unchanged for real test runs.
# Instrument a separate rerun to prove the three original scenarios execute.
orig="$w/stock/src/ported/internal/coverage/cmerge/merge_test.rs"
cp "$orig" "$w/test-clean"
python3 - "$orig" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old="let mut g_scenario = _grvalue;"
assert s.count(old)==1
p.write_text(s.replace(old,old+'\nprintln!("VISIT original counter scenario");'))
PY
native stock test --offline --locked --lib g_TestBasic -- --nocapture >"$w/visits"
test "$(grep -c 'VISIT original counter scenario' "$w/visits")" -eq 3
cp "$w/test-clean" "$orig"
python3 - "$w/stock/src/ported/internal/coverage/cmerge/merge.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old="g_sum = (4294967295u64);"
assert s.count(old)==1
p.write_text(s.replace(old,"g_sum = 0u64;"))
PY
if native stock test --offline --locked --lib g_TestBasic >"$w/overflow-mutant" 2>&1; then
 echo "broken saturation survived the original test" >&2; exit 1
fi
grep -Fq 'bad merge at 0' "$w/overflow-mutant"

python3 - "$w/array-rust/src/ported/main.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text(); begin=s.index("fn g_snapshot("); end=s.index("fn g_main(",begin)
body=s[begin:end]
old="let _grvalue = _grange[_gri as usize].clone();"
assert old in body
p.write_text(s[:begin]+body.replace(old,"let _grvalue = g_view.get(_gri as usize);",1)+s[end:])
PY
native array-rust run --offline --locked --quiet >"$w/live-read-mutant"
if cmp -s "$w/array-go.out" "$w/live-read-mutant"; then
 echo "live array alias mutation survived" >&2; exit 1
fi
grep -aFx 'array 1 30' "$w/live-read-mutant"

# The pinned toolchain's explicit blank value still evaluates its receiver.
sed -i 's/for i := range nilOwner.Vals/for i, _ := range nilOwner.Vals/' "$w/arrays-go/main.go"
if (cd "$w/arrays-go"; go run "${go_flags[@]}" .) >"$w/blank-go" 2>&1; then exit 1; fi
grep -Fq 'invalid memory address or nil pointer dereference' "$w/blank-go"
if translate_array denied-blank >"$w/denied" 2>&1; then exit 1; fi
grep -Fq 'potentially trapping array range with explicit blank value requires the pinned Go profile' "$w/denied"
test ! -e "$w/denied-blank"
translate_array blank-rust "${append[@]}"
if native blank-rust run --offline --locked --quiet >"$w/blank-rs" 2>&1; then exit 1; fi
grep -Fq 'nil Go pointer' "$w/blank-rs"

# A real write through the same owner is not eligible for the scalar proof.
cp "$d/oracle/cmerge/arrays.go.in" "$w/arrays-go/main.go"
cat >>"$w/arrays-go/main.go" <<'GO'
func change(p *Stored) string {
	p.M = 2
	return "changed"
}
func invalidReadWrite(p *Stored) string {
	return fmt.Sprintf("%s/%s", p.M.String(), change(p))
}
GO
(cd "$w/arrays-go"; go build "${go_flags[@]}" -o "$w/native-effect" .)
if translate_array denied-effect "${append[@]}" >"$w/denied" 2>&1; then exit 1; fi
grep -Fq 'separate a map, pointer or slice read from sibling calls' "$w/denied"
test ! -e "$w/denied-effect"
echo 'PASS: both unchanged cmerge roots, 3 original scenarios, 3,078 API rows + 16 typed probe rows/profile, two caught mutants, builtin-alias identity, three scope refusals'
