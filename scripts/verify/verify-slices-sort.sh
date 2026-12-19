#!/usr/bin/env bash
# Go 1.26.3 orders equal keys and comparator calls observably in SortFunc.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
stock_target="$w/target-stock"
mutant_target="$w/target-mutant"
trap_target="$w/target-trap"
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
tool=$(go env GOROOT)
printf '%s\n' 'e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df  src/slices/sort.go' \
 '50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492  src/slices/zsortanyfunc.go' \
 | (cd "$tool"; sha256sum -c)
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/sortwitness\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/gen.go" <<'GO'
package main
import("cmp";"fmt";"slices")
func main(){
 // Generate one static adversarial permutation using an adaptive comparator.
 // All subsequent measured comparisons are strict fixed orders on its ranks.
 const n=513
 value:=make([]int,n)
 q:=make([]int,n)
 gas:=n-1
 for i:=range q {q[i]=i; value[i]=gas}
 solid,guess:=0,0
 freeze:=func(i int){value[i]=solid;solid++}
 slices.SortFunc(q,func(i,j int)int{
  if value[i]==gas && value[j]==gas {
   if i==guess {freeze(i)} else {freeze(j)}
  }
  if value[i]==gas {guess=i} else if value[j]==gas {guess=j}
  return cmp.Compare(value[i],value[j])
 })
 fmt.Println("package main\nfunc hardCase()[]int{return []int{")
 for _,v:=range value {fmt.Printf("%d,", v)}
 fmt.Println("}}")
}
GO
go run "$w/gen.go" >"$w/go/permutation.go"
cat >"$w/go/main.go" <<'GO'
package main
import("cmp";"fmt";"slices")

type Labels []string
type Graph struct{byLabel map[string]int}

func (g *Graph) order(labels Labels) {
 slices.SortFunc[Labels,string](labels,func(a,b string)int{
  return cmp.Compare(g.byLabel[a],g.byLabel[b])
 })
}

func digest(arr []int)int {
 v:=19
 for _,x:=range arr {v=v*97+x}
 return v
}

func run(all []int, kind int) {
 n:=len(all)-2
 body:=all[1:n+1:n+1]
 alias:=all[:]
 // Read backing state at every callback, while preserving a strict ordering
 // by rank. That catches different comparison and in-place swap sequences.
 trace:=[]int{0,321,111}
 slices.SortFunc(body,func(a,b int)int{
  step:=trace[0]
  trace[0]++
  first:=alias[1]
  h1:=trace[1]
  h2:=trace[2]
  trace[1]=h1*113+a*7+b
  trace[2]=h2*137+first*11+step+b-a
  if n==513 && kind==7 {fmt.Println("compare",a,b,first)}
  if kind==2 {
   return cmp.Compare(a%3,b%3)
  }
  if kind==3 {
   return cmp.Compare(a%17,b%17)
  }
  return cmp.Compare(a,b)
 })
 sum:=digest(body)
 same:=slices.Equal(body,alias[1:n+1])
 fmt.Println(n,kind,all[0],all[n+1],trace[0],trace[1],trace[2],sum,same)
}

func main() {
 for _,n:=range []int{0,1,2,7,8,11,12,13,14,15,16,31,32,48,49,50,51,63,64,65,127,128,129,256,513,1024} {
  for kind:=0;kind<7;kind++ {
   all:=make([]int,n+2)
   all[0]=-31000
   all[n+1]=68393
   for i:=0;i<n;i++ {
    x:=i
    switch kind {
    case 1:x=n-i
    case 2:x=(13*i+11)%29
    case 3:x=(817*i+i*i+101)%991
    case 4:if i>=n/2{x=n-i}
    case 5:if i==n/2 {x=i+1}else if i==n/2+1 { x=i-1 }
    case 6:x=90000
    }
    all[i+1]=x
   }
   run(all,kind)
  }
 }
 h:=hardCase()
 all:=make([]int,len(h)+2)
 copy(all[1:],h)
 run(all,7)
 run([]int{151,-1,1<<63-1,-1<<63,0,9009},8)
 var missing []int
 slices.SortFunc(missing,func(a,b int)int{panic("unexpected nil comparison")})
 var words []string
 fmt.Println("nil/empty",missing==nil,slices.Equal(missing,[]int{}),slices.Equal(words,[]string{}))
 g:=&Graph{byLabel:map[string]int{"b":0,"a":1,"\xff":2,"z":3,"\x00":4}}
 names:=Labels{"begin","\x00","z","a","\xff","b","end"}
 g.order(names[1:6:6])
 target:=Labels{"begin","b","a","\xff","z","\x00","end"}
 ok:=slices.Equal(names,target)
 fmt.Println("graph order",ok,len(names),cap(names))
 raw:=[]string{"\xff","\x00","a","\xc3","\xe9","\xff","", "C","b"}
 slices.SortFunc(raw,func(a,b string)int{return cmp.Compare(a,b)})
 fmt.Println("byte order",slices.Equal(raw, []string{"","\x00","C","a","b","\xc3","\xe9","\xff","\xff"}))
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.out"
test "$(grep -vc '^compare ' "$w/go.out")" -eq 187
if [[ $(grep -c '^compare ' "$w/go.out") -le 1000 ]];then exit 1;fi
grep -Fxq 'nil/empty true true true' "$w/go.out"
grep -Fxq 'graph order true 7 7' "$w/go.out"
grep -Fxq 'byte order true' "$w/go.out"
# This is an execution/ordering proof, not a rustfmt qualification.
translate() { "$w/gopher" translate --source "$w/go" --postprocess none --out "$w/$1" "${@:2}"; }
translate rust
translate repeat
diff -ru "$w/rust" "$w/repeat"
test -f "$w/rust/go2rust-slices-sort-profile.json"
for mode in debug release;do
 flags=()
 if [[ $mode == release ]];then flags=(--release);fi
 cargo build --offline --locked --target-dir "$stock_target" --manifest-path "$w/rust/Cargo.toml" "${flags[@]}"
 (cd "$w/empty";env -i PATH="$w/empty" "$stock_target/$mode/go2rust-output") >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done

# An intentional wrong threshold changes the Go callback sequence even
# when many final permutations happen to match.
sed -i 's/if length <= 12 {/if length <= 13 {/' "$w/repeat/src/go_slices.rs"
cargo build --offline --locked --target-dir "$mutant_target" --manifest-path "$w/repeat/Cargo.toml"
"$mutant_target/debug/go2rust-output" >"$w/altered.out"
if cmp -s "$w/go.out" "$w/altered.out"; then exit 1; fi

cat >"$w/go/main.go" <<'GO'
package main
import("cmp";"fmt";"slices")
func main(){
 a:=[]int{5,4,3,2,1}
 visits:=[]int{0}
 slices.SortFunc(a,func(x,y int)int{
  visits[0]++
  f:=a[0]; s:=a[1]; t:=a[2]
  fmt.Println(x,y,f,s,t)
  if visits[0]==4{panic("chosen compare failure")}
  return cmp.Compare(x,y)
 })
 fmt.Println("after panic")
}
GO
(cd "$w/go"; go build -buildvcs=false -o "$w/go-bin" .)
if "$w/go-bin" >"$w/go.trap" 2>"$w/go.err";then exit 1;fi
grep -Fq 'chosen compare failure' "$w/go.err"
translate trap
cargo build --offline --locked --target-dir "$trap_target" --manifest-path "$w/trap/Cargo.toml"
if "$trap_target/debug/go2rust-output" >"$w/rust.trap" 2>"$w/rust.err";then exit 1;fi
grep -Fq 'chosen compare failure' "$w/rust.err"
cmp "$w/go.trap" "$w/rust.trap"
check_reject() {
 local rc=0
 printf '%s\n' "$1" >"$w/go/main.go"
 (cd "$w/go"; go test -buildvcs=false .)
 translate reject >"$w/diag" 2>&1 || rc=$?
 if [[ $rc != 2 || -e "$w/reject" || -L "$w/reject" ]] || ! grep -Fq '"code":"unsupported"' "$w/diag" || ! grep -Fq "$2" "$w/diag";then
   printf 'Unexpected comparator refusal (status %s):\n' "$rc" >&2
   cat "$w/diag" >&2
   return 1
 fi
}
# Direct package functions now have their own positive chronology replay.
# A method value still captures a receiver and is not the same admitted form.
check_reject 'package main;import "slices";type Ord struct{};func(Ord)order(a,b int)int{return a-b};func main(){slices.SortFunc([]int{1,2},Ord{}.order)}' 'inline comparator or a direct compiled package function'
check_reject 'package main;import "slices";func main(){slices.SortFunc([]float64{1,2},func(a,b float64)int{return 0})}' 'only builtin string or int'
check_reject 'package main;import "slices";func main(){n:=0;slices.SortFunc([]int{1,2},func(a,b int)int{n++;return a-b});_=n}' 'cannot rebind a captured variable'
echo 'PASS: pinned in-place SortFunc, 184 ordered/duplicate/adversarial state traces, raw bytes, alias, partial panic state, changed-threshold detection and scope refusals'
