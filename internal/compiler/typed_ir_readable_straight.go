package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// Shared checked source/slot/value admission for the small structured
// readable forms. This is not an alternate lowering or operation set.
func typedIRReadableScalarBody(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan,branchOnly map[IRValueID]IRBlockID)(map[IRSymbolID]bool,bool){
 return typedIRReadablePresentationBody(p,fn,plan,branchOnly,nil)
}

func typedIRReadablePresentationBody(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan,branchOnly map[IRValueID]IRBlockID,extra *typedIRReadableExtraReceipt)(map[IRSymbolID]bool,bool){
 return typedIRReadablePresentationBodyGlobals(p,fn,plan,branchOnly,extra,nil)
}

func typedIRReadablePresentationBodyGlobals(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan,branchOnly map[IRValueID]IRBlockID,extra *typedIRReadableExtraReceipt,globals *typedIRReadableGlobalReceipt)(map[IRSymbolID]bool,bool){
 return typedIRReadablePresentationBodyLogical(p,fn,plan,branchOnly,extra,globals,nil)
}

func typedIRReadablePresentationBodyLogical(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan,branchOnly map[IRValueID]IRBlockID,extra *typedIRReadableExtraReceipt,globals *typedIRReadableGlobalReceipt,logical *typedIRReadableLogicalReceipt)(map[IRSymbolID]bool,bool){
 return typedIRReadablePresentationBodyPointers(p,fn,plan,branchOnly,extra,globals,logical,nil)
}

func typedIRReadablePresentationBodyPointers(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan,branchOnly map[IRValueID]IRBlockID,extra *typedIRReadableExtraReceipt,globals *typedIRReadableGlobalReceipt,logical *typedIRReadableLogicalReceipt,pointer *typedIRReadablePointerReceipt)(map[IRSymbolID]bool,bool){
 if extra!=nil&&!extra.valid(p,fn,plan)||globals!=nil&&!globals.valid(p,fn,plan)||logical!=nil&&!logical.identityValid(p,fn,plan)||
  pointer!=nil&&!pointer.identityValid(p,fn,plan){return nil,false}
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
 slots,ok:=typedIRReadablePresentationStoragePointers(p,fn,extra,globals,logical,pointer)
 if !ok{return nil,false}
 for index:=1;index<len(fn.Values);index++{
  value:=fn.Values[index]
  if value.ID!=IRValueID(index){return nil,false}
  if !typedIRReadableScalarType(p,value.Type)&&!extra.stringValue(p,fn,value.ID)&&!extra.floatValue(p,fn,value.ID)&&!logical.value(p,fn,value.ID)&&!pointer.value(p,fn,value.ID)&&!(branchOnly[value.ID]!=0&&typedIRReadableUntypedBool(p,value.Type)){return nil,false}
 }
 return slots,true
}

// Separate storage custody from value/use custody. The caller has
// already authenticated the checked function and optional receipts.
func typedIRReadablePresentationStorage(p *IRProgram,fn *IRFunction,extra *typedIRReadableExtraReceipt,globals *typedIRReadableGlobalReceipt,logical *typedIRReadableLogicalReceipt)(map[IRSymbolID]bool,bool){
 return typedIRReadablePresentationStoragePointers(p,fn,extra,globals,logical,nil)
}

func typedIRReadablePresentationStoragePointers(p *IRProgram,fn *IRFunction,extra *typedIRReadableExtraReceipt,globals *typedIRReadableGlobalReceipt,logical *typedIRReadableLogicalReceipt,pointer *typedIRReadablePointerReceipt)(map[IRSymbolID]bool,bool){
 slots:=make(map[IRSymbolID]bool)
 for _,group:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Locals}{
  for _,id:=range group{
   if id==0||int(id)>=len(p.Symbols){return nil,false}
   s:=p.Symbols[id]
   if s.ID!=id||s.Kind!=IRSymbolVar||s.Package!=fn.Package||s.Global||s.External||!typedIRReadableScalarType(p,s.Type)&&!extra.stringParam(p,fn,id)&&!extra.floatParam(p,fn,id)&&!logical.slot(p,fn,id)&&!pointer.slot(p,fn,id){return nil,false}
   slots[id]=true
  }
 }
 for index:=1;index<len(fn.Places);index++{
  place:=fn.Places[index]
  if pointer.place(p,fn,IRPlaceID(index)){continue}
  if place.ID!=IRPlaceID(index)||place.Kind!=IRPlaceSymbol||!slots[place.Symbol]&&!globals.place(p,fn,place.ID)||
   place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
   !typedIRReadableScalarType(p,place.Type)&&!extra.stringParam(p,fn,place.Symbol)&&!extra.floatParam(p,fn,place.Symbol)&&!logical.place(p,fn,place.ID)||p.Symbols[place.Symbol].Type!=place.Type{return nil,false}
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

// Authenticate each untyped comparison against a single actual source
// index for this function. Never descend into another callable body.
// Keep the previous single-branch receipt for every unrelated value;
// only the separately authenticated logical split/join branches are
// removed from that older source classification.
func typedIRReadableBranchSourcesWithLogical(p *IRProgram,fn *IRFunction,branchOnly map[IRValueID]IRBlockID,logical *typedIRReadableLogicalReceipt)bool{
 if logical==nil{return typedIRReadableBranchSources(p,fn,branchOnly)}
 single:=make(map[IRValueID]IRBlockID)
 for id,block:=range branchOnly{
  if logical.branch(p,fn,id,block){continue}
  single[id]=block
 }
 return typedIRReadableBranchSources(p,fn,single)
}

func typedIRReadableBranchSources(p *IRProgram,fn *IRFunction,branchOnly map[IRValueID]IRBlockID)bool{
 if len(branchOnly)==0{return true}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return false}
 source:=make(map[IRSpan]ast.Expr)
 valid:=true
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  var condition ast.Expr
  switch q:=n.(type){
  case *ast.IfStmt:condition=q.Cond
  case *ast.ForStmt:condition=q.Cond
  }
  if condition!=nil{
   span:=p.Span(fn.File,n)
   if source[span]!=nil{valid=false;return false}
   source[span]=condition
  }
  return valid
 })
 if !valid{return false}
 for id,blockID:=range branchOnly{
  entry:=fn.Blocks[blockID]
  value:=fn.Values[id]
  q:=source[entry.Term.Span]
  delete(source,entry.Term.Span)
  if q==nil||!typedIRReadableUntypedBool(p,value.Type){return false}
  expr:=ast.Unparen(q)
  if p.Span(fn.File,expr)!=value.Span||pkg.Info.TypeOf(expr)==nil||
   !types.Identical(pkg.Info.TypeOf(expr),p.Types[value.Type].Go){return false}
  // The checker may fold a boolean condition (including a comparison)
  // into an exact untyped constant. Keep the same branch-only authority
  // as a checked comparison, never generalize its value to other uses.
  tv,known:=pkg.Info.Types[expr]
  checkedConstant:=known&&tv.Value!=nil&&tv.Value.Kind()==constant.Bool
  comparison,comparisonOK:=expr.(*ast.BinaryExpr)
  if !checkedConstant&&(!comparisonOK||!typedIRReadableComparison(comparison.Op)){return false}
  producers:=0
  for _,i:=range entry.Instrs{
   for _,result:=range i.Results{
    if result!=id{continue}
    if i.Type!=value.Type||i.Span!=value.Span||len(i.Results)!=1{return false}
    if checkedConstant{
     if i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=constant.Bool||
      constant.BoolVal(i.Constant)!=constant.BoolVal(tv.Value){return false}
    }else if i.Op!=IRBinary||i.Token!=comparison.Op{return false}
    producers++
   }
  }
  if producers!=1{return false}
 }
 return true
}

// The original admitted instruction shapes are unchanged. Definition and
// use dominance is authenticated independently for the complete actual CFG.
func typedIRReadableInstructionMetadata(i IRInstr)bool{
 return !(i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=0||i.DeclaringReceiver!=0||
  len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||
  len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||i.Op!=IRConst&&i.Constant!=nil||
  i.Op!=IRDeclare&&i.Op!=IRZero&&i.Symbol!=0||i.Op!=IRUnary&&i.Op!=IRBinary&&i.Token!=token.ILLEGAL)
}

func typedIRReadableScalarInstructionShape(p *IRProgram,fn *IRFunction,blockID IRBlockID,i IRInstr,slots map[IRSymbolID]bool,branchOnly map[IRValueID]IRBlockID)bool{
 return typedIRReadableScalarInstructionReceipt(p,fn,blockID,i,slots,branchOnly,false)
}

func typedIRReadableScalarInstructionReceipt(p *IRProgram,fn *IRFunction,blockID IRBlockID,i IRInstr,slots map[IRSymbolID]bool,branchOnly map[IRValueID]IRBlockID,remainder bool)bool{
  if !typedIRReadableInstructionMetadata(i)||
   i.Type!=0&&!typedIRReadableScalarType(p,i.Type)&&!(len(i.Results)==1&&branchOnly[i.Results[0]]==blockID&&
    typedIRReadableUntypedBool(p,i.Type)&&(i.Op==IRBinary&&typedIRReadableComparison(i.Token)||
     i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.Bool)){return false}
  for _,id:=range i.Places{if id==0||int(id)>=len(fn.Places){return false}}
  ni,nr,np:=len(i.Inputs),len(i.Results),len(i.Places)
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
   case token.REM,token.QUO:if !remainder{return false}
   default:return false
   }
  default:return false // calls, traps, effects and other objects keep the existing renderer
  }
 return true
}
