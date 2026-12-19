#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOPROXY=off GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOAMD64=v1
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
mkdir -p "$w/source" "$w/tools" "$w/home/tmp"
cp -R "$d/upstream/go-issue19710/." "$w/source/"
(
 cd "$w/source"; sha256sum -c SHA256SUMS
 cmp issue19710/issue19710.go "$(go env GOROOT)/test/fixedbugs/issue19710.go"
 go build -p 1 -buildvcs=false -o "$w/stock-go" ./issue19710
)
"$w/stock-go" >"$w/stock-go.log" 2>&1
test ! -s "$w/stock-go.log"
compiler=${STATIC_DEFER_COMPILER:-"$w/go2rust"}
if [[ -z ${STATIC_DEFER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for out in stock stock-repeat; do
 "$compiler" translate --source "$w/source" --package ./issue19710 --tests include --postprocess none --out "$w/$out"
done
diff -rq "$w/stock" "$w/stock-repeat"
compare_archive(){
 local archive=$1 snapshot=$2
 mkdir "$snapshot"
 # Only Cargo's real top-level target directory is outside the checked
 # archive. A nested target, root file/symlink, manifest or source is not.
 find "$archive" -mindepth 1 -maxdepth 1 ! \( -name target -type d \) -exec cp -a -t "$snapshot" -- {} +
 diff -rq "$snapshot" "$w/stock"
}
compare_archive "$d/generated/go-issue19710" "$w/archive-source"
mkdir "$w/archive-source/target"
printf 'Cargo build output\n' >"$w/archive-source/target/cache"
compare_archive "$w/archive-source" "$w/only-root-target"
mkdir "$w/archive-source/src/target"
printf 'untracked nested source\n' >"$w/archive-source/src/target/source"
if compare_archive "$w/archive-source" "$w/nested-target" >"$w/nested-diff" 2>&1; then
 echo 'nested target must remain part of the archive comparison' >&2; exit 1
fi
grep -Fq "Only in $w/nested-target/src: target" "$w/nested-diff"
python3 - "$w/stock/go2rust-manifest.json" <<'PY'
import json,sys
m=json.load(open(sys.argv[1]))
assert len(m["files"])==1
f=m["files"][0]
assert (f["go"], f["rust"], f["role"], f["sha256"])==(
 "issue19710/issue19710.go", "src/ported/issue19710/issue19710.rs", "production",
 "27553d6a258a3a1c9113eb2717a8ad907092e82b036c285041da112f01eeff91")
assert not m["not_selected"]
PY
rm -rf "$w/source"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}

# Supplement the saved regression with independently readable input/output
# checks for ordinary return, fallthrough, fresh loop arguments, evaluated
# receiver and arguments, nested helpers, nil maps, alias and rebinding.
mkdir -p "$w/cases"
printf 'module example.invalid/defer-control\ngo 1.26.0\n' >"$w/cases/go.mod"
for name in good panic_body panic_argument named indirect pointer unproven recursive mixed closure byte_defer byte_print float_print test_only plain_helper adapter_helper plain_print ordered ordinary test_arg_order test_child_order receiver_order; do
 mkdir "$w/cases/$name"
done
cat >"$w/cases/good/p.go" <<'GO'
package main
type Tag struct{ Id int }
func log(note string, n int) { println(note,n) }
func (g Tag) out(note string, n int) {println(note,g.Id,n)}
func computed(note string, x int) int {println(note,x); return x}
func receiver(id int) Tag {println("receiver evaluated",id); return Tag{id}}
func remove(m map[int]int,k int,enabled bool) {if enabled {removeDirect(m,k)}}
func removeDirect(m map[int]int,k int) {delete(m,k)}
func ordinary() int {
 t:=Tag{3}
 defer t.out("saved value receiver",9)
 t.Id=4
 defer receiver(11).out("deferred method",computed("method argument evaluated",5))
 saved:=7
 defer log("copied",saved)
 saved=9
 for i:=0;i<3;i++ {defer log("loop",i)}
 return computed("return evaluated",t.Id)
}
func fallthroughCase() {defer log("fallthrough cleanup",1); println("fallthrough body")}
func maps() (map[int]int,map[int]int) {
 m:=map[int]int{1:21,2:22}
 k:=1
 defer delete(m,k)
 defer remove(m,2,true)
 var nilMap map[int]int
 defer delete(nilMap,1)
 old:=m
 k=2
 m=map[int]int{1:31,2:32}
 defer remove(m,2,false)
 return old,m
}
func main() {
 got:=ordinary()
 println("returned",got)
 fallthroughCase()
 a,b:=maps()
 println("maps",len(a),a[1],a[2],len(b),b[1],b[2])
 println("exact bytes",false,int8(-8),uint64(18446744073709551615),"A\xffB")
 println()
}
GO
cat >"$w/good-expected" <<'OUT'
receiver evaluated 11
method argument evaluated 5
return evaluated 4
loop 2
loop 1
loop 0
copied 7
deferred method 11 5
saved value receiver 3 9
returned 4
fallthrough body
fallthrough cleanup 1
maps 0 0 0 2 31 32
OUT
printf 'exact bytes false -8 18446744073709551615 A\377B\n\n' >>"$w/good-expected"
cat >"$w/cases/panic_body/p.go" <<'GO'
package main
func log(s string){println("TRACE",s)}
func outer(){defer log("outer"); inner()}
func inner(){
 defer log("first")
 defer log("second")
 println("TRACE","body")
 panic("original-body-panic")
}
func main(){outer()}
GO
cat >"$w/cases/panic_argument/p.go" <<'GO'
package main
func log(s string){println("TRACE",s)}
func fail() string{println("TRACE","argument evaluated");panic("registration-panic")}
func main(){
 defer log("registered")
 defer log(fail())
 println("TRACE","not reached")
}
GO
cat >"$w/panic_body-expected" <<'OUT'
TRACE body
TRACE second
TRACE first
TRACE outer
OUT
cat >"$w/panic_argument-expected" <<'OUT'
TRACE argument evaluated
TRACE registered
OUT
cat >"$w/cases/named/p.go" <<'GO'
package named
func F()(count int) { m:=map[int]int{1:2}; defer delete(m,1); return len(m) }
GO
cat >"$w/cases/indirect/p.go" <<'GO'
package indirect
func F(){ f:=func(){println("unproven callback")}; defer f() }
GO
cat >"$w/cases/pointer/p.go" <<'GO'
package pointer
type P struct{ X int }
func(p *P) clean(){ println(p.X) }
func F(p *P){ defer p.clean() }
GO
cat >"$w/cases/unproven/p.go" <<'GO'
package unproven
func maybePanic(x int){println(10/x)}
func F(x int){defer maybePanic(x); panic("body")}
GO
cat >"$w/cases/recursive/p.go" <<'GO'
package recursive
func repeat(){repeat()}
func F(){defer repeat()}
GO
cat >"$w/cases/mixed/p.go" <<'GO'
package mixed
func sink(a,b int){println(a,b)}
func mark()int{println("effect");return 1}
func F(k int){defer sink(10/k,mark())}
GO
cat >"$w/cases/closure/p.go" <<'GO'
package closure
func F(){defer func(){recover()}()}
GO
cat >"$w/cases/byte_defer/p.go" <<'GO'
package byte_defer
func D(m map[int]int){defer delete(m,1)}
func Capacity(s string)int{b:=[]byte(s);return cap(b)}
GO
cat >"$w/cases/byte_print/p.go" <<'GO'
package byte_print
func D(){println("line")}
func Capacity(s string)int{b:=[]byte(s);return cap(b)}
GO
cat >"$w/cases/float_print/p.go" <<'GO'
package float_print
func F(){ println(1.25) }
GO
cat >"$w/cases/plain_helper/p.go" <<'GO'
package main
func log(x int){println(x)}
func bad(d int)int{return 10/d+mark()}
func mark()int{defer log(1);return 1}
func main(){defer log(2);defer log(bad(0))}
GO
cat >"$w/cases/adapter_helper/p.go" <<'GO'
package main
import "io"
type source struct { n int }
func log(x int){println(x)}
func bad(d int)int{return 10/d+mark()}
func mark()int{
 r:=&source{1}
 data,_:=io.ReadAll(r)
 return len(data)
}
func (r *source) Read(dst []byte)(int,error){
 defer log(r.n)
 return 0,io.EOF
}
func main(){defer log(2);defer log(bad(0))}
GO
cat >"$w/cases/plain_print/p.go" <<'GO'
package main
func mark()int{println(7);return 1}
func bad(d int)int{return 10/d+mark()}
func main(){bad(0)}
GO
cat >"$w/cases/ordered/p.go" <<'GO'
package main
func log(x int){println(x)}
func mark(x int)int{defer log(x);return x}
func constant()int{return 10/2+mark(3)}
func staged(d int)int{v:=mark(4);return 10/d+v}
func main(){println(constant());println(staged(2))}
GO
printf '3\n8\n4\n9\n' >"$w/ordered-expected"
cat >"$w/cases/ordinary/p.go" <<'GO'
package main
import "fmt"
func println()int{return 1}
func probe(d int)int{return 10/d+println()}
func main(){fmt.Println(probe(2))}
GO
cat >"$w/cases/ordinary/p_test.go" <<'GO'
package main
import "testing"
func TestOrdinary(t *testing.T){if probe(2)!=6{t.Fatal("bad probe")}}
GO
printf '6\n' >"$w/ordinary-expected"
cat >"$w/cases/test_only/p.go" <<'GO'
package test_only
func Seed()map[int]int {return map[int]int{1:2}}
GO
cat >"$w/cases/test_only/p_test.go" <<'GO'
package test_only
import "testing"
func TestLocal(t *testing.T) {
 m:=Seed()
 finish(m)
 if len(m)!=0 {t.Fatal("cleanup did not run")}
 t.Log(one())
 forward:=func(c *testing.T){c.Log(one())}
 forward(t)
 t.Run("child",func(c *testing.T){c.Log(one())})
}
func finish(m map[int]int){defer delete(m,1)}
func report(n int){println("HARNESS ARGUMENT",n)}
func one()int{defer report(1);return 1}
GO
cat >"$w/cases/test_arg_order/p.go" <<'GO'
package test_arg_order
GO
cat >"$w/cases/test_arg_order/p_test.go" <<'GO'
package test_arg_order
import "testing"
func mark()int{println("ARGUMENT EFFECT");return 1}
func zero()int{return 0}
func TestOrder(t *testing.T){d:=zero();t.Log(10/d,mark())}
GO
cat >"$w/cases/test_child_order/p.go" <<'GO'
package test_child_order
GO
cat >"$w/cases/test_child_order/p_test.go" <<'GO'
package test_child_order
import "testing"
func mark()int{println("CHILD ARGUMENT EFFECT");return 1}
func zero()int{return 0}
func TestOrder(t *testing.T){
 t.Run("child",func(c *testing.T){d:=zero();c.Log(10/d,mark())})
}
GO
cat >"$w/cases/receiver_order/p.go" <<'GO'
package receiver_order
GO
cat >"$w/cases/receiver_order/p_test.go" <<'GO'
package receiver_order
import "testing"
type Logger struct{ X int }
func (r Logger) Log(n int)int{return r.X+n}
func mark()int{println("REAL RECEIVER ARGUMENT");return 1}
func call(r *Logger)int{return r.Log(mark())}
func TestReal(t *testing.T){var r *Logger;t.Log(call(r))}
GO
for pkg in good ordered ordinary panic_body panic_argument; do
 (cd "$w/cases"; go build -p 1 -buildvcs=false -o "$w/$pkg-go" "./$pkg")
 "$compiler" translate --source "$w/cases" --package "./$pkg" --tests omit --postprocess none --out "$w/$pkg-rust"
 if [[ $pkg == good || $pkg == ordered || $pkg == ordinary ]]; then
  "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1
  cmp "$w/$pkg-expected" "$w/$pkg-go.log"
 else
  if "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1; then exit 1; fi
  grep '^TRACE ' "$w/$pkg-go.log" | cmp "$w/$pkg-expected" -
 fi
done
(cd "$w/cases"; go test -p 1 -c -o "$w/test-only-go" ./test_only)
"$w/test-only-go" -test.v >"$w/test-only-go.stdout" 2>"$w/test-only-go.stderr"
grep -Fq -- '--- PASS: TestLocal' "$w/test-only-go.stdout"
test "$(grep -Fxc 'HARNESS ARGUMENT 1' "$w/test-only-go.stderr")" = 3
"$compiler" translate --source "$w/cases" --package ./test_only --tests include --postprocess none --out "$w/test-native"

deny(){
 local pkg=$1 diagnostic=$2
 (cd "$w/cases"; go test -p 1 -c -o "$w/$pkg-go" "./$pkg") >"$w/go-check-$pkg" 2>&1
 if "$compiler" translate --source "$w/cases" --package "./$pkg" --tests omit --postprocess none --out "$w/$pkg-denied" >"$w/deny-$pkg" 2>&1; then
  echo "incorrect acceptance: $pkg" >&2; exit 1
 fi
 if ! grep -Fq "$diagnostic" "$w/deny-$pkg"; then cat "$w/deny-$pkg" >&2; exit 1; fi
 test ! -e "$w/$pkg-denied"
}
deny named 'static defer does not support named results'
deny indirect 'static defer requires direct delete or a proven non-trapping cleanup function'
deny pointer 'static defer requires direct delete or a proven non-trapping cleanup function'
deny unproven 'static defer requires direct delete or a proven non-trapping cleanup function'
deny recursive 'static defer requires direct delete or a proven non-trapping cleanup function'
deny mixed 'static defer frame mixes calls with potentially trapping operands'
deny closure 'defer/recover requires one leading typed string-error recovery into a named result'
deny byte_defer 'graph using static defer or builtin println'
deny byte_print 'graph using static defer or builtin println'
deny float_print 'builtin println supports exact integer, boolean and string values'

# Prove the old Rust output could observe the wrong failure order. These
# standalone native Go binaries must run the helper effects before the trap;
# refusal, not Rust's opposite ordering, is the current checked subset.
deny_graph_order(){
 local pkg=$1 expected=$2 diagnostic=$3; shift 3
 local go_flags=() compiler_flags=()
 if [[ "$pkg" == adapter_helper ]]; then
  go_flags+=(-gcflags=all=-d=variablemakethreshold=0)
  compiler_flags+=(--append-profile go1.26.3-linux-amd64-v1-heap)
 fi
 (cd "$w/cases"; go build -p 1 -buildvcs=false "${go_flags[@]}" -o "$w/$pkg-go" "./$pkg")
 if "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1; then exit 1; fi
 grep -E '^[0-9]+$' "$w/$pkg-go.log" | cmp "$expected" -
 grep -Fq 'panic: runtime error: integer divide by zero' "$w/$pkg-go.log"
 if "$compiler" translate --source "$w/cases" --package "./$pkg" --tests omit --postprocess none "${compiler_flags[@]}" --out "$w/$pkg-denied" >"$w/deny-$pkg" 2>&1; then
  echo "incorrect acceptance: $pkg" >&2; exit 1
 fi
 if ! grep -Fq "$diagnostic" "$w/deny-$pkg"; then cat "$w/deny-$pkg" >&2; exit 1; fi
 test ! -e "$w/$pkg-denied"
}
printf '1\n2\n' >"$w/helper-expected"
printf '7\n' >"$w/print-expected"
deny_graph_order plain_helper "$w/helper-expected" 'static defer graph mixes calls with potentially trapping operands'
deny_graph_order adapter_helper "$w/helper-expected" 'static defer graph mixes calls with potentially trapping operands'
deny_graph_order plain_print "$w/print-expected" 'builtin println graph mixes calls with potentially trapping operands'

# Only a verified testing.T handle has no receiver evaluation. Its
# arguments, and an actual method value receiver reached through a nil
# pointer, still have observable Go effect/trap ordering.
deny_test_order(){
 local pkg=$1 marker=$2 trap=$3
 (cd "$w/cases"; go test -p 1 -c -o "$w/$pkg-go" "./$pkg")
 if "$w/$pkg-go" -test.v >"$w/$pkg-go.log" 2>&1; then exit 1; fi
 grep -Fxq "$marker" "$w/$pkg-go.log"
 grep -Fq "$trap" "$w/$pkg-go.log"
 if "$compiler" translate --source "$w/cases" --package "./$pkg" --tests include --postprocess none --out "$w/$pkg-denied" >"$w/deny-$pkg" 2>&1; then
  echo "incorrect acceptance: $pkg" >&2; exit 1
 fi
 if ! grep -Fq 'builtin println graph mixes calls with potentially trapping operands' "$w/deny-$pkg"; then cat "$w/deny-$pkg" >&2; exit 1; fi
 test ! -e "$w/$pkg-denied"
}
deny_test_order test_arg_order 'ARGUMENT EFFECT' 'panic: runtime error: integer divide by zero'
deny_test_order test_child_order 'CHILD ARGUMENT EFFECT' 'panic: runtime error: integer divide by zero'
deny_test_order receiver_order 'REAL RECEIVER ARGUMENT' 'panic: runtime error: invalid memory address or nil pointer dereference'


rm -rf "$w/cases"
for mode in debug release; do
 args=(); [[ "$mode" == debug ]] || args+=(--release)
 native "$w/stock" run --offline --locked --quiet "${args[@]}" >"$w/stock-$mode.log" 2>&1
 cmp "$w/stock-go.log" "$w/stock-$mode.log"
 native "$w/good-rust" run --offline --locked --quiet "${args[@]}" >"$w/good-$mode.log" 2>&1
 cmp "$w/good-expected" "$w/good-$mode.log"
 for pkg in ordered ordinary; do
  native "$w/$pkg-rust" run --offline --locked --quiet "${args[@]}" >"$w/$pkg-$mode.log" 2>&1
  cmp "$w/$pkg-expected" "$w/$pkg-$mode.log"
 done
 for pkg in panic_body panic_argument; do
  if native "$w/$pkg-rust" run --offline --locked --quiet "${args[@]}" >"$w/$pkg-$mode.log" 2>&1; then exit 1; fi
  grep '^TRACE ' "$w/$pkg-$mode.log" | cmp "$w/$pkg-expected" -
 done
 native "$w/test-native" build --offline --locked --quiet "${args[@]}"
 native "$w/test-native" test --offline --locked --lib "${args[@]}" -- --nocapture --test-threads=1 >"$w/test-only-$mode" 2>"$w/test-only-$mode.stderr"
 grep -Fq '1 passed; 0 failed' "$w/test-only-$mode"
 test "$(grep -Fxc 'HARNESS ARGUMENT 1' "$w/test-only-$mode.stderr")" = 3
done

# Optional artifact includes every generated Rust file for the original
# program and the executable positive controls, before mutating the stock one.
if [[ -n ${STATIC_DEFER_REPLAY_OUT:-} ]]; then
 mkdir "$STATIC_DEFER_REPLAY_OUT"
 for name in stock good-rust ordered-rust ordinary-rust panic_body-rust panic_argument-rust test-native; do
  mkdir "$STATIC_DEFER_REPLAY_OUT/$name"
  cp -R "$w/$name/"{Cargo.toml,Cargo.lock,go2rust-manifest.json,src} "$STATIC_DEFER_REPLAY_OUT/$name/"
 done
 cp "$w/"{good,ordered,ordinary,panic_body,panic_argument}-expected "$STATIC_DEFER_REPLAY_OUT/"
fi

# Rust abort mode cannot uphold the promised panic cleanup. Detect it,
# and prove the original stock self-check sees a deliberately broken stack.
if native "$w/stock" rustc --offline --locked -- -Cpanic=abort >"$w/abort-mode" 2>&1; then exit 1; fi
grep -Fq 'Go static defer requires Rust panic=unwind' "$w/abort-mode"
sed -i 's/action();/drop(action);/' "$w/stock/src/go_defer.rs"
if native "$w/stock" run --offline --locked --quiet >"$w/mutant" 2>&1; then exit 1; fi
grep -Fxq 'got 3 want 0' "$w/mutant"
echo 'PASS: original issue19710 and its mutation control, Go-free debug/release; exact cleanup ABI traces, two unwind controls, test-only lifecycle and handle logging, ordered/ordinary positives, 16 admission refusals (six pinned Go failure traces), root Cargo target excluded only, and Rust abort-mode refusal'
