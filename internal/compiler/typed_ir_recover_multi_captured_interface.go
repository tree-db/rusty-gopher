package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Independent cell receipt within a finite owner. Only a checked
// explicitly typed any variable initialized by one predeclared scalar
// constant participates. Entire owner instruction/source order and
// all other cells are validated separately before publication.
func typedIRRecoverMultiCapturedCellDataMode(p *IRProgram,q *typedIRInterfacePlanner,proof *typedIRRecoverCapturedFormalReceipt,mixed bool)(*typedIRRecoverInterfaceFrame,bool){
 fail:=func()(*typedIRRecoverInterfaceFrame,bool){return nil,false}
 if p==nil||q==nil||proof==nil||proof.carrier==nil||proof.owner==nil||proof.object==nil||proof.slot==0||int(proof.slot)>=len(p.Symbols)||
    !typedIRRecoveryObservationType(proof.object.Type())||!typedIRRecoverCapturedFormalFrame(proof.owner){return fail()}
 f:=proof.owner;pkg:=p.SourcePackage(f.Package)
 if pkg==nil||pkg.Info==nil||q.familyBindings==nil||q.familyBindings.locals[f.Instance][proof.object]!=proof.slot{return fail()}
 var binding *ast.ValueSpec
 for _,stmt:=range f.Body.List{
  ds,ok:=stmt.(*ast.DeclStmt);if !ok{continue}
  gd,ok:=ds.Decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR||len(gd.Specs)!=1{continue}
  vs,ok:=gd.Specs[0].(*ast.ValueSpec);if !ok||len(vs.Names)!=1||pkg.Info.Defs[vs.Names[0]]!=proof.object{continue}
  if binding!=nil{return fail()};binding=vs
 }
 if binding==nil||binding.Type==nil||len(binding.Values)!=1||!typedIRRecoverCurrentLexicalObjectDef(pkg,binding.Names[0],proof.object)||!typedIRRecoverCurrentTypeExpression(p,pkg,binding.Type,proof.object.Type())||
    !typedIRRecoverCurrentSourceRole(p,pkg,binding){return fail()}
 if mixed{
  anyID,ok:=ast.Unparen(binding.Type).(*ast.Ident)
  if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,anyID,types.Universe.Lookup("any")){return fail()}
  anyTV,ok:=pkg.Info.Types[anyID];if !ok||!anyTV.IsType()||!typedIRRecoverTransparentSame(anyTV.Type,proof.object.Type()){return fail()}
 }
 rhs:=ast.Unparen(binding.Values[0]);tv,ok:=pkg.Info.Types[rhs]
 if !ok||!typedIRRecoverCapturedCurrentType(tv.Type)||tv.Value==nil||!tv.IsValue()||!typedIRRecoverCurrentScalarConstant(p,pkg,rhs){return fail()}
 actual:=types.Default(tv.Type)
 if mixed{
  // Independent lexical sample, not paired checker/physical constant.
  var lexical constant.Value
  switch x:=rhs.(type){
  case *ast.BasicLit:if x.Kind!=token.INT&&x.Kind!=token.STRING{return fail()};lexical=constant.MakeFromLiteral(x.Value,x.Kind,0)
  case *ast.Ident:if x.Name!="true"&&x.Name!="false"||pkg.Info.Uses[x]!=types.Universe.Lookup(x.Name){return fail()};lexical=constant.MakeBool(x.Name=="true")
  default:return fail()
  }
  if lexical==nil||lexical.Kind()==constant.Unknown||lexical.Kind()!=tv.Value.Kind()||!constant.Compare(lexical,token.EQL,tv.Value){return fail()}
 }
 if !typedIRRecoverTransparentScalar(actual)||!typedIRRecoverCapturedCurrentType(proof.object.Type())||!types.AssignableTo(tv.Type,proof.object.Type()){return fail()}
 name,ok:=typedIRRecoverInterfaceTypeName(actual);if !ok{return fail()}
 var dyn *typedIRDynamicType
 for _,d:=range q.dynamic{if d!=nil&&typedIRRecoverTransparentSame(d.Go,actual){if dyn!=nil{return fail()};dyn=d}}
 if dyn==nil||!q.boxed[dyn.ID]||!typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,dyn.ID),actual)||dyn.Name!=name||
    dyn.Comparable!=types.Comparable(actual)||len(dyn.Methods)!=0{return fail()}
 ops:=f.Blocks[1].Instrs;span:=p.SpanNode(binding)
 boxAt:=-1
 for j,i:=range ops{if i.Op==IRBox&&i.Span==span{if boxAt!=-1{return fail()};boxAt=j}}
 if boxAt<1||boxAt+2>=len(ops)||boxAt+2>=proof.formation.index{return fail()}
 sample,box,decl,store:=ops[boxAt-1],ops[boxAt],ops[boxAt+1],ops[boxAt+2]
 if !typedIRRecoverCapturedCurrentType(typedIRRecoverFormalType(p,sample.Type))||len(sample.Results)!=1||!typedIRRecoverCapturedCurrentType(typedIRRecoverFormalValue(p,f,sample.Results[0])){return fail()}
 if sample.Op!=IRConst||sample.Span!=p.SpanNode(rhs)||sample.Constant==nil||sample.Constant.Kind()!=tv.Value.Kind()||
    mixed&&(f.Values[sample.Results[0]].Type!=sample.Type||f.Values[sample.Results[0]].Span!=sample.Span)||
    !constant.Compare(sample.Constant,token.EQL,tv.Value)||len(sample.Results)!=1||
    !typedIRRecoverTransparentSame(types.Default(typedIRRecoverFormalType(p,sample.Type)),actual)||
    !typedIRRecoverTransparentSame(types.Default(typedIRRecoverFormalValue(p,f,sample.Results[0])),actual){return fail()}
 plain:=sample;plain.Constant=nil
 if !typedIRRetainedPlainLocalEffect(plain)||len(sample.Inputs)+len(sample.Places)!=0||sample.Symbol!=0{return fail()}
 anyType:=proof.object.Type()
 if !typedIRRetainedPlainLocalEffect(box)||len(box.Inputs)!=1||box.Inputs[0]!=sample.Results[0]||len(box.Results)!=1||len(box.Places)!=0||box.Symbol!=0||
    !typedIRRecoverTransparentSame(typedIRRecoverFormalType(p,box.Type),anyType)||!typedIRRecoverTransparentSame(typedIRRecoverFormalValue(p,f,box.Results[0]),anyType)||
    mixed&&(f.Values[box.Results[0]].Type!=box.Type||f.Values[box.Results[0]].Span!=box.Span)||
    !typedIRRecoverFormalSoleUse(f,sample.Results[0],typedIRRecoverSite{f,1,boxAt}){return fail()}
 row:=p.Symbols[proof.slot]
 if !reflect.DeepEqual(decl,IRInstr{Op:IRDeclare,Span:span,Symbol:proof.slot,Type:row.Type})||
    len(store.Places)!=1||!reflect.DeepEqual(store,IRInstr{Op:IRStore,Span:span,Inputs:[]IRValueID{box.Results[0]},Places:[]IRPlaceID{store.Places[0]}})||
    !typedIRRecoverCapturedInterfaceWhole(p,f,store.Places[0],proof.slot,anyType)||f.Places[store.Places[0]].Span!=p.SpanNode(binding.Names[0])||
    !typedIRRecoverFormalSoleUse(f,box.Results[0],typedIRRecoverSite{f,1,boxAt+2}){return fail()}
 // The actual cell is initialized once and its only physical other
 // reference is the exact already checked closure formation.
 for j,i:=range ops{
  if i.Symbol==proof.slot&&j!=boxAt+1{return fail()}
  for _,id:=range i.Places{
   if id==0||int(id)>=len(f.Places){return fail()}
   if f.Places[id].Symbol==proof.slot&&j!=boxAt+2&&j!=proof.formation.index{return fail()}
  }
 }
 out:=&typedIRRecoverInterfaceFrame{owner:f,locals:map[IRSymbolID]bool{proof.slot:true},values:map[IRValueID]bool{},
    indexed:map[IRPlaceID]IRPlace{},operations:map[typedIRRecoverSite]IRInstr{},traps:map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap{}}
 for j:=boxAt-1;j<=boxAt+2;j++{
  at:=typedIRRecoverSite{f,1,j};i:=ops[j]
  if !typedIRRecoverExactInstruction(p,at,i){return fail()}
  out.operations[at]=typedIRRecoverCopiedInstruction(i)
  for _,v:=range i.Inputs{out.values[v]=true};for _,v:=range i.Results{out.values[v]=true}
 }
 proof.carrier.binding=binding;proof.carrier.dynamic=actual
 return out,true
}

// Freshly type-check the current source constant at its original lexical
// position. CheckExpr deliberately has no assignment context, so compare
// defaulted types (the scalar prints/any boxes here default untyped
// constants), the exact value, and all existing checked identifier
// bindings. This preserves the admitted folded constant grammar without
// an independent partial Go constant evaluator or a stale checker copy.
func typedIRRecoverCurrentScalarConstant(p *IRProgram,pkg *Package,arg ast.Expr)bool{
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||arg==nil||
    !arg.Pos().IsValid()||arg.End()<=arg.Pos()||p.Compiler.fs.File(arg.Pos())==nil||
    !typedIRRecoverCurrentSourceRole(p,pkg,arg){return false}
 tv,known:=pkg.Info.Types[arg]
 if !known||!tv.IsValue()||tv.Value==nil||tv.Value.Kind()==constant.Unknown||
    !typedIRRecoverCapturedCurrentType(tv.Type)||!typedIRRecoverScalar(tv.Type){return false}
 fresh:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Uses:map[*ast.Ident]types.Object{}}
 if err:=types.CheckExpr(p.Compiler.fs,pkg.Type,arg.Pos(),arg,fresh);err!=nil{return false}
 actual,ok:=fresh.Types[arg]
 if !ok||!actual.IsValue()||actual.Value==nil||actual.Value.Kind()!=tv.Value.Kind()||
    !typedIRRecoverCapturedCurrentType(actual.Type)||!typedIRRecoverTransparentSame(types.Default(actual.Type),types.Default(tv.Type))||
    !constant.Compare(actual.Value,token.EQL,tv.Value)||!typedIRRecoverOriginalConstantDependencies(p,pkg,arg){return false}
 valid:=true
 ast.Inspect(arg,func(node ast.Node)bool{
  id,ok:=node.(*ast.Ident)
  if ok&&fresh.Uses[id]!=pkg.Info.Uses[id]{valid=false}
  return valid
 })
 return valid
}

// Independently parse the supported direct scalar-print spelling. The
// checker and physical IR must agree with that current lexical value;
// no arbitrary constant folding or conversion semantics are granted.
func typedIRRecoverMixedPrintConstant(pkg *Package,arg ast.Expr)bool{
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||arg==nil{return false}
 checked,known:=pkg.Info.Types[arg]
 if !known||!checked.IsValue()||checked.Value==nil||!typedIRRecoverCapturedCurrentType(checked.Type)||!typedIRRecoverScalar(checked.Type){return false}
 sameValue:=func(a,b constant.Value)bool{
  return a!=nil&&b!=nil&&a.Kind()!=constant.Unknown&&a.Kind()==b.Kind()&&constant.Compare(a,token.EQL,b)
 }
 atom:=func(expr ast.Expr)constant.Value{
  expr=ast.Unparen(expr)
  var value constant.Value
  switch x:=expr.(type){
  case *ast.BasicLit:
   if x.Kind!=token.INT&&x.Kind!=token.CHAR&&x.Kind!=token.STRING{return nil}
   value=constant.MakeFromLiteral(x.Value,x.Kind,0)
  case *ast.Ident:
   if x.Name!="true"&&x.Name!="false"{return nil}
   object:=types.Universe.Lookup(x.Name)
   scope:=pkg.Type.Scope().Innermost(x.Pos())
   if object==nil||scope==nil||pkg.Info.Uses[x]!=object{return nil}
   _,live:=scope.LookupParent(x.Name,x.Pos());if live!=object{return nil}
   value=constant.MakeBool(x.Name=="true")
  default:return nil
  }
  tv,ok:=pkg.Info.Types[expr]
  if !ok||!tv.IsValue()||!typedIRRecoverCapturedCurrentType(tv.Type)||!sameValue(value,tv.Value){return nil}
  return value
 }
 direct:=func(expr ast.Expr)constant.Value{
  expr=ast.Unparen(expr)
  if x,ok:=expr.(*ast.UnaryExpr);ok{
   if x.Op!=token.ADD&&x.Op!=token.SUB{return nil}
   child:=atom(x.X);if child==nil||child.Kind()!=constant.Int{return nil}
   value:=constant.UnaryOp(x.Op,child,0)
   tv,ok:=pkg.Info.Types[x]
   if !ok||!tv.IsValue()||!typedIRRecoverCapturedCurrentType(tv.Type)||!sameValue(value,tv.Value){return nil}
   return value
  }
  return atom(expr)
 }
 expr:=ast.Unparen(arg)
 current,ok:=pkg.Info.Types[expr]
 if !ok||!current.IsValue()||!typedIRRecoverTransparentSame(current.Type,checked.Type)||!sameValue(current.Value,checked.Value){return false}
 var lexical constant.Value
 if conversion,ok:=expr.(*ast.CallExpr);ok{
  id,ok:=ast.Unparen(conversion.Fun).(*ast.Ident)
  if !ok||conversion.Ellipsis.IsValid()||len(conversion.Args)!=1||
     !typedIRRecoverCapturedTypeUse(pkg,id,current.Type){return false}
  // The admitted direct conversion keeps the checked scalar value and
  // kind unchanged. Integer-to-string and folded expressions stay out.
  lexical=direct(conversion.Args[0])
 }else{lexical=direct(expr)}
 return sameValue(lexical,current.Value)
}

// All captured cells, actual source call occurrences and physical
// operations belong to this one nonescaping straight-line owner.
func(s *typedIRRecoverFormalPlan) completeMultiCapturedOwner(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if s==nil||p==nil||s.program!=p||q==nil||len(s.captured)<2||len(s.captured)>16||len(s.capturedOwners)!=1||len(s.owners)!=1||
    len(s.calls)!=1||len(s.incoming)!=len(s.captured)||len(s.formations)!=len(s.captured)||len(s.ordinaryLiterals)!=0{return false}
 f:=p.Function(p.Entry);if !typedIRRecoverCapturedFormalFrame(f)||len(f.CapturedCells)!=len(s.captured){return false}
 representative:=s.capturedOwners[f]
 if representative==nil||representative.owner!=f{return false}
 helper:=representative.helper
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Type==nil||pkg.Info==nil{return false}
 cells:=map[IRSymbolID]bool{};targets:=map[*IRFunction]bool{};bindings:=map[ast.Node]bool{};calls:=map[*ast.CallExpr]bool{}
 effects:=map[typedIRRecoverSite]bool{};places:=map[IRPlaceID]bool{}
 for k,proof:=range s.captured{
  if proof==nil||proof.owner!=f||proof.helper!=helper||proof.formation!=k||proof.carrier==nil||proof.carrier.ownerData==nil||
     proof.carrier.targetData==nil||proof.carrier.leaf==nil||proof.carrier.transfer==nil||cells[proof.slot]||targets[proof.target]||bindings[proof.carrier.binding]{return false}
  cells[proof.slot]=true;targets[proof.target]=true;bindings[proof.carrier.binding]=true
  call:=typedIRRecoverSourceCall(p,f,typedIRRecoverFormalAt(f,proof.transfer),false)
  if call==nil||calls[call]{return false};calls[call]=true
  for at,i:=range proof.effects{if at.owner==f{if effects[at]||!typedIRRecoverExactInstruction(p,at,i){return false};effects[at]=true}}
  for at,pl:=range proof.places{if at.owner==f{if places[pl.ID]||pl.ID==0||int(pl.ID)>=len(f.Places)||!reflect.DeepEqual(f.Places[pl.ID],pl){return false};places[pl.ID]=true}}
 }
 for _,id:=range f.CapturedCells{if !cells[id]{return false};delete(cells,id)}
 if len(cells)!=0||len(s.targets[helper])!=len(targets){return false}
 for _,target:=range s.targets[helper]{if !targets[target]{return false};delete(targets,target)}
 for at:=range s.calls{if at.owner!=helper{return false}}
 // Add only the independently proved ordinary matching assigned roles.
 // Do not insert any ordinary effects into the captured receipt maps.
 assignments:=map[*ast.AssignStmt]bool{}
 ordinaryPrints:=map[*ast.CallExpr]bool{}
 ordinary:=s.mixedAssigned
 slots:=map[IRSymbolID]bool{}
 for _,proof:=range s.captured{slots[proof.slot]=true}
 if ordinary!=nil&&(len(ordinary)==0||len(ordinary)>16){return false}
 for at,r:=range ordinary{
  if r==nil||r.owner!=f||at.owner!=f||r.source==nil||r.origin==nil||r.input==r.result||slots[r.input]||slots[r.result]||
     r.binding==nil||r.assignment==nil||r.print==nil||bindings[r.binding]||assignments[r.assignment]||ordinaryPrints[r.print]{return false}
  fresh,ok:=typedIRRecoverMixedAssignedOccurrence(p,q,at)
  if !ok||!reflect.DeepEqual(r,fresh){return false}
  slots[r.input]=true;slots[r.result]=true
  bindings[r.binding]=true;assignments[r.assignment]=true;ordinaryPrints[r.print]=true
  for site,i:=range r.operations{if site.owner!=f||effects[site]||!typedIRRecoverExactInstruction(p,site,i){return false};effects[site]=true}
  for site,pl:=range r.places{if site.owner!=f||places[pl.ID]||pl.ID==0||int(pl.ID)>=len(f.Places)||!reflect.DeepEqual(f.Places[pl.ID],pl){return false};places[pl.ID]=true}
 }
 // Recognize only original scalar constant prints outside the already
 // independently captured binding/call pairs. No ownership by span
 // alone: actual arguments, producer identity and sole use are joined.
 prints:=map[IRSpan]*ast.CallExpr{}
 for _,stmt:=range f.Body.List{
  if a,ok:=stmt.(*ast.AssignStmt);ok&&assignments[a]{delete(assignments,a);continue}
  if ds,ok:=stmt.(*ast.DeclStmt);ok{
   gd,ok:=ds.Decl.(*ast.GenDecl)
   if !ok||gd.Tok!=token.VAR||len(gd.Specs)!=1||!bindings[gd.Specs[0]]{return false}
   delete(bindings,gd.Specs[0]);continue
  }
  e,ok:=stmt.(*ast.ExprStmt);if !ok{return false}
  call,ok:=ast.Unparen(e.X).(*ast.CallExpr);if !ok{return false}
  if calls[call]{delete(calls,call);continue}
  if ordinaryPrints[call]{delete(ordinaryPrints,call);continue}
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{return false}
  builtin:=pkg.Info.Uses[id]
  if builtin!=types.Universe.Lookup("print")&&builtin!=types.Universe.Lookup("println"){return false}
  scope:=pkg.Type.Scope().Innermost(id.Pos())
  if builtin==nil||id.Name!=builtin.Name()||scope==nil{return false}
  _,live:=scope.LookupParent(id.Name,id.Pos());if live!=builtin{return false}
  span:=p.SpanNode(call);if span.File==0||prints[span]!=nil||call.Ellipsis.IsValid(){return false}
  prints[span]=call
 }
 if len(bindings)+len(calls)!=0||len(assignments)+len(ordinaryPrints)!=0{return false}
 previous:=-1
 for j,op:=range f.Blocks[1].Instrs{
  matched:=-1
  for ordinal,stmt:=range f.Body.List{
   span:=p.SpanNode(stmt)
   if span.File!=0&&op.Span.File==span.File&&op.Span.Start>=span.Start&&op.Span.End<=span.End&&op.Span.End>op.Span.Start{
    if matched!=-1{return false};matched=ordinal
   }
  }
  if matched<0||matched<previous{return false};previous=matched
  call:=prints[op.Span]
  if call==nil||op.Op!=IRCall{continue}
  at:=typedIRRecoverSite{f,1,j}
  if effects[at]||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||len(op.Inputs)!=len(call.Args)||len(op.Results)+len(op.Places)!=0||
     p.Symbols[op.Symbol].Kind!=IRSymbolBuiltin||!typedIRRecoverBuiltinSource(p,f,op,p.Symbols[op.Symbol].Object)||typedIRRecoverSourceCall(p,f,op,false)!=call{return false}
  expected:=make([]types.Type,len(op.Inputs))
  for n,arg:=range call.Args{
   tv,ok:=pkg.Info.Types[arg];if !ok||tv.Value==nil||!typedIRRecoverCurrentScalarConstant(p,pkg,arg)||!typedIRRecoverMixedPrintConstant(pkg,arg){return false}
   v:=op.Inputs[n];expected[n]=typedIRRecoverFormalValue(p,f,v)
   def,ok:=typedIRRecoverFormalUniqueDef(f,v)
   if !ok||def.block!=1||def.index!=j-len(op.Inputs)+n||effects[def]||!typedIRRecoverFormalSoleUse(f,v,at){return false}
   producer:=typedIRRecoverFormalAt(f,def)
   if producer.Op!=IRConst||producer.Constant==nil||producer.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(producer.Constant,token.EQL,tv.Value){return false}
   representative.effects[def]=typedIRRecoverCopiedInstruction(producer);effects[def]=true
  }
  if !typedIRRecoverSampledScalarValues(p,f,at,op.Inputs,call.Args,expected){return false}
  representative.effects[at]=typedIRRecoverCopiedInstruction(op);effects[at]=true;delete(prints,op.Span)
 }
 if len(prints)!=0||len(effects)!=len(f.Blocks[1].Instrs)||len(places)!=len(f.Places)-1{return false}
 for j:=range f.Blocks[1].Instrs{if !effects[typedIRRecoverSite{f,1,j}]{return false}}
 return true
}

func typedIRRecoverMultiCapturedTransparent(p *IRProgram,q *typedIRInterfacePlanner,formal *typedIRRecoverFormalPlan)*typedIRRecoverTransparentPlan{
 if formal==nil||formal.program!=p||len(formal.captured)<2||len(formal.captured)>16||len(formal.capturedOwners)!=1{return nil}
 owner:=p.Function(p.Entry);representative:=formal.capturedOwners[owner]
 if representative==nil||representative.carrier==nil{return nil}
 r:=&typedIRRecoverTransparentPlan{program:p,planner:q,callers:map[*IRFunction]*typedIRRecoverInterfaceFrame{},
  leaves:map[*IRFunction]*typedIRRecoverTransparentLeaf{},transfers:map[typedIRRecoverSite]*typedIRRecoverTransparentTransfer{},carrier:representative.carrier}
 union:=&typedIRRecoverInterfaceFrame{owner:owner,locals:map[IRSymbolID]bool{},values:map[IRValueID]bool{},
  indexed:map[IRPlaceID]IRPlace{},operations:map[typedIRRecoverSite]IRInstr{},traps:map[typedIRRecoverSite]*typedIRRecoverInterfaceTrap{}}
 r.callers[owner]=union
 used:=map[*ast.Ident]bool{};origins:=map[*types.Func]bool{}
 for _,proof:=range formal.captured{
  if proof==nil||proof.owner!=owner||proof.carrier==nil{return nil}
  c:=proof.carrier
  if c.ownerData==nil||c.ownerData.owner!=owner||c.targetData==nil||c.targetData.owner!=proof.target||c.leaf==nil||
     c.transfer==nil||c.transfer.target!=c.leaf.owner||c.transfer.site.owner!=proof.target||c.transfer.ident==nil||
     r.callers[proof.target]!=nil||r.transfers[c.transfer.site]!=nil||used[c.transfer.ident]||
     !typedIRRecoverTransparentScalar(c.dynamic)||!typedIRRecoverExactInstruction(p,c.transfer.site,c.transfer.call)||
     len(c.ownerData.indexed)+len(c.ownerData.traps)!=0{return nil}
  for id:=range c.ownerData.locals{if union.locals[id]{return nil};union.locals[id]=true}
  for id:=range c.ownerData.values{if union.values[id]{return nil};union.values[id]=true}
  for at,op:=range c.ownerData.operations{if _,ok:=union.operations[at];ok||!typedIRRecoverExactInstruction(p,at,op){return nil};union.operations[at]=typedIRRecoverCopiedInstruction(op)}
  if old:=r.leaves[c.leaf.owner];old!=nil&&!reflect.DeepEqual(old,c.leaf){return nil}
  r.leaves[c.leaf.owner]=c.leaf;r.callers[proof.target]=c.targetData;r.transfers[c.transfer.site]=c.transfer
  used[c.transfer.ident]=true;origins[c.leaf.origin]=true
 }
 // Ordinary matching leaves enter the same complete transparent roster,
 // but their real call edge remains visible to the central walk.
 if formal.mixedAssigned!=nil{
  r.mixed=true
  for at,normal:=range formal.mixedAssigned{
   if normal==nil||normal.owner!=owner||at.owner!=owner||r.transfers[at]!=nil||used[normal.origin]||normal.origin==nil||normal.source==nil{return nil}
   leaf:=r.leaves[normal.leaf];fresh,yes:=typedIRRecoverMixedAssignedOccurrence(p,q,at)
   if leaf==nil||!yes||!reflect.DeepEqual(fresh,normal)||normal.descriptor!=leaf.resultKey||union.locals[normal.input]{return nil}
   union.locals[normal.input]=true
   boxAt:=-1
   for site,op:=range normal.operations{if op.Op==IRBox{if boxAt!=-1||site.owner!=owner||site.block!=1{return nil};boxAt=site.index}}
   if boxAt<1||boxAt+2>=at.index-1{return nil}
   // Only the independently matched input sample, box, declaration,
   // store and load are interface data operations. Do not mark the
   // actual IRCall, scalar result storage/load or builtin print.
   for _,j:=range []int{boxAt-1,boxAt,boxAt+1,boxAt+2,at.index-1}{
    site:=typedIRRecoverSite{owner,1,j};op,ok:=normal.operations[site]
    if !ok||op.Op==IRCall||!typedIRRecoverExactInstruction(p,site,op){return nil}
    if _,dup:=union.operations[site];dup{return nil};union.operations[site]=typedIRRecoverCopiedInstruction(op)
    for _,id:=range op.Inputs{union.values[id]=true};for _,id:=range op.Results{union.values[id]=true}
   }
   op,ok:=normal.operations[at];if !ok||op.Op!=IRCall||!typedIRRecoverExactInstruction(p,at,op){return nil}
   r.transfers[at]=&typedIRRecoverTransparentTransfer{at,typedIRRecoverCopiedInstruction(op),normal.source,normal.origin,leaf.owner,leaf.result}
   used[normal.origin]=true
  }
 }
 // Exhaust all lexical function references to participating generic
 // origins, not just one selected physical instantiation.
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Info==nil{return nil}
  for id,obj:=range pkg.Source.Info.Uses{
   if fn,ok:=obj.(*types.Func);ok&&origins[fn]{if !used[id]{return nil};delete(used,id)}
  }
 }
 if len(used)!=0{return nil}
 count:=0
 for _,f:=range p.Functions{if f==nil{return nil};for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  target:=p.Function(i.Symbol);if r.leaves[target]==nil{continue}
  at:=typedIRRecoverSite{f,block.ID,j};edge:=r.transfers[at]
  if edge==nil||edge.target!=target||!reflect.DeepEqual(edge.call,i){return nil};count++
 }}}
 if count!=len(r.transfers){return nil}
 return r
}

// The helper's one original deferred observer is registered once per
// dynamic invocation; there are several finite source transfers into
// that same helper, never several active or escaping queues.
func(s *typedIRRecoverFormalPlan) multiCapturedClosed(plan *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame,pending map[*IRFunction]*typedIRRecoverErrorProjection)bool{
 if s==nil||plan==nil||plan.program!=s.program||plan.formals!=s||len(s.captured)<2||len(s.capturedOwners)!=1||
    plan.transparent==nil||plan.combinedInit!=nil||plan.sliceIndexes!=nil||
    len(plan.constantReceivers)+len(plan.interfaceFrames)+len(plan.interfaceTrapSites)+len(plan.errorProjections)+len(pending)+
    len(plan.named)+len(plan.namedRegistrations)+len(plan.nilCalls)+len(plan.divisions)+len(plan.shifts)+len(plan.panicCalls)!=0||
    len(plan.literals)!=1||len(plan.formations)!=1||len(plan.registrations)!=1||len(plan.defers)!=1||len(plan.recoverCalls)!=1{return false}
 owner:=s.program.Function(s.program.Entry);rep:=s.capturedOwners[owner]
 if rep==nil||rep.carrier==nil||plan.transparent.carrier!=rep.carrier{return false}
 helper:=rep.helper
 mf,hf:=frames[owner],frames[helper]
 if mf==nil||hf==nil||len(mf.calls)!=len(s.captured)+len(s.mixedAssigned)||len(hf.calls)!=len(s.captured)||hf.defers!=1||
    len(hf.literals)!=1||len(hf.callbacks)!=0||len(plan.transparent.transfers)!=len(s.captured)+len(s.mixedAssigned)||plan.transparent.mixed!=(s.mixedAssigned!=nil){return false}
 if s.mixedAssigned==nil{
  for _,target:=range mf.calls{if target!=helper{return false}}
 }else{
  // Exact chronological actual main helper and independently matching
  // direct leaf call roles. Ordinary calls never enter helper.targets.
  expected:=map[typedIRRecoverSite]*IRFunction{}
  for _,proof:=range s.captured{if proof==nil||proof.owner!=owner||expected[proof.transfer]!=nil{return false};expected[proof.transfer]=helper}
  for at,normal:=range s.mixedAssigned{if normal==nil||normal.owner!=owner||expected[at]!=nil{return false};edge:=plan.transparent.transfers[at];if edge==nil||edge.target!=normal.leaf{return false};expected[at]=normal.leaf}
  ordinal:=0
  for j,op:=range owner.Blocks[1].Instrs{at:=typedIRRecoverSite{owner,1,j};if target:=expected[at];target!=nil{
   if op.Op!=IRCall||s.program.Function(op.Symbol)!=target||ordinal>=len(mf.calls)||mf.calls[ordinal]!=target{return false}
   ordinal++;delete(expected,at)
  }}
  if len(expected)!=0||ordinal!=len(mf.calls){return false}
 }
 targets:=map[*IRFunction]bool{}
 for _,proof:=range s.captured{
  if proof==nil||proof.owner!=owner||proof.helper!=helper||proof.carrier==nil||proof.carrier.leaf==nil||proof.carrier.transfer==nil||
     plan.transparent.transfers[proof.carrier.transfer.site]!=proof.carrier.transfer||targets[proof.target]{return false}
  targets[proof.target]=true
  tf:=frames[proof.target]
  if tf==nil||tf.defers!=0||len(tf.calls)!=1||tf.calls[0]!=proof.carrier.leaf.owner||
     len(tf.callbacks)+len(tf.funcTargets)+len(tf.literals)+len(tf.recoverSites)!=0{return false}
 }
 for _,target:=range hf.calls{if !targets[target]{return false};delete(targets,target)}
 if len(targets)!=0{return false}
 literal:=hf.literals[0];binding,ok:=plan.literals[literal]
 if !ok||binding.target!=literal||binding.registration.owner!=helper||plan.registrations[binding.registration]!=binding{return false}
 observer:=frames[literal]
 if observer==nil||observer.defers!=0||len(observer.recoverSites)!=1||
    len(observer.calls)+len(observer.callbacks)+len(observer.funcTargets)+len(observer.literals)+len(observer.panicSites)!=0{return false}
 for f,frame:=range frames{
  if frame==nil||len(frame.nilSites)+len(frame.callNilSites)!=0||frame.transparentTrap!=(plan.transparent.leaves[f]!=nil)||
     len(frame.divisionSites)+len(frame.shiftSites)+len(frame.sliceIndexSites)+len(frame.sliceViewSites)+len(frame.interfaceTrapSites)+len(frame.panicSites)!=0{return false}
  if f!=helper&&frame.defers!=0||f!=literal&&len(frame.recoverSites)!=0{return false}
 }
 for site:=range plan.recoverCalls{if site.owner!=literal{return false}}
 return true
}

// Independently authenticated complete mixed incoming partition and fresh explicit leaf proof.
type typedIRRecoverMixedPartitionReceipt struct {
 program *IRProgram
 bindings *typedIRInstanceBindings
 formal *typedIRRecoverFormalPlan
 captured map[typedIRRecoverSite]*typedIRRecoverCapturedFormalReceipt
 ordinary map[typedIRRecoverSite]*typedIRRecoverMixedAssignedReceipt
 leaves map[*IRFunction]*typedIRRecoverTransparentLeaf
}

func typedIRRecoverMixedPartition(p *IRProgram,q *typedIRInterfacePlanner,observe func(string))(*typedIRRecoverMixedPartitionReceipt,bool){
 stage:="closed ordinary graph"
 fail:=func()(*typedIRRecoverMixedPartitionReceipt,bool){if observe!=nil{observe(stage)};return nil,false}
 if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||len(p.Packages)!=2||
    p.Entry==0||p.archiveSource!=nil||p.pureSDKDiagnostic!=nil||p.manualPlan!=nil||p.dependencyCapsuleInput!=nil||
    p.ownedV7!=nil||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil{return fail()}
 owner:=p.Function(p.Entry)
 if !typedIRRecoverCapturedFormalFrame(owner)||len(owner.CapturedCells)<2||len(owner.CapturedCells)>16{return fail()}
 pkg:=p.SourcePackage(owner.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||len(pkg.Type.Imports())!=0||len(pkg.Info.InitOrder)!=0{return fail()}
 stage="independent ordinary assigned occurrence roster"
 ordinary:=map[typedIRRecoverSite]*typedIRRecoverMixedAssignedReceipt{}
 for j,i:=range owner.Blocks[1].Instrs{
  if i.Op!=IRCall||len(i.Results)!=1{continue}
  at:=typedIRRecoverSite{owner,1,j}
  if r,ok:=typedIRRecoverMixedAssignedOccurrence(p,q,at);ok&&r!=nil{ordinary[at]=r}
 }
 if len(ordinary)==0||len(ordinary)>16{return fail()}
 stage="complete finite parent/capture/formal source and physical union"
 formal,ok:=prepareTypedIRRecoverFormalWithCapturedMode(p,q,true,ordinary)
 if !ok||formal==nil||len(formal.captured)!=len(owner.CapturedCells)||len(formal.capturedOwners)!=1||len(formal.owners)!=1{return fail()}
 rep:=formal.capturedOwners[owner]
 if rep==nil||rep.helper==nil{return fail()}
 helper:=rep.helper
 stage="independent exact captured and ordinary leaf occurrence roles"
 out:=&typedIRRecoverMixedPartitionReceipt{p,q.familyBindings,formal,map[typedIRRecoverSite]*typedIRRecoverCapturedFormalReceipt{},ordinary,map[*IRFunction]*typedIRRecoverTransparentLeaf{}}
 used:=map[*ast.Ident]typedIRRecoverSite{}
 origins:=map[*types.Func]bool{}
 names:=map[string]*types.Func{}
 admittedFrames:=map[*IRFunction]bool{owner:true,helper:true}
 captureSites:=map[*IRFunction]typedIRRecoverSite{}
 for _,r:=range formal.captured{
  if r==nil||r.owner!=owner||r.helper!=helper||r.target==nil||r.carrier==nil||r.carrier.leaf==nil||r.carrier.transfer==nil||
     admittedFrames[r.target]||r.carrier.transfer.site.owner!=r.target{return fail()}
  c:=r.carrier;at:=c.transfer.site
  leaf,call,id,yes:=typedIRRecoverMixedPartitionExplicitLeaf(p,q,at)
  if !yes||!reflect.DeepEqual(leaf,c.leaf)||call!=c.transfer.source||id!=c.transfer.ident||id==nil||leaf.owner!=c.transfer.target||
     !typedIRRecoverExactInstruction(p,at,c.transfer.call)||out.captured[at]!=nil||used[id].owner!=nil{return fail()}
  if old:=out.leaves[leaf.owner];old!=nil&&!reflect.DeepEqual(old,leaf){return fail()}
  if old:=names[leaf.origin.Name()];old!=nil&&old!=leaf.origin{return fail()}
  out.leaves[leaf.owner]=leaf;out.captured[at]=r;used[id]=at;origins[leaf.origin]=true;names[leaf.origin.Name()]=leaf.origin
  admittedFrames[r.target]=true;captureSites[r.target]=r.formation
 }
 // Initially ordinary matching must share an independently captured
 // exact specialization; distinct specialization or sibling cannot
 // silently create a new leaf or borrow a captured recovery context.
 for at,r:=range ordinary{
  if r==nil||r.owner!=owner||r.source==nil||r.origin==nil||out.captured[at]!=nil||used[r.origin].owner!=nil{return fail()}
  leaf:=out.leaves[r.leaf]
  current,call,id,yes:=typedIRRecoverMixedPartitionExplicitLeaf(p,q,at)
  if leaf==nil||!yes||!reflect.DeepEqual(current,leaf)||call!=r.source||id!=r.origin||r.descriptor!=leaf.resultKey{return fail()}
  used[r.origin]=at
 }
 for leaf:=range out.leaves{if admittedFrames[leaf]{return fail()};admittedFrames[leaf]=true}
 stage="exact original observer and complete actual frame roster"
 def,ok:=helper.Body.List[0].(*ast.DeferStmt)
 if !ok||def.Call==nil{return fail()}
 var observer *IRFunction
 for j,i:=range helper.Blocks[1].Instrs{
  if i.Op!=IRMakeClosure||i.Span!=p.SpanNode(def.Call.Fun)||j+1>=len(helper.Blocks[1].Instrs){continue}
  a,b:=typedIRRecoverSite{helper,1,j},typedIRRecoverSite{helper,1,j+1}
  binding,yes:=typedIRRecoverLiteralBinding(p,q,helper,a,b,i,helper.Blocks[1].Instrs[j+1])
  if !yes||observer!=nil||binding.target==nil{return fail()};observer=binding.target
 }
 if observer==nil||admittedFrames[observer]{return fail()}
 admittedFrames[observer]=true
 if len(admittedFrames)!=len(p.Functions){return fail()}
 for _,f:=range p.Functions{if f==nil||!admittedFrames[f]||p.Function(f.Symbol)!=f{return fail()}}
 stage="complete checked lexical origin occurrence bijection"
 lexical:=map[*ast.Ident]bool{}
 for _,file:=range pkg.Files{
  if file==nil{return fail()}
  valid:=true
  ast.Inspect(file,func(node ast.Node)bool{
   id,ok:=node.(*ast.Ident);if !ok{return valid}
   origin:=names[id.Name]
   if origin==nil{return valid}
   def,use:=pkg.Info.Defs[id],pkg.Info.Uses[id]
   // A checked local definition may shadow the generic origin. Its
   // declaration identity and scope are independent of the name.
   if def!=nil{
    v:=reflect.ValueOf(def)
    if v.Kind()!=reflect.Ptr||v.IsNil()||use!=nil||def.Name()!=id.Name||def.Pos()!=id.Pos()||def.Pkg()!=pkg.Type||
       used[id].owner!=nil{valid=false;return false}
    if typedIRRecoverCurrentStructMemberDef(p,pkg,id,def)||typedIRRecoverCurrentInterfaceMemberDef(p,pkg,id,def){return true}
    if def.Parent()==nil||def.Parent().Lookup(id.Name)!=def{valid=false;return false}
    return true
   }
   // Rejoin the lexical binding rather than trust a copied Uses entry
   // or reject a genuinely shadowing local by spelling alone.
   scope:=pkg.Type.Scope().Innermost(id.Pos())
   v:=reflect.ValueOf(use)
   if use==nil||v.Kind()!=reflect.Ptr||v.IsNil()||use.Name()!=id.Name||scope==nil{valid=false;return false}
   _,live:=scope.LookupParent(id.Name,id.Pos())
   if live!=use{valid=false;return false}
   if use!=origin{
    if used[id].owner!=nil{valid=false;return false}
    return true
   }
   if used[id].owner==nil||lexical[id]{valid=false;return false}
   lexical[id]=true;return true
  })
  if !valid{return fail()}
 }
 for id,obj:=range pkg.Info.Uses{
  origin,ok:=obj.(*types.Func)
  if ok&&origins[origin]&&(!lexical[id]||used[id].owner==nil){return fail()}
 }
 if len(lexical)!=len(used){return fail()}
 stage="complete physical leaf and closure incoming bijection"
 seen:=map[typedIRRecoverSite]bool{}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRRecoverSite{f,block.ID,j}
  target:=p.Function(i.Symbol)
  if captureAt,yes:=captureSites[target];yes&&at!=captureAt{return fail()}
  if i.Closure!=0{
   for target,captureAt:=range captureSites{if i.Closure==target.Closure&&at!=captureAt{return fail()}}
  }
  physicalOrigin:=false
  if i.Symbol!=0{
   if int(i.Symbol)>=len(p.Symbols){return fail()}
   if fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func);ok&&origins[fn]{physicalOrigin=true}
  }
  if i.Instance!=0{if inst:=q.familyBindings.Graph.Instance(i.Instance);inst!=nil&&origins[inst.Origin]{physicalOrigin=true}}
  if !physicalOrigin&&out.leaves[target]==nil{continue}
  if out.leaves[target]==nil||seen[at]||i.Op!=IRCall{return fail()}
  cap,normal:=out.captured[at],ordinary[at]
  if (cap==nil)==(normal==nil){return fail()}
  if cap!=nil{if cap.carrier.transfer.target!=target||!reflect.DeepEqual(cap.carrier.transfer.call,i){return fail()}}
  if normal!=nil{op,yes:=normal.operations[at];if !yes||normal.leaf!=target||!reflect.DeepEqual(op,i){return fail()}}
  seen[at]=true
 }}}
 if len(seen)!=len(out.captured)+len(ordinary){return fail()}
 return out,true
}

// The exact current V3 specialization premises are reused for captured direct leaf calls.
func typedIRRecoverMixedPartitionExplicitLeaf(p *IRProgram,q *typedIRInterfacePlanner,at typedIRRecoverSite)(*typedIRRecoverTransparentLeaf,*ast.CallExpr,*ast.Ident,bool){
 fail:=func()(*typedIRRecoverTransparentLeaf,*ast.CallExpr,*ast.Ident,bool){return nil,nil,nil,false}
 if p==nil||q==nil||q.familyBindings==nil||q.familyBindings.Graph==nil||at.owner==nil||at.block!=1||at.index<0||len(at.owner.Blocks)!=2||at.index>=len(at.owner.Blocks[1].Instrs){return fail()}
 f:=at.owner;b:=q.familyBindings;pkg:=p.SourcePackage(f.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{return fail()}
 info:=pkg.Info;i:=f.Blocks[1].Instrs[at.index];same:=typedIRRecoverTransparentSame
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
 if !ok||call!=sourceCall||fnID!=sourceID||len(i.Results)>1||len(i.Inputs)!=1||i.Op!=IRCall||i.Callee!=0||len(i.Places)!=0||target==nil||
    !typedIRRetainedPlainLocalEffect(normalizedCall)||!typedIRRecoverExactInstruction(p,at,i)||!typedIRRecoverFormalOrder(at,i){return fail()}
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

 return leaf,call,fnID,true
}

