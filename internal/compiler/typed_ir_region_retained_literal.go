package compiler

import (
 "go/ast"
 "go/types"
)

// A stored capture-free literal authenticates its own source RHS and
// actual checked Graph closure. The generic immutable local-slot proof
// authenticates storage and every actual load/call; equal visible
// signatures alone do not select this original target.
func typedIRRetainedCapturefreeLiteralConstructor(x *typedIRRetainedMethodFrame,ctor IRInstr,position typedIRStaticCallablePosition,rhs ast.Expr,actual types.Type)(*IRFunction,*types.Signature,bool){
 return typedIRRetainedLiteralConstructor(x,ctor,position,rhs,actual,false)
}

// The captured mode is used only by the exact SSA direct receiver
// helper operand path. It owns the actual checked literal/body and
// visible signature, not private cell admission: the existing complete
// capture-owner receipt separately authenticates every actual cell.
func typedIRRetainedLiteralConstructor(x *typedIRRetainedMethodFrame,ctor IRInstr,position typedIRStaticCallablePosition,rhs ast.Expr,actual types.Type,captured bool)(*IRFunction,*types.Signature,bool){
 fail:=func()(*IRFunction,*types.Signature,bool){return nil,nil,false}
 if x==nil||x.index==nil{return fail()}
 ix:=x.index;b,p,f:=ix.bindings,ix.p,ix.f
 if b==nil||p==nil||f==nil||f.Closure!=0||f.InitOwner||f.Decl==nil||f.Body==nil||
    ctor.Op!=IRMakeClosure||ctor.Symbol==0||ctor.Closure==0||ctor.Instance!=f.Instance||
    len(ctor.Inputs)!=0||captured!=(len(ctor.Places)!=0)||len(ctor.Results)!=1||ctor.Callee!=0||ctor.Receiver!=IRReceiverNone||ctor.DeclaringReceiver!=0||
    len(ctor.FieldPath)!=0||ctor.Spread||ctor.Ellipsis||ctor.BoundMask!=0||len(ctor.CompositeKeys)!=0||
    ctor.Token!=0||ctor.Constant!=nil||ctor.Index!=0||len(ctor.SelectCases)!=0||ctor.SelectDefault||
    !ix.instructionAt(position,ctor){return fail()}
 expr,source,parent,ok:=ix.base.sourceLookup(ctor.Span,func(e ast.Expr)bool{return e==rhs})
 if !ok||source!=ix.base.source||source==nil||parent==nil||parent!=b.Graph.Instance(f.Instance){return fail()}
 lit,ok:=expr.(*ast.FuncLit)
 if !ok{return fail()}
 ref,ok:=b.Graph.Resolve(f.Instance,lit)
 closure:=b.Graph.Closure(ctor.Closure);target:=p.Function(ctor.Symbol)
 if !ok||ref.Kind!=typedIRClosureValue||ref.Closure!=ctor.Closure||ref.DynamicInterface||ref.Signature==nil||
    closure==nil||closure.Literal!=lit||closure.Range!=nil||closure.Parent!=0||closure.Instance!=f.Instance||
    closure.Package!=source||closure.Signature==nil||target==nil||target.Package!=f.Package||
    target.Closure!=ctor.Closure||target.Instance!=ctor.Instance||target.Receiver!=0||target.InitOwner||
    b.closures[closure.ID]!=target.Symbol||target.Body!=lit.Body||!typedIRStaticCallableFamilyBody(b,target)||
    len(target.CapturedCells)!=0||len(closure.Captures)!=len(target.Captures)||
    len(target.Captures)!=len(ctor.Places)||captured!=(len(target.Captures)!=0){return fail()}
 sig:=directFamilySignature(p,target.Signature);ctorSig:=directFamilySignature(p,ctor.Type)
 valueSig:=typedIRSignatureWithoutReceiver(typedIRMethodSiteValueType(p,f,ctor.Results[0]))
 if sig==nil||ctorSig==nil||valueSig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Results().Len()==0||
    !types.Identical(sig,ref.Signature)||!types.Identical(sig,closure.Signature)||!types.Identical(sig,ctorSig)||
    !types.Identical(sig,valueSig)||!typedIRMethodSiteIdentical(actual,sig){return fail()}
 for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{for k:=0;k<tuple.Len();k++{
  if !typedIRRegionImmediateMethodData(tuple.At(k).Type()){return fail()}
 }}
 return target,sig,true
}

// Initially the retained literal materializes its complete results, and
// each actual invocation evaluates its ordered arguments after the
// uniquely proved local callee load in one block. Reuse the same exact
// source/effect/physical producer and deferred conversion-tail custody
// as the independently checked immediate literal. The generic storage
// verifier already authenticated this call's source local object and
// sole actual callee use; this proof grants no other indirect origin.
func typedIRRetainedCapturefreeLiteralInvocation(x *typedIRRetainedMethodFrame,target *IRFunction,sig *types.Signature,sourceCall *ast.CallExpr,call IRInstr,load,invocation typedIRStaticCallablePosition)bool{
 return typedIRRetainedMaterializedInvocation(x,target,sig,sourceCall,call,load,invocation)
}

// The argument corridor is independent of how the already checked
// callable was formed. Copied bound methods use it only for their new
// materialized terminal calls; existing singleton methods keep their
// separately qualified direct invocation proof.
func typedIRRetainedMaterializedInvocation(x *typedIRRetainedMethodFrame,target *IRFunction,sig *types.Signature,sourceCall *ast.CallExpr,call IRInstr,load,invocation typedIRStaticCallablePosition)bool{
 if x==nil||x.index==nil||target==nil||sig==nil||sourceCall==nil||sig.Results().Len()==0||
    len(call.Results)!=sig.Results().Len()||len(call.Inputs)!=sig.Params().Len()||
    len(sourceCall.Args)!=sig.Params().Len()||sourceCall.Ellipsis.IsValid()||call.Ellipsis||
    load.block!=invocation.block||!x.dominates(load,invocation){return false}
 ix:=x.index;previous:=load
 var converted []IRValueID
 proof:=&typedIRExplicitReceiverStorage{b:ix.bindings,p:ix.p,f:ix.f,index:ix,source:ix.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k,arg:=range sourceCall.Args{
  proof.after=previous;proof.operandBlock=load.block
  original,ok:=proof.assignedValue(arg,ix.p.SpanNode(sourceCall),call.Inputs[k],sig.Params().At(k).Type(),invocation,0,true)
  if !ok||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,arg,original,previous,invocation){return false}
  if original!=call.Inputs[k]{converted=append(converted,call.Inputs[k])}
  previous=ix.positions[original]
 }
 return typedIRExplicitSameBlockArgumentTail(ix,previous,invocation,converted)
}
