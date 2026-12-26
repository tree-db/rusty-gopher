package compiler

import (
 "go/types"
 "runtime"
 "testing"
)

func TestTypedIRGlobalRegressionLoadReachability(t *testing.T){
 rows:=[]struct{name,source string}{
  {"store-after-load",`package main
func main(){value:=7;println(value)}
`},
  {"declaration-after-zero-load",`package main
func main(){var value int;println(value)}
`},
  {"store-on-only-one-path",`package main
func choose()bool{return true}
func main(){value:=7;if choose(){println(1)}else{println(2)};println(value)}
`},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable root",err)}
  q,err:=inv.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic callable root",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  f:=p.Function(p.Entry);w:=&typedIRGlobalRegionRegression{p:p}
  var id IRSymbolID
  for _,slot:=range f.Locals{if obj,ok:=p.Symbols[slot].Object.(*types.Var);ok&&obj.Name()=="value"{
   if id!=0{t.Fatal("duplicate actual local fixture")};id=slot
  }}
  if id==0{t.Fatal("missing actual local fixture")}
  type site struct{b IRBlockID;at int}
  decl,store,load:=site{},site{},site{}
  var loadPlace IRPlaceID
  declarations,stores,loads:=0,0,0
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol==id&&i.Op==IRDeclare{declarations++;decl=site{block.ID,j}}
   for _,pl:=range i.Places{
    if f.Places[pl].Symbol!=id{continue}
    switch i.Op{
    case IRStore:stores++;store=site{block.ID,j}
    case IRLoad:loads++;load=site{block.ID,j};loadPlace=pl
    }
   }
  }}
  if declarations!=1||loads!=1||stores>1{t.Fatal("fixture actual slot census mismatch")}
  if values,ok:=w.localSlotStores(f,loadPlace,load.b,load.at);!ok||len(values)!=stores{t.Fatal("actual unmodified declaration/store does not reach load")}
  // Deliberately malformed physical fixture observations below are
  // restored before verification. No generated or native code is run.
  switch row.name{
  case "store-after-load","declaration-after-zero-load":
   at:=store
   if row.name=="store-after-load"&&stores!=1{t.Fatal("missing actual initializer store")}
   if row.name=="declaration-after-zero-load"{at=decl}
   if at.b!=load.b||at.at>=load.at{t.Fatal("expected actual earlier instruction in the same block")}
   block:=&f.Blocks[at.b]
   block.Instrs[at.at],block.Instrs[load.at]=block.Instrs[load.at],block.Instrs[at.at]
   _,accepted:=w.localSlotStores(f,loadPlace,at.b,at.at)
   block.Instrs[at.at],block.Instrs[load.at]=block.Instrs[load.at],block.Instrs[at.at]
   if accepted{t.Fatal("load preceded its required declaration or initializer")}
  case "store-on-only-one-path":
   if stores!=1||store.b==load.b||f.Blocks[store.b].Term.Kind!=IRBranch||len(f.Blocks[store.b].Term.Targets)!=2{t.Fatal("missing actual two-way CFG between initializer and load")}
   originalStore:=append([]IRInstr(nil),f.Blocks[store.b].Instrs...)
   effect:=f.Blocks[store.b].Instrs[store.at]
   // Visit the two distinct path states in both stack orders. In
   // particular the initialized path may reach the join first, which
   // must not hide a later uninitialized arrival at the same block.
   for _,branch:=range f.Blocks[store.b].Term.Targets{
    if branch==load.b||branch==store.b||branch==0||int(branch)>=len(f.Blocks){t.Fatal("missing exclusive branch block")}
    originalBranch:=append([]IRInstr(nil),f.Blocks[branch].Instrs...)
    f.Blocks[store.b].Instrs=append(append([]IRInstr(nil),originalStore[:store.at]...),originalStore[store.at+1:]...)
    f.Blocks[branch].Instrs=append(append([]IRInstr(nil),originalBranch...),effect)
    _,accepted:=w.localSlotStores(f,loadPlace,load.b,load.at)
    f.Blocks[store.b].Instrs=originalStore;f.Blocks[branch].Instrs=originalBranch
    if accepted{t.Fatal("initializer on only one branch incorrectly credited")}
   }
  }
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 })}
}
