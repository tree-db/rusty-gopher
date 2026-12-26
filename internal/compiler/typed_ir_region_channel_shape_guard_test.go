package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "runtime"
 "testing"
)

func TestTypedIRRegionChannelIdentityShapeGuard(t *testing.T){
 t.Run("actual-compound-channel-only-box-cannot-acquire-ordinary-grant",func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,`package main
type Bag struct{C chan []int}
func worker(c chan any){c<-uint16(8)}
func main(){wire:=make(chan any,1);go worker(wire);b:=Bag{make(chan []int,2)};var a any=b;v,ok:=a.(Bag);println(ok,v.C==b.C,(<-wire).(uint16))}
`)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inv,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inv.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inv.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic method invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  src:=p.SourcePackage(1)
  bag:=src.Type.Scope().Lookup("Bag").Type()
  r:=prepareTypedIRParentRegion(p,q,true)
  found,mixedFormation:=0,0
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRComposite&&len(i.Results)==1{
    t0,e:=irInterfaceValueType(p,f,i.Results[0]);if e==nil&&types.Identical(t0,bag){
     for _,input:=range i.Inputs{ty,e:=irInterfaceValueType(p,f,input);if e!=nil{t.Fatal(e)};if _,direct:=types.Unalias(ty).Underlying().(*types.Chan);direct{
      mixedFormation++;if typedIRRegionOrdinaryEffect(p,f,i)||r.owns(f)||r.at(f,block.ID,j,i){t.Fatal("direct/compound channel formation acquired ordinary grant")}
     }}
    }
   }
   if i.Op!=IRBox||len(i.Inputs)!=1{continue}
   t0,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil{t.Fatal(e)}
   if !types.Identical(t0,bag){continue}
   found++
   if hit,valid:=typedIRRegionChannelShape(t0);!hit||valid{t.Fatal("compound-only channel shape was not identified")}
   if _,direct:=types.Unalias(t0).Underlying().(*types.Chan);direct{t.Fatal("fixture must have no direct channel operand")}
   if !typedIRRegionOrdinaryEffect(p,f,i)||r.owns(f)||r.at(f,block.ID,j,i){t.Fatal("compound-only box eligibility bypassed the actual tainted component proof")}
  }}}
  if found!=1||mixedFormation==0{t.Fatal("missing actual compound-only channel box or direct/compound formation")}
  if plan,err:=prepareTypedIRSharedPointers(p,q);err==nil||plan!=nil{t.Fatal("unsupported compound payload escaped independent shared validation")}
 })
 t.Run("bounded-shared-type-graph-and-recursive-ancestry",func(t *testing.T){
  var deep types.Type=types.Typ[types.Int]
  for j:=0;j<64;j++{
   sub:=types.NewSlice(deep)
   deep=types.NewStruct([]*types.Var{types.NewField(token.NoPos,nil,"First",sub,false),types.NewField(token.NoPos,nil,"Second",sub,false)},nil)
  }
  if hit,valid:=typedIRRegionChannelShape(deep);hit||!valid{t.Fatal("ordinary shared type subgraphs acquired channel shape")}
  fset:=token.NewFileSet();file,err:=parser.ParseFile(fset,"types.go",`package p
type Plain struct { Next *Plain }
type Cycle struct { Next *Cycle; Header chan []int }
type Local chan []int
`,0)
  if err!=nil{t.Fatal(err)}
  pkg,err:=new(types.Config).Check("example.invalid/p",fset,[]*ast.File{file},nil);if err!=nil{t.Fatal(err)}
  plain:=pkg.Scope().Lookup("Plain").Type()
  cycle:=pkg.Scope().Lookup("Cycle").Type()
  local:=pkg.Scope().Lookup("Local").Type()
  if hit,valid:=typedIRRegionChannelShape(plain);hit||!valid{t.Fatal("unrelated recursive shape became channel-bearing")}
  if hit,valid:=typedIRRegionChannelShape(cycle);!hit||valid{t.Fatal("reachable compound channel lost in recursive graph")}
  if hit,valid:=typedIRRegionChannelShape(local);!hit||!valid{t.Fatal("direct channel identity incorrectly inspected payload")}
  directTuple:=types.NewTuple(types.NewVar(token.NoPos,nil,"",local),types.NewVar(token.NoPos,nil,"",types.Typ[types.Int]))
  if hit,valid:=typedIRRegionChannelShape(directTuple);!hit||!valid{t.Fatal("direct channel tuple identity incorrectly rejected")}
  mixedTuple:=types.NewTuple(types.NewVar(token.NoPos,nil,"",local),types.NewVar(token.NoPos,nil,"",cycle))
  if hit,valid:=typedIRRegionChannelShape(mixedTuple);!hit||valid{t.Fatal("compound tuple sibling escaped compound guard")}
  // Both tuple members reach the exact same checked named channel type
  // object, once directly and once through a compound field. The
  // traversal must not collapse these two ancestry classes, regardless
  // of whether the direct or compound path happens to be visited first.
  compound:=types.NewStruct([]*types.Var{types.NewField(token.NoPos,nil,"Header",local,false)},nil)
  for _,pair:=range [][2]types.Type{{compound,local},{local,compound}}{
   both:=types.NewTuple(types.NewVar(token.NoPos,nil,"",pair[0]),types.NewVar(token.NoPos,nil,"",pair[1]))
   if hit,valid:=typedIRRegionChannelShape(both);!hit||valid{t.Fatal("same exact channel type lost compound ancestry")}
  }
 })
}
