package compiler

import(
 "go/ast"
 "go/token"
 "go/types"
)

// Readable call receipts authenticate only the original ordinary IR
// instruction. They add no operation, provider, alternate rendering,
// or evaluation. A missing receipt preserves the existing dispatcher.
type typedIRReadableCallSite struct{
 call *ast.CallExpr
 discarded bool
 assignment *ast.AssignStmt // exact parent of a sole RHS call, not a tuple return
}

// Index only spans of actual physical IRCall instructions. This is a
// single source walk for a function with calls, never a per-call scan.
func typedIRReadableCallSites(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)(map[IRSpan]typedIRReadableCallSite,bool){
 if p==nil||fn==nil||len(fn.Blocks)==0||fn.Symbol==0||int(fn.Symbol)>=len(p.Symbols){return nil,false}
 var wanted map[IRSpan]bool
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op!=IRCall{continue}
   if op.Span.File!=fn.File||op.Span.Start>=op.Span.End||wanted[op.Span]{return nil,false}
   if wanted==nil{wanted=make(map[IRSpan]bool)}
   wanted[op.Span]=true
  }
 }
 if len(wanted)==0{return nil,true}
 if owner==nil||owner.program!=p||owner.bindings==nil||owner.bindings.Program!=p||owner.bindings.Graph==nil||
  fn.Body==nil||fn.Decl==nil||owner.declarations[fn.Decl]!=fn.File||owner.bindings.functions[fn.Instance]!=fn.Symbol{return nil,false}
 binding:=owner.bindings.Graph.Instance(fn.Instance)
 if binding==nil||binding.ID!=fn.Instance||binding.Package!=p.SourcePackage(fn.Package)||binding.Decl!=fn.Decl||
  binding.Origin!=p.Symbols[fn.Symbol].Object||binding.External||len(binding.Args)!=0{return nil,false}
 sites:=make(map[IRSpan]typedIRReadableCallSite,len(wanted))
 discarded:=make(map[*ast.CallExpr]bool)
 assignments:=make(map[*ast.CallExpr]*ast.AssignStmt)
 valid:=true
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if !valid{return false}
  if _,literal:=node.(*ast.FuncLit);literal{return false}
  if statement,ok:=node.(*ast.ExprStmt);ok{
   if call,ok:=ast.Unparen(statement.X).(*ast.CallExpr);ok{discarded[call]=true}
  }
  if a,ok:=node.(*ast.AssignStmt);ok&&(a.Tok==token.ASSIGN||a.Tok==token.DEFINE)&&len(a.Rhs)==1{
   if call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);ok{assignments[call]=a}
  }
  call,ok:=node.(*ast.CallExpr)
  if !ok{return true}
  span:=p.Span(fn.File,call)
  if !wanted[span]{return true}
  if sites[span].call!=nil{valid=false;return false}
  sites[span]=typedIRReadableCallSite{call:call,discarded:discarded[call],assignment:assignments[call]}
  return true
 })
 return sites,valid&&len(sites)==len(wanted)
}

func typedIRReadableCallObject(info *types.Info,expr ast.Expr)types.Object{
 switch n:=ast.Unparen(expr).(type){
 case *ast.Ident:return info.Uses[n]
 case *ast.SelectorExpr:
  if info.Selections[n]!=nil{return nil}
  ident,ok:=ast.Unparen(n.X).(*ast.Ident)
  if !ok{return nil}
  pkg,ok:=info.Uses[ident].(*types.PkgName)
  object:=info.Uses[n.Sel]
  if !ok||pkg==nil||object==nil||object.Pkg()!=pkg.Imported(){return nil}
  return object
 }
 return nil
}

func typedIRReadableCallType(p *IRProgram,id IRTypeID)types.Type{
 if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
 return p.Types[id].Go
}

func typedIRReadableCallValue(p *IRProgram,fn *IRFunction,id IRValueID,span IRSpan)types.Type{
 return typedIRReadableCallValueReceipt(p,fn,id,span,nil)
}

func typedIRReadableCallValueReceipt(p *IRProgram,fn *IRFunction,id IRValueID,span IRSpan,extra *typedIRReadableExtraReceipt)types.Type{
 if id==0||int(id)>=len(fn.Values)||fn.Values[id].ID!=id||fn.Values[id].Span!=span||
  !typedIRReadableScalarType(p,fn.Values[id].Type)&&!extra.stringValue(p,fn,id){return nil}
 return p.Types[fn.Values[id].Type].Go
}

func typedIRReadableCallSameType(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}

func typedIRReadableCallSignature(sig *types.Signature)bool{return typedIRReadableCallSignatureArity(sig,1)}

func typedIRReadableCallSignatureArity(sig *types.Signature,maxResults int)bool{
 return sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&
  (sig.TypeParams()==nil||sig.TypeParams().Len()==0)&&
  (sig.RecvTypeParams()==nil||sig.RecvTypeParams().Len()==0)&&
  sig.Results().Len()<=maxResults
}

func typedIRReadableCallTarget(p *IRProgram,owner *typedIRReadableModulePlan,fn *IRFunction,op IRInstr,site *ast.CallExpr,object *types.Func)*types.Signature{
 return typedIRReadableCallTargetReceipt(p,owner,fn,op,site,object,false)
}

func typedIRReadableCallTargetReceipt(p *IRProgram,owner *typedIRReadableModulePlan,fn *IRFunction,op IRInstr,site *ast.CallExpr,object *types.Func,allowString bool)*types.Signature{
 return typedIRReadableCallTargetArity(p,owner,fn,op,site,object,allowString,1)
}

func typedIRReadableCallTargetArity(p *IRProgram,owner *typedIRReadableModulePlan,fn *IRFunction,op IRInstr,site *ast.CallExpr,object *types.Func,allowString bool,maxResults int)*types.Signature{
 b:=owner.bindings
 ref,known:=b.Graph.Resolve(fn.Instance,site.Fun)
 if !known||ref.Kind!=typedIRDirectFunction||ref.Instance==0||ref.Instance!=op.Instance||
  ref.Origin!=object||object.Origin()!=object||ref.Closure!=0||ref.Selection!=nil||ref.ReceiverMode!=0||
  ref.ReceiverBase!=nil||ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||
  ref.Indirect||ref.DynamicInterface||!typedIRReadableCallSignatureArity(ref.Signature,maxResults)||
  b.functions[op.Instance]!=op.Symbol{return nil}
 actual:=b.Graph.Instance(op.Instance)
 target:=p.Function(op.Symbol)
 if actual==nil||actual.ID!=op.Instance||actual.Origin!=object||actual.External||actual.InitOwner||
  actual.Manual!=nil||actual.LocalResource!=nil||len(actual.Args)!=0||actual.Decl==nil||
  target==nil||target.Symbol!=op.Symbol||target.Instance!=op.Instance||target.Decl!=actual.Decl||
  target.Decl.Name==nil||target.Decl.Recv!=nil||target.Decl.Body==nil||target.Body!=target.Decl.Body||
  target.Closure!=0||target.Receiver!=0||target.InitOwner||target.ManualAdapter!=0||target.localResource!=nil||
  target.Package==0||int(target.Package)>=len(p.Packages)||target.File==0||int(target.File)>=len(p.Files)||
  p.Files[target.File].ID!=target.File||p.Files[target.File].Package!=target.Package||owner.declarations[target.Decl]!=target.File||
  p.StockPaths[p.Packages[target.Package].Path]||!typedIRReadableCallSameType(ref.Signature,actual.Signature){return nil}
 pkg:=p.SourcePackage(target.Package)
 symbol:=p.Symbols[op.Symbol]
 sig:=ref.Signature
 caller:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||pkg!=actual.Package||object.Pkg()!=pkg.Type||pkg.Info.Defs[target.Decl.Name]!=object||
  symbol.Kind!=IRSymbolFunc||symbol.Package!=target.Package||symbol.Object!=object||
  !typedIRReadableCallSameType(sig,object.Type())||!typedIRReadableCallSameType(sig,typedIRReadableCallType(p,symbol.Type))||
  !typedIRReadableCallSameType(sig,typedIRReadableCallType(p,target.Signature))||
  !typedIRReadableCallSameType(sig,typedIRReadableCallType(p,op.Type))||
  caller==nil||caller.Info==nil||!typedIRReadableCallSameType(sig,caller.Info.TypeOf(site.Fun))||
  len(target.Params)!=sig.Params().Len()||len(target.Results)!=sig.Results().Len(){return nil}
 for _,row:=range []struct{ids []IRSymbolID;tuple *types.Tuple}{{target.Params,sig.Params()},{target.Results,sig.Results()}}{
  for j,id:=range row.ids{
   if id==0||int(id)>=len(p.Symbols){return nil}
   s:=p.Symbols[id]
   if s.ID!=id||s.Package!=target.Package||s.Kind!=IRSymbolVar||s.Global||s.External||
    !typedIRReadableScalarType(p,s.Type)&&!(allowString&&sig.Results().Len()==0&&typedIRReadableExactString(p,s.Type))||!typedIRReadableCallSameType(p.Types[s.Type].Go,row.tuple.At(j).Type()){return nil}
  }
 }
 return sig
}

func typedIRReadableCallInstruction(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,op IRInstr,site typedIRReadableCallSite)bool{
 return typedIRReadableCallInstructionReceipt(p,fn,owner,op,site,nil)
}

func typedIRReadableCallInstructionReceipt(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,op IRInstr,site typedIRReadableCallSite,extra *typedIRReadableExtraReceipt)bool{
 return typedIRReadableCallInstructionArity(p,fn,owner,op,site,extra,1)
}

// A larger arity is available only to the independent actual assignment
// proof, not to the ordinary single/discarded call path.
func typedIRReadableCallInstructionArity(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,op IRInstr,site typedIRReadableCallSite,extra *typedIRReadableExtraReceipt,maxResults int)bool{
 if maxResults>1&&(site.assignment==nil||site.discarded||len(op.Results)!=maxResults){return false}
 if extra!=nil&&!extra.valid(p,fn,owner){return false}
 call:=site.call
 if p==nil||fn==nil||call==nil||owner==nil||owner.program!=p||owner.bindings==nil||owner.bindings.Program!=p||owner.bindings.Graph==nil||op.Op!=IRCall||p.Span(fn.File,call)!=op.Span||
  call.Ellipsis.IsValid()||op.Callee!=0||op.Closure!=0||op.Receiver!=0||op.DeclaringReceiver!=0||
  len(op.FieldPath)!=0||op.Spread||op.Ellipsis||op.BoundMask!=0||len(op.CompositeKeys)!=0||
  len(op.SelectCases)!=0||op.SelectDefault||op.Index!=0||len(op.Places)!=0||op.Token!=token.ILLEGAL||
  op.Constant!=nil||len(op.Inputs)!=len(call.Args)||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){return false}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{return false}
 object:=typedIRReadableCallObject(pkg.Info,call.Fun)
 symbol:=p.Symbols[op.Symbol]
 if object==nil||symbol.ID!=op.Symbol||symbol.Object!=object||symbol.External{return false}
 switch checked:=object.(type){
 case *types.Builtin:
  if maxResults!=1{return false}
  name:=checked.Name()
  if checked!=types.Universe.Lookup(name)||symbol.Kind!=IRSymbolBuiltin||
   (name!="print"&&name!="println"&&name!="panic")||op.Instance!=0||!site.discarded||len(op.Results)!=0||
   name=="panic"&&len(call.Args)!=1{return false}
  // The checked builtin is a void operation. No non-scalar temporary
  // or alternate panic/unwind operation is admitted. The ordinary
  // lowerer may represent void by no TypeID
  // or its actual empty result tuple.
  typ:=pkg.Info.TypeOf(call)
  if typ==nil{
   if op.Type!=0{return false}
  }else{
   tuple,ok:=typ.(*types.Tuple)
   if !ok||tuple.Len()!=0||!typedIRReadableCallSameType(typ,typedIRReadableCallType(p,op.Type)){return false}
  }
  for j,arg:=range call.Args{
   actual:=typedIRReadableCallValueReceipt(p,fn,op.Inputs[j],p.Span(fn.File,ast.Unparen(arg)),extra)
   source:=pkg.Info.TypeOf(arg)
   if actual==nil||source==nil||!typedIRReadableCallSameType(actual,types.Default(source)){return false}
   // Keep the same existing ordinary panic renderer. Besides the
   // already admitted exact Go int, only the separately checked
   // original sole-use literal string can acquire presentation.
   if name=="panic"&&!types.Identical(actual,types.Typ[types.Int])&&!extra.literalPanicAllowed(p,fn,op,arg){return false}
  }
 case *types.Func:
  sig:=typedIRReadableCallTargetArity(p,owner,fn,op,call,checked,extra!=nil,maxResults)
  if sig==nil||len(op.Inputs)!=sig.Params().Len(){return false}
  for j,arg:=range call.Args{
   actual:=typedIRReadableCallValueReceipt(p,fn,op.Inputs[j],p.Span(fn.File,ast.Unparen(arg)),extra)
   source:=pkg.Info.TypeOf(arg)
   if actual==nil||source==nil||!types.AssignableTo(source,sig.Params().At(j).Type())||
    !typedIRReadableCallSameType(actual,sig.Params().At(j).Type()){return false}
  }
  if site.discarded{
   if len(op.Results)!=0{return false}
   // A discarded result still has the original checked scalar
   // signature. This does not grant a new destructor-bearing value.
   if sig.Results().Len()==1{
    result:=sig.Results().At(0).Type()
    basic,ok:=result.Underlying().(*types.Basic)
    if !ok||basic.Info()&types.IsUntyped!=0||basic.Info()&(types.IsInteger|types.IsBoolean)==0{return false}
   }
  }else{
   if sig.Results().Len()!=maxResults||len(op.Results)!=maxResults{return false}
   for i,id:=range op.Results{
    if !typedIRReadableCallSameType(typedIRReadableCallValue(p,fn,id,op.Span),sig.Results().At(i).Type()){return false}
   }
  }
 default:return false
 }
 return true
}
