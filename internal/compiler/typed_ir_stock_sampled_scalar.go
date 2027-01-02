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
    case *ast.SelectorExpr:
        if sel:=source.Info.Selections[x];sel!=nil&&sel.Indirect(){
            return typedIRStockSampledScalarPointerField(p,b,f,frame,point,op,x,v,want,commit)
        }
        // Initial projected scalar sample: an ordinary single field
        // of an addressable value struct local/formal/receiver. The
        // parent is a checked whole variable Place, not a sampled
        // pointer, computed value, imported/global state, or promoted
        // embedding path. This is the same existing ordinary Load, not
        // a new aggregate or mutation authority.
        base,ok:=ast.Unparen(x.X).(*ast.Ident)
        if !ok||op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||op.Symbol!=0||
            op.Type!=f.Values[v].Type||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||
            op.DeclaringReceiver!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis||op.Token!=token.ILLEGAL||
            op.Constant!=nil||op.Index!=0||op.BoundMask!=0||len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault{return false}
        obj,ok:=source.Info.Uses[base].(*types.Var)
        bt,typed:=source.Info.Types[base]
        if !ok||obj.Pkg()!=source.Type||obj.Parent()==obj.Pkg().Scope()||!typed||!bt.Addressable()||
            bt.Type==nil||!types.Identical(obj.Type(),bt.Type){return false}
        record,ok:=types.Unalias(bt.Type).Underlying().(*types.Struct)
        sel:=source.Info.Selections[x]
        if !ok||sel==nil||sel.Kind()!=types.FieldVal||sel.Indirect()||
            !types.Identical(sel.Recv(),bt.Type)||!types.Identical(sel.Type(),want)||!types.Identical(tv.Type,want)||
            len(sel.Index())!=1{return false}
        ordinal:=sel.Index()[0]
        fieldObj,ok:=sel.Obj().(*types.Var)
        if !ok||!fieldObj.IsField()||source.Info.Uses[x.Sel]!=fieldObj||ordinal<0||ordinal>=record.NumFields(){return false}
        concrete:=record.Field(ordinal)
        if concrete==nil||concrete.Embedded()||concrete.Name()=="_"||
            (concrete!=fieldObj&&concrete.Origin()!=fieldObj.Origin())||
            !types.Identical(concrete.Type(),fieldObj.Type())||!types.Identical(concrete.Type(),want){return false}
        slot:=b.locals[f.Instance][obj]
        if slot==0||int(slot)>=len(p.Symbols){return false}
        // A capture or unrelated external slot is not an ordinary
        // direct value-struct parent in this first bounded profile.
        owned:=f.Receiver==slot
        for _,candidate:=range f.Params{if candidate==slot{owned=true}}
        for _,candidate:=range f.Locals{if candidate==slot{owned=true}}
        if !owned{return false}
        for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{
            for _,candidate:=range group{if candidate==slot{return false}}
        }
        symbol:=p.Symbols[slot]
        if symbol.ID!=slot||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||
            symbol.Package!=f.Package||symbol.External||symbol.Global||symbol.Type==0||int(symbol.Type)>=len(p.Types)||
            p.Types[symbol.Type].Go==nil||!types.Identical(p.Types[symbol.Type].Go,bt.Type){return false}
        placeID:=op.Places[0]
        if placeID==0||int(placeID)>=len(f.Places){return false}
        place:=f.Places[placeID]
        if place.ID!=placeID||place.Kind!=IRPlaceField||place.Type!=f.Values[v].Type||
            place.Symbol!=0||place.Base!=0||place.Index!=0||len(place.Field)!=1||place.Field[0]!=ordinal||
            place.Parent==0||int(place.Parent)>=len(f.Places)||place.Span!=p.SpanNode(x){return false}
        parent:=f.Places[place.Parent]
        return parent.ID==place.Parent&&parent.Kind==IRPlaceSymbol&&parent.Symbol==slot&&parent.Type==symbol.Type&&
            parent.Parent==0&&parent.Base==0&&parent.Index==0&&len(parent.Field)==0&&parent.Span==p.SpanNode(base)&&commit(point.row,point.row)
    case *ast.IndexExpr:
        return typedIRStockSampledScalarSliceIndex(p,b,f,frame,point,op,x,v,want,depth,budget,last)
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
        // A checked Go conversion is not a generated callable. Admit only
        // the observed direct []byte identifier -> ordinary string copy.
        if fn,ok:=source.Info.Types[ast.Unparen(x.Fun)];ok&&fn.IsType(){
            return typedIRStockSampledByteStringConversion(p,b,f,frame,point,op,x,v,want,depth,budget,last)
        }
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


// This proof only consumes an already lowered ordinary pointer-field read.
// It does not create a dereference, change its nil behavior, or authorize
// a stock owner. The pointer sample and selected scalar load are separate
// physical operations: commit their full ordered range as one argument.
func typedIRStockSampledScalarPointerField(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,frame *typedIRFormatFloatFrame,point typedIRFormatFloatPoint,op IRInstr,x *ast.SelectorExpr,v IRValueID,want types.Type,commit func(int,int)bool)bool{
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil||x==nil||commit==nil||b==nil||f.File==0||int(f.File)>=len(p.Files){return false}
    base,ok:=ast.Unparen(x.X).(*ast.Ident)
    if !ok||op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=v||len(op.Places)!=1||op.Symbol!=0||
        op.Type!=f.Values[v].Type||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||
        op.DeclaringReceiver!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis||op.Token!=token.ILLEGAL||
        op.Constant!=nil||op.Index!=0||op.BoundMask!=0||len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault{return false}
    obj,ok:=source.Info.Uses[base].(*types.Var)
    bt,typed:=source.Info.Types[base]
    tv:=source.Info.Types[x]
    if !ok||obj.Pkg()!=source.Type||obj.Parent()==obj.Pkg().Scope()||!typed||!bt.Addressable()||
        bt.Type==nil||!types.Identical(obj.Type(),bt.Type)||tv.Type==nil||!types.Identical(tv.Type,want){return false}
    fs:=source.Info.Scopes[p.Files[f.File].AST]
    if fs==nil{return false}
    scope:=fs.Innermost(base.Pos())
    if scope==nil{return false}
    _,lexical:=scope.LookupParent(base.Name,base.Pos())
    if lexical!=obj{return false}
    ptr,ok:=types.Unalias(bt.Type).(*types.Pointer)
    if !ok{return false}
    record,ok:=types.Unalias(ptr.Elem()).Underlying().(*types.Struct)
    sel:=source.Info.Selections[x]
    if !ok||sel==nil||sel.Kind()!=types.FieldVal||!sel.Indirect()||
        !types.Identical(sel.Recv(),bt.Type)||!types.Identical(sel.Type(),want)||len(sel.Index())!=1{return false}
    ordinal:=sel.Index()[0]
    fieldObj,ok:=sel.Obj().(*types.Var)
    if !ok||!fieldObj.IsField()||source.Info.Uses[x.Sel]!=fieldObj||ordinal<0||ordinal>=record.NumFields(){return false}
    concrete:=record.Field(ordinal)
    if concrete==nil||concrete.Embedded()||concrete.Name()=="_"||
        (concrete!=fieldObj&&concrete.Origin()!=fieldObj.Origin())||
        !types.Identical(concrete.Type(),fieldObj.Type())||!types.Identical(concrete.Type(),want){return false}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols){return false}
    owned:=f.Receiver==slot
    for _,candidate:=range f.Params{if candidate==slot{owned=true}}
    for _,candidate:=range f.Locals{if candidate==slot{owned=true}}
    if !owned{return false}
    for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{
        for _,candidate:=range group{if candidate==slot{return false}}
    }
    sameType:=func(id IRTypeID,want types.Type)bool{
        return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,want)
    }
    sym:=p.Symbols[slot]
    if sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.External||sym.Global||
        !sameType(sym.Type,bt.Type){return false}
    fieldID:=op.Places[0]
    if fieldID==0||int(fieldID)>=len(f.Places){return false}
    field:=f.Places[fieldID]
    selectorSpan,baseSpan:=p.SpanNode(x),p.SpanNode(base)
    if selectorSpan.File!=f.File||baseSpan.File!=f.File||selectorSpan.End<=selectorSpan.Start||
        baseSpan.End<=baseSpan.Start||baseSpan.Start<selectorSpan.Start||baseSpan.End>selectorSpan.End||
        op.Span!=selectorSpan||field.ID!=fieldID||field.Kind!=IRPlaceField||field.Type!=f.Values[v].Type||
        field.Symbol!=0||field.Base!=0||field.Index!=0||len(field.Field)!=1||field.Field[0]!=ordinal||
        field.Parent==0||int(field.Parent)>=len(f.Places)||field.Span!=selectorSpan{return false}
    deref:=f.Places[field.Parent]
    if deref.ID!=field.Parent||deref.Kind!=IRPlaceDeref||deref.Span!=selectorSpan||deref.Parent!=0||deref.Symbol!=0||
        deref.Index!=0||len(deref.Field)!=0||deref.Base==0||int(deref.Base)>=len(f.Values)||f.Values[deref.Base].ID!=deref.Base||
        !sameType(deref.Type,ptr.Elem())||f.Values[deref.Base].Type!=sym.Type{return false}
    load,first,ok:=frame.producer(f,deref.Base,point)
    if !ok||first.block!=point.block||first.row>=point.row||load.Op!=IRLoad||load.Span!=baseSpan||
        len(load.Results)!=1||load.Results[0]!=deref.Base||len(load.Inputs)!=0||len(load.Places)!=1||
        load.Type!=sym.Type||load.Symbol!=0||load.Callee!=0||load.Instance!=0||load.Closure!=0||
        load.Receiver!=IRReceiverNone||load.DeclaringReceiver!=0||len(load.FieldPath)!=0||load.Spread||load.Ellipsis||
        load.Token!=token.ILLEGAL||load.Constant!=nil||load.Index!=0||load.BoundMask!=0||
        len(load.CompositeKeys)!=0||len(load.SelectCases)!=0||load.SelectDefault{return false}
    rootID:=load.Places[0]
    if rootID==0||int(rootID)>=len(f.Places){return false}
    root:=f.Places[rootID]
    return root.ID==rootID&&root.Kind==IRPlaceSymbol&&root.Symbol==slot&&root.Type==sym.Type&&root.Parent==0&&
        root.Base==0&&root.Index==0&&len(root.Field)==0&&root.Span==baseSpan&&commit(first.row,point.row)
}
