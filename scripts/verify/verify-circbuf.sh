#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(rustc --version | awk '{print $2}')" = 1.93.1
if [[ ${1:-} = --snapshot-only ]]; then
  # A plain Rust-only replay of the tracked, generated crate is portable.
  mode=snapshot
  cp -R "$d/generated/circbuf" "$w/rust"
elif [[ $# = 0 ]]; then
  mode=full
  test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
  arch="$d/upstream/go-circbuf"
  (
    cd "$arch"; sha256sum -c SHA256SUMS
    test "$(git hash-object circbuf.go)" = de3cb94a39063b32cfa50510c379756dceef770c
    test "$(git hash-object circbuf_test.go)" = a3ed64269c30bebd6e20fec569b5b95d75c02e12
    test "$(git hash-object LICENSE)" = 106569e542b0d1435fd927f2aad02b713c447475
  )
  mkdir -p "$w/go/cmd/corpus"
  cp "$arch/"{go.mod,circbuf.go,circbuf_test.go} "$w/go/"
  cp "$d/oracle/circbuf/native.go.in" "$w/go/cmd/corpus/main.go"
  flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
  (cd "$w/go"; go test "${flags[@]}" -v -count=1 .) >"$w/original.log"
  test "$(grep -c '^--- PASS: Test' "$w/original.log")" -eq 8
  (cd "$w/go"; go run "${flags[@]}" ./cmd/corpus) >"$w/expected"
  test "$(grep -c '^M ' "$w/expected")" -eq 120
  test "$(wc -l <"$w/expected")" -eq 130
  grep -Fxq 'PARTIAL after 4/8/false:58595a51 3/8/false:58595a 4/8/false:58595a51' "$w/expected"
  grep -Fxq 'FULL after 8/8/false:3837363534333231 8/8/false:4344454647487879 8/8/false:3837363534333231 4142434445464748' "$w/expected"
  grep -Fxq 'ALIAS both-copies 8/8/false:3435616232333435 8/8/false:6162323334353435' "$w/expected"
  compiler=${CIRCBUF_COMPILER:-"$w/gopher"}
  if [[ -z ${CIRCBUF_COMPILER:-} ]]; then
    (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
  fi
  for output in rust repeat; do
    "$compiler" translate --source "$w/go" --package . --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$output"
  done
  diff -rq "$w/rust" "$w/repeat"
  diff -rq -x target "$d/generated/circbuf" "$w/rust"
else
  printf 'usage: %s [--snapshot-only]\n' "$0" >&2
  exit 2
fi
python3 - "$w/rust" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
m=json.loads((p/'go2rust-manifest.json').read_text())
assert {(r["go"],r["rust"],r["role"],r["sha256"]) for r in m["files"]}=={
 ("circbuf.go","src/ported/circbuf.rs","production","f73c20ba8581ffce00985e1eca7e347b0a1f28ca8f043da8090dfc257429a794"),
 ("circbuf_test.go","src/ported/circbuf_test.rs","test","a4e9603e64cef30c3603c433284bea76779940dcab52cd2d372d41f27c00f796")}
PY
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir -p "$w/rust/src/bin" "$w/tools" "$w/home/tmp"
sed "s/PACKAGE/$mod/" "$d/oracle/circbuf/probe.rs" >"$w/rust/src/bin/check.rs"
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
  native test --offline --locked --lib "${args[@]}" >"$w/native-tests"
  grep -Fq '8 passed; 0 failed' "$w/native-tests"
  native run --offline --locked --quiet --bin check "${args[@]}" >"$w/actual-$profile"
  test "$(wc -l <"$w/actual-$profile")" -eq 130
  if [[ "$mode" = full ]]; then
    cmp "$w/expected" "$w/actual-$profile" || { diff -u "$w/expected" "$w/actual-$profile" | head -80; exit 1; }
  fi
done
cmp "$w/actual-debug" "$w/actual-release"
echo 'Rust allocations/call (release, 500 warmed rounds, input buffers already allocated):'
native run --offline --locked --quiet --release --bin check -- --alloc
if [[ "$mode" = snapshot ]]; then
  echo 'PASS: 8 original Circbuf tests without Go in both Rust profiles; 130 retained ring replay records agree across profiles'
  exit 0
fi
echo 'Go allocations/call (500 warmed rounds, same inputs):'
(cd "$w/go"; go run "${flags[@]}" ./cmd/corpus --alloc)
# A capacity-preserving copy has exactly the same immediate content and ring
# shape as the correct full view. It must be caught by later observations.
p="$w/rust/src/ported/circbuf.rs"
cp "$p" "$w/clean-rust"
python3 - "$p" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
x='return ((g_b).clone()).with(|_g_ptr| _g_ptr.g_data.clone());'
assert s.count(x)==1
p.write_text(s.replace(x,'''let src = ((g_b).clone()).with(|_g_ptr| _g_ptr.g_data.clone());
let dst = crate::go_slice::Slice::make(src.len() as usize, Some(src.cap() as usize));
dst.copy_from(src);
return dst;'''))
PY
native run --offline --locked --quiet --bin check >"$w/snapshot-mutant"
test "$(wc -l <"$w/snapshot-mutant")" -eq 130
cmp <(grep '^M ' "$w/expected") <(grep '^M ' "$w/snapshot-mutant")
if cmp -s "$w/expected" "$w/snapshot-mutant"; then
  echo 'incorrect alias snapshot survived observed future writes' >&2
  exit 1
fi
grep -Fxq 'FULL wrap 8/8/false:4142434445464748 8/8/false:4344454647487879 4142434445464748' "$w/snapshot-mutant"
cp "$w/clean-rust" "$p"
# Fail an unchanged, original case if the second copy over a wrap is lost.
python3 - "$p" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
x='if ((((g_buf).clone()).len() as i64) > g_remain) {'
assert s.count(x)==1
p.write_text(s.replace(x,'if false {'))
PY
if native test --offline --locked --lib g_TestBuffer_MultiPart >"$w/wrap-mutant" 2>&1; then
  echo 'missing wrap copy survived the original test' >&2
  exit 1
fi
grep -Fq 'g_TestBuffer_MultiPart ... FAILED' "$w/wrap-mutant"
echo 'PASS: unchanged Circbuf source and 8 original tests, 130 public ring observations per Rust profile, deterministic replay, two executed controls'
