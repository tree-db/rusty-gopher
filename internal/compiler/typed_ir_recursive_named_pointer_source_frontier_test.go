package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Exact ordinary source/IR measurement of the recursive named pointer
// type graph, distinct from the original factorial program. No Rust
// representation or runtime authority is added by this test.
func TestTypedIROrdinaryRecursiveNamedPointerSourceFrontier(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const src=`package main
type Link *Link
func prepend(old *Link)*Link{
 cell:=new(Link)
 *cell=old
 return cell
}
func older(cell *Link)*Link{return *cell}
func main(){
 var empty *Link
 var zero Link
 first:=prepend(empty)
 second:=prepend(first)
 println(zero==nil,older(second)==first,older(first)==empty,second!=first)
}
`
 p:=readableStraightActualSource(t,src)
 q,stock,attempt:=typedIRErrorsJoinPrepareOrdinary(p)
 if attempt==nil{
  if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different ordinary checked source profile")}
  attempt=emitTypedIR(p,q)
 }
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("different actual ordinary recursive type graph",err)}
 pre:=readableStraightActualFunction(t,p,"prepend")
 older:=readableStraightActualFunction(t,p,"older")
 main:=readableStraightActualFunction(t,p,"main")
 sp:=p.SourcePackage(pre.Package)
 if sp==nil||sp.Type==nil||sp.Info==nil{t.Fatal("missing checked original recursive pointer owner")}
 obj,ok:=sp.Type.Scope().Lookup("Link").(*types.TypeName)
 if !ok{t.Fatal("missing actual checked named pointer declaration")}
 nominal,ok:=obj.Type().(*types.Named)
 if !ok||nominal.Obj()!=obj||nominal.Origin()!=nominal{t.Fatal("different checked nominal pointer identity")}
 pointer,ok:=nominal.Underlying().(*types.Pointer)
 if !ok||!types.Identical(pointer.Elem(),nominal)||types.Identical(nominal,pointer)||
    !types.AssignableTo(nominal,pointer)||!types.AssignableTo(pointer,nominal){t.Fatal("different actual recursive pointer assignment domain")}
 var nID,pID IRTypeID
 for _,row:=range p.Types[1:]{
  if row.Go==nil{continue}
  if types.Identical(row.Go,nominal){if nID!=0{t.Fatal("duplicate nominal type ID")};nID=row.ID}
  if types.Identical(row.Go,pointer){if pID!=0{t.Fatal("duplicate unnamed pointer type ID")};pID=row.ID}
 }
 if nID==0||pID==0||nID==pID||p.Types[nID].Kind!=IRTypeNamed||p.Types[nID].Underlying!=pID||
    p.Types[pID].Kind!=IRTypePointer||p.Types[pID].Elem!=nID{t.Fatalf("different exact interned recursive edge nominal=%d pointer=%d",nID,pID)}
 type point struct{block IRBlockID; row int; op IRInstr}
 defs:=func(fn *IRFunction)map[IRValueID]point{
  rows:=map[IRValueID]point{}
  for _,block:=range fn.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{
   if rows[v].block!=0{t.Fatal("duplicate actual SSA producer")}
   rows[v]=point{block.ID,i,op}
  }}}
  return rows
 }
 var assign *ast.AssignStmt;var allocation *ast.CallExpr
 ast.Inspect(pre.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.AssignStmt:if x.Tok==token.ASSIGN{if assign!=nil{t.Fatal("duplicate original pointer assignment")};assign=x}
  case *ast.CallExpr:if id,ok:=x.Fun.(*ast.Ident);ok&&sp.Info.Uses[id]==types.Universe.Lookup("new"){allocation=x}
  }
  return true
 })
 if assign==nil||allocation==nil||len(assign.Lhs)!=1||len(assign.Rhs)!=1||
    !types.Identical(sp.Info.TypeOf(assign.Lhs[0]),nominal)||!types.Identical(sp.Info.TypeOf(assign.Rhs[0]),pointer){t.Fatal("different actual source recursive slot assignment")}
 pd:=defs(pre);var alloc,store point
 for _,block:=range pre.Blocks[1:]{for i,op:=range block.Instrs{
  switch op.Op{
  case IRNew:if alloc.block!=0{t.Fatal("duplicate physical allocation")};alloc=point{block.ID,i,op}
  case IRStore:
   if len(op.Places)==1&&pre.Places[op.Places[0]].Kind==IRPlaceDeref{
    if store.block!=0{t.Fatal("duplicate recursive dereference store")};store=point{block.ID,i,op}
   }
  }
 }}
 if alloc.block==0||store.block!=alloc.block||alloc.row>=store.row||len(alloc.op.Results)!=1||
    pre.Values[alloc.op.Results[0]].Type!=pID||alloc.op.Span!=p.SpanNode(allocation)||
    store.op.Span!=p.SpanNode(assign)||len(store.op.Inputs)!=1{t.Fatal("different actual ordinary new/store geometry")}
 pl:=pre.Places[store.op.Places[0]]
 if pl.Type!=nID||pl.Base==0||pre.Values[pl.Base].Type!=pID||pl.Span!=p.SpanNode(assign.Lhs[0]){t.Fatal("different physical recursive dereference destination")}
 converted:=pd[store.op.Inputs[0]]
 if converted.block!=store.block||converted.row>=store.row||converted.op.Op!=IRConvert||converted.op.Type!=nID||
    len(converted.op.Inputs)!=1||len(converted.op.Results)!=1||converted.op.Results[0]!=store.op.Inputs[0]||
    pre.Values[converted.op.Inputs[0]].Type!=pID||converted.op.Span!=p.SpanNode(assign){t.Fatal("missing actual unnamed-to-named conversion at dereference store")}
 source:=pd[converted.op.Inputs[0]];cell:=pd[pl.Base]
 if source.block!=store.block||source.row>=converted.row||source.op.Op!=IRLoad||len(source.op.Places)!=1||
    pre.Places[source.op.Places[0]].Symbol!=pre.Params[0]||source.op.Span!=p.SpanNode(assign.Rhs[0])||
    cell.block!=store.block||cell.row>=store.row||cell.op.Op!=IRLoad||len(cell.op.Places)!=1{t.Fatal("different sampled actual pointer storage operands")}
 var returned *ast.ReturnStmt
 ast.Inspect(older.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.ReturnStmt);ok{returned=x};return true})
 if returned==nil||len(returned.Results)!=1||!types.Identical(sp.Info.TypeOf(returned.Results[0]),nominal){t.Fatal("different actual recursive return source")}
 od:=defs(older);retCount:=0
 for _,block:=range older.Blocks[1:]{if block.Term.Kind==IRReturn{
  retCount++
  if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("different actual recursive return term")}
  cv:=od[block.Term.Inputs[0]]
  if cv.block!=block.ID||cv.op.Op!=IRConvert||cv.op.Type!=pID||len(cv.op.Inputs)!=1||len(cv.op.Results)!=1||
     cv.op.Results[0]!=block.Term.Inputs[0]||cv.op.Span!=p.SpanNode(returned){t.Fatal("missing actual named-to-unnamed return conversion")}
  sample:=od[cv.op.Inputs[0]]
  if sample.block!=block.ID||sample.row>=cv.row||sample.op.Op!=IRLoad||len(sample.op.Places)!=1||
     sample.op.Span!=p.SpanNode(returned.Results[0])||older.Values[cv.op.Inputs[0]].Type!=nID{t.Fatal("different actual recursive dereference read")}
  place:=older.Places[sample.op.Places[0]]
  if place.Kind!=IRPlaceDeref||place.Type!=nID||place.Base==0||older.Values[place.Base].Type!=pID{t.Fatal("different actual returned recursive place")}
 }}
 if retCount!=1{t.Fatal("different actual recursive return roster")}
 nilTests,equality:=0,0
 for _,block:=range main.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRIsNil&&len(op.Inputs)==1&&main.Values[op.Inputs[0]].Type==nID{nilTests++}
  if op.Op==IRBinary&&(op.Token==token.EQL||op.Token==token.NEQ)&&len(op.Inputs)==2&&
     main.Values[op.Inputs[0]].Type==pID&&main.Values[op.Inputs[1]].Type==pID{equality++}
 }}
 if nilTests!=1||equality!=3{t.Fatal("different actual named nil and unnamed pointer equality observations",nilTests,equality)}
 t.Logf("actual verified recursive named pointer: nominal=%d→unnamed pointer=%d→nominal; exact allocation/store conversion, return conversion, named nil and three pointer identity comparisons",nID,pID)
 if attempt!=nil{
  t.Logf("actual ordinary source/emitter refused: %v",attempt)
  if !strings.Contains(attempt.Error(),"recursive typed-ir Rust type expansion"){t.Log("distinct first gate; no recursive representation admission inferred")}
 }else{t.Log("actual ordinary source emitted; no native or Rust command executed")}
}
