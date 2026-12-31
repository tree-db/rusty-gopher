package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// This is a non-granting direct caller roster shared by indexed and
// scalar formal proofs. Each caller is rejoined to its actual selected
// source and physical instance; each specialized witness checks the
// actual immutable argument family independently.
type typedIRClosedDirectIncoming struct{
 caller *IRFunction
 call *ast.CallExpr
 op IRInstr
 at typedIRStaticCallablePosition
}
func typedIRClosedDirectIncomingRoster(p *IRProgram,b *typedIRInstanceBindings,target *IRFunction)([]typedIRClosedDirectIncoming,bool){
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||target==nil||target.Instance==0{return nil,false}
 inst:=b.Graph.Instance(target.Instance)
 if inst==nil||inst.Origin==nil||inst.Origin.Exported()||inst.Package==nil||inst.Package.Info==nil{return nil,false}
 origin,source:=inst.Origin,inst.Package
 allUses,ok:=typedIRClosedIndexedSourceOccurrences(p,b,source,target.Package,origin)
 if !ok{return nil,false}
 rows:=[]typedIRClosedDirectIncoming{}
 for _,caller:=range p.Functions{
  if caller==nil{return nil,false}
  calls:=map[IRSpan]*ast.CallExpr{}
  if caller.Package==target.Package&&caller.Body!=nil&&caller.Closure==0&&!caller.InitOwner&&caller.ManualAdapter==0&&caller.localResource==nil{
   var stack []ast.Node
   ast.Inspect(caller.Body,func(n ast.Node)bool{
    if n==nil{stack=stack[:len(stack)-1];return true}
    if _,nested:=n.(*ast.FuncLit);nested{return false}
    stack=append(stack,n)
    call,ok:=n.(*ast.CallExpr);if !ok{return true}
    id:=typedIRClosedIndexedCallIdent(call)
    if id==nil||source.Info.Uses[id]!=origin{return true}
    for _,parent:=range stack{switch parent.(type){case *ast.GoStmt,*ast.DeferStmt:return true}}
    ref,ok:=b.Graph.Resolve(caller.Instance,call.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Closure!=0||ref.DynamicInterface{return true}
    // Source occurrence known only after a physical direct call to its
    // actual concrete instance rejoins it (including other instances).
    sp:=p.SpanNode(call);if _,duplicate:=calls[sp];sp.File==0||duplicate{calls[sp]=nil;return true}
    calls[sp]=call
    return true
   })
  }
  for _,pl:=range caller.Places{if pl.Symbol==target.Symbol{return nil,false}}
  seen:=map[IRSpan]bool{}
  for _,block:=range caller.Blocks{for j,op:=range block.Instrs{
   // Target symbol or concrete instance cannot be borrowed by a
   // retained func, closure, deferred or indirect operation.
   isTarget:=op.Symbol==target.Symbol||op.Instance==target.Instance
   call,sourceSite:=calls[op.Span]
   if !isTarget&&(!sourceSite||op.Op!=IRCall){continue}
   if call==nil||seen[op.Span]||op.Op!=IRCall||caller.Closure!=0||caller.InitOwner||!typedIRStaticCallableFamilyBody(b,caller){return nil,false}
   actual,ok:=typedIRRegionDirectTarget(b,caller,op)
   if !ok||actual==nil||op.Symbol!=actual.Symbol||op.Instance!=actual.Instance{return nil,false}
   actualInst:=b.Graph.Instance(actual.Instance)
   if actualInst==nil||actualInst.Origin!=origin||actualInst.Signature==nil{return nil,false}
   ref,ok:=b.Graph.Resolve(caller.Instance,call.Fun)
   if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Instance!=actual.Instance||ref.Closure!=0||ref.DynamicInterface||!types.Identical(ref.Signature,actualInst.Signature){return nil,false}
   seen[op.Span]=true
   ident:=typedIRClosedIndexedCallIdent(call)
   if _,present:=allUses[ident];!present{return nil,false}
   allUses[ident]=true
   if actual!=target{if isTarget{return nil,false};continue}
   if !isTarget||call.Ellipsis.IsValid(){return nil,false}
   rows=append(rows,typedIRClosedDirectIncoming{caller:caller,call:call,op:op,at:typedIRStaticCallablePosition{block.ID,j}})
   if len(rows)>4096{return nil,false}
  }}
  if len(seen)!=len(calls){return nil,false}
 }
 for _,seen:=range allUses{if !seen{return nil,false}}
 return rows,len(rows)>0
}

func typedIRClosedScalarEmpty(t types.Type)bool{
 return t!=nil&&types.Identical(t,types.Universe.Lookup("any").Type())
}

// Validate the observed two ordered phases: exact source scalar
// producers first, then exact interface boxes with whole-call spans.
// The installed formatter proof admits only the predeclared float64
// concrete family in every formal and every caller. A complex-valued
// member anywhere in the full incoming roster is not yet supported.
// A box span is not the individual source operand span; its actual
// sole input, checked operand and ordered physical call input jointly
// identify it. There is no generic nonlocal or dynamic box grant.
func typedIRClosedScalarIncomingFamilies(p *IRProgram,b *typedIRInstanceBindings,target *IRFunction,wants []types.Type)([]typedIRDirectFamily,bool){
 rows,ok:=typedIRClosedDirectIncomingRoster(p,b,target)
 if !ok||len(wants)==0||len(wants)>64{return nil,false}
 families:=make([]typedIRDirectFamily,len(wants))
 for j,want:=range wants{if !typedIRClosedScalarEmpty(want){return nil,false};families[j]=typedIRDirectFamily{}}
 inst:=b.Graph.Instance(target.Instance)
 if inst==nil||inst.Package==nil{return nil,false}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 for _,row:=range rows{
  if len(row.call.Args)!=len(wants)||len(row.op.Inputs)!=len(wants){return nil,false}
  ix:=newTypedIRStaticCallableIndex(b,row.caller,files)
  if ix==nil||ix.base==nil||ix.base.source!=inst.Package||!ix.instructionAt(row.at,row.op){return nil,false}
  x:=typedIRClosedIndexedSourceStorage(b,row.caller,ix)
  c:=typedIRClosedIndexedEdges(row.caller)
  var previousProducer,previousBox,firstBox typedIRStaticCallablePosition
  for j,arg:=range row.call.Args{
   value:=row.op.Inputs[j]
   if value==0||c.uses[value]!=1{return nil,false}
   box,ok:=ix.producer(value);bp:=ix.positions[value]
   if !ok||box.Op!=IRBox||len(box.Results)!=1||box.Results[0]!=value||len(box.Inputs)!=1||len(box.Places)!=0||box.Symbol!=0||
    !typedIRRetainedPlainLocalEffect(box)||!x.span(row.call,box.Span)||!ix.dominates(bp,row.at)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,row.caller,value),wants[j])||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),wants[j]){return nil,false}
   if j==0{firstBox=bp}else if !ix.dominates(previousBox,bp){return nil,false}
   member:=box.Inputs[0]
   if member==0||c.uses[member]!=1{return nil,false}
   producer,ok:=ix.producer(member);pp:=ix.positions[member]
   if !ok||producer.Op!=IRConst||producer.Constant==nil||!ix.dominates(pp,firstBox){return nil,false}
   actual:=x.actual(ast.Unparen(arg));if actual==nil{return nil,false}
   checked:=x.source.Info.Types[ast.Unparen(arg)].Value
   concrete:=types.Default(actual)
   if checked==nil||checked.Kind()==constant.Unknown||
    !types.Identical(concrete,types.Typ[types.Float64]){return nil,false}
   if !types.AssignableTo(actual,wants[j]){return nil,false}
   x.after=previousProducer
   if !x.value(arg,member,concrete,bp,0,false){return nil,false}
   if int(member)>=len(row.caller.Values)||row.caller.Values[member].ID!=member{return nil,false}
   tid:=row.caller.Values[member].Type
   if !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,tid),concrete){return nil,false}
   families[j][typedIRDirectAtom{kind:directFamilyConcrete,typ:tid}]=true
   previousProducer,previousBox=pp,bp
  }
 }
 return families,true
}

// Every source use of each by-value interface formal has exactly one
// matching physical slot/load and exactly one checked consumer. Only
// source EQ/NEQ of two immutable formals or a direct canonical Printf
// variadic occurrence is within this initial independently measured
// class. Other uses refuse rather than widening storage ownership.
func typedIRClosedScalarFormalFamily(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,v IRValueID,load IRInstr)(typedIRDirectFamily,bool){
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||p.Function(f.Symbol)!=f||!typedIRStaticCallableFamilyBody(b,f)||
  f.Closure!=0||f.Receiver!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)==0||len(f.Params)>64||
  load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=v||len(load.Places)!=1{return nil,false}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source==nil{return nil,false}
 actual,ok:=ix.producer(v)
 if !ok||!reflect.DeepEqual(actual,load){return nil,false}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Origin==nil||inst.Origin.Exported()||inst.Package!=ix.base.source||inst.Signature==nil||inst.Signature.Variadic()||inst.Signature.Params().Len()!=len(f.Params){return nil,false}
 lexical,ok:=inst.Origin.Type().(*types.Signature)
 if !ok||lexical.Recv()!=nil||lexical.Params().Len()!=len(f.Params){return nil,false}
 source:=ix.base.source
 if source.Type==nil||source.Info==nil{return nil,false}
 x:=typedIRClosedIndexedSourceStorage(b,f,ix)
 c:=typedIRClosedIndexedEdges(f)
 slots:=map[IRSymbolID]int{}
 vars:=map[*types.Var]int{}
 wants:=make([]types.Type,len(f.Params))
 for j,slot:=range f.Params{
  if slot==0||int(slot)>=len(p.Symbols)||c.symbols[slot]!=0{return nil,false}
  if _,dup:=slots[slot];dup{return nil,false}
  row:=p.Symbols[slot];formal,ok:=row.Object.(*types.Var)
  want:=inst.Signature.Params().At(j).Type()
  if !ok||row.Global||row.External||row.ID!=slot||row.Package!=f.Package||
   lexical.Params().At(j)!=formal||b.locals[f.Instance][formal]!=slot||
   !typedIRClosedScalarEmpty(want)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),want){return nil,false}
  if _,dup:=vars[formal];dup{return nil,false}
  slots[slot]=j;vars[formal]=j;wants[j]=want
 }
 for _,other:=range p.Functions{
  if other==nil{return nil,false}
  for _,id:=range append(append([]IRSymbolID{},other.Captures...),other.CapturedCells...){if _,found:=slots[id];found{return nil,false}}
  if other==f{continue}
  for _,pl:=range other.Places{if _,found:=slots[pl.Symbol];found{return nil,false}}
  for _,block:=range other.Blocks{for _,op:=range block.Instrs{if _,found:=slots[op.Symbol];found{return nil,false}}}
 }
 srcUses:=map[*ast.Ident]int{}
 bySpan:=map[IRSpan]*ast.Ident{}
 comparisons:=map[*ast.BinaryExpr]bool{}
 formats:=map[*ast.CallExpr]bool{}
 var printf *types.Func
 for _,pkg:=range source.Type.Imports(){if pkg.Path()=="fmt"{printf,_=pkg.Scope().Lookup("Printf").(*types.Func)}}
 if printf==nil{return nil,false}
 good:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if !good{return false}
  switch a:=n.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:good=false;return false
  case *ast.Ident:
   formal,ok:=source.Info.Uses[a].(*types.Var);if !ok{return true}
   j,ok:=vars[formal];if !ok{return true}
   sp:=p.SpanNode(a)
   if sp.File==0||bySpan[sp]!=nil{good=false;return false}
   srcUses[a]=j;bySpan[sp]=a
  case *ast.BinaryExpr:comparisons[a]=true
  case *ast.CallExpr:formats[a]=true
  }
  return true
 })
 if !good||len(srcUses)==0||len(srcUses)>4096{return nil,false}
 loads:=map[*ast.Ident]typedIRClosedIndexedRow{}
 byValue:=map[IRValueID]*ast.Ident{}
 for j,pl:=range f.Places{
  ordinal,found:=slots[pl.Symbol];if !found{continue}
  pid:=IRPlaceID(j);id:=bySpan[pl.Span]
  if id==nil||srcUses[id]!=ordinal||pid==0||pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
   len(pl.Field)!=0||c.parents[pid]!=0||len(c.placeUses[pid])!=1{return nil,false}
  if _,dup:=loads[id];dup{return nil,false}
  row:=c.placeUses[pid][0];op:=row.op
  if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1||op.Places[0]!=pid||len(op.Inputs)!=0||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||
   op.Span!=pl.Span||op.Type!=pl.Type||!ix.instructionAt(row.at,op)||!x.symbol(id,pid,wants[ordinal])||
   !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,op.Results[0]),wants[ordinal])||c.uses[op.Results[0]]!=1{return nil,false}
  if byValue[op.Results[0]]!=nil{return nil,false}
  loads[id]=row;byValue[op.Results[0]]=id
 }
 if len(loads)!=len(srcUses)||byValue[v]==nil{return nil,false}
 // Preserve a complete source identifier-to-physical consumer inverse.
 consumed:=map[*ast.Ident]bool{}
 selectedFmt:=false
 mark:=func(id *ast.Ident)bool{if id==nil||consumed[id]{return false};if _,ok:=loads[id];!ok{return false};consumed[id]=true;return true}
 for a:=range comparisons{
  lhs,_:=ast.Unparen(a.X).(*ast.Ident);rhs,_:=ast.Unparen(a.Y).(*ast.Ident)
  l,lok:=loads[lhs];r,rok:=loads[rhs]
  if !lok&&!rok{continue}
  if !lok||!rok||a.Op!=token.EQL&&a.Op!=token.NEQ{return nil,false}
  if !mark(lhs)||!mark(rhs){return nil,false}
  n:=0
  for _,block:=range f.Blocks{for j,op:=range block.Instrs{
   if op.Span!=p.SpanNode(a)||op.Op!=IRBinary{continue}
   at:=typedIRStaticCallablePosition{block.ID,j};plain:=op;plain.Token=token.ILLEGAL
   if op.Token!=a.Op||len(op.Results)!=1||len(op.Inputs)!=2||op.Inputs[0]!=l.op.Results[0]||op.Inputs[1]!=r.op.Results[0]||
    op.Symbol!=0||len(op.Places)!=0||!typedIRRetainedPlainLocalEffect(plain)||!ix.dominates(l.at,r.at)||!ix.dominates(r.at,at)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),source.Info.TypeOf(a))||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,op.Results[0]),source.Info.TypeOf(a)){return nil,false}
   n++
  }}
  if n!=1{return nil,false}
 }
 for call:=range formats{
  found:=false
  for _,arg:=range call.Args{id,_:=ast.Unparen(arg).(*ast.Ident);if _,ok:=loads[id];ok{found=true}}
  if !found{continue}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
  if !ok||source.Info.Uses[sel.Sel]!=printf||call.Ellipsis.IsValid()||len(call.Args)<2{return nil,false}
  ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=printf||ref.Closure!=0||ref.DynamicInterface||ref.Signature==nil{return nil,false}
  target:=b.Graph.Instance(ref.Instance)
  if target==nil||!target.External||target.Origin!=printf||target.Signature==nil||!types.Identical(ref.Signature,target.Signature){return nil,false}
  ids:=make([]*ast.Ident,len(call.Args)-1)
  for j,arg:=range call.Args[1:]{
   id,_:=ast.Unparen(arg).(*ast.Ident)
   if !mark(id){return nil,false};ids[j]=id
  }
  n:=0
  for _,block:=range f.Blocks{for j,op:=range block.Instrs{
   if op.Span!=p.SpanNode(call)||op.Op!=IRCall{continue}
   at:=typedIRStaticCallablePosition{block.ID,j};plain:=op;plain.Instance=0
   if op.Instance!=ref.Instance||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=printf||
    len(op.Results)!=0||len(op.Inputs)!=2||len(op.Places)!=0||!typedIRRetainedPlainLocalEffect(plain)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),ref.Signature){return nil,false}
   form,packValue:=op.Inputs[0],op.Inputs[1]
   if c.uses[form]!=1||c.uses[packValue]!=1{return nil,false}
   pack,ok:=ix.producer(packValue);pp:=ix.positions[packValue]
   if !ok||pack.Op!=IRComposite||len(pack.Results)!=1||pack.Results[0]!=packValue||len(pack.Inputs)!=len(ids)||
    len(pack.CompositeKeys)!=len(ids)||pack.Index!=len(ids)||pack.Symbol!=0||len(pack.Places)!=0||
    !x.span(call,pack.Span)||!ix.dominates(pp,at)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,pack.Type),types.NewSlice(types.Universe.Lookup("any").Type()))||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,packValue),types.NewSlice(types.Universe.Lookup("any").Type())){return nil,false}
   bare:=pack;bare.CompositeKeys=nil;bare.Index=0
   if !typedIRRetainedPlainLocalEffect(bare){return nil,false}
   formatValue:=source.Info.Types[ast.Unparen(call.Args[0])].Value
   if formatValue==nil||formatValue.Kind()!=constant.String||!x.value(call.Args[0],form,types.Typ[types.String],pp,0,false){return nil,false}
   prev:=ix.positions[form]
   for k,id:=range ids{
    row:=loads[id]
    if len(pack.CompositeKeys[k])!=1||pack.CompositeKeys[k][0]!=k||pack.Inputs[k]!=row.op.Results[0]||
     !ix.dominates(prev,row.at)||!ix.dominates(row.at,pp){return nil,false}
    if row.op.Results[0]==v{selectedFmt=true}
    prev=row.at
   }
   n++
  }}
  if n!=1{return nil,false}
 }
 if !selectedFmt||len(consumed)!=len(srcUses){return nil,false}
 families,ok:=typedIRClosedScalarIncomingFamilies(p,b,f,wants)
 if !ok{return nil,false}
 return families[srcUses[byValue[v]]],true
}
