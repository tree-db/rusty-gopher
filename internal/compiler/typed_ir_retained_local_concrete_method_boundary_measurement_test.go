package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
 "strings"
 "testing"
)

// Isolated source-only measurement of a distinct retained concrete
// method-value program. This test is not a protected refusal regression:
// it records the actual checked callable slot and today's direct-edge
// boundary before any new local callable ownership proof is proposed.
func TestTypedIRRetainedLocalConcreteMethodBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Counter struct{ Values map[int]int }
func(c Counter) Add(k int)int{c.Values[1]+=k;return c.Values[1]}
func worker(out chan any){out<-uint16(5)}
func main(){
 counter:=Counter{Values:map[int]int{1:3}}
 apply:=counter.Add
 out:=make(chan any,1);go worker(out)
 first:=apply(2)
 second:=apply(4)
 println(first,second,counter.Values[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual checked entry missing")}
 var slot IRSymbolID
 for _,id:=range entry.Locals{sy:=p.Symbols[id];if sy.Object!=nil&&sy.Object.Name()=="apply"{
  if slot!=0{t.Fatal("duplicate actual local callable slot")};slot=id
 }}
 if slot==0{t.Fatal("actual local method-value slot missing")}
 checkedType:=typedIRMethodSiteType(p,p.Symbols[slot].Type)
 if checkedType==nil{t.Fatal("actual checked local callable type missing")}
 signature,ok:=checkedType.Underlying().(*types.Signature)
 if !ok||signature.Params().Len()!=1||signature.Results().Len()!=1||
    !types.Identical(signature.Params().At(0).Type(),types.Typ[types.Int])||
    !types.Identical(signature.Results().At(0).Type(),types.Typ[types.Int]){
  t.Fatal("actual retained callable signature differs")
 }
 var formation IRInstr
 formations:=0
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRMethodRef{formations++;formation=i}}}
 if formations!=1||len(formation.Results)!=1||len(formation.Inputs)!=1{
  t.Fatal("actual one checked bound method constructor missing")
 }
 target,sig,err:=typedIRWorkerLocalMethod(b,entry,formation)
 if err!=nil||target==nil||target.Decl==nil||target.Decl.Name==nil||target.Decl.Name.Name!="Add"||
    target.Receiver==0||sig==nil||!types.Identical(sig,signature){
  t.Fatal("actual original method selection/formation receipt not established",err)
 }
 recv:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
 if recv==nil{t.Fatal("actual concrete value receiver missing")}
 named,ok:=types.Unalias(recv).(*types.Named)
 if !ok||named.Obj().Name()!="Counter"{t.Fatal("actual checked ordinary receiver differs")}
 roots:=map[IRPlaceID]bool{}
 for _,pl:=range entry.Places[1:]{if pl.Symbol==slot{
  if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Type!=p.Symbols[slot].Type{
   t.Fatal("actual retained callable slot is not whole local storage")
  }
  roots[pl.ID]=true
 }}
 if len(roots)==0{t.Fatal("actual physical callable places missing")}
 stores:=0
 loads:=map[IRValueID]IRInstr{}
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
  if len(i.Places)!=1||!roots[i.Places[0]]{continue}
  switch i.Op{
  case IRStore:
   if len(i.Inputs)!=1||i.Inputs[0]!=formation.Results[0]{t.Fatal("actual callable initialization does not store the selected method value")}
   stores++
  case IRLoad:
   if len(i.Results)!=1||len(i.Inputs)!=0||loads[i.Results[0]].Op!=IRInvalid{t.Fatal("actual distinct whole-slot callee loads differ")}
   loads[i.Results[0]]=i
  default:t.Fatal("actual callable slot has an unexpected physical effect")
  }
 }}
 if stores!=1||len(loads)!=2{t.Fatal("actual one method storage/two loads roster differs",stores,len(loads))}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 index:=newTypedIRStaticCallableIndex(b,entry,files)
 if index==nil{t.Fatal("actual immutable ordinary source/SSA index missing")}
 calls:=0;used:=map[IRValueID]bool{}
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRCall||i.Callee==0{continue}
  load,ok:=loads[i.Callee]
  if !ok||used[i.Callee]{t.Fatal("actual two direct uses of local callable slot differ")}
  used[i.Callee]=true;calls++
  producer:=index.base.producers[i.Callee];use:=index.base.uses[i.Callee]
  if producer.count!=1||producer.instruction.Op!=IRLoad||!reflect.DeepEqual(producer.instruction,load)||
     use.calls!=1||use.forbidden||!reflect.DeepEqual(use.consumer,i)||
     load.Symbol!=0||load.Instance!=0{
   t.Fatal("actual call operand is not uniquely produced by a local IRLoad")
  }
  expr,src,_,ok:=typedIRWorkerLocalSource(b,entry,i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||src==nil{t.Fatal("actual source local callable invocation missing")}
  ident,ok:=ast.Unparen(expr.(*ast.CallExpr).Fun).(*ast.Ident)
  if !ok||src.Info.Uses[ident]!=p.Symbols[slot].Object{t.Fatal("actual call does not use checked local apply object")}
  edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,i,index)
  if edge!=nil||e==nil||!strings.Contains(e.Error(),"unproved actual static callable result edge"){
   t.Fatal("actual protected immediate-edge boundary differs",e)
  }
 }}
 if calls!=2||len(used)!=2{t.Fatal("actual local callable calls missing")}
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if ok||edges!=nil||targets!=nil{t.Fatal("actual immediate-only method region unexpectedly accepts retained slot")}
 if proof:=prepareTypedIRParentRegion(p,q,true);proof!=nil{t.Fatal("actual retained callable unexpectedly gained ordinary mixed region")}
 if plan,e:=prepareTypedIRSharedPointers(p,q);e==nil||plan!=nil{t.Fatal("actual retained callable unexpectedly gained mixed shared plan")}
 if e:=emitTypedIR(p,q);e==nil{t.Fatal("actual current retained local method program unexpectedly emitted")}
}
