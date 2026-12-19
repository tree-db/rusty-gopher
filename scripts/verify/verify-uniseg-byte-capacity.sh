#!/usr/bin/env bash
# Isolate each new frontend route; keep pre-existing ordinary graphs intact.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
old=${1:-};if [[ -n $old ]];then old=$(realpath "$old");fi
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
compiler=${UNISEG_COMPILER:-"$w/gopher"}
if [[ -z ${UNISEG_COMPILER:-} ]]; then
 (cd "$d";go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi
heap=go1.26.3-linux-amd64-v1-heap
mkdir -p "$w/empty" "$w/source"
module(){
 mkdir -p "$w/source/$1"
 printf 'module example.org/unisegbytecap\ngo 1.26.0\n' >"$w/source/$1/go.mod"
}
for id in count int-map int-array labels example-print example-plain local-matrix static-matrix append-runes rune-hex slice-hex good legacy;do module "$id";done

cat >"$w/source/count/main.go" <<'GO'
package main
import ("fmt";u "unicode/utf8")
func Small(s string) int {b:=[]byte(s);b[0]=1;return cap(b)+u.RuneCountInString(s)}
func main(){fmt.Println(Small("a"))}
GO
prod(){
 local id=$1 feature=$2
 cat >"$w/source/$id/main.go" <<GO
package main
import "fmt"
func Small(s string) int {b:=[]byte(s);b[0]=1;return cap(b)}
$feature
func main(){fmt.Println(Small("a"),Aux())}
GO
}
prod int-map 'var lookup=map[[1]int][1]int{{1}:{5}};func Aux() int {a:=lookup[[1]int{1}];return a[0]}'
prod int-array 'var lookup=[][1]int{{5}};func Aux() int {a:=lookup[0];return len(lookup)+cap(lookup)+a[0]}'
prod labels 'func Aux() int {n:=0; Rows: for i:=0;i<3;i++ {if i==1{continue Rows};n++};return n}'

for id in example-print example-plain local-matrix static-matrix append-runes rune-hex slice-hex;do
 cat >"$w/source/$id/probe.go" <<'GO'
package probe
func Small(s string) int {b:=[]byte(s);b[0]=1;return cap(b)}
GO
done
cat >"$w/source/example-print/probe_test.go" <<'GO'
package probe
import "fmt"
func Example(){fmt.Printf("%d\n",Small("a"))
 // Output: 32
}
GO
cat >"$w/source/example-plain/probe_test.go" <<'GO'
package probe
import "fmt"
func Example(){fmt.Println(Small("a"))
 // Output: 32
}
GO
rune_test(){
 local id=$1 decl=$2 use=$3
 cat >"$w/source/$id/probe_test.go" <<GO
package probe
import ("fmt";"testing")
$decl
func TestWitness(t *testing.T){
 got:=Small("a")
 $use
 fmt.Println("CAP-WITNESS",got)
 if got!=32{t.Fatal("unexpected converted capacity")}
}
GO
}
rune_test local-matrix '' 'r:=struct{R [][]rune}{R:[][]rune{{65}}};if len(r.R)!=1{t.Fatal("row")}'
rune_test static-matrix 'var rows=[]struct{R [][]rune}{{R:[][]rune{{65}}}}' 'for _,r:=range rows{if len(r.R)!=1{t.Fatal("row")}}'
rune_test append-runes '' 'var rows [][]rune;rows=append(rows,[]rune{65});if len(rows)!=1{t.Fatal("append")}'
rune_test rune-hex '' 'if got<0{t.Errorf("%x",rune(65))}'
rune_test slice-hex '' 'if got<0{t.Errorf("%x",[]rune{65})}'

translate(){
 local bin=$1 id=$2 out=$3 scope=$4 mode=$5 args=()
 if [[ $mode != default ]];then args+=(--append-profile "$mode");fi
 "$bin" translate --source "$w/source/$id" --package . --tests "$scope" --postprocess none "${args[@]}" --out "$w/$out"
}
native(){
 local out=$1 mode=$2 kind=$3 args=()
 if [[ $mode == release ]];then args+=(--release);fi
 if [[ $kind == test ]];then
  RUSTFLAGS=-Awarnings cargo test --offline --locked --quiet "${args[@]}" --lib \
   --manifest-path "$w/$out/Cargo.toml" -- --nocapture
 else
  RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${args[@]}" --manifest-path "$w/$out/Cargo.toml" || return
  (cd "$w/empty";env -i PATH="$w/empty" "$w/$out/target/$mode/go2rust-output")
 fi
}
decline(){
 local id=$1 scope=$2 mode=$3 feature=$4
 local out=denied-$id-$mode
 if translate "$compiler" "$id" "$out" "$scope" "$mode" >"$w/$out.log" 2>&1;then
  echo "accepted capacity-visible conversion: $id/$mode" >&2;exit 1
 fi
 grep -Fq "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using $feature" "$w/$out.log"
 test ! -e "$w/$out"
}
bad_main(){
 local id=$1 feature=$2 want=$3 before=$4
 (cd "$w/source/$id";go run -p 1 -buildvcs=false .) >"$w/go-$id.out"
 grep -Fxq "$want" "$w/go-$id.out"
 if [[ -n $old ]];then
  translate "$old" "$id" "before-$id" omit default
  for mode in debug release;do
   native "before-$id" "$mode" main >"$w/before-$id-$mode.out"
   grep -Fxq "$before" "$w/before-$id-$mode.out"
  done
 fi
 decline "$id" omit default "$feature"
}
bad_test(){
 local id=$1 feature=$2 mode=$3 err=$4 flags=(-p 1 -buildvcs=false -count=1 -v)
 if [[ $mode == "$heap" ]];then flags+=(-gcflags=all=-d=variablemakethreshold=0);fi
 (cd "$w/source/$id";go test "${flags[@]}" .) >"$w/go-$id.out"
 grep -Fq -- '--- PASS:' "$w/go-$id.out"
 if [[ $err != *Example* ]];then grep -Fxq 'CAP-WITNESS 32' "$w/go-$id.out";fi
 if [[ -n $old ]];then
  translate "$old" "$id" "before-$id" include "$mode"
  for build in debug release;do
   if native "before-$id" "$build" test >"$w/before-$id-$build.out" 2>&1;then
    echo "expected wrong original capacity to fail test: $id/$build" >&2;exit 1
   fi
   grep -Fq "$err" "$w/before-$id-$build.out"
   if [[ $err != *Example* ]];then grep -Fxq 'CAP-WITNESS 1' "$w/before-$id-$build.out";fi
  done
 fi
 decline "$id" include "$mode" "$feature"
}

bad_main count 'unicode/utf8.RuneCountInString' '33' '2'
decline count omit "$heap-noinline" 'unicode/utf8.RuneCountInString'
bad_main int-map 'static integer tables' '32 5' '1 5'
bad_main int-array 'static integer tables' '32 7' '1 7'
bad_main labels 'lexically labeled loops' '32 2' '1 2'
bad_test example-print 'runnable Go examples' default 'Go Example stdout differs'
bad_test example-plain 'runnable Go examples' default 'Go Example stdout differs'
bad_test local-matrix 'nested rune test values' default 'unexpected converted capacity'
bad_test static-matrix 'nested rune test values' default 'unexpected converted capacity'
bad_test append-runes 'nested rune test values' "$heap" 'unexpected converted capacity'
bad_test rune-hex 'rune test diagnostics' default 'unexpected converted capacity'
bad_test slice-hex 'rune test diagnostics' default 'unexpected converted capacity'

cat >"$w/source/good/main.go" <<'GO'
package main
import ("fmt";u "unicode/utf8")
func Safe(s string) (int,int,int){
 n:=len(s)
 b:=make([]byte,n,n+2)
 copy(b,[]byte(s))
 p:=b[:n+1]
 count:=u.RuneCountInString(string([]byte(s)))
 return count,cap(b),int(p[n])
}
func main(){
 for _,s:=range []string{"","a","λ","a\xff","a界\xffx"} {
  n,cap,zero:=Safe(s)
  fmt.Println(n,cap,zero)
 }
}
GO
cat >"$w/source/legacy/main.go" <<'GO'
package main
import "fmt"
func Conversion(s string) []byte {return []byte(s)}
func main(){bytes:=Conversion("legacy");fmt.Println(string(bytes))}
GO
for id in good legacy;do
 (cd "$w/source/$id";go run -p 1 -buildvcs=false .) >"$w/go-$id.out"
 translate "$compiler" "$id" "$id" omit default
done
# The Example gate is not on when tests are explicitly omitted.
translate "$compiler" example-print omit-example omit default
# The no-inline profile itself does not widen the gate to an old graph.
translate "$compiler" legacy legacy-noinline omit "$heap-noinline"
rm -rf "$w/source"
for id in good legacy legacy-noinline;do
 expected=$id
 if [[ $id == legacy-noinline ]];then expected=legacy;fi
 for mode in debug release;do
  native "$id" "$mode" main >"$w/$id-$mode.out"
  cmp "$w/go-$expected.out" "$w/$id-$mode.out"
 done
done
echo 'PASS: eleven actual new admissions checked in isolation, no partial outputs; fixed-capacity and len-only inputs match Go in both Rust profiles; old scopes and opt-in preserved'
