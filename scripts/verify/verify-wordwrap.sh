#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
arch="$d/upstream/go-wordwrap"
(
 cd "$arch"
 sha256sum -c SHA256SUMS
 test "$(git hash-object wordwrap.go)" = f7bedda3882896007b74a661c5d69b2b220f5fbe
 test "$(git hash-object wordwrap_test.go)" = 98010eb6a3471d6d9f39311a1fd152ff64efe4ff
 test "$(git hash-object go.mod)" = 431d615d47abee20e8321982b84e77078fa67922
 test "$(git hash-object LICENSE.md)" = 229851590442a1f243c3031435fba118a9fd65ce
)
mkdir -p "$w/go/cmd/oracle" "$w/tools" "$w/home/tmp"
cp "$arch/"{go.mod,wordwrap.go,wordwrap_test.go} "$w/go/"
cp "$d/oracle/wordwrap/native.go.in" "$w/go/cmd/oracle/main.go"
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go test "${flags[@]}" -count=1 -v .) >"$w/go-test.log"
grep -Fq -- '--- PASS: TestWrapString' "$w/go-test.log"
test "$(grep -c '^--- PASS: Test' "$w/go-test.log")" -eq 1
python3 "$d/oracle/wordwrap/tape.py" >"$w/cases"
(cd "$w/go"; go run "${flags[@]}" ./cmd/oracle <"$w/cases") >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 2129
compiler=${WORDWRAP_COMPILER:-"$w/gopher"}
if [[ -z ${WORDWRAP_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for dest in rust repeat; do
 "$compiler" translate --source "$w/go" --package . --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$dest"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq -x target "$d/generated/wordwrap" "$w/rust"
python3 - "$w/rust" <<'PY'
from pathlib import Path
import json,sys
p=Path(sys.argv[1])
m=json.loads((p/'go2rust-manifest.json').read_text())
assert {(x['go'],x['rust'],x['role']) for x in m['files']} == {
 ('wordwrap.go','src/ported/wordwrap.rs','production'),
 ('wordwrap_test.go','src/ported/wordwrap_test.rs','test')}
assert not m['not_selected']
a=json.loads((p/'go2rust-stdlib-adapters.json').read_text())['provided']
for name in ['unicode.IsSpace','bytes.NewBuffer (fresh owned empty capacity)','bytes.Buffer.WriteTo (concrete buffer destination)']:
    assert name in a
PY
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/wordwrap/probe.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" "$@")
}
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args+=(--release)
 native test --offline --locked --lib "${args[@]}" >"$w/original.log"
 grep -Fq '1 passed; 0 failed' "$w/original.log"
 native run --offline --locked --quiet --bin check "${args[@]}" <"$w/cases" >"$w/actual"
 cmp "$w/expected" "$w/actual"
done
# Change the exact runtime adapter, not the unchanged test.
python3 - "$w/rust/src/go_std.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("pub fn unicode_is_space")
f=s[i:]
assert f.count('0x20 | 0x85') == 1
p.write_text(s[:i]+f.replace('0x20 | 0x85','0x21 | 0x85'))
PY
if native test --offline --locked --lib g_TestWrapString >"$w/mutant.log" 2>&1; then
 echo 'incorrect space classifier survived original test' >&2; exit 1
fi
grep -Fq 'Expected Output' "$w/mutant.log"
echo 'PASS: both unchanged wordwrap files, original test in Go and Go-free Rust debug/release, 2,129 raw-byte comparisons/profile, whitespace mutant caught by original test'
