package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

type typedIRDiagnosticBacking uint8
const(
 typedIRDiagnosticBackingUnknown typedIRDiagnosticBacking=iota
 typedIRDiagnosticBackingByte
 typedIRDiagnosticBackingZeroBase
 typedIRDiagnosticBackingEscapingInteger
 typedIRDiagnosticBackingEscapingSlice
)

// These first two cases are unconditional before readonly or stack
// allocation decisions in pinned Go's walk.dataWord. SoleComponent is
// exactly a one-element array or one-field struct, recursively.
func typedIRDiagnosticByteExpression(p *IRProgram,t types.Type,value string,active map[types.Type]bool)(string,bool){
 if p==nil||p.GoSizes==nil||t==nil||active[t]||p.GoSizes.Sizeof(t)!=1{return "",false}
 active[t]=true;defer delete(active,t)
 switch x:=types.Unalias(t).Underlying().(type){
 case *types.Basic:
  switch x.Kind(){case types.Bool,types.Int8,types.Uint8:return "("+value+") as u8",true}
 case *types.Array:if x.Len()==1{return typedIRDiagnosticByteExpression(p,x.Elem(),"("+value+").0[0]",active)}
 case *types.Struct:
  if x.NumFields()==1&&x.Field(0).Name()!="_"{return typedIRDiagnosticByteExpression(p,x.Field(0).Type(),"("+value+")."+irInterfaceField(0,x.Field(0)),active)}
 }
 return "",false
}

type typedIRDiagnosticBoxSite struct{f *IRFunction; block IRBlockID; at int; i IRInstr}
func typedIRDiagnosticActualBoxes(p *IRProgram,q *typedIRInterfacePlanner,t types.Type)([]typedIRDiagnosticBoxSite,bool){
 if !typedIRInterfaceHeaderPrintScope(p,q)||t==nil{return nil,false}
 var rows []typedIRDiagnosticBoxSite
 // Only a closed physical direct-call graph establishes the complete
 // concrete producer inventory for this optional storage refinement.
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||len(f.Captures)+len(f.CapturedCells)!=0||f.Closure!=0{return nil,false}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Callee!=0{return nil,false}
   switch i.Op{
   case IRCallInterface,IRFuncRef,IRMethodRef,IRMakeClosure,IRGoClosure,IRGoMethod,IRManualInvoke,IRManualInit,IRNativeReceiverGuard,IRManualLocalResourceInvoke,IRRangeFuncCall:return nil,false
   }
   if i.Op!=IRBox{continue}
   if len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Symbol!=0||i.Type==0||int(i.Type)>=len(p.Types){return nil,false}
   src,e:=irInterfaceValueType(p,f,i.Inputs[0]);dst,e2:=irInterfaceValueType(p,f,i.Results[0])
   if e!=nil||e2!=nil||src==nil||dst==nil||!types.Identical(dst,p.Types[i.Type].Go)||!types.AssignableTo(src,dst){return nil,false}
   if !types.Identical(types.Default(src),t){continue}
   if _,ok:=typedIRRuntimeInterface(dst);!ok{return nil,false}
   rows=append(rows,typedIRDiagnosticBoxSite{f,block.ID,j,i})
  }}
 }
 return rows,len(rows)>0
}
func typedIRDiagnosticLocalSlot(p *IRProgram,f *IRFunction,at IRPlaceID)(IRSymbolID,bool){
 if at==0||int(at)>=len(f.Places){return 0,false};pl:=f.Places[at]
 if pl.ID!=at||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return 0,false}
 row:=p.Symbols[pl.Symbol]
 if row.ID!=pl.Symbol||row.Kind!=IRSymbolVar||row.Global||row.External||row.Type!=pl.Type{return 0,false}
 count:=0
 for _,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results}{for _,id:=range ids{if id==pl.Symbol{count++}}}
 if count!=1{return 0,false}
 for _,ids:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range ids{if id==pl.Symbol{return 0,false}}}
 // The sampled local root has no independently reachable pointer
 // mutation. A slice-element address is not an address of its header.
 for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{if i.Op==IRAddress{for _,id:=range i.Places{
  if id==0||int(id)>=len(f.Places){return 0,false}
  if f.Places[id].Symbol==pl.Symbol{return 0,false}
 }}}}
 return pl.Symbol,true
}
func typedIRDiagnosticPriorValue(f *IRFunction,b IRBlockID,at int,v IRValueID)(IRInstr,int,bool){
 if f==nil||b==0||int(b)>=len(f.Blocks)||f.Blocks[b].ID!=b||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||at<0||at>len(f.Blocks[b].Instrs){return IRInstr{},0,false}
 found:=-1
 for j:=0;j<at;j++{for _,id:=range f.Blocks[b].Instrs[j].Results{if id==v{if found>=0{return IRInstr{},0,false};found=j}}}
 if found<0{return IRInstr{},0,false};return f.Blocks[b].Instrs[found],found,true
}
func typedIRDiagnosticPriorLocalStore(p *IRProgram,f *IRFunction,b IRBlockID,at int,place IRPlaceID)(IRValueID,int,bool){
 slot,ok:=typedIRDiagnosticLocalSlot(p,f,place);if !ok||b==0||int(b)>=len(f.Blocks)||at<0||at>len(f.Blocks[b].Instrs){return 0,0,false}
 for j:=at-1;j>=0;j--{i:=f.Blocks[b].Instrs[j]
  if i.Op==IRDeclare&&i.Symbol==slot{return 0,0,false}
  if i.Op!=IRStore{continue}
  for _,id:=range i.Places{
   if id==0||int(id)>=len(f.Places){return 0,0,false}
   if f.Places[id].Symbol!=slot{continue}
   if len(i.Inputs)!=1||len(i.Places)!=1{return 0,0,false}
   if actual,yes:=typedIRDiagnosticLocalSlot(p,f,id);!yes||actual!=slot{return 0,0,false}
   return i.Inputs[0],j,true
  }
 }
 return 0,0,false
}
// A runtime receive cannot be folded to an readonly compile-time global.
// Whole direct local copies must precede this exact box in the same block;
// no inference from source names, parameter values, or earlier invocations.
func typedIRDiagnosticReceiveSource(p *IRProgram,f *IRFunction,i IRInstr,t types.Type)bool{
 src:=p.SourcePackage(f.Package);if src==nil||src.Info==nil||f.Body==nil||f.InitOwner{return false}
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil{return true}
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  unary,ok:=n.(*ast.UnaryExpr);if !ok||unary.Op!=token.ARROW||p.SpanNode(unary)!=i.Span{return true}
  actual:=src.Info.TypeOf(unary)
  if tuple,ok:=actual.(*types.Tuple);ok&&tuple.Len()==2{actual=tuple.At(0).Type()}
  if actual!=nil&&types.Identical(actual,t){count++}
  return true
 })
 return count==1
}
func typedIRDiagnosticRuntimeReceive(p *IRProgram,f *IRFunction,b IRBlockID,at int,v IRValueID,t types.Type)bool{
 for{
  actual,e:=irInterfaceValueType(p,f,v);if e!=nil||!types.Identical(actual,t){return false}
  i,j,ok:=typedIRDiagnosticPriorValue(f,b,at,v);if !ok{return false}
  if i.Op==IRChanRecv{
   if len(i.Inputs)!=1||len(i.Places)!=0||(len(i.Results)!=1&&len(i.Results)!=2)||i.Results[0]!=v{return false}
   chanType,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil||chanType==nil{return false}
   ch,ok:=types.Unalias(chanType).Underlying().(*types.Chan)
   return ok&&ch.Dir()!=types.SendOnly&&types.Identical(ch.Elem(),t)&&typedIRDiagnosticReceiveSource(p,f,i,t)
  }
  if i.Op!=IRLoad||len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1{return false}
  v,at,ok=typedIRDiagnosticPriorLocalStore(p,f,b,j,i.Places[0]);if !ok{return false}
 }
}
func typedIRDiagnosticEscapeSource(p *IRProgram,site typedIRDiagnosticBoxSite,consumer IRInstr,t types.Type,obj types.Object)bool{
 f:=site.f;src:=p.SourcePackage(f.Package)
 if src==nil||src.Info==nil||f.Body==nil||f.InitOwner{return false}
 count:=0
 actualOperand:=func(e ast.Expr)bool{
  if e==nil{return false}
  value:=src.Info.TypeOf(e)
  // Explicit checked interface conversion or implicit send/store.
  if _,ok:=typedIRRuntimeInterface(value);ok{
   call,ok:=ast.Unparen(e).(*ast.CallExpr)
   if !ok||len(call.Args)!=1||!src.Info.Types[call.Fun].IsType(){return false}
   value=src.Info.TypeOf(call.Args[0])
  }
  return value!=nil&&types.Identical(value,t)
 }
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil{return true}
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  if p.SpanNode(n)!=consumer.Span{return true}
  switch stmt:=n.(type){
  case *ast.SendStmt:
   if consumer.Op!=IRChanSend||obj!=nil||!actualOperand(stmt.Value){return true}
   if site.i.Span!=p.SpanNode(stmt.Value)&&site.i.Span!=p.SpanNode(ast.Unparen(stmt.Value)){return true}
   count++
  case *ast.AssignStmt:
   if consumer.Op!=IRStore||obj==nil||stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1||!actualOperand(stmt.Rhs[0]){return true}
   left,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident)
   if !ok||src.Info.Uses[left]!=obj{return true}
   if site.i.Span!=consumer.Span&&site.i.Span!=p.SpanNode(stmt.Rhs[0])&&site.i.Span!=p.SpanNode(ast.Unparen(stmt.Rhs[0])){return true}
   count++
  }
  return true
 })
 return count==1
}
func typedIRDiagnosticEscapingBox(p *IRProgram,site typedIRDiagnosticBoxSite,t types.Type)bool{
 f,i,b,at:=site.f,site.i,site.block,site.at
 if !typedIRDiagnosticRuntimeReceive(p,f,b,at,i.Inputs[0],t){return false}
 dst:=i.Results[0]
 // Exact direct send or whole package-owned global interface store.
 // No call, select, captured storage, or indirect address implies
 // escape. The use census includes terminators and evaluated places.
 found:=0
 for _,pl:=range f.Places[1:]{if pl.Base==dst||pl.Index==dst{return false}}
 for _,block:=range f.Blocks[1:]{
  for _,v:=range block.Term.Inputs{if v==dst{return false}}
  for j,k:=range block.Instrs{for n,v:=range k.Inputs{if v!=dst{continue}
   if block.ID!=b||j<=at{return false}
   out,e:=irInterfaceValueType(p,f,dst);if e!=nil||out==nil{return false}
   switch k.Op{
   case IRChanSend:
    if n!=1||len(k.Inputs)!=2||len(k.Places)!=0||len(k.Results)!=0{return false}
    actual,e:=irInterfaceValueType(p,f,k.Inputs[0]);if e!=nil||actual==nil{return false}
    ch,ok:=types.Unalias(actual).Underlying().(*types.Chan)
    if !ok||ch.Dir()==types.RecvOnly||!types.Identical(ch.Elem(),out)||!typedIRDiagnosticEscapeSource(p,site,k,t,nil){return false}
   case IRStore:
    if n!=0||len(k.Inputs)!=1||len(k.Places)!=1||len(k.Results)!=0{return false}
    id:=k.Places[0];if id==0||int(id)>=len(f.Places){return false}
    pl:=f.Places[id]
    if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
    s:=p.Symbols[pl.Symbol];if s.ID!=pl.Symbol||s.Kind!=IRSymbolVar||!s.Global||s.External||s.Type!=pl.Type||s.Type==0||int(s.Type)>=len(p.Types){return false}
    obj,ok:=s.Object.(*types.Var);owner:=p.SourcePackage(s.Package)
    if !ok||owner==nil||owner.Type==nil||obj.Pkg()!=owner.Type||owner.Type.Scope().Lookup(obj.Name())!=obj||!types.Identical(obj.Type(),out)||!types.Identical(p.Types[s.Type].Go,out)||!typedIRDiagnosticEscapeSource(p,site,k,t,obj){return false}
   default:return false
   }
   found++
  }}
 }
 return found==1
}
func typedIRDiagnosticBackingClass(p *IRProgram,q *typedIRInterfacePlanner,t types.Type)typedIRDiagnosticBacking{
 if p==nil||p.GoSizes==nil||t==nil{return typedIRDiagnosticBackingUnknown}
 if p.GoSizes.Sizeof(t)==0{return typedIRDiagnosticBackingZeroBase}
 if _,ok:=typedIRDiagnosticByteExpression(p,t,"value",map[types.Type]bool{});ok{return typedIRDiagnosticBackingByte}
 class:=typedIRDiagnosticBackingUnknown
 switch x:=types.Unalias(t).Underlying().(type){
 case *types.Basic:
  switch x.Kind(){case types.Int16,types.Uint16,types.Int32,types.Uint32,types.Int,types.Uint,types.Int64,types.Uint64:class=typedIRDiagnosticBackingEscapingInteger}
 case *types.Slice:class=typedIRDiagnosticBackingEscapingSlice
 }
 if class==typedIRDiagnosticBackingUnknown{return class}
 rows,ok:=typedIRDiagnosticActualBoxes(p,q,t);if !ok{return typedIRDiagnosticBackingUnknown}
 for _,row:=range rows{if !typedIRDiagnosticEscapingBox(p,row,t){return typedIRDiagnosticBackingUnknown}}
 return class
}
func typedIRDiagnosticSingleBoxFrame(p *IRProgram,f *IRFunction,active map[*IRFunction]bool)bool{
 if f==nil||active[f]||p.Function(f.Symbol)!=f{return false}
 active[f]=true;defer delete(active,f)
 var caller *IRFunction;var b IRBlockID;found:=0
 for _,other:=range p.Functions{for _,block:=range other.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Symbol!=f.Symbol{continue}
  if (i.Op!=IRCall&&i.Op!=IRGo)||i.Callee!=0||i.Receiver!=IRReceiverNone{return false}
  found++;caller=other;b=block.ID
 }}}
 if typedIRDiagnosticOneShotFrame(p,f){return found==0}
 return found==1&&typedIRDiagnosticOneShotBlock(caller,b)&&typedIRDiagnosticSingleBoxFrame(p,caller,active)
}
func typedIRDiagnosticSingleBox(p *IRProgram,q *typedIRInterfacePlanner,t types.Type)bool{
 rows,ok:=typedIRDiagnosticActualBoxes(p,q,t)
 return ok&&len(rows)==1&&typedIRDiagnosticOneShotBlock(rows[0].f,rows[0].block)&&typedIRDiagnosticSingleBoxFrame(p,rows[0].f,map[*IRFunction]bool{})
}
func typedIRDiagnosticSampledHeader(p *IRProgram,f *IRFunction,b IRBlockID,at int,v IRValueID)IRValueID{
 for{
  i,j,ok:=typedIRDiagnosticPriorValue(f,b,at,v);if !ok{return 0}
  switch i.Op{
  case IRBox,IRConvert:
   if len(i.Inputs)!=1||len(i.Results)!=1{return 0}
   src,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil{return 0}
   if _,ok:=typedIRRuntimeInterface(src);!ok{return v}
   v,at=i.Inputs[0],j
  case IRLoad:
   if len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0{return 0}
   next,where,ok:=typedIRDiagnosticPriorLocalStore(p,f,b,j,i.Places[0]);if !ok{return 0}
   v,at=next,where
  default:return v // same evaluated SSA header, never two allocations
  }
 }
}
func typedIRDiagnosticZeroPointerLeaf(p *IRProgram,t types.Type,active map[types.Type]bool)bool{
 if t==nil||active[t]||p.GoSizes.Sizeof(t)!=8{return false}
 active[t]=true;defer delete(active,t)
 switch x:=types.Unalias(t).Underlying().(type){
 case *types.Pointer:return p.GoSizes.Sizeof(x.Elem())==0
 case *types.Array: return x.Len()==1&&typedIRDiagnosticZeroPointerLeaf(p,x.Elem(),active)
 case *types.Struct:
  for j:=0;j<x.NumFields();j++{if typedIRDiagnosticZeroPointerLeaf(p,x.Field(j).Type(),active){return true}}
 }
 return false
}
