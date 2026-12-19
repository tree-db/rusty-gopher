#!/usr/bin/env bash
# Check actual Go 1.26.3 trap-versus-call order, not merely AST rejection.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d)
cleanup() {
 if [[ $? != 0 ]]; then
  for log in go.out go.err rust.out rust.err diag; do
   if [[ -s $w/$log ]]; then printf '=== %s ===\n' "$log" >&2; tail -14 "$w/$log" >&2; fi
  done
 fi
 rm -rf "$w"
}
trap cleanup EXIT
prior=${1:-}; if [[ -n $prior ]]; then prior=$(realpath "$prior"); fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
g=${UNISEG_ORDER_COMPILER:-"$w/gopher"}
if [[ -z ${UNISEG_ORDER_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$g" .)
fi
go_flags=(-p 1 -buildvcs=false '-gcflags=all=-d=variablemakethreshold=0 -l')
profile=go1.26.3-linux-amd64-v1-heap-noinline
mkdir -p "$w/empty"
module() {
 rm -f "$w"/{go.out,go.err,rust.out,rust.err,diag}
 mkdir -p "$w/go-$1"
 printf 'module example.org/uniseg-order\ngo 1.26.0\n' >"$w/go-$1/go.mod"
}
translate() {
 "$1" translate --source "$w/go-$2" --package . --tests "$4" --postprocess none \
  --append-profile "$profile" --out "$w/$3"
}
denied() {
 local id=$1 mode=$2 detail=$3 compiler=$4 out=$1-$5
 if translate "$compiler" "$id" "$out" "$mode" >"$w/diag" 2>&1; then
  echo "accepted an unresolved Go operand order: $id" >&2; exit 1
 fi
 grep -Fq "$detail" "$w/diag"
 test ! -e "$w/$out"
}
rust_build() {
 local directory=$1 mode=$2; shift 2
 local flags=(); if [[ $mode == release ]]; then flags+=(--release); fi
 cargo "$@" --offline --locked --quiet "${flags[@]}" --manifest-path "$w/$directory/Cargo.toml"
}
bad_main() {
 local id=$1 imports=$2 program=$3 call=$4 stdout=$5 go_panic=$6 rust_panic=$7 detail=$8
 module "$id"
 cat >"$w/go-$id/main.go" <<GO
package main
import $imports
$program
func main(){ $call }
GO
 if (cd "$w/go-$id"; go run "${go_flags[@]}" .) >"$w/go.out" 2>"$w/go.err";then
  echo "Go must demonstrate the trap for $id" >&2;exit 1
 fi
 printf '%s' "$stdout" | cmp - "$w/go.out"
 grep -Fq "$go_panic" "$w/go.err"
 if [[ -n $prior && -z $rust_panic ]]; then
  denied "$id" omit "$detail" "$prior" prior
 elif [[ -n $prior ]]; then
  translate "$prior" "$id" "old-$id" omit >/dev/null
  for mode in debug release;do
   rust_build "old-$id" "$mode" build
   if (cd "$w/empty";env -i PATH="$w/empty" "$w/old-$id/target/$mode/go2rust-output") >"$w/rust.out" 2>"$w/rust.err";then
    echo "old Rust must demonstrate the divergent trap for $id" >&2;exit 1
   fi
   test ! -s "$w/rust.out"
   grep -Fq "$rust_panic" "$w/rust.err"
  done
 fi
 denied "$id" omit "$detail" "$g" fixed
}

rune_order='rune text conversion in enclosing operands mixes calls with potentially trapping operands'
bad_main byte-tuple '"fmt"' \
 'func side() int {fmt.Println("called");return 1};func F(s string,i int)(string,int){return string(s[i]),side()}' \
 'F("",0)' $'called\n' 'index out of range' 'out of bounds' "$rune_order"
bad_main rune-binary '"fmt"' \
 'func side() string {fmt.Println("called");return "x"};func F(d int)string{return string(rune(10/d))+side()}' \
 'F(0)' $'called\n' 'integer divide by zero' 'divide by zero' "$rune_order"
bad_main byte-call '"fmt"' \
 'func side() int{fmt.Println("called");return 1};func use(s string,n int)string{return s};func F(s string,i int)string{return use(string(s[i]),side())}' \
 'F("",0)' $'called\n' 'index out of range' 'out of bounds' "$rune_order"
bad_main rune-slice '"fmt"' \
 'func produce(d int)[]rune{return []rune{rune(10/d)}};func F(rs []rune,i,d int)(rune,string){return rs[i],string(produce(d))}' \
 'F(nil,1,0);fmt.Println("not reached")' '' 'integer divide by zero' 'slice index out of range' "$rune_order"
bad_main count-arg '("fmt";u "unicode/utf8")' \
 'func side()string{fmt.Println("called");return "x"};func F(a [1]string,i int)int{return u.RuneCountInString(a[i]+side())}' \
 'F([1]string{"a"},1)' $'called\n' 'index out of range' '' 'string adapter arguments mix calls with potentially trapping operands'
bad_main count-outer '("fmt";u "unicode/utf8")' \
 'func side()string{fmt.Println("called");return "x"};func F(d int)(int,int){return 10/d,u.RuneCountInString(side())}' \
 'F(0)' $'called\n' 'integer divide by zero' '' 'string adapter in enclosing operands mixes calls with potentially trapping operands'

# The existing direct-result and formatting guards must still reject their
# own internally ambiguous siblings; none needs a broader language claim.
module returned
cat >"$w/go-returned/main.go" <<'GO'
package main
import "fmt"
func side() rune {fmt.Println("called");return 65}
func F(d int) []byte{return []byte(string([]rune{rune(10/d),side()}))}
func main(){F(0)}
GO
if (cd "$w/go-returned";go run "${go_flags[@]}" .) >"$w/go.out" 2>"$w/go.err";then exit 1;fi
grep -Fxq called "$w/go.out"
grep -Fq 'integer divide by zero' "$w/go.err"
denied returned omit 'returned rune bytes mix calls with potentially trapping operands' "$g" fixed
if [[ -n $prior ]]; then denied returned omit 'returned rune bytes mix calls with potentially trapping operands' "$prior" prior; fi

case_test() {
 local id=$1 decl=$2 args=$3 detail=$4 old_bad=$5
 module "$id"
 printf 'package probe\n' >"$w/go-$id/probe.go"
 cat >"$w/go-$id/probe_test.go" <<GO
package probe
import $decl
func index()int{return 2}
func crash(d int)rune{return rune(10/d)}
$args
GO
 if (cd "$w/go-$id";go test "${go_flags[@]}" .) >"$w/go.out" 2>&1;then exit 1;fi
 grep -Fq 'panic: runtime error: integer divide by zero' "$w/go.out"
 if [[ -n $prior ]];then
  if [[ $old_bad == true ]];then
   translate "$prior" "$id" "old-$id" include >/dev/null
   for mode in debug release;do
    if rust_build "old-$id" "$mode" test --lib >"$w/rust.out" 2>&1;then exit 1;fi
    grep -Fq 'out of bounds' "$w/rust.out"
    if grep -Fq 'divide by zero' "$w/rust.out"; then exit 1; fi
   done
  else
   denied "$id" include "$detail" "$prior" prior
  fi
 fi
 denied "$id" include "$detail" "$g" fixed
}
case_test example-println '"fmt"' $'func Example(){ a:=[1]rune{65}; fmt.Println(a[index()],crash(0))\n// Output:\n}' \
 'Example stdout arguments mix calls with potentially trapping operands' true
case_test example-printf '"fmt"' $'func Example(){ a:=[1]rune{65}; fmt.Printf("%x %x",a[index()],crash(0))\n// Output:\n}' \
 'formatted arguments mix calls with potentially trapping operands' false
case_test rune-test '"testing"' 'func TestWitness(t *testing.T){a:=[1]rune{65};t.Errorf("%x %x",a[index()],crash(0))}' \
 'formatted arguments mix calls with potentially trapping operands' false

module good
cat >"$w/go-good/main.go" <<'GO'
package main
import ("fmt";u "unicode/utf8")
func side(tag string)int{fmt.Println(tag);return 7}
func pass(s string)string{return s}
func Ordered(s string,i int)(string,int){return pass(string(s[i])),side("ordered")}
func Staged(s string,i int)(string,int){out:=string(s[i]);n:=side("staged");return out,n}
func Count(s string,i int)(int,int){return u.RuneCountInString(s[:i]),side("count")}
func Bytes(rs []rune)[]byte{return []byte(string(rs))}
func Cold(d int)bool{return false&&len(string(rune(10/d)))==side("not called")}
func main(){
 a,n:=Ordered("é",0);fmt.Println(a,n)
 a,n=Staged("é",1);fmt.Println(a,n)
 r,n:=Count("Aé",3);fmt.Println(r,n)
 rs:=[]rune{233,-1};a=string(rs);b:=Bytes(rs);rs[0]=88
 fmt.Println(a,len(b),cap(b),u.RuneCountInString(a),Cold(0))
}
GO
(cd "$w/go-good";go run "${go_flags[@]}" .) >"$w/go.out"
printf 'ordered\nÃ 7\nstaged\n© 7\ncount\n2 7\né� 5 8 2 false\n' | cmp - "$w/go.out"
translate "$g" good rust omit >/dev/null
rm -rf "$w/go-good"
for mode in debug release;do
 rust_build rust "$mode" build
 (cd "$w/empty";env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
echo 'PASS: four rune conversion mismatches plus Example Println guard; two count, direct bytes and two formatter refusals retained; ordered/staged/short-circuit/no-inline positives match Go-free Rust debug/release'
