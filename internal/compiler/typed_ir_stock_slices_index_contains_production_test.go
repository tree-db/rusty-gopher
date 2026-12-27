package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRStockScalarIndexContainsActualSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
type Seq uint64
type SeqView []Seq
func sequences(x SeqView,v Seq){
    println(slices.Index(x,v),slices.Contains(x,v))
    slices.Index(x,v)
    slices.Contains(x,v)
}
func runes(x []rune,v rune){println(slices.Index(x,v),slices.Contains(x,v))}
func numbers(x []float64,v float64){println(slices.Index(x,v),slices.Contains(x,v))}
func labels(x []string,v string){println(slices.Index(x,v),slices.Contains(x,v))}
func flags(x []bool,v bool){println(slices.Index(x,v),slices.Contains(x,v))}
func word(x []uintptr,v uintptr){println(slices.Index(x,v),slices.Contains(x,v))}
func main(){
    backing:=SeqView{2,9,9,15,20}
    sequences(backing[1:4],9)
    var absent SeqView
    sequences(absent,7)
    sequences(SeqView{},7)
    runes([]rune{66,65533,65533},65533)
    numbers([]float64{-1,0,2},0)
    labels([]string{"a","\xff\x00x","\xff\x00x"},"\xff\x00x")
    flags([]bool{true,false,true},false)
    word([]uintptr{1,9223372036854775808,18446744073709551615},9223372036854775808)
}
`)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual checked comparable profile")}
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil{t.Fatal("missing actual source")}
    var stockPackage *types.Package
    for _,dep:=range source.Type.Imports(){if dep.Path()=="slices"{stockPackage=dep}}
    if stockPackage==nil||!stockPackage.Complete(){t.Fatal("missing actual slices package")}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    inv,err:=collectTypedIRInterfaceInventory(p,b)
    if err!=nil{t.Fatal(err)}
    q,err:=inv.finishWithDiagnostics(nil)
    if err!=nil{t.Fatal(err)}
    stock,err:=prepareTypedIRStock(q,b)
    if err!=nil{t.Fatal(err)}
    if stock.sorts==nil||stock.sorts.owner!=stockPackage||stock.sorts.inventory==nil||stock.sorts.cmpInventory!=nil||
        stock.iterStartup==nil||!stock.iterStartup.dueFor(1)||len(stock.sorts.calls)!=12{
        t.Fatal("different actual scalar comparable transaction (no ordered cmp source grant)")
    }
    live,discard:=0,0
    counts:=map[types.BasicKind]int{}
    ops:=map[typedIRSlicesLinearSearch]int{}
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
        if !ok||fn.Pkg()!=stockPackage||(fn.Name()!="Index"&&fn.Name()!="Contains"){continue}
        c,ok:=stock.sorts.calls[i.Symbol]
        if !ok||c.origin!=fn||c.binarySearch||c.linearSearch==0{t.Fatal("missing exact actual scalar comparable operation")}
        if err:=stock.sorts.checkSite(f,i,c);err!=nil{t.Fatal(err)}
        counts[c.basic]++;ops[c.linearSearch]++
        if len(i.Results)==0{discard++}else if len(i.Results)==1{live++}else{t.Fatal("different actual comparable result arity")}
        wrong:=i;wrong.Op=IRFuncRef
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("retained Index/Contains callable granted")}
        wrong=i;wrong.Index=1
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("malformed comparable metadata granted")}
        if c.basic==types.Uintptr{
            actual:=p.GoSizes
            p.GoSizes=typedIRScalarSearchUintptrSizes{actual}
            _,refusal:=typedIRSlicesLinearSearchActual(stock,i,fn)
            p.GoSizes=actual
            if refusal==nil||!strings.Contains(refusal.Error(),"requires checked 64-bit numeric uintptr"){t.Fatal("wrong synthetic comparable uintptr width granted",refusal)}
        }
    }}}
    if live!=12||discard!=2||counts[types.Uint64]!=4||counts[types.Int32]!=2||counts[types.Float64]!=2||counts[types.String]!=2||
        counts[types.Bool]!=2||counts[types.Uintptr]!=2||len(counts)!=6||ops[typedIRSlicesLinearIndex]!=7||ops[typedIRSlicesLinearContains]!=7{
        t.Fatal("different actual comparable source call census",live,discard,counts,ops)
    }
    if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("different final actual comparable source/site receipt",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual comparable source-only emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    generated:=string(raw)
    for _,want:=range []string{"while _g_linear_i < _g_linear_n","_g_linear_slice.get(_g_linear_i) == _g_linear_target","_g_linear_result = _g_linear_i; break","_g_linear_result >= 0","Vec<u8>"}{
        if !strings.Contains(generated,want){t.Fatalf("actual comparable source lacks %q",want)}
    }
    if strings.Contains(generated,"_g_order_left.partial_cmp")||strings.Contains(generated,"go_slices_sort::sort_func"){t.Fatal("comparable-only source emitted unrelated ordered/sort operation")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("comparable-only source emitted unrelated SortFunc asset",err)}
}

func TestTypedIRStockScalarIndexContainsMixedAndAdjacent(t *testing.T){
    typedIRMathPureTestProfile(t)
    mixed:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
func main(){
    data:=[]uint64{1,3,3,7}
    i,b:=slices.BinarySearch(data,uint64(3))
    j:=slices.Index(data,uint64(3))
    c:=slices.Contains(data,uint64(8))
    println(i,b,j,c)
}
`)
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(mixed,".",out,"none","","omit");status!=0{t.Fatal("actual mixed ordered/comparable source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    if !strings.Contains(string(raw),"while _g_search_lo < _g_search_hi")||!strings.Contains(string(raw),"while _g_linear_i < _g_linear_n"){t.Fatal("actual mixed source lacks distinct admitted search operations")}
    cases:=[]struct{name,source,want string}{
        {"record",`package main
import "slices"
type Item struct{Number int}
func main(){println(slices.Contains([]Item{{Number:1}},Item{Number:1}))}
`,"stock Index/Contains requires checked scalar comparable values"},
        {"retained",`package main
import "slices"
func main(){f:=slices.Index[[]int,int];println(f([]int{3,5},5))}
`,"stock Index/Contains requires an actual direct scalar call"},
        {"callback",`package main
import "slices"
func check(v int)bool{return v==3}
func main(){println(slices.ContainsFunc([]int{3,5},check))}
`,"typed-ir external package initialization not yet lowered: slices"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        dir:=typedIRScalarBinarySearchFixture(t,tc.source)
        defer func(){
            v:=recover();if v==nil{return}
            refusal,ok:=v.(Reject);if !ok{panic(v)}
            if refusal.Code!="typed-ir-unsupported"||!strings.Contains(refusal.Detail,tc.want){t.Fatalf("different actual adjacent comparable refusal: %+v",refusal)}
        }()
        status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
        t.Fatalf("adjacent comparable source returned %d",status)
    })}
}
