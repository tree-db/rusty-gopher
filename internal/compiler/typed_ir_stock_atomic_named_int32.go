package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
)

// An ordinary direct local Int32 has the checked native nominal record and
// only its actual sampled pointer projection. No primitive shared-worker,
// nested-only, retained method, or concurrency authority is created here.
type typedIRAtomicNamedInt32Owner struct {
 value *types.Named
 ptr *types.Pointer
 field *types.Var
 frame *IRFunction
 sites map[IRValueID]typedIRAtomicNamedInt32Site
}
type typedIRAtomicNamedInt32Site struct {
 receipt *typedIRCheckedMethodSite
 call, address IRInstr
 root IRSymbolID
}
func(o *typedIRAtomicNamedInt32Owner) ownsRecordType(t types.Type)bool{return o!=nil&&t!=nil&&types.Identical(types.Unalias(t),o.value)}
func(o *typedIRAtomicNamedInt32Owner) methodCandidate(obj types.Object)bool{
 if o==nil{return false};fn,ok:=obj.(*types.Func);if !ok||fn==nil||fn.Pkg()!=o.value.Obj().Pkg(){return false};sig,ok:=fn.Type().(*types.Signature);return ok&&sig.Recv()!=nil&&types.Identical(sig.Recv().Type(),o.ptr)
}
func prepareTypedIRAtomicNamedInt32Owner(q *typedIRAtomicUint64Provider)(*typedIRAtomicNamedInt32Owner,error){
 bad:=func(reason string)(*typedIRAtomicNamedInt32Owner,error){return nil,fmt.Errorf("unproved ordinary named atomic.Int32: %s",reason)}
 if q==nil||q.stock==nil{return nil,nil}
 obj,_:=q.stock.Scope().Lookup("Int32").(*types.TypeName);if obj==nil||obj.Pkg()!=q.stock||obj.IsAlias(){return nil,nil};n,ok:=obj.Type().(*types.Named);if !ok||n.Obj()!=obj{return nil,nil}
 p,b:=q.program,q.bindings
 if p==nil||b==nil||b.Program!=p||b.Graph==nil{return bad("missing actual program/bindings")}
 o:=&typedIRAtomicNamedInt32Owner{value:n,ptr:types.NewPointer(n),sites:map[IRValueID]typedIRAtomicNamedInt32Site{}}
 active:=false
 for _,f:=range p.Functions{if f!=nil{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRMethodRef&&o.methodCandidate(q.symbol(i.Symbol)){active=true}}}}}
 if !active{return nil,nil}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.GoSizes==nil||!typedIRMathPureOrdinaryCommand(p,q.profile)||len(p.Packages)!=2||p.IntBits!=64||p.archiveSource!=nil||q.int64Owner==nil||!q.stock.Complete()||typedIRParamLen(n.TypeParams())!=0{return bad("ordinary selected profile")}
 record,ok:=n.Underlying().(*types.Struct);if !ok||record.NumFields()!=2{return bad("nominal record")}
 marker,field:=record.Field(0),record.Field(1)
 if marker.Name()!="_"||marker.Pkg()!=q.stock||marker.Embedded()||record.Tag(0)!=""||!types.Identical(types.Unalias(marker.Type()),q.int64Owner.markers[0])||field.Pkg()!=q.stock||field.Name()!="v"||field.Embedded()||record.Tag(1)!=""||!types.Identical(field.Type(),types.Typ[types.Int32]){return bad("canonical noCopy and value fields")}
 offsets:=p.GoSizes.Offsetsof([]*types.Var{marker,field});if len(offsets)!=2||offsets[0]!=0||offsets[1]!=0||p.GoSizes.Sizeof(n)!=4||p.GoSizes.Alignof(n)!=4||p.GoSizes.Sizeof(marker.Type())!=0||p.GoSizes.Alignof(field.Type())!=4{return bad("checked four-byte storage")};o.field=field
 f:=p.Function(p.Entry);if f==nil||f.Closure!=0||f.InitOwner||f.Receiver!=0||len(f.Captures)+len(f.CapturedCells)!=0||!typedIRStaticCallableFamilyBody(b,f){return bad("ordinary entry frame")};o.frame=f
 source:=p.SourcePackage(f.Package);if source==nil||source.Type==nil||source.Info==nil||len(source.Type.Imports())!=1||source.Type.Imports()[0]!=q.stock{return bad("direct canonical atomic import only")}
 // Restrict storage to a declared zero local or a zero local record with
 // one direct canonical Int32 field. Every occurrence must be a sampled
 // method receiver; no whole-record copy, address escape, or alias.
 type slot struct{ variable *types.Var; spec *ast.ValueSpec; field *types.Var }
 slots:=map[IRSymbolID]slot{};byVar:=map[*types.Var]IRSymbolID{};typeUses:=map[*ast.Ident]bool{};fieldVars:=map[*types.Var]bool{};calls:=map[*ast.SelectorExpr]*ast.CallExpr{};valid:=true
 for _,stmt:=range f.Body.List{
  decl,ok:=stmt.(*ast.DeclStmt);if !ok{continue};gen,ok:=decl.Decl.(*ast.GenDecl);if !ok{continue}
  for _,node:=range gen.Specs{spec,ok:=node.(*ast.ValueSpec);if !ok{continue};for _,id:=range spec.Names{v,_:=source.Info.Defs[id].(*types.Var);if v==nil||!typedIRManualLocalResourceGoContains(v.Type(),n){continue}
   if len(spec.Names)!=1||len(spec.Values)!=0||spec.Type==nil||byVar[v]!=0{return bad("zero direct local declaration")}
   var fld *types.Var
   if !types.Identical(v.Type(),n){st,ok:=types.Unalias(v.Type()).Underlying().(*types.Struct);if !ok||st.NumFields()!=1||st.Field(0).Embedded()||!types.Identical(st.Field(0).Type(),n){return bad("one direct checked field")};fld=st.Field(0);fieldVars[fld]=true}
   idSlot:=b.locals[f.Instance][v];if idSlot==0||int(idSlot)>=len(p.Symbols)||slots[idSlot].variable!=nil{return bad("actual local slot")};row:=p.Symbols[idSlot];if row.ID!=idSlot||row.Object!=v||row.Global||row.External||row.Package!=f.Package||!types.Identical(typedIRMethodSiteType(p,row.Type),v.Type()){return bad("checked local slot type")}
   slots[idSlot]=slot{v,spec,fld};byVar[v]=idSlot
   if fld==nil {sx,ok:=ast.Unparen(spec.Type).(*ast.SelectorExpr);if !ok||source.Info.Uses[sx.Sel]!=obj{return bad("actual nominal type syntax")};typeUses[sx.Sel]=true}
  }}
 }
 // The only other type occurrence may define the exact selected field.
 for _,file:=range source.Files{ast.Inspect(file,func(node ast.Node)bool{fieldNode,ok:=node.(*ast.Field);if !ok||len(fieldNode.Names)!=1{return true};fld,_:=source.Info.Defs[fieldNode.Names[0]].(*types.Var);if !fieldVars[fld]{return true};sel,ok:=ast.Unparen(fieldNode.Type).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=obj{valid=false;return false};typeUses[sel.Sel]=true;return true})}
 ast.Inspect(f.Body,func(node ast.Node)bool{switch v:=node.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false;case *ast.CallExpr:sel,ok:=ast.Unparen(v.Fun).(*ast.SelectorExpr);if !ok{return true};sr:=source.Info.Selections[sel];if sr!=nil&&o.methodCandidate(sr.Obj()){if calls[sel]!=nil{valid=false;return false};calls[sel]=v}};return true})
 if !valid||len(slots)==0||len(calls)==0{return bad("complete ordinary local source")}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p));if ix==nil||ix.base==nil||ix.base.source!=source{return bad("actual physical index")};x:=typedIRClosedIndexedSourceStorage(b,f,ix);census:=typedIRClosedIndexedEdges(f)
 zeroes:=map[IRValueID]bool{};addresses:=map[IRValueID]bool{};usedPlace:=map[IRPlaceID]bool{};expectedParents:=map[IRPlaceID]int{};usedIDs:=map[*ast.Ident]bool{};seenCalls:=map[*ast.CallExpr]bool{};initAt:=map[IRSymbolID]typedIRStaticCallablePosition{}
 for id,s:=range slots{var decl,init typedIRStaticCallablePosition
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRDeclare&&op.Symbol==id{if decl.block!=0||op.Span!=p.SpanNode(s.spec)||!types.Identical(typedIRMethodSiteType(p,op.Type),s.variable.Type()){return bad("actual zero declaration")};decl=typedIRStaticCallablePosition{block.ID,j}}
   if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue};pid:=op.Places[0];if pid==0||int(pid)>=len(f.Places)||f.Places[pid].Symbol!=id{continue}
   if init.block!=0||f.Places[pid].Kind!=IRPlaceSymbol||op.Span!=p.SpanNode(s.spec)||len(census.placeUses[pid])!=1{return bad("sole actual zero store")}
   v:=op.Inputs[0];z,ok:=ix.producer(v);init=typedIRStaticCallablePosition{block.ID,j};if !ok||z.Op!=IRZero||z.Span!=p.SpanNode(s.spec)||len(z.Results)!=1||len(z.Inputs)+len(z.Places)!=0||census.uses[v]!=1||!types.Identical(typedIRMethodSiteValueType(p,f,v),s.variable.Type())||!ix.dominates(ix.positions[v],init){return bad("actual zero local value")};zeroes[v]=true;usedPlace[pid]=true
  }}
  if decl.block==0||init.block==0||!ix.dominates(decl,init)||census.symbols[id]!=1{return bad("closed local declaration/store")};initAt[id]=init
 }
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{if !o.methodCandidate(q.symbol(i.Symbol)){continue};if i.Op!=IRMethodRef||i.Receiver!=IRReceiverPointer||len(i.FieldPath)!=0||len(i.Results)!=1||len(i.Inputs)!=1{return bad("direct sampled method")}
  receipt,e:=b.checkedBoundMethodSite(f,i);if e!=nil||receipt==nil||receipt.block!=block.ID||receipt.instructionIndex!=j||receipt.source!=source||receipt.ref.Origin!=q.symbol(i.Symbol){return bad("actual original method receipt")};call:=calls[receipt.selector];if call==nil||seenCalls[call]{return bad("direct nonescaping call")}
  method:=receipt.ref.Origin;sig:=typedIRSignatureWithoutReceiver(method.Type().(*types.Signature));var params,results []types.Type;word:=types.Typ[types.Int32]
  switch method.Name(){case "Load":results=[]types.Type{word};case "Store":params=[]types.Type{word};case "Add":params,results=[]types.Type{word},[]types.Type{word};case "CompareAndSwap":params,results=[]types.Type{word,word},[]types.Type{types.Typ[types.Bool]};default:return bad("unsupported canonical method")}
  chosen:=types.NewMethodSet(o.ptr).Lookup(q.stock,method.Name());if chosen==nil||len(chosen.Index())!=1||chosen.Obj()!=method||!irStdSignature(sig,false,params,results){return bad("actual canonical method set")}
  receiver:=ast.Unparen(receipt.selector.X);var root *ast.Ident
  switch v:=receiver.(type){case *ast.Ident:root=v;case *ast.SelectorExpr:root,_=ast.Unparen(v.X).(*ast.Ident);default:return bad("local or direct field receiver")};if root==nil||usedIDs[root]{return bad("unique lexical receiver")};rvar,_:=source.Info.Uses[root].(*types.Var);id:=byVar[rvar];s:=slots[id];if id==0{return bad("actual receiver root")};if fieldSel,ok:=receiver.(*ast.SelectorExpr);ok{sel:=source.Info.Selections[fieldSel];if s.field==nil||sel==nil||sel.Obj()!=s.field||len(sel.Index())!=1||sel.Index()[0]!=0{return bad("actual direct field")}}else if s.field!=nil{return bad("no whole aggregate method receiver")}
  v:=i.Inputs[0];address,ok:=ix.producer(v);at:=typedIRStaticCallablePosition{block.ID,j};addressAt:=ix.positions[v];if !ok||address.Op!=IRAddress||address.Span!=p.SpanNode(receipt.selector)||len(address.Places)!=1||len(address.Inputs)!=0||len(address.Results)!=1||census.uses[v]!=1||!ix.dominates(initAt[id],addressAt)||!ix.dominates(addressAt,at)||!types.Identical(typedIRMethodSiteValueType(p,f,v),o.ptr){return bad("checked sampled original address")}
  pid:=address.Places[0];if pid==0||int(pid)>=len(f.Places)||usedPlace[pid]||len(census.placeUses[pid])!=1||census.parents[pid]!=0||!x.place(receiver,pid,n,addressAt,0){return bad("checked receiver place")};usedPlace[pid]=true
  if s.field!=nil{parent:=f.Places[pid].Parent;if parent==0||int(parent)>=len(f.Places)||f.Places[parent].Symbol!=id||f.Places[parent].Kind!=IRPlaceSymbol||usedPlace[parent]||len(census.placeUses[parent])!=0{return bad("stable addressable parent")};usedPlace[parent]=true;expectedParents[parent]=1}else if f.Places[pid].Kind!=IRPlaceSymbol||f.Places[pid].Symbol!=id{return bad("stable local place")}
  result:=i.Results[0];if census.uses[result]!=1||o.sites[result].receipt!=nil{return bad("sole callable consumer")};var inv typedIRStaticCallablePosition;var actual IRInstr
  for _,bb:=range f.Blocks[1:]{for k,op:=range bb.Instrs{if op.Callee!=result{continue};if inv.block!=0||op.Op!=IRCall||op.Symbol!=0||op.Span!=p.SpanNode(call)||op.Spread||op.Ellipsis{return bad("actual immediate invocation")};inv=typedIRStaticCallablePosition{bb.ID,k};actual=op}}
  if inv.block==0||!ix.dominates(at,inv)||len(call.Args)!=len(params)||len(actual.Inputs)!=len(params)||(len(actual.Results)!=0&&len(actual.Results)!=len(results)){return bad("immediate operand geometry")};x.after=at;for k,arg:=range call.Args{if !x.value(arg,actual.Inputs[k],params[k],inv,0,false){return bad("sampled original argument")}};x.after=typedIRStaticCallablePosition{};for k,r:=range actual.Results{if !types.Identical(typedIRMethodSiteValueType(p,f,r),results[k]){return bad("actual result")}}
  o.sites[result]=typedIRAtomicNamedInt32Site{receipt,typedIRRecoverCopiedInstruction(actual),typedIRRecoverCopiedInstruction(address),id};addresses[v]=true;usedIDs[root]=true;seenCalls[call]=true
 }}
 if len(seenCalls)!=len(calls)||len(o.sites)==0{return bad("complete method roster")}
 for id,ob:=range source.Info.Uses{if v,ok:=ob.(*types.Var);ok&&byVar[v]!=0&&!usedIDs[id]{return bad("unowned lexical copy or escape")};if ob==nil||ob.Pkg()!=q.stock{continue};if ob==obj&&typeUses[id]{continue};found:=false;for sel,call:=range calls{if sel.Sel==id&&seenCalls[call]{found=true;break}};if !found{return bad("unowned canonical source occurrence")}}
 for _,ff:=range p.Functions{if ff==nil{return bad("complete frames")};for _,bb:=range ff.Blocks[1:]{for _,op:=range bb.Instrs{ob:=q.symbol(op.Symbol);if ob!=nil&&ob.Pkg()==q.stock&&(ff!=f||op.Op!=IRMethodRef||len(op.Results)!=1||o.sites[op.Results[0]].receipt==nil){return bad("unowned physical stock contact")}}};for _,pl:=range ff.Places[1:]{typ:=typedIRMethodSiteType(p,pl.Type);if !typedIRManualLocalResourceGoContains(typ,n){continue};if ff!=f{return bad("unowned storage frame")};if usedPlace[pl.ID]{if census.parents[pl.ID]!=expectedParents[pl.ID]{return bad("different original place children")};continue};s:=slots[pl.Symbol];if s.variable==nil||pl.Kind!=IRPlaceSymbol||len(census.placeUses[pl.ID])!=0||census.parents[pl.ID]!=0||(pl.Span!=p.SpanNode(s.spec)&&pl.Span!=p.SpanNode(s.spec.Names[0])){return bad("unowned physical record place")}}
  for _,v:=range ff.Values[1:]{typ:=typedIRMethodSiteType(p,v.Type);if !typedIRManualLocalResourceGoContains(typ,n){continue};if ff!=f||(!zeroes[v.ID]&&!addresses[v.ID]&&o.sites[v.ID].receipt==nil){return bad("unowned record value or pointer copy")}}
 }
 return o,nil
}
func(q *typedIRAtomicUint64Provider) revalidateNamedInt32()error{
 if q==nil||q.namedInt32Owner==nil{return nil};now,e:=prepareTypedIRAtomicNamedInt32Owner(q);if e!=nil{return e};old:=q.namedInt32Owner;if now==nil||now.value!=old.value||now.field!=old.field||now.frame!=old.frame||len(now.sites)!=len(old.sites){return fmt.Errorf("different actual named Int32 source receipt")};for id,s:=range now.sites{prior:=old.sites[id];if !s.receipt.same(prior.receipt)||s.root!=prior.root||!reflect.DeepEqual(s.call,prior.call)||!reflect.DeepEqual(s.address,prior.address){return fmt.Errorf("different actual named Int32 physical receipt")}};return nil
}
func(q *typedIRAtomicUint64Provider) namedInt32Instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 o:=q.namedInt32Owner;bad:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"different actual named Int32 source or carrier")};if o==nil||e.fn!=o.frame||len(i.Results)!=1{return bad()};s:=o.sites[i.Results[0]];if s.receipt==nil||!typedIRSameCheckedMethodInstruction(s.receipt.instruction,i)||q.revalidateNamedInt32()!=nil{return bad()}
 recv,capture,callReceiver,err:=q.atomicMethodReceiver(e,i);if err!=nil{return "",true,err};ptr,ok:=e.memoryShape(recv);if !ok||ptr.Kind!=IRTypePointer||!types.Identical(typedIRMethodSiteType(e.p,ptr.Elem),o.value){return bad()};shape,ok:=e.memoryShape(ptr.Elem);if !ok||shape.Kind!=IRTypeStruct||len(shape.Fields)!=2||shape.Fields[1].Name!=o.field.Name(){return bad()};ft,err:=e.rustType(shape.Fields[1].Type);if err!=nil{return "",true,err};rt,err:=e.rustType(recv);if err!=nil{return "",true,err};if ft!="i32"||rt!="crate::go_memory::Ptr<crate::go_memory_types::"+e.memoryRecordName(ptr.Elem)+">"{return bad()}
 field:=e.memoryFieldName(1,o.field.Name());sig:=typedIRSignatureWithoutReceiver(s.receipt.ref.Origin.Type().(*types.Signature));a,r,err:=e.interfaceMethodTypes(sig);if err!=nil{return "",true,err};body:=callReceiver+fmt.Sprintf("let slot = receiver.deref_place().field(1, |v| &v.%s, |v| &mut v.%s); ",field,field)
 switch s.receipt.ref.Origin.Name(){case "Load":body+="slot.load()";case "Store":body+="slot.store(arguments.0); ()";case "Add":body+="let next = slot.load().wrapping_add(arguments.0); slot.store(next); next";case "CompareAndSwap":body+="let matched = slot.load() == arguments.0; if matched { slot.store(arguments.1); } matched";default:return bad()};expr:=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }",capture,a,r,a,r,body);return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
