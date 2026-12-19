#!/usr/bin/env bash
# Translate all original production files. Original tests run in Go; their
# unchanged data is also used by an independently authored Rust API replay.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
arch=${UNISEG_ORIGINAL:-"$d/upstream/go-uniseg"}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
(
 cd "$arch"; sha256sum -c SHA256SUMS
 test "$(git hash-object doc.go)" = 60c737d7b3e1a4d9c07f010d219f6c6c69bed244
 test "$(git hash-object grapheme.go)" = 207157f5e4cf28192f049a4b5c7a7c1846d83360
 test "$(git hash-object grapheme_test.go)" = 3125434f4a38f5604090e4d1e0c4b05e22fa18c5
 test "$(git hash-object properties.go)" = a75ab588399b64aad4ef75a44cd017aab2e4fd71
)
mkdir -p "$w/go" "$w/driver" "$w/home/tmp" "$w/tools"
cp "$arch/"{go.mod,doc.go,grapheme.go,grapheme_test.go,properties.go} "$w/go/"
printf 'module example.org/uniseg-parity\ngo 1.26.0\nrequire github.com/rivo/uniseg v0.2.0\nreplace github.com/rivo/uniseg => ../go\n' > "$w/driver/go.mod"
cp "$d/oracle/uniseg-v020/native.go.in" "$w/driver/main.go"
flags=(-p 1 -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l')
(cd "$w/go"; go test "${flags[@]}" -v -count=1 .) >"$w/original.log"
test "$(grep -c '^--- PASS:' "$w/original.log")" -eq 9
(cd "$w/driver"; go run "${flags[@]}" . "$w/go/grapheme_test.go" "$w/cases") >"$w/go.out"
grep -Fxq 'ALIAS 61cc81 61cc81 78efbfbd 78efbfbd' "$w/go.out"
g=${UNISEG_COMPILER:-"$w/gopher"}
if [[ -z ${UNISEG_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$g" .)
fi
translate() {
 "$g" translate --source "$w/go" --package . --tests omit --postprocess none --append-profile "$2" --out "$w/$1"
}
translate rust go1.26.3-linux-amd64-v1-heap-noinline
translate repeat go1.26.3-linux-amd64-v1-heap-noinline
diff -rq "$w/rust" "$w/repeat"
if translate incorrectly-defaulted go1.26.3-linux-amd64-v1-heap >"$w/no" 2>&1; then exit 1; fi
grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/no"
test ! -e "$w/incorrectly-defaulted"
python3 - "$w/rust" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
m=json.loads((p/'go2rust-manifest.json').read_text())
assert {(r['go'],r['rust'],r['role']) for r in m['files']}=={(n+'.go','src/ported/'+n+'.rs','production') for n in ('doc','grapheme','properties')}
assert m['not_selected'] and any('grapheme_test.go' in str(v) for v in m['not_selected'])
h=json.loads((p/'go2rust-append-profile.json').read_text())
assert h['oracle_go_flag']=='-gcflags=all=-d=variablemakethreshold=0 -l'
assert 'runtime/string.go' in h['go_source_sha256']
PY
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/uniseg-v020/probe.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args+=(--release)
 native run --offline --locked --quiet --bin check "${args[@]}" <"$w/cases" >"$w/rust-$profile"
 cmp "$w/go.out" "$w/rust-$profile" || { diff -u "$w/go.out" "$w/rust-$profile" | head -60; exit 1; }
done
cp "$w/rust/src/go_slice.rs" "$w/unmutated"
sed -i 's/let cap=go_heap_cap(len, 0, 1, false);/let cap=len;/' "$w/rust/src/go_slice.rs"
native run --offline --locked --quiet --bin check <"$w/cases" >"$w/cap-mutant"
test "$(wc -l <"$w/cap-mutant")" -eq "$(wc -l <"$w/go.out")"
if cmp -s "$w/go.out" "$w/cap-mutant"; then
 echo 'capacity mutant was not detected' >&2
 exit 1
fi
cp "$w/unmutated" "$w/rust/src/go_slice.rs"
python3 - "$w/rust/src/ported/grapheme.rs" <<'PY'
import sys
from pathlib import Path
p=Path(sys.argv[1]);s=p.read_text()
a='[1i64, 3i64] => ([0i64, 0i64, 30i64], true),'
assert s.count(a)==1
p.write_text(s.replace(a,a.replace('0i64, 0i64,','0i64, 1i64,')))
PY
native run --offline --locked --quiet --bin check <"$w/cases" >"$w/transition-mutant"
if cmp -s "$w/go.out" "$w/transition-mutant"; then
 echo 'CRLF state-machine mutant was not detected' >&2
 exit 1
fi
# The no-inline flag is not a general escape/capacity waiver. Keep the
# original legitimate Go example while checking separately published scopes.
cp "$w/go/grapheme.go" "$w/grapheme-orig"
for bad in \
 'func Bad(r []rune) []byte{ b:=[]byte(string(r)); return b }' \
 'func Bad(s string) []byte{ return []byte(s) }' \
 'func Bad(r []rune)([]byte,bool){ return []byte(string(r)),true }'; do
 cat "$w/grapheme-orig" > "$w/go/grapheme.go"
 printf '\n%s\n' "$bad" >>"$w/go/grapheme.go"
 (cd "$w/go"; go test "${flags[@]}" -run '^$' .) >/dev/null
 if translate excessive go1.26.3-linux-amd64-v1-heap-noinline >"$w/deny-capacity.log" 2>&1; then exit 1; fi
 grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/deny-capacity.log"
 test ! -e "$w/excessive"
done
printf 'PASS: all 3 untouched production files, 9 unchanged native Go roots, %s original data rows plus 526 external cases, %s exact output lines per Go-free Rust profile, two mutations\n' "$(head -1 "$w/cases")" "$(wc -l <"$w/go.out")"
