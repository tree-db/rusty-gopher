package compiler

import(
 "crypto/sha256"
 "fmt"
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
 seenAssembly:=0
 for _,receipt:=range q.receipts{
  if receipt.path=="internal/reflectlite"{
   if receipt.commentAssemblyOrder!="asm.s"||receipt.commentAssemblyPins!="asm.s:f92c821a60f978ed528d1bfe5846212b5047eba1628f7735abcd95e9f444e9e5"{t.Fatal("missing exact selected inert assembly receipt")}
   seenAssembly++
  }else if receipt.commentAssemblyOrder!=""||receipt.commentAssemblyPins!=""{t.Fatal("unrelated stock startup received selected assembly receipt")}
 }
 if seenAssembly!=1{t.Fatal("different actual selected comment-only source receipt count",seenAssembly)}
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
 reflectlite:=p.StockProfile.packages["internal/reflectlite"]
 copied=reflectlite;copied.SFiles=[]string{"asm.s","extra.s"}
 p.StockProfile.packages["internal/reflectlite"]=copied
 err=q.revalidate(stock)
 p.StockProfile.packages["internal/reflectlite"]=reflectlite
 if err==nil{t.Fatal("altered selected stock assembly metadata admitted")}
 if err=q.revalidate(stock);err!=nil{t.Fatal("restored exact assembly metadata",err)}
 copied=reflectlite;copied.IgnoredOtherFiles=[]string{"alternate.s"}
 p.StockProfile.packages["internal/reflectlite"]=copied
 err=q.revalidate(stock)
 p.StockProfile.packages["internal/reflectlite"]=reflectlite
 if err==nil{t.Fatal("copied ignored stock foreign metadata admitted")}
 if err=q.revalidate(stock);err!=nil{t.Fatal("restored exact ignored assembly metadata",err)}
 out:=filepath.Join(t.TempDir(),"generated")
 if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual standalone sort.Ints source emission",status)}
 raw,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
 for _,marker:=range []string{"_g_scalar_sort_values.sort_unstable()","_g_scalar_sort_view.set(_g_scalar_sort_i, _g_scalar_sort_value)"}{
  if !strings.Contains(string(raw),marker){t.Fatal("missing existing ordered scalar sort expression",marker)}
 }
 if _,err:=os.Stat(filepath.Join(out,"src","go_slices_sort.rs"));!os.IsNotExist(err){t.Fatal("standalone Ints unexpectedly emits SortFunc asset",err)}
}

const typedIRSortIntsConvertedSource=`package main
import "sort"
type Values []int
type Alias = Values
func main(){
 a:=Values{5,1,4};sort.Ints(a)
 b:=Alias{99,7,-2,7,88}
 sub:=b[1:4]
 sort.Ints((sub))
 sort.Ints((nil))
 println(a[0],a[1],a[2])
 println(b[0],b[1],b[2],b[3],b[4])
 sub[2]=14
 println(b[3])
}
`

func TestTypedIRStockSortIntsConvertedProductionParity(t *testing.T){
 const stderr="1 4 5\n99 -2 7 7 88\n14\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-sort-named-conversion",func(*testing.T)string{return typedIRSortIntsConvertedSource},"",stderr)
}

func TestTypedIRStockSortIntsConvertedPhysicalReceipt(t *testing.T){
 typedIRMathPureTestProfile(t)
 dir:=typedIRScalarBinarySearchFixture(t,typedIRSortIntsConvertedSource)
 p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
 planner,err:=inventory.finishWithDiagnostics(nil);if err!=nil{t.Fatal(err)}
 stock,err:=prepareTypedIRStock(planner,b);if err!=nil{t.Fatal(err)}
 q:=stock.sortInts
 if q==nil||len(q.sites)!=1{t.Fatal("missing exact converted sort caller")}
 for f,sites:=range q.sites{
  if len(sites)!=3{t.Fatal("missing exact converted/nil sort sites")}
  find:=func(id IRValueID)*IRInstr{
   for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
    op:=&f.Blocks[j].Instrs[k]
    if len(op.Results)==1&&op.Results[0]==id{return op}
   }}
   t.Fatal("missing ordinary producer",id);return nil
  }
  a:=find(sites[0].instruction.Inputs[0])
  sub:=find(sites[1].instruction.Inputs[0])
  nilValue:=find(sites[2].instruction.Inputs[0])
  if a.Op!=IRConvert||sub.Op!=IRConvert||len(a.Inputs)!=1||len(sub.Inputs)!=1||
    a.Span!=sites[0].instruction.Span||sub.Span!=sites[1].instruction.Span||
    nilValue.Op!=IRZero||nilValue.Span!=p.SpanNode(sites[2].expression.Args[0]){t.Fatal("did not exercise actual implicit assignment and contextual nil")}
  old:=*sub
  changed:=typedIRMethodSiteCloneInstruction(old)
  changed.Inputs[0]=a.Inputs[0]
  *sub=changed
  if err=verifyTypedIR(p);err!=nil{t.Fatal("not a valid same-type earlier conversion operand control",err)}
  if _,err=q.checkSite(f,sites[1].block,sites[1].index);err==nil{t.Fatal("copied earlier named slice source admitted")}
  *sub=old
  if err=q.revalidate(stock);err!=nil{t.Fatal("restored converted sort receipt",err)}
 }
}

func TestTypedIRStockSortIntsAdjacentSourceRefusals(t *testing.T){
 typedIRMathPureTestProfile(t)
 cases:=[]string{
  `package main
import "sort"
func main(){a:=[]int{3,1};sort.Ints(a);println(sort.IntsAreSorted(a))}
`,
  `package main
import "sort"
func main(){a:=[]float64{3,1};println(sort.Float64sAreSorted(a))}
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
 s.sortInts=&typedIRStockSortIntsProvider{stock:s,owners:map[*types.Package]bool{},sites:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{},operands:map[*IRFunction][]typedIRStockSortOperandReceipt{},references:map[*IRFunction][]*typedIRExternalCallableValueFormation{},searchSites:map[*IRFunction][]typedIRStockSearchReceipt{},interfaceSites:map[*IRFunction][]typedIRStockSortInterfaceReceipt{}}
 inactive()
 source:=types.NewPackage("example.invalid/source","source")
 for _,provider:=range []*typedIRStockSortIntsProvider{
  {stock:&preparedTypedIRStock{}},
  {stock:s,origin:types.NewFunc(0,types.NewPackage("sort","sort"),"Ints",types.NewSignatureType(nil,nil,nil,nil,nil,false))},
  {stock:s,owners:map[*types.Package]bool{source:true}},
  {stock:s,sites:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{&IRFunction{}:nil}},
  {stock:s,operands:map[*IRFunction][]typedIRStockSortOperandReceipt{&IRFunction{}:{{}}}},
  {stock:s,references:map[*IRFunction][]*typedIRExternalCallableValueFormation{&IRFunction{}:nil}},
  {stock:s,searchOrigin:types.NewFunc(0,types.NewPackage("sort","sort"),"Search",types.NewSignatureType(nil,nil,nil,nil,nil,false))},
  {stock:s,searchSites:map[*IRFunction][]typedIRStockSearchReceipt{&IRFunction{}:nil}},
  {stock:s,interfaceOrigin:types.NewFunc(0,types.NewPackage("sort","sort"),"Sort",types.NewSignatureType(nil,nil,nil,nil,nil,false))},
  {stock:s,interfaceSites:map[*IRFunction][]typedIRStockSortInterfaceReceipt{&IRFunction{}:nil}},
  {stock:s,receipts:[]*typedIRStockInventoryReceipt{{}}},
 }{
  s.sortInts=provider
  if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||!strings.Contains(err.Error(),"stock sort.Ints provider is outside dependency capsule scope"){
   t.Fatalf("active or misbound ordinary sort.Ints provider entered capsule: %v %v",rows,err)
  }
 }
 t.Log("EXACT_STOCK_SORT_INACTIVE_CAPSULE_ORPHAN_OPERAND_REFUSED")
}

func TestTypedIRStockCommentOnlySelectedAssemblyCustody(t *testing.T){
 dir:=t.TempDir()
 path:=filepath.Join(dir,"asm.s")
 source:=[]byte("// selected comment-only assembler stub\n\t// no executable content\n")
 hash:=func(raw []byte)string{return fmt.Sprintf("%x",sha256.Sum256(raw))}
 pins:=map[string]string{"asm.s":hash(source)}
 write:=func(raw []byte){t.Helper();if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
 write(source)
 order,receipt,err:=typedIRStockCommentAssemblyInventory(dir,[]string{"asm.s"},pins)
 if err!=nil||order!="asm.s"||receipt!="asm.s:"+pins["asm.s"]{t.Fatal("different selected pure comment assembly custody",order,receipt,err)}
 if _,_,err:=typedIRStockCommentAssemblyInventory(dir,[]string{"asm.s"},nil);err==nil{t.Fatal("ordinary default stock inventory granted assembly")}
 for _,names:=range [][]string{nil,{"asm.s","asm.s"},{"other.s"},{path},{"asm.s","extra.s"}}{
  if _,_,err:=typedIRStockCommentAssemblyInventory(dir,names,pins);err==nil{t.Fatalf("copied selected assembly metadata admitted: %v",names)}
 }
 write([]byte("// a different inert comment\n"))
 if _,_,err:=typedIRStockCommentAssemblyInventory(dir,[]string{"asm.s"},pins);err==nil{t.Fatal("different pinned comment bytes admitted")}
 for _,raw:=range []string{"TEXT ·f(SB),$0-0\n","// comment\nDATA ·x(SB)/8,$1\n","//go:linkname foreign runtime.foreign\n","//go:build linux\n","// +build linux\n","//line generated.s:1\n","#include \"textflag.h\"\n","// comment\rTEXT code\n","// comment\x00\n","/* unterminated comment"}{
  write([]byte(raw))
  if _,_,err:=typedIRStockCommentAssemblyInventory(dir,[]string{"asm.s"},map[string]string{"asm.s":hash([]byte(raw))});err==nil{t.Fatalf("non-comment-only selected assembly admitted: %q",raw)}
 }
 write(source)
 extra:=filepath.Join(dir,"extra.s")
 if err:=os.WriteFile(extra,[]byte("// not in exact pinned roster\n"),0600);err!=nil{t.Fatal(err)}
 if _,_,err:=typedIRStockCommentAssemblyInventory(dir,[]string{"asm.s"},pins);err==nil{t.Fatal("extra physical assembly source admitted")}
 if err:=os.Remove(extra);err!=nil{t.Fatal(err)}
 if _,_,err:=typedIRStockCommentAssemblyInventory(dir,[]string{"asm.s"},pins);err!=nil{t.Fatal("restored exact comment-only assembly source",err)}
}
