package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// Bind an explicit receiver's actual storage to the original checked
// Go expression. Span and type equality alone cannot distinguish two
// same-typed roots or projections. Follow only real physical places,
// unique actual producers and their checked source object/selection;
// an unproved projection declines the new explicit expression route.
type typedIRExplicitReceiverStorage struct{
 b *typedIRInstanceBindings
 p *IRProgram
 f *IRFunction
 index *typedIRStaticCallableIndex
 source *Package
 activeValues map[IRValueID]bool
 activePlaces map[IRPlaceID]bool
 after typedIRStaticCallablePosition // all evaluated origins follow the checked constructor/previous argument
 operandBlock IRBlockID // exact simple short-circuit arm, zero for ordinary origin
 complexRecordArguments bool // exact immediate instantiated value-record method only
 authenticated map[typedIRStaticCallablePosition]bool // optional exact successful physical operand receipt
 corridor *typedIRExplicitOriginCorridor // optional checked acyclic expression CFG receipt
}
func typedIRRegionExplicitReceiverStorage(b *typedIRInstanceBindings,f *IRFunction,index *typedIRStaticCallableIndex,source *Package,expr ast.Expr,value IRValueID,want types.Type,constructor,invocation typedIRStaticCallablePosition)bool{
 if b==nil||b.Program==nil||b.Graph==nil||f==nil||index==nil||!index.matches(b,f)||source==nil||source!=index.base.source||
    source.Info==nil||!index.dominates(constructor,index.positions[value]){return false}
 proof:=&typedIRExplicitReceiverStorage{b:b,p:b.Program,f:f,index:index,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},after:constructor}
 if !typedIRMethodSiteIdentical(proof.actual(expr),want)&&!proof.contextualNil(expr,want){return false}
 return proof.value(expr,value,want,invocation,0,true)
}
func(x *typedIRExplicitReceiverStorage) actual(expr ast.Expr)types.Type{
 if expr==nil{return nil}
 t:=x.source.Info.TypeOf(ast.Unparen(expr))
 if t==nil{return nil}
 actual,e:=x.b.Graph.ActualType(x.f.Instance,t)
 if e!=nil{return nil}
 return actual
}
func(x *typedIRExplicitReceiverStorage) span(expr ast.Expr,span IRSpan)bool{
 return expr!=nil&&span.File!=0&&(span==x.p.SpanNode(expr)||span==x.p.SpanNode(ast.Unparen(expr)))
}
func(x *typedIRExplicitReceiverStorage) symbol(expr *ast.Ident,id IRPlaceID,want types.Type)bool{
 if !typedIRRecursivePromotedSymbolPlace(x.p,x.f,x.source,id,expr,want){return false}
 slot:=x.f.Places[id].Symbol;row:=x.p.Symbols[slot]
 object,ok:=x.source.Info.Uses[expr].(*types.Var)
 if !ok||object==nil{return false}
 if row.Global{return x.p.symbolIDs[object]==slot}
 return x.b.locals[x.f.Instance][object]==slot
}
func(x *typedIRExplicitReceiverStorage) value(expr ast.Expr,id IRValueID,want types.Type,before typedIRStaticCallablePosition,depth int,computed bool)(proved bool){
 if expr==nil||want==nil||depth>64||id==0||x.activeValues[id]||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,id),want){return false}
 x.activeValues[id]=true;defer delete(x.activeValues,id)
 op,ok:=x.index.producer(id);at:=x.index.positions[id]
 if !ok||len(op.Results)!=1||op.Results[0]!=id||!x.index.dominates(at,before)||!x.span(expr,op.Span)||
    x.after.block!=0&&!x.index.dominates(x.after,at)||x.operandBlock!=0&&x.operandBlock!=at.block{return false}
 if receipt:=x.authenticated;receipt!=nil{defer func(){if proved{receipt[at]=true}}()}
 // IRCall.Type is its checked callable signature, not its result
 // value type. The direct-call branch independently rechecks that
 // signature, the actual result and every source operand below.
 if op.Op!=IRCall&&!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want){return false}
 bare:=ast.Unparen(expr)
 actual:=x.actual(bare)
 if actual==nil{return false}
 // A checked constant index has its actual original value, not merely
 // a producer with the expected span. Untyped constant assignment may
 // select the actual map key or default integer index type.
 if v:=x.source.Info.Types[bare].Value;v!=nil{
  if !typedIRMethodSiteIdentical(actual,want){
   basic,ok:=types.Unalias(actual).Underlying().(*types.Basic)
   if !ok||basic.Info()&types.IsUntyped==0||!types.AssignableTo(actual,want){return false}
  }
  plain:=op;plain.Constant=nil
  return op.Op==IRConst&&typedIRRetainedPlainLocalEffect(plain)&&op.Constant!=nil&&v.Kind()!=constant.Unknown&&v.Kind()==op.Constant.Kind()&&
   len(op.Inputs)==0&&len(op.Places)==0&&op.Symbol==0&&constant.Compare(v,token.EQL,op.Constant)
 }
 if x.contextualNil(expr,want){
  return op.Op==IRZero&&typedIRRetainedPlainLocalEffect(op)&&op.Symbol==0&&len(op.Inputs)==0&&len(op.Places)==0
 }
 if !typedIRMethodSiteIdentical(actual,want){return false}
 if u,ok:=bare.(*ast.UnaryExpr);ok&&u.Op==token.AND{
  if literal,ok:=ast.Unparen(u.X).(*ast.CompositeLit);ok{return x.composite(literal,true,op,want,at,depth+1)}
  ptr,ok:=types.Unalias(want).(*types.Pointer)
  return ok&&op.Op==IRAddress&&typedIRRetainedPlainLocalEffect(op)&&op.Symbol==0&&len(op.Inputs)==0&&len(op.Places)==1&&
   x.source.Info.Types[ast.Unparen(u.X)].Addressable()&&
   x.place(u.X,op.Places[0],ptr.Elem(),at,depth+1)
 }
 switch a:=bare.(type){
 case *ast.CompositeLit:return x.composite(a,false,op,want,at,depth+1)
 case *ast.UnaryExpr:
  // Logical negation retains the checked Boolean source type even
  // when its sole original operand is a complete checked expression
  // CFG with a private join-load. Other unary operators remain on
  // their existing independently authenticated receiver routes.
  basic,ok:=types.Unalias(want).Underlying().(*types.Basic)
  if !ok||basic.Info()&types.IsBoolean==0||basic.Info()&types.IsUntyped!=0||
     a.Op!=token.NOT||op.Op!=IRUnary||op.Token!=token.NOT||op.Symbol!=0||len(op.Inputs)!=1||len(op.Places)!=0||
     !typedIRMethodSiteIdentical(x.actual(a.X),want){return false}
  plain:=op;plain.Token=token.ILLEGAL
  return typedIRRetainedPlainLocalEffect(plain)&&x.value(a.X,op.Inputs[0],want,at,depth+1,true)
 case *ast.BinaryExpr:
  if a.Op==token.LAND||a.Op==token.LOR{return x.shortCircuit(a,op,want,at,depth+1)}
  if x.complexRecordArguments&&(typedIRComplexKind(want)==types.Complex64||typedIRComplexKind(want)==types.Complex128){
   return x.complexRecordBinaryValue(a,op,want,at,depth+1)
  }
  return x.integerBinaryValue(a,op,want,at,depth+1)
 case *ast.Ident,*ast.SelectorExpr,*ast.StarExpr,*ast.IndexExpr:
  expected:=IRLoad
  if i,ok:=a.(*ast.IndexExpr);ok{
   t:=x.actual(i.X);if t==nil{return false}
   if _,mapIndex:=types.Unalias(t).Underlying().(*types.Map);mapIndex{expected=IRMapLookup}
  }
  if op.Op!=expected||!typedIRRetainedPlainLocalEffect(op)||op.Symbol!=0||len(op.Inputs)!=0||len(op.Places)!=1{return false}
  return x.place(bare,op.Places[0],want,at,depth+1)
 case *ast.CallExpr:
  // The canonical allocation builtin is a checked value producer,
  // not a generated function call. Its type or initializer form is
  // independently authenticated; the complete physical/source event
  // window still accounts for the actual IRNew occurrence.
  if op.Op==IRNew{return x.newBuiltinValue(a,op,want,at,depth+1)}
  // The existing direct generated helper proof independently binds a
  // computed *whole* receiver (not a storage projection) to its actual
  // source checked target. No opaque callable or storage fallback.
  if !computed||x.source.Info.Types[bare].Addressable()||op.Op!=IRCall||op.Callee!=0{return false}
  expr,owner,_,ok:=x.index.base.sourceLookup(op.Span,func(e ast.Expr)bool{return e==a})
  if !ok||expr!=a||owner!=x.source{return false}
  target,ok:=typedIRRegionDirectTarget(x.b,x.f,op)
  if !ok||target==nil||a.Ellipsis.IsValid()||len(a.Args)!=len(op.Inputs){return false}
  originalAfter:=x.after;defer func(){x.after=originalAfter}()
  for j,arg:=range a.Args{
   actualType:=typedIRMethodSiteValueType(x.p,x.f,op.Inputs[j])
   if !x.value(arg,op.Inputs[j],actualType,at,depth+1,false){return false}
   x.after=x.index.positions[op.Inputs[j]]
  }
  return true
 }
 return false
}
// The actual ordinary integer expression uses the checked operator and
// its two original sampled operands. The lowerer evaluates left then
// right, contextualizes at most one ordinary operand (a shift keeps its
// original integer count type), and only then emits the physical binary
// result. Reuse the original source/assignment proof and retain this
// ordering; a same-type SSA or commutative arithmetic substitution is
// not an authenticated original source operand.
func(x *typedIRExplicitReceiverStorage) integerBinaryValue(expr *ast.BinaryExpr,op IRInstr,want types.Type,at typedIRStaticCallablePosition,depth int)bool{
 integer:=func(t types.Type)bool{if t==nil{return false};b,ok:=types.Unalias(t).Underlying().(*types.Basic);return ok&&b.Info()&types.IsInteger!=0}
 if x==nil||expr==nil||depth>64||op.Op!=IRBinary||op.Token!=expr.Op||op.Symbol!=0||
    len(op.Inputs)!=2||len(op.Results)!=1||len(op.Places)!=0||!integer(want){return false}
 plain:=op;plain.Token=token.ILLEGAL
 if !typedIRRetainedPlainLocalEffect(plain)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want){return false}
 switch expr.Op{
 case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,token.AND,token.OR,token.XOR,token.AND_NOT,token.SHL,token.SHR:
 default:return false
 }
 rightType:=want
 if expr.Op==token.SHL||expr.Op==token.SHR{
  rightType=x.actual(expr.Y)
  if !integer(rightType){return false}
 }
 exprs:=[]ast.Expr{expr.X,expr.Y};typesWant:=[]types.Type{want,rightType}
 originalAfter:=x.after;defer func(){x.after=originalAfter}()
 var roots []typedIRStaticCallablePosition
 var converted []typedIRStaticCallablePosition
 for k,arg:=range exprs{
  actual:=x.actual(arg)
  if !integer(actual){return false}
  // Match the actual contextualBinary lowerer: nonshift operands
  // differ only by the original unchecked/constant contextual type;
  // a shift's real right operand is never normalized to the result.
  if !typedIRMethodSiteIdentical(actual,typesWant[k])&&
     (!irIsUntyped(actual)||!types.AssignableTo(actual,typesWant[k])){return false}
  original,ok:=x.assignedValue(arg,x.p.SpanNode(arg),op.Inputs[k],typesWant[k],at,depth,true)
  if !ok{return false}
  physical:=x.index.positions[original]
  if physical.block!=at.block||!x.index.dominates(physical,at)||
     len(roots)!=0&&!x.index.dominates(roots[len(roots)-1],physical){return false}
  roots=append(roots,physical);x.after=physical
  if original!=op.Inputs[k]{converted=append(converted,x.index.positions[op.Inputs[k]])}
 }
 if len(converted)>1{return false}
 // The existing source value/footprint receipt owns every physical
 // original producer. Independently require any contextual conversion
 // after both origin results and immediately before the binary op.
 next:=roots[1].index+1
 for _,p:=range converted{
  if p.block!=at.block||p.index!=next{return false};next++
 }
 return next==at.index
}

// Only the explicitly checked concrete value-record argument route
// reaches this ordinary two-complex-scalar producer. Reuse the exact
// source/physical order and contextual assignment receipt, not a new
// arithmetic operation, generic callable or shared receiver authority.
func(x *typedIRExplicitReceiverStorage) complexRecordBinaryValue(expr *ast.BinaryExpr,op IRInstr,want types.Type,at typedIRStaticCallablePosition,depth int)bool{
 if x==nil||!x.complexRecordArguments||expr==nil||depth>64||op.Op!=IRBinary||op.Token!=expr.Op||op.Symbol!=0||
    len(op.Inputs)!=2||len(op.Results)!=1||len(op.Places)!=0{return false}
 kind:=typedIRComplexKind(want)
 if kind!=types.Complex64&&kind!=types.Complex128{return false}
 plain:=op;plain.Token=token.ILLEGAL
 if !typedIRRetainedPlainLocalEffect(plain)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want){return false}
 switch expr.Op{
 case token.ADD,token.SUB,token.MUL,token.QUO:
 default:return false
 }
 originalAfter:=x.after;defer func(){x.after=originalAfter}()
 var roots,converted []typedIRStaticCallablePosition
 for k,arg:=range []ast.Expr{expr.X,expr.Y}{
  actual:=x.actual(arg)
  if actual==nil{return false}
  if !typedIRMethodSiteIdentical(actual,want){
   tv:=x.source.Info.Types[ast.Unparen(arg)]
   if !irIsUntyped(actual)||tv.Value==nil||tv.Value.Kind()==constant.Unknown||!types.AssignableTo(actual,want){return false}
  }
  original,ok:=x.assignedValue(arg,x.p.SpanNode(arg),op.Inputs[k],want,at,depth,true)
  if !ok{return false}
  physical:=x.index.positions[original]
  if physical.block!=at.block||!x.index.dominates(physical,at)||
     len(roots)!=0&&!x.index.dominates(roots[len(roots)-1],physical){return false}
  roots=append(roots,physical);x.after=physical
  if original!=op.Inputs[k]{converted=append(converted,x.index.positions[op.Inputs[k]])}
 }
 if len(converted)>1{return false}
 next:=roots[1].index+1
 for _,p:=range converted{
  if p.block!=at.block||p.index!=next{return false};next++
 }
 return next==at.index
}

// Go's checked new(T) has a syntactic type operand and zero evaluated
// inputs; Go 1.26 new(expr) has exactly one original initializer whose
// checked/default type is the pointee. Reuse the physical assignment
// and source-value proof for that actual sampled initializer, not an
// opcode/type-only allocation authority.
func(x *typedIRExplicitReceiverStorage) newBuiltinValue(call *ast.CallExpr,op IRInstr,want types.Type,at typedIRStaticCallablePosition,depth int)bool{
 if x==nil||call==nil||want==nil||depth>64||call.Ellipsis.IsValid()||len(call.Args)!=1||op.Op!=IRNew||
    !typedIRRetainedPlainLocalEffect(op)||op.Symbol==0||int(op.Symbol)>=len(x.p.Symbols)||
    len(op.Results)!=1||len(op.Places)!=0||!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,op.Type),want){return false}
 fun,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok{return false}
 canonical:=types.Universe.Lookup("new")
 row:=x.p.Symbols[op.Symbol]
 if canonical==nil||x.source.Info.Uses[fun]!=canonical||row.Kind!=IRSymbolBuiltin||row.Object!=canonical{return false}
 ptr,ok:=types.Unalias(want).Underlying().(*types.Pointer)
 if !ok{return false}
 arg:=ast.Unparen(call.Args[0]);tv,known:=x.source.Info.Types[arg]
 if !known||tv.Type==nil{return false}
 checked,err:=x.b.Graph.ActualType(x.f.Instance,tv.Type)
 if err!=nil||checked==nil{return false}
 if tv.IsType(){return len(op.Inputs)==0&&typedIRMethodSiteIdentical(checked,ptr.Elem())}
 if !tv.IsValue()||len(op.Inputs)!=1{return false}
 if irIsUntyped(checked){checked=types.Default(checked)}
 if checked==nil||!typedIRMethodSiteIdentical(checked,ptr.Elem()){return false}
 _,ok=x.assignedValue(call.Args[0],x.p.SpanNode(call.Args[0]),op.Inputs[0],ptr.Elem(),at,depth,true)
 return ok
}

// Map indexing lowers an implicit assignment of the checked key. A
// distinct defined array and its assignable unnamed array key have
// equal underlying comparable shape, but the checked source object
// retains its original nominal type. Authenticate this exact lowering
// only at a map key, not as a general receiver conversion rule.
func(x *typedIRExplicitReceiverStorage) mapKey(expr ast.Expr,id IRValueID,key types.Type,before typedIRStaticCallablePosition,depth int)bool{
 if expr==nil||key==nil||depth>64||id==0||x.activeValues[id]{return false}
 source:=x.actual(expr)
 if source==nil{return false}
 if typedIRMethodSiteIdentical(source,key)||x.source.Info.Types[ast.Unparen(expr)].Value!=nil{
  return x.value(expr,id,key,before,depth,false)
 }
 shape:=types.Unalias(source).Underlying()
 if _,ok:=shape.(*types.Array);!ok||!types.Comparable(source)||!types.Comparable(key)||
    !types.Identical(shape,types.Unalias(key).Underlying())||!types.AssignableTo(source,key)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,id),key){return false}
 x.activeValues[id]=true;defer delete(x.activeValues,id)
 original,ok:=x.assignedValue(expr,x.p.SpanNode(expr),id,key,before,depth+1,false)
 return ok&&original!=id
}
func(x *typedIRExplicitReceiverStorage) derefEnd(expr ast.Expr,node ast.Expr,id IRPlaceID,pointer types.Type,before typedIRStaticCallablePosition,depth int)(typedIRStaticCallablePosition,bool){
 fail:=func()(typedIRStaticCallablePosition,bool){return typedIRStaticCallablePosition{},false}
 if depth>64||id==0||int(id)>=len(x.f.Places)||pointer==nil{return fail()}
 ptr,ok:=types.Unalias(pointer).Underlying().(*types.Pointer)
 if !ok{return fail()}
 pl:=x.f.Places[id]
 if pl.ID!=id||pl.Kind!=IRPlaceDeref||pl.Parent!=0||pl.Symbol!=0||pl.Base==0||pl.Index!=0||len(pl.Field)!=0||
    !x.span(node,pl.Span)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,pl.Type),ptr.Elem())||
    !x.value(expr,pl.Base,pointer,before,depth+1,false){return fail()}
 return x.index.positions[pl.Base],true
}
func(x *typedIRExplicitReceiverStorage) place(expr ast.Expr,id IRPlaceID,want types.Type,before typedIRStaticCallablePosition,depth int)bool{
 _,ok:=x.placeEnd(expr,id,want,before,depth)
 return ok
}

// Return the last actual evaluation needed to form a checked place.
// A whole local symbol needs no evaluated operand; fields inherit the
// end of their actual parent/dereference. An indexed place evaluates
// its base before the index, including nested map and short-circuit
// key origins. Thread the same lower bound through those recursive
// origins rather than proving the operands independently.
func(x *typedIRExplicitReceiverStorage) placeEnd(expr ast.Expr,id IRPlaceID,want types.Type,before typedIRStaticCallablePosition,depth int)(typedIRStaticCallablePosition,bool){
 fail:=func()(typedIRStaticCallablePosition,bool){return typedIRStaticCallablePosition{},false}
 if expr==nil||want==nil||depth>64||id==0||int(id)>=len(x.f.Places)||x.activePlaces[id]{return fail()}
 x.activePlaces[id]=true;defer delete(x.activePlaces,id)
 bare:=ast.Unparen(expr);pl:=x.f.Places[id]
 if pl.ID!=id||!x.span(expr,pl.Span)||!typedIRMethodSiteIdentical(x.actual(bare),want)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,pl.Type),want){return fail()}
 switch a:=bare.(type){
 case *ast.Ident:return x.after,x.symbol(a,id,want)
 case *ast.StarExpr:
  t:=x.actual(a.X);if t==nil{return fail()}
  return x.derefEnd(a.X,a,id,t,before,depth+1)
 case *ast.SelectorExpr:
  selection:=x.source.Info.Selections[a]
  if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||pl.Kind!=IRPlaceField||pl.Symbol!=0||pl.Index!=0||
     len(pl.Field)!=1||pl.Field[0]!=selection.Index()[0]{return fail()}
  t:=x.actual(a.X);if t==nil{return fail()}
  recordType:=t
  ptr,indirect:=types.Unalias(t).Underlying().(*types.Pointer)
  if indirect{recordType=ptr.Elem()}
  record,ok:=types.Unalias(recordType).Underlying().(*types.Struct)
  if !ok||pl.Field[0]<0||pl.Field[0]>=record.NumFields()||record.Field(pl.Field[0]).Name()!=selection.Obj().Name()||
     !typedIRMethodSiteIdentical(record.Field(pl.Field[0]).Type(),want){return fail()}
  if indirect{
   if pl.Parent==0||pl.Base!=0{return fail()}
   return x.derefEnd(a.X,a,pl.Parent,t,before,depth+1)
  }
  if x.source.Info.Types[ast.Unparen(a.X)].Addressable(){
   if pl.Parent==0||pl.Base!=0{return fail()}
   return x.placeEnd(a.X,pl.Parent,t,before,depth+1)
  }
  // A temporary record is sampled as its actual checked aggregate
  // SSA value. It is not a fabricated addressable parent Place.
  if pl.Parent!=0||pl.Base==0||!x.value(a.X,pl.Base,t,before,depth+1,true){return fail()}
  return x.index.positions[pl.Base],true
 case *ast.IndexExpr:
  if pl.Kind!=IRPlaceIndex||pl.Symbol!=0||len(pl.Field)!=0||pl.Index==0{return fail()}
  t:=x.actual(a.X);key:=typedIRMethodSiteValueType(x.p,x.f,pl.Index)
  if t==nil||key==nil{return fail()}
  exactIntegerIndex:=func()bool{
   basic,ok:=types.Unalias(key).Underlying().(*types.Basic)
   return ok&&basic.Info()&types.IsInteger!=0&&basic.Info()&types.IsUntyped==0
  }
  originalAfter:=x.after;defer func(){x.after=originalAfter}()
  baseEnd:=originalAfter;mapIndex:=false
  switch base:=types.Unalias(t).Underlying().(type){
  case *types.Array:
   if !typedIRMethodSiteIdentical(base.Elem(),want)||!exactIntegerIndex(){return fail()}
   if x.source.Info.Types[ast.Unparen(a.X)].Addressable(){
    if pl.Parent==0||pl.Base!=0{return fail()}
    var ok bool;baseEnd,ok=x.placeEnd(a.X,pl.Parent,t,before,depth+1)
    if !ok{return fail()}
   }else{
    // The actual temporary array base is evaluated before the
    // index. Retain its independently checked source producer and
    // the same strict later bound for the original index.
    if pl.Parent!=0||pl.Base==0||!x.value(a.X,pl.Base,t,before,depth+1,true){return fail()}
    baseEnd=x.index.positions[pl.Base]
   }
  case *types.Pointer:
   arr,ok:=types.Unalias(base.Elem()).Underlying().(*types.Array)
   if !ok||!typedIRMethodSiteIdentical(arr.Elem(),want)||!exactIntegerIndex()||pl.Parent==0||pl.Base!=0{return fail()}
   baseEnd,ok=x.derefEnd(a.X,a.X,pl.Parent,t,before,depth+1)
   if !ok{return fail()}
  case *types.Slice:
   if !typedIRMethodSiteIdentical(base.Elem(),want)||!exactIntegerIndex()||pl.Parent!=0||pl.Base==0||
      !x.value(a.X,pl.Base,t,before,depth+1,false){return fail()}
   baseEnd=x.index.positions[pl.Base]
  case *types.Map:
   if !typedIRMethodSiteIdentical(base.Elem(),want)||!typedIRMethodSiteIdentical(base.Key(),key)||pl.Parent!=0||pl.Base==0||
      !x.value(a.X,pl.Base,t,before,depth+1,false){return fail()}
   baseEnd=x.index.positions[pl.Base];mapIndex=true
  default:return fail()
  }
  x.after=baseEnd
  if mapIndex{
   if !x.mapKey(a.Index,pl.Index,key,before,depth+1){return fail()}
  }else if !x.value(a.Index,pl.Index,key,before,depth+1,false){return fail()}
  return x.index.positions[pl.Index],true
 }
 return fail()
}
