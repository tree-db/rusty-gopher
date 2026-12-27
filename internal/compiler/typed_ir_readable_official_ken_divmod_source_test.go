package compiler

import(
 "bytes"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Untouched official integer division and remainder source diagnosis.
// Census exact checked source, physical operands and short-circuit edges.
// Several independent presentation boundaries remain; this is not an
// application execution or exceptional behavior claim.
func TestTypedIRUntouchedOfficialKenDivmodReadableBoundary(t *testing.T){
 source:=typedIRReadablePinnedOfficialSource(t,"ken/divmod.go","f1bd56ec66b85143316214eccc499aeba0816b1e")
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing exact official manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different official source ownership")}
 }
 fn:=readableStraightActualFunction(t,p,"main")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked source")}
 census:=make(map[token.Token]int)
 folded:=make(map[token.Token]int)
 physicalSource:=make(map[IRSpan]*ast.BinaryExpr)
 short:=make(map[IRSpan]*ast.BinaryExpr)
 ifSites:=make(map[IRSpan]IRSpan)
 ifPanic:=make(map[IRSpan]IRSpan)
 expressions:=make(map[IRSpan]ast.Expr)
 panicSource:=make(map[IRSpan]*ast.CallExpr)
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if _,literal:=node.(*ast.FuncLit);literal{return false}
  switch e:=node.(type){
  case *ast.IfStmt:
   logic,ok:=ast.Unparen(e.Cond).(*ast.BinaryExpr)
   if !ok||logic.Op!=token.LOR||e.Else!=nil||e.Body==nil{t.Fatal("different actual official IfStmt source")}
   span:=p.Span(fn.File,e)
   if pkg.Info.Types[logic].Value==nil{ifSites[p.Span(fn.File,logic)]=span}
   for _,statement:=range e.Body.List{
    expr,ok:=statement.(*ast.ExprStmt);if !ok{continue}
    call,ok:=ast.Unparen(expr.X).(*ast.CallExpr)
    if !ok||typedIRReadableCallObject(pkg.Info,call.Fun)!=types.Universe.Lookup("panic"){continue}
    if ifPanic[span].File!=0{t.Fatal("multiple actual source panic statements in IfStmt")}
    ifPanic[span]=p.Span(fn.File,call)
   }
   if ifPanic[span].File==0{t.Fatal("missing exact checked source panic in true body")}
  case *ast.CallExpr:
   if typedIRReadableCallObject(pkg.Info,e.Fun)==types.Universe.Lookup("panic"){
    if len(e.Args)!=1{t.Fatal("different actual panic operand")}
    tv:=pkg.Info.Types[ast.Unparen(e.Args[0])]
    if tv.Value==nil||tv.Value.Kind()!=constant.String||constant.StringVal(tv.Value)!="fail"{t.Fatal("different checked string panic source")}
    panicSource[p.Span(fn.File,e)]=e
   }
  case *ast.BinaryExpr:
   if e.Op==token.QUO||e.Op==token.REM||e.Op==token.LOR{
    census[e.Op]++
    tv,known:=pkg.Info.Types[e]
    if !known||tv.Type==nil{t.Fatal("missing actual checked binary type")}
    if tv.Value!=nil{folded[e.Op]++;break}
    span:=p.Span(fn.File,e)
    if e.Op==token.LOR{short[span]=e}else{physicalSource[span]=e}
   }
  }
  if e,ok:=node.(ast.Expr);ok{
   if _,paren:=e.(*ast.ParenExpr);!paren{expressions[p.Span(fn.File,e)]=e}
  }
  return true
 })
 if census[token.QUO]!=78||census[token.REM]!=78||census[token.LOR]!=39||
  folded[token.QUO]!=8||folded[token.REM]!=8||folded[token.LOR]!=4||len(short)!=35||len(ifSites)!=35||len(ifPanic)!=39||len(panicSource)!=39{
  t.Fatal("different exact checked official source census",census,folded,len(short),len(panicSource))
 }
 // Independent exact source/physical definition join for each divisor.
 defs:=make(map[IRValueID]typedIRReadableExtraDefinition)
 duplicates:=make(map[IRValueID]bool)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   for _,id:=range op.Results{
    if _,found:=defs[id];found{duplicates[id]=true}
    defs[id]=typedIRReadableExtraDefinition{op,block.ID,index}
   }
  }
 }
 receipt:=&typedIRReadableExtraReceipt{program:p,function:fn,owner:owner,expressions:expressions}
 constants,dynamic:=make(map[token.Token]int),make(map[token.Token]int)
 type arithmeticSite struct{block IRBlockID;index int;operator token.Token;result IRValueID}
 arithmetic:=make(map[IRSpan]arithmeticSite)
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if !typedIRReadableConstantDivisorOperation(op){continue}
   e:=physicalSource[op.Span]
   if e==nil||e.Op!=op.Token||len(op.Inputs)!=2||len(op.Results)!=1||!typedIRReadableExactInteger(p,op.Type)||
    !types.Identical(pkg.Info.TypeOf(e),p.Types[op.Type].Go){t.Fatal("different actual binary IR source custody",op)}
   delete(physicalSource,op.Span)
   arithmetic[op.Span]=arithmeticSite{block.ID,index,op.Token,op.Results[0]}
   for j,operand:=range []ast.Expr{e.X,e.Y}{
    id:=op.Inputs[j]
    if id==0||int(id)>=len(fn.Values)||fn.Values[id].ID!=id||fn.Values[id].Span!=p.Span(fn.File,ast.Unparen(operand))||fn.Values[id].Type!=op.Type{
     t.Fatal("different actual physical binary operand",op,id)
    }
   }
   right:=ast.Unparen(e.Y)
   tv:=pkg.Info.Types[right]
   _,constantProof:=typedIRReadableRemainderReceipt(p,fn,pkg.Info,receipt,op,defs,duplicates)
   if tv.Value!=nil{
    if !constantProof||tv.Value.Kind()!=constant.Int||constant.Sign(tv.Value)==0{t.Fatal("different checked original nonzero constant divisor",op)}
    constants[op.Token]++;continue
   }
   id:=op.Inputs[1]
   ident,ok:=right.(*ast.Ident)
   if !ok||pkg.Info.Uses[ident]==nil||constantProof||duplicates[id]{t.Fatal("different actual dynamic divisor source",op)}
   producer,ok:=defs[id]
   if !ok||producer.instruction.Op!=IRLoad||len(producer.instruction.Places)!=1||producer.instruction.Span!=fn.Values[id].Span{t.Fatal("different actual local divisor load",op)}
   placeID:=producer.instruction.Places[0]
   if placeID==0||int(placeID)>=len(fn.Places){t.Fatal("missing actual divisor place")}
   place:=fn.Places[placeID]
   if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
    p.Symbols[place.Symbol].Object!=pkg.Info.Uses[ident]||p.Symbols[place.Symbol].Global||place.Span!=p.Span(fn.File,ident){
    t.Fatal("different exact checked local divisor place",place)
   }
   dynamic[op.Token]++
  }
 }
 if len(physicalSource)!=0||constants[token.QUO]!=10||constants[token.REM]!=10||dynamic[token.QUO]!=60||dynamic[token.REM]!=60{
  t.Fatal("different physical constant/dynamic division census",len(physicalSource),constants,dynamic)
 }
 // Record the checked source logical slot and both original branch
 // values separately from the earlier divisor receipt and edge census.
 logicalSlots:=make(map[IRSymbolID]IRTypeID)
 logicalBranchValues:=make(map[IRValueID]IRBlockID)
 // Actual logical OR controls: exact checked X comparison and its
 // quotient execute before the branch; true skips the complete RHS,
 // false owns the exact checked Y comparison and remainder before its
 // own store. Both write one temporary then the actual IfStmt uses
 // its joined load. No unrelated bool or hoisted RHS can satisfy this.
 for _,block:=range fn.Blocks[1:]{
  term:=block.Term
  logic:=short[term.Span]
  if term.Kind!=IRBranch||logic==nil{continue}
  if len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{t.Fatal("different actual OR control",term)}
  operand:=func(expr ast.Expr,id IRValueID,edge IRBlock,before int,want token.Token){
   cmp,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
   if !ok||cmp.Op!=token.NEQ||id==0||int(id)>=len(fn.Values)||duplicates[id]||
    fn.Values[id].ID!=id||fn.Values[id].Span!=p.Span(fn.File,cmp){t.Fatal("different actual checked OR comparison operand")}
   def,known:=defs[id]
   op:=def.instruction
   if !known||def.block!=edge.ID||def.index<0||def.index>=before||op.Op!=IRBinary||op.Token!=cmp.Op||
    len(op.Results)!=1||op.Results[0]!=id||op.Span!=fn.Values[id].Span||op.Type!=fn.Values[id].Type||
    len(op.Inputs)!=2{t.Fatal("different actual physical OR comparison")}
   for j,source:=range []ast.Expr{cmp.X,cmp.Y}{
    value:=op.Inputs[j]
    if value==0||int(value)>=len(fn.Values)||fn.Values[value].ID!=value||fn.Values[value].Span!=p.Span(fn.File,ast.Unparen(source)){
     t.Fatal("different actual checked comparison input")
    }
   }
   arith,ok:=ast.Unparen(cmp.X).(*ast.BinaryExpr)
   if !ok||arith.Op!=want{t.Fatal("different exact original OR arithmetic operand")}
   at,known:=arithmetic[p.Span(fn.File,arith)]
   if !known||at.operator!=want||at.block!=edge.ID||at.index>=def.index||at.result!=op.Inputs[0]{
    t.Fatal("OR arithmetic did not execute solely in its original edge before comparison",at)
   }
  }
  operand(logic.X,term.Inputs[0],block,len(block.Instrs),token.QUO)
  skip,rhs:=fn.Blocks[term.Targets[0]],fn.Blocks[term.Targets[1]]
  if skip.Term.Kind!=IRJump||rhs.Term.Kind!=IRJump||len(skip.Term.Targets)!=1||len(rhs.Term.Targets)!=1||
   skip.Term.Targets[0]!=rhs.Term.Targets[0]{t.Fatal("different actual OR join")}
  store:=func(b IRBlock)(IRInstr,int){
   found:=IRInstr{};position:=-1
   for index,i:=range b.Instrs{if i.Op==IRStore&&i.Span==term.Span{
    if found.Op!=IRInvalid{t.Fatal("multiple actual OR edge stores")};found,position=i,index
   }}
   if found.Op!=IRStore||len(found.Inputs)!=1||len(found.Places)!=1{t.Fatal("missing exact OR edge store")}
   return found,position
  }
  first,_:=store(skip);second,rightStore:=store(rhs)
  operand(logic.Y,second.Inputs[0],rhs,rightStore,token.REM)
  if first.Inputs[0]!=term.Inputs[0]||first.Places[0]!=second.Places[0]{t.Fatal("different actual OR sampled edge values")}
  placeID:=first.Places[0]
  if placeID==0||int(placeID)>=len(fn.Places){t.Fatal("missing OR physical temporary place")}
  place:=fn.Places[placeID]
  if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=nil{t.Fatal("different actual OR hidden temporary")}
  if logicalSlots[place.Symbol]!=0||!typedIRReadableUntypedBool(p,place.Type)||
   !typedIRReadableCallSameType(pkg.Info.TypeOf(logic),p.Types[place.Type].Go)||p.Symbols[place.Symbol].Type!=place.Type{
   t.Fatal("different actual checked logical temporary type",pkg.Info.TypeOf(logic),p.Types[place.Type].Go)
  }
  logicalSlots[place.Symbol]=place.Type
  for j,id:=range []IRValueID{term.Inputs[0],second.Inputs[0]}{
   expr:=logic.X;if j==1{expr=logic.Y}
   if id==0||int(id)>=len(fn.Values)||!typedIRReadableUntypedBool(p,fn.Values[id].Type)||
    !typedIRReadableCallSameType(pkg.Info.TypeOf(ast.Unparen(expr)),p.Types[fn.Values[id].Type].Go){
    t.Fatal("different actual checked OR side boolean type",j)
   }
  }
  if logicalBranchValues[term.Inputs[0]]!=0{t.Fatal("duplicate actual logical split condition")}
  logicalBranchValues[term.Inputs[0]]=block.ID
  // The lowerer also declares/zero-initializes this exact hidden local
  // before the real split; the two edge stores do not fabricate it.
  declared,initialized:=0,0
  for index,op:=range block.Instrs{
   if op.Op==IRDeclare&&op.Symbol==place.Symbol{
    if op.Span!=term.Span||op.Type!=place.Type{t.Fatal("different actual logical declare")};declared++
   }
   if op.Op!=IRStore||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(fn.Places)||fn.Places[op.Places[0]].Symbol!=place.Symbol{continue}
   if op.Span!=term.Span||len(op.Inputs)!=1||duplicates[op.Inputs[0]]{t.Fatal("different actual logical initializer store")}
   def,known:=defs[op.Inputs[0]]
   if !known||def.block!=block.ID||def.index>=index||def.instruction.Op!=IRZero||def.instruction.Type!=place.Type||def.instruction.Span!=term.Span{t.Fatal("different actual logical zero producer")}
   initialized++
  }
  if declared!=1||initialized!=1{t.Fatal("different actual logical initialization census",declared,initialized)}
  done:=fn.Blocks[skip.Term.Targets[0]]
  joined:=IRValueID(0)
  for _,i:=range done.Instrs{if i.Op==IRLoad&&i.Span==term.Span&&len(i.Places)==1&&i.Places[0]==placeID{
   if joined!=0||len(i.Results)!=1{t.Fatal("different actual OR joined load")};joined=i.Results[0]
  }}
  if joined==0||int(joined)>=len(fn.Values)||fn.Values[joined].Type!=place.Type||fn.Values[joined].Span!=term.Span||
   done.Term.Kind!=IRBranch||len(done.Term.Inputs)!=1||done.Term.Inputs[0]!=joined||
   done.Term.Span!=ifSites[term.Span]{t.Fatal("different actual IfStmt branch-use of joined OR value")}
  if logicalBranchValues[joined]!=0{t.Fatal("duplicate actual logical join condition")}
  logicalBranchValues[joined]=done.ID
  delete(short,term.Span);delete(ifSites,term.Span)
 }
 if len(short)!=0||len(ifSites)!=0||len(logicalSlots)!=35||len(logicalBranchValues)!=70{
  t.Fatal("missing actual OR source/physical/type control",len(short),len(ifSites),len(logicalSlots),len(logicalBranchValues))
 }
 // For every actual source IfStmt (including the four folded ideal
 // conditions), the true physical edge owns its exact source panic
 // call, and the false physical edge cannot own it.
 for _,block:=range fn.Blocks[1:]{
  term:=block.Term
  expected:=ifPanic[term.Span]
  if term.Kind!=IRBranch||expected.File==0{continue}
  if len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{t.Fatal("different actual source IfStmt edge targets")}
  count:=func(id IRBlockID)int{
   n:=0
   for _,op:=range fn.Blocks[id].Instrs{
    if op.Op==IRCall&&op.Span==expected&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&
     p.Symbols[op.Symbol].Object==types.Universe.Lookup("panic"){n++}
   }
   return n
  }
  if count(term.Targets[0])!=1||count(term.Targets[1])!=0{t.Fatal("different actual source IfStmt panic edge",term.Span)}
  delete(ifPanic,term.Span)
 }
 if len(ifPanic)!=0{t.Fatal("missing actual checked IfStmt panic edge census",len(ifPanic))}
 sites,ok:=typedIRReadableCallSites(p,fn,owner)
 if !ok{t.Fatal("missing actual checked call roster")}
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   sourceCall:=panicSource[op.Span]
   if op.Op!=IRCall||sourceCall==nil{continue}
   site:=sites[op.Span]
   if site.call!=sourceCall||!site.discarded||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||
    p.Symbols[op.Symbol].Object!=types.Universe.Lookup("panic")||len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("different actual checked panic receipt")}
   id:=op.Inputs[0]
   if id==0||int(id)>=len(fn.Values)||!typedIRReadableExactString(p,fn.Values[id].Type)||
    fn.Values[id].Span!=p.Span(fn.File,ast.Unparen(sourceCall.Args[0])){t.Fatal("different actual string panic operand")}
   producer:=defs[id].instruction
   if producer.Op!=IRConst||producer.Constant==nil||producer.Constant.Kind()!=constant.String||constant.StringVal(producer.Constant)!="fail"{t.Fatal("different actual panic constant producer")}
   delete(panicSource,op.Span)
  }
 }
 if len(panicSource)!=0{t.Fatal("missing actual official panic source sites",len(panicSource))}
 // The measured independent constant-only negative census above
 // remains exact. The new general local receipt joins the actual
 // nonzero initializers and each dominating checked local read.
 extra,allowed:=typedIRReadableExtras(p,fn,owner)
 if !allowed||extra==nil||extra.localDivisors==nil||len(extra.divisions)!=10||len(extra.remainders)!=10||
  len(extra.localDivisors.inits)!=15||len(extra.localDivisors.ops)!=120{
  t.Fatal("different actual nonzero-local official source admission")
 }
 graph:=typedIRReadablePhysicalGraph(p,fn)
 if graph==nil||!typedIRReadableTopological(graph,fn.Entry){t.Fatal("different actual acyclic official physical graph")}
 dom:=typedIRReadableAncestorTree(graph,false)
 if !extra.localDivisors.valid(p,fn,owner,dom){t.Fatal("actual checked local initializers do not dominate divisor reads")}
 // Independent actual checked type/branch gates, not a requested
 // feature grant. The old single-branch-only exception cannot own a
 // logical temporary used by both branches and physical stores.
 if len(graph.branchOnly)!=74{t.Fatal("different actual untyped boolean branch-only census",len(graph.branchOnly))}
 for id,block:=range logicalBranchValues{if graph.branchOnly[id]!=block{t.Fatal("different actual logical branch-only ownership",id)}}
 if typedIRReadableBranchSources(p,fn,graph.branchOnly){t.Fatal("unexpected existing source-only branch admission of logical joins")}
 globals,ok:=typedIRReadableGlobals(p,fn,owner)
 if !ok{t.Fatal("unexpected unrelated global boundary")}
 if slots,allowed:=typedIRReadablePresentationStorage(p,fn,extra,globals,nil);allowed||slots!=nil{
  t.Fatal("unexpected prior independent scalar storage admission of untyped logical temporaries")
 }
 if slots,allowed:=typedIRReadablePresentationBodyGlobals(p,fn,owner,graph.branchOnly,extra,globals);allowed||slots!=nil{
  t.Fatal("unexpected existing whole scalar body admission of untyped logical temporaries")
 }
 if extra.literalPanics==nil||len(extra.literalPanics.calls)!=39||!extra.literalPanics.valid(p,fn,owner){t.Fatal("different scoped actual literal panic receipt census")}
 panicAllowed,printAllowed:=0,0
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op!=IRCall{continue}
   site:=sites[op.Span]
   object:=typedIRReadableCallObject(pkg.Info,site.call.Fun)
   switch object{
   case types.Universe.Lookup("panic"):
    if !typedIRReadableCallInstructionReceipt(p,fn,owner,op,site,extra){t.Fatal("missing exact scoped literal string panic presentation receipt")};panicAllowed++
   case types.Universe.Lookup("println"):
    if !typedIRReadableCallInstructionReceipt(p,fn,owner,op,site,extra){t.Fatal("different adjacent existing typed println receipt")};printAllowed++
   default:t.Fatal("different actual official call roster",object)
   }
  }
 }
 if panicAllowed!=39||printAllowed!=39{t.Fatal("different actual isolated call-receipt census",panicAllowed,printAllowed)}
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if typedIRReadableConstantDivisorOperation(op)&&!extra.divisorAllowed(p,fn,op){t.Fatal("missing actual exact official divisor receipt")}
  }
 }
 // The prior scalar/branch-only gates remain conservative above.
 // Only the separately exact original logical condition receipt gains
 // the hidden slots, physical values and branch/store use authority.
 logical,ok:=typedIRReadableLogicalConditions(p,fn,owner,graph,extra)
 if !ok||logical==nil||!logical.valid(p,fn,owner,graph,extra)||len(logical.slots)!=35||
  len(logical.places)!=70||len(logical.values)!=140||len(logical.ops)!=280||len(logical.uses)!=175||len(logical.branches)!=70{
  t.Fatal("different exact original logical receipt census")
 }
 if !typedIRReadableBranchSourcesWithLogical(p,fn,graph.branchOnly,logical){
  t.Fatal("different actual independently authenticated logical branch source")
 }
 if admitted,allowed:=typedIRReadablePresentationStorage(p,fn,extra,globals,logical);!allowed||admitted==nil{
  t.Fatal("different actual exact logical storage receipt")
 }else{
  for id:=range logical.slots{if !admitted[id]{t.Fatal("missing actual logical hidden slot",id)}}
 }
 if slots,allowed:=typedIRReadablePresentationBodyLogical(p,fn,owner,graph.branchOnly,extra,globals,logical);!allowed||slots==nil{
  t.Fatal("different actual scoped logical storage presentation")
 }
 if typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("remaining whole readable region boundary")}
 for index,actual:=range programs{
  function:=readableStraightActualFunction(t,actual,"main")
  body:=readableStraightFunctionText(t,actual,function)
  if strings.Contains(body,"match pc {")!=(index!=3)||readableLocalRawControl(body){t.Fatal("different actual whole source layout",body)}
 }
}
