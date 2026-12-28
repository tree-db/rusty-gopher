package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// A source-only finite synchronous callable receipt. This does not
// activate a recovery owner, closure emitter, or runtime mode.
type typedIRRecoverSynchronousTarget struct{
 target *IRFunction
 formation,transfer typedIRRecoverSite
 value IRValueID
 captures []IRSymbolID
}
type typedIRRecoverSynchronousFormalReceipt struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 helper *IRFunction
 formal IRSymbolID
 argument int
 invocation typedIRRecoverSite
 registration,observerFormation typedIRRecoverSite
 observer *IRFunction
 observerCaptures []IRSymbolID
 targets []typedIRRecoverSynchronousTarget
}
type typedIRRecoverSynchronousPoint struct{
 site typedIRRecoverSite
 op IRInstr
}
type typedIRRecoverSynchronousFrame struct{
 points map[IRValueID]typedIRRecoverSynchronousPoint
 uses map[IRValueID]int
}
func typedIRRecoverSynchronousFrameCensus(f *IRFunction)(typedIRRecoverSynchronousFrame,bool){
 x:=typedIRRecoverSynchronousFrame{map[IRValueID]typedIRRecoverSynchronousPoint{},map[IRValueID]int{}}
 if f==nil{return x,false}
 for _,pl:=range f.Places[1:]{if pl.Base!=0{x.uses[pl.Base]++};if pl.Index!=0{x.uses[pl.Index]++}}
 for _,block:=range f.Blocks[1:]{
  for _,id:=range block.Term.Inputs{x.uses[id]++}
  for j,op:=range block.Instrs{
   if op.Callee!=0{x.uses[op.Callee]++}
   for _,id:=range op.Inputs{x.uses[id]++}
   for _,c:=range op.SelectCases{if c.Channel!=0{x.uses[c.Channel]++};if c.Send!=0{x.uses[c.Send]++}}
   for _,v:=range op.Results{if v==0||x.points[v].site.owner!=nil{return x,false};x.points[v]=typedIRRecoverSynchronousPoint{typedIRRecoverSite{f,block.ID,j},op}}
  }
 }
 return x,true
}
func typedIRRecoverSynchronousWhole(p *IRProgram,f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
 if p==nil||f==nil||id==0||int(id)>=len(f.Places)||slot==0||int(slot)>=len(p.Symbols){return false}
 pl:=f.Places[id];row:=p.Symbols[slot]
 return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&
    row.ID==slot&&row.Kind==IRSymbolVar&&!row.External&&!row.Global&&row.Package==f.Package&&pl.Type==row.Type
}
func typedIRRecoverSynchronousRoot(f *IRFunction,id IRPlaceID)IRSymbolID{
 for steps:=0;id!=0&&int(id)<len(f.Places)&&steps<len(f.Places);steps++{
  pl:=f.Places[id];if pl.ID!=id{return 0}
  if pl.Kind==IRPlaceSymbol{return pl.Symbol}
  id=pl.Parent
 }
 return 0
}
func typedIRRecoverSynchronousScalar(t types.Type)bool{
 if t==nil{return false}
 x,ok:=types.Unalias(t).Underlying().(*types.Basic)
 return ok&&x!=nil&&x.Info()&(types.IsBoolean|types.IsInteger|types.IsString)!=0&&x.Kind()!=types.UnsafePointer
}
func typedIRRecoverSynchronousBefore(a,b typedIRRecoverSite)bool{
 return a.owner!=nil&&a.owner==b.owner&&a.block!=0&&a.block==b.block&&a.index<b.index
}
func typedIRRecoverSynchronousClosureEffects(p *IRProgram,f *IRFunction,readOnly bool)bool{
 if p==nil||f==nil||f.Closure==0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0||f.Receiver!=0||f.ManualAdapter!=0||f.localResource!=nil{return false}
 captured,owned:=map[IRSymbolID]bool{},map[IRSymbolID]bool{}
 for _,group:=range [][]IRSymbolID{f.Captures,f.Locals}{for _,id:=range group{
  if id==0||int(id)>=len(p.Symbols)||owned[id]{return false}
  row:=p.Symbols[id]
  if row.ID!=id||row.Global||row.External||row.Kind!=IRSymbolVar||row.Package!=f.Package||
      !typedIRRecoverSynchronousScalar(typedIRMethodSiteType(p,row.Type)){return false}
  owned[id]=true
 }}
 for _,id:=range f.Captures{captured[id]=true}
 for _,pl:=range f.Places[1:]{
  if !owned[pl.Symbol]||!typedIRRecoverSynchronousWhole(p,f,pl.ID,pl.Symbol){return false}
 }
 census,ok:=typedIRRecoverSynchronousFrameCensus(f);if !ok{return false}
 anyType:=types.Universe.Lookup("any").Type()
 isAny:=func(v IRValueID)bool{return types.Identical(typedIRMethodSiteValueType(p,f,v),anyType)}
 scalar:=func(v IRValueID)bool{return typedIRRecoverSynchronousScalar(typedIRMethodSiteValueType(p,f,v))}
 opaque:=map[IRValueID]IROp{}
 var recoverCount int
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  switch op.Op{
  case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRIsNil:
  case IRBox:
   // Only a concrete scalar copied directly into the exact panic
   // argument. No opaque stored, dynamically asserted or escaped box.
   if len(op.Inputs)!=1||len(op.Results)!=1||len(op.Places)!=0||!scalar(op.Inputs[0])||!isAny(op.Results[0]){return false}
   opaque[op.Results[0]]=IRBox
  case IRCall:
   if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Callee!=0||op.Instance!=0||op.Receiver!=IRReceiverNone{return false}
   o,ok:=p.Symbols[op.Symbol].Object.(*types.Builtin)
   if !ok||o==nil||types.Universe.Lookup(o.Name())!=o{return false}
   switch o.Name(){
   case "print","println","panic":
   case "recover":
    if !readOnly||len(op.Inputs)!=0||len(op.Results)!=1||!isAny(op.Results[0])||!typedIRRecoverBuiltinSource(p,f,op,o){return false}
    opaque[op.Results[0]]=IRCall;recoverCount++
   default:return false
   }
  default:return false
  }
  if captured[op.Symbol]{return false}
  if op.Op==IRDeclare&&(!owned[op.Symbol]||captured[op.Symbol]){return false}
  for _,place:=range op.Places{
   if place==0||int(place)>=len(f.Places){return false}
   root:=typedIRRecoverSynchronousRoot(f,place)
   if !owned[root]||!typedIRRecoverSynchronousWhole(p,f,place,root)||len(op.Places)!=1||
       (op.Op!=IRLoad&&(op.Op!=IRStore||readOnly&&captured[root])){return false}
  }
 }}
 for _,v:=range f.Values[1:]{
  if scalar(v.ID){continue}
  kind,ok:=opaque[v.ID]
  if !ok||census.uses[v.ID]!=1{return false}
  found:=false
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,input:=range op.Inputs{if input==v.ID{
   if found||len(op.Inputs)!=1||op.Callee!=0||len(op.Places)!=0{return false}
   if kind==IRCall{
    if op.Op!=IRIsNil||len(op.Results)!=1||!scalar(op.Results[0]){return false}
   }else if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=types.Universe.Lookup("panic")||len(op.Results)!=0{return false}
   found=true
  }}}}
  if !found{return false}
 }
 if readOnly{return recoverCount==1}
 return recoverCount==0
}
func prepareTypedIRRecoverSynchronousFormalTargets(p *IRProgram,b *typedIRInstanceBindings,helper *IRFunction)(*typedIRRecoverSynchronousFormalReceipt,error){
 fail:=func(why string)(*typedIRRecoverSynchronousFormalReceipt,error){return nil,fmt.Errorf("unproved checked synchronous recovery formal: %s",why)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||helper==nil||p.Entry==0||p.Function(p.Entry)==helper||
    !typedIRChannelOrdinaryOwnership(p)||len(p.TestRoots)!=0||p.archiveSource!=nil||typedIRHasGoSource(p)||verifyTypedIR(p)!=nil{return fail("ordinary verified source graph")}
 if !typedIRStaticCallableFamilyBody(b,helper)||helper.Receiver!=0||helper.Closure!=0||helper.InitOwner||
    helper.Decl==nil||helper.Decl.Type==nil||helper.Decl.Type.TypeParams!=nil||len(helper.Results)!=0||len(helper.Captures)!=0||
    helper.ManualAdapter!=0||helper.localResource!=nil||helper.RangeDeferOwner!=0{return fail("exact receiverless helper")}
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Symbol!=p.Entry||entry.Entry==0||entry.InitOwner||entry.Closure!=0||entry.Decl==nil||entry.Decl.Name==nil||
    p.Entry==0||int(p.Entry)>=len(p.Symbols){return fail("canonical ordinary entry source")}
 entryOwner:=p.SourcePackage(entry.Package)
 entryObject,ok:=p.Symbols[entry.Symbol].Object.(*types.Func)
 if !ok||entryObject==nil||entryObject.Origin()!=entryObject||entryOwner==nil||entryOwner.Type==nil||entryOwner.Info==nil||
    entryObject.Pkg()!=entryOwner.Type||entryObject.Parent()!=entryOwner.Type.Scope()||
    entryOwner.Info.Defs[entry.Decl.Name]!=entryObject{return fail("canonical ordinary entry identity")}
 // A once-only helper transfer is relative to the single ordinary
 // command entry. No source call/func value alias or initializer
 // roster can make that entry callable as another physical frame.
 entryRef:=func(id IRSymbolID)bool{return id==entry.Symbol||id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==entryObject}
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Info==nil{return fail("complete actual entry source reference roster")}
  for _,object:=range pkg.Source.Info.Uses{if object==entryObject{return fail("other checked entry source reference")}}
  if entryRef(pkg.InitFunction){return fail("entry in package initializer roster")}
  for _,id:=range pkg.InitFuncs{if entryRef(id){return fail("entry in package initializer roster")}}
 }
 source:=p.SourcePackage(helper.Package)
 if source==nil||source.Info==nil||source.Type==nil||helper.Decl.Name==nil{return fail("missing checked helper owner")}
 info:=source.Info
 origin,ok:=p.Symbols[helper.Symbol].Object.(*types.Func)
 if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=source.Type||origin.Parent()!=source.Type.Scope()||info.Defs[helper.Decl.Name]!=origin{return fail("canonical helper object")}
 sig,ok:=origin.Type().(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Results().Len()!=0||sig.Params().Len()!=len(helper.Params){return fail("exact helper ABI")}
 var formalIDs []*ast.Ident
 if helper.Decl.Type.Params==nil{return fail("missing actual source formals")}
 for _,field:=range helper.Decl.Type.Params.List{
  if field==nil||len(field.Names)==0{return fail("unnamed source helper formal")}
  formalIDs=append(formalIDs,field.Names...)
 }
 if len(formalIDs)!=len(helper.Params){return fail("exact checked source formal arity")}
 argument:=-1;var formal *types.Var;var slot IRSymbolID
 for j,v:=range helper.Params{
  if v==0||int(v)>=len(p.Symbols){return fail("actual owned formal")}
  row:=p.Symbols[v];object,ok:=row.Object.(*types.Var)
  if !ok||object==nil||row.ID!=v||row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=helper.Package||
    formalIDs[j]==nil||formalIDs[j].Name=="_"||info.Defs[formalIDs[j]]!=object||
    sig.Params().At(j)!=object||b.locals[helper.Instance][object]!=v||!types.Identical(object.Type(),typedIRMethodSiteType(p,row.Type)){return fail("canonical formal object and slot")}
  if typedIRRecoverCallable(object.Type()){if argument>=0{return fail("multiple callable formals")};argument,formal,slot=j,object,v
  }else if !typedIRRecoverSynchronousScalar(object.Type()){return fail("unproved helper data formal")}
 }
 if argument<0||formal==nil||helper.Body==nil||len(helper.Body.List)!=2{return fail("direct registration and invocation source shape")}
 deferStmt,ok:=helper.Body.List[0].(*ast.DeferStmt)
 exprStmt,yes:=helper.Body.List[1].(*ast.ExprStmt)
 if !ok||!yes||deferStmt.Call==nil{return fail("direct registration and invocation source statements")}
 literal,ok:=ast.Unparen(deferStmt.Call.Fun).(*ast.FuncLit)
 call,yes:=ast.Unparen(exprStmt.X).(*ast.CallExpr)
 if !ok||!yes||len(call.Args)!=0||call.Ellipsis.IsValid()||len(deferStmt.Call.Args)!=0||deferStmt.Call.Ellipsis.IsValid(){return fail("direct zero-argument literal and formal invocation")}
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||info.Uses[id]!=formal{return fail("actual immutable formal invocation")}
 ref,ok:=b.Graph.Resolve(helper.Instance,call.Fun)
 if !ok||ref.Kind!=typedIRIndirectFunction||ref.Signature==nil||!types.Identical(ref.Signature,formal.Type()){return fail("exact checked indirect formal target")}
 for sourceID,object:=range info.Uses{if object==formal&&sourceID!=id{return fail("other checked formal source occurrence")}}
 for _,group:=range [][]IRSymbolID{helper.Locals,helper.Results,helper.Captures,helper.CapturedCells}{for _,v:=range group{
  if v==slot||v!=0&&int(v)<len(p.Symbols)&&p.Symbols[v].Object==formal{return fail("other formal storage owner")}
 }}
 // Every physical helper and target symbol reference is observed
 // independently of source traversal order.
 refs:=map[IRSymbolID][]typedIRRecoverSynchronousPoint{}
 frames:=map[*IRFunction]typedIRRecoverSynchronousFrame{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return fail("actual generated frame roster")}
  x,ok:=typedIRRecoverSynchronousFrameCensus(f);if !ok{return fail("unique physical definition census")};frames[f]=x
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   switch op.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return fail("worker outside synchronous receipt")}
   if op.Symbol!=0{
    if int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].ID!=op.Symbol{return fail("actual physical symbol")}
    if entryRef(op.Symbol){return fail("other physical entry reference")}
    if p.Symbols[op.Symbol].Kind==IRSymbolFunc{refs[op.Symbol]=append(refs[op.Symbol],typedIRRecoverSynchronousPoint{typedIRRecoverSite{f,block.ID,j},op})}
   }
  }}
 }
 locate:=func(f *IRFunction,kind IROp,span IRSpan)(typedIRRecoverSynchronousPoint,bool){
  var out typedIRRecoverSynchronousPoint
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==kind&&op.Span==span{
    if out.site.owner!=nil{return out,false};out=typedIRRecoverSynchronousPoint{typedIRRecoverSite{f,block.ID,j},op}
   }
  }}
  return out,out.site.owner!=nil
 }
 reg,ok:=locate(helper,IRDefer,p.SpanNode(deferStmt.Call));invoke,yes:=locate(helper,IRCall,p.SpanNode(call))
 if !ok||!yes||!typedIRRecoverSynchronousBefore(reg.site,invoke.site)||typedIRRecoverBlockReentered(helper,reg.site.block)||
    reg.op.Symbol!=0||reg.op.Callee==0||len(reg.op.Inputs)!=0||len(reg.op.Results)!=0||len(reg.op.Places)!=0||
    invoke.op.Symbol!=0||invoke.op.Callee==0||len(invoke.op.Inputs)!=0||len(invoke.op.Results)!=0||len(invoke.op.Places)!=0{return fail("ordered actual registration and indirect invocation")}
 hx:=frames[helper];loaded:=hx.points[invoke.op.Callee]
 if !typedIRRecoverSynchronousBefore(loaded.site,invoke.site)||loaded.op.Op!=IRLoad||
    len(loaded.op.Results)!=1||loaded.op.Results[0]!=invoke.op.Callee||len(loaded.op.Inputs)!=0||len(loaded.op.Places)!=1||
    !typedIRRecoverSynchronousWhole(p,helper,loaded.op.Places[0],slot)||hx.uses[invoke.op.Callee]!=1||
    !types.Identical(typedIRMethodSiteValueType(p,helper,invoke.op.Callee),formal.Type())||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,invoke.op.Type),formal.Type()){return fail("actual immutable formal load and sole invocation")}
 for _,block:=range helper.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Symbol==slot{return fail("direct formal storage operation")}
  for _,place:=range op.Places{if typedIRRecoverSynchronousRoot(helper,place)==slot{
   if block.ID!=loaded.site.block||j!=loaded.site.index||op.Op!=IRLoad{return fail("additional formal storage effect")}
  }}
  if (op.Op==IRCall||op.Op==IRDefer)&&(block.ID!=invoke.site.block||j!=invoke.site.index)&&(block.ID!=reg.site.block||j!=reg.site.index){return fail("additional helper call/registration")}
 }}
 formed:=func(owner *IRFunction,lit *ast.FuncLit,v IRValueID,use typedIRRecoverSite,readonly bool)(*IRFunction,typedIRRecoverSite,[]IRSymbolID,bool){
  x:=frames[owner];pt:=x.points[v];op:=pt.op
  if !typedIRRecoverSynchronousBefore(pt.site,use)||typedIRRecoverBlockReentered(owner,pt.site.block)||op.Op!=IRMakeClosure||
    op.Span!=p.SpanNode(lit)||len(op.Results)!=1||op.Results[0]!=v||x.uses[v]!=1{return nil,typedIRRecoverSite{},nil,false}
  target,signature,err:=typedIRWorkerLocalClosure(b,owner,op)
  if err!=nil||target==nil||!typedIRRecoverCallable(signature)||!typedIRWorkerLocalCells(b,owner)||
     !typedIRStaticCallableFamilyBody(b,target)||!typedIRRecoverSynchronousClosureEffects(p,target,readonly){return nil,typedIRRecoverSite{},nil,false}
  c:=b.Graph.Closure(op.Closure)
  if c==nil||c.Literal!=lit||c.Parent!=owner.Closure||c.Instance!=owner.Instance||c.Signature==nil||len(c.Captures)!=len(target.Captures){return nil,typedIRRecoverSite{},nil,false}
  if len(refs[target.Symbol])!=1||refs[target.Symbol][0].site!=pt.site{return nil,typedIRRecoverSite{},nil,false}
  for j,cap:=range c.Captures{
   row:=p.Symbols[target.Captures[j]]
   if cap.Var==nil||!cap.SharedCell||b.Graph.captureFrame(owner.Instance,cap)!=owner.Decl||
      row.Object!=cap.Var||!typedIRRecoverSynchronousScalar(cap.Type){return nil,typedIRRecoverSite{},nil,false}
   if readonly{
    owned:=false
    for _,formalSlot:=range owner.Params{if formalSlot==target.Captures[j]&&formalSlot!=slot{owned=true}}
    if !owned{return nil,typedIRRecoverSite{},nil,false}
   }
  }
  return target,pt.site,append([]IRSymbolID(nil),target.Captures...),true
 }
 observer,formation,captures,ok:=formed(helper,literal,reg.op.Callee,reg.site,true)
 if !ok||observer==nil{return fail("actual directly deferred captured observer")}
 if formation.block!=helper.Entry||reg.site.block!=helper.Entry||loaded.site.block!=helper.Entry||invoke.site.block!=helper.Entry||
    formation.index!=0||reg.site.index!=1||loaded.site.index!=2||invoke.site.index!=3||len(helper.Blocks)!=2||len(helper.Blocks[helper.Entry].Instrs)!=4{
  return fail("complete direct helper operation roster")
 }
 term:=helper.Blocks[helper.Entry].Term
 if term.Kind!=IRReturn||len(term.Inputs)!=0||len(term.Targets)!=0||term.UseResultSlots{return fail("exact direct helper return")}
 receipt:=&typedIRRecoverSynchronousFormalReceipt{program:p,bindings:b,helper:helper,formal:slot,argument:argument,invocation:invoke.site,
  registration:reg.site,observerFormation:formation,observer:observer,observerCaptures:captures}
 callers:=refs[helper.Symbol]
 if len(callers)==0||len(callers)>32{return fail("bounded actual caller reference roster")}
 seenSource:=map[*ast.Ident]bool{};seenTargets:=map[*IRFunction]bool{}
 for _,ref:=range callers{
  owner:=ref.site.owner;op:=ref.op
  // Initial source profile: direct entry calls only; no recursive
  // caller, unbounded reentry, function reference, or hidden helper.
  if owner==nil||owner.Symbol!=p.Entry||owner.Package!=helper.Package||owner.Closure!=0||
    !typedIRStaticCallableFamilyBody(b,owner)||op.Op!=IRCall||op.Callee!=0||len(op.Results)!=0||
    typedIRRecoverBlockReentered(owner,ref.site.block){return fail("non-synchronous helper reference")}
  target,ok:=typedIRRegionDirectTarget(b,owner,op)
  if !ok||target!=helper{return fail("actual direct source helper target")}
  e,_,_,ok:=typedIRWorkerLocalSource(b,owner,op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok{return fail("unique actual caller source")}
  actual:=e.(*ast.CallExpr)
  // In particular a deferred source call has the same CallExpr span
  // and callable samples; changing the physical opcode must not make
  // it an immediate transfer.
  parents:=parentNodes(owner.Body)
  var expression ast.Expr=actual
  for depth:=0;depth<16;depth++{
   par,ok:=parents[expression].(*ast.ParenExpr);if !ok{break}
   if par.X!=expression{return fail("different exact caller source expression")};expression=par
  }
  statement,ok:=parents[expression].(*ast.ExprStmt)
  if !ok||statement.X!=expression{return fail("checked immediate caller expression statement")}
  use,ok:=ast.Unparen(actual.Fun).(*ast.Ident)
  if !ok||info.Uses[use]!=origin||seenSource[use]||actual.Ellipsis.IsValid()||
     len(actual.Args)!=len(helper.Params)||len(op.Inputs)!=len(actual.Args){return fail("actual checked helper reference and argument count")}
  seenSource[use]=true
  lit,ok:=ast.Unparen(actual.Args[argument]).(*ast.FuncLit)
  if !ok{return fail("actual direct literal argument")}
  callback,constructed,slots,ok:=formed(owner,lit,op.Inputs[argument],ref.site,false)
  if !ok||callback==observer||seenTargets[callback]{return fail("unique direct nonescaping callback constructor")}
  // Admit only simple actual scalar compile-time argument values in
  // the first source proof; verify their exact source order and value.
  last:=-1
  for j,v:=range op.Inputs{
   pt:=frames[owner].points[v]
   if !typedIRRecoverSynchronousBefore(pt.site,ref.site)||pt.site.index<=last||pt.op.Span!=p.SpanNode(ast.Unparen(actual.Args[j])){return fail("actual argument sample order")}
   last=pt.site.index
   if j==argument{if pt.site!=constructed{return fail("different selected callback operand")};continue}
   tv:=info.Types[ast.Unparen(actual.Args[j])]
   if tv.Value==nil||pt.op.Op!=IRConst||pt.op.Constant==nil||pt.op.Constant.Kind()!=tv.Value.Kind()||
      !constant.Compare(pt.op.Constant,token.EQL,tv.Value)||len(pt.op.Inputs)!=0||len(pt.op.Places)!=0||
      len(pt.op.Results)!=1||pt.op.Results[0]!=v{return fail("exact scalar source constant argument")}
  }
  seenTargets[callback]=true
  receipt.targets=append(receipt.targets,typedIRRecoverSynchronousTarget{callback,constructed,ref.site,op.Inputs[argument],slots})
 }
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Info==nil{return fail("actual complete helper source references")}
  for id,object:=range pkg.Source.Info.Uses{if object==origin&&!seenSource[id]{return fail("other helper source reference")}}
 }
 return receipt,nil
}
