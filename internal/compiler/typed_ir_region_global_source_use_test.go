package compiler

import(
 "go/ast"
 "go/constant"
 "go/types"
 "runtime"
 "testing"
)

func TestTypedIRRegionGlobalSourceUseCensus(t *testing.T){
 rows:=[]struct{name,source string;refuse bool}{
  {"unemitted-declaration-and-literal-root-use",`package main
var local=[]int{3,4}
var frozen uint16=7
func dead(){println(local[0],frozen);_=func(){println(local[1],frozen)}}
func live()int{return local[0]}
func worker(c chan any){c<-frozen}
func main(){c:=make(chan any,1);go worker(c);local[0]=8;println(live(),(<-c).(uint16))}
`,false},
  {"checker-folded-array-len-and-real-frozen-root-read",`package main
var a=[2]int{4,5}
var local=[]int{7,8}
func worker(c chan any){c<-uint16(len(a));c<-a}
func main(){c:=make(chan any,2);go worker(c);n:=len(a);got:=(<-c).(uint16);arr:=(<-c).([2]int);println(n,got,arr[0],local[1])}
`,false},
  {"evaluated-worker-slice-len-still-held",`package main
var local=[]int{1,2}
func worker(c chan any){c<-len(local)}
func main(){c:=make(chan any,1);go worker(c);println((<-c).(int))}
`,true},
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
  byObject:=map[*types.Var]IRSymbolID{};for _,sym:=range p.Symbols[1:]{if v,ok:=sym.Object.(*types.Var);ok&&sym.Global{byObject[v]=sym.ID}}
  byBody:=map[*ast.BlockStmt]*IRFunction{};for _,f:=range p.Functions{if f.Body!=nil{if byBody[f.Body]!=nil{t.Fatal("unexpected repeated frame")};byBody[f.Body]=f}}
  census,ok:=typedIRRegionGlobalRoots(p,src,b);if !ok||census==nil{t.Fatal("exact actual lexical/physical root census refused")}
  dead,folded,evaluated:=0,0,0
  var oneDead ast.Node
  var foldedUse *ast.Ident
  var foldedFrame *IRFunction
  var foldedID IRSymbolID
  var worker *IRFunction
  for _,f:=range p.Functions{if obj,ok:=p.Symbols[f.Symbol].Object.(*types.Func);ok&&obj.Name()=="worker"{worker=f}}
  if worker==nil{t.Fatal("actual worker frame missing")}
  for use,obj:=range src.Info.Uses{
   v,ok:=obj.(*types.Var);if !ok{continue};id:=byObject[v];if id==0{continue}
   var f *IRFunction;var lexical ast.Node
   for n:=ast.Node(use);n!=nil;n=parents[n]{
    if block,ok:=n.(*ast.BlockStmt);ok&&byBody[block]!=nil{f=byBody[block];break}
    switch n.(type){case *ast.FuncDecl,*ast.FuncLit:lexical=n;goto ownerFound}
   }
   ownerFound:
   if f==nil{
    if lexical!=nil&&typedIRGlobalUnemittedLexicalOwner(p,b,src,parents,lexical){dead++;oneDead=lexical}
    continue // exact initializer RHS uses are not part of these direct witnesses
   }
   if typedIRFoldedGlobalUse(p,b,src,f,id,use,parents){
    folded++
    if v.Name()=="a"&&f==worker{foldedUse,foldedFrame,foldedID=use,f,id}
    continue
   }
   if !census.uses[f][id]{t.Fatal("actual evaluated reference disappeared",v.Name())}
   if f==worker{evaluated++}
  }
  if row.name=="unemitted-declaration-and-literal-root-use"{
   if dead<4||oneDead==nil||evaluated==0{t.Fatal("missing actual unemitted vs evaluated checked uses")}
   saved:=b.Graph.expanded;b.Graph.expanded--
   unexpectedly:=typedIRGlobalUnemittedLexicalOwner(p,b,src,parents,oneDead)
   b.Graph.expanded=saved
   if unexpectedly{t.Fatal("incomplete checked graph authorized nonemitted use")}
  }
  if row.name=="checker-folded-array-len-and-real-frozen-root-read"{
   if folded<2||evaluated==0||foldedUse==nil||!census.uses[worker][foldedID]{t.Fatal("actual checker-folded references and real worker array load not separated")}
   var constantRow *IRInstr
   for n:=ast.Node(foldedUse);n!=nil;n=parents[n]{
    expr,ok:=n.(ast.Expr);if !ok{break};tv,ok:=src.Info.Types[expr];if !ok||tv.Value==nil{continue}
    span:=p.SpanNode(expr)
    for bi:=range foldedFrame.Blocks{for ii:=range foldedFrame.Blocks[bi].Instrs{i:=&foldedFrame.Blocks[bi].Instrs[ii];if i.Op==IRConst&&i.Span==span{constantRow=i;break}}}
    if constantRow!=nil{break}
   }
   if constantRow==nil{t.Fatal("missing actual folded IRConst")}
   saved:=constantRow.Constant;constantRow.Constant=constant.MakeInt64(99)
   falselyFolded:=typedIRFoldedGlobalUse(p,b,src,foldedFrame,foldedID,foldedUse,parents)
   _,falseCensus:=typedIRRegionGlobalRoots(p,src,b)
   constantRow.Constant=saved
   if falselyFolded||falseCensus{t.Fatal("mismatched physical constant excused actual unmatched lexical reference")}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if row.refuse{
   if folded!=0||evaluated==0{t.Fatal("evaluated slice length falsely folded")}
   if err==nil&&plan!=nil{t.Fatal("worker slice storage incorrectly granted")}
   if e:=emitTypedIR(p,q);e==nil{t.Fatal("worker slice storage emitted")};return
  }
  if err!=nil||plan==nil||plan.region==nil||plan.workerGlobals==nil{t.Fatal("independent ordinary/frozen carrier lost",err)}
  for v,id:=range byObject{
   switch v.Name(){
   case "local":if !plan.region.globalSlot(id){t.Fatal("parent slice global lost ordinary ownership")}
   case "a","frozen":if plan.region.globalSlot(id)||!plan.workerGlobals.frozen.root(worker,id){t.Fatal("actual worker root lost snapshot")}
   }
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 })}
}
