package compiler

import(
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// Owner-neutral checked sampled scalar custody. The legacy frame shape
// stores only physical positions, never stale producer copies. It provides
// no stock import or emission authority; each explicit provider must prove
// its own canonical call, source occurrence and output ABI separately.
func typedIRStockScalarProducerFrame(p *IRProgram,f *IRFunction, selected func(IRInstr)bool)*typedIRFormatFloatFrame{
 if p==nil||f==nil||p.Function(f.Symbol)!=f{return nil}
 out:=&typedIRFormatFloatFrame{defs:map[IRValueID]typedIRFormatFloatPoint{},calls:map[IRSpan]typedIRFormatFloatPoint{}}
 for j,b:=range f.Blocks{
  if j==0{continue}
  if b.ID!=IRBlockID(j){return nil}
  for k,i:=range b.Instrs{
   at:=typedIRFormatFloatPoint{b.ID,k}
   for _,v:=range i.Results{
    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil}
    if _,ok:=out.defs[v];ok{return nil};out.defs[v]=at
   }
   if selected!=nil&&selected(i){
    if _,ok:=out.calls[i.Span];ok{return nil}
    out.calls[i.Span]=at
   }
  }
 }
 return out
}

// Rejoin an actual checked scalar sample or one pure contextual constant conversion.
func typedIRStockSampledScalarArgument(p *IRProgram,f *IRFunction,x *typedIRFormatFloatFrame,call IRInstr,at typedIRFormatFloatPoint,expr ast.Expr,v IRValueID,want types.Type,control bool)(int64,typedIRFormatFloatPoint,bool){
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Info==nil||expr==nil{return 0,typedIRFormatFloatPoint{},false}
 expr=ast.Unparen(expr)
 tv,ok:=src.Info.Types[expr]
 if !ok||tv.Type==nil{return 0,typedIRFormatFloatPoint{},false}
 op,point,ok:=x.producer(f,v,at)
 if !ok{return 0,typedIRFormatFloatPoint{},false}
 actual,err:=irInterfaceValueType(p,f,v)
 if err!=nil||!types.Identical(actual,want){return 0,typedIRFormatFloatPoint{},false}
 root:=op
 exprSpan:=p.SpanNode(expr)
 // The ordinary contextual binary lowerer may place a pure
 // untyped constant conversion at the original operand span.
 // Restrict this additional geometry to the exact integer arithmetic
 // operators that can be recursively proved below.
 operandConvert:=op.Span==exprSpan&&op.Op==IRConvert&&
  tv.Value!=nil&&irIsUntyped(tv.Type)&&typedIRStockSampledIntegerType(want)&&
  call.Op==IRBinary&&(call.Token==token.ADD||call.Token==token.SUB||call.Token==token.MUL)
 if op.Span!=exprSpan||operandConvert{
  // The normal lowerer emits an enclosing-call implicit assignment
  // conversion for an untyped source constant before direct invocation.
  if tv.Value==nil||!irIsUntyped(tv.Type)||(!operandConvert&&op.Span!=call.Span)||op.Op!=IRConvert||
   len(op.Inputs)!=1||len(op.Places)!=0{return 0,typedIRFormatFloatPoint{},false}
  if operandConvert&&!typedIRStockSampledIntegerOp(op,v,f.Values[v].Type,IRConvert,0,1){return 0,typedIRFormatFloatPoint{},false}
  inner,innerPoint,ok:=x.producer(f,op.Inputs[0],point)
  actual,e:=irInterfaceValueType(p,f,op.Inputs[0])
  if !ok||e!=nil||inner.Span!=p.SpanNode(expr)||inner.Op!=IRConst||
   !types.Identical(actual,tv.Type)||!types.AssignableTo(actual,want){return 0,typedIRFormatFloatPoint{},false}
  root=inner
  point=innerPoint
 }
 if tv.Value!=nil{
  if root.Op!=IRConst||root.Constant==nil||root.Constant.Kind()!=tv.Value.Kind()||
   !constant.Compare(root.Constant,token.EQL,tv.Value){return 0,typedIRFormatFloatPoint{},false}
 }
 if !control{return 0,point,true}
 if tv.Value==nil||tv.Value.Kind()!=constant.Int||root.Op!=IRConst||
  root.Constant==nil||root.Constant.Kind()!=constant.Int{return 0,typedIRFormatFloatPoint{},false}
 n,ok:=constant.Int64Val(tv.Value)
 return n,point,ok
}

// Only ordinary predeclared fixed-width integers and target int/uint
// (including aliases such as byte) in this new arithmetic route.
// Named integers, uintptr, untyped runtime values and unrelated
// arithmetic remain conservative boundaries.
func typedIRStockSampledIntegerType(t types.Type)bool{
    if t==nil{return false}
    basic,ok:=types.Unalias(t).(*types.Basic)
    return ok&&basic.Kind()!=types.Uintptr&&basic.Info()&types.IsInteger!=0&&basic.Info()&types.IsUntyped==0
}

func typedIRStockSampledIntegerOp(op IRInstr,v IRValueID,typ IRTypeID,kind IROp,tok token.Token,arity int)bool{
    return op.Op==kind&&op.Type==typ&&op.Token==tok&&len(op.Inputs)==arity&&len(op.Results)==1&&op.Results[0]==v&&
        op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
        len(op.Places)==0&&len(op.FieldPath)==0&&!op.Spread&&!op.Ellipsis&&op.BoundMask==0&&op.Constant==nil&&op.Index==0&&
        len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault
}

// Independently bind source identifiers, nested ordinary direct scalar
// calls and the initial eager integer arithmetic producer profile.
func typedIRStockSampledScalarDynamicArgument(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,frame *typedIRFormatFloatFrame,at,sample typedIRFormatFloatPoint,expr ast.Expr,v IRValueID,want types.Type,depth int,budget,last *int)bool{
    // Each recursive proof must consume bounded source/physical nodes,
    // and each producer is strictly earlier in the same checked block.
    if budget==nil||last==nil||*budget<=0||depth>32||want==nil{return false}
    // Nested producers remain an ordinary scalar argument profile;
    // no aggregate, interface or address-bearing operand is admitted here.
    scalar,ok:=types.Unalias(want).Underlying().(*types.Basic)
    if !ok||scalar.Kind()==types.Uintptr||scalar.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)==0{return false}
    *budget=*budget-1
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil{return false}
    expr=ast.Unparen(expr)
    tv,ok:=source.Info.Types[expr]
    if !ok||tv.Type==nil{return false}
    op,point,ok:=frame.producer(f,v,at)
    if !ok||len(op.Results)!=1||op.Results[0]!=v||sample.block!=point.block||sample.row>point.row{return false}
    // The same cursor crosses every outer and nested source sibling
    // subtree. The stock lowerer may emit a checked pure contextual
    // conversion of an untyped constant after sampling other siblings.
    // Its type, source, producer order and enclosing consumer were
    // rejoined above; evaluation chronology uses the original sample.
    commit:=func(first,final int)bool{
        if first<=*last||final<first{return false}
        *last=final
        return true
    }
    if tv.Value!=nil{return commit(sample.row,sample.row)} // pure contextual conversion may be delayed
    if sample!=point||op.Span!=p.SpanNode(expr){return false}
    switch x:=expr.(type){
    case *ast.Ident:
        obj,ok:=source.Info.Uses[x].(*types.Var)
        if !ok||obj.Pkg()!=source.Type||!types.Identical(obj.Type(),want)||
            op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||op.Symbol!=0||
            op.Type!=f.Values[v].Type{return false}
        slot:=b.locals[f.Instance][obj]
        global:=obj.Parent()==obj.Pkg().Scope()
        if global{slot=p.symbolIDs[obj]}
        if slot==0||int(slot)>=len(p.Symbols){return false}
        symbol:=p.Symbols[slot]
        if symbol.ID!=slot||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||
            symbol.Package!=f.Package||symbol.External||symbol.Global!=global||
            symbol.Type!=f.Values[v].Type{return false}
        id:=op.Places[0]
        if id==0||int(id)>=len(f.Places){return false}
        place:=f.Places[id]
        return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==slot&&place.Type==symbol.Type&&
            place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Span==p.SpanNode(x)&&commit(point.row,point.row)
    case *ast.UnaryExpr:
        if !typedIRStockSampledIntegerType(want)||!types.Identical(tv.Type,want)||
            (x.Op!=token.ADD&&x.Op!=token.SUB)||
            !typedIRStockSampledIntegerOp(op,v,f.Values[v].Type,IRUnary,x.Op,1){return false}
        _,child,ok:=typedIRStockSampledScalarArgument(p,f,frame,op,point,x.X,op.Inputs[0],want,false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,point,child,x.X,op.Inputs[0],want,depth+1,budget,last){return false}
        return commit(point.row,point.row)
    case *ast.BinaryExpr:
        if !typedIRStockSampledIntegerType(want)||!types.Identical(tv.Type,want)||
            (x.Op!=token.ADD&&x.Op!=token.SUB&&x.Op!=token.MUL)||
            !typedIRStockSampledIntegerOp(op,v,f.Values[v].Type,IRBinary,x.Op,2){return false}
        for j,expr:=range []ast.Expr{x.X,x.Y}{
            _,child,ok:=typedIRStockSampledScalarArgument(p,f,frame,op,point,expr,op.Inputs[j],want,false)
            if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,point,child,expr,op.Inputs[j],want,depth+1,budget,last){return false}
        }
        return commit(point.row,point.row)
    case *ast.CallExpr:
        if x.Ellipsis.IsValid()||op.Op!=IRCall||op.Symbol==0||op.Instance==0||
            op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||
            len(op.Places)!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis{return false}
        ref,ok:=b.Graph.Resolve(f.Instance,x.Fun)
        if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin==nil||ref.Signature==nil||
            ref.Instance!=op.Instance||b.functions[op.Instance]!=op.Symbol{return false}
        target:=p.Function(op.Symbol)
        if target==nil||target.Symbol!=op.Symbol||target.Instance!=op.Instance||target.Closure!=0||
            target.ManualAdapter!=0||target.localResource!=nil||int(op.Symbol)>=len(p.Symbols)||
            p.Symbols[op.Symbol].Object!=ref.Origin||p.Symbols[op.Symbol].External{return false}
        sig:=directFamilySignature(p,target.Signature)
        callSig:=directFamilySignature(p,op.Type)
        if sig==nil||callSig==nil||!types.Identical(sig,ref.Signature)||!types.Identical(callSig,sig)||
            sig.Variadic()||sig.Params().Len()!=len(x.Args)||len(op.Inputs)!=len(x.Args)||
            sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),want){return false}
        // Bind every nested input to its exact checked source argument.
        // This recurses only into proven constants, scalar identifier
        // loads and generated direct calls, never into arbitrary IR.
        for j,input:=range op.Inputs{
            param:=sig.Params().At(j).Type()
            _,child,ok:=typedIRStockSampledScalarArgument(p,f,frame,op,point,x.Args[j],input,param,false)
            if !ok||
                !typedIRStockSampledScalarDynamicArgument(p,b,f,frame,point,child,x.Args[j],input,param,depth+1,budget,last){return false}
        }
        // A direct call is evaluated only after every source argument.
        // Its physical row precedes the next sibling's first descendant.
        return commit(point.row,point.row)
    }
    return false // no unrelated dynamic expression grant
}

