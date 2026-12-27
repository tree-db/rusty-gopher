package compiler

import (
 "bytes"
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Untouched official loop forms and typed string call boundaries. This
// is a source/IR diagnosis, not proof that the listed boundaries are the
// only reason for refusing structured presentation, nor a runtime claim.
func TestTypedIRUntouchedOfficialKenRobforReadableBoundary(t *testing.T){
 source:=typedIRReadablePinnedOfficialSource(t,"ken/robfor.go","c6a420b39d7125b07c71dd9c8ab9255ef69059a7")
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual official manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("official source ownership changed by layout")}
 }
 mainFn:=readableStraightActualFunction(t,p,"main")
 helper:=readableStraightActualFunction(t,p,"assertequal")
 pkg:=p.SourcePackage(mainFn.Package)
 if pkg==nil||pkg.Info==nil||helper.Package!=mainFn.Package{t.Fatal("missing actual checked package")}
 helperObject,ok:=p.Symbols[helper.Symbol].Object.(*types.Func)
 if !ok||helperObject==nil||pkg.Info.Defs[helper.Decl.Name]!=helperObject{t.Fatal("missing actual checked helper object")}
 sig,ok:=helperObject.Type().(*types.Signature)
 if !ok||sig.Params().Len()!=3||sig.Results().Len()!=0||!types.Identical(sig.Params().At(2).Type(),types.Typ[types.String]){t.Fatal("different actual checked string parameter")}
 if len(helper.Params)!=3||!types.Identical(p.Types[p.Symbols[helper.Params[2]].Type].Go,types.Typ[types.String])||typedIRReadableScalarType(p,p.Symbols[helper.Params[2]].Type){t.Fatal("different actual typed string slot/admission")}
 loops,remainders:=0,0
 remSource:=make(map[IRSpan]bool)
 ast.Inspect(mainFn.Body,func(n ast.Node)bool{
  switch v:=n.(type){
  case *ast.FuncLit:return false
  case *ast.ForStmt:loops++
  case *ast.BinaryExpr:
   if v.Op==token.REM{remainders++;remSource[p.Span(mainFn.File,v)]=true}
  }
  return true
 })
 if loops!=5||remainders!=1{t.Fatal("different actual official loop/remainder source census",loops,remainders)}
 sites,ok:=typedIRReadableCallSites(p,mainFn,owners[3])
 if !ok||len(sites)!=5{t.Fatal("different actual official checked direct call roster",sites)}
 actualCalls,physicalRem:=0,0
 for _,block:=range mainFn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op==IRBinary&&op.Token==token.REM{
    if !remSource[op.Span]||len(op.Inputs)!=2||len(op.Results)!=1||!typedIRReadableScalarType(p,op.Type)||
     typedIRReadableScalarInstructionShape(p,mainFn,block.ID,op,nil,nil){t.Fatal("different actual physical remainder presentation boundary")}
    physicalRem++
   }
   if op.Op!=IRCall{continue}
   site,ok:=sites[op.Span]
   if !ok||site.call==nil||!site.discarded||op.Symbol!=helper.Symbol||op.Instance!=helper.Instance||
    typedIRReadableCallObject(pkg.Info,site.call.Fun)!=helperObject||len(op.Inputs)!=3||len(op.Results)!=0{t.Fatal("different actual direct helper call",op)}
   arg:=ast.Unparen(site.call.Args[2])
   val:=mainFn.Values[op.Inputs[2]]
   if val.ID!=op.Inputs[2]||val.Span!=p.Span(mainFn.File,arg)||!types.Identical(types.Default(pkg.Info.TypeOf(arg)),types.Typ[types.String])||
    !types.Identical(p.Types[val.Type].Go,types.Typ[types.String])||typedIRReadableScalarType(p,val.Type)||
    typedIRReadableCallInstruction(p,mainFn,owners[3],op,site){t.Fatal("different actual string-argument boundary",op,val)}
   actualCalls++
  }
 }
 if actualCalls!=5||physicalRem!=1{t.Fatal("different actual physical direct call/remainder census",actualCalls,physicalRem)}
 for _,name:=range []string{"main","assertequal"}{
  fn:=readableStraightActualFunction(t,p,name)
  q:=typedIRReadablePhysicalGraph(p,fn)
  if q==nil{t.Fatal("actual official physical CFG not admitted",name)}
  acyclic:=typedIRReadableTopological(q,fn.Entry)
  if acyclic!=(name=="assertequal"){t.Fatal("different actual official cyclic/acyclic CFG",name,acyclic)}
  if _,ok:=typedIRReadableScalarBody(p,fn,owners[3],q.branchOnly);ok{t.Fatal("actual unsupported string type unexpectedly admitted",name)}
  if typedIRReadableRegions(p,fn,owners[3])!=nil{t.Fatal("unexpected structured presentation despite observed boundaries",name)}
  for _,profile:=range programs{
   body:=readableStraightFunctionText(t,profile,readableStraightActualFunction(t,profile,name))
   if !strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("different actual fallback presentation",name,body)}
  }
 }
}
