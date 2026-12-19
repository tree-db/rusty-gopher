#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
mkdir -p "$w/go/probe" "$w/tools" "$w/home/tmp"
printf 'module example.org/live-buffer-proof\ngo 1.26.0\n' >"$w/go/go.mod"
compiler=${LIVE_BUFFER_COMPILER:-"$w/gopher"}
if [[ -z ${LIVE_BUFFER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
translate(){
 "$compiler" translate --source "$w/go" --package "$1" --tests omit \
   --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$2"
}
deny(){
 local id="$1" why="$2"
 if translate ./probe "$id" >"$w/error" 2>&1; then
  echo "incorrectly emitted $id" >&2; exit 1
 fi
 grep -Fq "$why" "$w/error" || { cat "$w/error"; exit 1; }
 test ! -e "$w/$id"
}
go_run(){
 (cd "$w/go"; go run -p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 .)
}
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 local dir="$1"; shift
 (cd "$w/$dir"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --offline --locked --quiet "$@")
}
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; p "example.org/live-buffer-proof/probe")
var keeps []byte
func main() {
	keeps=p.Open("abc")
	fmt.Println(len(keeps),cap(keeps),string(keeps))
}
GO
for name in direct-copy through-helper; do
 cat >"$w/go/probe/probe.go" <<'GO'
package probe
import "bytes"
func hidden(s string) []byte { return []byte(s) }
GO
 case "$name" in
  direct-copy) body='return bytes.NewBuffer([]byte(s)).Bytes()' ;;
  through-helper) body='return bytes.NewBuffer(hidden(s)).Bytes()' ;;
 esac
 printf '//go:noinline\nfunc Open(s string) []byte { %s }\n' "$body" >>"$w/go/probe/probe.go"
 go_run >"$w/native-cap"
 grep -Fxq '3 8 abc' "$w/native-cap"
 deny "$name" 'dynamic string-to-byte conversion may expose unmodeled slice capacity'
done
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt"; p "example.org/live-buffer-proof/probe")
func main() {
	value:=p.Open("abc")
	fmt.Println(len(value),cap(value),string(value))
}
GO
cat >"$w/go/probe/probe.go" <<'GO'
package probe
import "bytes"
func Open(s string) []byte {
	dst:=make([]byte,len(s))
	copy(dst,[]byte(s))
	b:=bytes.NewBuffer(dst)
	return b.Bytes()
}
GO
go_run >"$w/explicit.expected"
translate . explicit
native explicit >"$w/explicit.actual"
cmp "$w/explicit.expected" "$w/explicit.actual"
grep -Fxq '3 3 abc' "$w/explicit.actual"

cat >"$w/go/probe/probe.go" <<'GO'
package probe
import "bytes"
func Open(s string) []byte {
	b:=bytes.NewBuffer(nil)
	c:=bytes.NewBuffer(nil)
	c.Write([]byte("xyz"))
	b.Write([]byte(s))
	b.Write(c.Bytes())
	return b.Bytes()
}
GO
go_run >"$w/contents.expected"
translate . contents
native contents >"$w/contents.actual"
cmp "$w/contents.expected" "$w/contents.actual"
grep -Fxq '6 64 abcxyz' "$w/contents.actual"

cat >"$w/order-base" <<'GO'
package probe
import ("bytes";"io")
func mark(t []byte) []byte {t[0]=97; return []byte{3}}
func count(n int,err error)int{return n}
func both(a,b int)int{return a+b}
func relay(w io.Writer,t []byte)(int,error){return w.Write(mark(t))}
GO
cat >"$w/go/main.go" <<'GO'
package main
import ("fmt";p "example.org/live-buffer-proof/probe")
func main() {
	trace:=[]byte{0}
	defer func(){fmt.Println(recover()!=nil,trace[0])}()
	p.Check(0,trace)
}
GO
for name in concrete boxed helper; do
 cp "$w/order-base" "$w/go/probe/probe.go"
 case "$name" in
  concrete) body='return both(1/d,count(b.Write(mark(t))))' ;;
  boxed) body='var w io.Writer=b;return both(1/d,count(w.Write(mark(t))))' ;;
  helper) body='return both(1/d,count(relay(b,t)))' ;;
 esac
 printf 'func Check(d int,t []byte)int{b:=bytes.NewBuffer(nil);_=b.Bytes();%s}\n' "$body" >>"$w/go/probe/probe.go"
 go_run >"$w/old-order"
 grep -Fxq 'true 97' "$w/old-order"
 deny "$name" 'separate buffered I/O or Unicode adapter operands that mix calls with a possible trap'
done
cat "$w/order-base" >"$w/go/probe/probe.go"
cat >>"$w/go/probe/probe.go" <<'GO'
func Check(d int,t []byte)int{
 b:=bytes.NewBuffer(nil)
 _=b.Bytes()
 n:=count(relay(b,t))
 first:=1/d
 return both(first,n)
}
GO
go_run >"$w/staged.expected"
translate ./probe staged
module=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/staged/src/lib.rs")
mkdir -p "$w/staged/src/bin"
cat >"$w/staged/src/bin/check.rs" <<'RS'
use go2rust_output::{go_slice::Slice,PACKAGE::g_Check};
use std::panic::{catch_unwind,AssertUnwindSafe};
fn main(){
 std::panic::set_hook(Box::new(|_|()));
 let trace=Slice::literal(vec![0]);
 let trapped=catch_unwind(AssertUnwindSafe(||g_Check(0,trace.clone()))).is_err();
 println!("{trapped} {}",trace.get(0));
}
RS
sed -i "s/PACKAGE/$module/" "$w/staged/src/bin/check.rs"
for mode in debug release; do
 args=(); [[ $mode != release ]] || args+=(--release)
 native staged --bin check "${args[@]}" >"$w/staged.actual"
 cmp "$w/staged.expected" "$w/staged.actual"
done
echo 'PASS: escaping Go cap observations refused in direct and helper forms, explicit cap and byte-only writes preserved, concrete/boxed/helper order refusals and staged marker agree with Go'
