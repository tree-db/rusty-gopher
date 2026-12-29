package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Go fmtsort uses scalar float comparison, with every NaN ordered before
// non-NaN values and comparison-equal entries in sampled range order.
// Independently validate exact deterministic output and the finite allowed
// permutations of distinct NaN-key entries. Do not compare arbitrary Go
// randomized map iteration order byte-for-byte across processes.
func TestTypedIRFmtFloatMapOrderProductionParity(t *testing.T){
 const source=`package main
import("fmt";"math")
type Small float32
type Large float64
func main(){
 m:=make(map[float64]string)
 alias:=m
 m[0]="first"
 alias[math.Float64frombits(1<<63)]="negative"
 m[math.Inf(-1)]="low"
 m[-2]="cold"
 m[5]="warm"
 m[math.Inf(1)]="high"
 fmt.Printf("%v\n",m)
 m[0]="positive"
 fmt.Printf("%v\n",alias)
 fmt.Printf("%#v\n",m)
 small:=map[Small]int{Small(1.25):1,Small(-2):2}
 large:=map[Large]bool{Large(4):true,Large(-3):false}
 fmt.Printf("%v|%v\n",small,large)
 nan:=make(map[float64]string)
 nan[math.NaN()]="a"
 nan[math.Float64frombits(0xfff8000000000001)]="b"
 nan[-1]="finite"
 _,found:=nan[math.NaN()]
 n:=fmt.Sprintf("%v",nan)
 ns:=fmt.Sprintf("%#v",nan)
 ordinaryOK:=n=="map[NaN:a NaN:b -1:finite]"||n=="map[NaN:b NaN:a -1:finite]"
 syntaxOK:=ns=="map[float64]string{NaN:\"a\", NaN:\"b\", -1:\"finite\"}"||ns=="map[float64]string{NaN:\"b\", NaN:\"a\", -1:\"finite\"}"
 println("nan64",len(nan),!found,ordinaryOK,syntaxOK)
 nan32:=make(map[Small]int)
 nan32[Small(math.Float32frombits(0x7fc00001))]=3
 nan32[Small(math.Float32frombits(0xffc00002))]=4
 nan32[Small(2)]=5
 _,found32:=nan32[Small(math.Float32frombits(0x7fc00001))]
 n32:=fmt.Sprintf("%v",nan32)
 println("nan32",len(nan32),!found32,n32=="map[NaN:3 NaN:4 2:5]"||n32=="map[NaN:4 NaN:3 2:5]")
}
`
 const stdout="map[-Inf:low -2:cold -0:negative 5:warm +Inf:high]\n"+
  "map[-Inf:low -2:cold 0:positive 5:warm +Inf:high]\n"+
  "map[float64]string{-Inf:\"low\", -2:\"cold\", 0:\"positive\", 5:\"warm\", +Inf:\"high\"}\n"+
  "map[-2:2 1.25:1]|map[-3:false 4:true]\n"
 const stderr="nan64 3 true true true\nnan32 3 true true\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-fmt-float-map-order",func(*testing.T)string{return source},stdout,stderr)
}

// Exercise the existing static nested/pointer aggregate route separately
// so an unrelated aggregate refusal cannot hide ordinary scalar map data.
func TestTypedIRFmtFloatMapNestedAggregateParity(t *testing.T){
 const source=`package main
import "fmt"
type Box[K comparable,V any] struct{Data map[K]V}
func main(){
 box:=Box[float64,struct{}]{Data:map[float64]struct{}{4:{},-2:{}}}
 fmt.Printf("%v|%+v|%v\n",box,box,&box)
}
`
 const stdout="{map[-2:{} 4:{}]}|{Data:map[-2:{} 4:{}]}|&{map[-2:{} 4:{}]}\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-fmt-float-map-nested-aggregate",func(*testing.T)string{return source},stdout,"")
}

// The sorted key proof never calls methods. The existing independently
// checked nested value Stringer proof still runs on the sorted snapshot.
func TestTypedIRFmtFloatMapNestedCallbackParity(t *testing.T){
 const source=`package main
import "fmt"
type Tag string
func(t Tag)String()string{return "<tag>"}
func main(){
 fmt.Printf("%v\n",map[float64]Tag{2:"two",-1:"minus"})
}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-fmt-float-map-named-string-callback",func(*testing.T)string{return source},"map[-1:<tag> 2:<tag>]\n","")
}

// The adjacent struct-value method has not proved the fmt recovery boundary.
// Retain its original exact source and module; do not run either application.
func TestTypedIRFmtFloatMapNestedStructCallbackSourceRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true")
 const source=`package main
import "fmt"
type Tag struct{Text string}
func(t Tag)String()string{return t.Text}
func main(){
 fmt.Printf("%v\n",map[float64]Tag{2:{Text:"two"},-1:{Text:"minus"}})
}
`
 root:=t.TempDir()
 fixture:=filepath.Join(root,"source")
 if err:=os.Mkdir(fixture,0700);err!=nil{t.Fatal(err)}
 inputs:=map[string]string{"go.mod":"module example.test/ordinary-fmt-float-map-nested-callback\n\ngo 1.23\n","main.go":source}
 for name,data:=range inputs{
  if err:=os.WriteFile(filepath.Join(fixture,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
 }
 generated:=filepath.Join(root,"generated")
 want:=Reject{Code:"typed-ir-unsupported",Path:"main.go",Line:6,Column:20,Detail:"typed-ir native fmt implicit callback (example.test/ordinary-fmt-float-map-nested-callback.Tag).String may need the unimplemented Go fmt recovery boundary"}
 var got any
 func(){
  defer func(){got=recover()}()
  if status:=runTypedIR(fixture,".",generated,"none","","omit");status!=0{t.Fatalf("unexpected ordinary source status %d",status)}
 }()
 if diagnostic,ok:=got.(Reject);!ok||diagnostic!=want{t.Fatalf("different actual source refusal: %#v",got)}
 if _,err:=os.Stat(generated);!os.IsNotExist(err){t.Fatalf("source refusal generated output: %v",err)}
 for name,want:=range inputs{
  got,err:=os.ReadFile(filepath.Join(fixture,name))
  if err!=nil||string(got)!=want{t.Fatalf("different source input %s: %v",name,err)}
 }
}

func TestTypedIRFmtFloatMapComparatorDomain(t *testing.T){
 for _,kind:=range []types.BasicKind{types.Float32,types.Float64}{
  plain:=types.Typ[kind]
  name:=types.NewTypeName(0,nil,"Named",nil)
  nominal:=types.NewNamed(name,plain,nil)
  for _,tpe:=range []types.Type{plain,nominal}{
   comparator,ok:=typedIRFmtKeyComparator(tpe)
   if !ok||!typedIRFmtSortedKey(tpe)||!strings.Contains(comparator,"is_nan()")||strings.Contains(comparator,"total_cmp"){
    t.Fatal("different checked ordinary floating map order",tpe)
   }
  }
 }
 for _,tpe:=range []types.Type{types.NewArray(types.Typ[types.Int],1),types.NewPointer(types.Typ[types.Int]),types.Universe.Lookup("any").Type(),types.Typ[types.Complex128]}{
  if code,ok:=typedIRFmtKeyComparator(tpe);ok||code!=""||typedIRFmtSortedKey(tpe){t.Fatal("unproved adjacent map key ordering admitted",tpe)}
 }
}
