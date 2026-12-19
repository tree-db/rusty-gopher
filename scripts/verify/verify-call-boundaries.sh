#!/usr/bin/env bash
# Pinned Go oracle for traps sequenced by a call, and those outside it.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOAMD64=v1
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/call-boundaries\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/prefix" <<'GO'
package main
import "fmt"
type S struct { B [2]int }
func f(n int) int {fmt.Println("F",n);return n+1}
func g() int {return 6}
func mark() int {fmt.Println("MARK");return 3}
func add(a,b int) int {return a+b}
func count(b bool) int {if b {return 1};return 0}
func noted() []int {fmt.Println("NOTED");return []int{9}}
GO
cat >"$w/go/main.go" <<'GO'
package main
import("bytes";"fmt")
type S struct { B [2]int }
func f(n int) int {fmt.Println("F",n);return n+1}
func g() int {return 6}
func mark() int {fmt.Println("MARK");return 3}
func add(a,b int) int {return a+b}
func count(b bool)int {if b {return 1};return 0}
func output(to []byte)[]byte {fmt.Println("DST");return to}
func main(){
 i:=0
 xs:=[]int{4}; arr:=[1]int{8}
 fmt.Println(fmt.Sprintf("%d %d",f(xs[i]),g()))
 fmt.Println(fmt.Sprintf("%d %d",f(arr[i]),mark()))
 d:=0
 fmt.Println(fmt.Sprintf("%d",count(false && add(1/d,mark())>0)))
 flag:=false
 fmt.Println(fmt.Sprintf("%d",count(flag && mark()>0)))
 x:=11
 var row S
 row.B[0]=x/2+mark()
 row.B[1]=x%4+mark()
 fmt.Println(row.B[0],row.B[1])
 for s:=(S{}); s.B[0]<1; s.B[0]=s.B[0]+1 {
  fmt.Println(len([1]int{s.B[:][7]}),cap([2]int{s.B[:][7]}))
 }
 dst:=[]byte{0}
 n,_:=bytes.NewReader([]byte{42}[i:]).Read(output(dst))
 fmt.Println("READ",n,dst[0])
}
GO
(cd "$w/go";go build -buildvcs=false -o "$w/native" .)
"$w/native" >"$w/reference"
printf 'F 4\n5 6\nF 8\nMARK\n9 3\n0\n0\nMARK\nMARK\n8 6\n1 2\nDST\nREAD 1 42\n' | diff -u "$w/reference" -
"$w/gopher" translate --source "$w/go" --out "$w/rust"
for mode in debug release; do
 flags=();if [[ "$mode" == release ]];then flags=(--release);fi
 cargo build --quiet --offline --locked "${flags[@]}" --manifest-path "$w/rust/Cargo.toml"
 (cd "$w/empty";env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/$mode"
 cmp "$w/reference" "$w/$mode"
done

# A lexical receiver boundary is real even when its own argument traps:
# Go and Rust must skip DST, just as they skip a later ordinary call.
cat >"$w/go/main.go" <<'GO'
package main
import("bytes";"fmt")
func output()[]byte {fmt.Println("DST");return []byte{0}}
func main(){s:=[]byte{42}; i:=2;bytes.NewReader(s[i:]).Read(output())}
GO
(cd "$w/go";go build -buildvcs=false -o "$w/native" .)
if "$w/native" >"$w/go-trap.out" 2>"$w/go-trap.err"; then exit 1; fi
test ! -s "$w/go-trap.out"
grep -Fq 'slice bounds out of range' "$w/go-trap.err"
"$w/gopher" translate --source "$w/go" --out "$w/rust-trap"
for mode in debug release; do
 flags=();if [[ "$mode" == release ]];then flags=(--release);fi
 cargo build --quiet --offline --locked "${flags[@]}" --manifest-path "$w/rust-trap/Cargo.toml"
 if (cd "$w/empty";env -i PATH="$w/empty" "$w/rust-trap/target/$mode/go2rust-output") >"$w/trap-$mode" 2>"$w/err-$mode"; then exit 1; fi
 test ! -s "$w/trap-$mode"
 grep -Fq 'slice bounds out of range' "$w/err-$mode"
done

for kind in earlier inside conversion len-wrapper post-call conditional builtin; do
  mark_expected=true
  case "$kind" in
    earlier) stmt='arr:=[1]int{8};i:=2;fmt.Println(fmt.Sprintf("%d %d",mark(),f(arr[i])))'; expected='index out of range' ;;
    inside) stmt='d:=0;fmt.Println(fmt.Sprintf("%d",add(1/d,mark())))'; expected='integer divide by zero' ;;
    conversion) stmt='d:=0;fmt.Println(fmt.Sprintf("%d %d",int(1/d),mark()))'; expected='integer divide by zero' ;;
    len-wrapper) stmt='d:=0;s:=[]int{4};fmt.Println(fmt.Sprintf("%d %d",len(s[:1/d]),mark()))'; expected='integer divide by zero'; mark_expected=false ;;
    post-call) stmt='i:=2;fmt.Println(fmt.Sprintf("%d %d",noted()[i],mark()))'; expected='index out of range' ;;
    conditional) stmt='d:=0;flag:=true;fmt.Println(fmt.Sprintf("%d",count(flag && add(1/d,mark())>0)))'; expected='integer divide by zero' ;;
    builtin) stmt='i:=2;arr:=[1]int{8};s:=[]int{4};fmt.Println(fmt.Sprintf("%d %d",f(arr[i]),copy(s,[]int{7})))'; expected='index out of range'; mark_expected=false ;;
  esac
  cp "$w/prefix" "$w/go/main.go"
  printf 'func main(){%s}\n' "$stmt" >>"$w/go/main.go"
  (cd "$w/go";go build -buildvcs=false -o "$w/native" .)
  if "$w/native" >"$w/negative.out" 2>"$w/negative.err"; then exit 1; fi
  if $mark_expected; then
    grep -Fxq MARK "$w/negative.out"
  else
    test ! -s "$w/negative.out"
  fi
  grep -Fq "$expected" "$w/negative.err"
  if "$w/gopher" translate --source "$w/go" --out "$w/reject-$kind" --postprocess none >"$w/diag" 2>&1; then exit 1; fi
  grep -Eq '(formatted arguments mix calls with potentially trapping operands|separate a map, pointer or slice read from sibling calls)' "$w/diag"
  test ! -e "$w/reject-$kind"
done
echo 'PASS: call prerequisites, free traps, both sibling directions, reader receiver order, loop constants, nonzero divisors and lazy operands'
