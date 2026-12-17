#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")" && pwd)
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
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust=-l -o "$compiler" .)
fi
for out in stock stock-repeat; do
 "$compiler" translate --source "$w/source" --package ./issue19710 --tests include --postprocess none --out "$w/$out"
done
diff -rq "$w/stock" "$w/stock-repeat"
diff -rq "$d/generated/go-issue19710" "$w/stock"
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
for name in good panic_body panic_argument named indirect pointer unproven recursive mixed closure byte_defer byte_print float_print test_only; do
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
}
func finish(m map[int]int){defer delete(m,1)}
GO
for pkg in good panic_body panic_argument; do
 (cd "$w/cases"; go build -p 1 -buildvcs=false -o "$w/$pkg-go" "./$pkg")
 "$compiler" translate --source "$w/cases" --package "./$pkg" --tests omit --postprocess none --out "$w/$pkg-rust"
 if [[ $pkg == good ]]; then
  "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1
  cmp "$w/$pkg-expected" "$w/$pkg-go.log"
 else
  if "$w/$pkg-go" >"$w/$pkg-go.log" 2>&1; then exit 1; fi
  grep '^TRACE ' "$w/$pkg-go.log" | cmp "$w/$pkg-expected" -
 fi
done
(cd "$w/cases"; go test -p 1 -count=1 ./test_only)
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

rm -rf "$w/cases"
for mode in debug release; do
 args=(); [[ "$mode" == debug ]] || args+=(--release)
 native "$w/stock" run --offline --locked --quiet "${args[@]}" >"$w/stock-$mode.log" 2>&1
 cmp "$w/stock-go.log" "$w/stock-$mode.log"
 native "$w/good-rust" run --offline --locked --quiet "${args[@]}" >"$w/good-$mode.log" 2>&1
 cmp "$w/good-expected" "$w/good-$mode.log"
 for pkg in panic_body panic_argument; do
  if native "$w/$pkg-rust" run --offline --locked --quiet "${args[@]}" >"$w/$pkg-$mode.log" 2>&1; then exit 1; fi
  grep '^TRACE ' "$w/$pkg-$mode.log" | cmp "$w/$pkg-expected" -
 done
 native "$w/test-native" build --offline --locked --quiet "${args[@]}"
 native "$w/test-native" test --offline --locked --lib "${args[@]}" >"$w/test-only-$mode"
 grep -Fq '1 passed; 0 failed' "$w/test-only-$mode"
done

# Optional artifact includes every generated Rust file for the original
# program and the executable positive controls, before mutating the stock one.
if [[ -n ${STATIC_DEFER_REPLAY_OUT:-} ]]; then
 mkdir "$STATIC_DEFER_REPLAY_OUT"
 for name in stock good-rust panic_body-rust panic_argument-rust test-native; do
  mkdir "$STATIC_DEFER_REPLAY_OUT/$name"
  cp -R "$w/$name/"{Cargo.toml,Cargo.lock,go2rust-manifest.json,src} "$STATIC_DEFER_REPLAY_OUT/$name/"
 done
 cp "$w/"{good,panic_body,panic_argument}-expected "$STATIC_DEFER_REPLAY_OUT/"
fi

# Rust abort mode cannot uphold the promised panic cleanup. Detect it,
# and prove the original stock self-check sees a deliberately broken stack.
if native "$w/stock" rustc --offline --locked -- -Cpanic=abort >"$w/abort-mode" 2>&1; then exit 1; fi
grep -Fq 'Go static defer requires Rust panic=unwind' "$w/abort-mode"
sed -i 's/action();/drop(action);/' "$w/stock/src/go_defer.rs"
if native "$w/stock" run --offline --locked --quiet >"$w/mutant" 2>&1; then exit 1; fi
grep -Fxq 'got 3 want 0' "$w/mutant"
echo 'PASS: original issue19710 and its mutation control, Go-free debug/release; exact cleanup ABI traces, two unwind controls, test-only lifecycle, 10 admission refusals, and Rust abort-mode refusal'
