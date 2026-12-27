package compiler

import (
 "bytes"
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Untouched official package-global and lexical-shadow source diagnosis.
// Keep the earlier exact checked object/physical access diagnostics and
// prove the new generic presentation against the same original source.
// No application runtime or exceptional behavior claim.
func TestTypedIRUntouchedOfficialKenSimpvarReadableBoundary(t *testing.T){
 source:=typedIRReadablePinnedOfficialSource(t,"ken/simpvar.go","c6eefbb5addb431c485492917509c3569076ac90")
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual official manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3];owner:=owners[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("official source ownership changed by layout")}
 }
 fn:=readableStraightActualFunction(t,p,"main")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("missing actual checked source package")}
 globalX,ok:=pkg.Type.Scope().Lookup("x").(*types.Var)
 if !ok||globalX==nil{t.Fatal("missing actual checked global x")}
 globalY,ok:=pkg.Type.Scope().Lookup("y").(*types.Var)
 if !ok||globalY==nil||globalY==globalX{t.Fatal("missing distinct actual checked global y")}
 var localX,localDeclObject *types.Var
 var localDeclSpan IRSpan
 sourceObjects:=make(map[IRSpan]types.Object)
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if _,lit:=n.(*ast.FuncLit);lit{return false}
  if decl,ok:=n.(*ast.ValueSpec);ok&&len(decl.Names)==1&&decl.Names[0].Name=="x"{
   object,ok:=pkg.Info.Defs[decl.Names[0]].(*types.Var)
   if !ok||object==nil||object==globalX||object==globalY||localDeclObject!=nil{t.Fatal("different actual checked local ValueSpec")}
   localDeclObject=object
   localDeclSpan=p.Span(fn.File,decl)
   sourceObjects[localDeclSpan]=object
  }
  id,ok:=n.(*ast.Ident)
  if !ok||id.Name!="x"&&id.Name!="y"{return true}
  if def,ok:=pkg.Info.Defs[id].(*types.Var);ok{
   if id.Name!="x"||def==globalX||def==globalY||localX!=nil{t.Fatal("different actual checked shadow declaration")}
   localX=def
  }
  if obj:=pkg.Info.ObjectOf(id);obj!=nil{sourceObjects[p.Span(fn.File,id)]=obj}
  return true
 })
 if localX==nil||localDeclObject!=localX||localDeclSpan.File!=fn.File||localDeclSpan.Start>=localDeclSpan.End{t.Fatal("missing actual checked local shadow declaration")}
 ids:=make(map[types.Object]IRSymbolID)
 for _,id:=range p.Packages[fn.Package].Globals{
  if id==0||int(id)>=len(p.Symbols){t.Fatal("invalid actual package global roster")}
  sym:=p.Symbols[id]
  if sym.Object!=globalX&&sym.Object!=globalY{continue}
  if sym.ID!=id||!sym.Global||sym.External||sym.Package!=fn.Package||!typedIRReadableScalarType(p,sym.Type)||
   !types.Identical(p.Types[sym.Type].Go,types.Typ[types.Int])||ids[sym.Object]!=0{t.Fatal("different actual global symbol custody",sym)}
  ids[sym.Object]=id
 }
 for _,id:=range fn.Locals{
  if id==0||int(id)>=len(p.Symbols){t.Fatal("invalid actual local roster")}
  sym:=p.Symbols[id]
  if sym.Object!=localX{continue}
  if sym.ID!=id||sym.Global||sym.External||sym.Package!=fn.Package||!typedIRReadableScalarType(p,sym.Type)||
   !types.Identical(p.Types[sym.Type].Go,types.Typ[types.Int])||ids[localX]!=0{t.Fatal("different actual local shadow symbol custody",sym)}
  ids[localX]=id
 }
 if len(ids)!=3||ids[globalX]==0||ids[globalY]==0||ids[localX]==0||ids[globalX]==ids[localX]{t.Fatal("different checked global/local object roster",ids)}
 // Join every explicit source access to its own physical operation.
 // A per-symbol aggregate count would not catch two exchanged places.
 type operand struct{span IRSpan;object types.Object}
 expectedReads:=make(map[IRSpan]types.Object)
 expectedStores:=make(map[IRSpan][]operand)
 writesOnly:=make(map[IRSpan]bool)
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if _,lit:=n.(*ast.FuncLit);lit{return false}
  if stmt,ok:=n.(*ast.AssignStmt);ok{
   for _,lhs:=range stmt.Lhs{
    ident,ok:=ast.Unparen(lhs).(*ast.Ident)
    if !ok{continue}
    object:=pkg.Info.Uses[ident]
    if ids[object]==0{continue}
    if stmt.Tok!=token.ASSIGN{t.Fatal("different actual checked simple assignment",stmt.Tok)}
    span:=p.Span(fn.File,ident)
    if object!=sourceObjects[span]||writesOnly[span]{t.Fatal("different actual checked assignment operand")}
    writesOnly[span]=true
    statement:=p.Span(fn.File,stmt)
    expectedStores[statement]=append(expectedStores[statement],operand{span,object})
   }
  }
  if ident,ok:=n.(*ast.Ident);ok{
   object:=pkg.Info.Uses[ident]
   if ids[object]!=0{
    span:=p.Span(fn.File,ident)
    if object!=sourceObjects[span]||expectedReads[span]!=nil{t.Fatal("different actual checked use operand")}
    expectedReads[span]=object
   }
  }
  return true
 })
 for span:=range writesOnly{
  if expectedReads[span]==nil{t.Fatal("missing actual assignment source use")}
  delete(expectedReads,span)
 }
 places:=make(map[IRPlaceID]IRSymbolID)
 for j:=1;j<len(fn.Places);j++{
  place:=fn.Places[j]
  if place.Symbol!=ids[globalX]&&place.Symbol!=ids[globalY]&&place.Symbol!=ids[localX]{continue}
  if place.ID!=IRPlaceID(j)||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
   place.Type!=p.Symbols[place.Symbol].Type||sourceObjects[place.Span]!=p.Symbols[place.Symbol].Object{t.Fatal("different actual source/physical global or shadow place",place)}
  places[place.ID]=place.Symbol
 }
 reads,writes:=make(map[IRSymbolID]int),make(map[IRSymbolID]int)
 zeroDefs:=make(map[IRValueID][]IRInstr)
 for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRZero&&len(op.Results)==1{zeroDefs[op.Results[0]]=append(zeroDefs[op.Results[0]],op)}
 }}
 localInitWrites:=0
 sites,ok:=typedIRReadableCallSites(p,fn,owner)
 if !ok||len(sites)!=1{t.Fatal("different actual official call-site census")}
 panics:=0
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   for _,place:=range op.Places{
    id:=places[place]
    if id==0{continue}
    switch op.Op{
    case IRLoad:
     if len(op.Places)!=1||op.Span!=fn.Places[place].Span||expectedReads[op.Span]!=p.Symbols[id].Object{t.Fatal("actual load differs from checked source read operand",op)}
     delete(expectedReads,op.Span)
     reads[id]++
    case IRStore:
     writes[id]++
     if fn.Places[place].Span==localDeclSpan{
      if id!=ids[localX]||op.Span!=localDeclSpan||len(op.Inputs)!=1||len(op.Places)!=1||len(op.Results)!=0||
       len(zeroDefs[op.Inputs[0]])!=1||zeroDefs[op.Inputs[0]][0].Span!=localDeclSpan||
       zeroDefs[op.Inputs[0]][0].Type!=fn.Places[place].Type{t.Fatal("different actual checked declaration zero-init store",op)}
      localInitWrites++
     }else{
      operands:=expectedStores[op.Span]
      if len(operands)==0||operands[0].span!=fn.Places[place].Span||operands[0].object!=p.Symbols[id].Object{t.Fatal("actual store differs from checked ordered source assignment operand",op)}
      if len(operands)==1{delete(expectedStores,op.Span)}else{expectedStores[op.Span]=operands[1:]}
     }
    case IRDeclare,IRZero:if id!=ids[localX]{t.Fatal("unexpected function-owned global initialization")}
    default:t.Fatal("unexpected actual global/shadow storage operation",op)
    }
   }
   if op.Op==IRCall{
    site,ok:=sites[op.Span]
    if !ok||typedIRReadableCallObject(pkg.Info,site.call.Fun)!=types.Universe.Lookup("panic")||
     !typedIRReadableCallInstruction(p,fn,owner,op,site){t.Fatal("different actual existing checked scalar panic receipt")}
    panics++
   }
  }
 }
 if len(expectedReads)!=0||len(expectedStores)!=0{t.Fatal("unconsumed actual checked source read/store operands",expectedReads,expectedStores)}
 if panics!=1||reads[ids[globalX]]!=3||reads[ids[globalY]]!=1||reads[ids[localX]]!=1||
  writes[ids[globalX]]!=2||writes[ids[globalY]]!=2||writes[ids[localX]]!=2||localInitWrites!=1{t.Fatal("different actual physical read/store census",reads,writes,localInitWrites)}
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil||!typedIRReadableTopological(q,fn.Entry){t.Fatal("different actual official acyclic physical graph")}
 if _,ok:=typedIRReadableScalarBody(p,fn,owner,q.branchOnly);ok{t.Fatal("strict scalar-local body unexpectedly admitted actual global places")}
 global,ok:=typedIRReadableGlobals(p,fn,owner)
 if !ok||global==nil||len(global.operations)!=8{t.Fatal("actual exact global read/store presentation receipt refused",global)}
 for id,proof:=range global.places{
  if proof.symbol!=ids[globalX]&&proof.symbol!=ids[globalY]||!global.place(p,fn,id){t.Fatal("unexpected local/global place receipt",proof)}
 }
 if _,ok:=typedIRReadablePresentationBodyGlobals(p,fn,owner,q.branchOnly,nil,global);!ok{t.Fatal("actual checked global body refused")}
 plan:=typedIRReadableRegions(p,fn,owner)
 if plan==nil{t.Fatal("actual official structured global region refused")}
 for _,other:=range programs[:3]{
  body:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,"main"))
  if !strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("different actual default/separate dispatcher",body)}
 }
 combined:=readableStraightFunctionText(t,p,fn)
 if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("actual official combined global structure refused",combined)}
 oldFn:=readableStraightActualFunction(t,programs[1],"main")
 local:=readableStraightFunctionText(t,programs[1],oldFn)
 want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
 oldPkg:=programs[1].SourcePackage(oldFn.Package)
 if oldPkg==nil||oldPkg.Type==nil{t.Fatal("missing actual local-only package owner")}
 oldEmitter,newEmitter:=irRustEmitter{p:programs[1]},irRustEmitter{p:p}
 for _,row:=range []struct{object *types.Var;uses int}{{globalX,5},{globalY,3}}{
  oldObject,ok:=oldPkg.Type.Scope().Lookup(row.object.Name()).(*types.Var)
  if !ok||oldObject==nil{t.Fatal("missing actual local-only checked global")}
  oldID,newID:=programs[1].symbolIDs[oldObject],ids[row.object]
  if oldID==0||newID==0||oldEmitter.unqualified(oldID)!=newEmitter.unqualified(newID){t.Fatal("different actual global unqualified ABI")}
  alias:=owner.packages[fn.Package]
  oldPath:=oldEmitter.symbol(oldID)
  newPath:="crate::"+alias+"::"+newEmitter.unqualified(newID)
  if alias==""||oldPath==newPath||strings.Count(want,oldPath)!=row.uses||strings.Count(want,newPath)!=0||
   strings.Count(combined,newPath)!=row.uses||strings.Count(combined,oldPath)!=0{t.Fatal("different exact global module qualification",oldPath,newPath)}
  want=strings.Replace(want,oldPath,newPath,row.uses)
 }
 if combined!=want{t.Fatalf("actual official global body differs beyond checked presentation: %s\nwant %s",combined,want)}
}
