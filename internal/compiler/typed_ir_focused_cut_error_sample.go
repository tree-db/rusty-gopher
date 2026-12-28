package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "slices"
)

// The ordinary lowering of a checked short declaration samples all call
// results, declares the new slot, then stores the result. For an exact
// caller-cut error guard we must know that the slot still holds that very
// result. Merely counting stores whose input equals the result is not a
// destination census. This restricted profile requires one physical
// declaration, one store, no address/capture, and a sampled guard load in
// the actual same-block corridor.
func typedIRPrivateCheckedCutErrorSample(p *IRProgram,f *IRFunction,slot IRSymbolID,obj types.Object,assign *ast.AssignStmt,
 block IRBlockID,invoke int,result IRValueID,loaded int)bool{
 if p==nil||f==nil||obj==nil||assign==nil||assign.Tok!=token.DEFINE||p.Function(f.Symbol)!=f||
  slot==0||int(slot)>=len(p.Symbols)||block==0||int(block)>=len(f.Blocks)||
  result==0||int(result)>=len(f.Values)||invoke<0||loaded<=invoke||loaded>=len(f.Blocks[block].Instrs)||
  !slices.Contains(f.Locals,slot)||slices.Contains(f.Params,slot)||slices.Contains(f.Results,slot)||slices.Contains(f.Captures,slot)||slices.Contains(f.CapturedCells,slot)||f.Receiver==slot{return false}
 typ:=p.Symbols[slot].Type
 varObject,ok:=obj.(*types.Var)
 if !ok||p.Symbols[slot].ID!=slot||p.Symbols[slot].Object!=varObject||p.Symbols[slot].External||p.Symbols[slot].Global||
  typ==0||int(typ)>=len(p.Types)||!types.Identical(p.Types[typ].Go,types.Universe.Lookup("error").Type())||
  !types.Identical(varObject.Type(),p.Types[typ].Go)||f.Values[result].Type!=typ||f.Values[result].ID!=result{return false}
 owned:=0
 for _,id:=range f.Locals{
  if id==0||int(id)>=len(p.Symbols){return false}
  if p.Symbols[id].Object==obj{if id!=slot{return false};owned++}
 }
 if owned!=1{return false}
 info:=p.SourcePackage(f.Package)
 if info==nil||info.Info==nil||len(assign.Rhs)!=1{return false}
 sourceCall,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
 if !ok{return false}
 pos:=-1
 for j,left:=range assign.Lhs{if id,ok:=ast.Unparen(left).(*ast.Ident);ok&&info.Info.Defs[id]==obj{
  if pos>=0{return false};pos=j
 }}
 if pos<0{return false}
 ins:=f.Blocks[block].Instrs
 call:=ins[invoke]
 if call.Op!=IRCall||call.Span!=p.SpanNode(sourceCall)||pos>=len(call.Results)||call.Results[pos]!=result{return false}
 whole:=func(id IRPlaceID)bool{
  if id==0||int(id)>=len(f.Places){return false}
  q:=f.Places[id]
  return q.ID==id&&q.Kind==IRPlaceSymbol&&q.Symbol==slot&&q.Type==typ&&q.Parent==0&&q.Base==0&&q.Index==0&&len(q.Field)==0
 }
 for j,q:=range f.Places{
  if j==0{continue}
  if q.Symbol==slot&&!whole(IRPlaceID(j))||q.Parent!=0&&whole(q.Parent){return false}
 }
 sampled:=ins[loaded]
 if sampled.Op!=IRLoad||len(sampled.Places)!=1||!whole(sampled.Places[0])||len(sampled.Inputs)!=0||len(sampled.Results)!=1||
  sampled.Symbol!=0||sampled.Callee!=0||sampled.Type!=typ{return false}
 declared,stored:=-1,-1
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  direct:=op.Symbol==slot
  count:=0
  for _,id:=range op.Places{if whole(id){count++}}
  if !direct&&count==0{continue}
  switch op.Op{
  case IRDeclare:
   if !direct||count!=0||len(op.Places)!=0||len(op.Results)!=0||len(op.Inputs)!=0||op.Callee!=0||
    op.Type!=typ||op.Span!=p.SpanNode(assign)||b.ID!=block||j<=invoke||j>=loaded||declared>=0||stored>=0{return false}
   declared=j
  case IRStore:
   if direct||count!=1||len(op.Places)!=1||len(op.Inputs)!=1||op.Inputs[0]!=result||len(op.Results)!=0||op.Callee!=0||
    op.Span!=p.SpanNode(assign)||b.ID!=block||declared<0||j<=declared||j>=loaded||stored>=0{return false}
   stored=j
  case IRLoad:
   if direct||count!=1||len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||op.Callee!=0||op.Type!=typ{return false}
  default:
   // No projected/addressed storage, alias formation, zero/redeclare,
   // closure capture or unknown operation can take this local slot.
   return false
  }
 }}
 return declared>invoke&&stored>declared&&stored<loaded
}
