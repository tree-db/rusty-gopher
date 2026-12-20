#!/usr/bin/env bash
set -euo pipefail
if [[ $# -ne 2 ]]; then
  echo "usage: $0 COMPILER PINNED_GADA_MAIN_GO" >&2
  exit 2
fi
compiler=$(realpath -- "$1")
upstream=$(realpath -- "$2")
test -x "$compiler"
test -f "$upstream"
printf '%s  %s\n' '0c68eea6fc13c1d959c57d80fc534fa00eff9066a1ab997d88965d328710b4b0' "$upstream" | sha256sum -c -
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/in" "$work/tools" "$work/home"
printf 'module exercise.invalid/adler32\ngo 1.26.0\n' >"$work/in/go.mod"
cat >"$work/in/main.go" <<'EOF'
package main
import checksum "hash/adler32"
func main() {
 var empty []byte
 println(checksum.Checksum(empty))
 data := []byte{1, 34, 255, 0, 128}
 wholeBefore := checksum.Checksum(data)
 windowBefore := checksum.Checksum(data[1:4])
 println(wholeBefore,windowBefore)
 data[2] = 16
 wholeAfter := checksum.Checksum(data)
 windowAfter := checksum.Checksum(data[1:4])
 println(wholeAfter,windowAfter)
 long := make([]byte,5560)
 for i:=0; i<len(long); i++ { long[i]=255 }
 boundaryBelow := checksum.Checksum(long[:5551])
 boundaryAt := checksum.Checksum(long[:5552])
 boundaryAbove := checksum.Checksum(long[:5553])
 wholeLong := checksum.Checksum(long)
 println(boundaryBelow,boundaryAt,boundaryAbove,wholeLong)
}
EOF
mkdir "$work/upstream"
cp -- "$upstream" "$work/upstream/main.go"
cmp -- "$upstream" "$work/upstream/main.go"
printf 'module exercise.invalid/pinned-gada-adler32\ngo 1.26.0\n' >"$work/upstream/go.mod"

export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOAMD64=v1
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
goroot=$(go env GOROOT)
(
  cd "$goroot/src/hash/adler32"
  sha256sum -c <<'EOF'
9301031a6cadbfde857a96d39f3b9c7d8455aec45f486592627c04a514c75443  adler32.go
2e9b84628d726b3935518ff7d666e07db89d3d49a3d18e760ccee4fa41237e6e  adler32_test.go
EOF
)
go test -count=1 -run '^TestGolden$' hash/adler32

toolchain="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$toolchain/$x" "$work/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$work/tools/$x"; done
! PATH="$work/tools" command -v go
for source in upstream in; do
 (cd "$work/$source"; go build -p 1 -o "$work/$source.go-bin" .)
 "$work/$source.go-bin" >"$work/$source.go.out" 2>"$work/$source.go.err"
 "$compiler" translate --source "$work/$source" --package . --tests omit --postprocess none --out "$work/$source.rust"
 grep -Fq '"hash/adler32.Checksum"' "$work/$source.rust/go2rust-stdlib-adapters.json"
 if [[ $source == upstream ]]; then
  cmp -- "$upstream" "$work/$source/main.go"
  printf '65798542\n' | cmp - "$work/$source.go.out"
  test ! -s "$work/$source.go.err"
 else
  test "$(wc -l <"$work/$source.go.err")" -eq 4
 fi
 rm -r -- "$work/$source" "$work/$source.go-bin"
 for profile in debug release; do
  args=()
  [[ "$profile" != release ]] || args+=(--release)
  (cd "$work/$source.rust"
   env -i PATH="$work/tools" HOME="$work/home" CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
    cargo run --offline --locked --quiet "${args[@]}") >"$work/$source.rust.out" 2>"$work/$source.rust.err"
  cmp "$work/$source.go.out" "$work/$source.rust.out"
  cmp "$work/$source.go.err" "$work/$source.rust.err"
  printf 'matched %s (%s) with Go-free Rust\n' "$source" "$profile"
 done
done
# A safe Go run still needs an atomic translation refusal: the signed
# runtime shift is a free earlier sibling and its sign is not proved.
mkdir "$work/order-control"
printf 'module exercise.invalid/adler-order-control\ngo 1.26.0\n' >"$work/order-control/go.mod"
cat >"$work/order-control/main.go" <<'EOF'
package main
import checksum "hash/adler32"
func mixed(shift int, data []byte) uint32 {
 return (uint32(9) << shift) + checksum.Checksum(data)
}
func main() { println(mixed(0, []byte("gada"))) }
EOF
(cd "$work/order-control"; go build -p 1 -o "$work/order.go-bin" .)
"$work/order.go-bin" >"$work/order.go.out" 2>"$work/order.go.err"
test ! -s "$work/order.go.out"
printf '65798551\n' | cmp - "$work/order.go.err"
status=0
"$compiler" translate --source "$work/order-control" --package . --tests omit --postprocess none --out "$work/order.rust" >"$work/order.translate.out" 2>"$work/order.translate.err" || status=$?
if [[ $status != 2 || -e "$work/order.rust" || -L "$work/order.rust" ]] ||
   ! grep -Fq 'scoped checksum sibling expressions mix calls with potentially trapping operands' "$work/order.translate.err"; then
  printf 'unexpected Adler-32 order translation status %s\n' "$status" >&2
  cat -- "$work/order.translate.out" "$work/order.translate.err" >&2
  exit 1
fi
printf 'refused unsequenced Adler-32 sibling operands without a crate\n'
