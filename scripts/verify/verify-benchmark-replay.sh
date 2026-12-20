#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
source=$(cd "${1:-$d/upstream/go-varint-v007}" && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
(
 cd "$source"
 sha256sum -c "$d/upstream/go-varint-v007/SHA256SUMS"
 awk 'NF == 2 && $1 ~ /^[0-9a-f]+$/ {print $1,$2}' "$d/upstream/go-varint-v007/SOURCE" |
 while read -r hash file; do test "$(git hash-object "$file")" = "$hash"; done
)
mkdir -p "$w/go/cmd/probe" "$w/tools" "$w/home/tmp" "$w/scope"
cp "$source/"{go.mod,varint.go,varint_test.go} "$w/go/"
cp "$d/oracle/varint/probe.go.in" "$w/go/cmd/probe/main.go"
go_flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go test "${go_flags[@]}" -count=1 -v .) >"$w/go-tests"
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 9
(cd "$w/go"; go test "${go_flags[@]}" -count=1 -run '^$' \
 -bench '^Benchmark(Read|From)Uvarint$' -benchtime=7x .) >"$w/go-benches"
test "$(awk '/^Benchmark/ { print $1,$2 }' "$w/go-benches")" = $'BenchmarkReadUvarint 7\nBenchmarkFromUvarint 7'
(cd "$w/go"; go build "${go_flags[@]}" -o "$w/go-probe" ./cmd/probe)
python3 "$d/oracle/varint/input.py" "$w/tape"
"$w/go-probe" <"$w/tape" >"$w/native-go"
grep '^ROW ' "$w/native-go" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 8196

compiler=${VARINT_BENCH_COMPILER:-"$w/gopher"}
if [[ -z ${VARINT_BENCH_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
translate() {
 "$compiler" translate --postprocess none --append-profile go1.26.3-linux-amd64-v1-heap "$@"
}
refuse() {
 local tag="$1" pattern="$2"; shift 2
 if translate --out "$w/refused-$tag" "$@" >"$w/refused-$tag.log" 2>&1; then
  echo "unexpected successful translation: $tag" >&2; exit 1
 else
  test "$?" -eq 2
 fi
 test ! -e "$w/refused-$tag"
 grep -Fq "$pattern" "$w/refused-$tag.log" || { cat "$w/refused-$tag.log" >&2; exit 1; }
}
refuse missing 'original benchmark roots require explicit --bench-replay' --source "$w/go" --package .
grep -Fq 'BenchmarkReadUvarint' "$w/refused-missing.log"
grep -Fq 'BenchmarkFromUvarint' "$w/refused-missing.log"
refuse zero 'requires a positive iteration count' --source "$w/go" --package . --bench-replay 0
refuse implicit 'requires a positive iteration count' --source "$w/go" --bench-replay 7
refuse omit-option 'requires a positive iteration count' --source "$w/go" --package . --bench-replay 7 --tests omit
refuse unit-option 'requires a positive iteration count' --source "$w/go" --package . --bench-replay 7 --tests unit --test-file varint_test.go
for out in rust repeat; do
 translate --source "$w/go" --package . --tests include --bench-replay 7 --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq -x target "$d/generated/go-varint-v007" "$w/rust"
translate --source "$d/upstream/go-varint" --package . --tests include --out "$w/previous"
diff -rq -x target "$d/generated/go-varint" "$w/previous"
python3 - "$w/rust" <<'PY'
import json, sys
from pathlib import Path
p=Path(sys.argv[1])
m=json.loads((p/"go2rust-manifest.json").read_bytes())
assert {(x["go"],x["role"]) for x in m["files"]}=={("varint.go","production"),("varint_test.go","test")}
assert not m["not_selected"]
f=json.loads((p/"go2rust-benchmark-replay.json").read_bytes())
assert f["schema"]=="go2rust-benchmark-replay/v1" and f["iterations"]==7
assert "no timing" in f["scope"] and f["run"].endswith("--ignored")
assert len(f["roots"])==2
assert {(x["name"],x["go"],x["reset_timer_markers"]) for x in f["roots"]}=={
    ("BenchmarkReadUvarint","varint_test.go",1),("BenchmarkFromUvarint","varint_test.go",1)}
assert all(x["rust_test"].endswith("::g_"+x["name"]) for x in f["roots"])
PY

mkdir "$w/rust/src/bin"
cp "$d/oracle/varint/probe.rs" "$w/rust/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local p="$1"; shift
 (cd "$w/$p"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
   CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags+=(--release); fi
 native rust test --offline --locked --lib "${flags[@]}" >"$w/$profile.units"
 grep -Fq '9 passed; 0 failed; 2 ignored' "$w/$profile.units"
 native rust test --offline --locked --lib "${flags[@]}" -- --ignored --list >"$w/$profile.names"
 native rust test --offline --locked --lib "${flags[@]}" -- --ignored >"$w/$profile.replays"
 grep -Fq '2 passed; 0 failed; 0 ignored; 0 measured; 9 filtered out' "$w/$profile.replays"
 native rust run --offline --locked --quiet --bin probe "${flags[@]}" <"$w/tape" >"$w/result"
 grep '^ROW ' "$w/result" >"$w/actual"
 cmp "$w/expected" "$w/actual"
 python3 - "$w/$profile.names" "$w/rust/go2rust-benchmark-replay.json" <<'PY'
import json, pathlib, sys
actual={x.removesuffix(": test") for x in pathlib.Path(sys.argv[1]).read_text().splitlines() if x.endswith(": test")}
expected={x["rust_test"] for x in json.loads(pathlib.Path(sys.argv[2]).read_text())["roots"]}
assert actual==expected
PY
done

# Probe the emitted loop bodies separately; no changes to original Go, checked Rust, or decoder.
python3 - "$w/rust/src/ported/varint_test.rs" <<'PY'
import re,sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text()
for role in ("Read","From"):
    first=s.index("fn g_Benchmark"+role+"Uvarint()")
    end=s.find("#[test]",first)
    if end<0: end=len(s)
    body,n=re.subn(r"('go_body_[0-9]+: \{\n)",r'\1eprintln!("RG_VISIT_'+role+r'={}", g_i);\n',s[first:end])
    assert n==1
    s=s[:first]+body+s[end:]
p.write_text(s)
PY
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags+=(--release); fi
 # Keep libtest's stdout progress out of the Rust stderr evidence.
 # Across workers it can bisect a formatted eprintln between its label
 # and number. This is an iteration receipt, not a timing test.
 native rust test --offline --locked --lib "${flags[@]}" -- --ignored --nocapture --test-threads=1 \
   >"$w/$profile.visits.stdout" 2>"$w/$profile.visits.stderr"
 python3 - "$w/$profile.visits.stderr" "$profile" <<'PY'
import re, sys
from pathlib import Path
s = Path(sys.argv[1]).read_bytes()
for label in (b"Read", b"From"):
    actual = [int(x) for x in re.findall(rb"(?m)^RG_VISIT_"+label+rb"=(\d+)$", s)]
    assert actual == list(range(7)), (sys.argv[2], label, actual)
PY
done
python3 - "$w/rust/src/ported/varint_test.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();i=s.index("fn g_BenchmarkReadUvarint()")
j=s.index("#[test]",i);body=s[i:j]
assert body.count("(g_result != g_expected)") == 1
p.write_text(s[:i]+body.replace("(g_result != g_expected)","(g_result != g_expected.wrapping_add(1))")+s[j:])
PY
if native rust test --offline --locked --lib g_BenchmarkReadUvarint -- --ignored --nocapture >"$w/wrong" 2>&1; then
 echo 'changed expected result survived original benchmark Fatal' >&2; exit 1
fi
grep -Fq 'invalid result' "$w/wrong"
test "$(grep -o 'RG_VISIT_Read=[0-9]*' "$w/wrong")" = 'RG_VISIT_Read=0'

# Scope and test diagnostics: standard Go shapes, including production spellings
# that must not be mistaken for test roots.
printf 'module example.org/replay-scope\ngo 1.26.0\n' >"$w/scope/go.mod"
printf 'package scope\nfunc BenchmarkProduction() int { return 7 }\n' >"$w/scope/core.go"
fixture() {
 printf 'package scope\nimport "testing"\n%s\n' "$1" >"$w/scope/core_test.go"
}
valid_go_tests() { (cd "$w/scope"; go test "${go_flags[@]}" -count=1 -run '^$' -bench '^$' .) >/dev/null; }
fixture 'func TestEmpty(t *testing.T) {}'
valid_go_tests
refuse none 'no original benchmark roots' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){b.SetBytes(int64(b.N))}'
valid_go_tests
refuse timer 'only direct read-only B.N, ResetTimer(), and Fatal(string)' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){for b.Loop(){}}'
valid_go_tests
refuse loop 'only direct read-only B.N, ResetTimer(), and Fatal(string)' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){b.Run("inner",func(_ *testing.B){})}'
valid_go_tests
refuse subbench 'only direct read-only B.N, ResetTimer(), and Fatal(string)' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){b.N++}'
valid_go_tests
refuse mutation 'treats B.N as read-only' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){_ = &b.N}'
valid_go_tests
refuse address 'treats B.N as read-only' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){f:=func()int{return b.N};_ = f()}'
valid_go_tests
refuse capture 'benchmark handle cannot be captured' --source "$w/scope" --package . --bench-replay 7
fixture 'func BenchmarkOther(b *testing.B){};var _ = BenchmarkOther'
valid_go_tests
refuse reference 'benchmark roots must be invoked by the replay harness' --source "$w/scope" --package . --bench-replay 7
fixture 'type Alias = testing.B;func BenchmarkWrong(b *Alias){}'
if valid_go_tests 2>"$w/bad-go-signature"; then exit 1; fi
grep -Fq 'wrong signature for BenchmarkWrong' "$w/bad-go-signature"
refuse signature 'wrong signature for BenchmarkWrong' --source "$w/scope" --package . --bench-replay 7
fixture 'func message(x,y int) string {return "fatal"};func mark() int {return 4};func BenchmarkOther(b *testing.B){d:=0;b.Fatal(message(1/d,mark()))}'
valid_go_tests
refuse order 'separate calls from potentially trapping operands in test diagnostics' --source "$w/scope" --package . --bench-replay 7

for abi in plain tagged; do
 cat >"$w/scope/core_test.go" <<'GO'
package scope
import ("errors"; "testing")
func TestDiag(t *testing.T) {
 var absent error
 text := errors.New("raw\xff\x00")
 t.Errorf("RG_DIAG %s | %s | %v!",text,absent,absent)
}
GO
 if [[ "$abi" == tagged ]]; then
  cat >>"$w/scope/core_test.go" <<'GO'
type Code int64
func (c Code) Error() string {return "derived"}
func makeCode() error {return Code(2)}
func TestCode(t *testing.T) {t.Errorf("RG_DIAG %s!",makeCode())}
GO
 fi
 if (cd "$w/scope"; go test "${go_flags[@]}" -count=1 -v .) >"$w/go-$abi" 2>&1; then exit 1; fi
 translate --source "$w/scope" --package . --tests include --out "$w/$abi"
 if native "$abi" test --offline --locked --lib -- --nocapture --test-threads=1 >"$w/rust-$abi" 2>&1; then exit 1; fi
 python3 - "$w/go-$abi" "$w/rust-$abi" "$abi" <<'PY'
import re,sys
from pathlib import Path
def lines(p): return sorted(re.findall(b"RG_DIAG [^\\n]*!",Path(p).read_bytes()))
expected=[b"RG_DIAG raw\xff\x00 | %!s(<nil>) | <nil>!"]
if sys.argv[3]=="tagged": expected.append(b"RG_DIAG derived!")
assert lines(sys.argv[1])==lines(sys.argv[2])==sorted(expected)
PY
done

echo 'PASS: complete original go-varint v0.0.7; 9 unit tests + 2 fixed-count workloads (7 iterations each); 8,196 exact Go/Rust records per profile; failures, diagnostics, byte-stability and refusal checks; no timing comparison'
