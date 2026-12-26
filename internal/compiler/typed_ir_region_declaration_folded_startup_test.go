package compiler

import(
 "go/ast"
 "go/constant"
 "go/types"
 "runtime"
 "testing"
)

func TestTypedIRRegionDeclarationAndFoldedStartupUses(t *testing.T){
 rows:=[]struct{name,source string;kind int}{
  {"folded-startup-root-has-no-runtime-read",`package main
var a=[2]int{4,5}
var local=[]int{len(a)}
func worker(c chan any){c<-a}
func main(){c:=make(chan any,1);go worker(c);v:=(<-c).([2]int);println(local[0],v[1])}
`,1},
  {"folded-startup-zero-initialized-frozen-array",`package main
var a [2]int
var local=[]int{len(a)}
func worker(c chan any){c<-a}
func main(){c:=make(chan any,1);go worker(c);v:=(<-c).([2]int);println(local[0],v[1])}
`,5},
  {"package-and-local-const-and-array-type-bounds",`package main
var a=[2]int{4,5}
var local=[]int{7}
const n=len(a)
type B [len(a)]byte
func score()int{const k=len(a);type C [len(a)]byte;var b B;var c C;return local[0]+n+k+len(b)+len(c)}
func worker(c chan any){c<-a}
func main(){c:=make(chan any,1);go worker(c);v:=(<-c).([2]int);println(score(),v[1])}
`,2},
  {"shared-generic-body-folded-in-every-instance",`package main
var a=[2]int{4,5}
var local=[]int{7}
func score[T ~int|~uint16](seed T)int{return local[0]+int(seed)+len(a)}
func worker(c chan any){c<-a}
func main(){c:=make(chan any,1);go worker(c);v:=(<-c).([2]int);println(score[int](3),score[uint16](4),v[1])}
`,3},
  {"shared-generic-body-evaluated-frozen-root-held",`package main
var a=[2]int{4,5}
var local=[]int{7}
func score[T ~int|~uint16](seed T)int{return local[0]+int(seed)+a[0]}
func worker(c chan any){c<-a}
func main(){c:=make(chan any,1);go worker(c);v:=(<-c).([2]int);println(score[int](3),score[uint16](4),v[1])}
`,4},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  src:=p.SourcePackage(1);parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{t.Fatal("missing actual checked lexical parents")}
  var sharedID,localID IRSymbolID
  for _,s:=range p.Symbols[1:]{if obj,ok:=s.Object.(*types.Var);ok&&s.Global&&src.Type.Scope().Lookup(obj.Name())==obj{
   if obj.Name()=="a"{sharedID=s.ID};if obj.Name()=="local"{localID=s.ID}
  }}
  if sharedID==0||localID==0{t.Fatal("missing actual checked roots")}
  init:=p.Function(p.Packages[1].InitFunction)
  var worker *IRFunction;var helpers []*IRFunction
  for _,f:=range p.Functions{if obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func);ok{
   if obj.Name()=="worker"{worker=f};if obj.Name()=="score"{helpers=append(helpers,f)}
  }}
  if init==nil||worker==nil{t.Fatal("actual startup/worker frame missing")}
  census,ok:=typedIRRegionGlobalRoots(p,src,b)
  if !ok||census==nil||!census.uses[worker][sharedID]{t.Fatal("actual lexical census lost evaluated worker use")}
  startupFold,declOnly,genericFold,genericEvaluated:=0,0,0,0
  var declarationUses []*ast.Ident;var constExpr ast.Expr
  for use,obj:=range src.Info.Uses{if obj!=p.Symbols[sharedID].Object{continue}
   if typedIRFoldedGlobalUse(p,b,src,init,sharedID,use,parents){startupFold++}
   if typedIRGlobalDeclarationOnlyUse(p,b,src,sharedID,use,parents){
    declOnly++;declarationUses=append(declarationUses,use)
    for n:=ast.Node(use);n!=nil;n=parents[n]{
     if v,ok:=parents[n].(*ast.ValueSpec);ok{if expr,ok:=n.(ast.Expr);ok{for _,same:=range v.Values{if same==expr{constExpr=expr}}}}
    }
   }
   for _,f:=range helpers{
    for n:=ast.Node(use);n!=nil;n=parents[n]{
     if n!=f.Body{continue}
     if typedIRFoldedGlobalUse(p,b,src,f,sharedID,use,parents){genericFold++
     }else if !typedIRGlobalDeclarationOnlyUse(p,b,src,sharedID,use,parents)&&census.uses[f][sharedID]{genericEvaluated++}
     break
    }
   }
  }
  switch row.kind{
  case 1,5:
   if startupFold!=1||census.startupRoot[sharedID]!=(row.kind==1){t.Fatal("checker-folded startup root changed actual destination-store ownership")}
   stores:=0
   for _,block:=range init.Blocks[1:]{for _,i:=range block.Instrs{for _,id:=range i.Places{
    if init.Places[id].Symbol!=sharedID{continue}
    if i.Op!=IRStore{t.Fatal("checker-folded startup wrongly acquired an evaluated root read")}
    stores++
   }}}
   if (row.kind==1&&stores!=1)||(row.kind==5&&stores!=0){t.Fatal("wrong actual explicit versus zero root initializer store count")}
  case 2:
   if declOnly!=4||len(declarationUses)!=4||constExpr==nil{t.Fatalf("checked declaration-only root count %d",declOnly)}
   saved:=src.Info.Types[constExpr];mutated:=saved;mutated.Value=constant.MakeUnknown()
   src.Info.Types[constExpr]=mutated
   _,counterfeit:=typedIRRegionGlobalRoots(p,src,b)
   src.Info.Types[constExpr]=saved
   if counterfeit{t.Fatal("counterfeit declaration value excused physical absence")}
  case 3:
   if len(helpers)!=2||helpers[0].Body!=helpers[1].Body||genericFold!=2||genericEvaluated!=0{t.Fatal("missing two independent folded helper frames")}
  case 4:
   if len(helpers)!=2||genericFold!=0||genericEvaluated!=2{t.Fatal("actual evaluated generic root incorrectly folded")}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.kind==4{
   if err==nil&&plan!=nil{t.Fatal("evaluated snapshot-root generic helper gained ordinary grant")}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("evaluated shared generic root emitted")}
   return
  }
  if err!=nil||plan==nil||plan.region==nil||plan.workerGlobals==nil||!plan.region.globalSlot(localID)||plan.region.globalSlot(sharedID)||!plan.workerGlobals.frozen.root(worker,sharedID){t.Fatal("independent actual ordinary/frozen ownership lost",err)}
  if (row.kind==1||row.kind==5)&&plan.region.startupShared(sharedID)!=(row.kind==1){t.Fatal("folded startup changed actual shared root destination permission")}
  if row.kind==3{for _,f:=range helpers{if !plan.region.owns(f){t.Fatal("generic frame not independently ordinary")}}}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 })}
}
