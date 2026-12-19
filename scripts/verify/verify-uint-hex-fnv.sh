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
src="$root/fixtures/uint-hex-fnv"
translate() {
  "$exe" translate --source "$1" --package . --tests omit --postprocess none --out "$2"
}
translate "$src" "$d/rust"
translate "$src" "$d/rust2"
diff -ru "$d/rust" "$d/rust2"
module=$(sed -n 's/.*pub mod \(p_[a-f0-9]*\);/\1/p' "$d/rust/src/lib.rs")
[[ "$module" =~ ^p_[a-f0-9]+$ ]]
grep -Fq 'hash/fnv.New64a (scoped FNV-1a Write, Sum64, Reset)' "$d/rust/go2rust-stdlib-adapters.json"
grep -Fq 'hash/fnv.New32 (scoped FNV-1 Write, Sum32, Reset)' "$d/rust/go2rust-stdlib-adapters.json"
mkdir "$d/rust/examples"
sed "s/__MODULE__/$module/g" "$root/oracle/uint-hex-fnv/main.rs.in" >"$d/rust/examples/oracle.rs"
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
[[ $(wc -l <"$d/go") -eq 8194 ]]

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
reject signed 'exact builtin unsigned integer' 'import "fmt"; func F(x int64) string { return fmt.Sprintf("%016x", x) }'
reject named 'exact builtin unsigned integer' 'import "fmt"; type T uint64; func F(x T) string { return fmt.Sprintf("%016x", x) }'
reject uintptr 'exact builtin unsigned integer' 'import "fmt"; func F(x uintptr) string { return fmt.Sprintf("%016x", x) }'
reject width 'hex format width exceeds' 'import "fmt"; func F(x uint64) string { return fmt.Sprintf("%0129x", x) }'
reject prefix 'unsupported format verb' 'import "fmt"; func F(x uint64) string { return fmt.Sprintf("%#016x", x) }'
reject error 'hex format requires direct fmt.Sprintf' 'import "fmt"; func F(x uint64) error { return fmt.Errorf("%016x", x) }'
reject order 'potentially trapping operands' 'import "fmt"; func Side(x uint64) uint64 { println(x); return x }; func F(x uint64, k uint64) string { return fmt.Sprintf("%016x", 10/k + Side(x)) }'
reject capacity 'graph using zero-padded hex formatting' 'import "fmt"; func F(x uint64, s string) (string,int) { b:=[]byte(s); return fmt.Sprintf("%016x", x),cap(b) }'
reject copying 'scoped checksum bindings cannot escape' 'import "hash/fnv"; func F() uint64 { h:=fnv.New64a(); x:=h; return x.Sum64() }'
reject sumSlice 'scoped checksum bindings cannot escape' 'import "hash/fnv"; func F() []byte { h:=fnv.New64a(); return h.Sum(nil) }'
reject fnv_enclosing 'FNV-1a graph mixes calls with potentially trapping operands' 'import "hash/fnv"; func H(b []byte) uint64 { h:=fnv.New64a(); b[0]=7; _,_=h.Write(b); return h.Sum64() }; func F(d int,b []byte) (int,uint64) { return 1/d,H(b) }'

echo "8194 observations matched each Go-free Rust profile; 11 Go-valid unsupported cases refused before output."
