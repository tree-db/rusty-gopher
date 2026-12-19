#!/usr/bin/env bash
# Preserve the two representations while testing genuinely live capacities.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
mkdir -p "$w/go" "$w/empty"
printf 'module example.org/buffer-wordwrap-bitstream\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/bitstream/wordwrap_mix.go.in" "$w/go/main.go"
compiler=${BUFFER_WORDWRAP_MIX_COMPILER:-"$w/gopher"}
if [[ -z ${BUFFER_WORDWRAP_MIX_COMPILER:-} ]]; then
 (cd "$d"; go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go run "${flags[@]}" .) >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 180
grep -Fxq 'rune 3 955 3 false 2 true 2 8 6604 0 8 false' "$w/go.out"
grep -Fxq 'transfer 5 4 0 true 5 4 true 0 16 0 16 0' "$w/go.out"
translate() {
 "$compiler" translate --source "$w/go" --package . --tests omit --postprocess none \
 --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$1"
}
translate rust
grep -Fq 'bytes.NewBuffer (fresh owned empty capacity)' "$w/rust/go2rust-stdlib-adapters.json"
grep -Fq 'bytes.Buffer.Bytes (aliased byte view, pinned growth)' "$w/rust/go2rust-stdlib-adapters.json"
grep -Fq 'bytes.Buffer (addressable zero locals, no value copies)' "$w/rust/go2rust-stdlib-adapters.json"
test -f "$w/rust/go2rust-owned-buffer.json"
native() {
 local mode=$1 flags=()
 if [[ $mode == release ]]; then flags+=(--release); fi
 (cd "$w/rust"; RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet --target-dir "$w/target" "${flags[@]}")
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/target/$mode/go2rust-output")
}
for mode in debug release; do
 native "$mode" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
# A non-ASCII encoder that reserves only the encoded bytes still returns
# correct text, but it stores a different externally visible capacity.
sed -i 's/let reserved = if (rune as u32) < 0x80 { 1 } else { 4 };/let reserved = bytes.len();/' "$w/rust/src/go_io.rs"
native debug >"$w/short-reserve"
if cmp -s "$w/go.out" "$w/short-reserve"; then exit 1; fi
grep -Fxq 'rune 3 955 3 false 2 true 2 3 6604 0 3 false' "$w/short-reserve"
cp "$w/go/main.go" "$w/base.go"
deny() {
 cp "$w/base.go" "$w/go/main.go"
 printf '\n%s\n' "$2" >>"$w/go/main.go"
 (cd "$w/go"; go test "${flags[@]}" -count=1 .) >/dev/null
 if translate "$1" >"$w/$1.log" 2>&1; then echo "unexpectedly translated $1" >&2; exit 1; fi
 grep -Fq "$3" "$w/$1.log" || { cat "$w/$1.log"; exit 1; }
 test ! -e "$w/$1"
}
deny dual 'func dual() []byte {var b bytes.Buffer; p:=&b; p.WriteRune(120); return b.Bytes()}' \
 'owned bytes.Buffer cannot be copied, captured, or passed by address'
deny seeded-write 'func seed(b []byte) []byte {return bytes.NewBuffer(b).Bytes()}' \
 'bytes.NewBuffer graphs do not yet admit bytes.Buffer writes or Writer coercions'
deny dynamic-cap 'func capUnknown(s string) int {dst:=[]byte(s); return cap(dst)}' \
 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
echo 'PASS: 180 observable native mixed-buffer records/profile, pinned rune reservation, self/other transfer, active aliases, and exclusive/mutation/capacity refusals'
