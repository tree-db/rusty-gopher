package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First distinct ordered named scalar result parity, including crossed
// sampling and observable left-to-right effectful source RHS evaluation.
func TestTypedIRReadableOrderedNamedScalarResultsCurrentCLIParity(t *testing.T){
 const module="example.test/ordered_named_scalar_results"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
func Cross()(a,b int){return b+1,a+2}
func Mixed(flag bool,n int)(a int,b bool){if flag{return n+1,false};return n-1,true}
func Triple(n int,flag bool)(a int,b bool,c int){return n,flag,n+1}
func Mark(n int)int{print(n);return n}
func PairEffect(n int)(a,b int){return Mark(n+1),Mark(n+2)}
func First()int{print(1);return 2}
func Second()int{print(2);return 3}
func FirstBool()bool{print(1);return true}
func NestedEffect()(a,b int){return First()+1,Second()+2}
func Preceding()(a,b int){Mark(0);return Mark(1)+1,Mark(2)+2}
func Short(flag bool)(a bool,b int){return flag&&FirstBool(),Second()}
func Bare(n int)(a,b int){a=n;b=n+1;return}
func main(){
 x,y:=Cross();println(x,y)
 a,b:=Mixed(true,4);println(a,b)
 a,b=Mixed(false,4);println(a,b)
 m,k,n:=Triple(2,true);println(m,k,n)
 x,y=PairEffect(3);println(x,y)
 x,y=NestedEffect();println(x,y)
 x,y=Preceding();println(x,y)
 s,q:=Short(true);println(s,q)
 s,q=Short(false);println(s,q)
 x,y=Bare(7);println(x,y)
}
`,
  },aliases:map[string]string{module:"ordered_named_scalar_results"},packages:map[string]string{"main.go":module},
  expectedStderr:"1 2\n5 false\n3 true\n2 true 3\n454 5\n123 5\n0122 4\n12true 3\n2false 3\n7 8\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual ordered named result declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,row:=range []struct{name string;structured bool}{{"Cross",true},{"Mixed",true},{"Triple",true},{"PairEffect",true},{"NestedEffect",true},{"Preceding",true},{"Short",false},{"Bare",false},{"main",false}}{
    a,old:=function(oldRaw,row.name);b,now:=function(newRaw,row.name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")==row.structured||
     readableLocalRawControl(now){t.Fatal("different actual ordered named result presentation",row.name,now)}
    if row.name=="Mixed"&&!strings.Contains(now,"if t_"){t.Fatal("missing actual named bool/int branch")}
    if row.name=="PairEffect"&&len(regexp.MustCompile("crate::ordered_named_scalar_results::s_[0-9]+_g_Mark\\(").FindAllStringIndex(now,-1))!=2{
     t.Fatal("different actual effectful RHS call census",now)
    }
    if row.name=="Preceding"&&len(regexp.MustCompile("crate::ordered_named_scalar_results::s_[0-9]+_g_Mark\\(").FindAllStringIndex(now,-1))!=3{
     t.Fatal("different actual preceding and operand call census",now)
    }
    if row.name=="NestedEffect"{
     first:=regexp.MustCompile("crate::ordered_named_scalar_results::s_[0-9]+_g_First\\(").FindAllStringIndex(now,-1)
     second:=regexp.MustCompile("crate::ordered_named_scalar_results::s_[0-9]+_g_Second\\(").FindAllStringIndex(now,-1)
     if len(first)!=1||len(second)!=1||first[0][0]>=second[0][0]{t.Fatal("different actual nested RHS effect order",now)}
    }
   }
  },
 })
}
