#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
gr=$(go env GOROOT)
heap=go1.26.3-linux-amd64-v1-heap
o="$d/oracle/stock-path"
(
 cd "$gr/src"
 printf '%s\n' \
  '0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959  path/match.go' \
  '0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c  path/path.go' \
  '5ce72aa4b38bff290034cb14afb43f2f4d213b71aebaa5f23eb5888fe8003ef0  path/match_test.go' \
  'd3c7f291142cfa966055df68b5d55950adca0572f9dc3814b5e8f1b7cf8c43d5  path/path_test.go' \
  '0bd713d2717fecbbeabc8996711cdc7675d39c5e0cf8be1fff1302616e6d7594  path/example_test.go' | sha256sum -c
 go test -p 1 -count=1 -buildvcs=false -v path
) >"$w/official-go.log"
test "$(grep -c '^--- PASS:' "$w/official-go.log")" = 17
(cd "$gr/src"; go list -deps -export -test -buildvcs=false -json path) >"$w/path-test-graph.json"
for r in rust repeated; do
 "$compiler" translate --source "$gr/src" --package ./path --stock-stdlib --tests omit \
   --append-profile "$heap" --postprocess none --out "$w/$r"
done
diff -rq "$w/rust" "$w/repeated"
if [[ -d "$d/generated/go-stock-path" ]]; then
 diff -rq --exclude=target "$d/generated/go-stock-path" "$w/rust"
fi
python3 - "$gr/src" "$w/rust" <<'PY'
import hashlib,json,re,sys
from pathlib import Path
g,r=map(Path,sys.argv[1:])
man=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go'] for x in man['files']} == {'path/match.go','path/path.go'}
public=set()
for f in man['files']:
    go=(g/f['go']).read_bytes()
    assert f['package']=='path' and f['role']=='production'
    assert hashlib.sha256(go).hexdigest()==f['sha256']
    assert f['rust']=='src/ported/'+f['go'][:-3]+'.rs'
    names=set(re.findall(rb'^func ([A-Z]\w*)\(',go,re.M))
    target=(r/f['rust']).read_bytes()
    assert set(re.findall(rb'^pub fn g_([A-Z]\w*)\(',target,re.M))==names
    public |= names
assert public==set(b'Match Clean Split Join Ext Base IsAbs Dir'.split())
assert not list(r.rglob('*.go'))
assert json.loads((r/'go2rust-append-profile.json').read_text())['profile']=='go1.26.3-linux-amd64-v1-heap'
supported=json.loads((r/'go2rust-stdlib-adapters.json').read_text())['provided']
assert {'internal/bytealg.IndexByteString','internal/bytealg.LastIndexByteString','unicode/utf8.DecodeRuneInString'}<=set(supported)
PY

# Record exact original-test diagnostics rather than silently report them
# as native. This may advance independently as external tests evolve.
for mode in include unit bench; do
 args=(--tests include)
 if [[ "$mode" == unit ]]; then args=(--tests unit --test-file match_test.go)
 elif [[ "$mode" == bench ]]; then args+=(--bench-replay 4)
 fi
 if "$compiler" translate --source "$gr/src" --package ./path --stock-stdlib "${args[@]}" \
  --append-profile "$heap" --postprocess none --out "$w/original-$mode" >"$w/original-$mode.log" 2>&1; then
   echo "Original path $mode translated; qualify its tests separately before making a coverage claim."
   test -f "$w/original-$mode/go2rust-manifest.json"
 else
   test "$?" = 2
   test ! -e "$w/original-$mode"
 fi
 cat "$w/original-$mode.log"
done

cp "$o/original_tables.go.in" "$w/original_tables.go"
cp "$o/probe.go.in" "$w/probe.go"
(cd "$gr/src"; go run "$w/original_tables.go" "$gr/src/path" "$w/original-tape" "$w/original-expected") >"$w/original-counters"
grep -Fxq 'official table rows 145' "$w/original-counters"
test "$(python3 "$o/cases.py" "$w/original-tape" "$w/original-expected" "$w/tape" "$w/masked-expected" "$w/counts.json")" = 18461
(cd "$gr/src"; go build -p 1 -buildvcs=false -o "$w/go-probe" "$w/probe.go")
(cd "$gr/src"; go build -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-probe-heap" "$w/probe.go")
"$w/go-probe" <"$w/tape" >"$w/go-result"
"$w/go-probe-heap" <"$w/tape" >"$w/go-heap-result"
cmp "$w/go-result" "$w/go-heap-result"
"$w/go-probe" external-set >"$w/go-external-set.out"
test "$(cat "$w/go-external-set.out")" = 'false true false'
printf '%s  %s\n' '4829b3f396f5b740cddf2d2e6a44fa0ca45c7f42b78c7913b5aa2ebf8a122cff' "$w/go-result" | sha256sum -c
python3 - "$w/go-result" "$w/masked-expected" "$w/tape" <<'PY'
from itertools import zip_longest
from pathlib import Path
import sys
files=[Path(p).read_text().splitlines() for p in sys.argv[1:]]
assert sum(row!='?' for row in files[1])==14261
for i,(go,want,call) in enumerate(zip_longest(*files),1):
    assert go is not None and want is not None and call is not None,(i,go,want,call)
    assert want=='?' or go==want,(i,call,go,want)
PY

# Independently reach the public adapter without using stock Path or any
# other new capacity-checked feature. The smaller tests isolate the new
# admission's whole-graph capacity and sibling evaluation guards.
for n in utf8_only utf8_capacity_denied utf8_order_denied utf8_outer_order_denied utf8_shared; do
 mkdir "$w/$n"
 cp "$o/$n.go.in" "$w/$n/main.go"
 printf 'module example.org/utf8-cursor\n\ngo 1.26.0\n' >"$w/$n/go.mod"
done
(cd "$w/utf8_only"; go run -buildvcs=false .) >"$w/utf8-go.out"
printf '65533 0 1\n97 1 1\n233 2 1\n128512 4 1\n65533 1 1\n65533 1 1\n65533 1 1\n65533 1 1\n65533 1 1\n1114111 4 1\n' >"$w/wanted-utf8"
cmp "$w/utf8-go.out" "$w/wanted-utf8"
(cd "$w/utf8_shared"; go run -buildvcs=false .) >"$w/utf8-shared-go.out"
test "$(cat "$w/utf8-shared-go.out")" = '960 2 65533 1 128515 4 true'
"$compiler" translate --source "$w/utf8_shared" --postprocess none --out "$w/utf8-shared-rust"
test "$(grep -c '^pub struct Str' "$w/utf8-shared-rust/src/go_string.rs")" = 1
python3 - "$w/utf8-shared-rust/go2rust-stdlib-adapters.json" <<'META'
import json,sys
p=json.load(open(sys.argv[1]))["provided"]
assert p.count("strings.Cut")==p.count("unicode/utf8.DecodeRuneInString")==1
META
(cd "$w/utf8_capacity_denied"; go run -buildvcs=false .) >"$w/capacity-witness.out"
test "$(cat "$w/capacity-witness.out")" = '945 2 3 8 88'
for p in default heap; do
 flags=(); if [[ "$p" == heap ]]; then flags=(--append-profile "$heap"); fi
 if "$compiler" translate --source "$w/utf8_capacity_denied" --postprocess none --out "$w/capacity-$p" "${flags[@]}" >"$w/capacity-$p.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/capacity-$p"
 grep -Fq 'unmodeled slice capacity in a graph using byte-string cursor adapters' "$w/capacity-$p.log"
done
if (cd "$w/utf8_order_denied"; go run -buildvcs=false .) >"$w/order-witness.out" 2>&1; then exit 1; fi
if grep -Fxq 'before division' "$w/order-witness.out"; then exit 1; fi
grep -Fq 'integer divide by zero' "$w/order-witness.out"
if "$compiler" translate --source "$w/utf8_order_denied" --postprocess none --out "$w/order-denied" >"$w/order-denied.log" 2>&1; then exit 1; else test "$?" = 2; fi
test ! -e "$w/order-denied"
grep -Fq 'mixes calls with potentially trapping operands' "$w/order-denied.log"
if (cd "$w/utf8_outer_order_denied"; go run -buildvcs=false .) >"$w/outer-order-witness.out" 2>&1; then exit 1; fi
test "$(head -1 "$w/outer-order-witness.out")" = 'decoder reached'
grep -Fq 'integer divide by zero' "$w/outer-order-witness.out"
for p in default heap; do
 flags=(); if [[ "$p" == heap ]]; then flags=(--append-profile "$heap"); fi
 if "$compiler" translate --source "$w/utf8_outer_order_denied" --postprocess none --out "$w/outer-order-$p" "${flags[@]}" >"$w/outer-order-$p.log" 2>&1; then exit 1; else test "$?" = 2; fi
 test ! -e "$w/outer-order-$p"
 grep -Fq 'byte-string cursor graph mixes calls with potentially trapping operands' "$w/outer-order-$p.log"
done
"$compiler" translate --source "$w/utf8_only" --postprocess none --out "$w/utf8-rust"

if [[ -n ${STOCK_PATH_ARCHIVE:-} ]]; then
 mkdir -p "$STOCK_PATH_ARCHIVE/generated-rust"
 cp -a "$w/rust/." "$STOCK_PATH_ARCHIVE/generated-rust/"
fi
mkdir -p "$w/rust/src/bin" "$w/rust/tests" "$w/tools" "$w/home/tmp"
python3 - "$o" "$w/rust" <<'PY'
from pathlib import Path
import hashlib,sys
o,r=map(Path,sys.argv[1:])
path='p_'+hashlib.sha256(b'path').hexdigest()[:16]
for src,dst in [('probe.rs.in','src/bin/probe.rs'),('native_callers.rs.in','tests/native_callers.rs')]:
    (r/dst).write_text((o/src).read_text().replace('__PATH__',path))
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
rm -r "$w"/{utf8_only,utf8_capacity_denied,utf8_order_denied,utf8_outer_order_denied,utf8_shared,probe.go,original_tables.go}
native() {
 local crate=$1; shift
 (cd "$w/$crate"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for p in debug release; do
 flags=(); if [[ "$p" == release ]]; then flags+=(--release); fi
 native rust test --offline --locked --test native_callers "${flags[@]}" >"$w/native-tests-$p.log" 2>&1
 grep -Fq '3 passed; 0 failed; 0 ignored' "$w/native-tests-$p.log"
 native rust run --offline --locked --quiet --bin probe "${flags[@]}" <"$w/tape" >"$w/rust-$p.out"
 cmp "$w/go-result" "$w/rust-$p.out"
 native utf8-rust run --offline --locked --quiet "${flags[@]}" >"$w/utf8-rust-$p.out"
 cmp "$w/utf8-go.out" "$w/utf8-rust-$p.out"
 native utf8-shared-rust run --offline --locked --quiet "${flags[@]}" >"$w/utf8-shared-rust-$p.out"
 cmp "$w/utf8-shared-go.out" "$w/utf8-shared-rust-$p.out"
done
f="$w/rust/src/go_string_cursor.rs"
cp "$f" "$w/cursor-clean"
python3 - "$f" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
assert s.count('.rposition(')==1
p.write_text(s.replace('.rposition(','.position('))
PY
if native rust test --offline --locked --test native_callers malformed_bytes_and_roots_remain_raw >"$w/mutant.log" 2>&1; then exit 1; fi
grep -Fq 'assertion' "$w/mutant.log"
cp "$w/cursor-clean" "$f"

if [[ -n ${STOCK_PATH_ARCHIVE:-} ]]; then
 mkdir -p "$STOCK_PATH_ARCHIVE"/{receipts,native-caller-tests}
 cp "$w"/{official-go.log,path-test-graph.json,original-include.log,original-unit.log,original-bench.log,original-counters,original-tape,original-expected,tape,masked-expected,counts.json,go-result,go-heap-result,go-external-set.out,capacity-*.log,capacity-witness.out,order-witness.out,order-denied.log,outer-order-witness.out,outer-order-*.log,native-tests-debug.log,native-tests-release.log,rust-debug.out,rust-release.out,utf8-go.out,utf8-rust-debug.out,utf8-rust-release.out,utf8-shared-go.out,utf8-shared-rust-debug.out,utf8-shared-rust-release.out,mutant.log} "$STOCK_PATH_ARCHIVE/receipts/"
 cp "$w/rust/src/bin/probe.rs" "$w/rust/tests/native_callers.rs" "$STOCK_PATH_ARCHIVE/native-caller-tests/"
fi
echo 'PASS: complete unchanged stock Path production, 18,461 rows including 145 original table rows, 3 native caller tests per profile, isolated UTF-8 control and capacity/order refusals'
