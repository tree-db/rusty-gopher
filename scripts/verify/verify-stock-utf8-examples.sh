#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOPROXY=off GOSUMDB=off GOMAXPROCS=1
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd -- "$d"; go build -p 1 -trimpath -buildvcs=false -o "$compiler" .)
fi
compiler=$(realpath -- "$compiler")
gr=$(go env GOROOT)
u="$d/upstream/go-stock-utf8"
(cd -- "$gr/src"; sha256sum -c "$u/SHA256SUMS")
(cd -- "$u"; sha256sum -c SHA256SUMS)
(cd -- "$gr/src"; go test -p 1 -buildvcs=false -count=1 -run '^Example' -v unicode/utf8) > "$w/go-all"
sed -n 's/^--- PASS: \(Example[^ ]*\) .*$/\1/p' "$w/go-all" | LC_ALL=C sort > "$w/go-all-names"
test "$(wc -l < "$w/go-all-names")" = 16
cp -- "$w/go-all-names" "$w/go-native-names"

# Native input leaves stock Go's production file and example_test.go
# unmodified. Do not claim lowering of the separate utf8_test.go startup,
# original unit suite, or benchmarks. Other toolchain files remain stock.
python3 -I - "$gr" "$w/view" <<'PY'
import shutil, sys
from pathlib import Path
root, view = map(Path, sys.argv[1:])
for child, exclude in (('', 'src'), ('src', 'unicode'), ('src/unicode', 'utf8')):
    a, b = root / child, view / child
    b.mkdir()
    for f in a.iterdir():
        if f.name != exclude:
            (b / f.name).symlink_to(f)
target = view / 'src/unicode/utf8'
target.mkdir()
for name in ('utf8.go', 'example_test.go'):
    origin = root / 'src/unicode/utf8' / name
    shutil.copyfile(origin, target / name)
    assert (target / name).read_bytes() == origin.read_bytes()
PY
translate() {
 GOROOT="$w/view" "$compiler" translate --source "$w/view/src" --package ./unicode/utf8 \
   --stock-stdlib --append-profile go1.26.3-linux-amd64-v1-heap --tests examples --postprocess none "$@"
}
roots=()
while read -r root; do roots+=(--example-root "$root"); done < "$w/go-native-names"
for out in rust twin; do
 translate "${roots[@]}" --out "$w/$out"
done
diff -rq -- "$w/rust" "$w/twin"
python3 -I - "$w" "$gr" <<'PY'
import hashlib, json, sys
from pathlib import Path
w, gr = map(Path, sys.argv[1:])
r = w / 'rust'
meta = json.loads((r / 'go2rust-manifest.json').read_text())
assert {f['go'] for f in meta['files']} == {'unicode/utf8/utf8.go', 'unicode/utf8/example_test.go'}
assert len(meta['files']) == 2
for f in meta['files']:
    assert f['rust'] == 'src/ported/' + f['go'].removesuffix('.go') + '.rs'
    assert (r / f['rust']).is_file()
    assert f['sha256'] == hashlib.sha256((gr / 'src' / f['go']).read_bytes()).hexdigest()
ledger = json.loads((r / 'go2rust-test-selection.json').read_text())
assert ledger['mode'] == 'examples' and ledger['package'] == 'unicode/utf8'
assert all(p['kind'] == 'example' and p['go'] == 'unicode/utf8/example_test.go' for p in ledger['roots'])
assert len(ledger['roots']) == 16
assert sorted(p['name'] for p in ledger['roots'] if p['selected']) == (w/'go-native-names').read_text().splitlines()
assert all(p['selected'] and not p.get('reason') for p in ledger['roots'])
assert not list(r.rglob('*.go'))
PY
# Independent native controls: argument effects once and in Go order,
# replacement of negative/non-scalar code points, integer display without
# narrowing, and unsigned byte-vector rendering including nil/empty.
mkdir -- "$w/witness"
printf 'module example.invalid/utf8examplewitness\n\ngo 1.26\n' > "$w/witness/go.mod"
printf 'package witness\n' > "$w/witness/witness.go"
cat > "$w/witness/example_test.go" <<'GO'
package witness_test
import "fmt"
func runeThen() int32 { fmt.Println("arg1"); return '界' }
func intThen() int { fmt.Println("arg2"); return -9223372036854775808 }
func change(b []byte) int { fmt.Println("arg3"); b[0]='Z'; return 8 }
func indexFirst() int { fmt.Println("first"); return 9 }
func Example() {
    fmt.Printf("%c %v\n", runeThen(), intThen())
    fmt.Printf("%c %c %c %v %v %v\n", int32(-1), uint64(0x100000041), rune(0xd800), uint64(18446744073709551615), true, "exact")
    var nilBytes []byte
    fmt.Println(nilBytes)
    fmt.Println([]byte{})
    fmt.Println([]byte{0,127,255})
    b := []byte{65,66}
    fmt.Printf("%d: %d %[2]s %d\n", indexFirst(), b, change(b))
    fmt.Printf("%[3]d/%[1]d/%d/%[1]d %%%%[2]s\n", 1,2,3)
    // Output:
    // arg1
    // arg2
    // 界 -9223372036854775808
    // � � � 18446744073709551615 true exact
    // []
    // []
    // [0 127 255]
    // first
    // arg3
    // 9: [90 66] ZB 8
    // 3/1/2/1 %%[2]s
}
GO
(cd "$w/witness"; go test -count=1 -v .) > "$w/witness-go"
grep -F -- '--- PASS: Example ' "$w/witness-go"
"$compiler" translate --source "$w/witness" --package . --tests examples --postprocess none --out "$w/witness-rust"

# Go permits an unused operand with explicit numbering; the admitted
# subset deliberately rejects that mode without publishing output.
mkdir -- "$w/denied"
printf 'module example.invalid/utf8exampledenied\n\ngo 1.26\n' > "$w/denied/go.mod"
printf 'package denied\n' > "$w/denied/denied.go"
cat > "$w/denied/example_test.go" <<'GO'
package denied_test
import "fmt"
func Example() {
    fmt.Printf("%[2]d\n", 1, 2)
    // Output: 2
}
GO
(cd "$w/denied"; go test -count=1 .) > "$w/denied-go"
rc=0
"$compiler" translate --source "$w/denied" --package . --tests examples --postprocess none --out "$w/denied-rust" > "$w/denied-rust.log" 2>&1 || rc=$?
[[ $rc -eq 2 && ! -e $w/denied-rust && ! -L $w/denied-rust ]]
grep -F 'indexed Example fmt.Printf requires every operand to be used' "$w/denied-rust.log"

sys="$(rustc --print sysroot)/bin"
mkdir -- "$w/tools" "$w/home"
for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(command -v "$name")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'unexpected Go on native PATH' >&2; exit 1
fi
rm -rf -- "$w/view" "$w/witness" "$w/denied"
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
  CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
 native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/rust-$profile.out"
 sed -n 's/^test .*::g_\(Example[^ ]*\) \.\.\. ok$/\1/p' "$w/rust-$profile.out" | LC_ALL=C sort | cmp "$w/go-native-names" -
 grep -F '16 passed; 0 failed' "$w/rust-$profile.out"
 native test --manifest-path "$w/witness-rust/Cargo.toml" --offline --locked --lib "${flags[@]}" > "$w/witness-$profile.out"
 grep -F '1 passed; 0 failed' "$w/witness-$profile.out"
done
# The generated expected-output guard itself must reject a corrupted vector.
python3 -I - "$w/rust/src/ported/unicode/utf8/example_test.rs" <<'PY'
import sys
from pathlib import Path
p = Path(sys.argv[1]); s = p.read_text()
needle = '&[116,114,117,101,10,102,97,108,115,101,]'
assert needle in s
p.write_text(s.replace(needle, '&[102,97,108,115,101,]', 1))
PY
rc=0
native test --manifest-path "$w/rust/Cargo.toml" --offline --locked --lib g_ExampleFullRune > "$w/mutant.log" 2>&1 || rc=$?
[[ $rc -eq 101 ]]
grep -F 'Go Example stdout differs' "$w/mutant.log"
if [[ -n ${STOCK_UTF8_EXAMPLES_OUT:-} ]]; then
  out=$STOCK_UTF8_EXAMPLES_OUT
  parent=$(cd -- "$(dirname -- "$out")" && pwd -P)
  out="$parent/$(basename -- "$out")"
  [[ ! -e "$out" && ! -L "$out" ]]
  stage=$(mktemp -d "$parent/.utf8-examples.XXXXXXXX")
  trap 'rm -rf -- "$w" "$stage"' EXIT
  cp -a -- "$w/twin" "$stage/generated-rust"
  cp -a -- "$u" "$stage/upstream-pins"
  cp -- "$w/go-all" "$w/go-native-names" "$w/rust-debug.out" "$w/rust-release.out" "$stage/"
  mv -nT -- "$stage" "$out"
  [[ ! -e "$stage" ]]
fi
echo 'PASS: all 16 unchanged original UTF-8 examples in full Go and Go-free Rust debug/release; marker mutation detected'
