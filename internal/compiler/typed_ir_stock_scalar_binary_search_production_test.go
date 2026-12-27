package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func typedIRScalarBinarySearchFixture(t *testing.T,source string) string{
    t.Helper()
    dir:=t.TempDir()
    for name,body:=range map[string]string{
        "go.mod":"module example.invalid/ordinary-scalar-search\n\ngo 1.23\n",
        "main.go":source,
    }{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}}
    return dir
}

func TestTypedIRStockScalarBinarySearchActualSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    // Different authored source from the frozen boundary witness; no
    // application executes. Both actual uint32 and nominal signed
    // slice/element types and two float widths exercise source emission.
    const source=`package main
import "slices"
type Ordinal int16
type Ordinals []Ordinal
type Measurement float32
func direct(x []uint32, target uint32){
    i,found:=slices.BinarySearch(x,target)
    println(i,found)
    slices.BinarySearch(x,target)
}
func nominal(x Ordinals,t Ordinal){
    i,found:=slices.BinarySearch[Ordinals,Ordinal](x,t)
    println(found,i)
}
func numeric[T ~float32|~float64](x []T,t T){
    i,found:=slices.BinarySearch(x,t)
    println(i,found)
}
func main(){
    direct([]uint32{1,7,7,4294967295},7)
    nominal(Ordinals{-9,-2,4},-2)
    numeric([]Measurement{-4,1,1},Measurement(1))
    numeric([]float64{-8,2,3},3.0)
}
`
    dir:=typedIRScalarBinarySearchFixture(t,source)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual checked search profile")}
    sourcePkg:=p.SourcePackage(1)
    if sourcePkg==nil||sourcePkg.Type==nil{t.Fatal("missing actual source")}
    var actual *types.Package
    for _,dep:=range sourcePkg.Type.Imports(){if dep.Path()=="slices"{actual=dep}}
    if actual==nil{t.Fatal("missing actual stock slices owner")}
    fn,ok:=actual.Scope().Lookup("BinarySearch").(*types.Func)
    if !ok||fn.Pkg()!=actual{t.Fatal("different actual checked declaration")}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    inv,err:=collectTypedIRInterfaceInventory(p,b)
    if err!=nil{t.Fatal(err)}
    q,err:=inv.finishWithDiagnostics(nil)
    if err!=nil{t.Fatal(err)}
    // Ordinary stock preparation must supply the same actual separate
    // iter startup transaction and exact cmp/slices source receipts;
    // merely recognizing a function cannot imply startup ownership.
    stock,err:=prepareTypedIRStock(q,b)
    if err!=nil{t.Fatal(err)}
    if stock.sorts==nil||stock.sorts.owner!=actual||stock.sorts.inventory==nil||stock.sorts.cmpInventory==nil||stock.iterStartup==nil||
        !stock.iterStartup.dueFor(1)||len(stock.sorts.calls)!=4{t.Fatal("different actual prepared numeric search/source/startup")}
    live,discard:=0,0
    kinds:=map[types.BasicKind]int{}
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn{continue}
        c,ok:=stock.sorts.calls[i.Symbol]
        if !ok||!c.binarySearch||c.origin!=fn||!stock.sorts.usedBy[f][i.Symbol]{t.Fatal("missing actual direct prepared search site")}
        if err:=stock.sorts.checkSite(f,i,c);err!=nil{t.Fatal(err)}
        kinds[c.basic]++
        if len(i.Results)==0{discard++}else if len(i.Results)==2{live++}else{t.Fatal("different actual result arity")}
        wrong:=i
        wrong.Op=IRFuncRef
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("retained BinarySearch granted")}
        wrong=i;wrong.Index=1
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("malformed BinarySearch metadata granted")}
        wrong=i;wrong.Results=append(append([]IRValueID(nil),i.Results...),IRValueID(0))
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("wrong result arity granted")}
    }}}
    if live!=4||discard!=1||kinds[types.Uint32]!=2||kinds[types.Int16]!=1||kinds[types.Float32]!=1||kinds[types.Float64]!=1||len(kinds)!=4{t.Fatal("different actual numeric call census",live,discard,kinds)}
    if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("different final numeric search source/site ledger",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual ordinary numeric search source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    generated:=string(raw)
    for _,want:=range []string{"while _g_search_lo < _g_search_hi","(_g_search_hi - _g_search_lo) / 2","_g_search_slice.get(_g_search_h)","_g_search_lo < _g_search_n","_g_search_slice.get(_g_search_lo).is_nan()","_g_search_target.is_nan()","_g_call_result_0","_g_call_result_1"}{
        if !strings.Contains(generated,want){t.Fatalf("missing actual scalar search source token %q",want)}
    }
    if strings.Contains(generated,"go_slices_sort::sort_func"){t.Fatal("search-only program emitted a sorting call")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("search-only program emitted unrelated SortFunc runtime asset",err)}
}

func TestTypedIRStockScalarBinarySearchPreservesSortAndRefusesOtherCalls(t *testing.T){
    typedIRMathPureTestProfile(t)
    mixed:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
func cmp(x,y int16)int{if x<y{return -1};if x>y{return 1};return 0}
func main(){
    data:=[]int16{6,3,4}
    slices.SortFunc(data,cmp)
    i,ok:=slices.BinarySearch(data,4)
    println(i,ok)
}
`)
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(mixed,".",out,"none","","omit");status!=0{t.Fatal("existing actual SortFunc with direct search source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    if !strings.Contains(string(raw),"go_slices_sort::sort_func")||!strings.Contains(string(raw),"while _g_search_lo < _g_search_hi"){t.Fatal("actual mixed source lost independently admitted operation")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));err!=nil{t.Fatal("actual mixed source lost SortFunc runtime asset",err)}
    cases:=[]struct{name,source,want string}{
        {"string",`package main
import "slices"
func main(){i,b:=slices.BinarySearch([]string{"a","z"},"z");println(i,b)}
`,"stock BinarySearch requires a checked numeric scalar"},
        {"retained",`package main
import "slices"
func main(){f:=slices.BinarySearch[[]uint32,uint32];i,b:=f([]uint32{3,5},5);println(i,b)}
`,"stock BinarySearch requires an actual direct numeric call"},
        {"callback",`package main
import "slices"
func cmp(a,b int)int{if a<b{return -1};if a>b{return 1};return 0}
func main(){i,b:=slices.BinarySearchFunc([]int{3,5},5,cmp);println(i,b)}
`,"typed-ir external package initialization not yet lowered: slices"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        dir:=typedIRScalarBinarySearchFixture(t,tc.source)
        defer func(){
            recovered:=recover()
            if recovered==nil{return}
            refusal,ok:=recovered.(Reject);if !ok{panic(recovered)}
            if refusal.Code!="typed-ir-unsupported"||!strings.Contains(refusal.Detail,tc.want){t.Fatalf("different actual adjacent refusal: %+v",refusal)}
        }()
        status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
        t.Fatalf("adjacent source unexpectedly returned: %d",status)
    })}
}
