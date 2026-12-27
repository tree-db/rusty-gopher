package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRStockDirectScalarSortActualSource(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=typedIRScalarBinarySearchFixture(t,`package main
import "slices"
type ID int64
type IDs []ID
type Label string
type Labels []Label
func unsigned(data []uint64){
    view:=data[1:4]
    alias:=view
    slices.Sort(view)
    println(data[0],alias[0],data[4])
}
func ids(data IDs){slices.Sort[IDs,ID](data);println(data[0])}
func labels(data []string){slices.Sort(data);println(len(data[0]))}
func namedLabels(data Labels){slices.Sort(data);println(len(data[0]))}
func word(data []uintptr){slices.Sort(data);println(data[0])}
func main(){
    unsigned([]uint64{71,9,2,9,53})
    ids(IDs{5,-9,5})
    labels([]string{"\xff\x00z","","a"})
    namedLabels(Labels{"\xfe","z","a"})
    word([]uintptr{18446744073709551615,1,9223372036854775808})
    var absent []uint64
    slices.Sort(absent)
    slices.Sort([]uint64{})
}
`)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{t.Fatal("different actual selected direct Sort profile")}
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil{t.Fatal("missing actual source")}
    var actual *types.Package
    for _,dep:=range source.Type.Imports(){if dep.Path()=="slices"{actual=dep}}
    if actual==nil||!actual.Complete(){t.Fatal("missing canonical slices")}
    fn,ok:=actual.Scope().Lookup("Sort").(*types.Func)
    if !ok||fn.Pkg()!=actual{t.Fatal("different canonical direct Sort declaration")}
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
        stock.iterStartup==nil||!stock.iterStartup.dueFor(1)||len(stock.sorts.calls)!=5{t.Fatal("different actual direct Sort source/iter/order receipt")}
    counts:=map[types.BasicKind]int{}
    viewCall:=0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=fn{continue}
        c,ok:=stock.sorts.calls[i.Symbol]
        if !ok||!c.scalarSort||c.origin!=fn||c.binarySearch||c.linearSearch!=0||len(i.Inputs)!=1||len(i.Results)!=0{t.Fatal("different actual direct scalar Sort")}
        counts[c.basic]++
        if err:=stock.sorts.checkSite(f,i,c);err!=nil{t.Fatal(err)}
        // The uint64 view is sampled through the same checked source
        // descriptor. The actual runtime fixture separately observes
        // alias writeback and outside-view values.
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
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("retained scalar Sort callable granted")}
        wrong=i;wrong.Index=1
        if err:=stock.sorts.checkSite(f,wrong,c);err==nil{t.Fatal("malformed scalar Sort metadata granted")}
        if c.basic==types.Uintptr{
            sizes:=p.GoSizes;p.GoSizes=typedIRScalarSearchUintptrSizes{sizes}
            _,refusal:=typedIRSlicesScalarSortActual(stock,i,fn)
            p.GoSizes=sizes
            if refusal==nil||!strings.Contains(refusal.Error(),"requires checked 64-bit numeric uintptr"){t.Fatal("wrong synthetic scalar Sort uintptr width granted",refusal)}
        }
    }}}
    if viewCall!=1||counts[types.Uint64]!=3||counts[types.Int64]!=1||counts[types.String]!=2||counts[types.Uintptr]!=1||len(counts)!=4{t.Fatal("different actual direct scalar Sort census",counts,viewCall)}
    if err:=stock.sorts.recheck(stock);err!=nil{t.Fatal("different final direct Sort receipt",err)}
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual direct scalar Sort source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    generated:=string(raw)
    for _,want:=range []string{"_g_scalar_sort_view.len()","_g_scalar_sort_view.get(_g_scalar_sort_i)","_g_scalar_sort_values.sort_unstable()","_g_scalar_sort_view.set(_g_scalar_sort_i, _g_scalar_sort_value)","Vec<u8>"}{
        if !strings.Contains(generated,want){t.Fatalf("actual direct scalar Sort source lacks %q",want)}
    }
    if strings.Contains(generated,"go_slices_sort::sort_func"){t.Fatal("direct Sort-only source emitted unrelated callback sort")}
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("direct Sort-only source emitted unrelated SortFunc runtime asset",err)}
}

func TestTypedIRStockDirectScalarSortMixedAndAdjacent(t *testing.T){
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
    println(i,b,j,c)
}
`)
    out:=filepath.Join(t.TempDir(),"generated")
    if status:=runTypedIR(mixed,".",out,"none","","omit");status!=0{t.Fatal("actual mixed scalar Sort/binary/comparable/SortFunc source emission",status)}
    raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"))
    if err!=nil{t.Fatal(err)}
    for _,want:=range []string{"_g_scalar_sort_values.sort_unstable()","while _g_search_lo < _g_search_hi","while _g_linear_i < _g_linear_n","go_slices_sort::sort_func"}{
        if !strings.Contains(string(raw),want){t.Fatalf("actual mixed source lacks independently supported %q",want)}
    }
    if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));err!=nil{t.Fatal("actual mixed source lost existing SortFunc asset",err)}
    cases:=[]struct{name,source,want string}{
        {"float",`package main
import "slices"
func main(){data:=[]float64{2,-1,0};slices.Sort(data);println(data[0])}
`,"not float unstable equal-key identity"},
        {"retained",`package main
import "slices"
func main(){data:=[]int{3,5};f:=slices.Sort[[]int,int];f(data);println(data[0])}
`,"stock Sort requires an actual direct scalar void call"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        dir:=typedIRScalarBinarySearchFixture(t,tc.source)
        defer func(){
            r:=recover();if r==nil{return}
            refusal,ok:=r.(Reject);if !ok{panic(r)}
            if refusal.Code!="typed-ir-unsupported"||!strings.Contains(refusal.Detail,tc.want){t.Fatalf("different actual adjacent Sort refusal: %+v",refusal)}
        }()
        status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
        t.Fatalf("adjacent Sort source returned %d",status)
    })}
}
