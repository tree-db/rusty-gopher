#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
g="$w/go"; mkdir -p "$g"/{core,oracle} "$w/tools" "$w/home/tmp"
printf 'module example.org/ext-bench\ngo 1.26.0\n' >"$g/go.mod"
cat >"$g/core/core.go" <<'GO'
package core
func Public(i uint32) uint32 { return i*2 + private() }
func private() uint32 {return 1}
GO
cat >"$g/oracle/oracle.go" <<'GO'
package oracle
func Expected(i uint32) uint32 {return i+i+1}
GO
cat >"$g/core/public_test.go" <<'GO'
package core_test
import ("testing";"example.org/ext-bench/core";"example.org/ext-bench/oracle")
func TestPublic(t *testing.T) {
 if got,want:=core.Public(17),oracle.Expected(17);got!=want { t.Fatalf("got %x; want %x",got,want) }
}
func Benchmark_Public(b *testing.B) {
 b.ResetTimer()
 steps:=0
 for i:=0;i<b.N;i++ {
    if core.Public(uint32(i))!=oracle.Expected(uint32(i)){b.Fatal("operator mismatch")}
    steps++
 }
 if steps!=b.N {b.Fatal("iteration mismatch")}
}
func Benchmark_Count(b *testing.B) {
 visits:=0
 for i:=0;i<b.N;i++{visits++}
 if visits!=b.N {b.Fatal("count mismatch")}
}
GO
compiler=${EXTERNAL_BENCH_COMPILER:-"$w/gopher"}
if [[ -z ${EXTERNAL_BENCH_COMPILER:-} ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
translate() { "$compiler" translate --source "$g" --package ./core --tests include --postprocess none "$@"; }
go_test(){ (cd "$g";go test -p 1 -buildvcs=false -count=1 "$@" ./core); }
refuse() {
 tag=$1; expected=$2; shift 2
 if translate --out "$w/$tag" "$@" >"$w/$tag.log" 2>&1;then exit 1;else test "$?" -eq 2;fi
 grep -Fq "$expected" "$w/$tag.log" || { cat "$w/$tag.log";exit 1; }
 test ! -e "$w/$tag"
}
go_test -v >"$w/go-units"
grep -Fq -- '--- PASS: TestPublic' "$w/go-units"
go_test -run '^$' -bench '^Benchmark_' -benchtime=7x >"$w/go-bench"
awk '/^Benchmark_/ { sub(/-[0-9]+$/, "", $1); print $1,$2 }' "$w/go-bench" |
 LC_ALL=C sort | cmp - <(printf 'Benchmark_Count 7\nBenchmark_Public 7\n')
refuse noopt 'external benchmark requires explicit --bench-replay: Benchmark_Public'
for o in rust repeat;do translate --bench-replay 7 --out "$w/$o";done
diff -rq "$w/rust" "$w/repeat"
python3 - "$w/rust" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
m=json.loads((p/'go2rust-manifest.json').read_text())
roles={x["go"]:x["role"] for x in m["files"]}
assert roles=={"core/core.go":"production","core/public_test.go":"test","oracle/oracle.go":"production"},roles
assert m["test_only_packages"]==["example.org/ext-bench/core_test [example.org/ext-bench/core.test]","example.org/ext-bench/oracle"]
b=json.loads((p/'go2rust-benchmark-replay.json').read_text())
assert b['iterations']==7 and len(b['roots'])==2
assert {r['name']:r['reset_timer_markers'] for r in b['roots']}=={
 'Benchmark_Public':1,'Benchmark_Count':0}
assert all(r['go']=='core/public_test.go' and
 r['package']=='example.org/ext-bench/core_test [example.org/ext-bench/core.test]' and
 r['rust_test'].endswith('::g_'+r['name']) for r in b['roots'])
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
native() { (cd "$w/$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"); }
for profile in debug release;do
 flags=(); if [[ "$profile" = release ]]; then flags+=(--release);fi
 native rust test --offline --locked --lib "${flags[@]}" >"$w/$profile.units"
 grep -Fq '1 passed; 0 failed; 2 ignored' "$w/$profile.units"
 native rust test --offline --locked --lib "${flags[@]}" -- --ignored --list >"$w/$profile.names"
 python3 - "$w/$profile.names" "$w/rust/go2rust-benchmark-replay.json" <<'PY'
from pathlib import Path
import json,sys
actual={r.removesuffix(': test') for r in Path(sys.argv[1]).read_text().splitlines() if r.endswith(': test')}
assert actual=={r['rust_test'] for r in json.loads(Path(sys.argv[2]).read_text())['roots']}
PY
 native rust test --offline --locked --lib "${flags[@]}" -- --ignored >"$w/$profile.workload"
 grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 1 filtered out' "$w/$profile.workload"
done
# Check scope with a deliberately noncompiling external module and test-only
# dependency. The library must still build, and only Cargo's test build fails.
for leaf in core/public_test oracle/oracle;do
 f="$w/repeat/src/ported/$leaf.rs"
 cp "$f" "$w/clean.rs"; printf '\ncompile_error!("external bench test-only poisoning");\n' >>"$f"
 native repeat build --offline --locked --lib
 if native repeat test --offline --locked --lib >"$w/poison" 2>&1;then exit 1;fi
 grep -Fq 'external bench test-only poisoning' "$w/poison"
 mv "$w/clean.rs" "$f"
done
cp "$g/core/public_test.go" "$w/clean.go"
# A valid Go benchmark outside the supported B API must refuse atomically.
printf '\nfunc Benchmark_Other(b *testing.B){b.SetBytes(1)}\n' >>"$g/core/public_test.go"
go_test -run '^$' >/dev/null
refuse more 'or direct read-only B.N, ResetTimer(), and Fatal(string)' --bench-replay 7
cp "$w/clean.go" "$g/core/public_test.go"
# The real separate-package Go visibility boundary remains unchanged.
sed -i 's/core.Public(17)/core.private()/' "$g/core/public_test.go"
refuse private 'private' --bench-replay 7
cp "$w/clean.go" "$g/core/public_test.go"
printf 'package core\nfunc VisibleForTest() uint32{return private()}\n' >"$g/core/export_test.go"
cat >>"$g/core/public_test.go" <<'GO'
func TestAugmented(t *testing.T) {
 if core.VisibleForTest()!=1 {t.Fatal("missing test-only library function")}
}
GO
go_test -v >"$w/augmented-go"
grep -Fq -- '--- PASS: TestAugmented' "$w/augmented-go"
translate --bench-replay 7 --out "$w/augmented"
for profile in debug release;do
 flags=(); if [[ "$profile" = release ]]; then flags+=(--release);fi
 native augmented test --offline --locked --lib "${flags[@]}" >"$w/$profile.augmented"
 grep -Fq '::g_TestAugmented ... ok' "$w/$profile.augmented"
 grep -Fq '2 passed; 0 failed; 2 ignored' "$w/$profile.augmented"
 native augmented test --offline --locked --lib "${flags[@]}" -- --ignored >"$w/$profile.augmented-workload"
 grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 2 filtered out' "$w/$profile.augmented-workload"
done
rm "$g/core/export_test.go"
cp "$w/clean.go" "$g/core/public_test.go"
# Unsigned hex is Go-compatible and observable on real failure in the two harnesses.
cat >>"$g/core/public_test.go" <<'GO'
func TestHex(t *testing.T){
 t.Fatalf("RG_HEX %x | %x!",uint32(0xfedcba98),uint64(0xffffffffffffffff))
}
GO
if go_test -run '^TestHex$' >"$w/hex-go" 2>&1;then exit 1;fi
translate --bench-replay 7 --out "$w/hex-rust"
if native hex-rust test --offline --locked --lib g_TestHex -- --nocapture >"$w/hex-native" 2>&1;then exit 1;fi
grep -o 'RG_HEX [^!]*!' "$w/hex-go" | cmp - <(grep -o 'RG_HEX [^!]*!' "$w/hex-native")
grep -Fq 'RG_HEX fedcba98 | ffffffffffffffff!' "$w/hex-native"
echo 'PASS: explicit external test and 2 fixed-count benchmark roots; exact 7 Go/Rust iterations, no timing; original separate visibility, test-only dependencies and fail-closed API checks'
