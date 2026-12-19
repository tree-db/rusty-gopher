#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 GOMAXPROCS=1
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go" "$w/tools" "$w/home/tmp"
printf 'module example.org/leaf-io-array\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/leaf-io-array/main.go.in" "$w/go/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/expected"
grep -Fxq 'first 1 true 120 1' "$w/expected"
grep -Fxq 'second 1 true 121 1 1' "$w/expected"
grep -Fxq 'old 1 true 17 0' "$w/expected"
grep -Fxq 'new 1 true 17 29' "$w/expected"
grep -Fxq 'nil true false 0 true' "$w/expected"
test "$(wc -l <"$w/expected")" -eq 133
compiler=${LEAF_COMPILER:-"$w/gopher"}
if [[ -z ${LEAF_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
translate(){
 "$compiler" translate --source "$w/go" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$1"
}
translate rust
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
  "$w/tools/cargo" run --offline --locked --quiet "$@")
}
for mode in debug release; do
 flags=(); [[ $mode != release ]] || flags+=(--release)
 native "${flags[@]}" >"$w/rust.out"
 cmp "$w/expected" "$w/rust.out"
done
# A valid Go interface cycle must not enter the Rc representation.
cat >"$w/go/main.go" <<'GO'
package ownership
import "io"
type Ring struct{ Next io.Writer }
func(r *Ring) Write(b []byte)(int,error){ return len(b),nil }
func Cycle() { r:=new(Ring); r.Next=r }
GO
(cd "$w/go"; go test -p 1 -buildvcs=false .) >/dev/null
if translate cycle >"$w/denied" 2>&1; then exit 1; fi
grep -Fq 'mutable I/O interface fields require leaf-owned receivers' "$w/denied"
test ! -e "$w/cycle"
# Do not read or borrow the target across an effectful operand.
cat >"$w/go/main.go" <<'GO'
package arithmetic
type Word struct { Data [1]byte }
func next(w *Word) uint8 { w.Data[0]=21; return 1 }
func Update(w *Word) { w.Data[0] <<= next(w) }
GO
(cd "$w/go"; go test -p 1 -buildvcs=false .) >/dev/null
if translate indexed_effect >"$w/denied" 2>&1; then exit 1; fi
grep -Fq 'compound needs an effect-free operand' "$w/denied"
test ! -e "$w/indexed_effect"
echo 'PASS: 133 exact leaf rebind/fixed-slot records per profile, old-handle updates, count+EOF, typed nil, live views, cycle and operand-effect refusals'
