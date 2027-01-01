package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// One independent matching ordinary incoming occurrence. This private witness
// is not installed in recovery preparation, does not admit a whole owner,
// closure, leaf roster, ordinary trap, nested consumer, or renderer.
type typedIRRecoverMixedAssignedReceipt struct {
 owner,leaf *IRFunction
 input,result IRSymbolID
 descriptor IRTypeID
 source *ast.CallExpr
 origin *ast.Ident
 binding *ast.ValueSpec
 assignment *ast.AssignStmt
 print *ast.CallExpr
 operations map[typedIRRecoverSite]IRInstr
 places map[typedIRRecoverSite]IRPlace
}

func typedIRRecoverMixedAssignedOccurrence(p *IRProgram,q *typedIRInterfacePlanner,at typedIRRecoverSite)(*typedIRRecoverMixedAssignedReceipt,bool){
 return typedIRRecoverMixedAssignedOccurrenceObserved(p,q,at,nil)
}
func typedIRRecoverMixedAssignedOccurrenceObserved(p *IRProgram,q *typedIRInterfacePlanner,at typedIRRecoverSite,observe func(string))(*typedIRRecoverMixedAssignedReceipt,bool){
 stage:="ordinary program and owner"
 fail:=func()(*typedIRRecoverMixedAssignedReceipt,bool){if observe!=nil{observe(stage)};return nil,false}
 if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||
    q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||len(p.Packages)!=2{return fail()}
 f:=at.owner;b:=q.familyBindings
 if !typedIRRecoverCapturedFormalFrame(f)||f.Symbol!=p.Entry||p.Function(f.Symbol)!=f||f.Closure!=0||f.Decl==nil||
    f.Decl.Body!=f.Body||at.block!=1||at.index<1||at.index+4>=len(f.Blocks[1].Instrs){return fail()}
 pkg:=p.SourcePackage(f.Package)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Type.Imports())!=0||len(pkg.Info.InitOrder)!=0{return fail()}
 info:=pkg.Info;ops:=f.Blocks[1].Instrs;i:=ops[at.index]
 same:=typedIRRecoverTransparentSame
 stage="current explicit source and physical signatures"
 // Guard actual signature records before the existing source/physical
 // target helper can compare typed-nil signatures.
 sourceCall:=typedIRRecoverSourceCall(p,f,i,false);if sourceCall==nil{return fail()}
 sourceIndex,ok:=ast.Unparen(sourceCall.Fun).(*ast.IndexExpr);if !ok{return fail()}
 sourceID,ok:=ast.Unparen(sourceIndex.X).(*ast.Ident);if !ok{return fail()}
 checkedInstance,ciOK:=info.Instances[sourceID]
 instanceSig,ciSigOK:=checkedInstance.Type.(*types.Signature)
 checkedFun,funOK:=info.Types[sourceIndex]
 funSig,funSigOK:=checkedFun.Type.(*types.Signature)
 physSig,physSigOK:=typedIRRecoverFormalType(p,i.Type).(*types.Signature)
 graphRef,graphOK:=b.Graph.Resolve(f.Instance,sourceCall.Fun)
 if !ciOK||!ciSigOK||instanceSig==nil||!funOK||!funSigOK||funSig==nil||
    !physSigOK||physSig==nil||!graphOK||graphRef.Signature==nil{return fail()}
 call,fnID,target,ok:=typedIRRecoverTransparentSourceCall(p,q,f,i)
 normalizedCall:=i;normalizedCall.Instance=0
 if !ok||call!=sourceCall||fnID!=sourceID||len(i.Results)!=1||len(i.Inputs)!=1||i.Op!=IRCall||i.Callee!=0||len(i.Places)!=0||target==nil||
    !typedIRRetainedPlainLocalEffect(normalizedCall)||!typedIRRecoverExactInstruction(p,at,i)||!typedIRRecoverFormalOrder(at,i){return fail()}
 stage="existing actual transparent assertion leaf"
 leaf,ok:=typedIRRecoverTransparentLeafProof(p,q,target)
 if !ok||leaf==nil||leaf.origin==nil||leaf.owner!=target||target.Package!=f.Package||target.Decl==nil{return fail()}
 // Only independently exact predeclared basic int/bool are measured
 // here; not underlying-type equality, aliases to named types, floats,
 // ordinary mismatches, implicit type args, or multi-result calls.
 if !typedIRRecoverCapturedCurrentType(leaf.result){return fail()}
 basic,ok:=types.Unalias(leaf.result).(*types.Basic)
 if !ok||basic==nil||(basic.Kind()!=types.Int&&basic.Kind()!=types.Bool){return fail()}
 want:=types.Typ[basic.Kind()]
 if !same(leaf.result,want){return fail()}
 stage="fresh source lexical origin and concrete specialization"
 indexed,ok:=ast.Unparen(call.Fun).(*ast.IndexExpr)
 if !ok||ast.Unparen(indexed.X)!=fnID||fnID.Name!=leaf.origin.Name()||
    info.Uses[fnID]!=leaf.origin||target.Decl.Name.Name!=leaf.origin.Name()||
    target.Decl.Name.Pos()!=leaf.origin.Pos()||info.Defs[target.Decl.Name]!=leaf.origin||
    leaf.origin.Pkg()!=pkg.Type||leaf.origin.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(fnID.Name)!=leaf.origin{return fail()}
 typeID,ok:=ast.Unparen(indexed.Index).(*ast.Ident)
 if !ok||typeID.Name!=want.Name()||info.Uses[typeID]!=types.Universe.Lookup(want.Name()){return fail()}
 tv,has:=info.Types[typeID]
 if !has||!tv.IsType()||!same(tv.Type,want){return fail()}
 inst:=b.Graph.Instance(target.Instance)
 ci,has:=info.Instances[fnID]
 origSig,ok:=leaf.origin.Type().(*types.Signature)
 if !ok||origSig==nil||origSig.TypeParams().Len()!=1||inst==nil||inst.Origin!=leaf.origin||inst.Signature==nil||
    inst.Signature.Recv()!=nil||len(inst.Args)!=1||!same(inst.Args[0],want)||
    !has||ci.TypeArgs==nil||ci.TypeArgs.Len()!=1||!same(ci.TypeArgs.At(0),want)||ci.Type!=instanceSig||!same(instanceSig,inst.Signature){return fail()}
 rebuilt,err:=types.Instantiate(nil,origSig,[]types.Type{want},true)
 ftv,has:=info.Types[indexed]
 ctv,ch:=info.Types[call]
 if err!=nil||!has||!ftv.IsValue()||ftv.Type!=funSig||!same(funSig,rebuilt)||!same(rebuilt,inst.Signature)||
    !same(physSig,inst.Signature)||!ch||!ctv.IsValue()||!same(ctv.Type,want){return fail()}
 // Checked lexical assertion target is the actual declared type parameter
 // (the old leaf proof additionally binds its actual physical assertion).
 stage="checked leaf lexical type parameter and result"
 tp:=target.Decl.Type.TypeParams
 if tp==nil||len(tp.List)!=1||len(tp.List[0].Names)!=1{return fail()}
 tid:=tp.List[0].Names[0];tobj,ok:=info.Defs[tid].(*types.TypeName)
 if !ok||tobj==nil||tobj.Name()!=tid.Name||tobj.Pos()!=tid.Pos()||!same(tobj.Type(),origSig.TypeParams().At(0)){return fail()}
 ret,ok:=target.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail()}
 assertion,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr)
 if !ok||assertion.Type==nil{return fail()}
 aid,ok:=ast.Unparen(assertion.Type).(*ast.Ident)
 if !ok||aid.Name!=tid.Name||info.Uses[aid]!=tobj{return fail()}
 atv,has:=info.Types[aid]
 if !has||!atv.IsType()||!same(atv.Type,tobj.Type()){return fail()}
 if target.Decl.Type.Results==nil||len(target.Decl.Type.Results.List)!=1||len(target.Decl.Type.Results.List[0].Names)!=0{return fail()}
 returnID,ok:=ast.Unparen(target.Decl.Type.Results.List[0].Type).(*ast.Ident)
 if !ok||returnID.Name!=tid.Name||info.Uses[returnID]!=tobj{return fail()}
 rtv,has:=info.Types[returnID]
 if !has||!rtv.IsType()||!same(rtv.Type,tobj.Type()){return fail()}
 etv,has:=info.Types[assertion]
 if !has||!etv.IsValue()||!same(etv.Type,tobj.Type()){return fail()}
 actual,err:=b.Graph.ActualType(target.Instance,etv.Type)
 if err!=nil||!same(actual,want){return fail()}
 // Exact checked source: one independent ordinary immutable parameter
 // local declared with predeclared any, and one fresh scalar result.
 stage="actual independent ordinary source local"
 arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
 if !ok{return fail()}
 obj,ok:=info.Uses[arg].(*types.Var)
 if !ok||obj==nil||arg.Name!=obj.Name()||!typedIRRecoveryObservationType(obj.Type()){return fail()}
 av,has:=info.Types[arg]
 if !has||!av.IsValue()||!same(av.Type,obj.Type())||!same(inst.Signature.Params().At(0).Type(),obj.Type()){return fail()}
 var binding *ast.ValueSpec
 var assignment *ast.AssignStmt
 var resultID *ast.Ident
 var print *ast.CallExpr
 var printArg *ast.Ident
 bindOrdinal,assignOrdinal:=-1,-1
 for k,st:=range f.Body.List{
  if ds,ok:=st.(*ast.DeclStmt);ok{
   gd,ok:=ds.Decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR||len(gd.Specs)!=1{continue}
   vs,ok:=gd.Specs[0].(*ast.ValueSpec);if !ok||len(vs.Names)!=1||info.Defs[vs.Names[0]]!=obj{continue}
   if binding!=nil{return fail()};binding=vs;bindOrdinal=k
  }
  if x,ok:=st.(*ast.AssignStmt);ok&&x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1&&ast.Unparen(x.Rhs[0])==call{
   if assignment!=nil{return fail()}
   resultID,ok=ast.Unparen(x.Lhs[0]).(*ast.Ident);if !ok||resultID.Name=="_"{return fail()}
   assignment=x;assignOrdinal=k
  }
 }
 if binding==nil||binding.Type==nil||len(binding.Values)!=1||!typedIRRecoverCurrentLexicalObjectDef(pkg,binding.Names[0],obj)||
    !typedIRRecoverCurrentTypeExpression(p,pkg,binding.Type,obj.Type())||bindOrdinal>=assignOrdinal||assignment==nil||assignOrdinal+1>=len(f.Body.List){return fail()}
 anyID,ok:=ast.Unparen(binding.Type).(*ast.Ident)
 if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,anyID,types.Universe.Lookup("any")){return fail()}
 tv,has=info.Types[anyID]
 if !has||!tv.IsType()||!same(tv.Type,obj.Type()){return fail()}
 if !typedIRRecoverCurrentSourceRole(p,pkg,assignment){return fail()}
 out,ok:=info.Defs[resultID].(*types.Var)
 if !ok||out==nil||out==obj||!typedIRRecoverCurrentLexicalObjectDef(pkg,resultID,out)||!same(out.Type(),want){return fail()}
 stage="actual sole immediate scalar println source"
 stmt,ok:=f.Body.List[assignOrdinal+1].(*ast.ExprStmt)
 if !ok||!typedIRRecoverCurrentSourceRole(p,pkg,stmt){return fail()}
 print,ok=ast.Unparen(stmt.X).(*ast.CallExpr)
 if !ok||len(print.Args)!=1||print.Ellipsis.IsValid(){return fail()}
 pid,ok:=ast.Unparen(print.Fun).(*ast.Ident)
 builtin:=types.Universe.Lookup("println")
 if !ok||pid.Name!="println"||info.Uses[pid]!=builtin{return fail()}
 printArg,ok=ast.Unparen(print.Args[0]).(*ast.Ident)
 if !ok||printArg.Name!=out.Name()||info.Uses[printArg]!=out{return fail()}
 pv,has:=info.Types[printArg]
 if !has||!pv.IsValue()||!same(pv.Type,want){return fail()}
 // Exact original literal spelling and checker constant are both mandatory;
 // paired stale checked/physical metadata cannot change the original value.
 stage="independent original initializer occurrence, literal and checker constant"
 if !typedIRRecoverCurrentSourceRole(p,pkg,binding){return fail()}
 sampleExpr:=ast.Unparen(binding.Values[0])
 var parsed constant.Value
 switch x:=sampleExpr.(type){
 case *ast.BasicLit:
  if x.Kind!=token.INT{return fail()}
  parsed=constant.MakeFromLiteral(x.Value,x.Kind,0)
 case *ast.Ident:
  if x.Name!="true"&&x.Name!="false"{return fail()}
  c,ok:=types.Universe.Lookup(x.Name).(*types.Const)
  if !ok||info.Uses[x]!=c{return fail()}
  parsed=c.Val()
 default:return fail()
 }
 sv,has:=info.Types[sampleExpr]
 if !has||!sv.IsValue()||sv.Value==nil||!same(sv.Type,want)||parsed.Kind()==constant.Unknown||
    parsed.Kind()!=sv.Value.Kind()||!constant.Compare(parsed,token.EQL,sv.Value){return fail()}
 // A completed descriptor census, not a mutating q.Assert/Box call.
 stage="current exact boxed result descriptor"
 var descriptor *typedIRDynamicType
 for _,d:=range q.dynamic{if d!=nil&&same(d.Go,want){if descriptor!=nil{return fail()};descriptor=d}}
 if descriptor==nil||descriptor.ID!=leaf.resultKey||descriptor.ID==0||!q.boxed[descriptor.ID]||
    !descriptor.Comparable||len(descriptor.Methods)!=0||!same(typedIRRecoverFormalType(p,descriptor.ID),want){return fail()}
 stage="complete lexical local and capture custody"
 slot:=func(v *types.Var)IRSymbolID{
  id:=b.locals[f.Instance][v]
  if id==0||int(id)>=len(p.Symbols){return 0}
  row:=p.Symbols[id];if row.ID!=id||row.Object!=v||row.Package!=f.Package||row.Global||row.External||row.Kind!=IRSymbolVar||!same(typedIRRecoverFormalType(p,row.Type),v.Type()){return 0}
  n:=0;for _,s:=range f.Locals{if s==id{n++}};if n!=1{return 0};return id
 }
 inputSlot,resultSlot:=slot(obj),slot(out)
 if inputSlot==0||resultSlot==0||inputSlot==resultSlot{return fail()}
 // No other original lexical use and no closure/capture of either slot.
 u,v:=0,0
 for id,o:=range info.Uses{
  if o==obj{if id!=arg{return fail()};u++}
  if o==out{if id!=printArg{return fail()};v++}
 }
 if u!=1||v!=1{return fail()}
 for _,cl:=range b.Graph.closures{if cl==nil{return fail()};for _,c:=range cl.Captures{if c.Var==obj||c.Var==out{return fail()}}}
 stage="actual adjacent physical literal box declaration"
 site:=func(j int)typedIRRecoverSite{return typedIRRecoverSite{f,1,j}}
 bs,as:=p.SpanNode(binding),p.SpanNode(assignment)
 bp:=-1
 for j,op:=range ops{if op.Op==IRBox&&op.Span==bs{if bp!=-1{return fail()};bp=j}}
 if bp<1||bp+2>=at.index-1{return fail()}
 sample,box,decl,store:=ops[bp-1],ops[bp],ops[bp+1],ops[bp+2]
 load,rdecl,rstore,rload,pr:=ops[at.index-1],ops[at.index+1],ops[at.index+2],ops[at.index+3],ops[at.index+4]
 plain:=func(op IRInstr)bool{return typedIRRetainedPlainLocalEffect(op)}
 valueAt:=func(value IRValueID,op IRInstr,t types.Type,exactType bool)bool{
  if value==0||int(value)>=len(f.Values){return false}
  row:=f.Values[value]
  return row.ID==value&&row.Span==op.Span&&(!exactType||row.Type==op.Type)&&same(typedIRRecoverFormalType(p,row.Type),t)
 }
 normalized:=sample;normalized.Constant=nil
 if sample.Op!=IRConst||!plain(normalized)||sample.Constant==nil||sample.Constant.Kind()!=parsed.Kind()||
    !constant.Compare(parsed,token.EQL,sample.Constant)||sample.Span!=p.SpanNode(sampleExpr)||sample.Type!=descriptor.ID||
    len(sample.Inputs)+len(sample.Places)!=0||len(sample.Results)!=1||sample.Symbol!=0{return fail()}
 if box.Op!=IRBox||!plain(box)||box.Span!=bs||len(box.Inputs)!=1||box.Inputs[0]!=sample.Results[0]||len(box.Results)!=1||
    len(box.Places)!=0||box.Symbol!=0||!same(typedIRRecoverFormalType(p,box.Type),obj.Type())||
    !valueAt(sample.Results[0],sample,want,true)||!valueAt(box.Results[0],box,obj.Type(),true){return fail()}
 declare:=func(op IRInstr,id IRSymbolID,span IRSpan,t types.Type)bool{
  return op.Op==IRDeclare&&plain(op)&&op.Symbol==id&&op.Span==span&&len(op.Inputs)+len(op.Results)+len(op.Places)==0&&same(typedIRRecoverFormalType(p,op.Type),t)
 }
 whole:=func(op IRInstr,id IRSymbolID,t types.Type)bool{
  return len(op.Places)==1&&typedIRRecoverCapturedInterfaceWhole(p,f,op.Places[0],id,t)
 }
 st:=func(op IRInstr,id IRSymbolID,span IRSpan,value IRValueID,t types.Type)bool{
  return op.Op==IRStore&&plain(op)&&op.Symbol==0&&op.Type==0&&op.Span==span&&len(op.Inputs)==1&&op.Inputs[0]==value&&len(op.Results)==0&&whole(op,id,t)
 }
 ld:=func(op IRInstr,id IRSymbolID,node *ast.Ident,value IRValueID,t types.Type)bool{
  return op.Op==IRLoad&&plain(op)&&op.Symbol==0&&op.Span==p.SpanNode(node)&&len(op.Inputs)==0&&len(op.Results)==1&&op.Results[0]==value&&
   same(typedIRRecoverFormalType(p,op.Type),t)&&valueAt(value,op,t,true)&&whole(op,id,t)&&f.Places[op.Places[0]].Span==op.Span
 }
 stage="actual ordinary slot load call and fresh result store"
 if !declare(decl,inputSlot,bs,obj.Type())||!st(store,inputSlot,bs,box.Results[0],obj.Type())||
    !ld(load,inputSlot,arg,i.Inputs[0],obj.Type())||!valueAt(i.Results[0],i,want,false)||
    !declare(rdecl,resultSlot,as,want)||!st(rstore,resultSlot,as,i.Results[0],want){return fail()}
 // Go1.26.3 go/types records a resultless call as the typed nil
 // *types.Tuple. Unlike a typed nil Signature, this is the valid
 // canonical empty tuple; Len is nil-safe. Independently require
 // the original source IsVoid and the exact actual empty tuple row.
 stage="actual checked void builtin and physical empty tuple"
 printTV,printKnown:=info.Types[print]
 checkedTuple,checkedTupleOK:=printTV.Type.(*types.Tuple)
 printTuple,tupleOK:=typedIRRecoverFormalType(p,pr.Type).(*types.Tuple)
 if !printKnown||!printTV.IsVoid()||!checkedTupleOK||checkedTuple.Len()!=0||
    !tupleOK||printTuple.Len()!=0||pr.Type==0||int(pr.Type)>=len(p.Types)||
    p.Types[pr.Type].ID!=pr.Type||p.Types[pr.Type].Kind!=IRTypeTuple||len(p.Types[pr.Type].Fields)!=0{return fail()}
 stage="actual complete direct println and sole typed sample"
 if pr.Op!=IRCall||!plain(pr)||pr.Symbol==0||int(pr.Symbol)>=len(p.Symbols)||
    p.Symbols[pr.Symbol].Object!=builtin||p.Symbols[pr.Symbol].Kind!=IRSymbolBuiltin||len(pr.Inputs)!=1||len(pr.Results)+len(pr.Places)!=0||
    !ld(rload,resultSlot,printArg,pr.Inputs[0],want)||pr.Span!=p.SpanNode(print)||
    typedIRRecoverSourceCall(p,f,pr,false)!=print||!typedIRRecoverBuiltinSource(p,f,pr,builtin)||
    !typedIRRecoverSampledScalarValues(p,f,site(at.index+4),pr.Inputs,print.Args,[]types.Type{want})||
    !typedIRRecoverFormalOrder(site(at.index+4),pr){return fail()}
 stage="actual unique producer and sole consumer custody"
 exactDefUse:=func(value IRValueID,def,consumer int)bool{
  d,ok:=typedIRRecoverFormalUniqueDef(f,value)
  return ok&&d==site(def)&&typedIRRecoverFormalSoleUse(f,value,site(consumer))
 }
 if !exactDefUse(sample.Results[0],bp-1,bp)||!exactDefUse(box.Results[0],bp,bp+2)||
    !exactDefUse(i.Inputs[0],at.index-1,at.index)||!exactDefUse(i.Results[0],at.index,at.index+2)||
    !exactDefUse(pr.Inputs[0],at.index+3,at.index+4){return fail()}
 stage="actual complete occurrence effects and places"
 result:=&typedIRRecoverMixedAssignedReceipt{f,target,inputSlot,resultSlot,descriptor.ID,call,fnID,binding,assignment,print,map[typedIRRecoverSite]IRInstr{},map[typedIRRecoverSite]IRPlace{}}
 for _,j:=range []int{bp-1,bp,bp+1,bp+2,at.index-1,at.index,at.index+1,at.index+2,at.index+3,at.index+4}{
  op:=ops[j];s:=site(j)
  if !typedIRRecoverExactInstruction(p,s,op){return fail()}
  if _,dup:=result.operations[s];dup{return fail()};result.operations[s]=typedIRRecoverCopiedInstruction(op)
  for _,pl:=range op.Places{if pl==0||int(pl)>=len(f.Places){return fail()};result.places[s]=f.Places[pl]}
 }
 // Complete whole-slot physical custody across actual program, independent
 // of unproved surrounding closure/helper frames. No second stores/address
 // or leaked place/use. Preserve original chronological statement region.
 stage="whole ordinary local physical place and use census"
 seenPlaces,seenUses:=0,0
 for _,frame:=range p.Functions{
  if frame==nil||len(frame.Blocks)<2{return fail()}
  for _,x:=range append(append([]IRSymbolID{},frame.Captures...),frame.CapturedCells...){if x==inputSlot||x==resultSlot{return fail()}}
  for _,pl:=range frame.Places[1:]{if pl.Symbol==inputSlot||pl.Symbol==resultSlot{
   if frame!=f{return fail()};count:=0
   for _,want:=range result.places{if reflect.DeepEqual(want,pl){count++}}
   if count!=1{return fail()};seenPlaces++
  }}
  for _,block:=range frame.Blocks[1:]{for j,op:=range block.Instrs{
   s:=typedIRRecoverSite{frame,block.ID,j}
   if op.Symbol==inputSlot||op.Symbol==resultSlot{if frame!=f||block.ID!=1||(j!=bp+1&&j!=at.index+1)||op.Op!=IRDeclare{return fail()}}
   for _,id:=range op.Places{
    if id==0||int(id)>=len(frame.Places){return fail()}
    pl:=frame.Places[id];if pl.Symbol!=inputSlot&&pl.Symbol!=resultSlot{continue}
    if want,ok:=result.places[s];!ok||!reflect.DeepEqual(want,pl){return fail()};seenUses++
   }
  }}
 }
 if seenPlaces!=4||seenUses!=4||len(result.places)!=4||len(result.operations)!=10{return fail()}
 stage="exact occurrence original source effect extents"
 for j,op:=range ops{
  for _,span:=range []IRSpan{bs,as,p.SpanNode(print)}{
   if op.Span.File==span.File&&op.Span.Start>=span.Start&&op.Span.End<=span.End&&op.Span.End>op.Span.Start{
    if _,ok:=result.operations[site(j)];!ok{return fail()}
   }
  }
 }
 return result,true
}
