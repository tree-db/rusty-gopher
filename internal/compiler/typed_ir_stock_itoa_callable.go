package compiler

// A closed ordinary incoming callable receipt for the canonical stock
// decimal operation. The existing direct/unit provider remains separate.
// The sole new formation transfers the exact external function value
// to one checked immutable generated formal. No fake generated target,
// new callable ABI, escaping storage or asynchronous invocation.
import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
)

type typedIRItoaTerminalReceipt struct{
 source *ast.CallExpr
 load,call typedIRStaticCallablePosition
 loadOp,callOp IRInstr
}
type typedIRItoaReferenceReceipt struct{
 ref *typedIRCheckedExternalFunctionReferenceSite
 helper *IRFunction
 source *ast.CallExpr
 transfer typedIRStaticCallablePosition
 transferOp IRInstr
 ordinal int
 formal IRSymbolID
 terminals []typedIRItoaTerminalReceipt
}

func(a *typedIRItoaReferenceReceipt) same(b *typedIRItoaReferenceReceipt)bool{
 return a!=nil&&b!=nil&&a.ref.same(b.ref)&&a.helper==b.helper&&a.source==b.source&&
  a.transfer==b.transfer&&a.ordinal==b.ordinal&&a.formal==b.formal&&
  reflect.DeepEqual(a.transferOp,b.transferOp)&&reflect.DeepEqual(a.terminals,b.terminals)
}

// Independent selected instance/closure inventory. A missing physical
// selected body cannot hide a lexical reference or formal use. This
// first scope does not dispense with any dormant source use of the
// private transfer helper.
func typedIRItoaSelectedBodies(b *typedIRInstanceBindings,src *Package,owner IRPackageID)bool{
 if b==nil||b.Program==nil||b.Graph==nil||src==nil||src.Type==nil||src.Info==nil||
  owner==0||int(owner)>=len(b.Program.Packages){return false}
 p,g:=b.Program,b.Graph
 if p.SourcePackage(owner)!=src||p.Packages[owner].Source!=src||g.packages[src.Type]!=src||
  g.expanded!=len(g.instances)||g.manualPlan!=nil||g.selectedSourceProgram!=nil{return false}
 selected:=map[*IRFunction]bool{}
 for j,inst:=range g.Instances(){
  if inst==nil||inst.ID!=IRInstanceID(j+1)||g.Instance(inst.ID)!=inst{return false}
  if inst.Package!=src||inst.External{continue}
  sym:=b.functions[inst.ID];f:=p.Function(sym)
  if sym==0||f==nil||selected[f]||f.Symbol!=sym||f.Package!=owner||f.Instance!=inst.ID||
   f.Closure!=0||f.InitOwner!=inst.InitOwner||f.Decl!=inst.Decl{return false}
  if inst.Decl!=nil&&f.Body!=inst.Decl.Body||inst.Decl==nil&&!inst.InitOwner{return false}
  selected[f]=true
 }
 for j,c:=range g.Closures(){
  if c==nil||c.ID!=IRClosureID(j+1)||g.Closure(c.ID)!=c{return false}
  if c.Package!=src{continue}
  sym:=b.closures[c.ID];f:=p.Function(sym)
  if sym==0||f==nil||selected[f]||f.Symbol!=sym||f.Package!=owner||f.Instance!=c.Instance||
   f.Closure!=c.ID||f.Decl!=nil||f.InitOwner||(c.Literal==nil)==(c.Range==nil){return false}
  if f.Body==nil||c.Literal!=nil&&f.Body!=c.Literal.Body||c.Range!=nil&&f.Body!=c.Range.Body{return false}
  selected[f]=true
 }
 for id:=range b.functions{if g.Instance(id)==nil{return false}}
 for id:=range b.closures{if g.Closure(id)==nil{return false}}
 physical:=map[*IRFunction]bool{}
 for _,f:=range p.Functions{
  if f==nil{return false}
  if f.Package!=owner{continue}
  if !selected[f]||physical[f]||p.Function(f.Symbol)!=f{return false}
  physical[f]=true
 }
 return len(physical)==len(selected)
}

// The exact ordinary call must occur in the checked body, outside a
// nested literal or deferred/worker contextual call. Source identity
// is independent of its lowered operands and physical source span.
func typedIRItoaSourceOrdinaryCall(f *IRFunction,call *ast.CallExpr)bool{
 if f==nil||f.Body==nil||call==nil{return false}
 parents:=parentNodes(f.Body)
 for n:=ast.Node(call);n!=nil;n=parents[n]{
  if n==f.Body{return true}
  switch n.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return false}
 }
 return false
}

// Single incoming selected direct helper instance. Reject every
// retained, alternate source or physical use, including a second same
// lexical origin specialization, even when the signature is identical.
func typedIRItoaClosedIncoming(b *typedIRInstanceBindings,caller,helper *IRFunction,source *ast.CallExpr,at typedIRStaticCallablePosition)bool{
 p,g:=b.Program,b.Graph
 inst:=g.Instance(helper.Instance)
 if inst==nil||inst.Origin==nil||inst.Origin.Exported()||inst.Package==nil||
  inst.Origin.Pkg()!=inst.Package.Type||inst.Origin.Parent()!=inst.Package.Type.Scope()||
  inst.Decl!=helper.Decl||inst.Signature==nil||inst.Signature.Recv()!=nil||
  inst.Signature.Variadic()||!typedIRStaticCallableFamilyBody(b,helper)||
  helper.Closure!=0||helper.InitOwner||helper.ManualAdapter!=0||helper.localResource!=nil||
  len(helper.Captures)+len(helper.CapturedCells)!=0||helper==caller||
  !typedIRItoaSelectedBodies(b,inst.Package,helper.Package){return false}
 src,origin:=inst.Package,inst.Origin
 ident:=typedIRClosedIndexedCallIdent(source)
 if ident==nil||src.Info.Uses[ident]!=origin{return false}
 refs:=0
 for id,obj:=range src.Info.Uses{if obj==origin{if id!=ident{return false};refs++}}
 if refs!=1{return false}
 instances:=0
 for _,other:=range g.Instances(){if other.Origin==origin{
  if other!=inst{return false};instances++
 }}
 if instances!=1{return false}
 for _,refs:=range g.refs{for _,ref:=range refs{
  if ref.Origin==origin&&(ref.Kind!=typedIRDirectFunction||ref.Instance!=helper.Instance||
   ref.Closure!=0||ref.DynamicInterface||ref.Signature==nil||!types.Identical(ref.Signature,inst.Signature)){return false}
 }}
 count:=0
 for _,f:=range p.Functions{
  for _,pl:=range f.Places{if pl.Symbol==helper.Symbol{return false}}
  for _,block:=range f.Blocks{for j,i:=range block.Instrs{
   if i.Symbol!=helper.Symbol&&i.Instance!=helper.Instance{continue}
   if f!=caller||block.ID!=at.block||j!=at.index||i.Op!=IRCall||
    i.Symbol!=helper.Symbol||i.Instance!=helper.Instance{return false}
   actual,ok:=typedIRRegionDirectTarget(b,f,i);if !ok||actual!=helper{return false}
   count++
  }}
 }
 return count==1
}

func typedIRItoaFormalTerminals(b *typedIRInstanceBindings,f *IRFunction,frame *typedIRRetainedMethodFrame,slot *typedIRRetainedSlotInitialization,sig *types.Signature)([]typedIRItoaTerminalReceipt,bool){
 p:=b.Program;ix:=frame.index;source:=ix.base.source
 if slot==nil||slot.object==nil||source==nil||source.Info==nil||frame.graph()==nil{return nil,false}
 srcUses:=map[IRSpan]*ast.CallExpr{}
 formalUses:=0
 for _,obj:=range source.Info.Uses{if obj==slot.object{formalUses++;if formalUses>4096{return nil,false}}}
 ast.Inspect(f.Body,func(n ast.Node)bool{
  call,ok:=n.(*ast.CallExpr);if !ok{return true}
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
  if !ok||source.Info.Uses[id]!=slot.object||!typedIRItoaSourceOrdinaryCall(f,call){return true}
  span:=p.SpanNode(id)
  if _,duplicate:=srcUses[span];span.File==0||duplicate{srcUses[span]=nil;return true}
  srcUses[span]=call
  return true
 })
 if formalUses==0||len(srcUses)!=formalUses{return nil,false}
 edges:=typedIRClosedIndexedEdges(f)
 if edges.symbols[slot.slot]!=0{return nil,false}
 for _,other:=range p.Functions{
  for _,id:=range append(append([]IRSymbolID{},other.Captures...),other.CapturedCells...){if id==slot.slot{return nil,false}}
  if other==f{continue}
  for _,pl:=range other.Places{if pl.Symbol==slot.slot{return nil,false}}
  for _,block:=range other.Blocks{for _,op:=range block.Instrs{if op.Symbol==slot.slot{return nil,false}}}
 }
 seen:=map[IRSpan]bool{}
 var out []typedIRItoaTerminalReceipt
 for j,pl:=range f.Places{
  if pl.Symbol!=slot.slot{continue}
  pid:=IRPlaceID(j);call:=srcUses[pl.Span]
  if call==nil||seen[pl.Span]||pid==0||pl.ID!=pid||
   pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
   edges.parents[pid]!=0||len(edges.placeUses[pid])!=1{return nil,false}
  seen[pl.Span]=true
  row:=edges.placeUses[pid][0];load:=row.op
  if load.Op!=IRLoad||load.Symbol!=0||len(load.Inputs)!=0||len(load.Results)!=1||
   len(load.Places)!=1||load.Places[0]!=pid||load.Span!=pl.Span||load.Type!=pl.Type||
   !typedIRRetainedPlainLocalEffect(load)||!ix.instructionAt(row.at,load){return nil,false}
  value:=load.Results[0]
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
  x:=typedIRClosedIndexedSourceStorage(b,f,ix)
  if !ok||!x.symbol(id,pid,sig)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,value),sig)||
   edges.uses[value]!=1||len(frame.inputUses[value])!=0||!frame.nonInput[value]||
   len(call.Args)!=1||call.Ellipsis.IsValid(){return nil,false}
  ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
  if !ok||ref.Kind!=typedIRIndirectFunction||ref.Instance!=0||ref.Closure!=0||ref.Origin!=nil||
   ref.DynamicInterface||ref.Signature==nil||!types.Identical(ref.Signature,sig){return nil,false}
  matches:=0
  for _,block:=range f.Blocks{for k,i:=range block.Instrs{
   if i.Callee!=value{continue}
   at:=typedIRStaticCallablePosition{block.ID,k}
   plain:=i;plain.Callee=0
   if i.Op!=IRCall||i.Symbol!=0||!typedIRRetainedPlainLocalEffect(plain)||len(i.Places)!=0||
    len(i.Inputs)!=1||len(i.Results)!=1||i.Span!=p.SpanNode(call)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Typ[types.String])||
    row.at.block!=at.block||!frame.dominates(row.at,at)||!frame.graph().reachable(at.block)||
    !ix.instructionAt(at,i){return nil,false}
   x.after=row.at;x.operandBlock=at.block
   x.authenticated=map[typedIRStaticCallablePosition]bool{}
   if edges.uses[i.Inputs[0]]!=1||!x.value(call.Args[0],i.Inputs[0],types.Typ[types.Int],at,0,false){return nil,false}
   for j:=row.at.index+1;j<at.index;j++{if !x.authenticated[typedIRStaticCallablePosition{at.block,j}]{return nil,false}}
   out=append(out,typedIRItoaTerminalReceipt{call,row.at,at,typedIRMethodSiteCloneInstruction(load),typedIRMethodSiteCloneInstruction(i)})
   matches++
  }}
  if matches!=1{return nil,false}
 }
 return out,len(out)==formalUses&&len(seen)==formalUses
}

func(o *typedIRNumErrorOwner) proveItoaReference(f *IRFunction,block IRBlockID,index int)(*typedIRItoaReferenceReceipt,error){
 fail:=func()(*typedIRItoaReferenceReceipt,error){return nil,fmt.Errorf("unproved actual retained ordinary stock Itoa formal")}
 if o==nil||o.q==nil||o.q.program==nil||o.stockTxn==nil||o.stockTxn.program!=o.q.program||
  o.stockTxn.owner!=o.q||o.stockTxn.bindings==nil||o.stockTxn.bindings.Graph==nil||o.itoa==nil{
  return fail()
 }
 p,b:=o.q.program,o.stockTxn.bindings
 if !typedIRChannelOrdinaryOwnership(p)||!typedIRMathPureOrdinaryCommand(p,o.profile)||p.IntBits!=64||
  f==nil||f.Closure!=0||f.InitOwner||f.Receiver!=0||f.ManualAdapter!=0||f.localResource!=nil||
  !typedIRStaticCallableFamilyBody(b,f){return fail()}
 site,err:=typedIRCheckedDirectDependencyFunctionReference(b,f,block,index,o.itoa)
 if err!=nil||site==nil||site.origin!=o.itoa||site.signature==nil||!irStdSignature(site.signature,false,[]types.Type{types.Typ[types.Int]},[]types.Type{types.Typ[types.String]}){return fail()}
 if err=o.stockTxn.checkExternalInstance(site.instruction);err!=nil{return nil,err}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 census:=newTypedIRRetainedMethodCensus(p)
 if ix==nil||ix.base==nil||ix.base.source!=site.source||census==nil{return fail()}
 frame:=newTypedIRRetainedMethodFrame(ix,census)
 if frame==nil{return fail()}
 value:=site.instruction.Results[0];position:=typedIRStaticCallablePosition{block,index}
 uses:=frame.inputUses[value]
 if len(uses)!=1||frame.nonInput[value]||ix.definitions[value]!=1||ix.positions[value]!=position{return fail()}
 at:=uses[0];transfer,ok:=frame.instruction(at)
 if !ok||transfer.Op!=IRCall||transfer.Ellipsis||at.block!=position.block||!frame.once(at.block)||
  !frame.dominates(position,at){return fail()}
 target,ok:=typedIRRegionDirectTarget(b,f,transfer)
 if !ok||target==nil{return fail()}
 expression,src,_,ok:=ix.base.sourceLookup(transfer.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||src!=site.source{return fail()}
 call:=expression.(*ast.CallExpr)
 if !typedIRItoaSourceOrdinaryCall(f,call)||call.Ellipsis.IsValid()||len(call.Args)!=len(transfer.Inputs){return fail()}
 sig:=directFamilySignature(p,target.Signature)
 if sig==nil||sig.Variadic()||sig.Params().Len()!=len(call.Args){return fail()}
 ordinal:=-1
 for j,v:=range transfer.Inputs{if v==value{if ordinal>=0{return fail()};ordinal=j}}
 if ordinal<0||ast.Unparen(call.Args[ordinal])!=site.expression||!types.Identical(sig.Params().At(ordinal).Type(),site.signature)||
  !typedIRItoaClosedIncoming(b,f,target,call,at){return fail()}
 // Match every original data argument's source before transferring
 // the sampled callback. No arbitrary evaluation or reordering.
 x:=typedIRClosedIndexedSourceStorage(b,f,ix)
 x.operandBlock=at.block
 x.authenticated=map[typedIRStaticCallablePosition]bool{}
 callerEdges:=typedIRClosedIndexedEdges(f)
 var previous typedIRStaticCallablePosition
 for j,arg:=range call.Args{
  sample:=transfer.Inputs[j];pos:=ix.positions[sample]
  if previous.block!=0&&!ix.dominates(previous,pos){return fail()}
  if j==ordinal{
   if sample!=value||pos!=position{return fail()}
   x.authenticated[pos]=true
  }else{
   x.after=previous
   if callerEdges.uses[sample]!=1||!x.value(arg,sample,sig.Params().At(j).Type(),at,0,false){return fail()}
  }
  previous=pos
 }
 first:=at.index
 for pos:=range x.authenticated{if pos.block!=at.block||pos.index<0||pos.index>=at.index{return fail()};if pos.index<first{first=pos.index}}
 for j:=first;j<at.index;j++{if !x.authenticated[typedIRStaticCallablePosition{at.block,j}]{return fail()}}
 helperIx:=newTypedIRStaticCallableIndex(b,target,newTypedIRRecursiveMethodFileIndex(p))
 helperFrame:=newTypedIRRetainedMethodFrame(helperIx,census)
 formalIndex:=&typedIRRetainedFormalTransferIndex{bindings:b}
 formal,ok:=formalIndex.formalRoot(helperFrame,site.signature,ordinal)
 if !ok||formal==nil{return fail()}
 terminals,ok:=typedIRItoaFormalTerminals(b,target,helperFrame,formal,site.signature)
 if !ok{return fail()}
 return &typedIRItoaReferenceReceipt{site,target,call,at,typedIRMethodSiteCloneInstruction(transfer),ordinal,formal.slot,terminals},nil
}

// Fresh whole physical formation census, independently rebuilt before
// final emission. Direct and unit paths do not enter this receipt.
func(o *typedIRNumErrorOwner) collectItoaReferences()([]*typedIRItoaReferenceReceipt,error){
 if o==nil||o.q==nil||o.q.program==nil{return nil,fmt.Errorf("missing actual retained Itoa owner")}
 var out []*typedIRItoaReferenceReceipt
 for _,f:=range o.q.program.Functions{
  if f==nil{return nil,fmt.Errorf("missing actual retained Itoa caller")}
  for _,block:=range f.Blocks{for j,i:=range block.Instrs{
   if i.Op!=IRFuncRef||o.symbol(i.Symbol)!=o.itoa{continue}
   if len(out)!=0{return nil,irUnsupported(i.Span,"unproved multiple retained stock Itoa formations")}
   row,err:=o.proveItoaReference(f,block.ID,j);if err!=nil{return nil,err}
   out=append(out,row)
  }}
 }
 return out,nil
}

func(o *typedIRNumErrorOwner) revalidateItoaReferences()error{
 fresh,err:=o.collectItoaReferences();if err!=nil{return err}
 if len(fresh)!=len(o.itoaReferences){return fmt.Errorf("different final retained Itoa formation roster")}
 for j,row:=range fresh{if !o.itoaReferences[j].same(row){return fmt.Errorf("different final retained Itoa formal receipt")}}
 return nil
}
func(o *typedIRNumErrorOwner) itoaReferenceInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if err:=o.revalidateItoaReferences();err!=nil{return "",true,err}
 if len(o.itoaReferences)!=1{return "",true,irUnsupported(i.Span,"missing final retained Itoa formation")}
 site:=o.itoaReferences[0].ref
 if site.caller!=e.fn||site.program!=e.p||!reflect.DeepEqual(site.instruction,i)||
  !o.owns(e.p,site.source.Type,o.stock){return "",true,irUnsupported(i.Span,"different final retained Itoa formation")}
 t,ok,err:=e.callableSignature(site.typ);if err!=nil{return "",true,err}
 if !ok||len(t.Params)!=1||len(t.Results)!=1||t.Variadic{return "",true,irUnsupported(i.Span,"different retained Itoa callable ABI")}
 a,err:=e.rustType(t.Params[0]);if err!=nil{return "",true,err}
 r,err:=e.rustType(t.Results[0]);if err!=nil{return "",true,err}
 if a!="i64"||r!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different retained Itoa Rust carrier")}
 args,pattern,err:=e.callableClosureArgs(t);if err!=nil{return "",true,err}
 if len(args)!=1{return "",true,irUnsupported(i.Span,"different retained Itoa argument roster")}
 expression:=fmt.Sprintf(`crate::go_callable::Func::direct(|%s| format!("{}", %s).into_bytes())`,pattern,args[0])
 out,err:=e.callableAssign(i,expression)
 return out,true,err
}
