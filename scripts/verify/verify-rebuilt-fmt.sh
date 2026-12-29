#!/usr/bin/env bash
# The positive is a fixture for exactly one adapter edge. It is not a
# replacement for the stock math/bits test suite or a claim to have run it in Rust.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
# Use a private scratch directory even when the toolchain is installed
# under an administrator-owned or read-only parent.
# Resolve a legitimate symlink-valued GOROOT before copying. Reject
# any alias in the directory components we're going to write in the
# scratch tree; cp -a deliberately preserves intermediate symlinks.
gr=$(go env GOROOT)
gr=$(cd -- "$gr" && pwd -P)
export GOROOT="$gr"
check_physical_toolchain_dirs() {
 local base=$1 rel physical
 for rel in '' /src /src/math /src/math/bits /src/fmt /src/os; do
  if [[ ! -d "$base$rel" || -L "$base$rel" ]] ||
     ! physical=$(cd -- "$base$rel" && pwd -P) || [[ "$physical" != "$base$rel" ]]; then
   echo "unexpected symlink or missing Go toolchain directory: $base$rel" >&2
   return 1
  fi
 done
}
test "$gr" != /
check_physical_toolchain_dirs "$gr"
w=$(mktemp -d)
w=$(cd -- "$w" && pwd -P)
cleanup() {
 if [[ -d "$w/go" && ! -L "$w/go" ]]; then find -P "$w/go" -type d -exec chmod u+w -- {} +; fi
 rm -rf -- "$w"
}
trap cleanup EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GODEBUG GOCOMPILEDEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=350MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
if "$compiler" translate --source "$gr/src" --package ./math/bits --stock-stdlib --tests include --postprocess none --out "$w/older-full" >"$w/older-full.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/older-full"
grep -Fxq '{"code":"external-test-root","path":"math/bits/bits_test.go","line":5,"column":1,"detail":"external benchmark requires explicit --bench-replay: BenchmarkLeadingZeros"}' "$w/older-full.log"

# CoW-copy if supported, otherwise a private copy. Do not hard-link or
# chmod toolchain files. The copied tree may contain read-only directories.
cp -a --reflink=auto -- "$gr" "$w/go"
check_physical_toolchain_dirs "$w/go"
find -P "$w/go" -type d -exec chmod u+w -- {} +
# Leave the pinned internal proof export and every production Go file
# unmodified in the baseline positive fixture.
testDir="$w/go/src/math/bits"
rm "$testDir"/{bits_test.go,example_math_test.go,example_test.go}
for n in bits.go bits_errors.go bits_tables.go export_test.go; do cmp "$testDir/$n" "$gr/src/math/bits/$n"; done
install_test() {
 # Atomic leaf replacement cannot follow a copied test-file symlink.
 cp -- "$1" "$w/staged-test.go"
 mv -T -- "$w/staged-test.go" "$testDir/$2"
}
case_tests() {
 local f=$1
 install_test "$d/oracle/rebuilt-fmt/$f.go.in" pilot_test.go
 (cd "$testDir"; GOROOT="$w/go" go test -p 1 -count=1 -buildvcs=false -run '^Example$' -v .) >"$w/$f-go.log"
 grep -Fq -- '--- PASS: Example' "$w/$f-go.log"
}
generate() {
 local name=$1
 GOROOT="$w/go" "$compiler" translate --source "$w/go/src" --package ./math/bits --stock-stdlib --tests include --postprocess none --out "$w/$name"
}
case_tests example_test
generate native
generate repeated
diff -rq "$w/native" "$w/repeated"
test -f "$w/native/src/ported/math/bits/pilot_test.rs"
if find "$w/native/src/ported" -path '*/fmt/*' | grep .; then exit 1; fi

mkdir "$w/tools" "$w/home" "$w/home/tmp"
sys=$(rustc --print sysroot)/bin
for n in cargo rustc rustdoc; do ln -s "$sys/$n" "$w/tools/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/tools/$n"; done
if PATH="$w/tools" command -v go; then exit 1; fi
native() {
 local crate=$1 count=$2
 for profile in debug release; do
  opts=(); if [[ "$profile" == release ]]; then opts=(--release); fi
  (cd "$w/$crate"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 \
    "$w/tools/cargo" test --offline --locked --lib "${opts[@]}") >"$w/$profile-$crate.log" 2>&1
  grep -Fq "$count passed; 0 failed; 0 ignored" "$w/$profile-$crate.log"
 done
}
native native 1

# Replay one complete unchanged original source file. The other two
# external files are not selected; do not count their roots.
rm "$testDir/pilot_test.go"
install_test "$gr/src/math/bits/example_test.go" example_test.go
cmp "$gr/src/math/bits/example_test.go" "$testDir/example_test.go"
printf '%s  %s\n' '6f024308f9fc3de0cb64e92f2e409700a36efd55afb2640153b848b052705111' "$testDir/example_test.go" | sha256sum -c
(cd "$testDir"; GOROOT="$w/go" go test -p 1 -count=1 -buildvcs=false -run '^Example' -v .) >"$w/official-go.log"
test "$(grep -c -- '^--- PASS: Example' "$w/official-go.log")" = 28
generate original
if [[ -d "$d/generated/go-stock-math-bits-examples" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-math-bits-examples" "$w/original"
fi
test -f "$w/original/src/ported/math/bits/example_test.rs"
test "$(grep -c '^fn g_Example' "$w/original/src/ported/math/bits/example_test.rs")" = 28
if find "$w/original/src/ported" -path '*/fmt/*' | grep .; then exit 1; fi
for name in bits bits_errors bits_tables; do
 cmp "$d/generated/go-stock-math-bits/src/ported/math/bits/$name.rs" "$w/original/src/ported/math/bits/$name.rs"
done
if [[ -n ${REBUILT_FMT_ARCHIVE:-} ]]; then
 mkdir -p "$REBUILT_FMT_ARCHIVE/generated-rust"
 cp -a "$w/original/." "$REBUILT_FMT_ARCHIVE/generated-rust/"
fi
native original 28
rm "$testDir/example_test.go"

for n in result_test printf_test negative_binary_test; do
 case_tests "$n"
 if generate "$n" >"$w/$n.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/$n"
 grep -Fq 'only direct Example fmt.Println (one built-in scalar) or fmt.Printf (scoped %b/%d integers) statements are supported' "$w/$n.log"
done

# Same Go graph and the same direct fmt files, but a changed transitive
# writer. Verify that Go really emits different text before checking refusal.
cmp "$gr/src/os/file.go" "$w/go/src/os/file.go"
install_test "$d/oracle/rebuilt-fmt/example_test.go.in" pilot_test.go
(cd "$testDir"; GOROOT="$w/go" go list -buildvcs=false -deps -json -test .) >"$w/transitive-original-graph.json"
python3 -E - "$w/go/src/os/file.go" "$w/replacement-os" <<'PYSOURCE'
from pathlib import Path
import sys
old, staged = map(Path, sys.argv[1:])
data = old.read_bytes()
signature = b"func (f *File) Write(b []byte) (n int, err error) {\n"
assert data.count(signature) == 1
guard = b'\tif f == Stdout && string(b) == "2\\n" { b = []byte("3\\n") }\n'
staged.write_bytes(data.replace(signature, signature + guard))
PYSOURCE
mv -T -- "$w/replacement-os" "$w/go/src/os/file.go"
(cd "$testDir"; GOROOT="$w/go" go list -buildvcs=false -deps -json -test .) >"$w/transitive-mutant-graph.json"
python3 -E - "$w/transitive-original-graph.json" "$w/transitive-mutant-graph.json" <<'PYGRAPH'
import json, sys
from pathlib import Path
keys = ('Name','ForTest','Imports','ImportMap','GoFiles','CgoFiles','SFiles','HFiles','EmbedFiles')
def graph(path):
    dec, text, rows = json.JSONDecoder(), Path(path).read_text().lstrip(), {}
    while text:
        row, end = dec.raw_decode(text)
        rows[row['ImportPath']] = tuple(row.get(k) for k in keys)
        text = text[end:].lstrip()
    return rows
assert graph(sys.argv[1]) == graph(sys.argv[2])
PYGRAPH
if (cd "$testDir"; GOROOT="$w/go" go test -p 1 -count=1 -buildvcs=false -run '^Example$' -v .) >"$w/transitive-go.log" 2>&1; then exit 1; fi
grep -Fxq -- 'got:' "$w/transitive-go.log"
grep -Fxq -- '3' "$w/transitive-go.log"
grep -Fxq -- 'want:' "$w/transitive-go.log"
grep -Fxq -- '2' "$w/transitive-go.log"
if generate altered-transitive >"$w/altered-transitive.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/altered-transitive"
grep -Fq 'active fmt dependency sources differ from the pinned stock closure' "$w/altered-transitive.log"
cp "$gr/src/os/file.go" "$w/replacement-os"
mv -T -- "$w/replacement-os" "$w/go/src/os/file.go"
cmp "$gr/src/os/file.go" "$w/go/src/os/file.go"

cmp "$gr/src/fmt/doc.go" "$w/go/src/fmt/doc.go"
# Replace only the scratch file atomically.
{ cat "$w/go/src/fmt/doc.go"; printf '\n// Mutated adapter source identity.\n'; } >"$w/replacement"
mv -T -- "$w/replacement" "$w/go/src/fmt/doc.go"
case_tests example_test
if generate altered >"$w/altered.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/altered"
grep -Fq 'active fmt dependency sources differ from the pinned stock closure' "$w/altered.log"
test "$(sha256sum "$gr/src/fmt/doc.go" | cut -d' ' -f1)" = '400732eb804a960f2c1bdfbd88a5cb183e11e7a46bbb44f2b0784d0b1b171a05'
if [[ -n ${REBUILT_FMT_ARCHIVE:-} ]]; then
 mkdir -p "$REBUILT_FMT_ARCHIVE/receipts"
 cp "$w/"*.log "$w/"transitive-*-graph.json "$REBUILT_FMT_ARCHIVE/receipts/"
 cp "$gr/src/math/bits/example_test.go" "$REBUILT_FMT_ARCHIVE/"
fi
echo 'PASS: exact rebuilt fmt owner import, 28 unchanged original Examples and independent control in both Go-free modes, full include mode requires explicit benchmark replay'
