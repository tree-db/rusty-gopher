package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRSlicesHeterogeneousProductionSource=`package main
import "slices"
type Needle int16
type Entry struct{Code int32; Mark int64}
type Entries []Entry
var trace int64
func compare(e Entry,target Needle)int{
    trace=trace*23+e.Mark
    if e.Code<int32(target){return -1}
    if e.Code>int32(target){return 1}
    return 0
}
func alternate(e Entry,target Needle)int{
    trace=trace*37+e.Mark
    if e.Code<int32(target){return -1}
    if e.Code>int32(target){return 1}
    return 0
}
func direct(data Entries,target Needle){
    i,b:=slices.BinarySearchFunc(data,target,((compare)))
    println(i,b,trace)
    slices.BinarySearchFunc(data,target,compare)
    j,c:=slices.BinarySearchFunc(data,target,alternate)
    println(j,c,trace)
}
func local(data []Entry,target int64){
    cmp:=((func(e Entry,target int64)int{
        trace=trace*29+e.Mark
        if int64(e.Code)<target{return -1}
        if int64(e.Code)>target{return 1}
        return 0
    }))
    i,b:=slices.BinarySearchFunc(data,target,((cmp)))
    println(i,b,trace)
}
func varNamed(data Entries,target Needle){
    var cmp = ((compare))
    i,b:=slices.BinarySearchFunc(data,target,((cmp)))
    println(i,b,trace)
}
func varLocal(data []Entry,target int64){
    var cmp = ((func(e Entry,target int64)int{
        trace=trace*31+e.Mark
        if int64(e.Code)<target{return -1}
        if int64(e.Code)>target{return 1}
        return 0
    }))
    i,b:=slices.BinarySearchFunc(data,target,((cmp)))
    println(i,b,trace)
}
func main(){
    direct(Entries{{Code:-11,Mark:5},{Code:6,Mark:7},{Code:6,Mark:11},{Code:15,Mark:13}},6)
    local([]Entry{{Code:-9,Mark:19},{Code:5,Mark:23},{Code:20,Mark:29}},7)
    varNamed(Entries{{Code:1,Mark:31},{Code:7,Mark:37}},7)
    varLocal([]Entry{{Code:3,Mark:41},{Code:9,Mark:43}},4)
}
`

func TestTypedIRStockHeterogeneousBinarySearchFuncActualSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=typedIRScalarBinarySearchFixture(t,typedIRSlicesHeterogeneousProductionSource)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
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
    if stock.sorts==nil||stock.sorts.inventory==nil||stock.sorts.cmpInventory!=nil||stock.iterStartup==nil||!stock.iterStartup.dueFor(1)||
        len(stock.sorts.calls)!=2||len(stock.sorts.callbackFrames)!=4||len(stock.sorts.callbackSites)!=4{
        t.Fatal("different actual heterogeneous source/iter/comparator receipts")
    }
    source:=p.SourcePackage(1)
    var actual *types.Package
    for _,dep:=range source.Type.Imports(){if dep.Path()=="slices"{actual=dep}}
    if actual==nil||stock.sorts.owner!=actual{t.Fatal("different actual canonical slices owner")}
    live,discard,named,local:=0,0,0,0
    swapped:=0
    for f,sites:=range stock.sorts.callbackSites{
        frame:=stock.sorts.callbackFrames[f]
        for span,site:=range sites{
            call:=frame.at(site.call)
            if call==nil||call.Span!=span{t.Fatal("missing actual callback site")}
            c,ok:=stock.sorts.calls[call.Symbol]
            if !ok||!c.binarySearchFunc||!c.binarySearch||c.origin!=actual.Scope().Lookup("BinarySearchFunc"){t.Fatal("different actual checked direct heterogeneous op")}
            if err:=stock.sorts.checkSite(f,*call,c);err!=nil{t.Fatal(err)}
            if len(call.Results)==0{discard++}else{live++}
            constructor:=frame.at(site.constructor)
            if constructor==nil{t.Fatal("missing actual comparator constructor")}
            switch constructor.Op{
            case IRFuncRef:named++
            case IRMakeClosure:local++
            default:t.Fatal("different actual comparator constructor")
            }
            // Correct signature alone cannot grant a callback: change
            // actual producer to zero, retaining the result ID/type.
            // No application or fault runs; this only tests admission.
            old:=*constructor
            constructor.Op=IRZero
            wrongFrame,buildErr:=typedIRSlicesSearchFuncFrameIndex(p,f)
            if buildErr!=nil{*constructor=old;t.Fatal(buildErr)}
            _,rejected:=wrongFrame.check(stock,c,*call)
            *constructor=old
            if rejected==nil{t.Fatal("zero comparator constructor granted")}
            // The actual constructor's own IR type and checked
            // expression span are both required, not merely its value
            // table type or another local function with that signature.
            constructor.Type=c.params[0]
            wrongFrame,buildErr=typedIRSlicesSearchFuncFrameIndex(p,f)
            if buildErr!=nil{*constructor=old;t.Fatal(buildErr)}
            _,rejected=wrongFrame.check(stock,c,*call)
            *constructor=old
            if rejected==nil{t.Fatal("wrong comparator constructor IR type granted")}
            constructor.Span=call.Span
            wrongFrame,buildErr=typedIRSlicesSearchFuncFrameIndex(p,f)
            if buildErr!=nil{*constructor=old;t.Fatal(buildErr)}
            _,rejected=wrongFrame.check(stock,c,*call)
            *constructor=old
            if rejected==nil{t.Fatal("wrong comparator constructor source span granted")}
            if constructor.Op==IRFuncRef{
                for _,otherSite:=range sites{
                    other:=frame.at(otherSite.constructor)
                    if other==nil||other.Op!=IRFuncRef||other.Symbol==constructor.Symbol{continue}
                    if !typedIRSlicesSameType(p,other.Type,constructor.Type){continue}
                    constructor.Symbol,constructor.Instance=other.Symbol,other.Instance
                    wrongFrame,buildErr=typedIRSlicesSearchFuncFrameIndex(p,f)
                    if buildErr!=nil{*constructor=old;t.Fatal(buildErr)}
                    _,rejected=wrongFrame.check(stock,c,*call)
                    *constructor=old
                    if rejected==nil{t.Fatal("alternate same-signature comparator source granted")}
                    swapped++
                    break
                }
            }
            if site.symbol!=0{
                store:=frame.at(site.store)
                if store==nil{t.Fatal("missing actual local comparator store")}
                block:=&f.Blocks[site.store.block]
                prior:=block.Instrs
                duplicate:=append([]IRInstr(nil),prior[:site.store.index+1]...)
                duplicate=append(duplicate,*store)
                duplicate=append(duplicate,prior[site.store.index+1:]...)
                block.Instrs=duplicate
                wrongFrame,buildErr=typedIRSlicesSearchFuncFrameIndex(p,f)
                if buildErr!=nil{block.Instrs=prior;t.Fatal(buildErr)}
                loc:=wrongFrame.calls[span]
                altered:=wrongFrame.at(loc)
                if altered==nil{block.Instrs=prior;t.Fatal("missing actual altered callback site")}
                _,rejected=wrongFrame.check(stock,c,*altered)
                block.Instrs=prior
                if rejected==nil{t.Fatal("multiply initialized comparator slot granted")}
                // A second symbol-only declaration after initialization
                // can reset the slot; it is not part of Places.
                declaration:=frame.at(site.declare)
                if declaration==nil{t.Fatal("missing actual local comparator declaration")}
                reset:=append([]IRInstr(nil),prior[:site.store.index+1]...)
                reset=append(reset,*declaration)
                reset=append(reset,prior[site.store.index+1:]...)
                block.Instrs=reset
                wrongFrame,buildErr=typedIRSlicesSearchFuncFrameIndex(p,f)
                if buildErr!=nil{block.Instrs=prior;t.Fatal(buildErr)}
                altered=wrongFrame.at(wrongFrame.calls[span])
                if altered==nil{block.Instrs=prior;t.Fatal("missing actual reset callback site")}
                _,rejected=wrongFrame.check(stock,c,*altered)
                block.Instrs=prior
                if rejected==nil{t.Fatal("symbol-only callback reset granted")}
                // A malformed derived place rooted at that function
                // slot cannot be silently ignored by the place census.
                places:=f.Places
                derived:=f.Places[site.loadPlace]
                derived.ID=IRPlaceID(len(places))
                derived.Parent=site.loadPlace
                f.Places=append(append([]IRPlace(nil),places...),derived)
                wrongFrame,buildErr=typedIRSlicesSearchFuncFrameIndex(p,f)
                if buildErr!=nil{f.Places=places;t.Fatal(buildErr)}
                _,rejected=wrongFrame.check(stock,c,*call)
                f.Places=places
                if rejected==nil{t.Fatal("derived callback slot place granted")}
            }
        }
    }
    if live!=5||discard!=1||named!=4||local!=2||swapped!=3{t.Fatal("different actual heterogeneous comparator census",live,discard,named,local,swapped)}
    if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("different final actual heterogeneous site proof",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual heterogeneous source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    emitted:=string(raw)
    // Distinct actual call tokens: every loop comparison samples a
    // new midpoint and the short-circuit final calls again at index.
    for _,want:=range []string{
        "while _g_search_lo < _g_search_hi",
        "_g_search_cmp.call_or((_g_search_slice.get(_g_search_h), _g_search_target.clone())",
        "_g_search_lo < _g_search_n && _g_search_cmp.call_or((_g_search_slice.get(_g_search_lo), _g_search_target.clone())",
        "_g_call_result_0","_g_call_result_1",
    }{if !strings.Contains(emitted,want){t.Fatalf("missing actual heterogeneous source token %q",want)}}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("callback-search-only program emitted unrelated SortFunc module",err)}
}

func TestTypedIRStockHeterogeneousBinarySearchFuncCoexistsWithScalarSearch(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
func compare(v int16,target int64)int{if int64(v)<target{return -1};if int64(v)>target{return 1};return 0}
func same(v,target int)int{if v<target{return -1};if v>target{return 1};return 0}
func main(){
    data:=[]int16{-3,5,5,8}
    i,b:=slices.BinarySearch(data,int16(5))
    j,c:=slices.BinarySearchFunc(data,int64(5),compare)
    k,d:=slices.BinarySearchFunc([]int{3,5},5,same)
    println(i,b,j,c,k,d)
}
`)
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual scalar and heterogeneous source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    emitted:=string(raw)
    if !strings.Contains(emitted,"_g_order_left.cmp")||!strings.Contains(emitted,"_g_search_cmp.call_or")||strings.Contains(emitted,"go_slices_sort::sort_func"){t.Fatal("actual mixed source lost distinct checked search operations")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("mixed search-only source emitted unrelated SortFunc asset",err)}
}

func TestTypedIRStockHeterogeneousBinarySearchFuncRefusesUnprovedCallbacks(t *testing.T){
    typedIRMathPureTestProfile(t)
    cases:=[]struct{name,source,want string}{
        {"captured",`package main
import "slices"
func run(x []int16,t int16,bias int16){
    c:=func(v,t int16)int{if v+bias<t{return -1};if v+bias>t{return 1};return 0}
    i,b:=slices.BinarySearchFunc(x,t,c);println(i,b)
}
func main(){run([]int16{3,5},4,1)}
`,"stock BinarySearchFunc requires an actual nonnil local comparator constructor"},
        {"parameter",`package main
import "slices"
func compare(x,y int16)int{if x<y{return -1};if x>y{return 1};return 0}
func run(x []int16,t int16,c func(int16,int16)int){i,b:=slices.BinarySearchFunc(x,t,c);println(i,b)}
func main(){run([]int16{4,7},7,compare)}
`,"different actual local BinarySearchFunc callback slot"},
        {"retained",`package main
import "slices"
func compare(x int16,y int64)int{if int64(x)<y{return -1};if int64(x)>y{return 1};return 0}
func main(){f:=slices.BinarySearchFunc[[]int16,int16,int64];i,b:=f([]int16{4,7},7,compare);println(i,b)}
`,"stock BinarySearchFunc requires its actual direct checked comparator call"},
        {"nonvalue",`package main
import "slices"
func compare(x,y string)int{if x<y{return -1};if x>y{return 1};return 0}
func main(){i,b:=slices.BinarySearchFunc([]string{"a","b"},"b",compare);println(i,b)}
`,"stock BinarySearchFunc initially requires checked scalar/record value-only comparands"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        dir:=typedIRScalarBinarySearchFixture(t,tc.source)
        defer func(){
            value:=recover();if value==nil{return}
            refusal,ok:=value.(Reject);if !ok{panic(value)}
            if refusal.Code!="typed-ir-unsupported"||!strings.Contains(refusal.Detail,tc.want){t.Fatalf("different actual adjacent callback refusal: %+v",refusal)}
        }()
        status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
        t.Fatalf("adjacent callback source unexpectedly returned %d",status)
    })}
}
