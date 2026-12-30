package compiler

// Closed element-family receipt for an ordinary slice formal. This is
// storage/source evidence, independent of the eventual consumer. It
// never selects an index value or changes the ordinary bounds checks.
import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

type typedIRClosedIndexedUse struct {
 id *ast.Ident
 index *ast.IndexExpr
 length *ast.CallExpr
}

func typedIRClosedSliceElement(t types.Type) types.Type {
 if t==nil{return nil}
 s,ok:=types.Unalias(t).(*types.Slice)
 if !ok || !types.Identical(s.Elem(),types.Universe.Lookup("any").Type()){return nil}
 return s.Elem()
}

func typedIRClosedIndexedUses(f *IRFunction,source *Package,formal *types.Var)(map[*ast.Ident]typedIRClosedIndexedUse,bool){
 uses:=map[*ast.Ident]typedIRClosedIndexedUse{}
 if f.Body==nil||source.Info==nil{return nil,false}
 // Only direct rvalue index and canonical len uses. No header aliases,
 // projections of an address, backing writes or nested callable use.
 var stack []ast.Node
 good:=true
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if n==nil{stack=stack[:len(stack)-1];return true}
  stack=append(stack,n)
  switch x:=n.(type){
  case *ast.IndexExpr:
   id,ok:=ast.Unparen(x.X).(*ast.Ident)
   if !ok||source.Info.Uses[id]!=formal{break}
   for j:=0;j<len(stack)-1;j++{
    if _,nested:=stack[j].(*ast.FuncLit);nested{good=false}
   }
   // An interface index may be read but never assigned or addressed.
   node:=ast.Node(x)
   j:=len(stack)-2
   for j>=0{if _,ok:=stack[j].(*ast.ParenExpr);!ok{break};node=stack[j];j--}
   if j>=0{switch parent:=stack[j].(type){
   case *ast.AssignStmt:
    for _,lhs:=range parent.Lhs{if lhs==node{good=false}}
   case *ast.IncDecStmt:good=false
   case *ast.UnaryExpr:if parent.Op==token.AND{good=false}
   case *ast.RangeStmt:if parent.Key==node||parent.Value==node{good=false}
   }}
   if _,dup:=uses[id];dup{good=false}
   uses[id]=typedIRClosedIndexedUse{id:id,index:x}
  case *ast.CallExpr:
   fun,ok:=ast.Unparen(x.Fun).(*ast.Ident)
   if !ok||source.Info.Uses[fun]!=types.Universe.Lookup("len")||len(x.Args)!=1||x.Ellipsis.IsValid(){break}
   id,ok:=ast.Unparen(x.Args[0]).(*ast.Ident)
   if !ok||source.Info.Uses[id]!=formal{break}
   for j:=0;j<len(stack)-1;j++{if _,nested:=stack[j].(*ast.FuncLit);nested{good=false}}
   if _,dup:=uses[id];dup{good=false}
   uses[id]=typedIRClosedIndexedUse{id:id,length:x}
  }
  return true
 })
 if !good||len(uses)==0||len(uses)>4096{return nil,false}
 for id,obj:=range source.Info.Uses{if obj==formal{if _,ok:=uses[id];!ok{return nil,false}}}
 return uses,true
}

// Independent full physical edge census, including non-instruction
// Place and terminator edges and selected channel operands.
type typedIRClosedIndexedRow struct{at typedIRStaticCallablePosition;op IRInstr}
type typedIRClosedIndexedCensus struct {
 uses map[IRValueID]int
 placeUses map[IRPlaceID][]typedIRClosedIndexedRow
 parents map[IRPlaceID]int
 symbols map[IRSymbolID]int
}
func typedIRClosedIndexedEdges(f *IRFunction)*typedIRClosedIndexedCensus{
 c:=&typedIRClosedIndexedCensus{uses:map[IRValueID]int{},placeUses:map[IRPlaceID][]typedIRClosedIndexedRow{},parents:map[IRPlaceID]int{},symbols:map[IRSymbolID]int{}}
 for _,pl:=range f.Places{
  if pl.Parent!=0{c.parents[pl.Parent]++}
  if pl.Base!=0{c.uses[pl.Base]++}
  if pl.Index!=0{c.uses[pl.Index]++}
 }
 for _,block:=range f.Blocks{
  for _,v:=range block.Term.Inputs{c.uses[v]++}
  for j,op:=range block.Instrs{
   row:=typedIRClosedIndexedRow{typedIRStaticCallablePosition{block.ID,j},op}
   if op.Symbol!=0{c.symbols[op.Symbol]++}
   if op.Callee!=0{c.uses[op.Callee]++}
   for _,v:=range op.Inputs{c.uses[v]++}
   for _,s:=range op.SelectCases{if s.Channel!=0{c.uses[s.Channel]++};if s.Send!=0{c.uses[s.Send]++}}
   for _,pl:=range op.Places{c.placeUses[pl]=append(c.placeUses[pl],row)}
  }
 }
 return c
}

func typedIRClosedIndexedSourceStorage(b *typedIRInstanceBindings,f *IRFunction,ix *typedIRStaticCallableIndex)*typedIRExplicitReceiverStorage{
 return &typedIRExplicitReceiverStorage{b:b,p:b.Program,f:f,index:ix,source:ix.base.source,activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
}

// Authenticate every normal load from one actual formal, not merely
// the selected formatter operand. The header is never forwarded or
// written, and no address into its fresh incoming backing escapes.
func typedIRClosedIndexedFormalReads(b *typedIRInstanceBindings,f *IRFunction,slot IRSymbolID,formal *types.Var,want types.Type,selected IRValueID)(bool){
 p:=b.Program
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil||ix.base==nil||ix.base.source==nil{return false}
 source:=ix.base.source
 uses,ok:=typedIRClosedIndexedUses(f,source,formal)
 if !ok{return false}
 c:=typedIRClosedIndexedEdges(f)
 if c.symbols[slot]!=0{return false}
 for _,other:=range p.Functions{
  if other==nil{ return false }
  for _,id:=range append(append([]IRSymbolID{},other.Captures...),other.CapturedCells...){if id==slot{return false}}
  if other==f{continue}
  for _,pl:=range other.Places{if pl.Symbol==slot{return false}}
  for _,block:=range other.Blocks{for _,op:=range block.Instrs{if op.Symbol==slot{return false}}}
 }
 x:=typedIRClosedIndexedSourceStorage(b,f,ix)
 bySpan:=map[IRSpan]typedIRClosedIndexedUse{}
 for id,use:=range uses{sp:=p.SpanNode(id);if sp.File==0||bySpan[sp].id!=nil{return false};bySpan[sp]=use}
 seen:=map[*ast.Ident]bool{}
 selectedSeen:=false
 for j,pl:=range f.Places{
  if pl.Symbol!=slot{continue}
  id:=IRPlaceID(j)
  use:=bySpan[pl.Span]
  if id==0||pl.ID!=id||use.id==nil||seen[use.id]||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||c.parents[id]!=0||len(c.placeUses[id])!=1{return false}
  seen[use.id]=true
  row:=c.placeUses[id][0];op:=row.op
  if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1||op.Places[0]!=id||len(op.Inputs)!=0||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||op.Span!=pl.Span{return false}
  base:=op.Results[0]
  if c.uses[base]!=1||!ix.instructionAt(row.at,op)||!x.symbol(use.id,id,want)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,base),want)||op.Type!=pl.Type{return false}
  if use.index!=nil{
   count:=0
   for k,indexPlace:=range f.Places{
    if indexPlace.Base!=base{continue}
    pid:=IRPlaceID(k)
    if pid==0||indexPlace.ID!=pid||indexPlace.Kind!=IRPlaceIndex||indexPlace.Parent!=0||c.parents[pid]!=0||len(c.placeUses[pid])!=1{return false}
    r:=c.placeUses[pid][0];i:=r.op
    if i.Op!=IRLoad||len(i.Results)!=1||len(i.Places)!=1||i.Places[0]!=pid||i.Symbol!=0||len(i.Inputs)!=0||!typedIRRetainedPlainLocalEffect(i)||!x.span(use.index,i.Span)||!ix.instructionAt(r.at,i){return false}
    elem:=typedIRClosedSliceElement(want)
    if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),elem)||i.Type!=indexPlace.Type{return false}
    if _,good:=x.placeEnd(use.index,pid,elem,r.at,0);!good{return false}
    if i.Results[0]==selected{selectedSeen=true}
    count++
   }
   if count!=1{return false}
  }else if use.length!=nil{
   count:=0
   for _,block:=range f.Blocks{for k,i:=range block.Instrs{
    if i.Op!=IRLen||len(i.Inputs)!=1||i.Inputs[0]!=base{continue}
    at:=typedIRStaticCallablePosition{block.ID,k}
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("len")||len(i.Results)!=1||len(i.Places)!=0||!typedIRRetainedPlainLocalEffect(i)||!x.span(use.length,i.Span)||!ix.dominates(row.at,at)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Typ[types.Int]){return false}
    count++
   }}
   if count!=1{return false}
  }else{return false}
 }
 return selectedSeen&&len(seen)==len(uses)
}

func typedIRClosedIndexedCallIdent(call *ast.CallExpr)*ast.Ident{
 e:=ast.Unparen(call.Fun)
 switch i:=e.(type){case *ast.IndexExpr:e=ast.Unparen(i.X);case *ast.IndexListExpr:e=ast.Unparen(i.X)}
 id,_:=e.(*ast.Ident)
 return id
}

// Fresh literal element families: every exact source element is
// physically sampled in original order, boxed or contextual true nil,
// and transferred once. No literal identity or application names.
func typedIRClosedIndexedLiteral(q *typedIRInterfacePlanner,caller *IRFunction,ix *typedIRStaticCallableIndex,c *typedIRClosedIndexedCensus,arg ast.Expr,value IRValueID,want types.Type,at typedIRStaticCallablePosition)(typedIRDirectFamily,bool){
 p:=q.program
 x:=typedIRClosedIndexedSourceStorage(q.familyBindings,caller,ix)
 literal,ok:=ast.Unparen(arg).(*ast.CompositeLit)
 elem:=typedIRClosedSliceElement(want)
 if !ok||elem==nil||len(literal.Elts)==0||len(literal.Elts)>4096||!typedIRMethodSiteIdentical(x.actual(literal),want)||c.uses[value]!=1{return nil,false}
 op,ok:=ix.producer(value);pos:=ix.positions[value]
 if !ok||op.Op!=IRComposite||op.Symbol!=0||len(op.Results)!=1||op.Results[0]!=value||len(op.Places)!=0||!x.span(arg,op.Span)||!ix.dominates(pos,at)||len(op.Inputs)!=len(literal.Elts)||len(op.CompositeKeys)!=len(literal.Elts)||op.Index!=len(literal.Elts)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,caller,value),want)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),want){return nil,false}
 plain:=op;plain.CompositeKeys=nil;plain.Index=0
 if !typedIRRetainedPlainLocalEffect(plain){return nil,false}
 family:=typedIRDirectFamily{}
 var previous typedIRStaticCallablePosition
 for j,arg:=range literal.Elts{
  if _,keyed:=arg.(*ast.KeyValueExpr);keyed||len(op.CompositeKeys[j])!=1||op.CompositeKeys[j][0]!=j{return nil,false}
  member:=op.Inputs[j]
  if c.uses[member]!=1{return nil,false}
  box,ok:=ix.producer(member);bp:=ix.positions[member]
  if !ok||len(box.Results)!=1||box.Results[0]!=member||!typedIRRetainedPlainLocalEffect(box)||box.Symbol!=0||len(box.Places)!=0||!x.span(arg,box.Span)||!ix.dominates(bp,pos)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),elem)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,caller,member),elem){return nil,false}
  if j>0&&!ix.dominates(previous,bp){return nil,false}
  x.after=previous
  actual:=x.actual(arg)
  if actual==nil{return nil,false}
  if types.Identical(actual,types.Typ[types.UntypedNil]){
   id,ok:=ast.Unparen(arg).(*ast.Ident)
   if !ok||x.source.Info.Uses[id]!=types.Universe.Lookup("nil")||!types.AssignableTo(actual,elem)||box.Op!=IRZero||len(box.Inputs)!=0{return nil,false}
   family[typedIRDirectAtom{kind:directFamilyNil}]=true
  }else{
   concrete:=types.Default(actual)
   if !types.Identical(concrete,types.Typ[types.Int])&&!types.Identical(concrete,types.Typ[types.String])&&!types.Identical(concrete,types.Typ[types.Bool]){return nil,false}
   if box.Op!=IRBox||len(box.Inputs)!=1||c.uses[box.Inputs[0]]!=1||!x.value(arg,box.Inputs[0],concrete,bp,0,false){return nil,false}
   // Only actual already represented concrete scalar boxes. The
   // consumer sees canonical type IDs, not guessed dynamic tags.
   tid:=caller.Values[box.Inputs[0]].Type
   if !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,tid),concrete){return nil,false}
   family[typedIRDirectAtom{kind:directFamilyConcrete,typ:tid}]=true
  }
  previous=bp
 }
 return family,len(family)!=0
}

// Establish the actual own-command entry identity without imposing
// the narrower ordinary callable family profile used for report callers.
// An unrelated synthetic range-defer owner does not change which
// original main declaration is the selected command entry.
func typedIRClosedIndexedCommandEntry(p *IRProgram,b *typedIRInstanceBindings,src *Package,owner IRPackageID,entry *IRFunction)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||src==nil||src.Type==nil||src.Info==nil||
  owner==0||int(owner)>=len(p.Packages)||p.SourcePackage(owner)!=src||p.packageIDs[src.Type]!=owner||
  entry==nil||entry.Symbol==0||entry.Symbol!=p.Entry||int(entry.Symbol)>=len(p.Symbols)||p.Function(entry.Symbol)!=entry||
  entry.Package!=owner||entry.Instance==0||entry.Closure!=0||entry.InitOwner||entry.Receiver!=0||
  entry.ManualAdapter!=0||entry.localResource!=nil||len(entry.Captures)!=0||
  entry.Entry==0||int(entry.Entry)>=len(entry.Blocks)||entry.Blocks[entry.Entry].ID!=entry.Entry||
  entry.Decl==nil||entry.Decl.Name==nil||entry.Body==nil||entry.Body!=entry.Decl.Body||
  entry.File==0||int(entry.File)>=len(p.Files)||p.Files[entry.File].Package!=owner||
  b.sourceFile(src,entry.Body)!=entry.File{return false}
 origin,ok:=src.Type.Scope().Lookup("main").(*types.Func)
 if !ok||origin==nil||origin.Pkg()!=src.Type||origin.Parent()!=src.Type.Scope()||origin.Origin()!=origin||
  src.Info.Defs[entry.Decl.Name]!=origin{return false}
 sourceSig,ok:=origin.Type().(*types.Signature)
 if !ok||sourceSig.Recv()!=nil||sourceSig.Variadic()||typedIRParamLen(sourceSig.TypeParams())!=0||
  typedIRParamLen(sourceSig.RecvTypeParams())!=0||sourceSig.Params().Len()!=0||sourceSig.Results().Len()!=0||
  len(entry.Params)!=0||len(entry.Results)!=0{return false}
 inst:=b.Graph.Instance(entry.Instance)
 selected,ok:=b.Graph.concreteOrigin(origin,nil)
 if !ok||selected!=entry.Instance||inst==nil||inst.ID!=entry.Instance||inst.Origin!=origin||inst.Package!=src||
  inst.External||inst.InitOwner||inst.Decl!=entry.Decl||inst.Signature==nil||
  !types.Identical(inst.Signature,sourceSig)||b.functions[entry.Instance]!=entry.Symbol{return false}
 row:=p.Symbols[entry.Symbol]
 sig:=directFamilySignature(p,entry.Signature)
 return row.ID==entry.Symbol&&row.Kind==IRSymbolFunc&&!row.External&&row.Package==owner&&row.Object==origin&&
  row.Type==entry.Signature&&sig!=nil&&types.Identical(sig,sourceSig)
}

// A source occurrence is not a runtime caller merely because the
// package checker retained its lexical declaration. Restrict this
// exception to ordinary complete commands in their own entry package;
// retain the prior all-source-use requirement for other profiles.
func typedIRClosedIndexedSourceOccurrences(p *IRProgram,b *typedIRInstanceBindings,src *Package,owner IRPackageID,origin *types.Func)(map[*ast.Ident]bool,bool){
 uses:=map[*ast.Ident]bool{}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||src==nil||src.Info==nil||origin==nil{return nil,false}
 for id,obj:=range src.Info.Uses{if obj==origin{uses[id]=false}}
 if len(uses)==0||len(uses)>4096{return nil,false}
 g:=b.Graph
 // Profiles outside the own ordinary entry package retain the old
 // all-source requirement. Once the eligible census applies, a
 // malformed or incomplete source/physical inventory is a failed
 // proof, not permission to fall back to lexical identifiers.
 if p.Entry==0||g.selectedSourceProgram!=nil||g.manualPlan!=nil{return uses,true}
 // Actual archived source is not this ordinary own-command
 // exception, even when its selected/manual graph fields are nil.
 // Keep the prior complete lexical roster; malformed archive custody
 // cannot be used as an alternate entry-profile fallback.
 if p.archiveSource!=nil{
  if _,err:=p.archiveSource.sourceReceipt(p);err!=nil{return nil,false}
  return uses,true
 }
 if src.Type==nil{return nil,false}
 if src.Type.Name()!="main"{return uses,true}
 if owner==0||int(owner)>=len(p.Packages)||p.Packages[owner].Source!=src||
  g.packages[src.Type]!=src{return nil,false}
 entry:=p.Function(p.Entry)
 if entry==nil{return nil,false}
 if entry.Package!=owner{return uses,true}
 if !typedIRClosedIndexedCommandEntry(p,b,src,owner,entry)||g.expanded!=len(g.instances){return nil,false}
 pkg:=p.Packages[owner]
 if len(pkg.Files)!=len(src.Files){return nil,false}
 parents:=map[ast.Node]ast.Node{}
 files:=map[*ast.File]bool{}
 for _,id:=range pkg.Files{
  if id==0||int(id)>=len(p.Files)||p.Files[id].Package!=owner||p.Files[id].AST==nil{return nil,false}
  file:=p.Files[id].AST;actual:=0
  for _,x:=range src.Files{if x==file{actual++}}
  if actual!=1||files[file]{return nil,false}
  files[file]=true
  for child,parent:=range parentNodes(file){if _,dup:=parents[child];dup{return nil,false};parents[child]=parent}
 }
 if len(files)!=len(src.Files){return nil,false}

 // Reuse the existing complete demand-graph lexical-owner proof.
 // Additionally retain the exact reverse physical instance/closure
 // census for every selected body of this source package: a copied
 // missing concrete specialization cannot look like unentered source.
 entered:=map[*IRFunction]bool{}
 for j,inst:=range g.Instances(){
  if inst==nil||inst.ID!=IRInstanceID(j+1)||g.Instance(inst.ID)!=inst{return nil,false}
  if inst.Package!=src||inst.External{continue}
  sym:=b.functions[inst.ID]
  f:=p.Function(sym)
  if sym==0||f==nil||entered[f]||f.Symbol!=sym||f.Package!=owner||f.Instance!=inst.ID||
   f.Closure!=0||f.InitOwner!=inst.InitOwner||f.Decl!=inst.Decl{return nil,false}
  if inst.Decl!=nil&&f.Body!=inst.Decl.Body||inst.Decl==nil&&!inst.InitOwner{return nil,false}
  entered[f]=true
 }
 for j,c:=range g.Closures(){
  if c==nil||c.ID!=IRClosureID(j+1)||g.Closure(c.ID)!=c{return nil,false}
  if c.Package!=src{continue}
  sym:=b.closures[c.ID];f:=p.Function(sym)
  if sym==0||f==nil||entered[f]||f.Symbol!=sym||f.Package!=owner||f.Instance!=c.Instance||
   f.Closure!=c.ID||f.Decl!=nil||f.InitOwner||(c.Literal==nil)==(c.Range==nil){return nil,false}
  body:=f.Body
  if body==nil||c.Literal!=nil&&body!=c.Literal.Body||c.Range!=nil&&body!=c.Range.Body{return nil,false}
  entered[f]=true
 }
 for id:=range b.functions{if g.Instance(id)==nil{return nil,false}}
 for id:=range b.closures{if g.Closure(id)==nil{return nil,false}}
 physical:=map[*IRFunction]bool{}
 for _,f:=range p.Functions{
  if f==nil{return nil,false}
  if f.Package!=owner{continue}
  if !entered[f]||physical[f]||p.Function(f.Symbol)!=f{return nil,false}
  physical[f]=true
 }
 if len(physical)!=len(entered){return nil,false}

 // Only an exact ordinary declaration BODY can be absent. Keep
 // initializer, type context, nested literal and unresolved ownership
 // in the unchanged active census, where they still fail closed.
 inBody:=func(id *ast.Ident,fn *ast.FuncDecl)bool{
  for n:=ast.Node(id);n!=nil;n=parents[n]{if n==fn.Body{return true}}
  return false
 }
 unentered:=func(id *ast.Ident)(*types.Func,bool){
  fn,ok:=typedIRNearestOwner(parents,id).(*ast.FuncDecl)
  if !ok||fn==nil||fn.Body==nil||!inBody(id,fn){return nil,false}
  obj,ok:=src.Info.Defs[fn.Name].(*types.Func)
  if !ok||obj==nil||obj.Pkg()!=src.Type||obj.Origin()!=obj||obj.Name()=="init"{return nil,false}
  sig,ok:=obj.Type().(*types.Signature)
  if !ok||sig.Recv()!=nil||!typedIRGlobalUnemittedLexicalOwner(p,b,src,parents,fn){return nil,false}
  for _,refs:=range g.refs{for _,ref:=range refs{
   if ref.Origin!=nil&&ref.Origin.Origin()==obj{return nil,false}
  }}
  for _,sym:=range p.Symbols[1:]{
   if actual,ok:=sym.Object.(*types.Func);ok&&actual!=nil&&actual.Origin()==obj{return nil,false}
  }
  return obj,true
 }
 for id:=range uses{
  obj,ok:=unentered(id);if !ok{continue}
  // An incoming occurrence in an active or unresolved lexical frame
  // is not an unentered declaration receipt, even when a separate
  // constant-folding proof removed that physical occurrence.
  clear:=true
  for ref,use:=range src.Info.Uses{
   fn,ok:=use.(*types.Func)
   if !ok||fn==nil||fn.Origin()!=obj{continue}
   if _,ok:=unentered(ref);!ok{clear=false;break}
  }
  if clear{delete(uses,id)}
 }
 return uses,len(uses)!=0
}

// All active direct callers of the exact instantiated declaration,
// joined against all checked source occurrences of its lexical origin.
// Any retained/unentered/unknown occurrence denies the whole receipt.
func typedIRClosedIndexedCallers(q *typedIRInterfacePlanner,target *IRFunction,ordinal int,want types.Type)(typedIRDirectFamily,bool){
 p,b:=q.program,q.familyBindings
 inst:=b.Graph.Instance(target.Instance)
 if inst==nil||inst.Origin==nil||inst.Origin.Exported()||inst.Package==nil||inst.Package.Info==nil{return nil,false}
 origin,source:=inst.Origin,inst.Package
 allUses,ok:=typedIRClosedIndexedSourceOccurrences(p,b,source,target.Package,origin)
 if !ok{return nil,false}
 family:=typedIRDirectFamily{}
 callerCount:=0
 files:=newTypedIRRecursiveMethodFileIndex(p)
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
  var ix *typedIRStaticCallableIndex
  var edges *typedIRClosedIndexedCensus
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
   if !isTarget||ordinal>=len(call.Args)||ordinal>=len(op.Inputs)||call.Ellipsis.IsValid(){return nil,false}
   if ix==nil{ix=newTypedIRStaticCallableIndex(b,caller,files);if ix==nil||ix.base.source!=source{return nil,false};edges=typedIRClosedIndexedEdges(caller)}
   at:=typedIRStaticCallablePosition{block.ID,j}
   f,ok:=typedIRClosedIndexedLiteral(q,caller,ix,edges,call.Args[ordinal],op.Inputs[ordinal],want,at)
   if !ok{return nil,false}
   family=directFamilyUnion(family,f);callerCount++
   if callerCount>4096{return nil,false}
  }}
  if len(seen)!=len(calls){return nil,false}
 }
 for _,seen:=range allUses{if !seen{return nil,false}}
 return family,callerCount>0&&len(family)>0
}

func (q *typedIRInterfacePlanner) closedIndexedInterfaceFormalFamily(f *IRFunction,v IRValueID,load IRInstr)(typedIRDirectFamily,bool){
 if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||q.familyBindings.Graph==nil||f==nil{return nil,false}
 p,b:=q.program,q.familyBindings
 if !typedIRStaticCallableFamilyBody(b,f)||f.Closure!=0||f.Receiver!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||len(load.Results)!=1||load.Results[0]!=v||load.Op!=IRLoad||len(load.Places)!=1{return nil,false}
 pid:=load.Places[0]
 if pid==0||int(pid)>=len(f.Places){return nil,false}
 pl:=f.Places[pid]
 if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Base==0||pl.Index==0{return nil,false}
 ix:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{return nil,false}
 actual,ok:=ix.producer(v)
 if !ok||!reflect.DeepEqual(load,actual){return nil,false}
 base,ok:=ix.producer(pl.Base)
 if !ok||base.Op!=IRLoad||len(base.Places)!=1{return nil,false}
 bid:=base.Places[0]
 if bid==0||int(bid)>=len(f.Places){return nil,false}
 slot:=f.Places[bid].Symbol
 if slot==0||int(slot)>=len(p.Symbols)||f.Places[bid].Kind!=IRPlaceSymbol{return nil,false}
 ordinal:=-1
 for j,id:=range f.Params{if id==slot{if ordinal>=0{return nil,false};ordinal=j}}
 if ordinal<0{return nil,false}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Origin==nil||inst.Signature==nil||inst.Signature.Variadic()||ordinal>=inst.Signature.Params().Len(){return nil,false}
 row:=p.Symbols[slot]
 formal,ok:=row.Object.(*types.Var)
 if !ok||row.Global||row.External||row.Package!=f.Package||row.ID!=slot||b.locals[f.Instance][formal]!=slot{return nil,false}
 lexical,ok:=inst.Origin.Type().(*types.Signature)
 if !ok||ordinal>=lexical.Params().Len()||lexical.Params().At(ordinal)!=formal{return nil,false}
 want:=inst.Signature.Params().At(ordinal).Type()
 elem:=typedIRClosedSliceElement(want)
 if elem==nil||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),want)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),elem){return nil,false}
 if !typedIRClosedIndexedFormalReads(b,f,slot,formal,want,v){return nil,false}
 return typedIRClosedIndexedCallers(q,f,ordinal,want)
}
