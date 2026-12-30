package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Bare diagnostic addresses are not the recursive ordinary %v pointer
// aggregate profile, and do not authorize address arithmetic or a
// different carrier. The selected complete command is worker-free.
func typedIRFmtPointerAddressSpec(s *typedIRFmtSpec)bool{
 return s!=nil&&s.verb=='p'&&s.flags==0&&s.width==-1&&s.precision==-1
}
func typedIRFmtPointerAddressNonzero(t types.Type,budget *int,depth int)bool{
 if t==nil||depth>16||*budget<=0{return false};*budget--
 switch u:=types.Unalias(t).Underlying().(type){
 case *types.Basic:return typedIRFmtDefaultScalar(t)&&u.Info()&types.IsUntyped==0
 case *types.Pointer:return true // ordinary owned Ptr has nonzero storage
 case *types.Struct:
  for i:=0;i<u.NumFields();i++{if typedIRFmtPointerAddressNonzero(u.Field(i).Type(),budget,depth+1){return true}}
 case *types.Array:return u.Len()>0&&typedIRFmtPointerAddressNonzero(u.Elem(),budget,depth+1)
 }
 return false
}
func typedIRFmtPointerAddressType(p *IRProgram,t types.Type)bool{
 if p==nil||t==nil||p.IntBits!=64||p.GoSizes==nil||p.StockProfile==nil||
  p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
  p.StockProfile.GoAMD64!="v1"||!typedIRFmtPlainPointerProgram(p){return false}
 ptr,ok:=types.Unalias(t).(*types.Pointer)
 if !ok||typedIRFmtChildMethods(t){return false}
 layout,ok:=concreteGoMemoryLayout(ptr.Elem(),p.GoSizes)
 budget:=256
 return ok&&layout.Width>0&&typedIRFmtPointerAddressNonzero(ptr.Elem(),&budget,0)
}

// Diagnostic address equality is a cross-site property. The existing
// Ptr carrier reports actual Rust storage locations, not a Go-layout
// byte offset. Distinct nonzero source objects cannot overlap, but a
// parent and a projected Go field/element may share the same address.
// Rust's default record layout can choose a different zero-offset
// field, so no pair with possible cross-type storage aliasing is
// admitted by this diagnostic leaf without a separate layout receipt.
type typedIRFmtAddressObservation struct {
 pointee types.Type
 sliceData bool
}
func typedIRFmtAddressPotentialConversion(a,b types.Type)bool{
 return types.Identical(a,b)||types.ConvertibleTo(types.NewPointer(a),types.NewPointer(b))||
  types.ConvertibleTo(types.NewPointer(b),types.NewPointer(a))
}
func typedIRFmtAddressContains(a,b types.Type,includeZeroArray bool,budget *int,depth int)(bool,bool){
 if a==nil||b==nil||*budget<=0||depth>64{return false,false};*budget--
 if typedIRFmtAddressPotentialConversion(a,b){return true,true}
 switch x:=types.Unalias(a).Underlying().(type){
 case *types.Struct:
  // All by-value fields, not just Go's zero-offset field. A Rust
  // layout may place a different nonzero field first.
  for j:=0;j<x.NumFields();j++{
   related,ok:=typedIRFmtAddressContains(x.Field(j).Type(),b,includeZeroArray,budget,depth+1)
   if !ok||related{return related,ok}
  }
 case *types.Array:
  // Distinct array-length views may start at the same live slice
  // element. No array-view layout inference is introduced here.
  if y,ok:=types.Unalias(b).Underlying().(*types.Array);ok&&
   typedIRFmtAddressPotentialConversion(x.Elem(),y.Elem()){return true,true}
  // An observed legacy printed slice's nonnil empty array backing
  // can report the array place address even for [0]T. That address
  // can overlap an enclosing Go object; Rust layout need not preserve
  // that relationship. Do not treat zero-length arrays as containing
  // actual elements for ordinary pointer-only observations.
  if x.Len()>0||includeZeroArray{return typedIRFmtAddressContains(x.Elem(),b,includeZeroArray,budget,depth+1)}
 }
 return false,true
}
func typedIRFmtAddressPairDisjoint(a,b typedIRFmtAddressObservation)bool{
 if a.pointee==nil||b.pointee==nil{return false}
 if types.Identical(a.pointee,b.pointee){
  // The actual same concrete nonzero ordinary Ptr representation
  // preserves aliases. A legacy printed slice header has a separate
  // zero-cap/one-past data-address regime: no new cross-renderer alias
  // certificate for it comes from this pointer-only formatter.
  return !a.sliceData&&!b.sliceData
 }
 budget:=1024
 related,ok:=typedIRFmtAddressContains(a.pointee,b.pointee,b.sliceData,&budget,0)
 if !ok||related{return false}
 related,ok=typedIRFmtAddressContains(b.pointee,a.pointee,a.sliceData,&budget,0)
 return ok&&!related
}

// Legacy slice diagnostics report a data address, not an address of
// a descriptor. Even unequal scalar element types do not prove
// disjointness if a zero-length array field supplies the backing:
// it may share a Go address with a sibling of an unrelated type.
// In a command that also admits bare %p, require actual distinct,
// nonempty fresh owned slice backing, with exact source and physical
// custody. This is not a new slice renderer or a capacity proof;
// the existing builtin diagnostic independently checks those.
func(q *typedIRInterfacePlanner) fmtPointerAddressOwnedSlice(f *IRFunction,call IRInstr,ordinal int,actual types.Type)bool{
 if q==nil||q.program==nil||q.familyBindings==nil||f==nil||actual==nil{return false}
 p,b:=q.program,q.familyBindings
 if b.Program!=p||b.Graph==nil||p.Function(f.Symbol)!=f||f.Closure!=0||f.InitOwner||
  f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||f.ManualAdapter!=0||
  ordinal<0||ordinal>=len(call.Inputs)||call.Op!=IRCall||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||
  !typedIRRetainedPlainLocalEffect(call)||len(call.Places)!=0||len(call.Results)!=0{return false}
 builtin:=p.Symbols[call.Symbol].Object
 if builtin!=types.Universe.Lookup("print")&&builtin!=types.Universe.Lookup("println"){return false}
 slice,ok:=types.Unalias(actual).Underlying().(*types.Slice)
 if !ok{return false}
 leaf,ok:=types.Unalias(slice.Elem()).Underlying().(*types.Basic)
 if !ok||leaf.Info()&types.IsUntyped!=0||leaf.Kind()==types.UnsafePointer||leaf.Kind()==types.Invalid{return false}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source==nil||ix.base.source.Info==nil{return false}
 src:=ix.base.source;info:=src.Info
 expression,owner,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{
  c,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||c.Ellipsis.IsValid(){return false}
  id,ok:=ast.Unparen(c.Fun).(*ast.Ident)
  return ok&&info.Uses[id]==builtin
 })
 if !ok||owner!=src{return false}
 source,ok:=ast.Unparen(expression).(*ast.CallExpr)
 if !ok||len(source.Args)!=len(call.Inputs){return false}
 at:=typedIRStaticCallablePosition{};occurrences:=0
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if reflect.DeepEqual(op,call){at=typedIRStaticCallablePosition{block.ID,j};occurrences++}
 }}
 if occurrences!=1||at.block==0{return false}
 value:=call.Inputs[ordinal]
 census,err:=q.nativeFmtDomainCensus(f);if err!=nil{return false}
 // The existing census counts actual place/term/ordinary operands.
 // Include selection-packet uses in the fresh transfer receipt too.
 uses:=func(id IRValueID)int{
  n:=census.uses[id]
  for _,block:=range f.Blocks{for _,op:=range block.Instrs{for _,c:=range op.SelectCases{
   if c.Channel==id{n++};if c.Send==id{n++}
  }}}
  return n
 }
 storage:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:src,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 arg:=ast.Unparen(source.Args[ordinal])
 if uses(value)!=1||!typedIRMethodSiteIdentical(storage.actual(arg),actual)||
  !storage.value(arg,value,actual,at,0,false){return false}
 fresh:=func(literal *ast.CompositeLit,v IRValueID,before typedIRStaticCallablePosition)bool{
  if literal==nil||len(literal.Elts)==0||uses(v)!=1{return false}
  op,ok:=ix.producer(v)
  return ok&&op.Op==IRComposite&&op.Index>0&&
   storage.value(literal,v,actual,before,0,false)
 }
 if literal,ok:=arg.(*ast.CompositeLit);ok{return fresh(literal,value,at)}
 ident,ok:=arg.(*ast.Ident);if !ok{return false}
 variable,ok:=info.Uses[ident].(*types.Var)
 if !ok||variable==nil||variable.Pkg()!=src.Type||variable.Parent()==src.Type.Scope(){return false}
 slot:=b.locals[f.Instance][variable]
 if slot==0||int(slot)>=len(p.Symbols)||!census.locals[slot]||census.escaped[slot]||
  f.Receiver==slot{return false}
 sym:=p.Symbols[slot]
 if sym.ID!=slot||sym.Object!=variable||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||
  sym.Global||sym.External||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sym.Type),actual){return false}
 var definition *ast.Ident
 for id,obj:=range info.Defs{if obj==variable{if definition!=nil{return false};definition=id}}
 if definition==nil{return false}
 reads:=0
 for id,obj:=range info.Uses{if obj==variable{if id!=ident{return false};reads++}}
 if reads!=1{return false}
 // One source-local short declaration or explicit one-name variable
 // initializer; no descriptor rebind, alias, view, escape or forwarding.
 var declNode ast.Node
 var literal *ast.CompositeLit
 declarations:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  var rhs ast.Expr
  switch s:=n.(type){
  case *ast.AssignStmt:
   if s.Tok==token.DEFINE&&len(s.Lhs)==1&&len(s.Rhs)==1&&ast.Unparen(s.Lhs[0])==definition{rhs=s.Rhs[0]}
  case *ast.ValueSpec:
   if len(s.Names)==1&&len(s.Values)==1&&s.Names[0]==definition{rhs=s.Values[0]}
  }
  if rhs!=nil{declarations++;literal,_=ast.Unparen(rhs).(*ast.CompositeLit);declNode=n}
  return true
 })
 if declarations!=1||literal==nil||declNode==nil{return false}
 localCount:=0
 for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results,f.Captures,f.CapturedCells}{
  for _,id:=range ids{if id==slot{if group!=0{return false};localCount++}}
 }
 if localCount!=1{return false}
 for _,other:=range p.Functions{
  if other==nil{return false}
  if other==f{continue}
  for _,group:=range [][]IRSymbolID{other.Captures,other.CapturedCells}{
   for _,id:=range group{if id==slot{return false}}
  }
  for _,pl:=range other.Places{if pl.Symbol==slot{return false}}
  for _,block:=range other.Blocks{for _,op:=range block.Instrs{if op.Symbol==slot{return false}}}
 }
 declSpan,writeSpan,readSpan:=p.SpanNode(declNode),p.SpanNode(definition),p.SpanNode(ident)
 var stored IRValueID
 var declaration,store,load typedIRStaticCallablePosition
 places:=map[IRPlaceID]IRSpan{}
 for j,pl:=range f.Places[1:]{
  if pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols)&&p.Symbols[pl.Symbol].Object==variable&&pl.Symbol!=slot{return false}
  if pl.Symbol!=slot{continue}
  if pl.ID!=IRPlaceID(j+1)||pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
   pl.Span!=writeSpan&&pl.Span!=readSpan{return false}
  places[pl.ID]=pl.Span
 }
 if len(places)!=2{return false}
 for _,pl:=range f.Places{if _,ok:=places[pl.Parent];ok{return false}}
 used:=map[IRPlaceID]bool{}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==variable{
   if op.Symbol!=slot||declaration.block!=0||
    !reflect.DeepEqual(op,IRInstr{Op:IRDeclare,Symbol:slot,Type:sym.Type,Span:declSpan}){return false}
   declaration=pos
  }
  for _,pid:=range op.Places{
   span,ok:=places[pid];if !ok{continue}
   if used[pid]||len(op.Places)!=1{return false};used[pid]=true
   switch op.Op{
   case IRStore:
    if span!=writeSpan||store.block!=0||len(op.Inputs)!=1||
     !reflect.DeepEqual(op,IRInstr{Op:IRStore,Inputs:[]IRValueID{op.Inputs[0]},Places:[]IRPlaceID{pid},Span:declSpan}){return false}
    stored=op.Inputs[0];store=pos
   case IRLoad:
    if span!=readSpan||load.block!=0||
     !reflect.DeepEqual(op,IRInstr{Op:IRLoad,Results:[]IRValueID{value},Places:[]IRPlaceID{pid},Type:sym.Type,Span:readSpan}){return false}
    load=pos
   default:return false
   }
  }
 }}
 return len(used)==2&&declaration.block!=0&&store.block==declaration.block&&store.index==declaration.index+1&&
  load.block!=0&&ix.dominates(store,load)&&ix.dominates(load,at)&&stored!=0&&
  typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,stored),actual)&&fresh(literal,stored,declaration)
}

// Collect the actual raw address observations, not every pointer type
// in the program. Ordinary %v pointer aggregate formatting renders the
// live pointee with an ampersand; it is not a raw-address renderer.
// Existing builtin print/println can additionally emit raw Ptr or
// Slice data addresses, including an ordinary deferred print. This
// read-only census is used before source admission and at fresh
// finalized emission; never cache it across mutable IR.
func(q *typedIRInterfacePlanner) fmtPointerAddressObservations()([]typedIRFmtAddressObservation,bool){
 if q==nil||q.program==nil{return nil,false}
 p:=q.program
 imported,err:=q.actualStockPackage("fmt")
 if err!=nil||imported==nil||!imported.Complete(){return nil,false}
 var observations []typedIRFmtAddressObservation
 add:=func(elem types.Type,slice bool)bool{
  layout,ok:=concreteGoMemoryLayout(elem,p.GoSizes)
  if !ok||layout.Width<=0{return false}
  for _,old:=range observations{if old.sliceData==slice&&types.Identical(old.pointee,elem){return true}}
  if len(observations)>=128{return false}
  observations=append(observations,typedIRFmtAddressObservation{elem,slice})
  return true
 }
 foundPointer:=false
 for _,f:=range p.Functions{
  if f==nil||len(f.Values)==0{return nil,false}
  for _,value:=range f.Values[1:]{
   if value.Type==0||int(value.Type)>=len(p.Types)||p.Types[value.Type].ID!=value.Type{return nil,false}
   // The physical iterator carrier is selected by its IR kind, not
   // by the absence of Go metadata. The receipt independently
   // requires the synthetic type's Go field to be nil.
   if p.Types[value.Type].Kind==IRTypeRangeState{
    if !typedIRClosedOrdinaryRangeState(p,q.familyBindings,f,value){return nil,false}
    continue
   }
   actual:=typedIRMethodSiteValueType(p,f,value.ID)
   if actual==nil{return nil,false}
   if basic,ok:=types.Unalias(actual).Underlying().(*types.Basic);ok&&basic.Kind()==types.UnsafePointer{return nil,false}
  }
  var census *typedIRFmtDomain
  for _,block:=range f.Blocks{for _,call:=range block.Instrs{
   if call.Symbol==0||int(call.Symbol)>=len(p.Symbols){continue}
   object:=p.Symbols[call.Symbol].Object
   if object!=nil&&object.Pkg()!=nil&&object.Pkg().Path()=="unsafe"{return nil,false}
   if object==types.Universe.Lookup("print")||object==types.Universe.Lookup("println"){
    if call.Op!=IRCall&&call.Op!=IRDefer{return nil,false}
    for ordinal,input:=range call.Inputs{
     actual:=typedIRMethodSiteValueType(p,f,input)
     if actual==nil{return nil,false}
     switch base:=types.Unalias(actual).Underlying().(type){
     case *types.Pointer:if !add(base.Elem(),false){return nil,false}
     case *types.Slice:if !q.fmtPointerAddressOwnedSlice(f,call,ordinal,actual)||!add(base.Elem(),true){return nil,false}
     }
    }
    continue
   }
   fn,ok:=object.(*types.Func)
   if !ok||fn.Pkg()!=imported||fn.Origin()!=fn||
    imported.Scope().Lookup(fn.Name())!=fn||fn.Name()!="Printf"&&fn.Name()!="Sprintf"{continue}
   if call.Op!=IRCall||len(call.Inputs)!=2{return nil,false}
   if census==nil{census,err=q.nativeFmtDomainCensus(f);if err!=nil{return nil,false}}
   format,e:=census.formatLiteral(call.Inputs[0],map[IRValueID]bool{})
   packed,e2:=census.packedValues(call.Inputs[1])
   if e!=nil||e2!=nil{return nil,false}
   pieces,e:=parseTypedIRFmtMode(format,len(packed),false)
   if e!=nil{return nil,false}
   for _,piece:=range pieces{
    if piece.index<0||piece.spec.verb!='p'{continue}
    if piece.index>=len(packed)||!typedIRFmtPointerAddressSpec(&piece.spec){return nil,false}
    box,ok:=census.defs[packed[piece.index]]
    if !ok||box.Op!=IRBox||len(box.Inputs)!=1{return nil,false}
    sample:=typedIRMethodSiteValueType(p,f,box.Inputs[0])
    if sample==nil{return nil,false}
    ptr,ok:=types.Unalias(sample).(*types.Pointer)
    if !ok||!typedIRFmtPointerAddressType(p,sample)||!add(ptr.Elem(),false){return nil,false}
    foundPointer=true
   }
  }}
 }
 if !foundPointer{return nil,false}
 return observations,true
}
func(q *typedIRInterfacePlanner) fmtPointerAddressCompatible()bool{
 observations,ok:=q.fmtPointerAddressObservations();if !ok{return false}
 for j,a:=range observations{for _,b:=range observations[:j]{
  if !typedIRFmtAddressPairDisjoint(a,b){return false}
 }}
 return true
}

// The existing domain reaches the actual direct box with its unique
// active value and origin. Do not inherit this diagnostic permission
// through a forwarded interface, conversion, or stored dynamic value.
func(d *typedIRFmtDomain) pointerAddressOperand(actual *typedIRDynamicType,origin IRValueID)bool{
 if d==nil||d.q==nil||actual==nil||origin==0||len(d.active)!=1||!typedIRFmtPointerAddressSpec(d.spec)||
  !typedIRFmtPointerAddressType(d.q.program,actual.Go){return false}
 var boxed IRValueID
 for v:=range d.active{boxed=v}
 op,ok:=d.defs[boxed]
 if !ok||op.Op!=IRBox||len(op.Inputs)!=1||op.Inputs[0]!=origin{return false}
 var site IRInstr
 found:=0
 for _,block:=range d.fn.Blocks[1:]{for _,call:=range block.Instrs{
  if call.Op!=IRCall||len(call.Inputs)!=2{continue}
  pack,ok:=d.defs[call.Inputs[1]]
  if !ok||pack.Op!=IRComposite{continue}
  for _,v:=range pack.Inputs{if v==boxed{found++;site=call}}
 }}
 return found==1&&d.pointerAddressSite(site,boxed,origin,actual.Go,*d.spec)&&d.q.fmtPointerAddressCompatible()
}

// Rejoin precisely the original canonical call, literal and positional
// box/pack, including the sampled pointer's actual source storage. The
// only new address-to-text consumer is a terminal diagnostic: discarded
// Printf, or direct Sprintf immediately consumed by builtin panic.
func(d *typedIRFmtDomain) pointerAddressSite(call IRInstr,boxed,origin IRValueID,want types.Type,spec typedIRFmtSpec)bool{
 if d==nil||d.q==nil||d.fn==nil||d.q.program==nil||!typedIRFmtPointerAddressSpec(&spec){return false}
 q,p,f:=d.q,d.q.program,d.fn
 b:=q.familyBindings
 if b==nil||b.Program!=p||b.Graph==nil||p.Function(f.Symbol)!=f||!typedIRFmtPointerAddressType(p,want)||
  call.Op!=IRCall||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||call.Callee!=0||call.Closure!=0||
  call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.Places)!=0||len(call.FieldPath)!=0||
  call.Spread||call.Ellipsis||call.Token!=token.ILLEGAL||call.Constant!=nil||call.Index!=0||
  call.BoundMask!=0||len(call.CompositeKeys)!=0||len(call.SelectCases)!=0||call.SelectDefault||len(call.Inputs)!=2||
  checkTypedIRStockExternalInstance(p,b,call)!=nil{return false}
 imported,e:=q.actualStockPackage("fmt")
 row:=p.Symbols[call.Symbol]
 method,ok:=row.Object.(*types.Func)
 if e!=nil||imported==nil||!imported.Complete()||!ok||method==nil||method.Pkg()!=imported||
  method.Origin()!=method||imported.Scope().Lookup(method.Name())!=method||!row.External{return false}
 if method.Name()!="Printf"&&method.Name()!="Sprintf"{return false}
 sig,ok:=method.Type().(*types.Signature)
 if !ok||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,call.Type),sig){return false}
 args:=[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())}
 if method.Name()=="Printf"{
  if !irStdSignature(sig,true,args,[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()})||len(call.Results)!=0{return false}
 }else if !irStdSignature(sig,true,args,[]types.Type{types.Typ[types.String]})||len(call.Results)!=1||
  !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,call.Results[0]),types.Typ[types.String]){return false}
 phase:=newTypedIRDirectSprintPhase(q)
 if phase==nil{return false}
 expr,src,inst,ok:=phase.sourceLookup(q,f,call.Span,func(expr ast.Expr)bool{
  c,yes:=ast.Unparen(expr).(*ast.CallExpr)
  if !yes||c.Ellipsis.IsValid(){return false}
  ref,yes:=b.Graph.Resolve(f.Instance,c.Fun)
  return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==method&&ref.Instance==call.Instance&&
   ref.Signature!=nil&&types.Identical(ref.Signature,sig)
 })
 if !ok||src==nil||src.Info==nil||inst==nil||src!=p.SourcePackage(f.Package){return false}
 source,ok:=ast.Unparen(expr).(*ast.CallExpr)
 if !ok||len(source.Args)<2{return false}
 fmtLit,ok:=ast.Unparen(source.Args[0]).(*ast.BasicLit)
 tv:=src.Info.Types[ast.Unparen(source.Args[0])]
 if !ok||fmtLit.Kind!=token.STRING||tv.Value==nil||tv.Value.Kind()!=constant.String{return false}
 format,err:=d.formatLiteral(call.Inputs[0],map[IRValueID]bool{})
 values,e2:=d.packedValues(call.Inputs[1])
 if err!=nil||e2!=nil||format!=constant.StringVal(tv.Value)||len(values)!=len(source.Args)-1{return false}
 formatOp,ok:=d.defs[call.Inputs[0]]
 if !ok||formatOp.Op!=IRConst||formatOp.Constant==nil||formatOp.Constant.Kind()!=constant.String||
  !constant.Compare(tv.Value,token.EQL,formatOp.Constant)||len(formatOp.Results)!=1||formatOp.Results[0]!=call.Inputs[0]||
  formatOp.Span!=p.SpanNode(fmtLit){return false}
 pieces,e:=parseTypedIRFmtMode(format,len(values),false);if e!=nil{return false}
 ordinal:=-1
 for j,v:=range values{if v==boxed{if ordinal>=0{return false};ordinal=j}}
 if ordinal<0||d.uses[boxed]!=1||d.uses[call.Inputs[1]]!=1{return false}
 selected:=0
 for _,piece:=range pieces{if piece.index==ordinal&&piece.spec==spec{selected++}}
 if selected==0{return false}
 box,ok:=d.defs[boxed];pack,pok:=d.defs[call.Inputs[1]]
 plainPack:=pack;plainPack.Index=0;plainPack.CompositeKeys=nil
 anyType:=types.Universe.Lookup("any").Type()
 if !ok||!pok||box.Op!=IRBox||box.Symbol!=0||!typedIRRetainedPlainLocalEffect(box)||box.Span!=call.Span||
  len(box.Places)!=0||len(box.Inputs)!=1||box.Inputs[0]!=origin||len(box.Results)!=1||box.Results[0]!=boxed||
  !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),anyType)||
  !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,boxed),anyType)||
  !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,origin),want)||
  pack.Op!=IRComposite||pack.Symbol!=0||!typedIRRetainedPlainLocalEffect(plainPack)||pack.Span!=call.Span||
  len(pack.Places)!=0||len(pack.Results)!=1||pack.Results[0]!=call.Inputs[1]||
  !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,pack.Type),types.NewSlice(anyType)){return false}
 // Exact frame source and unique physical producers, not a same-typed
 // lookalike pointer slot. The original formatter evaluates format and
 // operands before ordered boxes and the checked sequential pack.
 ix:=newTypedIRStaticCallableIndex(b,f,phase.files)
 if ix==nil||ix.base.source!=src{return false}
 at:=typedIRStaticCallablePosition{}
 found:=0
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if reflect.DeepEqual(i,call){at=typedIRStaticCallablePosition{block.ID,j};found++}
 }}
 if found!=1||at.block==0{return false}
 fmtAt,from,boxAt,packAt:=ix.positions[call.Inputs[0]],ix.positions[origin],ix.positions[boxed],ix.positions[call.Inputs[1]]
 if fmtAt.block!=at.block||from.block!=at.block||boxAt.block!=at.block||packAt.block!=at.block||
  fmtAt.index>=from.index||from.index>=boxAt.index||boxAt.index>=packAt.index||packAt.index>=at.index{return false}
 lastSample,lastBox:=fmtAt.index,-1
 firstBox:=ix.positions[values[0]].index
 for j,v:=range values{
  op,ok:=d.defs[v]
  if !ok||op.Op!=IRBox||len(op.Inputs)!=1||len(op.Results)!=1||op.Results[0]!=v||d.uses[v]!=1{return false}
  sample,boxing:=ix.positions[op.Inputs[0]],ix.positions[v]
  producer,ok:=d.defs[op.Inputs[0]]
  if !ok||sample.block!=at.block||boxing.block!=at.block||sample.index<=lastSample||sample.index>=firstBox||
   boxing.index<=lastBox||boxing.index>=packAt.index||
   (producer.Span!=p.SpanNode(source.Args[j+1])&&producer.Span!=p.SpanNode(ast.Unparen(source.Args[j+1]))){return false}
  lastSample,lastBox=sample.index,boxing.index
 }
 storage:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:src,activeValues:map[IRValueID]bool{},
  activePlaces:map[IRPlaceID]bool{},after:fmtAt,operandBlock:at.block}
 arg:=source.Args[ordinal+1]
 if !typedIRMethodSiteIdentical(storage.actual(arg),want)||!storage.value(arg,origin,want,boxAt,0,false){return false}
 // Match the actual source parent as well as the physical result use.
 if method.Name()=="Printf"{
  if len(call.Results)!=0{return false}
  _,_,roots:=typedIRMethodSiteSourceRoots(b,f)
  count:=0
  for _,root:=range roots{if root!=nil{ast.Inspect(root,func(n ast.Node)bool{
   if _,literal:=n.(*ast.FuncLit);literal{return false}
   s,ok:=n.(*ast.ExprStmt);if ok&&ast.Unparen(s.X)==source{count++};return true
  })}}
  return count==1
 }
 if len(call.Results)!=1||d.uses[call.Results[0]]!=1{return false}
 block:=f.Blocks[at.block]
 if at.index+1>=len(block.Instrs)||at.index+1!=len(block.Instrs)-1{return false}
 panicOp:=block.Instrs[at.index+1]
 if panicOp.Op!=IRCall||panicOp.Symbol==0||int(panicOp.Symbol)>=len(p.Symbols)||
  p.Symbols[panicOp.Symbol].Kind!=IRSymbolBuiltin||p.Symbols[panicOp.Symbol].Object!=types.Universe.Lookup("panic")||
  !typedIRRetainedPlainLocalEffect(panicOp)||len(panicOp.Places)!=0||
  len(panicOp.Inputs)!=1||panicOp.Inputs[0]!=call.Results[0]||len(panicOp.Results)!=0{return false}
 _,owner,_,ok:=phase.sourceLookup(q,f,panicOp.Span,func(expr ast.Expr)bool{
  outer,yes:=ast.Unparen(expr).(*ast.CallExpr)
  if !yes||outer.Ellipsis.IsValid()||len(outer.Args)!=1||ast.Unparen(outer.Args[0])!=source{return false}
  ident,yes:=ast.Unparen(outer.Fun).(*ast.Ident)
  return yes&&src.Info.Uses[ident]==types.Universe.Lookup("panic")
 })
 return ok&&owner==src
}

// The existing finalized per-site format pieces are the only demand
// receipt. Rejoin all actual p sites, read-only, before attaching a
// concrete pointer capability to its static box. Never mutate q.Box or
// borrow the ordinary %v pointer aggregate's authorization.
func(q *typedIRInterfacePlanner) fmtPointerAddressDemand(p *IRProgram,t types.Type)(bool,error){
 if q==nil||q.program!=p||q.inventoryPending||t==nil{return false,nil}
 selected:=false
 checkedCompatibility:=false
 if len(q.fmtPieces)==0{return false,nil}
 for site,pieces:=range q.fmtPieces{
  has:=false
  for _,piece:=range pieces{if piece.index>=0&&piece.spec.verb=='p'{has=true}}
  if !has{continue}
  if !checkedCompatibility{if !q.fmtPointerAddressCompatible(){return false,fmt.Errorf("potentially overlapping cross-type pointer diagnostic addresses are not yet proved")};checkedCompatibility=true}
  if q.stock==nil||!q.stock.matches(p,q){return false,fmt.Errorf("different finalized stock pointer diagnostic owner")}
  f:=site.fn
  if f==nil||p.Function(f.Symbol)!=f{return false,fmt.Errorf("different actual pointer diagnostic function")}
  d,err:=q.nativeFmtDomainCensus(f)
  if err!=nil{return false,err}
  var call IRInstr;count:=0
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRCall&&op.Symbol==site.symbol&&len(op.Inputs)==2&&op.Inputs[0]==site.format&&op.Inputs[1]==site.pack{call=op;count++}
  }}
  values,err:=d.packedValues(site.pack)
  format,e:=d.formatLiteral(site.format,map[IRValueID]bool{})
  actual,e2:=parseTypedIRFmtMode(format,len(values),false)
  if count!=1||err!=nil||e!=nil||e2!=nil||!reflect.DeepEqual(actual,pieces){return false,fmt.Errorf("different actual finalized pointer diagnostic format/pack")}
  for _,piece:=range pieces{
   if piece.index<0||piece.spec.verb!='p'{continue}
   if piece.index>=len(values){return false,fmt.Errorf("different actual pointer diagnostic ordinal")}
   v:=values[piece.index];box,ok:=d.defs[v]
   if !ok||len(box.Inputs)!=1{return false,fmt.Errorf("different actual pointer diagnostic box")}
   origin:=box.Inputs[0]
   want,err:=irInterfaceValueType(p,f,origin)
   if err!=nil||want==nil{return false,fmt.Errorf("different actual pointer diagnostic concrete type")}
   descriptor:=q.fmtConcreteAlready(want)
   if descriptor==nil||!q.boxed[descriptor.ID]||!d.pointerAddressSite(call,v,origin,want,piece.spec){
    return false,fmt.Errorf("different actual finalized pointer diagnostic source proof")
   }
   if types.Identical(want,t){selected=true}
  }
 }
 return selected,nil
}
