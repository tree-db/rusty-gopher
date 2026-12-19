#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
source=$(cd "${1:-$d/upstream/go-varint}" && pwd)
w=$(mktemp -d)
trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
(
 cd "$source"
 sha256sum -c "$d/upstream/go-varint/SHA256SUMS"
 test "$(git hash-object varint.go)" = 47340d9b2942c84de3ca4d0c47cb4b18d277ad32
 test "$(git hash-object varint_test.go)" = 89f5921cb896e30e5d2465959094d2be6808991a
 test "$(git hash-object go.mod)" = f32e76408e45ab9f0368253ff776c5102e2106e0
)
mkdir -p "$w/go/cmd/probe" "$w/tools" "$w/home/tmp" "$w/scope"
cp "$source/"{go.mod,varint.go,varint_test.go} "$w/go/"
cp "$d/oracle/varint/probe.go.in" "$w/go/cmd/probe/main.go"
go_flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go test "${go_flags[@]}" -count=1 -v .) >"$w/go-tests"
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 7
(cd "$w/go"; go build "${go_flags[@]}" -o "$w/go-probe" ./cmd/probe)
python3 "$d/oracle/varint/input.py" "$w/tape"
"$w/go-probe" <"$w/tape" >"$w/native-go"
grep '^ROW ' "$w/native-go" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 8196
grep '^ALLOC Go .*per read; sum 65$' "$w/native-go"
compiler=${VARINT_COMPILER:-"$w/gopher"}
if [[ -z ${VARINT_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for out in rust repeat; do
 "$compiler" translate --source "$w/go" --package . --tests include --postprocess none \
  --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq -x target "$d/generated/go-varint" "$w/rust"
python3 - "$w/rust/go2rust-manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
assert {(x["go"],x["role"]) for x in m["files"]}=={("varint.go","production"),("varint_test.go","test")}
assert not m["not_selected"]
PY
mkdir "$w/rust/src/bin"
cp "$d/oracle/varint/probe.rs" "$w/rust/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local p="$1"; shift
 (cd "$w/$p"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 \
   CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for profile in debug release; do
 flags=(); if [[ "$profile" == release ]]; then flags+=(--release); fi
 native rust test --offline --locked --lib "${flags[@]}" >"$w/$profile.tests"
 grep -Fq '7 passed; 0 failed' "$w/$profile.tests"
 native rust run --offline --locked --quiet --bin probe "${flags[@]}" <"$w/tape" >"$w/result"
 grep '^ROW ' "$w/result" >"$w/actual"
 cmp "$w/expected" "$w/actual" || { diff -u "$w/expected" "$w/actual" | head -100; exit 1; }
 grep '^ALLOC Rust .*total in 64 reads; sum 65$' "$w/result"
done

# Corrupt the actual emitted slice decoder, not the external oracle, and
# verify that the upstream nonminimal-encoding test catches the bad port.
python3 - "$w/rust/src/ported/varint.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a,b=s.index("pub fn g_FromUvarint("),s.index("pub fn g_ReadUvarint(")
part=s[a:b]
old="(g_b == (0u8))"
assert part.count(old)==1
p.write_text(s[:a]+part.replace(old,"(g_b == (1u8))")+s[b:])
PY
if native rust test --offline --locked --lib g_TestNotMinimal >"$w/wrong" 2>&1; then
 echo "wrong nonminimal decoder survived the upstream test" >&2; exit 1
fi
grep -Fq "expected an error" "$w/wrong"

# This is valid original Go. NewBuffer plus a writer is not the certified
# reader-only graph and must stop before any generated crate is published.
printf 'module example.org/varint-scope\ngo 1.26.0\n' >"$w/scope/go.mod"
cat >"$w/scope/main.go" <<'GO'
package main
import ("bytes"; "io"; "fmt")
func write(b *bytes.Buffer) { var w io.Writer = b; w.Write([]byte("add")) }
func main() { b:=bytes.NewBuffer([]byte("seed")); write(b); fmt.Println(b.String()) }
GO
(cd "$w/scope"; go run "${go_flags[@]}" .) >"$w/scope.out"
grep -Fxq 'seedadd' "$w/scope.out"
if "$compiler" translate --source "$w/scope" --package . --tests omit --postprocess none \
 --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/denied" >"$w/scope-denied" 2>&1; then exit 1; fi
grep -Fq 'bytes.NewBuffer graphs do not yet admit bytes.Buffer writes or Writer coercions' "$w/scope-denied"
test ! -e "$w/denied"

# Independent tiny direct caller shows the bit-width adapter works without
# a ByteReader, a varint slice, or a special package name.
cat >"$w/scope/main.go" <<'GO'
package main
import ("fmt"; "math/bits")
func main() { fmt.Println(bits.Len64(0),bits.Len64(1),bits.Len64(1<<63)) }
GO
"$compiler" translate --source "$w/scope" --package . --tests omit --postprocess none --out "$w/bits"
test "$(native bits run --offline --locked --quiet)" = '0 1 64'
# Exercise compiler-side typed nil conversion and the alternative tagged
# Go-error ABI in the same generated crate as ByteReader.
cat >"$w/scope/main.go" <<'GO'
package main
import ("bytes"; "encoding/binary"; "fmt"; "io")
type Mark int64
func (m Mark) Error() string { return "mark" }
func mark() error { return Mark(1) }
func main() {
 var empty io.ByteReader
 var nilBuffer *bytes.Buffer
 var present io.ByteReader = nilBuffer
 partial := bytes.NewBuffer([]byte{0x81})
 value, err := binary.ReadUvarint(partial)
 b := []byte{255,255,255,255,255,255,255,255,255,7}
 _, first := binary.ReadUvarint(bytes.NewReader(b))
 _, second := binary.ReadUvarint(bytes.NewReader(b))
 fmt.Println(empty==nil,present==nil,value,err==io.ErrUnexpectedEOF,mark()==mark(),first==second)
}
GO
(cd "$w/scope"; go run "${go_flags[@]}" .) >"$w/mixed-go"
"$compiler" translate --source "$w/scope" --package . --tests omit --postprocess none --out "$w/mixed"
native mixed run --offline --locked --quiet >"$w/mixed-rust"
cmp "$w/mixed-go" "$w/mixed-rust"
echo 'PASS: complete unchanged go-varint v0.0.6, all 7 originals, 8,196 raw Go/Rust records/profile, original mutant, tagged/nil ABI and typed boundary refusal'
