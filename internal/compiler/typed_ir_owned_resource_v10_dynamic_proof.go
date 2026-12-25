package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
 "sort"
)

type typedIROwnedV10DynamicSite struct{
 File string `json:"go_file"`
 Span IRSpan `json:"source"`
 SHA256 string `json:"source_sha256"`
 Declaration string `json:"target_declaration"`
 Caller IRInstanceID `json:"caller_instance"`
 Block IRBlockID `json:"block"`
 Index int `json:"instruction"`
 Method typedIRMethodID `json:"method"`
 Symbol IRSymbolID `json:"target_symbol"`
 call *ast.CallExpr
 function *IRFunction
}
type typedIROwnedV10AssertionSite struct{
 File string `json:"go_file"`
 Span IRSpan `json:"source"`
 SHA256 string `json:"source_sha256"`
 Caller IRInstanceID `json:"caller_instance"`
 Block IRBlockID `json:"block"`
 Index int `json:"instruction"`
}
type typedIROwnedV10DynamicMethod struct{
 Declaration string `json:"declaration"`
 Method typedIRMethodID `json:"method"`
 Symbol IRSymbolID `json:"symbol"`
 Instance IRInstanceID `json:"instance"`
 op *typedIROwnedV7Operation
 selection *types.Selection
}
type typedIROwnedV10DynamicProof struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 planner *typedIRInterfacePlanner
 box *typedIRInterfaceBox
 childID IRTypeID
 methods map[*types.Selection]typedIROwnedV10DynamicMethod
 byID map[typedIRMethodID]typedIROwnedV10DynamicMethod
 sites []typedIROwnedV10DynamicSite
 assertions []typedIROwnedV10AssertionSite
}

func (in *typedIROwnedV7Input) derivedMissingDirect(own *typedIRManualBinding)bool{
 return in!=nil&&in.manifest.Schema==typedIROwnedV10Schema&&in.derived!=nil&&in.program!=nil&&own!=nil&&own.decl!=nil&&
 own.function!=nil&&own.decl.lifecycle!=nil&&own.decl.lifecycle.contract.Owner==in.derived.child&&
 own.decl.receiver==in.derived.child&&in.byOrigin[own.decl.origin]==own.decl.lifecycle&&own.decl.lifecycle!=in.derived.generated
}

func (proof *typedIROwnedV10DynamicProof) selectedMethod(sel *types.Selection,fn *types.Func,symbol IRSymbolID)bool{
 if proof==nil||sel==nil||fn==nil||symbol==0{return false}
 m,ok:=proof.methods[sel]
 return ok&&m.op!=nil&&m.op.contract.Origin==fn&&m.Symbol==symbol&&m.selection==sel
}

// Register the actual concrete Go pointer box only at the retained
// explicit derive manual invocation in the current provisional inventory.
// No independently forged IR operation or alternate source interface.
func (in *typedIROwnedV7Input) derivedInventoryBox(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)(*typedIRInterfaceBox,error){
 if in==nil||in.manifest.Schema!=typedIROwnedV10Schema{return nil,nil}
 fail:=func()(*typedIRInterfaceBox,error){return nil,fmt.Errorf("different actual owned-derived interface inventory source")}
 if in.program!=p||p.ownedV7!=in||in.derived==nil||q==nil||q.program!=p||q.familyBindings==nil||f==nil{return fail()}
 own:=p.manualBodies[f.Symbol]
 if own==nil||own.decl==nil||own.decl.lifecycle==nil{return fail()}
 if own.decl.lifecycle!=in.derived.derive{return nil,nil}
 if own.function!=f||own.bindings!=q.familyBindings||i.Op!=IRManualInvoke||
 i.Symbol!=f.Symbol||i.Instance!=f.Instance||len(i.Results)!=2||len(own.results)!=2||len(i.Inputs)==0{return fail()}
 if err:=verifyTypedIRManualBody(p,f);err!=nil{return nil,err}
 got,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
 if !types.Identical(got,in.derived.target)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,own.results[0]),in.derived.target)||
 !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,own.receiver),types.NewPointer(in.owner)){return fail()}
 return q.Box(types.NewPointer(in.derived.child),in.derived.target)
}

func (in *typedIROwnedV7Input) verifyDerivedDynamicScope(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIROwnedV10DynamicProof,error){
 fail:=func(reason string)(*typedIROwnedV10DynamicProof,error){return nil,fmt.Errorf("unproved actual derived interface dispatch: %s",reason)}
 if in==nil||p==nil||in.program!=p||p.ownedV7!=in||in.derived==nil||in.manifest.Schema!=typedIROwnedV10Schema||
 b==nil||b.Program!=p||b.Graph==nil||q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending{return fail("actual final checked graph")}
 plan:=in.derived;childPtr:=types.NewPointer(plan.child)
 var box *typedIRInterfaceBox
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRManualInvoke{continue}
  own:=p.manualBodies[f.Symbol]
  if own!=nil&&own.decl!=nil&&own.decl.lifecycle==plan.derive{
   if box!=nil{return fail("duplicate actual derive wrapper")}
   priorBox:=IRTypeID(0)
   for _,d:=range q.dynamic{if d!=nil&&types.Identical(d.Go,childPtr){if priorBox!=0||!q.boxed[d.ID]{return fail("missing prior derived concrete box inventory")};priorBox=d.ID}}
   if priorBox==0{return fail("missing prior derive inventory")}
   beforeTypes,beforeMethods,beforeDynamic:=len(p.Types),len(q.methods),len(q.dynamic)
   got,err:=in.derivedInventoryBox(p,q,f,i);if err!=nil{return nil,err}
   if got==nil||got.Dynamic==nil||got.Dynamic.ID!=priorBox||len(p.Types)!=beforeTypes||len(q.methods)!=beforeMethods||len(q.dynamic)!=beforeDynamic{return fail("derive box absent from actual sealed interface inventory")}
   box=got
  }
 }}}
 if box==nil||box.Dynamic==nil||box.Nil||box.ReuseDynamic||!types.Identical(box.Source,childPtr)||!types.Identical(box.Target,plan.target)||
 !q.boxed[box.Dynamic.ID]||q.fmtNestedMethods[box.Dynamic.ID]!=0||q.fmtNestedRoots[box.Dynamic.ID]||
 len(box.Required)!=plan.derive.contract.Interface.NumMethods()||len(box.Dynamic.Methods)!=len(box.Required){return fail("actual exact child pointer method roster")}
 proof:=&typedIROwnedV10DynamicProof{program:p,bindings:b,planner:q,box:box,childID:box.Dynamic.ID,
 methods:map[*types.Selection]typedIROwnedV10DynamicMethod{},byID:map[typedIRMethodID]typedIROwnedV10DynamicMethod{},sites:[]typedIROwnedV10DynamicSite{},assertions:[]typedIROwnedV10AssertionSite{}}
 for _,m:=range box.Dynamic.Methods{
  if m.Method==nil||m.Selection==nil||m.Selection.Obj()!=m.Method||len(m.Selection.Index())!=1||
  !types.Identical(m.Selection.Recv(),childPtr)||!q.demanded[m.ID]||proof.byID[m.ID].Symbol!=0{return fail("actual demanded concrete child method")}
  op:=in.byOrigin[m.Method.Origin()];sym:=q.methodSymbols[m.Selection]
  if op==nil||op.contract.Owner!=plan.child||sym==0||sym>=IRSymbolID(len(p.Symbols))||p.Symbols[sym].Object!=op.contract.Origin{return fail("actual original child method symbol")}
  fn:=p.Function(sym)
  if fn==nil||fn.Receiver==0||int(fn.Receiver)>=len(p.Symbols)||fn.Instance==0||b.Graph.Instance(fn.Instance)==nil||b.Graph.Instance(fn.Instance).Origin!=op.contract.Origin||
  !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[fn.Receiver].Type),childPtr){return fail("actual reached selected method instance")}
  if op==plan.generated{
   if fn.ManualAdapter!=0||p.manualBodies[sym]!=nil{return fail("actual generated child method replaced by hand")}
  }else{
   own:=p.manualBodies[sym]
   if own==nil||own.function!=fn||own.bindings!=b||own.decl.lifecycle!=op{return fail("actual selected child hand wrapper")}
  }
  row:=typedIROwnedV10DynamicMethod{op.contract.Declaration.ID,m.ID,sym,fn.Instance,op,m.Selection}
  proof.methods[m.Selection]=row;proof.byID[m.ID]=row
 }
 for _,id:=range box.Required{if proof.byID[id].Symbol==0{return fail("missing exact original derived member")}}
 // Source-call census: original complete local interface uses in all
 // selected source frames, no dormant source sites fabricated as reached.
 expected:=map[IRSpan]*ast.CallExpr{}
 assertions:=map[IRSpan]*ast.TypeAssertExpr{}
 duplicate:=false
 for _,file:=range p.Files[1:]{
  pkg:=p.SourcePackage(file.Package);if pkg==nil||pkg.Info==nil||file.AST==nil{return fail("actual selected source")}
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if n==nil{return false}
   if d,ok:=n.(*ast.FuncDecl);ok{
    if op:=in.byOrigin[func()*types.Func{f,_:=pkg.Info.Defs[d.Name].(*types.Func);return f}()];op!=nil&&op!=plan.generated{return false}
   }
   if a,ok:=n.(*ast.TypeAssertExpr);ok&&types.Identical(pkg.Info.TypeOf(a.X),plan.target){
    span:=p.SpanNode(a);if assertions[span]!=nil{duplicate=true}else{assertions[span]=a}
   }
   call,ok:=n.(*ast.CallExpr);if !ok{return true}
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
   row:=pkg.Info.Selections[sel];if row==nil||!types.Identical(row.Recv(),plan.target){return true}
   span:=p.SpanNode(call);if expected[span]!=nil{duplicate=true}else{expected[span]=call}
   return true
  })
 }
 if duplicate||len(expected)==0{return fail("missing actual original dynamic call sites")}
 seen:=map[IRSpan]bool{};seenAssertions:=map[IRSpan]bool{};reached:=map[typedIRMethodID]bool{}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  switch i.Op{
  case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRMakeClosure:return fail("unexpected concurrent/deferred/closure operation in derived profile")
  case IRBox,IRTypeAssert,IRMethodRef,IRCallInterface:
  default:continue
  }
  if len(i.Inputs)==0{continue}
  receiver,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
  if i.Op==IRBox||i.Op==IRTypeAssert{
   to:=typedIRMethodSiteType(p,i.Type)
   if i.Op==IRBox&&(types.Identical(receiver,childPtr)||types.Identical(receiver,types.NewPointer(in.owner))){return fail("unexpected additional concrete resource box")}
   if i.Op==IRBox&&types.Identical(receiver,plan.target)&&!types.Identical(to,plan.target){return fail("unexpected widening of child interface")}
   if i.Op==IRTypeAssert&&types.Identical(to,types.NewPointer(in.owner)){return fail("unexpected parent pointer assertion")}
   if i.Op==IRTypeAssert&&types.Identical(receiver,plan.target)&&!types.Identical(to,childPtr){return fail("unexpected alternate child assertion")}
   if i.Op==IRBox&&types.Identical(to,plan.target)&&!types.Identical(receiver,plan.target)&&!types.Identical(receiver,types.Typ[types.UntypedNil]){return fail("unexpected alternate child interface value")}
   if i.Op==IRTypeAssert&&types.Identical(to,childPtr){
    original:=assertions[i.Span]
    if !types.Identical(receiver,plan.target)||len(i.Results)!=2||original==nil||seenAssertions[i.Span]{return fail("unexpected child pointer assertion")}
    pkg,frame:=typedIRMethodSiteSourceOwner(b,f,original)
    if pkg==nil||frame==nil||frame!=b.Graph.Instance(f.Instance)||!types.Identical(pkg.Info.TypeOf(original.X),plan.target)||!types.Identical(pkg.Info.TypeOf(original.Type),childPtr){return fail("different actual original child assertion")}
    sha,err:=typedIRManualMaintenanceRegionSHA(p,i.Span.File,original);if err!=nil{return nil,err}
    proof.assertions=append(proof.assertions,typedIROwnedV10AssertionSite{p.Files[i.Span.File].Path,i.Span,sha,f.Instance,block.ID,j})
    seenAssertions[i.Span]=true
    value:=i.Results[0]
    for _,place:=range f.Places[1:]{if place.Base==value||place.Index==value{return fail("concrete assertion result escapes")}}
    for _,bb:=range f.Blocks[1:]{
     for _,op:=range bb.Instrs{if op.Callee==value{return fail("concrete assertion result used")};for _,input:=range op.Inputs{if input==value{return fail("concrete assertion result used")}}}
     for _,input:=range bb.Term.Inputs{if input==value{return fail("concrete assertion result returned")}}
    }
   }
  }
  if !types.Identical(receiver,plan.target){continue}
  if i.Op==IRMethodRef{return fail("unexpected retained child interface method value")}
  if i.Op!=IRCallInterface{continue}
  call:=expected[i.Span]
  if call==nil||seen[i.Span]||f.ManualAdapter!=0||f.InitOwner||f.Closure!=0||i.Receiver!=IRReceiverInterface||i.Callee!=0||
  i.Instance!=0||i.Closure!=0||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0{return fail("different actual direct original child interface site")}
  pkg,frame:=typedIRMethodSiteSourceOwner(b,f,call)
  selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
  if pkg==nil||frame==nil||frame!=b.Graph.Instance(f.Instance)||selector==nil{return fail("actual checked dynamic source owner")}
  sel:=pkg.Info.Selections[selector]
  method,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return nil,err}
  if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=method||!types.Identical(sel.Recv(),plan.target){return fail("same original checked interface method")}
  ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
  if !ok||!ref.DynamicInterface||ref.Selection!=sel||ref.Origin!=method||ref.ReceiverBase!=selector.X||ref.Signature==nil{return fail("actual checked graph interface callable")}
  beforeTypes,beforeMethods:=len(p.Types),len(q.methods)
  invocation,err:=q.MethodFor(receiver,method);if err!=nil{return nil,err}
  if len(p.Types)!=beforeTypes||len(q.methods)!=beforeMethods||invocation==nil{return fail("different sealed interface method identity")}
  target:=proof.byID[invocation.Method]
  if target.Symbol==0||len(i.Inputs)!=invocation.Signature.Params().Len()+1||len(i.Results)!=invocation.Signature.Results().Len()||
  !types.Identical(ref.Signature,invocation.Signature)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),invocation.Signature){return fail("actual dynamic ABI signature")}
  for k,v:=range i.Inputs[1:]{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),invocation.Signature.Params().At(k).Type()){return fail("actual dynamic argument")}}
  for k,v:=range i.Results{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),invocation.Signature.Results().At(k).Type()){return fail("actual dynamic result")}}
  sha,err:=typedIRManualMaintenanceRegionSHA(p,i.Span.File,call);if err!=nil{return nil,err}
  proof.sites=append(proof.sites,typedIROwnedV10DynamicSite{p.Files[i.Span.File].Path,i.Span,sha,target.Declaration,f.Instance,block.ID,j,invocation.Method,target.Symbol,call,f})
  seen[i.Span]=true;reached[invocation.Method]=true
 }}}
 if len(seen)!=len(expected)||len(seenAssertions)!=len(assertions)||len(reached)!=len(box.Required){return fail("incomplete actual original dynamic source and reached method census")}
 sort.Slice(proof.sites,func(i,j int)bool{a,z:=proof.sites[i],proof.sites[j];if a.File!=z.File{return a.File<z.File};return a.Span.Start<z.Span.Start})
 sort.Slice(proof.assertions,func(i,j int)bool{a,z:=proof.assertions[i],proof.assertions[j];if a.File!=z.File{return a.File<z.File};return a.Span.Start<z.Span.Start})
 if plan.dynamic!=nil&&!reflect.DeepEqual(plan.dynamic,proof){return fail("different retained final dynamic dispatch receipt")}
 plan.dynamic=proof
 return proof,nil
}
