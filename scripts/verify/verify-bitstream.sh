#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
arch="$d/upstream/go-bitstream"
(
 cd "$arch"; sha256sum -c SHA256SUMS
 test "$(git hash-object bitstream.go)" = bb817c3438869aa462079c78832a06a4dc2864b9
 test "$(git hash-object bitstream_test.go)" = 8390d5546d9783a80a0c8a97b0ea14c557aa8ea0
 test "$(git hash-object LICENSE)" = 039a2e4c0be1af0ae4d20b4637f1fee237f83fdc
)
mkdir -p "$w/go/cmd/corpus" "$w/tools" "$w/home/tmp" "$w/scope/probe"
cp "$arch/"{go.mod,bitstream.go,bitstream_test.go} "$w/go/"
cp "$d/oracle/bitstream/native.go.in" "$w/go/cmd/corpus/main.go"
flags=(-p 1 -buildvcs=false -gcflags=all=-d=variablemakethreshold=0)
(cd "$w/go"; go test "${flags[@]}" -v -count=1 .) >"$w/original.log"
test "$(grep -c '^--- PASS: Test' "$w/original.log")" -eq 6
(cd "$w/go"; go run "${flags[@]}" ./cmd/corpus) >"$w/expected"
test "$(grep -c '^W ' "$w/expected")" -eq 256
test "$(grep -c '^R ' "$w/expected")" -eq 256
test "$(grep -c '^B ' "$w/expected")" -eq 192
test "$(wc -l <"$w/expected")" -eq 708
grep -Fxq 'SEED 0811210b 2/3/false:1121' "$w/expected"
grep -Fxq 'EOFPAIR 183 - 0 eof 0 eof' "$w/expected"
compiler=${BITSTREAM_COMPILER:-"$w/gopher"}
if [[ -z ${BITSTREAM_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for output in rust repeat; do
 "$compiler" translate --source "$w/go" --package . --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/$output"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq -x target "$d/generated/bitstream" "$w/rust"
python3 - "$w/rust" <<'PY'
import json,sys
from pathlib import Path
p=Path(sys.argv[1])
m=json.loads((p/'go2rust-manifest.json').read_text())
assert {(r["go"],r["rust"],r["role"]) for r in m["files"]}=={
 ("bitstream.go","src/ported/bitstream.rs","production"),
 ("bitstream_test.go","src/ported/bitstream_test.rs","test")}
a=json.loads((p/'go2rust-stdlib-adapters.json').read_text())
assert "bytes.Buffer.Bytes (aliased byte view, pinned growth)" in a["provided"]
PY
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/rust/src/lib.rs")
test -n "$mod"
mkdir "$w/rust/src/bin"
sed "s/PACKAGE/$mod/" "$d/oracle/bitstream/probe.rs" >"$w/rust/src/bin/check.rs"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native() {
 local dir="$1"; shift
 (cd "$w/$dir"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" "$@")
}
for profile in debug release; do
 args=(); [[ "$profile" != release ]] || args+=(--release)
 native rust test --offline --locked --lib "${args[@]}" >"$w/native-tests"
 grep -Fq '6 passed; 0 failed' "$w/native-tests"
 native rust run --offline --locked --quiet --bin check "${args[@]}" >"$w/actual"
 cmp "$w/expected" "$w/actual" || { diff -u "$w/expected" "$w/actual" | head -80; exit 1; }
done
# Make a capacity-matched copy instead of the visible backing, and
# require a compilable negative control to be detected by raw aliases.
python3 - "$w/rust/src/go_io.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
target="self.0.with(|b| b.data.view(Some(b.off), None, None))"
assert s.count(target)==1
p.write_text(s.replace(target,"""self.0.with(|b| {
 let view = b.data.view(Some(b.off), None, None);
 if view.is_nil() { return Slice::default(); }
 let detached = Slice::make(view.len() as usize, Some(view.cap() as usize));
 detached.copy_from(view);
 detached
})"""))
PY
native rust run --offline --locked --quiet --bin check >"$w/snapshot-mutant"
test "$(wc -l <"$w/snapshot-mutant")" -eq 708
if cmp -s "$w/expected" "$w/snapshot-mutant"; then exit 1; fi
grep -Fxq 'SEED 0809210b 2/3/false:0921' "$w/snapshot-mutant"
# Mutation in the actual package: disable writes of one bits, leaving the
# unchanged test to detect the wrong bit flow.
python3 - "$w/rust/src/ported/bitstream.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i,j=s.index('pub fn g_WriteBit('),s.index('pub fn g_WriteByte(')
a=s[i:j]
assert a.count('if g_bit {')==1
p.write_text(s[:i]+a.replace('if g_bit {','if false {')+s[j:])
PY
if native rust test --offline --locked --lib g_TestBitStreamEOF >"$w/bits-mutant" 2>&1; then
 echo 'incorrect bit output survived the original test' >&2; exit 1
fi
grep -Fq 'bad return from 4 read bytes' "$w/bits-mutant"
printf 'module example.org/bitstream-buffer-order\ngo 1.26.0\n' >"$w/scope/go.mod"
cat >"$w/scope/probe/probe.go" <<'GO'
package probe
import ("bytes";"io")
func ByteFlow()(byte,error,byte,error,int,int,bool) {
	b:=new(bytes.Buffer)
	b.Write([]byte{'X'})
	old:=b.Bytes()
	old[0]='q'
	var input io.ByteReader=b
	x,e:=input.ReadByte()
	y,f:=input.ReadByte()
	view:=b.Bytes()
	return x,e,y,f,len(view),cap(view),view==nil
}
func marker(s []byte) int { s[0]=97; return 1 }
func choose(d int, b []byte) int { return len(b) }
func hold(d int, a int, b *bytes.Buffer) *bytes.Buffer { return b }
func Check(d int, s []byte, b *bytes.Buffer) int {
	m:=marker(s)
	q:=1/d
	return choose(q, hold(1,m,b).Bytes())
}
GO
cat >"$w/scope/main.go" <<'GO'
package main
import ("bytes";"fmt";"io"; p "example.org/bitstream-buffer-order/probe")
func main() {
	x,e,y,f,n,k,empty:=p.ByteFlow()
	fmt.Println(x,e==nil,y,f==io.EOF,n,k,empty)
	s:=[]byte{0}
	defer func(){ fmt.Println(recover()!=nil,s[0]) }()
	p.Check(0,s,new(bytes.Buffer))
}
GO
(cd "$w/scope"; go run "${flags[@]}" .) >"$w/trace"
grep -Fxq '113 true 0 true 0 64 false' "$w/trace"
grep -Fxq 'true 97' "$w/trace"
cp "$w/scope/probe/probe.go" "$w/probe-staged"
translate_probe(){
 "$compiler" translate --source "$w/scope" --package ./probe --tests omit --postprocess none \
  --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/$1"
}
translate_probe staged
mod=$(sed -n 's/^.*pub mod \(p_[a-f0-9]*\);$/\1/p' "$w/staged/src/lib.rs")
mkdir "$w/staged/src/bin"
cat >"$w/staged/src/bin/order.rs" <<'RS'
use go2rust_output::{go_io::{self,BytesBuffer},go_slice::Slice,PACKAGE::{g_Check,g_ByteFlow}};
use std::{panic::{catch_unwind,AssertUnwindSafe},rc::Rc};
fn main() {
 std::panic::set_hook(Box::new(|_|()));
 let (x,e,y,f,n,k,empty)=g_ByteFlow();
 println!("{x} {} {y} {} {n} {k} {empty}",e.is_none(),Rc::ptr_eq(&f.unwrap(),&go_io::eof().unwrap()));
 let t=Slice::literal(vec![0]);
 let yes=catch_unwind(AssertUnwindSafe(||g_Check(0,t.clone(),BytesBuffer::new()))).is_err();
 println!("{yes} {}",t.get(0));
}
RS
sed -i "s/PACKAGE/$mod/" "$w/staged/src/bin/order.rs"
native staged run --offline --locked --quiet --bin order >"$w/rust-trace"
cmp "$w/trace" "$w/rust-trace"
for body in 'return choose(1/d,hold(1,marker(s),b).Bytes())' 'return len(hold(1/d,marker(s),b).Bytes())'; do
 sed '/func Check(/,$d' "$w/probe-staged" >"$w/scope/probe/probe.go"
 printf 'func Check(d int,s []byte,b *bytes.Buffer) int { %s }\n' "$body" >>"$w/scope/probe/probe.go"
 (cd "$w/scope"; go run "${flags[@]}" .) >"$w/raw-trace"
 cmp "$w/trace" "$w/raw-trace"
 if translate_probe order-unresolved >"$w/order-diag" 2>&1; then exit 1; fi
 grep -Eq 'buffered I/O or Unicode adapter operands|stream receiver mixes calls with potentially trapping operands' "$w/order-diag"
 test ! -e "$w/order-unresolved"
done
cat >"$w/scope/probe/probe.go" <<'GO'
package probe
import "bytes"
func F(b *bytes.Buffer) []byte {return b.Bytes()}
GO
if "$compiler" translate --source "$w/scope" --package ./probe --out "$w/no-profile" >"$w/denied" 2>&1; then exit 1; fi
grep -Fq 'Buffer.Bytes requires the pinned append heap profile' "$w/denied"
test ! -e "$w/no-profile"
cat >>"$w/scope/probe/probe.go" <<'GO'
func G(body []byte) []byte {
 b:=bytes.NewBuffer(body)
 b.Write([]byte{37})
 return F(b)
}
GO
(cd "$w/scope"; go test "${flags[@]}" ./probe) >/dev/null
if translate_probe seeded-write >"$w/denied" 2>&1; then exit 1; fi
grep -Fq 'bytes.NewBuffer graphs do not yet admit bytes.Buffer writes or Writer coercions' "$w/denied"
test ! -e "$w/seeded-write"
echo 'PASS: both untouched Bitstream files, all 6 tests, 708 differential records/profile, genuine live backing and growth, EOF+count, two mutants and exact order/profile/seed refusals'
