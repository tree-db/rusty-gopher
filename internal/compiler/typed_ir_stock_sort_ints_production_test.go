package compiler

import(
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRSortIntsNeutralSource=`package main
import "sort"
func sample(v []int) []int { println("sample"); return v }
func main(){
 var nilValues []int
 sort.Ints(nilValues)
 empty:=make([]int,0)
 sort.Ints(empty)
 values:=[]int{99,4,-3,4,-9223372036854775808,9223372036854775807,88}
 alias:=values
 view:=values[1:6]
 sort.Ints(sample(view))
 println(nilValues==nil,empty==nil,len(empty),cap(empty))
 println(values[0],values[1],values[2],values[3],values[4],values[5],values[6])
 println(alias[1],alias[5],len(view),cap(view))
 view[1]=17
 println(alias[2])
}
`

func TestTypedIRStockSortIntsOrdinaryProductionParity(t *testing.T){
 const stderr="sample\ntrue false 0 0\n99 -9223372036854775808 -3 4 4 9223372036854775807 88\n-9223372036854775808 9223372036854775807 5 6\n17\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-canonical-sort-ints",func(*testing.T)string{return typedIRSortIntsNeutralSource},"",stderr)
}

func TestTypedIRStockSortIntsActualSourceAndPhysicalReceipt(t *testing.T){
 typedIRMathPureTestProfile(t)
 dir:=typedIRScalarBinarySearchFixture(t,typedIRSortIntsNeutralSource)
 p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 planner,err:=inventory.finishWithDiagnostics(nil);if err!=nil{t.Fatal(err)}
 stock,err:=prepareTypedIRStock(planner,b);if err!=nil{t.Fatal(err)}
 q:=stock.sortInts
 if q==nil||q.origin==nil||q.origin.Pkg().Path()!="sort"||len(q.owners)!=1||len(q.receipts)!=6||stock.iterStartup==nil||
    stock.sorts==nil||stock.sorts.used(){t.Fatal("different exact standalone sort.Ints/iter receipt")}
 count:=0
 for f,sites:=range q.sites{
  count+=len(sites)
  if len(sites)!=3{t.Fatal("different direct sort.Ints source-site census")}
  for _,site:=range sites{
   checked,err:=q.checkSite(f,site.block,site.index);if err!=nil||!site.same(checked){t.Fatal("different exact actual sort.Ints source site",err)}
  }
  first,second:=sites[0],sites[1]
  prior:=f.Blocks[first.block].Instrs[first.index]
  row:=&f.Blocks[second.block].Instrs[second.index]
  old:=*row
  changed:=typedIRMethodSiteCloneInstruction(old)
  changed.Inputs[0]=prior.Inputs[0]
  *row=changed
  // The earlier same-type descriptor actually dominates this call.
  // Ordinary SSA remains well formed, but it is not this source operand.
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied same-type descriptor is not an ordinary valid IR control",err)}
  if _,err:=q.checkSite(f,second.block,second.index);err==nil{t.Fatal("copied previous slice descriptor admitted")}
  *row=old
  changed=typedIRMethodSiteCloneInstruction(old);changed.Op=IRFuncRef
  *row=changed
  if _,err:=q.checkSite(f,second.block,second.index);err==nil{t.Fatal("copied retained sort.Ints admitted")}
  *row=old
 }
 if count!=3{t.Fatal("different actual direct sort.Ints physical count",count)}
 if err=q.revalidate(stock);err!=nil{t.Fatal(err)}
 // An altered selected transitive import receipt cannot grant startup.
 pkg:=p.StockProfile.packages["sort"]
 copied:=pkg
 copied.Imports=append([]string(nil),pkg.Imports...)
 copied.Imports=append(copied.Imports,"os")
 p.StockProfile.packages["sort"]=copied
 err=q.revalidate(stock)
 p.StockProfile.packages["sort"]=pkg
 if err==nil{t.Fatal("altered stock sort dependency closure admitted")}
 if err=q.revalidate(stock);err!=nil{t.Fatal("restored sort receipt",err)}
 out:=filepath.Join(t.TempDir(),"generated")
 if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual standalone sort.Ints source emission",status)}
 raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
 for _,marker:=range []string{"_g_scalar_sort_values.sort_unstable()","_g_scalar_sort_view.set(_g_scalar_sort_i, _g_scalar_sort_value)"}{
  if !strings.Contains(string(raw),marker){t.Fatal("missing existing ordered scalar sort expression",marker)}
 }
 if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("standalone Ints unexpectedly emits SortFunc asset",err)}
}

func TestTypedIRStockSortIntsAdjacentSourceRefusals(t *testing.T){
 typedIRMathPureTestProfile(t)
 cases:=[]string{
  `package main
import "sort"
func main(){a:=[]int{3,1}; f:=sort.Ints; f(a); println(a[0])}
`,
  `package main
import "sort"
func main(){a:=[]int{3,1};sort.Ints(a);println(sort.IntsAreSorted(a))}
`,
  `package main
import "sort"
func main(){a:=[]float64{3,1};sort.Float64s(a);println(a[0])}
`,
  `package main
import _ "sort"
func main(){println(1)}
`,
 }
 for j,source:=range cases{
  dir:=typedIRScalarBinarySearchFixture(t,source)
  out:=filepath.Join(t.TempDir(),"generated")
  var recovered any
  func(){defer func(){recovered=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
  reject,ok:=recovered.(Reject)
  if !ok||reject.Code!="typed-ir-unsupported"||!strings.Contains(reject.Detail,"sort"){
   t.Fatalf("adjacent stock sort case %d not independently refused: %#v",j,recovered)
  }
  if _,err:=os.Stat(out);!os.IsNotExist(err){t.Fatal("adjacent refused sort generated output",err)}
 }
}

func TestTypedIRImportOnlySortIntsMustBeInactive(t *testing.T){
 p:=&IRProgram{}
 q:=&typedIRInterfacePlanner{program:p}
 s:=&preparedTypedIRStock{program:p,owner:q}
 q.stock=s
 inactive:=func(){
  t.Helper()
  rows,err:=typedIRImportOnlyKnownProviders(p,q)
  if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||rows[1].role!="stock"||rows[1].owner!=s{
   t.Fatalf("different fixed capsule inert sort.Ints provider census: %v %v",rows,err)
  }
 }
 inactive()
 s.sortInts=&typedIRStockSortIntsProvider{stock:s,owners:map[*types.Package]bool{},sites:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{}}
 inactive()
 source:=types.NewPackage("example.invalid/source","source")
 for _,provider:=range []*typedIRStockSortIntsProvider{
  {stock:&preparedTypedIRStock{}},
  {stock:s,origin:types.NewFunc(0,types.NewPackage("sort","sort"),"Ints",types.NewSignatureType(nil,nil,nil,nil,nil,false))},
  {stock:s,owners:map[*types.Package]bool{source:true}},
  {stock:s,sites:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{&IRFunction{}:nil}},
  {stock:s,receipts:[]*typedIRStockInventoryReceipt{{}}},
 }{
  s.sortInts=provider
  if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||!strings.Contains(err.Error(),"stock sort.Ints provider is outside dependency capsule scope"){
   t.Fatalf("active or misbound ordinary sort.Ints provider entered capsule: %v %v",rows,err)
  }
 }
}
