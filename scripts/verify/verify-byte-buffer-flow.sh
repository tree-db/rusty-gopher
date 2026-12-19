#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go/core" "$w/tools" "$w/home/tmp" "$w/scope"
printf 'module example.org/buffer-flow\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/oracle/byte-buffer-flow/core.go.in" "$w/go/core/core.go"
cp "$d/oracle/byte-buffer-flow/native.go.in" "$w/go/main.go"
(cd "$w/go"; go run -p 1 -buildvcs=false .) >"$w/go.out"
sed '/^ALLOC /d' "$w/go.out" >"$w/expected"
test "$(grep -c '^B ' "$w/expected")" -eq 128
test "$(grep -c '^S ' "$w/expected")" -eq 25
grep -Fxq 'NIL false false 610d' "$w/expected"
grep -Fxq 'NIL true true 6100' "$w/expected"
grep '^ALLOC Go ' "$w/go.out"
compiler=${BUFFER_COMPILER:-"$w/gopher"}
if [[ -z ${BUFFER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
"$compiler" translate --source "$w/go" --package ./core --append-profile go1.26.3-linux-amd64-v1-heap --tests omit --postprocess none --out "$w/rust"
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/byte-buffer-flow/native.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --offline --locked --quiet --bin check "$@")
}
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args+=(--release)
 native "${args[@]}" >"$w/rust.out"
 sed '/^ALLOC /d' "$w/rust.out" >"$w/actual"
 cmp "$w/expected" "$w/actual"
 grep '^ALLOC Rust ' "$w/rust.out"
done
# An alias-reading source whose drain merely counts bytes is not equivalent.
sed -i 's/if n != 0 \&\& !same/if n != 0 \&\& false/' "$w/rust/src/go_io.rs"
if native >"$w/wrong"; then
 sed '/^ALLOC /d' "$w/wrong" >"$w/wrong.result"
 if cmp -s "$w/expected" "$w/wrong.result"; then exit 1; fi
else
 # The independent phase after display also asserts transferred bytes.
 test "$(grep -c '^B ' "$w/wrong")" -eq 128
fi
printf 'module example.org/buffer-scope\ngo 1.26.0\n' >"$w/scope/go.mod"
reject() {
 local case="$1" reason="$2" output="$3"
 (cd "$w/scope"; go run -p 1 -buildvcs=false .) >"$w/scope.go.out"
 grep -Fxq "$output" "$w/scope.go.out"
 if "$compiler" translate --source "$w/scope" --package . --append-profile go1.26.3-linux-amd64-v1-heap --tests omit --postprocess none --out "$w/$case" >"$w/failure" 2>&1; then exit 1; fi
 test ! -e "$w/$case"
 grep -Fq "$reason" "$w/failure"
}
cat >"$w/scope/main.go" <<'GO'
package main
import ("bytes"; "fmt")
func main(){
  backing:=make([]byte,0,4)
  b:=bytes.NewBuffer(backing)
  held:=backing[:cap(backing)]
  b.WriteRune('z')
  fmt.Println(held[0])
}
GO
reject retained 'bytes.NewBuffer graphs do not yet admit bytes.Buffer writes or Writer coercions' 122
cat >"$w/scope/main.go" <<'GO'
package main
import ("bytes"; "fmt")
func main(){
 var b bytes.Buffer
 c:=b
 c.WriteRune('g')
 fmt.Println(c.Len())
}
GO
reject value-copy 'bytes.Buffer cannot be assigned by value' 1
cat >"$w/scope/main.go" <<'GO'
package main
import ("bytes"; "fmt"; "io")
func relay(w io.Writer) int64 { var b bytes.Buffer; b.WriteRune('g'); n,_:=b.WriteTo(w); return n }
func main(){ var b bytes.Buffer; fmt.Println(relay(&b)) }
GO
reject opaque-destination 'WriteTo requires an exact concrete' 1
echo 'PASS: 128 buffer flow cases/profile, nil argument and self-transfer order, exhaustive valid Unicode and boundary spacing, dropped-transfer mutant and three valid-Go scope refusals'
