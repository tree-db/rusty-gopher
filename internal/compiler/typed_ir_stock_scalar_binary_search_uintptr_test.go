package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Synthetic shape only for the checked uintptr-size refusal. All
// other size queries retain the actual selected checker, and the
// actual SDK/profile is not changed.
type typedIRScalarSearchUintptrSizes struct{types.Sizes}
func(s typedIRScalarSearchUintptrSizes) Sizeof(x types.Type)int64{
    if x!=nil{if b,ok:=x.Underlying().(*types.Basic);ok&&b.Kind()==types.Uintptr{return 4}}
    return s.Sizes.Sizeof(x)
}

func TestTypedIRStockUintptrBinarySearchActualSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
type Token uintptr
type Tokens []Token
func ordinary(data []uintptr,target uintptr){
    i,b:=slices.BinarySearch(data,target)
    println(i,b)
    slices.BinarySearch(data,target)
}
func nominal(data Tokens,target Token){
    i,b:=slices.BinarySearch[Tokens,Token](data,target)
    println(i,b)
}
func main(){
    ordinary([]uintptr{0,9223372036854775808,18446744073709551615},9223372036854775808)
    nominal(Tokens{1,9223372036854775808,18446744073709551615},18446744073709551615)
}
`)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    if p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual checked uintptr profile")}
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil{t.Fatal("missing actual source")}
    var actual *types.Package
    for _,dep:=range source.Type.Imports(){if dep.Path()=="slices"{actual=dep}}
    if actual==nil{t.Fatal("missing actual canonical slices package")}
    fn,ok:=actual.Scope().Lookup("BinarySearch").(*types.Func)
    if !ok||fn.Pkg()!=actual{t.Fatal("different checked scalar search declaration")}
    token:=source.Type.Scope().Lookup("Token").Type()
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
    if stock.sorts==nil||stock.sorts.owner!=actual||stock.sorts.cmpInventory==nil||stock.iterStartup==nil||!stock.iterStartup.dueFor(1)||len(stock.sorts.calls)!=2{
        t.Fatal("different actual numeric uintptr stock transaction")
    }
    plain,named,discard:=0,0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn{continue}
        c,ok:=stock.sorts.calls[i.Symbol]
        if !ok||!c.binarySearch||c.basic!=types.Uintptr||c.elem==0||int(c.elem)>=len(p.Types){t.Fatal("missing exact actual uintptr ordered call")}
        elem:=p.Types[c.elem].Go
        if p.GoSizes.Sizeof(elem)!=8{t.Fatal("different actual uintptr element width")}
        switch{case types.Identical(elem,types.Typ[types.Uintptr]):plain++
        case types.Identical(elem,token):named++
        default:t.Fatal("different actual named/plain uintptr identity",elem)}
        if len(i.Results)==0{discard++}else if len(i.Results)!=2{t.Fatal("different actual uintptr results")}
        if err:=stock.sorts.checkSite(f,i,c);err!=nil{t.Fatal(err)}
        actualSizes:=p.GoSizes
        p.GoSizes=typedIRScalarSearchUintptrSizes{actualSizes}
        _,refusal:=typedIRSlicesBinarySearchActual(stock,i,fn)
        p.GoSizes=actualSizes
        if refusal==nil||!strings.Contains(refusal.Error(),"requires checked 64-bit uintptr"){t.Fatal("wrong synthetic uintptr width granted",refusal)}
    }}}
    if plain!=2||named!=1||discard!=1{t.Fatal("different actual plain/named uintptr call census",plain,named,discard)}
    if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("different final actual uintptr source/site receipt",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual uintptr source-only emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    emitted:=string(raw)
    if !strings.Contains(emitted,"while _g_search_lo < _g_search_hi")||!strings.Contains(emitted,"_g_order_left.cmp")||!strings.Contains(emitted,"u64")||
        !strings.Contains(emitted,"9223372036854775808")||!strings.Contains(emitted,"18446744073709551615"){t.Fatal("actual uintptr source lost unsigned high-bit/search shape")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("uintptr search-only program emitted unrelated SortFunc asset",err)}
}
