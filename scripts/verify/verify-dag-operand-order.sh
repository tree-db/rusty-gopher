#!/usr/bin/env bash
# Pinned Go recovery can see an earlier function panic, not a delayed sibling trap.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go"
printf 'module example.org/dag-operand-order\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/support.go" <<'GO'
package fixture
type Syntax string
func (s Syntax) Error() string { return string(s) }
func failInt() int { panic(Syntax("named failure")) }
func failError() error { panic(Syntax("named failure")) }
func failString() string { panic(Syntax("named failure")) }
func failInts() []int { panic(Syntax("named failure")) }
func failBytes() []byte { panic(Syntax("named failure")) }
func words(s string) string { return s }
func intSlice(s []int) []int { return s }
func value(x int) int { return x }
func noError() error { return nil }
func sum(a,b int) int { return a+b }
type Counter struct { Base int }
func (c Counter) Sum(a,b int) int { return c.Base+a+b }
func variadicSum(a int, tail ...int) int { return a+tail[0] }
func genericSum[T ~int](a,b T) T { return a+b }
GO
catch='defer func(){e:=recover();switch e:=e.(type){case nil:return;case Syntax:err=e;default:panic(e)}}()'
heap=go1.26.3-linux-amd64-v1-heap
heapflag=-gcflags=all=-d=variablemakethreshold=0
case_probe() {
 local name=$1 imports=$2 typ=$3 arg=$4 body=$5 diagnostic=$6 helper=${7-}
 local goflags=() outflags=()
 if [[ ${8-} == heap ]];then
  goflags+=("$heapflag")
  outflags+=(--append-profile "$heap")
 fi
 cat >"$w/go/case.go" <<GO
package fixture
$imports
$helper
func Checked(x $typ) (out int,err error) {
 $catch
 out=42
 $body
}
GO
 cat >"$w/go/case_test.go" <<GO
package fixture
import "testing"
func TestGoOrder(t *testing.T) {
 got,err:=Checked($arg)
 if got!=42||err!=Syntax("named failure"){t.Fatal("lost the named failure or committed the return")}
}
GO
 (cd "$w/go";go test -buildvcs=false "${goflags[@]}" -count=1 .)
 if "$w/gopher" translate --source "$w/go" --package . "${outflags[@]}" --out "$w/refuse-$name" >"$w/log-$name" 2>&1;then
  echo "accepted unresolved ordering: $name" >&2;exit 1
 fi
 grep -Fq "$diagnostic" "$w/log-$name"
 test ! -e "$w/refuse-$name"
}
ret='recovered return mixes calls with potentially trapping operands'
cmp='integer cmp.Compare mixes calls with potentially trapping operands'
rec='recursive call mixes calls with potentially trapping operands'
ordinary='ordinary call mixes calls with potentially trapping operands'
binary='binary operands mix calls with potentially trapping operands'
tuple='tuple operands mix calls with potentially trapping operands'
case_probe return-div '' '[]int' nil 'return 10/len(x),failError()' "$ret"
case_probe return-byte '' string '""' 'return int(x[0]),failError()' "$ret"
case_probe cmp-div 'import "cmp"' '[]int' nil 'out=cmp.Compare(10/len(x),failInt());return' "$cmp"
case_probe cmp-byte 'import "cmp"' string '""' 'out=cmp.Compare(int(x[0]),failInt());return' "$cmp"
case_probe native-recursive-byte '' string '""' 'walkByte(x);return' "$rec" '
func walkByte(x string){
 var walk func(int,int)
 walk=func(n,k int){if n>0{walk(n-1,k)}}
 walk(int(x[0]),failInt())
}'
case_probe native-recursive-div '' '[]int' nil 'walkDiv(x);return' "$rec" '
func walkDiv(x []int){
 var walk func(int,int)
 walk=func(n,k int){if n>0{walk(n-1,k)}}
 walk(10/len(x),failInt())
}'
case_probe ordinary '' string '""' 'out=sum(int(x[0]),failInt());return' "$ordinary"
case_probe method '' string '""' 'c:=Counter{Base:1};out=c.Sum(int(x[0]),failInt());return' "$ordinary"
case_probe variadic '' string '""' 'out=variadicSum(int(x[0]),failInt());return' "$ordinary"
case_probe generic '' string '""' 'out=genericSum[int](int(x[0]),failInt());return' "$ordinary"
case_probe callees '' string '""' 'out=inHelper(x);return' "$ordinary" '
func inHelper(x string)int{return sum(int(x[0]),failInt())}'
case_probe close-callee '' string '""' 'inClosure(x);return' "$ordinary" '
func inClosure(x string){
 apply:=func(a,b int){if a+b==1{return}}
 apply(int(x[0]),failInt())
}'
case_probe binary '' string '""' 'out=int(x[0])+failInt();return' "$binary"
case_probe assign '' string '""' 'out,err=int(x[0]),failError();return' "$tuple"
case_probe declare '' string '""' 'var a,b=int(x[0]),failInt();out=a+b;return' "$tuple"
case_probe println 'import "fmt"' string '""' 'fmt.Println(int(x[0]),failInt());return' 'fmt.Println mixes calls with potentially trapping operands'
case_probe make '' string '""' 'out=len(make([]int,int(x[0]),failInt()));return' 'slice make mixes calls with potentially trapping operands'
app='append operands mix calls with potentially trapping operands'
case_probe append '' string '""' 'q:=[]int{};out=len(append(q,int(x[0]),failInt()));return' "$app" '' heap
case_probe append-div '' '[]int' nil 'x=append(x,10/len(x),failInt());return' "$app" '' heap
case_probe append-host '' '[]int' nil 'out=len(append([]int{10/len(x)},failInt()));return' "$app" '' heap
case_probe append-spread '' '[]int' nil 'out=len(append([]int{10/len(x)},failInts()...));return' "$app" '' heap
case_probe copy '' '[]int' nil 'out=copy([]int{10/len(x)},failInts());return' 'copy operands mix calls with potentially trapping operands'
case_probe index 'import "strings"' '[]int' nil 'a:=[1]string{"ok"};out=strings.Index(a[len(x)+1],failString());return' "$ordinary"
case_probe index-any 'import "strings"' '[]int' nil 'a:=[1]string{"ok"};out=strings.IndexAny(a[len(x)+1],failString());return' "$ordinary"
case_probe contains 'import "strings"' '[]int' nil 'a:=[1]string{"ok"};if strings.Contains(a[len(x)+1],failString()){out=1};return' "$ordinary"
case_probe compare-string 'import "cmp"' '[]int' nil 'a:=[1]string{"ok"};out=cmp.Compare(a[len(x)+1],failString());return' 'string cmp.Compare mixes calls with potentially trapping operands'
case_probe equal 'import "slices"' '[]int' nil 'if slices.Equal([]int{10/len(x)},failInts()){out=1};return' "$ordinary"
case_probe bytes-equal 'import "bytes"' '[]int' nil 'if bytes.Equal([]byte{byte(10/len(x))},failBytes()){out=1};return' "$ordinary"
case_probe bytes-repeat 'import "bytes"' '[]int' nil 'out=len(bytes.Repeat([]byte{byte(10/len(x))},failInt()));return' "$ordinary"
case_probe big-endian 'import "encoding/binary"' '[]int' nil 'binary.BigEndian.PutUint16([]byte{byte(10/len(x)),0},uint16(failInt()));return' "$ordinary"
case_probe strings-join 'import "strings"' '[]int' nil 'a:=[1]string{"ok"};out=len(strings.Join([]string{a[len(x)+1]},failString()));return' "$ordinary"
literal='composite literal mixes calls with potentially trapping operands'
case_probe slice-literal '' '[]int' nil 'v:=[]int{10/len(x),failInt()};out=len(v);return' "$literal"
case_probe array-literal '' '[]int' nil 'v:=[2]int{10/len(x),failInt()};out=v[0]+v[1];return' "$literal"
case_probe record-literal '' '[]int' nil 'v:=Pair{A:10/len(x),B:failInt()};out=v.A+v.B;return' "$literal" 'type Pair struct{A,B int}'
case_probe index-host '' '[]int' nil 'out=[]int{10/len(x)}[failInt()];return' 'indexed read mixes calls with potentially trapping operands'
store='indexed store mixes calls with potentially trapping operands'
case_probe map-store '' '[]int' nil 'm:=map[int]int{0:1};m[10/len(x)]=failInt();return m[0],nil' "$store"
case_probe array-store '' '[]int' nil 'var a [1]int;a[10/len(x)]=failInt();return a[0],nil' "$store"
cat >"$w/go/case.go" <<GO
package fixture
import ("cmp";"slices";"strings")
func SafeExplicit(s string)(out int,err error){
 $catch
 return cmp.Compare[int](value(int(s[0])),value(5)),noError()
}
func SafeTuple(s string)(out int,err error){
 $catch
 return value(int(s[0])),noError()
}
func SafeCalls(s string)(out int,err error){
 $catch
 c:=Counter{Base:2}
 out,err=c.Sum(value(int(s[0])),genericSum[int](1,2)),noError()
 out=variadicSum(out,1)
 q:=make([]int,value(int(s[0])),value(4))
 out=out+len(q)-cap(q)+1
 q=append(q,value(int(s[0])),value(4))
 out=out+q[3]+q[4]-7
 return
}
func SafeAdapters(s string)(out int,err error){
 $catch
 q:=[1]string{"prefix"}
 at:=strings.Index(words(q[0]),words("fix"))
 if slices.Equal(intSlice([]int{int(s[0])}),intSlice([]int{3})){out+=at}
 target:=[]int{0}
 out+=copy(intSlice(target),intSlice([]int{7}))
 out+=target[0]
 return
}
func SafeStores(xs []int)(out int,err error){
 $catch
 m:=map[int]int{1:3}
 var a [2]int
 k:=10/len(xs)
 m[k]=value(4)
 a[k]=value(6)
 return m[1]+a[1],nil
}
func SafeAggregates(s string)(out int,err error){
 $catch
 q:=[]int{value(int(s[0])),value(5)}
 a:=[2]int{value(int(s[0])),value(7)}
 c:=Counter{Base:value(int(s[0]))}
 before:=intSlice(q)[value(0)]
 out=before+a[0]+c.Base
 return
}
func SafeShortCircuit(s string)(out int,err error){
 $catch
 if false && sum(int(s[0]),failInt())!=0 {out=1}
 if true || sum(int(s[0]),failInt())!=0 {out=55}
 return
}
func SafeRecursive(s string) int{
 seen:=0
 var walk func(int,int)
 walk=func(n,k int){seen+=n+k;if n>0{walk(n-1,k)}}
 walk(value(int(s[0])),value(0))
 return seen
}
GO
cat >"$w/go/case_test.go" <<'GO'
package fixture
import "testing"
func TestSequencedOperands(t *testing.T){
 n,e:=SafeExplicit("\x03")
 if n!=-1||e!=nil{t.Fatal("static type application is not a trapping index")}
 n,e=SafeTuple("\x03")
 if n!=3||e!=nil||SafeRecursive("\x03")!=6 {t.Fatal("prerequisites of earlier calls must remain admitted")}
 n,e=SafeCalls("\x03")
 if n!=9||e!=nil{t.Fatal("sequenced nested methods, generic calls and tuple assignment")}
 n,e=SafeAdapters("\x03")
 if n!=11||e!=nil{t.Fatal("known call prerequisites in standard adapters")}
 n,e=SafeAggregates("\x03")
 if n!=9||e!=nil{t.Fatal("sequenced literal elements and indexed reads")}
 n,e=SafeStores([]int{0,0,0,0,0,0,0,0,0,0})
 if n!=10||e!=nil{t.Fatal("sequenced map and array stores")}
 n,e=SafeShortCircuit("")
 if n!=55||e!=nil{t.Fatal("constant short circuit executed cold operands")}
}
GO
(cd "$w/go";go test -buildvcs=false "$heapflag" -count=1 .)
"$w/gopher" translate --source "$w/go" --package . --append-profile "$heap" --out "$w/pass"
for mode in debug release;do
 flags=();[[ $mode == debug ]] || flags+=(--release)
 cargo test --offline --locked "${flags[@]}" --lib --manifest-path "$w/pass/Cargo.toml"
done
echo 'PASS: 37 pinned Go panic-order counterexamples are refused atomically; static, sequenced and short-circuit calls pass in both Rust build profiles'
