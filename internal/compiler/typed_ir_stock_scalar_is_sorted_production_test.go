package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRStockDirectScalarIsSortedActualSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
type ReachabilityField string
type Fields []ReachabilityField
type Ordinal int64
type Ordinals []Ordinal
func unsigned(data []uint64){
    view:=data[1:4]
    println(slices.IsSorted(view),data[0],data[4])
}
func fields(data Fields){println(slices.IsSorted[Fields,ReachabilityField](data))}
func labels(data []string){println(slices.IsSorted(data))}
func floats(data []float64){println(slices.IsSorted(data))}
func floats32(data []float32){println(slices.IsSorted(data))}
func word(data []uintptr){println(slices.IsSorted(data))}
func signed(data Ordinals){println(slices.IsSorted(data))}
func main(){
    unsigned([]uint64{71,2,9,9,53})
    fields(Fields{"\x00","\xfe","\xff"})
    labels([]string{"a","\xff\x00","\xff"})
    floats([]float64{-1,0,1.25})
    floats32([]float32{2,0,-1})
    word([]uintptr{1,9223372036854775808,18446744073709551615})
    signed(Ordinals{-9223372036854775808,0,9223372036854775807})
    var absent []uint64
    slices.IsSorted(absent)
    slices.IsSorted([]uint64{})
}
`)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual selected direct IsSorted profile")}
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil{t.Fatal("missing actual source")}
    var actual *types.Package
    for _,dep:=range source.Type.Imports(){if dep.Path()=="slices"{actual=dep}}
    if actual==nil||!actual.Complete(){t.Fatal("missing canonical slices")}
    fn,ok:=actual.Scope().Lookup("IsSorted").(*types.Func)
    if !ok||fn.Pkg()!=actual{t.Fatal("different canonical direct IsSorted declaration")}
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
    if stock.sorts==nil||stock.sorts.owner!=actual||stock.sorts.inventory==nil||stock.sorts.cmpInventory==nil||
        stock.iterStartup==nil||!stock.iterStartup.dueFor(1)||len(stock.sorts.calls)!=7{t.Fatal("different actual direct IsSorted source/iter/order receipt")}
    counts:=map[types.BasicKind]int{}
    viewCall,live,discard,wrongResult:=0,0,0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn{continue}
        c,ok:=stock.sorts.calls[i.Symbol]
        if !ok||!c.scalarIsSorted||c.scalarCompact||c.scalarSort||c.origin!=fn||c.binarySearch||c.linearSearch!=0||len(i.Inputs)!=1||len(i.Results)>1{t.Fatal("different actual direct scalar IsSorted")}
        counts[c.basic]++
        if len(i.Results)==0{discard++}else{live++}
        if err:=stock.sorts.checkSite(f,i,c);err!=nil{t.Fatal(err)}
        // The checked descriptor is sampled through the original view;
        // this source test does not execute the comparison.
        if f.Decl!=nil&&f.Decl.Name.Name=="unsigned"{
            found:=false
            for _,other:=range f.Blocks{for _,producer:=range other.Instrs{
                if producer.Op==IRLoad&&len(producer.Results)==1&&producer.Results[0]==i.Inputs[0]&&len(producer.Places)==1&&producer.Places[0]!=0&&int(producer.Places[0])<len(f.Places){
                    place:=f.Places[producer.Places[0]]
                    if place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                        if v,ok:=p.Symbols[place.Symbol].Object.(*types.Var);ok&&v.Name()=="view"&&!p.Symbols[place.Symbol].Global{found=true}
                    }
                }
            }}
            if !found{t.Fatal("missing actual sampled view descriptor")}
            viewCall++
        }
        wrong:=i;wrong.Op=IRFuncRef
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("retained scalar IsSorted callable granted")}
        wrong=i;wrong.Index=1
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("malformed scalar IsSorted metadata granted")}
        if len(i.Results)==1{
            wrong=i;wrong.Results=[]IRValueID{i.Inputs[0]}
            if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("different actual IsSorted result type granted")}
            wrongResult++
        }
        if c.basic==types.Uintptr{
            sizes:=p.GoSizes;p.GoSizes=typedIRScalarSearchUintptrSizes{sizes}
            _,refusal:=typedIRSlicesScalarIsSortedActual(stock,i,fn)
            p.GoSizes=sizes
            if refusal==nil||!strings.Contains(refusal.Error(),"requires checked 64-bit numeric uintptr"){t.Fatal("wrong synthetic scalar IsSorted uintptr width granted",refusal)}
        }
    }}}
    if viewCall!=1||live!=7||discard!=2||wrongResult!=7||counts[types.Uint64]!=3||counts[types.Int64]!=1||counts[types.String]!=2||counts[types.Float32]!=1||counts[types.Float64]!=1||counts[types.Uintptr]!=1||len(counts)!=6{t.Fatal("different actual direct scalar IsSorted census",counts,viewCall,live,discard)}
    if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("different final direct IsSorted receipt",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual direct scalar IsSorted source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    generated:=string(raw)
    for _,want:=range []string{"_g_sorted_view.len() - 1","while _g_sorted_i > 0","_g_sorted_view.get(_g_sorted_i)","_g_sorted_view.get(_g_sorted_i - 1)","_g_order_left.cmp(&_g_order_right)","_g_order_left.partial_cmp(&_g_order_right)","_g_order_left.is_nan()","_g_sorted_result = false; break","_g_sorted_i -= 1"}{
        if !strings.Contains(generated,want){t.Fatalf("actual direct scalar IsSorted source lacks %q",want)}
    }
    if strings.Contains(generated,"_g_sorted_view.set")||strings.Contains(generated,"go_slices_sort::sort_func"){t.Fatal("direct IsSorted-only source emitted mutation/callback")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("direct IsSorted-only source emitted unrelated SortFunc runtime asset",err)}
}

func TestTypedIRStockDirectScalarIsSortedMixedAndAdjacent(t *testing.T){
    typedIRMathPureTestProfile(t)
    mixed:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
func compare(x,y int16)int{if x<y{return -1};if x>y{return 1};return 0}
func main(){
    data:=[]int16{5,2,5}
    slices.Sort(data)
    i,b:=slices.BinarySearch(data,int16(5))
    j,c:=slices.Index(data,int16(5)),slices.Contains(data,int16(2))
    slices.SortFunc(data,compare)
    compact:=slices.Compact(data)
    sorted:=slices.IsSorted(compact)
    println(i,b,j,c,len(compact),sorted)
}
`)
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(mixed,".",out,"none","","omit");status!=0{t.Fatal("actual mixed scalar Sort/binary/comparable/SortFunc source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    for _,want:=range []string{"_g_sorted_view.len() - 1","_g_compact_view.view(None, Some(_g_compact_kept), None)","_g_scalar_sort_values.sort_unstable()","while _g_search_lo < _g_search_hi","while _g_linear_i < _g_linear_n","go_slices_sort::sort_func"}{
        if !strings.Contains(string(raw),want){t.Fatalf("actual mixed source lacks independently supported %q",want)}
    }
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));err!=nil{t.Fatal("actual mixed source lost existing SortFunc asset",err)}
    cases:=[]struct{name,source,want string}{
        {"retained",`package main
import "slices"
func main(){data:=[]int{3,5};f:=slices.IsSorted[[]int,int];println(f(data))}
`,"stock IsSorted requires an actual direct scalar bool call"},
        {"callback",`package main
import "slices"
func compare(x,y int)int{if x<y{return -1};if x>y{return 1};return 0}
func main(){println(slices.IsSortedFunc([]int{3,5},compare))}
`,"typed-ir external package initialization not yet lowered: slices"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        dir:=typedIRScalarBinarySearchFixture(t,tc.source)
        defer func(){
            r:=recover();if r==nil{return}
            refusal,ok:=r.(Reject);if !ok{panic(r)}
            if refusal.Code!="typed-ir-unsupported"||!strings.Contains(refusal.Detail,tc.want){t.Fatalf("different actual adjacent IsSorted refusal: %+v",refusal)}
        }()
        status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
        t.Fatalf("adjacent IsSorted source returned %d",status)
    })}
}
