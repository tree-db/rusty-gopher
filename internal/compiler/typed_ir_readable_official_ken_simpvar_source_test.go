package compiler

import (
 "bytes"
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// Untouched official package-global and lexical-shadow source diagnosis.
// Measure actual checked object/physical place identity and existing
// presentation fallback; no mutation, runtime or sole-blocker claim.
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
    case IRLoad:reads[id]++
    case IRStore:
     writes[id]++
     if fn.Places[place].Span==localDeclSpan{
      if id!=ids[localX]||op.Span!=localDeclSpan||len(op.Inputs)!=1||len(op.Places)!=1||len(op.Results)!=0||
       len(zeroDefs[op.Inputs[0]])!=1||zeroDefs[op.Inputs[0]][0].Span!=localDeclSpan||
       zeroDefs[op.Inputs[0]][0].Type!=fn.Places[place].Type{t.Fatal("different actual checked declaration zero-init store",op)}
      localInitWrites++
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
 if panics!=1||reads[ids[globalX]]!=3||reads[ids[globalY]]!=1||reads[ids[localX]]!=1||
  writes[ids[globalX]]!=2||writes[ids[globalY]]!=2||writes[ids[localX]]!=2||localInitWrites!=1{t.Fatal("different actual physical read/store census",reads,writes,localInitWrites)}
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil||!typedIRReadableTopological(q,fn.Entry){t.Fatal("different actual official acyclic physical graph")}
 if _,ok:=typedIRReadableScalarBody(p,fn,owner,q.branchOnly);ok{t.Fatal("strict scalar-local body unexpectedly admitted actual global places")}
 if typedIRReadableRegions(p,fn,owner)!=nil{t.Fatal("actual source global place presentation unexpectedly admitted")}
 for _,other:=range programs{
  body:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,"main"))
  if !strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("different actual dispatcher fallback",body)}
 }
}
