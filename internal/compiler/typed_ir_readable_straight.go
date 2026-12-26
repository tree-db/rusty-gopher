package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Shared checked source/slot/value admission for the small structured
// readable forms. This is not an alternate lowering or operation set.
func typedIRReadableScalarBody(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan,branchOnly IRValueID)(map[IRSymbolID]bool,bool){
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||plan==nil||plan.program!=p||fn==nil||fn.Symbol==0||
  int(fn.Symbol)>=len(p.Symbols)||p.Function(fn.Symbol)!=fn||
  fn.Instance==0||fn.Closure!=0||fn.InitOwner||fn.Receiver!=0||fn.ManualAdapter!=0||fn.localResource!=nil||
  fn.RangeDeferOwner!=0||len(fn.Captures)!=0||len(fn.CapturedCells)!=0||
  fn.Decl==nil||plan.declarations[fn.Decl]!=fn.File||fn.Decl.Name==nil||fn.Decl.Recv!=nil||fn.Body==nil||fn.Decl.Body!=fn.Body||
  fn.Decl.Type==nil||fn.Decl.Type.TypeParams!=nil&&len(fn.Decl.Type.TypeParams.List)!=0||
  fn.Entry!=1||len(fn.Blocks)<2||fn.Blocks[0].ID!=0||len(fn.Blocks[0].Instrs)!=0||
  fn.Blocks[0].Term.Kind!=IRTermInvalid||len(fn.Blocks[0].Term.Inputs)!=0||len(fn.Blocks[0].Term.Targets)!=0||fn.Blocks[0].Term.UseResultSlots||
  len(fn.Values)==0||len(fn.Places)==0||fn.File==0||int(fn.File)>=len(p.Files){
  return nil,false
 }
 pkg:=p.SourcePackage(fn.Package)
 file:=p.Files[fn.File]
 symbol:=p.Symbols[fn.Symbol]
 object,ok:=symbol.Object.(*types.Func)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||file.ID!=fn.File||file.Package!=fn.Package||file.AST==nil||file.Source==nil||
  !ok||object==nil||object.Pkg()!=pkg.Type||pkg.Info.Defs[fn.Decl.Name]!=object||
  symbol.ID!=fn.Symbol||symbol.Kind!=IRSymbolFunc||symbol.Package!=fn.Package||symbol.External||
  p.Compiler.fs.File(fn.Decl.Pos())==nil||p.Compiler.fs.File(fn.Decl.Pos())!=p.Compiler.fs.File(file.AST.Pos()){
  return nil,false
 }
 // The immutable source-roster plan already authenticates decl→file.
 for index:=1;index<len(fn.Blocks);index++{if fn.Blocks[index].ID!=IRBlockID(index){return nil,false}}
 slots:=make(map[IRSymbolID]bool)
 for _,group:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Locals}{
  for _,id:=range group{
   if id==0||int(id)>=len(p.Symbols){return nil,false}
   s:=p.Symbols[id]
   if s.ID!=id||s.Kind!=IRSymbolVar||s.Package!=fn.Package||s.Global||s.External||!typedIRReadableScalarType(p,s.Type){return nil,false}
   slots[id]=true
  }
 }
 for index:=1;index<len(fn.Places);index++{
  place:=fn.Places[index]
  if place.ID!=IRPlaceID(index)||place.Kind!=IRPlaceSymbol||!slots[place.Symbol]||
   place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
   !typedIRReadableScalarType(p,place.Type)||p.Symbols[place.Symbol].Type!=place.Type{return nil,false}
 }
 for index:=1;index<len(fn.Values);index++{
  value:=fn.Values[index]
  if value.ID!=IRValueID(index){return nil,false}
  if !typedIRReadableScalarType(p,value.Type)&&!(value.ID==branchOnly&&typedIRReadableUntypedBool(p,value.Type)){return nil,false}
 }
 return slots,true
}

// No destructor-bearing Go values, untyped placeholders or address
// effects. Retain exact checked scalar width/types and existing operations.
func typedIRReadableScalarType(p *IRProgram,id IRTypeID)bool{
 if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Go==nil{return false}
 b,ok:=p.Types[id].Go.Underlying().(*types.Basic)
 return ok&&b.Info()&types.IsUntyped==0&&b.Info()&(types.IsInteger|types.IsBoolean)!=0
}

// Go comparisons in conditions retain their actual checked untyped bool
// type, which the ordinary Rust emitter already represents as bool.
func typedIRReadableUntypedBool(p *IRProgram,id IRTypeID)bool{
 return p!=nil&&id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&
  types.Identical(p.Types[id].Go,types.Typ[types.UntypedBool])
}

func typedIRReadableComparison(tok token.Token)bool{
 switch tok{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:return true}
 return false
}

// The narrow exception requires the actual checked source comparison
// at the exact branch/condition span, with the original producer identity.
func typedIRReadableBranchBoolSource(p *IRProgram,fn *IRFunction,entry IRBlock,id IRValueID)bool{
 value:=fn.Values[id]
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||!typedIRReadableUntypedBool(p,value.Type){return false}
 for _,stmt:=range fn.Body.List{
  q,ok:=stmt.(*ast.IfStmt)
  if !ok||p.Span(fn.File,q)!=entry.Term.Span{continue}
  expr,ok:=ast.Unparen(q.Cond).(*ast.BinaryExpr)
  if !ok||!typedIRReadableComparison(expr.Op)||p.Span(fn.File,expr)!=value.Span||
   pkg.Info.TypeOf(expr)==nil||!types.Identical(pkg.Info.TypeOf(expr),p.Types[value.Type].Go){return false}
  producers:=0
  for _,i:=range entry.Instrs{
   for _,result:=range i.Results{
    if result!=id{continue}
    if i.Op!=IRBinary||i.Token!=expr.Op||i.Type!=value.Type||i.Span!=value.Span||len(i.Results)!=1{return false}
    producers++
   }
  }
  return producers==1
 }
 return false
}

// Local definitions authenticate the actual path order; the separate
// complete census also forbids duplicate result IDs across two arms.
func typedIRReadableScalarInstructions(p *IRProgram,fn *IRFunction,block IRBlock,slots map[IRSymbolID]bool,seen,all map[IRValueID]bool,branchOnly IRValueID)bool{
 for _,i:=range block.Instrs{
  if i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=0||i.DeclaringReceiver!=0||
   len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||
   len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||
   i.Type!=0&&!typedIRReadableScalarType(p,i.Type)&&!(branchOnly!=0&&len(i.Results)==1&&i.Results[0]==branchOnly&&
    i.Op==IRBinary&&typedIRReadableComparison(i.Token)&&typedIRReadableUntypedBool(p,i.Type))||
   i.Op!=IRConst&&i.Constant!=nil{return false}
  for _,id:=range i.Places{if id==0||int(id)>=len(fn.Places){return false}}
  for _,id:=range i.Inputs{if !seen[id]||id==branchOnly{return false}}
  ni,nr,np:=len(i.Inputs),len(i.Results),len(i.Places)
  if i.Op!=IRDeclare&&i.Op!=IRZero&&i.Symbol!=0{return false}
  if i.Op!=IRUnary&&i.Op!=IRBinary&&i.Token!=token.ILLEGAL{return false}
  switch i.Op{
  case IRConst:
   if ni!=0||nr!=1||np!=0||i.Constant==nil{return false}
  case IRDeclare,IRZero:
   if ni!=0{return false}
   switch{
   case np==1&&nr==0&&i.Symbol==0:
   case np==0&&nr==0&&slots[i.Symbol]:
   case np==0&&nr==1&&i.Symbol==0:
   default:return false
   }
  case IRLoad:
   if ni!=0||nr!=1||np!=1{return false}
  case IRStore:
   if ni==0||nr!=0||np!=ni{return false}
  case IRUnary:
   if ni!=1||nr!=1||np!=0{return false}
   switch i.Token{case token.ADD,token.SUB,token.XOR,token.NOT:default:return false}
  case IRBinary:
   if ni!=2||nr!=1||np!=0{return false}
   switch i.Token{
   case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT,
    token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
   default:return false
   }
  default:return false // calls, traps, effects and other objects keep the existing renderer
  }
  for _,id:=range i.Results{
   if id==0||int(id)>=len(fn.Values)||all[id]{return false}
   seen[id]=true;all[id]=true
  }
 }
 return true
}

func typedIRReadableScalarReturn(fn *IRFunction,block IRBlock,seen map[IRValueID]bool,branchOnly IRValueID)bool{
 if block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Targets)!=0||len(block.Term.Inputs)!=len(fn.Results){return false}
 for _,id:=range block.Term.Inputs{if !seen[id]||id==branchOnly{return false}}
 return true
}

// The one physically reachable block owns every operation and immediate
// return; no physical tail is discarded.
func typedIRReadableStraightBlock(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan)bool{
 if fn==nil||len(fn.Blocks)!=2{return false}
 slots,ok:=typedIRReadableScalarBody(p,fn,plan,0)
 if !ok{return false}
 block:=fn.Blocks[1]
 seen:=make(map[IRValueID]bool)
 return typedIRReadableScalarInstructions(p,fn,block,slots,seen,seen,0)&&len(seen)==len(fn.Values)-1&&typedIRReadableScalarReturn(fn,block,seen,0)
}

// The current Go IfStmt lowerer creates entry/yes/no/done. Admit only
// the actual early-return form with one terminal arm and a sole jump
// from the other arm to its uniquely owned done return. A shared join,
// loop, nested branch or unused physical tail stays on the PC renderer.
type typedIRReadableTerminalIfPlan struct{
 condition IRValueID
 yes,no []IRBlockID
 jump IRBlockID
}

func typedIRReadableTerminalIf(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan)*typedIRReadableTerminalIfPlan{
 if fn==nil||len(fn.Blocks)!=5{return nil}
 entry:=fn.Blocks[1]
 t:=entry.Term
 if t.Kind!=IRBranch||t.UseResultSlots||len(t.Inputs)!=1||len(t.Targets)!=2||
  t.Inputs[0]==0||int(t.Inputs[0])>=len(fn.Values){return nil}
 var branchOnly IRValueID
 if typedIRReadableUntypedBool(p,fn.Values[t.Inputs[0]].Type){branchOnly=t.Inputs[0]}
 slots,ok:=typedIRReadableScalarBody(p,fn,plan,branchOnly)
 if !ok||branchOnly!=0&&!typedIRReadableBranchBoolSource(p,fn,entry,branchOnly){return nil}
 yes,no:=t.Targets[0],t.Targets[1]
 if yes<2||no<2||int(yes)>=len(fn.Blocks)||int(no)>=len(fn.Blocks)||yes==no{return nil}
 var done IRBlockID
 for id:=IRBlockID(2);int(id)<len(fn.Blocks);id++{
  if id!=yes&&id!=no{if done!=0{return nil};done=id}
 }
 if done==0{return nil}
 yesTerm,noTerm:=fn.Blocks[yes].Term,fn.Blocks[no].Term
 result:=&typedIRReadableTerminalIfPlan{condition:t.Inputs[0],yes:[]IRBlockID{yes},no:[]IRBlockID{no}}
 switch{
 case yesTerm.Kind==IRReturn&&noTerm.Kind==IRJump:
  result.jump=no;result.no=append(result.no,done)
 case noTerm.Kind==IRReturn&&yesTerm.Kind==IRJump:
  result.jump=yes;result.yes=append(result.yes,done)
 default:return nil
 }
 jump:=fn.Blocks[result.jump].Term
 if jump.UseResultSlots||len(jump.Inputs)!=0||len(jump.Targets)!=1||jump.Targets[0]!=done||fn.Blocks[done].Term.Kind!=IRReturn{return nil}
 entrySeen,all:=make(map[IRValueID]bool),make(map[IRValueID]bool)
 if !typedIRReadableScalarInstructions(p,fn,entry,slots,entrySeen,all,branchOnly)||!entrySeen[result.condition]{return nil}
 value:=fn.Values[result.condition]
 b,ok:=p.Types[value.Type].Go.Underlying().(*types.Basic)
 if !ok||b.Info()&types.IsBoolean==0{return nil}
 for _,path:=range [][]IRBlockID{result.yes,result.no}{
  seen:=make(map[IRValueID]bool,len(entrySeen))
  for id:=range entrySeen{seen[id]=true}
  for index,id:=range path{
   block:=fn.Blocks[id]
   if !typedIRReadableScalarInstructions(p,fn,block,slots,seen,all,branchOnly){return nil}
   if index+1==len(path)&&!typedIRReadableScalarReturn(fn,block,seen,branchOnly){return nil}
  }
 }
 if len(all)!=len(fn.Values)-1{return nil}
 return result
}
