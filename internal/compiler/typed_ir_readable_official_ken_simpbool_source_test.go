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

// Untouched official bool source census: distinguish ordinary typed
// boolean storage/negation/short-circuit producers from pointer-field
// storage. Do not claim any sole blocker or execute the application.
func TestTypedIRUntouchedOfficialKenSimpboolReadableBoundary(t *testing.T){
 source:=typedIRReadablePinnedOfficialSource(t,"ken/simpbool.go","ab2ecc21aad7603ebb3c9c3f85a34bc54a6ca993")
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual official manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different original source ownership")}
 }
 fn:=readableStraightActualFunction(t,p,"main")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked source")}
 boolean:=types.Typ[types.Bool]
 sourceLogical:=make(map[IRSpan]*ast.BinaryExpr)
 sourceUnary:=make(map[IRSpan]*ast.UnaryExpr)
 sourceField:=make(map[IRSpan]int)
 sourcePanic:=make(map[IRSpan]*ast.CallExpr)
 sourceIf:=make(map[IRSpan]*ast.IfStmt)
 counts:=make(map[token.Token]int)
 direct:=make(map[token.Token]int)
 negated:=0
 var pointer *types.Var
 var sourceNew *ast.CallExpr
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  switch e:=node.(type){
  case *ast.Ident:
   if e.Name=="x"{
    if object,ok:=pkg.Info.Defs[e].(*types.Var);ok{
     if pointer!=nil{t.Fatal("multiple actual source pointer declarations")}
     pointer=object
    }
   }
  case *ast.IfStmt:
   span:=p.Span(fn.File,e)
   if sourceIf[span]!=nil||e.Else!=nil||len(e.Body.List)!=1{t.Fatal("different actual original conditional source")}
   sourceIf[span]=e
   expr:=ast.Unparen(e.Cond)
   if b,ok:=expr.(*ast.BinaryExpr);ok&&(b.Op==token.LAND||b.Op==token.LOR){direct[b.Op]++}
   if u,ok:=expr.(*ast.UnaryExpr);ok&&u.Op==token.NOT{
    if b,ok:=ast.Unparen(u.X).(*ast.BinaryExpr);ok&&(b.Op==token.LAND||b.Op==token.LOR){negated++}
   }
  case *ast.BinaryExpr:
   if e.Op!=token.LAND&&e.Op!=token.LOR{t.Fatal("different original binary operator",e.Op)}
   tv:=pkg.Info.Types[e]
   if tv.Value!=nil||!types.Identical(tv.Type,boolean){t.Fatal("different actual typed boolean expression")}
   span:=p.Span(fn.File,e)
   if sourceLogical[span]!=nil{t.Fatal("duplicate source logical span")}
   sourceLogical[span]=e;counts[e.Op]++
  case *ast.UnaryExpr:
   tv:=pkg.Info.Types[e]
   if e.Op!=token.NOT||tv.Value!=nil||!types.Identical(tv.Type,boolean){t.Fatal("different actual typed boolean negation")}
   span:=p.Span(fn.File,e)
   if sourceUnary[span]!=nil{t.Fatal("duplicate actual source negation span")}
   sourceUnary[span]=e
  case *ast.SelectorExpr:
   selection:=pkg.Info.Selections[e]
   if selection==nil||selection.Kind()!=types.FieldVal||!types.Identical(selection.Type(),boolean)||len(selection.Index())!=1{
    t.Fatal("different actual checked bool field selection")
   }
   root,ok:=ast.Unparen(e.X).(*ast.Ident)
   if !ok||pointer==nil||pkg.Info.Uses[root]!=pointer{t.Fatal("different actual pointer field owner")}
   index:=selection.Index()[0]
   if index!=0&&index!=1{t.Fatal("different actual bool field ordinal")}
   span:=p.Span(fn.File,e)
   if _,exists:=sourceField[span];exists{t.Fatal("duplicate actual source field")}
   sourceField[span]=index
  case *ast.CallExpr:
   object:=typedIRReadableCallObject(pkg.Info,e.Fun)
   if object==types.Universe.Lookup("new"){
    if sourceNew!=nil||len(e.Args)!=1||!types.Identical(pkg.Info.Types[e].Type,pointer.Type()){
     t.Fatal("different actual checked pointer allocation source")
    }
    sourceNew=e
    break
   }
   if object!=types.Universe.Lookup("panic"){break}
   if len(e.Args)!=1{t.Fatal("different original panic arity")}
   tv:=pkg.Info.Types[ast.Unparen(e.Args[0])]
   if tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(tv.Type,types.Typ[types.Int]){t.Fatal("different actual panic integer operand")}
   span:=p.Span(fn.File,e)
   if sourcePanic[span]!=nil{t.Fatal("duplicate original panic occurrence")}
   sourcePanic[span]=e
  }
  return true
 })
 if pointer==nil||sourceNew==nil||len(sourceIf)!=44||len(sourcePanic)!=44||counts[token.LAND]!=16||counts[token.LOR]!=16||
  direct[token.LAND]!=12||direct[token.LOR]!=4||negated!=16||len(sourceUnary)!=70||len(sourceField)!=10{
  t.Fatal("different actual official typed bool census",counts,direct,negated,len(sourceUnary),len(sourceField),len(sourcePanic))
 }
 graph:=typedIRReadablePhysicalGraph(p,fn)
 if graph==nil||!typedIRReadableTopological(graph,fn.Entry){t.Fatal("different actual official acyclic graph")}
 slots:=make(map[IRSymbolID]bool)
 pointerSlots:=0
 for _,id:=range fn.Locals{
  if id==0||int(id)>=len(p.Symbols){t.Fatal("missing actual local symbol")}
  symbol:=p.Symbols[id]
  if symbol.Object==pointer{
   if typedIRReadableScalarType(p,symbol.Type){t.Fatal("unexpected scalar pointer authority")};pointerSlots++
  }
  if symbol.Object==nil&&typedIRReadableScalarType(p,symbol.Type){slots[id]=true}
 }
 // Physical typed logical temporaries already have ordinary scalar
 // storage authority. The pointer-field storage is separately refused.
 logicalSlots:=make(map[IRSymbolID]bool)
 physicalLogical:=make(map[IRSpan]bool)
 physicalUnary:=make(map[IRSpan]bool)
 fieldPlaces:=make(map[IRSpan]bool)
 physicalIf:=make(map[IRSpan]bool)
 physicalPanic:=make(map[IRSpan]bool)
 physicalNew:=0
 sites,ok:=typedIRReadableCallSites(p,fn,owner)
 if !ok{t.Fatal("missing actual checked source call receipts")}
 for _,place:=range fn.Places[1:]{
  index,known:=sourceField[place.Span]
  if place.Kind!=IRPlaceField||!known{continue}
  if fieldPlaces[place.Span]||len(place.Field)!=1||place.Field[0]!=index||!typedIRReadableScalarType(p,place.Type)||
   place.Parent==0||int(place.Parent)>=len(fn.Places)||fn.Places[place.Parent].Kind!=IRPlaceDeref{
   t.Fatal("different actual checked pointer field place")
  }
  fieldPlaces[place.Span]=true
 }
 for _,block:=range fn.Blocks[1:]{
  if block.Term.Kind==IRBranch{
   if expr:=sourceLogical[block.Term.Span];expr!=nil{
    if physicalLogical[block.Term.Span]||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2||
     !typedIRReadableScalarType(p,fn.Values[block.Term.Inputs[0]].Type){t.Fatal("different actual typed logical split")}
    physicalLogical[block.Term.Span]=true
   }
   if sourceIf[block.Term.Span]!=nil{
    if physicalIf[block.Term.Span]||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2{
     t.Fatal("different actual original condition branch")
    }
    physicalIf[block.Term.Span]=true
   }
  }
  for _,op:=range block.Instrs{
   if op.Op==IRNew{
    if op.Span!=p.Span(fn.File,sourceNew)||len(op.Results)!=1||len(op.Inputs)!=0||
     !types.Identical(typedIRReadableCallType(p,fn.Values[op.Results[0]].Type),pointer.Type()){
     t.Fatal("different actual checked pointer allocation")
    }
    physicalNew++
   }
   if op.Op==IRDeclare&&sourceLogical[op.Span]!=nil{
    if !slots[op.Symbol]||logicalSlots[op.Symbol]{t.Fatal("different actual typed logical temporary")}
    logicalSlots[op.Symbol]=true
   }
   if op.Op==IRUnary&&sourceUnary[op.Span]!=nil{
    if physicalUnary[op.Span]||op.Token!=token.NOT||len(op.Inputs)!=1||len(op.Results)!=1||!typedIRReadableScalarType(p,op.Type){
     t.Fatal("different actual checked bool negation producer")
    }
    physicalUnary[op.Span]=true
   }
   if op.Op==IRCall&&sourcePanic[op.Span]!=nil{
    if physicalPanic[op.Span]||sites[op.Span].call!=sourcePanic[op.Span]||!sites[op.Span].discarded||
     !typedIRReadableCallInstructionReceipt(p,fn,owner,op,sites[op.Span],nil){
     t.Fatal("different existing checked integer panic presentation receipt")
    }
    physicalPanic[op.Span]=true
   }
  }
 }
 if pointerSlots!=1||physicalNew!=1||len(logicalSlots)!=32||len(physicalLogical)!=32||len(physicalUnary)!=70||
  len(fieldPlaces)!=10||len(physicalIf)!=44||len(physicalPanic)!=44{
  t.Fatal("different actual physical bool/pointer census",pointerSlots,len(logicalSlots),len(physicalLogical),len(physicalUnary),len(fieldPlaces),len(physicalIf),len(physicalPanic))
 }
 if receipt,allowed:=typedIRReadableLogicalConditions(p,fn,owner,graph,nil);!allowed||receipt!=nil{
  t.Fatal("unexpected new untyped logical authority for actual typed bool")
 }
 if typedIRReadableRegions(p,fn,owner)!=nil{t.Fatal("unexpected whole readable pointer-field admission")}
 for _,actual:=range programs{
  body:=readableStraightFunctionText(t,actual,readableStraightActualFunction(t,actual,"main"))
  if !strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("different actual whole source fallback",body)}
 }
}
