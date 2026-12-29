package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "slices"
)

// Exact finite known-concrete assertion method-set mismatch. This
// primitive authenticates the checked type/key relationship only;
// it cannot on its own grant a data frame, source trap, or recovery.
type typedIRRecoverMissingMethod struct{
 concrete,source,target types.Type
 concreteKey IRTypeID
 sourceKey,targetKey typedIRMethodID
 sourceMethod,targetMethod,concreteMethod *types.Func
 missing string
 concreteName,targetName string
}
func typedIRRecoverKnownMissingMethod(p *IRProgram,q *typedIRInterfacePlanner,pkg *Package,concrete,source,target types.Type)(typedIRRecoverMissingMethod,bool){
 bad:=typedIRRecoverMissingMethod{}
 if p==nil||q==nil||q.program!=p||q.inventoryPending||pkg==nil||pkg.Type==nil||concrete==nil||source==nil||target==nil{return bad,false}
 pointer,ok:=types.Unalias(concrete).(*types.Pointer)
 if !ok{return bad,false}
 n,ok:=types.Unalias(pointer.Elem()).(*types.Named)
 if !ok||n.Obj()==nil||n.Obj().Pkg()!=pkg.Type||n.Origin()!=n||n.TypeArgs().Len()!=0||n.TypeParams().Len()!=0{return bad,false}
 if _,ok:=n.Underlying().(*types.Struct);!ok{return bad,false}
 namedInterface:=func(t types.Type)(*types.Named,*types.Interface,bool){
  x,ok:=types.Unalias(t).(*types.Named)
  if !ok||x.Obj()==nil||x.Obj().Pkg()!=pkg.Type||x.Origin()!=x||x.TypeArgs().Len()!=0||x.TypeParams().Len()!=0{return nil,nil,false}
  i,ok:=typedIRRuntimeInterface(x)
  if !ok||i.NumMethods()!=1{return nil,nil,false};return x,i,true
 }
 _,from,ok:=namedInterface(source)
 if !ok{return bad,false}
 toNamed,to,ok:=namedInterface(target)
 if !ok||!types.AssignableTo(concrete,source)||!types.AssertableTo(from,target)||types.Implements(concrete,to){return bad,false}
 fromMethod,toMethod:=from.Method(0),to.Method(0)
 if !ast.IsExported(fromMethod.Name())||fromMethod.Name()!=toMethod.Name(){return bad,false}
 missing,wrongType:=types.MissingMethod(concrete,to,true)
 if !wrongType||missing!=toMethod{return bad,false}
 actual:=types.NewMethodSet(concrete).Lookup(fromMethod.Pkg(),fromMethod.Name())
 if actual==nil||actual.Kind()!=types.MethodVal||len(actual.Index())!=1{return bad,false}
 actualMethod,ok:=actual.Obj().(*types.Func)
 if !ok||actualMethod==nil||actualMethod.Origin()!=actualMethod{return bad,false}
 a,b:=typedIRSignatureWithoutReceiver(actualMethod.Type()),typedIRSignatureWithoutReceiver(toMethod.Type())
 c:=typedIRSignatureWithoutReceiver(fromMethod.Type())
 if a==nil||b==nil||c==nil||a.Params().Len()!=0||b.Params().Len()!=0||a.Results().Len()!=1||b.Results().Len()!=1||
    !typedIRRecoverScalar(a.Results().At(0).Type())||!typedIRRecoverScalar(b.Results().At(0).Type())||
    !types.Identical(a,c)||types.Identical(a,b){return bad,false}
 // Join immutable existing checked dynamic/method identity rows. No
 // new type interning or method key is allowed during revalidation.
 var dynamic *typedIRDynamicType
 for _,row:=range q.dynamic{
  if row!=nil&&types.Identical(row.Go,concrete){if dynamic!=nil{return bad,false};dynamic=row}
 }
 if dynamic==nil||dynamic.ID==0||int(dynamic.ID)>=len(p.Types)||!types.Identical(p.Types[dynamic.ID].Go,concrete)||!q.boxed[dynamic.ID]{return bad,false}
 keyFor:=func(method *types.Func,sig *types.Signature)(typedIRMethodID,bool){
  var found typedIRMethodID
  for _,row:=range q.methods{
   if row.IDName==types.Id(method.Pkg(),method.Name())&&types.Identical(row.Signature,sig){
    if found!=0||row.ID==0||row.SignatureID==0||int(row.SignatureID)>=len(p.Types)||!types.Identical(p.Types[row.SignatureID].Go,sig){return 0,false};found=row.ID
   }
  }
  return found,found!=0
 }
 fromID,ok:=keyFor(fromMethod,c);if !ok{return bad,false}
 toID,ok:=keyFor(toMethod,b);if !ok||fromID==toID{return bad,false}
 actualID,ok:=keyFor(actualMethod,a);if !ok||actualID!=fromID{return bad,false}
 count:=0
 for _,m:=range dynamic.Methods{
  if m.ID==toID{return bad,false}
  if m.ID==fromID{
   if m.Method!=actualMethod||!types.Identical(m.Signature,a)||!types.Identical(m.Receiver,concrete)||!slices.Equal(m.Index,actual.Index()){return bad,false};count++
  }
 }
 if count!=1{return bad,false}
 concreteName,ok:=typedIRFmtTypeSpelling(concrete)
 if !ok||concreteName!="*"+pkg.Type.Name()+"."+n.Obj().Name(){return bad,false}
 targetName,ok:=typedIRFmtTypeSpelling(target)
 if !ok||targetName!=pkg.Type.Name()+"."+toNamed.Obj().Name(){return bad,false}
 return typedIRRecoverMissingMethod{concrete,source,target,dynamic.ID,fromID,toID,fromMethod,toMethod,actualMethod,toMethod.Name(),concreteName,targetName},true
}

// Complete finite ordinary source and physical proof for one known
// failing single-result assertion on a checked nonempty interface.
// The existing runtime and ordinary emitter still own all data layout.
func typedIRRecoverKnownMissingMethodFrame(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(*typedIRRecoverInterfaceFrame,bool){
 fail:=func()(*typedIRRecoverInterfaceFrame,bool){return nil,false}
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
    !typedIRRecoverFormalFrame(f)||p.Function(f.Symbol)!=f||len(f.Params)!=0||len(f.Results)!=0||
    len(f.Body.List)!=4||len(f.Blocks)!=2||f.Entry!=1||f.Blocks[1].ID!=1||
    len(f.Locals)!=2||len(f.Values)!=8{return fail()}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil{return fail()}
 block:=f.Blocks[1]
 if block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=0||len(block.Term.Targets)!=0||len(block.Instrs)!=13{return fail()}
 out:=&typedIRRecoverInterfaceFrame{owner:f,locals:map[IRSymbolID]bool{},values:map[IRValueID]bool{},indexed:map[IRPlaceID]IRPlace{},
    operations:map[typedIRRecoverSite]IRInstr{},traps:map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap{}}
 typ:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 type local struct{object *types.Var;slot IRSymbolID;source *ast.ValueSpec;ident *ast.Ident}
 var ptr,iface local
 usedPlaces:=map[IRPlaceID]bool{}
 usedValues:=map[IRValueID]bool{}
 slots:=map[IRSymbolID]bool{}
 value:=func(id IRValueID,want types.Type,span IRSpan)bool{
  if id==0||int(id)>=len(f.Values)||usedValues[id]{return false}
  row:=f.Values[id]
  if row.ID!=id||row.Span!=span||!same(typ(row.Type),want){return false}
  usedValues[id]=true;out.values[id]=true
  return true
 }
 place:=func(id IRPlaceID,owner local,span IRSpan)bool{
  if id==0||int(id)>=len(f.Places)||usedPlaces[id]{return false}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=owner.slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
     !same(typ(pl.Type),owner.object.Type())||pl.Span!=span{return false}
  usedPlaces[id]=true
  return true
 }
 pos:=0
 next:=func(op IROp,span IRSpan)(IRInstr,bool){
  if pos>=len(block.Instrs){return IRInstr{},false}
  i:=block.Instrs[pos]
  if i.Op!=op||i.Span!=span||span.File==0||span.End<=span.Start||
     i.Callee!=0||i.Closure!=0||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
     (op==IRCallInterface&&i.Receiver!=IRReceiverInterface||op!=IRCallInterface&&i.Receiver!=IRReceiverNone)||
     i.Spread||i.Ellipsis||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.BoundMask!=0{return IRInstr{},false}
  out.operations[typedIRRecoverSite{f,1,pos}]=typedIRRecoverCopiedInstruction(i)
  pos++
  return i,true
 }
 // Actual lowerer declares each source var (including zero and store).
 // Its initially allocated spelling Place is not itself an evaluated use.
 declarations:=[]local{}
 for j:=0;j<2;j++{
  stmt,ok:=f.Body.List[j].(*ast.DeclStmt);if !ok{return fail()}
  gen,ok:=stmt.Decl.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR||len(gen.Specs)!=1{return fail()}
  spec,ok:=gen.Specs[0].(*ast.ValueSpec)
  if !ok||len(spec.Names)!=1||len(spec.Values)!=0||spec.Type==nil{return fail()}
  id:=spec.Names[0]
  obj,ok:=source.Info.Defs[id].(*types.Var)
  if !ok||obj==nil||obj.Pkg()!=source.Type||!same(source.Info.TypeOf(spec.Type),obj.Type()){return fail()}
  slot:=q.familyBindings.locals[f.Instance][obj]
  if slot==0||int(slot)>=len(p.Symbols)||slots[slot]{return fail()}
  row:=p.Symbols[slot]
  if row.ID!=slot||row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=f.Package||!same(typ(row.Type),obj.Type()){return fail()}
  owner:=local{obj,slot,spec,id};declarations=append(declarations,owner)
  if _,ok:=types.Unalias(obj.Type()).(*types.Pointer);ok{
   if ptr.object!=nil{return fail()};ptr=owner
  }else if _,ok:=typedIRRuntimeInterface(obj.Type());ok{
   if iface.object!=nil{return fail()};iface=owner
  }else{return fail()}
  slots[slot]=true;out.locals[slot]=true
  span:=p.SpanNode(spec)
  d,ok:=next(IRDeclare,span)
  if !ok||d.Symbol!=slot||len(d.Inputs)!=0||len(d.Results)!=0||len(d.Places)!=0||!same(typ(d.Type),obj.Type()){return fail()}
  z,ok:=next(IRZero,span)
  if !ok||z.Symbol!=0||len(z.Inputs)!=0||len(z.Results)!=1||len(z.Places)!=0||!same(typ(z.Type),obj.Type())||!value(z.Results[0],obj.Type(),span){return fail()}
  st,ok:=next(IRStore,span)
  if !ok||st.Symbol!=0||len(st.Inputs)!=1||st.Inputs[0]!=z.Results[0]||len(st.Results)!=0||len(st.Places)!=1||!place(st.Places[0],owner,span){return fail()}
 }
 if ptr.object==nil||iface.object==nil{return fail()}
 for _,slot:=range f.Locals{if !slots[slot]{return fail()}}
 for _,owner:=range declarations{
  count:=0
  for j,pl:=range f.Places[1:]{if !usedPlaces[IRPlaceID(j+1)]&&pl.Symbol==owner.slot&&pl.Span==p.SpanNode(owner.ident){
   if !place(IRPlaceID(j+1),owner,p.SpanNode(owner.ident)){return fail()};count++
  }}
  if count!=1{return fail()}
 }
 assignment,ok:=f.Body.List[2].(*ast.AssignStmt)
 if !ok||assignment.Tok!=token.ASSIGN||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1{return fail()}
 lhs,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.Ident);if !ok||source.Info.Uses[lhs]!=iface.object{return fail()}
 rhs,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.Ident);if !ok||source.Info.Uses[rhs]!=ptr.object{return fail()}
 rspan:=p.SpanNode(rhs)
 load,ok:=next(IRLoad,rspan)
 if !ok||load.Symbol!=0||len(load.Inputs)!=0||len(load.Results)!=1||len(load.Places)!=1||!place(load.Places[0],ptr,rspan)||
    !same(typ(load.Type),ptr.object.Type())||!value(load.Results[0],ptr.object.Type(),rspan){return fail()}
 aspan:=p.SpanNode(assignment)
 box,ok:=next(IRBox,aspan)
 if !ok||box.Symbol!=0||len(box.Inputs)!=1||box.Inputs[0]!=load.Results[0]||len(box.Results)!=1||len(box.Places)!=0||
    !same(typ(box.Type),iface.object.Type())||!value(box.Results[0],iface.object.Type(),aspan){return fail()}
 st,ok:=next(IRStore,aspan)
 if !ok||st.Symbol!=0||len(st.Inputs)!=1||st.Inputs[0]!=box.Results[0]||len(st.Results)!=0||len(st.Places)!=1||
    !place(st.Places[0],iface,p.SpanNode(lhs)){return fail()}

 statement,ok:=f.Body.List[3].(*ast.ExprStmt);if !ok{return fail()}
 print,ok:=ast.Unparen(statement.X).(*ast.CallExpr)
 if !ok||len(print.Args)!=1||print.Ellipsis.IsValid(){return fail()}
 printID,ok:=ast.Unparen(print.Fun).(*ast.Ident)
 if !ok||printID.Name!="print"&&printID.Name!="println"||source.Info.Uses[printID]!=types.Universe.Lookup(printID.Name){return fail()}
 invocation,ok:=ast.Unparen(print.Args[0]).(*ast.CallExpr)
 if !ok||len(invocation.Args)!=0||invocation.Ellipsis.IsValid(){return fail()}
 selector,ok:=ast.Unparen(invocation.Fun).(*ast.SelectorExpr);if !ok{return fail()}
 assertion,ok:=ast.Unparen(selector.X).(*ast.TypeAssertExpr);if !ok||assertion.Type==nil{return fail()}
 sample,ok:=ast.Unparen(assertion.X).(*ast.Ident);if !ok||source.Info.Uses[sample]!=iface.object{return fail()}
 target:=source.Info.TypeOf(assertion.Type)
 if !same(source.Info.TypeOf(assertion),target)||!source.Info.Types[ast.Unparen(assertion.Type)].IsType(){return fail()}
 proof,ok:=typedIRRecoverKnownMissingMethod(p,q,source,ptr.object.Type(),iface.object.Type(),target)
 if !ok{return fail()}
 sel:=source.Info.Selections[selector]
 if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=proof.targetMethod||!same(sel.Recv(),target){return fail()}
 sig,ok:=sel.Type().(*types.Signature)
 if !ok||sig.Params().Len()!=0||sig.Results().Len()!=1||!typedIRRecoverScalar(sig.Results().At(0).Type())||
    !same(source.Info.TypeOf(invocation),sig.Results().At(0).Type()){return fail()}
 smspan:=p.SpanNode(sample)
 load2,ok:=next(IRLoad,smspan)
 if !ok||load2.Symbol!=0||len(load2.Inputs)!=0||len(load2.Results)!=1||len(load2.Places)!=1||!place(load2.Places[0],iface,smspan)||
    !same(typ(load2.Type),iface.object.Type())||!value(load2.Results[0],iface.object.Type(),smspan){return fail()}
 tspan:=p.SpanNode(assertion)
 assertAt:=typedIRRecoverSite{f,1,pos}
 assertionOp,ok:=next(IRTypeAssert,tspan)
 if !ok||assertionOp.Symbol!=0||len(assertionOp.Inputs)!=1||assertionOp.Inputs[0]!=load2.Results[0]||len(assertionOp.Results)!=1||len(assertionOp.Places)!=0||
    !same(typ(assertionOp.Type),target)||!value(assertionOp.Results[0],target,tspan){return fail()}
 out.traps[assertAt]=&typedIRRecoverInterfaceTrap{site:assertAt,instruction:typedIRRecoverCopiedInstruction(assertionOp),
    kind:typedIRRecoverInterfaceMissingMethod,dynamic:proof.concrete,asserted:proof.target,dynamicName:proof.concreteName,assertedName:proof.targetName,missing:&proof}
 mspan:=p.SpanNode(invocation)
 method,ok:=next(IRCallInterface,mspan)
 if !ok||method.Symbol==0||int(method.Symbol)>=len(p.Symbols)||p.Symbols[method.Symbol].Object!=proof.targetMethod||
    len(method.Inputs)!=1||method.Inputs[0]!=assertionOp.Results[0]||len(method.Results)!=1||len(method.Places)!=0||
    !same(typ(method.Type),sig)||!value(method.Results[0],sig.Results().At(0).Type(),mspan){return fail()}
 pspan:=p.SpanNode(print)
 printOp,ok:=next(IRCall,pspan)
 if !ok||printOp.Symbol==0||int(printOp.Symbol)>=len(p.Symbols)||p.Symbols[printOp.Symbol].Object!=types.Universe.Lookup(printID.Name)||
    len(printOp.Inputs)!=1||printOp.Inputs[0]!=method.Results[0]||len(printOp.Results)!=0||len(printOp.Places)!=0||
    !typedIRRecoverBuiltinSource(p,f,printOp,types.Universe.Lookup(printID.Name)){return fail()}
 if pos!=len(block.Instrs)||len(usedPlaces)!=len(f.Places)-1||len(usedValues)!=len(f.Values)-1{return fail()}
 return out,true
}
