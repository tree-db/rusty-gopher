#!/usr/bin/env bash
# Usage: ./verify-external-table-init-inline.sh go2rust [compiler-with-review-bugs]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath -e -- "$1")
old=
if [[ $# == 2 && -n "$2" ]]; then old=$(realpath -e -- "$2"); fi
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{tools,native-home,tmp}
export GOENV=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
cp -R -- "$d/fixtures/external-table-init" "$w/shadow-go"
printf '\nvar i = 42\n' >>"$w/shadow-go/sample/fixtures_test.go"
cat >>"$w/shadow-go/sample/verify_test.go" <<'GO'

func TestFixtureIndexShadow(t *testing.T) {
	if i != 42 || len(table) != 305 {
		t.Fatal("package global or loop changed")
	}
}
GO

python3 -I - "$w" <<'PY'
from pathlib import Path
import sys

w = Path(sys.argv[1])
for label, seed, explicit, loops in [
        # Seed literals elide the row type (four AST expressions versus
        # five). At 768 bytes per row plus expression charges, these use
        # 64,824 and 65,688 of the 65,536-byte inline budget respectively.
        ('near', 37, 37, 1), ('over', 38, 37, 1),
        ('many', 0, 4096, 1), ('repeated', 0, 1, 4096)]:
    root = w / (label + '-go')
    sample = root / 'sample'
    sample.mkdir(parents=True)
    (root / 'go.mod').write_text('module example.org/widefixture\n\ngo 1.26.0\n')
    (sample / 'sample.go').write_text('package sample\n')
    (sample / 'fixture_test.go').write_text(
        'package sample_test\nimport "testing"\n'
        'type record struct {\n' + ''.join(f'x{i} string\n' for i in range(32)) + '}\n'
        'var table = []record{\n' + '{x0:"a"},\n' * seed + '}\n'
        f'func init() {{\n for range {loops} {{\n table = append(table,\n'
        + 'record{x0:"a"},\n' * explicit + ')\n }\n}\n'
        f'func TestWideFixture(t *testing.T) {{ if len(table) != {seed + explicit*loops}'
        ' { t.Fatal("length") }; for _, row := range table { if row.x0 != "a" || row.x31 != ""'
        ' { t.Fatal("first and zero-filled last fields") } } }\n')
PY

tr() {
 "$1" translate --source "$w/$2-go" --package ./sample --tests unit-examples --postprocess none --out "$w/$3"
}
for case in shadow near over many repeated; do
 (cd "$w/$case-go"; go test -p 1 -buildvcs=false -count=1 ./sample)
done
for case in over many; do
 status=0
 tr "$c" "$case" "rust-$case" >"$w/$case.log" 2>&1 || status=$?
 if [[ "$status" != 2 || -e "$w/rust-$case" || -L "$w/rust-$case" ]]; then
  cat -- "$w/$case.log" >&2
  printf 'Expected atomic refusal (%s), got status %s\n' "$case" "$status" >&2
  exit 1
 fi
 grep -F 'explicit fixture construction exceeds the 64 KiB native inline budget' "$w/$case.log"
done
for case in shadow near repeated; do tr "$c" "$case" "rust-$case"; done

sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 (cd -- "$w/$1" || exit 1; shift; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" CARGO_HOME="$w/native-home/cargo" RUST_MIN_STACK=2097152 \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo "$@")
}
for profile in debug release; do
 flags=(); [[ $profile != release ]] || flags+=(--release)
 for case in shadow near repeated; do
  if ! native "rust-$case" test --offline --locked --lib "${flags[@]}" >"$w/$case-$profile.log" 2>&1; then
   cat "$w/$case-$profile.log" >&2; exit 1
  fi
  if [[ $case == shadow ]]; then
   grep -Fq 'g_TestFixtureIndexShadow ... ok' "$w/$case-$profile.log"
   grep -Fq '4 passed; 0 failed' "$w/$case-$profile.log"
  else
   grep -Fq '1 passed; 0 failed' "$w/$case-$profile.log"
  fi
 done
done

if [[ -n "$old" ]]; then
 tr "$old" shadow old-shadow
 if native old-shadow test --offline --locked --lib >"$w/old-shadow.log" 2>&1; then exit 1; fi
 grep -Fq 'error[E0308]' "$w/old-shadow.log"
 grep -Fq 'for g_i in ' "$w/old-shadow.log"
 echo 'Confirmed old Go-valid shadow case fails native compilation at g_i (E0308)'

 tr "$old" many old-wide
 # Build the old crate separately from the run so a rustc failure cannot
 # satisfy the check for the generated test thread's actual stack abort.
 if ! native old-wide test --no-run --offline --locked --lib --message-format=json >"$w/old-wide-build.jsonl" 2>"$w/old-wide-build.log"; then
  cat "$w/old-wide-build.log" >&2; exit 1
 fi
 exe=$(python3 -I - "$w/old-wide-build.jsonl" <<'PY'
import json
import sys
lines = [json.loads(line) for line in open(sys.argv[1])]
targets = [v['executable'] for v in lines if v.get('reason') == 'compiler-artifact' and v.get('executable')]
exe, = targets
print(exe)
PY
 )
 old_run() {
  (ulimit -c 0; env -i PATH="$w/tools" HOME="$w/native-home" RUST_MIN_STACK="$1" "$exe" --test-threads=1)
 }
 if old_run 2097152 >"$w/old-wide-2m.log" 2>&1; then exit 1; fi
 grep -Fq 'has overflowed its stack' "$w/old-wide-2m.log"
 old_run 8388608 >"$w/old-wide-8m.log" 2>&1
 grep -Fq '1 passed; 0 failed' "$w/old-wide-8m.log"
 echo 'Confirmed old Go-valid 4096 × 32 fixture overflows at 2 MiB debug stack, passes at 8 MiB'
fi
echo 'PASS: exact fixture index shadow, explicit stack-budget boundary, 4096 runtime repeats; Go and both Rust profiles'
