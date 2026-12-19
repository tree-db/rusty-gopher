#!/usr/bin/env bash
# Compare stock Go capacity before rejecting unqualified allocation shapes.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
prior=${1:-}; if [[ -n $prior ]]; then prior=$(realpath "$prior"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
test "$(rustc --version | awk '{print $2}')" = 1.93.1
g=${SCOPED_HASH_COMPILER:-"$w/gopher"}
if [[ -z ${SCOPED_HASH_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$g" .)
fi
mkdir "$w/empty"
module() {
 mkdir "$w/go-$1"
 printf 'module example.org/scoped-checksum-capacity\ngo 1.26.0\n' >"$w/go-$1/go.mod"
}
translate() {
 local gopher=$1 src=$2 out=$3 tests=$4; shift 4
 "$gopher" translate --source "$w/go-$src" --package . --tests "$tests" --postprocess none --out "$w/$out" "$@"
}
denied() {
 local id=$1 tests=$2 feature=$3 extra=() mode out
 for mode in default heap; do
  out="$id-$mode-denied"
  if [[ $mode == heap ]]; then extra=(--append-profile go1.26.3-linux-amd64-v1-heap); fi
  if translate "$g" "$id" "$out" "$tests" "${extra[@]}" >"$w/diag" 2>&1; then
   echo "published an unqualified string-to-byte conversion for $id ($mode)" >&2; exit 1
  fi
  grep -Fq "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using $feature" "$w/diag" || { cat "$w/diag"; exit 1; }
  test ! -e "$w/$out"
 done
}
native() {
 local out=$1 mode=$2 args=()
 if [[ $mode == release ]]; then args+=(--release);fi
 cargo build --offline --locked --quiet "${args[@]}" --manifest-path "$w/$out/Cargo.toml"
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/$out/target/$mode/go2rust-output")
}
checksum_negative() {
 local id=$1 decl=$2 source=$3 expected=$4 old=$5
 module "$id"
 cat >"$w/go-$id/main.go" <<GO
package main
import $decl
func Probe(s string)(uint32,int){ b:=[]byte(s); b[0]=42; $source }
func main(){ sum,n:=Probe("abc"); fmt.Println(sum,n) }
GO
 (cd "$w/go-$id"; go run -p 1 -buildvcs=false .) | grep -Fxq "$expected"
 if [[ -n $prior ]]; then
  translate "$prior" "$id" "prior-$id" omit
  for mode in debug release; do
   native "prior-$id" "$mode" >"$w/prior-$id-$mode.out"
   grep -Fxq "$old" "$w/prior-$id-$mode.out"
  done
 fi
 denied "$id" omit 'scoped checksum adapters'
}
checksum_negative fnv '("fmt"; f "hash/fnv")' 'h:=f.New32(); h.Write(b); return h.Sum32(),cap(b)' '753328660 32' '753328660 3'
checksum_negative crc '("fmt"; c "hash/crc32")' 'return c.Checksum(b,c.MakeTable(0)),cap(b)' '4294967040 8' '4294967040 3'

module unsigned
cat >"$w/go-unsigned/core.go" <<'GO'
package sample
func Cap(s string)int { b:=[]byte(s);b[0]=42;return cap(b) }
GO
cat >"$w/go-unsigned/core_test.go" <<'GO'
package sample
import ("testing";"fmt")
func TestCap(t *testing.T){
 got:=Cap("abc")
 fmt.Println("CAP",got)
 if got!=32 { t.Errorf("got HEX=%x",uint32(got)) }
}
GO
(cd "$w/go-unsigned"; go test -p 1 -buildvcs=false -v -count=1 .) >"$w/go-test.out"
grep -Fxq 'CAP 32' "$w/go-test.out"
grep -Fq -- '--- PASS: TestCap' "$w/go-test.out"
if [[ -n $prior ]]; then
 translate "$prior" unsigned prior-unsigned include
 for mode in debug release; do
  flags=();[[ $mode != release ]] || flags+=(--release)
  if cargo test --offline --locked --quiet "${flags[@]}" --manifest-path "$w/prior-unsigned/Cargo.toml" --lib -- --nocapture >"$w/hex.out" 2>&1;then exit 1;fi
  grep -Fxq 'CAP 3' "$w/hex.out"
  grep -Fxq 'got HEX=3' "$w/hex.out"
 done
fi
denied unsigned include 'unsigned hex test diagnostics'
# Omission has no newly emitted diagnostic or new capacity scope.
translate "$g" unsigned omit-unsigned omit

module good
cat >"$w/go-good/main.go" <<'GO'
package main
import ("fmt";f "hash/fnv";c "hash/crc32")
func Direct(s string)(uint32,uint32,int,bool) {
 h:=f.New32(); n,err:=h.Write([]byte(s))
 return h.Sum32(),c.Checksum([]byte(s),c.MakeTable(0)),n,err==nil
}
func Owned(s string) (uint32,uint32,int) {
 b:=make([]byte,len(s));copy(b,[]byte(s));if len(b)>0 {b[0]=42}
 h:=f.New32();h.Write(b);t:=c.MakeTable(0);return h.Sum32(),c.Checksum(b,t),cap(b)
}
func main(){
 for _,s:=range []string{"","a","abc","x\x00\xFFA","abcdefghijklmnopqrstuvwxyz0123456789"} {
  h,c,n,ok:=Direct(s);fmt.Println("direct",h,c,n,ok)
  h,c,n=Owned(s);fmt.Println("owned",h,c,n)
 }
}
GO
module ieee
cat >"$w/go-ieee/main.go" <<'GO'
package main
import ("fmt"; c "hash/crc32")
func Old(s string)(uint32,int){b:=[]byte(s);b[0]=42;return c.ChecksumIEEE(b),len(b)}
func main(){sum,n:=Old("abc");fmt.Println(sum,n)}
GO
for id in good ieee; do
 (cd "$w/go-$id"; go run -p 1 -buildvcs=false .) >"$w/native-$id.out"
 translate "$g" "$id" "fixed-$id" omit
 rm -r "$w/go-$id"
 for mode in debug release; do
  native "fixed-$id" "$mode" >"$w/native-$id-$mode.out"
  cmp "$w/native-$id.out" "$w/native-$id-$mode.out"
 done
done
test "$(wc -l <"$w/native-good.out")" -eq 10
echo 'PASS: FNV, CRC and unsigned-hex capacity mismatches refuse atomically in both CLI profiles; ten direct/owned checksum rows and legacy IEEE match Go-free Rust debug/release'
