#!/usr/bin/env bash
# Usage: ./verify-treedb-mvcc-units.sh PINNED_TREEDB_ROOT [go2rust]
set -euo pipefail
(( $# == 1 || $# == 2 )) || { echo "usage: $0 PINNED_TREEDB_ROOT [go2rust]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
tr=$(cd -- "$1" && pwd -P)
gr=$(cd -- "$(GOENV=off go env GOROOT)" && pwd -P)
sys=$(rustc --print sysroot)/bin
modcache=$(GOENV=off go env GOMODCACHE)
w=$(mktemp -d)
archive=
archive_stage=
cleanup() {
 if [[ -n $archive_stage ]]; then rm -rf -- "$archive_stage"; fi
 rm -rf -- "$w"
}
trap cleanup EXIT
if [[ -n ${MVCC_UNITS_ARCHIVE:-} ]]; then
 archive_parent=$(cd -- "$(dirname -- "$MVCC_UNITS_ARCHIVE")" && pwd -P)
 archive="$archive_parent/$(basename -- "$MVCC_UNITS_ARCHIVE")"
 if [[ -e $archive || -L $archive ]]; then
  echo 'MVCC archive destination already exists' >&2; exit 1
 fi
fi
mkdir -p "$w"/{home,tools,tmp,view/internal/mvcckey,comparison,comparison-review}
export HOME="$w/home" TMPDIR="$w/tmp" GOMODCACHE="$modcache" GOROOT="$gr" GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 CARGO_BUILD_JOBS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
c=${2:-"$w/compiler"}
if (( $# == 1 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$n")")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'unexpected Go on native Rust PATH' >&2; exit 1
fi
flag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
(cd "$tr"; sha256sum -c "$d/oracle/mvcc-units/SHA256SUMS"; go test -p 1 -buildvcs=false "$flag" -count=1 -run '^Test' -v ./internal/mvcckey) >"$w/go-all"
rc=0
"$c" translate --source "$tr" --package ./internal/mvcckey --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/refuse-testmain" >"$w/testmain.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e $w/refuse-testmain && ! -L $w/refuse-testmain ]]
grep -Fq 'TestMain(*testing.M) is not modeled' "$w/testmain.log"

# The selected native view keeps source bytes; it does not model the
# Go-only goleak harness or the separate JSON golden, fuzz and bench files.
files=(go.mod go.sum internal/mvcckey/codec.go internal/mvcckey/read_batch.go internal/mvcckey/codec_test.go)
for file in "${files[@]}"; do
 cp "$tr/$file" "$w/view/$file"
 cmp "$tr/$file" "$w/view/$file"
done
selected=(TestEncodeDecodeRoundTrip TestLogicalPrefixAndKeyVersionBounds TestEncodedLengthMaximumBoundary TestTimestampExtremesSortNewestFirst TestAppendPreservesPrefixAndErrorLeavesDestinationUnchanged TestNamespaceBounds TestVersionPrefixAndExactVersionRange TestDecodeRejectsMalformedKeys)
omitted=(TestEncodedOrderingMatchesLogicalKeyAscendingTimestampDescending)
opts=()
for n in "${omitted[@]}"; do opts+=(--omit-unit-root "$n"); done
printf '%s\n' "${selected[@]}" | LC_ALL=C sort >"$w/wanted"
printf '%s\n' "${selected[@]}" "${omitted[@]}" TestCodecV1GoldenFixture | LC_ALL=C sort >"$w/go-wanted"
sed -n 's/^--- PASS: \(Test[^ ]*\) .*$/\1/p' "$w/go-all" | LC_ALL=C sort | cmp - "$w/go-wanted"
grep '^    --- PASS: TestDecodeRejectsMalformedKeys/' "$w/go-all" |
 sed -E 's@^    --- PASS: TestDecodeRejectsMalformedKeys/([^ ]+) .*@\1@' |
 LC_ALL=C sort >"$w/malformed-go-cases"
printf '%s\n' empty extra_timestamp_byte invalid_escape marker_only missing_terminator truncated_timestamp zero_timestamp |
 LC_ALL=C sort | cmp - "$w/malformed-go-cases"
for out in crate twin; do
 "$c" translate --source "$w/view" --package ./internal/mvcckey --tests unit-examples --append-profile "$profile" --postprocess none "${opts[@]}" --out "$w/$out"
done
diff -rq "$w/crate" "$w/twin"
python3 -I - "$w" "$tr" "${omitted[@]}" <<'PY'
import hashlib,json,sys
from pathlib import Path
w,tr=map(Path,sys.argv[1:3])
omit=set(sys.argv[3:]); pick=set((w/'wanted').read_text().splitlines())
src=w/'crate'
man=json.loads((src/'go2rust-manifest.json').read_text())['files']
names={'codec.go','read_batch.go','codec_test.go'}
assert len(man)==3 and {r['go'] for r in man}=={'internal/mvcckey/'+n for n in names},man
for row in man:
    go=row['go']
    assert hashlib.sha256((tr/go).read_bytes()).hexdigest()==row['sha256']
    assert row['role']==('test' if go.endswith('_test.go') else 'production')
    assert row['rust']=='src/ported/'+go.removesuffix('.go')+'.rs'
    assert (src/row['rust']).is_file()
assert not list(src.rglob('*.go'))
ledger=json.loads((src/'go2rust-test-selection.json').read_text())
assert ledger['package']=='treedb.dev/internal/mvcckey' and ledger['mode']=='unit-examples',ledger
roots=ledger['roots']
assert {r['name'] for r in roots if r['selected']}==pick
assert {r['name'] for r in roots if not r['selected']}==omit
assert all(r['go']=='internal/mvcckey/codec_test.go' and r['line']>0 and r['kind']=='unit' for r in roots)
assert all(r['reason']=='original unit explicitly omitted by --omit-unit-root' for r in roots if r['name'] in omit)
adapters=json.loads((src/'go2rust-stdlib-adapters.json').read_text())
assert 'bytes.Compare (read-only, lexicographic)' in adapters['provided']
PY

printf 'module fixture.example/lexcompare\n\ngo 1.26.3\n' >"$w/comparison/go.mod"
cp "$d/oracle/mvcc-units/compare.go.in" "$w/comparison/main.go"
(cd "$w/comparison"; go run .) >"$w/compare.go"
[[ $(wc -l <"$w/compare.go") == 682 ]]
[[ $(tail -1 "$w/compare.go") == '1 10' ]]
"$c" translate --source "$w/comparison" --postprocess none --out "$w/compare"
cp "$w/comparison/go.mod" "$w/comparison-review/go.mod"
cp "$d/oracle/mvcc-units/compare-review.go.in" "$w/comparison-review/main.go"
(cd "$w/comparison-review"; go run "$flag" .) >"$w/compare-review.go"
printf 'false true 1\n-1\n1 10\n1 10\n' | cmp - "$w/compare-review.go"
"$c" translate --source "$w/comparison-review" --append-profile "$profile" --postprocess none --out "$w/compare-review"
for mode in debug release; do
 flags=()
 if [[ $mode == release ]]; then flags=(--release); fi
 PATH="$w/tools" cargo test --lib --offline --locked "${flags[@]}" --manifest-path "$w/crate/Cargo.toml" >"$w/$mode.mvcc" 2>"$w/$mode.err"
 sed -n 's/^test .*::g_\(Test[^ ]*\) .* ok$/\1/p' "$w/$mode.mvcc" | LC_ALL=C sort | cmp - "$w/wanted"
 PATH="$w/tools" cargo run --quiet --offline --locked "${flags[@]}" --manifest-path "$w/compare/Cargo.toml" >"$w/$mode.compare" 2>"$w/$mode.compare.err"
 cmp "$w/compare.go" "$w/$mode.compare"
 PATH="$w/tools" cargo run --quiet --offline --locked "${flags[@]}" --manifest-path "$w/compare-review/Cargo.toml" >"$w/$mode.compare-review" 2>"$w/$mode.compare-review.err"
 cmp "$w/compare-review.go" "$w/$mode.compare-review"
done

# The same production/native test path must detect wrong (reversed) order.
python3 -I - "$w/crate/src/go_std.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text(); old='b.with_values(|y| x.cmp(y))'
assert s.count(old)==1
p.write_text(s.replace(old,'b.with_values(|y| y.cmp(x))',1))
PY
target=$(sed -n 's/^test \(.*::g_TestTimestampExtremesSortNewestFirst\) .* ok$/\1/p' "$w/debug.mvcc")
[[ -n $target ]]
rc=0
PATH="$w/tools" cargo test --lib --offline --locked --manifest-path "$w/crate/Cargo.toml" -- "$target" --exact >"$w/mutant" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -Fxq "    $target" "$w/mutant"
grep -Eq '^test result: FAILED\. 0 passed; 1 failed; 0 ignored;' "$w/mutant"

printf 'module fixture.example/guards\n\ngo 1.26.3\n' >"$w/guards.mod"
mkdir -p "$w/guards"/{retained,implicit,nonharness,order,direct,staticview,staticwrite,live}
mv "$w/guards.mod" "$w/guards/go.mod"
for name in retained implicit nonharness; do
 p="$w/guards/$name"
 printf 'package %s\n' "$name" >"$p/p.go"
 imp=math/rand
 dropped='if rnd.Int() < 0 { t.Fatal("random sign") }'
 kept='if 2+2 != 4 { t.Fatal("arithmetic") }'
 if [[ $name == nonharness ]]; then
  imp=crypto/rand
  dropped='if _, err := rnd.Read(make([]byte, 1)); err != nil { t.Fatal(err) }'
 fi
 if [[ $name == retained ]]; then kept='if rnd.Int() < 0 { t.Fatal("random sign") }'; fi
 cat >"$p/p_test.go" <<GO
package $name
import ("testing"; rnd "$imp")
func TestUnmodeled(t *testing.T) { $dropped }
func TestKept(t *testing.T) { $kept }
GO
done
cat >"$w/guards/order/p.go" <<'GO'
package order
import "bytes"
func compareAndMutate(b []byte) int {
 b[0] = 7
 return bytes.Compare(b, []byte{5})
}
func Run(b []byte, n int) int { return 10/n + compareAndMutate(b) }
GO
cat >"$w/guards/order/p_test.go" <<'GO'
package order
import "testing"
func TestGoObservedOrder(t *testing.T) {
 b := []byte{0}
 defer func(){
  if recover() == nil || b[0] != 7 { t.Fatal("expected mutation before division trap",b) }
 }()
 Run(b,0)
}
GO
cat >"$w/guards/direct/p.go" <<'GO'
package direct
import "bytes"
func short() []byte { return []byte{9} }
func mutate(b []byte) []byte { b[0] = 7; return b }
func Run(b []byte, n int) int { return bytes.Compare(short()[:n], mutate(b)) }
GO
cat >"$w/guards/direct/p_test.go" <<'GO'
package direct
import "testing"
func TestGoObservedOrder(t *testing.T) {
 b := []byte{0}
 defer func(){
  if recover() == nil || b[0] != 0 { t.Fatal("expected view trap before mutation",b) }
 }()
 Run(b,2)
}
GO
cat >"$w/guards/staticview/p.go" <<'GO'
package staticview
import "bytes"
var g = [3]byte{1,4,9}
func replace(b []byte) []byte { b[0] = 10; return []byte{5,4,9} }
func Run() int { return bytes.Compare(g[:], replace(g[:])) }
GO
cat >"$w/guards/staticwrite/p.go" <<'GO'
package staticwrite
import "bytes"
var g = [3]byte{1,4,9}
func replace() []byte { g[0] = 10; return []byte{5,4,9} }
func Run() int { return bytes.Compare(g[:], replace()) }
GO
for n in staticview staticwrite; do
 cat >"$w/guards/$n/p_test.go" <<GO
package $n
import "testing"
func TestGoObservedLiveArray(t *testing.T) {
 if got := Run(); got != 1 { t.Fatal("Go observes the live shared array", got) }
}
GO
done
cat >"$w/guards/live/p.go" <<'GO'
package live
import "bytes"
func replace(b []byte) []byte { b[0] = 10; return []byte{5,4,9} }
func Run(b []byte, n int, yes bool) bool { return yes || bytes.Compare(b[:n], replace(b)) == 0 }
GO
if ! (cd "$w/guards"; go test -p 1 ./...) >"$w/guard-go" 2>&1; then
 cat "$w/guard-go" >&2; exit 1
fi
"$c" translate --source "$w/guards" --package ./implicit --tests unit-examples --omit-unit-root TestUnmodeled --postprocess none --out "$w/implicit"
PATH="$w/tools" cargo test --quiet --lib --offline --locked --manifest-path "$w/implicit/Cargo.toml" >"$w/implicit.rs"
grep -q '^test result: ok\. 1 passed; 0 failed; 0 ignored;' "$w/implicit.rs"
reject() {
 local name=$1 why=$2 rc=0
 shift 2
 "$c" translate --source "$w/guards" --out "$w/refuse-$name" --postprocess none "$@" >"$w/refuse-$name.log" 2>&1 || rc=$?
 if [[ $rc != 2 || -e $w/refuse-$name || -L $w/refuse-$name ]] || ! grep -Fq "$why" "$w/refuse-$name.log"; then
  cat "$w/refuse-$name.log" >&2; exit 1
 fi
}
# Preserve the exact implicit unit fixture and its typed alias. An
# unrelated package Example must not disable the established harness edge.
for scope in implicitcombined implicit-example-binding; do
 mkdir -- "$w/guards/$scope"
 for file in p.go p_test.go; do
  cp -- "$w/guards/implicit/$file" "$w/guards/$scope/$file"
  cmp -- "$w/guards/implicit/$file" "$w/guards/$scope/$file"
 done
done
cat >"$w/guards/implicitcombined/example_test.go" <<'GO'
package implicit

func Example() {
	// Output:
}
GO
(cd "$w/guards"; go test -p 1 -buildvcs=false -count=1 -run '^TestKept$' ./implicitcombined) >"$w/implicitcombined.go"
"$c" translate --source "$w/guards" --package ./implicitcombined --tests unit-examples \
 --omit-unit-root TestUnmodeled --omit-example-root Example --postprocess none --out "$w/implicitcombined"
python3 -I - "$w/implicitcombined" <<'PY'
import json, sys
from pathlib import Path

out = Path(sys.argv[1])
sel = json.loads((out / "go2rust-test-selection.json").read_bytes())
assert sel["root_only"] is True
assert {(r["name"], r["kind"], r["selected"], r.get("reason")) for r in sel["roots"]} == {
    ("TestKept", "unit", True, None),
    ("TestUnmodeled", "unit", False, "original unit explicitly omitted by --omit-unit-root"),
    ("Example", "example", False, "original stdout Example explicitly omitted by --omit-example-root"),
}
files = json.loads((out / "go2rust-manifest.json").read_bytes())["files"]
assert len(files) == 3
assert {r["go"] for r in files} == {f"implicitcombined/{n}" for n in ("p.go", "p_test.go", "example_test.go")}
assert all((out / r["rust"]).is_file() for r in files)
PY
PATH="$w/tools" cargo test --quiet --lib --offline --locked --manifest-path "$w/implicitcombined/Cargo.toml" >"$w/implicitcombined.rs"
grep -q '^test result: ok\. 1 passed; 0 failed; 0 ignored;' "$w/implicitcombined.rs"

# A separate file's alias of the same stock path is not the omitted
# unit's binding. Only inspect the compiler response; do not run the Example.
cat >"$w/guards/implicit-example-binding/example_test.go" <<'GO'
package implicit

import fromExample "math/rand"

func Example() {
	_ = fromExample.Int
	// Output:
}
GO
reject example-only-harness-binding 'unsupported import math/rand' --package ./implicit-example-binding \
 --tests unit-examples --omit-unit-root TestUnmodeled --omit-example-root Example

reject no-omit 'unsupported import math/rand' --package ./implicit --tests unit-examples
reject retained 'unsupported import math/rand' --package ./retained --tests unit-examples --omit-unit-root TestUnmodeled
reject nonharness 'unsupported import crypto/rand' --package ./nonharness --tests unit-examples --omit-unit-root TestUnmodeled
reject order 'mixes calls with potentially trapping operands' --package ./order --tests omit
reject direct 'bytes.Compare graph mixes calls with potentially trapping operands' --package ./direct --tests omit
reject staticview 'bytes.Compare graph mixes calls with potentially trapping operands' --package ./staticview --tests omit
reject staticwrite 'global writes are not lowered' --package ./staticwrite --tests omit
reject live 'bytes.Compare graph mixes calls with potentially trapping operands' --package ./live --tests omit
# Retain the pristine second deterministic generation, not the test build
# directory or the crate we later mutated. Only publish it after every
# qualification step passes, with a no-clobber same-filesystem rename.
if [[ -n $archive ]]; then
 archive_stage=$(mktemp -d -- "$archive_parent/.mvcc-units-stage.XXXXXXXX")
 cp -a "$w/twin/." "$archive_stage/"
 mv -nT -- "$archive_stage" "$archive"
 if [[ -e $archive_stage || -L $archive_stage ]]; then
  echo 'MVCC archive destination appeared before publication' >&2; exit 1
 fi
 archive_stage=
fi
echo 'PASS: ten original MVCC unit roots in Go with original harness; eight selected original roots in Go-free Rust debug/release; 682 exact lexicographic/alias rows plus four review rows per profile; reversed comparison mutant rejected; eight atomic boundary cases'
