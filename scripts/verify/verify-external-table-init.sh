#!/usr/bin/env bash
# Usage: [EXTERNAL_INIT_COMPILER=/path/to/go2rust] ./verify-external-table-init.sh [pre-change-go2rust]
# Set EXTERNAL_INIT_OLD_REVIEW to the affected first initializer compiler to reproduce both review failures.
# Set EXTERNAL_INIT_OLD_REPEAT for the old Repeat expansion comparison,
# EXTERNAL_INIT_OLD_INDEX for the historical slice-shadow failure, and
# EXTERNAL_INIT_OLD_CONCAT for the previous cumulative-copy misses.
set -euo pipefail
if [[ $- == *x* && -z ${BASH_XTRACEFD:-} ]]; then
 exec {trace_fd}>&2
 BASH_XTRACEFD=$trace_fd
fi
d=$(cd "$(dirname "$0")/../.." && pwd -P)
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath -e -- "$old"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w"/{go-home,tools,native-home,tmp,results}
export HOME="$w/go-home" XDG_CONFIG_HOME="$w/go-home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
go telemetry off
c=${EXTERNAL_INIT_COMPILER:-"$w/gopher"}
if [[ -z ${EXTERNAL_INIT_COMPILER:-} ]]; then
 (cd "$d"; GOGC=25 GOMEMLIMIT=550MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$c" .)
fi
c=$(realpath -e -- "$c")
cp -R "$d/fixtures/external-table-init" "$w/original"
source_dir="$w/original"
translate() {
 local cmd=$1 out=$2 src=$3; shift 3
 "$cmd" translate --source "$src" --package ./sample --tests unit-examples --out "$out" --postprocess none "$@"
}
refuse() {
 local cmd=$1 mode=$2 src=$3 detail=$4 rc=0
 translate "$cmd" "$w/$mode" "$src" >"$w/results/$mode" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$mode" || -L "$w/$mode" ]] || ! grep -Fq -- "$detail" "$w/results/$mode"; then
  cat "$w/results/$mode" >&2
  echo "Expected atomic refusal ($mode), got $rc" >&2
  return 1
 fi
}
if [[ -n "$old" ]]; then
 refuse "$old" prior "$source_dir" 'external test init is not lowered'
fi
(cd "$source_dir"; go test -p 1 -buildvcs=false -count=1 -v ./sample) >"$w/results/go"
for n in TestTableContent TestOtherFixture ExampleByteLength; do
 grep -Fq -- "--- PASS: $n " "$w/results/go"
done
translate "$c" "$w/rust" "$source_dir"
translate "$c" "$w/repeated" "$source_dir"
diff -rq "$w/rust" "$w/repeated"

python3 -E - "$w" <<'PY'
import hashlib,json,pathlib,sys
w=pathlib.Path(sys.argv[1]); r=w/'rust'; g=w/'original'
m=json.loads((r/'go2rust-manifest.json').read_text())
assert len(m['files'])==3,m
assert {(f['go'],f['role']) for f in m['files']}=={
 ('sample/sample.go','production'),('sample/fixtures_test.go','test'),('sample/verify_test.go','test')
},m
for row in m['files']:
 assert row['sha256']==hashlib.sha256((g/row['go']).read_bytes()).hexdigest(),row
 assert row['rust']=='src/ported/'+row['go'].removesuffix('.go')+'.rs',row
 assert (r/row['rust']).is_file(),row
s=(r/'src/ported/sample/fixtures_test.rs').read_text()
assert s.count('Original Go init lowered as a certified immutable fixture')==2
assert 'with_capacity(305)' in s and 'with_capacity(2)' in s
assert 'fn g_init(' not in s
roots=json.loads((r/'go2rust-test-selection.json').read_text())['roots']
assert {x['name'] for x in roots if x['selected']}=={'TestTableContent','TestOtherFixture','ExampleByteLength'},roots
assert not list(r.rglob('*.go'))
PY

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo 'Go unexpectedly available on the native Rust PATH' >&2
 exit 1
fi
native() {
 (cd -- "$w/rust" || exit 1; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args=(--release)
 native test --offline --locked "${args[@]}" >"$w/results/$mode" 2>&1 || { cat "$w/results/$mode" >&2; exit 1; }
 grep -Fq 'test result: ok. 3 passed; 0 failed; 0 ignored' "$w/results/$mode"
 for n in TestTableContent TestOtherFixture ExampleByteLength; do
  grep -Fq "::g_$n ... ok" "$w/results/$mode"
 done
done

for mode in effect repeat-negative repeat-budget row-budget index-alias index-mutable observed-before-init short-circuit-call cross-init shadow-append exposed-cap cross-file-seed; do
 cp -R "$source_dir" "$w/probe"
 detail='external test init is not lowered'
 case "$mode" in
  effect)
   printf '\nfunc init() { println("init effect was reached") }\n' >>"$w/probe/sample/fixtures_test.go"
   ;;
  repeat-negative)
   sed -i 's/Repeat("\\xc3\\x00", i)/Repeat("\\xc3\\x00", i-1)/' "$w/probe/sample/fixtures_test.go"
   detail='appended rows must be total'
   ;;
  repeat-budget)
   sed -i 's/Repeat("!", 2)/Repeat("!", 2000000)/' "$w/probe/sample/fixtures_test.go"
   detail='appended rows must be total'
   ;;
  row-budget)
   sed -i 's/range 101/range 2000/' "$w/probe/sample/fixtures_test.go"
   detail='fixture row or string byte budget exceeded'
   ;;
  index-alias)
   # Exercise aliasing, mutation and capacity observation in selected roots.
   # Unreferenced helpers are outside the original test closure.
   printf '\nfunc TestAliasTable(t *testing.T){ copy := table; copy[0].tag = 99 }\n' >>"$w/probe/sample/verify_test.go"
   detail='table may only be ranged or read by builtin len'
   ;;
  index-mutable)
   printf '\nfunc TestMutateTable(t *testing.T){ table[0].ok = false }\n' >>"$w/probe/sample/verify_test.go"
   detail='table may only be ranged or read by builtin len'
   ;;
  observed-before-init)
   cat >>"$w/probe/sample/verify_test.go" <<'GO'
var beforeInit = preInitLength()
func preInitLength() int { return len(table) }
func TestEarlyObservation(t *testing.T) {
 if beforeInit != 2 || len(table) != 305 { t.Fatal("early fixture observation") }
}
GO
   detail='unproved package initializer call could observe the pre-init fixture'
   ;;
  short-circuit-call)
   sed -i 's/tick: i, ok: true/tick: i, ok: isReady()/' "$w/probe/sample/fixtures_test.go"
   printf '\nfunc isReady() bool { println("row effect"); return true }\n' >>"$w/probe/sample/fixtures_test.go"
   detail='appended rows must be total'
   ;;
  cross-init)
   printf '\nfunc init() { for range 2 { table = append(table, record{}) } }\n' >>"$w/probe/sample/fixtures_test.go"
   detail='table may only be ranged or read by builtin len'
   ;;
  shadow-append)
   printf '\nfunc append(s []record, _ ...record) []record { return s }\n' >>"$w/probe/sample/fixtures_test.go"
   detail='want direct builtin append'
   ;;
  exposed-cap)
   printf '\nfunc TestObservedCap(t *testing.T){ _ = cap(table) }\n' >>"$w/probe/sample/verify_test.go"
   detail='table may only be ranged or read by builtin len'
   ;;
  cross-file-seed)
   {
    printf 'package sample_test\n'
    sed -n '/^var table = /,/^}/p' "$w/probe/sample/fixtures_test.go"
   } >"$w/probe/sample/moved_test.go"
   sed -i '/^var table = /,/^}/d' "$w/probe/sample/fixtures_test.go"
   detail='literal in the same test file'
   ;;
 esac
 (cd "$w/probe"; go test -p 1 -c -buildvcs=false -o "$w/original-probe" ./sample)
 case "$mode" in
  effect)
   "$w/original-probe" -test.run '^$' >"$w/results/run-$mode" 2>&1
   grep -Fq 'init effect was reached' "$w/results/run-$mode"
   ;;
  repeat-negative)
   if "$w/original-probe" -test.run '^$' >"$w/results/run-$mode" 2>&1; then exit 1; fi
   grep -Fq 'strings: negative Repeat count' "$w/results/run-$mode"
   ;;
  observed-before-init)
   "$w/original-probe" -test.run '^TestEarlyObservation$' -test.v >"$w/results/run-$mode" 2>&1
   grep -Fq -- '--- PASS: TestEarlyObservation' "$w/results/run-$mode"
   ;;
 esac
 refuse "$c" "negative-$mode" "$w/probe" "$detail"
 rm -rf "$w/probe"
done
bash "$d/scripts/verify/verify-external-table-init-inline.sh" "$c" "${EXTERNAL_INIT_OLD_REVIEW:-}"
bash "$d/scripts/verify/verify-external-table-init-repeat.sh" "$c" "${EXTERNAL_INIT_OLD_REPEAT:-}" "${EXTERNAL_INIT_OLD_INDEX:-${EXTERNAL_INIT_OLD_REVIEW:-}}" "${EXTERNAL_INIT_OLD_CONCAT:-}"
echo 'PASS: 307 bounded initialized rows, 2 original fixture units and 1 example in Go and Go-free Rust debug/release, exact file mapping, 12 Go-valid atomic negatives'
