#!/usr/bin/env bash
# Run after putting Go 1.26.3 and Rust 1.93.1 on PATH.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
export GOENV=off GOWORK=off GOFLAGS= GOAMD64=v1 GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local
[[ "$(go env GOVERSION)" == go1.26.3 && "$(rustc --version | cut -d' ' -f2)" == 1.93.1 ]]
d=$(mktemp -d)
trap 'rm -rf -- "$d"' EXIT
cargo=$(realpath "$(command -v cargo)")
rust=$(rustc --print sysroot)
mkdir "$d/bin" "$d/home" "$d/reject"
for name in cargo rustc rustdoc; do
  ln -s "$rust/bin/$name" "$d/bin/$name"
done
for name in cc gcc as ar ld; do
  ln -s "$(command -v "$name")" "$d/bin/$name"
done
! PATH="$d/bin" command -v go
if [[ $# -eq 0 ]]; then
  (cd "$root"; go build -buildvcs=false -o "$d/compiler" .)
  exe="$d/compiler"
else
  exe=$(realpath -- "$1")
fi
src="$root/fixtures/binary32"
translate() {
  "$exe" translate --source "$1" --package . --tests omit --postprocess none --out "$2"
}
translate "$src" "$d/rust"
translate "$src" "$d/rust2"
diff -ru "$d/rust" "$d/rust2"
module=$(sed -n 's/.*pub mod \(p_[a-f0-9]*\);/\1/p' "$d/rust/src/lib.rs")
[[ "$module" =~ ^p_[a-f0-9]+$ ]]
mkdir "$d/rust/examples"
sed "s/__MODULE__/$module/g" "$root/oracle/binary32/main.rs.in" >"$d/rust/examples/oracle.rs"
(cd "$src"; go run ./cmd/oracle) >"$d/go"
for profile in debug release; do
  opts=()
  [[ "$profile" != release ]] || opts=(--release)
  (cd "$d/rust"; env -i PATH="$d/bin" HOME="$d/home" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 \
    "$d/bin/cargo" run --quiet --offline --locked "${opts[@]}" --example oracle) >"$d/$profile" 2>"$d/$profile.log" || {
      cat "$d/$profile.log" >&2
      exit 1
    }
  cmp "$d/go" "$d/$profile"
done
[[ $(wc -l <"$d/go") -eq 4132 ]]
# The untyped constant is one f64 half-step above an f32 midpoint.
# f64-then-f32 would produce 0x3f800000, not 0x3f800001.
grep -Fq '0000000000000000 00000000 3ff0000020000000 true 0000000000000000' "$d/go"

printf 'module refuse.test\n\ngo 1.26.3\n' >"$d/reject/go.mod"
reject() {
  local id=$1 want=$2 source=$3
  printf 'package refuse\n%s\n' "$source" >"$d/reject/reject.go"
  (cd "$d/reject"; go test ./... >/dev/null)
  if translate "$d/reject" "$d/out-$id" >"$d/$id.log" 2>&1; then
    echo "Accepted unsupported $id" >&2
    exit 1
  fi
  test ! -e "$d/out-$id"
  grep -Fq "$want" "$d/$id.log" || { cat "$d/$id.log" >&2; exit 1; }
}
reject arithmetic 'binary32 arithmetic not lowered' 'func F(x, y float32) float32 { return x + y }'
reject formatting 'Go binary32 formatting not lowered' 'import "fmt"; func F(x float32) string { return fmt.Sprintf("%v", x) }'
reject float_to_int 'binary32 dynamic conversion requires exact floating-point operands' 'func F(x float32) int64 { return int64(x) }'
reject int_to_float 'binary32 dynamic conversion requires exact floating-point operands' 'func F(x int) float32 { return float32(x) }'
reject map_key 'binary32 map keys are not lowered' 'func F(m map[float32]int) int { return m[0] }'
reject map_value 'binary32 map values are not lowered' 'func F(m map[int]float32) float32 { return m[0] }'
reject caller_order 'binary32 graph mixes calls with potentially trapping operands' 'func H(b []byte,x float32) int { b[0]=7; if x<0 {return 2}; return 1 }; func F(d int,b []byte,x float32)(int,int){ return 1/d,H(b,x) }'

echo "4132 observations matched each Go-free Rust profile; 7 Go-valid unsupported cases refused before output."
