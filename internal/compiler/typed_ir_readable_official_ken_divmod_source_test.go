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
 expressions:=make(map[IRSpan]ast.Expr)
 panicSource:=make(map[IRSpan]*ast.CallExpr)
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if _,literal:=node.(*ast.FuncLit);literal{return false}
  switch e:=node.(type){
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
  folded[token.QUO]!=8||folded[token.REM]!=8||folded[token.LOR]!=4||len(short)!=35||len(panicSource)!=39{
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
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if !typedIRReadableConstantDivisorOperation(op){continue}
   e:=physicalSource[op.Span]
   if e==nil||e.Op!=op.Token||len(op.Inputs)!=2||len(op.Results)!=1||!typedIRReadableExactInteger(p,op.Type)||
    !types.Identical(pkg.Info.TypeOf(e),p.Types[op.Type].Go){t.Fatal("different actual binary IR source custody",op)}
   delete(physicalSource,op.Span)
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
 // Actual logical OR controls: branch true skips RHS, both true skip
 // and false RHS write the same temporary, and converge at a load.
 for _,block:=range fn.Blocks[1:]{
  term:=block.Term
  if term.Kind!=IRBranch||short[term.Span]==nil{continue}
  if len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{t.Fatal("different actual OR control",term)}
  skip,rhs:=fn.Blocks[term.Targets[0]],fn.Blocks[term.Targets[1]]
  if skip.Term.Kind!=IRJump||rhs.Term.Kind!=IRJump||len(skip.Term.Targets)!=1||len(rhs.Term.Targets)!=1||
   skip.Term.Targets[0]!=rhs.Term.Targets[0]{t.Fatal("different actual OR join")}
  store:=func(b IRBlock)IRInstr{
   found:=IRInstr{}
   for _,i:=range b.Instrs{if i.Op==IRStore&&i.Span==term.Span{
    if found.Op!=IRInvalid{t.Fatal("multiple actual OR edge stores")};found=i
   }}
   if found.Op!=IRStore||len(found.Inputs)!=1||len(found.Places)!=1{t.Fatal("missing exact OR edge store")}
   return found
  }
  first,second:=store(skip),store(rhs)
  if first.Inputs[0]!=term.Inputs[0]||first.Places[0]!=second.Places[0]{t.Fatal("different actual OR sampled edge values")}
  placeID:=first.Places[0]
  if placeID==0||int(placeID)>=len(fn.Places){t.Fatal("missing OR physical temporary place")}
  place:=fn.Places[placeID]
  if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=nil{t.Fatal("different actual OR hidden temporary")}
  done:=fn.Blocks[skip.Term.Targets[0]]
  loads:=0
  for _,i:=range done.Instrs{if i.Op==IRLoad&&i.Span==term.Span&&len(i.Places)==1&&i.Places[0]==placeID{loads++}}
  if loads!=1{t.Fatal("different actual OR joined load",loads)}
  delete(short,term.Span)
 }
 if len(short)!=0{t.Fatal("missing actual OR source/physical control",len(short))}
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
 if extra,allowed:=typedIRReadableExtras(p,fn,owner);allowed||extra!=nil{t.Fatal("unexpected whole-body constant divisor admission")}
 graph:=typedIRReadablePhysicalGraph(p,fn)
 if graph==nil||!typedIRReadableTopological(graph,fn.Entry){t.Fatal("different actual acyclic official physical graph")}
 if typedIRReadableRegions(p,fn,owner)!=nil{t.Fatal("unexpected readable region before measured receipt support")}
 for _,actual:=range programs{
  function:=readableStraightActualFunction(t,actual,"main")
  body:=readableStraightFunctionText(t,actual,function)
  if !strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("different retained physical layout",body)}
 }
}
