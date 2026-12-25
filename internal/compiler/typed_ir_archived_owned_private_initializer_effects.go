package compiler

// Held generic source-only effect candidate for PRIVATE original
// startup values built from bounded fresh storage and deferred checked
// callable values. Allocation/runtime effects and later callable
// invocation/observers remain explicit. No opaque call, ownership,
// omission, source provider or execution authority follows.
import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

type typedIROwnedArchivedPrivateInitEffectFact struct{
 Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
 Global string `json:"original_private_global_id"`
 ExpressionNodes int `json:"checked_source_expression_nodes"`
 FreshAllocations int `json:"fresh_source_storage_constructions"`
 DeferredCallableValues int `json:"exact_deferred_source_callable_values"`
 DeferredSites []typedIRArchivedOwnedDeferredCallableReceipt `json:"exact_deferred_callable_source_receipts,omitempty"`
 BoundedSlots int64 `json:"checked_bounded_storage_slots"`
 BoundedBytes int64 `json:"checked_bounded_value_bytes_not_allocator_effect"`
 Status string `json:"status"`
 AllocationRuntimeEffectsUnresolved bool `json:"allocation_runtime_effects_unresolved"`
 DeferredInvocationUnresolved bool `json:"deferred_callable_invocation_unresolved"`
}

type typedIROwnedArchivedPrivateInitEffectObservation struct{
 Status string `json:"status"`
 Candidates []typedIROwnedArchivedPrivateInitEffectFact `json:"checked_private_source_value_constructions"`
 Refusals []struct{Root typedIROwnedArchivedRetainedRootRequest `json:"source"`;Detail string `json:"detail"`} `json:"unproved_source_effects"`
}

func typedIROwnedArchivedPrivateInitializerEffectsFor(source *IRProgram,plan *typedIROwnedArchivedStartupDispositionPlan)(*typedIROwnedArchivedPrivateInitEffectObservation,error){
 if source==nil||plan==nil||plan.program!=source||plan.selection==nil||plan.executionReady||plan.ExecutionAuthority||plan.OmissionAuthority||
 len(plan.AllOriginalRootRows)!=plan.InitializerCount+plan.ExplicitCount{return nil,fmt.Errorf("missing exact source-only original root disposition for private construction candidates")}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 // Reuse the already checked same-source direct function-value and
 // closure-in-root registration classifier; never widen it here.
 deferred,err:=typedIRArchivedOwnedDeferredStartupCallables(source);if err!=nil{return nil,err}
 out:=&typedIROwnedArchivedPrivateInitEffectObservation{Status:"checked_private_source_construction_candidates_no_effect_ownership_or_execution_authority"}
 for _,row:=range plan.AllOriginalRootRows{
  if row.SelectedForObservation||row.Source.Kind!="variable_initializer"||row.SourceFact!="unresolved_source_root_effect"{continue}
  root:=row.root
  selected,e:=plan.checkedInitializer(root.pkg,row.Source.Ordinal,root.initializer)
  if e!=nil||selected{return nil,fmt.Errorf("different exact current private initializer candidate root")}
  fact,e:=typedIROwnedArchivedPrivateInitExpression(source,root,deferred)
  if e!=nil{out.Refusals=append(out.Refusals,struct{Root typedIROwnedArchivedRetainedRootRequest `json:"source"`;Detail string `json:"detail"`}{row.Source,e.Error()})}else{out.Candidates=append(out.Candidates,*fact)}
 }
 if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 return out,nil
}

// Distinct exported spelling candidate. The bounded executable is
// not a public Go package API. Only a separate actual source/IR observer
// and explicit hand/runtime ownership proof may use this source fact.
// Existing private source facts and contract identities are unchanged.
func typedIROwnedArchivedUnenteredExportedInitializerEffectsFor(source *IRProgram,plan *typedIROwnedArchivedStartupDispositionPlan)(*typedIROwnedArchivedPrivateInitEffectObservation,error){
 if source==nil||plan==nil||plan.program!=source||plan.selection==nil||plan.executionReady||plan.ExecutionAuthority||plan.OmissionAuthority||
 len(plan.AllOriginalRootRows)!=plan.InitializerCount+plan.ExplicitCount{return nil,fmt.Errorf("missing exact source-only original root disposition for unentered exported construction candidates")}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 deferred,err:=typedIRArchivedOwnedDeferredStartupCallables(source);if err!=nil{return nil,err}
 out:=&typedIROwnedArchivedPrivateInitEffectObservation{Status:"checked_exported_source_spelling_construction_candidates_no_effect_ownership_or_execution_authority"}
 for _,row:=range plan.AllOriginalRootRows{
  if row.SelectedForObservation||row.Source.Kind!="variable_initializer"||row.SourceFact!="unresolved_source_root_effect"{continue}
  root:=row.root
  if root.initializer==nil||len(root.initializer.Lhs)!=1||root.initializer.Lhs[0]==nil||!root.initializer.Lhs[0].Exported(){continue}
  selected,e:=plan.checkedInitializer(root.pkg,row.Source.Ordinal,root.initializer)
  if e!=nil||selected{return nil,fmt.Errorf("different exact current exported initializer candidate root")}
  fact,e:=typedIROwnedArchivedInitializerExpressionForScope(source,root,deferred,true)
  if e!=nil{out.Refusals=append(out.Refusals,struct{Root typedIROwnedArchivedRetainedRootRequest `json:"source"`;Detail string `json:"detail"`}{row.Source,e.Error()})}else{out.Candidates=append(out.Candidates,*fact)}
 }
 if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 return out,nil
}
func typedIROwnedArchivedPrivateInitExpression(source *IRProgram,root typedIROwnedArchivedRetainedRoot,deferred *typedIRArchivedOwnedDeferredCallablePlan)(*typedIROwnedArchivedPrivateInitEffectFact,error){
 return typedIROwnedArchivedInitializerExpressionForScope(source,root,deferred,false)
}
func typedIROwnedArchivedInitializerExpressionForScope(source *IRProgram,root typedIROwnedArchivedRetainedRoot,deferred *typedIRArchivedOwnedDeferredCallablePlan,exportedSpelling bool)(*typedIROwnedArchivedPrivateInitEffectFact,error){
 fail:=func(detail string)(*typedIROwnedArchivedPrivateInitEffectFact,error){return nil,fmt.Errorf("unproved private original startup value construction: %s",detail)}
 pkg,init:=root.pkg,root.initializer
 if source==nil||source.GoSizes==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||init==nil||init.Rhs==nil||len(init.Lhs)!=1||
 root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||root.Request.Ordinal>=len(pkg.Info.InitOrder)||
 pkg.Info.InitOrder[root.Request.Ordinal]!=init||root.Request.Package!=pkg.Type.Path(){return fail("exact checked source root and original assignment")}
 v:=init.Lhs[0]
 if v==nil||v.Name()=="_"||v.Exported()!=exportedSpelling||v.Pkg()!=pkg.Type||v.Parent()!=pkg.Type.Scope()||typedIRArchiveDiagnosticGlobalID(v)==""{return fail("one actual private source global destination")}
 span:=source.SpanNode(init.Rhs)
 if span.File==0||int(span.File)>=len(source.Files)||source.Files[span.File].Path!=root.Request.GoFile||
 span.Start<0||span.End<=span.Start||span.End>len(source.Files[span.File].Source)||
 typedIRManualDigest(source.Files[span.File].Source)!=root.Request.GoSHA256||
 typedIRManualDigest(source.Files[span.File].Source[span.Start:span.End])!=root.Request.RootSHA256{return fail("exact original checked RHS physical bytes")}
 info:=pkg.Info
 out:=&typedIROwnedArchivedPrivateInitEffectFact{Root:root.Request,Global:typedIRArchiveDiagnosticGlobalID(v),
 Status:"checked_private_fresh_storage_and_deferred_callable_construction_source_candidate_no_ownership"}
 if exportedSpelling{out.Status="checked_exported_source_spelling_fresh_storage_and_deferred_callable_construction_candidate_no_ownership"}
 const maxNodes=16384
 const maxSlots=int64(16384)
 const maxBytes=int64(16<<20)
 concrete:=func(t types.Type)bool{
  seen:=map[types.Type]bool{};var visit func(types.Type)bool
  visit=func(t types.Type)bool{
   if t==nil{return false}
   switch x:=t.(type){case *types.Tuple:if x==nil{return true};case *types.Signature:if x==nil{return false}}
   t=types.Unalias(t);if seen[t]{return true};seen[t]=true
   switch x:=t.(type){
   case *types.TypeParam,*types.Union:return false
   case *types.Named:
    if typedIRParamLen(x.TypeParams())!=typedIRArgLen(x.TypeArgs()){return false}
    for j:=0;j<typedIRArgLen(x.TypeArgs());j++{if !visit(x.TypeArgs().At(j)){return false}}
    return visit(x.Underlying())
   case *types.Pointer:return visit(x.Elem())
   case *types.Slice:return visit(x.Elem())
   case *types.Array:return visit(x.Elem())
   case *types.Map:return visit(x.Key())&&visit(x.Elem())
   case *types.Chan:return visit(x.Elem())
   case *types.Struct:for j:=0;j<x.NumFields();j++{if !visit(x.Field(j).Type()){return false}}
   case *types.Tuple:for j:=0;j<x.Len();j++{if !visit(x.At(j).Type()){return false}}
   case *types.Signature:return typedIRParamLen(x.TypeParams())==0&&typedIRParamLen(x.RecvTypeParams())==0&&visit(x.Params())&&visit(x.Results())
   case *types.Interface:if !x.IsMethodSet(){return false};for j:=0;j<x.NumMethods();j++{if !visit(x.Method(j).Type()){return false}}
   }
   return true
  }
  return visit(t)
 }
 addStorage:=func(t types.Type,count int64,fresh bool)bool{
  if t==nil||!concrete(t)||count<0||count>maxSlots||out.BoundedSlots>maxSlots-count{return false}
  switch types.Unalias(t).(type){case *types.TypeParam,*types.Union:return false}
  size:=source.GoSizes.Sizeof(t)
  if size<0||size>maxBytes||size!=0&&count>(maxBytes-out.BoundedBytes)/size{return false}
  out.BoundedSlots+=count;out.BoundedBytes+=size*count
  if fresh{out.FreshAllocations++;out.AllocationRuntimeEffectsUnresolved=true}
  return true
 }
 intConst:=func(e ast.Expr)(int64,bool){
  tv,ok:=info.Types[e];if !ok||tv.Value==nil{return 0,false}
  n,ok:=constant.Int64Val(constant.ToInt(tv.Value));return n,ok&&n>=0&&n<=maxSlots
 }
 nilUse:=func(e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup("nil")}
 nilable:=func(t types.Type)bool{
  if t==nil{return false}
  switch types.Unalias(t).Underlying().(type){case *types.Pointer,*types.Map,*types.Slice,*types.Chan,*types.Signature,*types.Interface:return true}
  return false
 }
 scalarConstant:=func(e ast.Expr)bool{
  tv,ok:=info.Types[e];if !ok||tv.Value==nil||tv.Value.Kind()==constant.Unknown||tv.Type==nil{return false}
  basic,ok:=types.Unalias(tv.Type).Underlying().(*types.Basic);return ok&&basic.Info()&types.IsConstType!=0
 }
 addDeferred:=func(node ast.Node,receipt typedIRArchivedOwnedDeferredCallableReceipt)bool{
  operand:=source.SpanNode(node)
  if operand.File!=span.File||operand.Start<0||operand.Start<span.Start||operand.End>span.End||operand.End<=operand.Start||
   operand.Start!=receipt.OperandStart||operand.End!=receipt.OperandEnd||
   typedIRManualDigest(source.Files[operand.File].Source[operand.Start:operand.End])!=receipt.OperandSHA256||
   receipt.Root.Owner!=root.Request.Owner||receipt.Global.ID!=out.Global{return false}
  out.DeferredSites=append(out.DeferredSites,receipt);out.DeferredCallableValues++;out.DeferredInvocationUnresolved=true
  return true
 }
 var walk func(ast.Expr,types.Type)bool
 walk=func(raw ast.Expr,want types.Type)bool{
  if raw==nil||want==nil||out.ExpressionNodes>=maxNodes{return false}
  out.ExpressionNodes++;e:=ast.Unparen(raw)
  actual:=info.TypeOf(e);if actual==nil||!types.AssignableTo(actual,want){return false}
  if scalarConstant(e){
   // Checker-constant means Go evaluates no runtime operand. A
   // constant conversion is admitted only with an actual checked
   // source type; no nonconstant call is substituted.
   if call,ok:=e.(*ast.CallExpr);ok{
    tv,ok:=info.Types[call.Fun];return ok&&tv.IsType()&&len(call.Args)==1&&scalarConstant(call.Args[0])
   }
   return true
  }
  if nilUse(e){return nilable(want)}
  switch x:=e.(type){
  case *ast.Ident:
   fn,ok:=info.Uses[x].(*types.Func)
   if !ok||fn==nil||fn.Origin()!=fn||deferred==nil||!deferred.matchFunctionValueInRoot(fn,x,init.Rhs){return false}
   sig,ok:=fn.Type().(*types.Signature);if !ok||sig.Recv()!=nil{return false}
   binding:=deferred.functions[x];return addDeferred(x,binding.receipt)
  case *ast.FuncLit:
   if deferred==nil||!deferred.matchClosureInRoot(x,init.Rhs){return false}
   binding:=deferred.closures[x];return addDeferred(x,binding.receipt)
  case *ast.UnaryExpr:
   if x.Op!=token.AND{return false}
   lit,ok:=ast.Unparen(x.X).(*ast.CompositeLit);if !ok{return false}
   ptr,ok:=types.Unalias(actual).(*types.Pointer);if !ok||!types.Identical(info.TypeOf(lit),ptr.Elem())||!addStorage(ptr.Elem(),1,true){return false}
   return walk(lit,ptr.Elem())
  case *ast.CallExpr:
   if len(x.Args)==1&&nilUse(x.Args[0]){
    fun,ok:=info.Types[x.Fun];return ok&&fun.IsType()&&nilable(actual)
   }
   // An actual checked conversion from a compile-time string
   // constant to []byte constructs only a fresh bounded byte carrier.
   // String constants carry their exact byte values; this is not a
   // Unicode conversion or a general user call.
   if len(x.Args)==1&&!x.Ellipsis.IsValid(){
    fun,ok:=info.Types[x.Fun];argument:=info.Types[x.Args[0]]
    if ok&&fun.IsType()&&types.Identical(fun.Type,actual)&&argument.Value!=nil&&argument.Value.Kind()==constant.String{
     if t,ok:=types.Unalias(actual).Underlying().(*types.Slice);ok&&types.Identical(t.Elem(),types.Typ[types.Uint8]){
      return addStorage(t.Elem(),int64(len(constant.StringVal(argument.Value))),true)
     }
    }
   }
   id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if !ok{return false}
   obj:=info.Uses[id]
   if obj==types.Universe.Lookup("new"){
    if len(x.Args)!=1||x.Ellipsis.IsValid(){return false}
    tv,ok:=info.Types[x.Args[0]];ptr,ok2:=types.Unalias(actual).(*types.Pointer)
    return ok&&tv.IsType()&&ok2&&types.Identical(tv.Type,ptr.Elem())&&addStorage(ptr.Elem(),1,true)
   }
   if obj!=types.Universe.Lookup("make")||len(x.Args)==0||x.Ellipsis.IsValid(){return false}
   tv,ok:=info.Types[x.Args[0]];if !ok||!tv.IsType()||!types.Identical(tv.Type,actual){return false}
   switch t:=types.Unalias(actual).Underlying().(type){
   case *types.Slice:
    if len(x.Args)<2||len(x.Args)>3{return false}
    n,ok:=intConst(x.Args[1]);if !ok{return false}
    cap:=n;if len(x.Args)==3{cap,ok=intConst(x.Args[2]);if !ok||cap<n{return false}}
    return addStorage(t.Elem(),cap,true)
   case *types.Map:
    if len(x.Args)>2{return false}
    var hint int64
    if len(x.Args)==2{var ok bool;hint,ok=intConst(x.Args[1]);if !ok{return false}}
    // Map allocation and runtime hashing/seed effects are NOT
    // discharged by this private source construction shape.
    return addStorage(t.Key(),hint,true)&&addStorage(t.Elem(),hint,false)
   }
   return false
  case *ast.CompositeLit:
   switch t:=types.Unalias(actual).Underlying().(type){
   case *types.Struct:
    if !addStorage(actual,1,false){return false}
    seen:=map[int]bool{}
    keyed:=false
    for j,raw:=range x.Elts{
     val:=raw;index:=j
     if pair,ok:=raw.(*ast.KeyValueExpr);ok{
      keyed=true;key,ok:=pair.Key.(*ast.Ident);if !ok{return false}
      field,ok:=info.Uses[key].(*types.Var);if !ok{return false}
      index=-1;for k:=0;k<t.NumFields();k++{if t.Field(k)==field{index=k;break}}
      val=pair.Value
     }else if keyed{return false}
     if index<0||index>=t.NumFields()||seen[index]||!walk(val,t.Field(index).Type()){return false};seen[index]=true
    }
    // Unmentioned source fields use actual Go zero initialization;
    // no opaque runtime constructor is inferred for them.
    return !(!keyed&&len(x.Elts)!=0&&len(x.Elts)!=t.NumFields())
   case *types.Array,*types.Slice:
    var elem types.Type;limit:=int64(-1);fresh:=false
    switch a:=t.(type){case *types.Array:elem=a.Elem();limit=a.Len();case *types.Slice:elem=a.Elem();fresh=true}
    next,extent:=int64(0),int64(0);seen:=map[int64]bool{}
    for _,raw:=range x.Elts{
     val:=raw;index:=next
     if pair,ok:=raw.(*ast.KeyValueExpr);ok{var good bool;index,good=intConst(pair.Key);if !good{return false};val=pair.Value}
     if index<0||index>=maxSlots||limit>=0&&index>=limit||seen[index]||!walk(val,elem){return false}
     seen[index]=true;next=index+1;if next>extent{extent=next}
    }
    if limit>=0{extent=limit};return addStorage(elem,extent,fresh)
   case *types.Map:
    basic,ok:=types.Unalias(t.Key()).Underlying().(*types.Basic);if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{return false}
    if !addStorage(t.Key(),int64(len(x.Elts)),true)||!addStorage(t.Elem(),int64(len(x.Elts)),false){return false}
    for _,raw:=range x.Elts{pair,ok:=raw.(*ast.KeyValueExpr);if !ok||!scalarConstant(pair.Key)||!walk(pair.Key,t.Key())||!walk(pair.Value,t.Elem()){return false}}
    return true
   }
  }
  return false
 }
 if !walk(init.Rhs,v.Type()){return fail("RHS is not exact bounded private zero/constant/fresh storage or checked deferred callable construction")}
 if out.FreshAllocations==0&&out.DeferredCallableValues==0{return fail("not a distinct fresh storage or deferred callable source effect")}
 return out,nil
}
