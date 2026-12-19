#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOAMD64=v1
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
src=$(go env GOROOT)/src
(
 cd "$src"
 cat <<'SUM' | sha256sum -c
99a0adb219f3bc15ebfb5cdb259be09d2bc9a77a4d860ca9bbf83cb4ce70b967  go/version/version.go
0fdb241d95179947273ac11a7b48bfc8e3aaac3e4142f2105823192a53a33a31  go/version/version_test.go
676d41a053ac52e7dbb95c0a6581d17ffe98a1b170f7e826b1a2c2e746186ba5  internal/gover/gover.go
SUM
)
(cd "$d/upstream/go-version"; sha256sum -c SHA256SUMS)
for f in version.go version_test.go; do
 cmp "$src/go/version/$f" "$d/upstream/go-version/$f"
done
cmp "$src/internal/gover/gover.go" "$d/upstream/go-gover/gover.go"
go_flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
go test "${go_flags[@]}" -count=1 -v go/version >"$w/go-tests"
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 3
go build "${go_flags[@]}" -o "$w/go-oracle" "$d/oracle/go-version/probe.go"
test "$(python3 "$d/oracle/go-version/input.py" "$w/input")" = 11448
"$w/go-oracle" <"$w/input" >"$w/expected"

compiler=${GO_VERSION_COMPILER:-"$w/gopher"}
if [[ -z ${GO_VERSION_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
translate() {
 "$compiler" translate --source "$src" --package ./go/version --stock-stdlib --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none "$@"
}
for target in rust repeat; do
 translate --stdlib-dependency internal/gover --out "$w/$target"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq --exclude=target "$d/generated/go-version" "$w/rust"
python3 - "$w/rust" <<'PY'
import json,pathlib,sys
root=pathlib.Path(sys.argv[1])
assert json.loads((root/"go2rust-stock-stdlib.json").read_text())=={"go":"go1.26.3","packages":["go/version","internal/gover"]}
m=json.loads((root/"go2rust-manifest.json").read_text())
assert {(x["go"],x["role"]) for x in m["files"]}=={
    ("go/version/version.go","production"),("go/version/version_test.go","test"),("internal/gover/gover.go","production")}
PY
if translate --out "$w/missing" >"$w/refusal" 2>&1; then exit 1; fi
grep -Fq 'unsupported import internal/gover' "$w/refusal"
test ! -e "$w/missing"
if translate --stdlib-dependency internal/gover --stdlib-dependency errors --out "$w/unreachable" >"$w/refusal" 2>&1; then exit 1; fi
grep -Fq 'explicit standard dependency is not reachable: errors' "$w/refusal"
test ! -e "$w/unreachable"
if translate --stdlib-dependency internal/gover --stdlib-dependency internal/gover --out "$w/duplicate" >"$w/refusal" 2>&1; then exit 1; fi
grep -Fq 'duplicate explicit standard library package' "$w/refusal"
test ! -e "$w/duplicate"

# The explicit stock graph cannot be redirected into an ordinary module.
mkdir -p "$w/local/go/version"
printf 'module example.org/local-version\ngo 1.26.0\n' >"$w/local/go.mod"
if "$compiler" translate --source "$w/local" --stock-stdlib --package ./go/version --out "$w/foreign" >"$w/refusal" 2>&1; then exit 1; fi
grep -Fq 'source must be precisely the selected GOROOT/src directory' "$w/refusal"
test ! -e "$w/foreign"

# An actual call in a slice bound can run before its sibling arithmetic
# trap in Go. Do not let the new adapter silently reverse that order.
cat >"$w/local/go/version/main.go" <<'GO'
package main
import ("fmt";"strings")
func marker() int { fmt.Println("MARKER"); return 0 }
func probe(divisor int) {
 _,_,_ = strings.Cut("", "AB"[1/divisor+marker():])
}
func main() { probe(0) }
GO
(cd "$w/local"; go build "${go_flags[@]}" -o "$w/order-probe" ./go/version)
if "$w/order-probe" >"$w/call-before-bounds" 2>&1; then exit 1; fi
grep -Fxq MARKER "$w/call-before-bounds"
if "$compiler" translate --source "$w/local" --package ./go/version --out "$w/order" >"$w/refusal" 2>&1; then exit 1; fi
grep -Fq 'string adapter arguments mix calls with potentially trapping operands' "$w/refusal"
test ! -e "$w/order"

mkdir "$w/rust/src/bin" "$w/tools" "$w/home" "$w/home/tmp"
cp "$d/oracle/go-version/probe.rs" "$w/rust/src/bin/oracle.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=(); if [[ "$mode" == release ]]; then flags+=(--release); fi
 native test --offline --locked --lib "${flags[@]}" >"$w/$mode.out"
 grep -Fq '3 passed; 0 failed' "$w/$mode.out"
 native run --offline --locked --quiet --bin oracle "${flags[@]}" <"$w/input" >"$w/result"
 cmp "$w/expected" "$w/result"
done
f="$w/rust/src/ported/go/version/version_test.rs"
cp "$f" "$w/version-clean"
python3 - "$f" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
old="let mut g_tt = _grvalue;"
assert s.count(old)==3
p.write_text(s.replace(old,old+'\nprintln!("VISIT {}", g_name);'))
PY
native test --offline --locked --lib -- --nocapture --test-threads=1 >"$w/visits"
test "$(grep -c 'VISIT Compare' "$w/visits")" -eq 29
test "$(grep -c 'VISIT Lang' "$w/visits")" -eq 7
test "$(grep -c 'VISIT IsValid' "$w/visits")" -eq 16
cp "$w/version-clean" "$f"
python3 - "$w/rust/src/go_std.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
old="match byte_window_index(src.bytes(), sep.bytes()) {"
assert s.count(old)==1
p.write_text(s.replace(old,"match None::<usize> {"))
PY
if native test --offline --locked --lib g_TestCompare >"$w/mutant" 2>&1; then
 echo "ignoring the toolchain suffix survived the original test" >&2; exit 1
fi
grep -Fq 'go1.20.0-bigcorp' "$w/mutant"
echo 'PASS: unchanged go/version originals, 52 original table rows, 11,448 exact independent records/profile, Cut fault and stock graph refusals'
