#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go/probe" "$w/tools" "$w/home/tmp" "$w/scope"
printf 'module example.org/seek-probe\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/reader-seek/core.go.in" "$w/go/probe/probe.go"
cp "$d/oracle/reader-seek/native.go.in" "$w/go/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/expected"
test "$(grep -c '^ROW ' "$w/expected")" -eq 1680
grep -Fxq 'NIL true 97' "$w/expected"
grep -Fxq 'ALLOC 0 per successful rewind/read' "$w/expected"
compiler=${SEEK_COMPILER:-"$w/gopher"}
if [[ -z ${SEEK_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local dir="$1"; shift
 (cd "$dir"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --offline --locked --quiet --bin check "$@")
}
for abi in text tagged; do
 if [[ $abi == tagged ]]; then
  cat >>"$w/go/probe/probe.go" <<'GO'
type TestError string
func (e TestError) Error() string { return string(e) }
func Tagged() error { return TestError("tagged") }
GO
 fi
 dest="$w/$abi"
 "$compiler" translate --source "$w/go" --package ./probe --tests omit --postprocess none --out "$dest"
 grep -Fq '"bytes.Reader.Seek (direct)"' "$dest/go2rust-stdlib-adapters.json"
 mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$dest/src/lib.rs")
 test -n "$mod"
 mkdir "$dest/src/bin"
 render='v.bytes()'
 if [[ $abi == tagged ]]; then
  test -f "$dest/src/go_error.rs"
  render='v.text().bytes()'
 fi
 sed -e "s/PACKAGE/$mod/" -e "s/ERROR_BYTES/$render/" "$d/oracle/reader-seek/native.rs" >"$dest/src/bin/check.rs"
 for mode in debug release; do
  args=(); [[ "$mode" != release ]] || args+=(--release)
  native "$dest" "${args[@]}" >"$w/actual"
  cmp "$w/expected" "$w/actual"
 done
done
# Preserve wrapping arithmetic rather than checked, saturating or i128
# geometry. Saturating addition is a compilable but wrong mutation.
sed -i 's/s.pos.wrapping_add(offset)/s.pos.saturating_add(offset)/' "$w/text/src/go_io.rs"
native "$w/text" >"$w/wrong"
if cmp -s "$w/expected" "$w/wrong"; then exit 1; fi
test "$(grep -c '^ROW ' "$w/wrong")" -eq 1680
printf 'module example.org/seek-scope\ngo 1.26.0\n' >"$w/scope/go.mod"
printf '%s\n' 'package probe; import ("bytes";"io"); func End(p *bytes.Reader) io.Seeker {return p}' >"$w/scope/probe.go"
(cd "$w/scope"; go test -p 1 -buildvcs=false . >/dev/null)
if "$compiler" translate --source "$w/scope" --package . --tests omit --out "$w/rejected" >"$w/failure" 2>&1; then exit 1; fi
test ! -e "$w/rejected"
grep -Fq 'unsupported' "$w/failure"
printf '%s\n' 'PASS: bytes.Reader.Seek direct; 1,680 parity cases in both error ABIs and Rust profiles, nil-call order, zero warmed rewind/read allocations, saturation mutant and io.Seeker refusal'
