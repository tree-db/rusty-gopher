#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
src=$(cd "${1:-$d/upstream/go-http-ascii}" && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
for f in print.go print_test.go; do
 cmp "$src/$f" "$(go env GOROOT)/src/net/http/internal/ascii/$f"
done
(cd "$src"; test "$(git hash-object print.go)" = 98dbf4e3d2d56e69d2fcf11300aff85cf26ca202
test "$(git hash-object print_test.go)" = 0b7767ca331811813fd9729b25c6685d950e4e49)
mkdir -p "$w/go/selected" "$w/go/cmd/probe" "$w/tools" "$w/home" "$w/home/tmp"
printf 'module example.org/http-ascii-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$src/"{print.go,print_test.go} "$w/go/selected/"
cp "$d/oracle/http-ascii/probe.go.in" "$w/go/cmd/probe/main.go"
go_flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go test "${go_flags[@]}" -count=1 -v ./selected) >"$w/go-original"
test "$(grep -c '^--- PASS: Test' "$w/go-original")" -eq 2
test "$(grep -c '^    --- PASS: Test' "$w/go-original")" -eq 11
(cd "$w/go"; go build "${go_flags[@]}" -o "$w/native-go" ./cmd/probe)
"$w/native-go" >"$w/expected" 2>"$w/go-count"
test "$(cat "$w/go-count")" = 'rows 1116429'
compiler=${HTTP_ASCII_COMPILER:-"$w/gopher"}
if [[ -z ${HTTP_ASCII_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for dest in rust repeat; do
 "$compiler" translate --source "$w/go" --package ./selected --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$dest"
done
diff -rq "$w/rust" "$w/repeat"
test -f "$w/rust/src/ported/selected/print_test.rs"
group=$(sed -n 's/^.* pub mod \(p_[0-9a-f]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$group"
mkdir "$w/rust/src/bin"
sed "s/::MODULE::/::$group::/" "$d/oracle/http-ascii/probe.rs.in" >"$w/rust/src/bin/oracle.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
  CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 flags=()
 if [[ "$mode" == release ]]; then flags+=(--release); fi
 native test --offline --locked --lib "${flags[@]}" >"$w/$mode.out"
 grep -Fq '2 passed; 0 failed' "$w/$mode.out"
 native run --offline --locked --quiet --bin oracle "${flags[@]}" >"$w/actual" 2>"$w/rust-count"
 test "$(cat "$w/rust-count")" = 'rows 1116429'
 cmp "$w/expected" "$w/actual"
done
runtime="$w/rust/src/go_subtest.rs"
cp "$runtime" "$w/uninstrumented"
python3 - "$runtime" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
old="    let failed = Cell::new(false);"
assert s.count(old)==1
p.write_text(s.replace(old,'    println!("VISIT {}", name);\n'+old))
PY
native test --offline --locked --lib -- --nocapture --test-threads=1 >"$w/visited"
test "$(grep -c 'VISIT ' "$w/visited")" -eq 11
cp "$w/uninstrumented" "$runtime"
python3 - "$w/rust/src/ported/selected/print.rs" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
start=s.index("pub fn g_lower(");end=s.index("pub fn",start+4)
f=s[start:end]
assert f.count("(32u8)")==1
p.write_text(s[:start]+f.replace("(32u8)","(31u8)")+s[end:])
PY
if native test --offline --locked --lib g_TestEqualFold >"$w/mutant" 2>&1; then
 echo "wrong ASCII fold survived the original test" >&2; exit 1
fi
grep -Fq 'AsciiEqualFold("CHUNKED","chunked"): got false want true' "$w/mutant"
echo 'PASS: both original files and tests, 11 visited callbacks, 1,116,429 exact rows per Rust profile; original EqualFold mutant caught'
