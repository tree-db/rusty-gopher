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
// checks the new generic presentation receipts against the same checked
// source and existing renderer. This is not an application runtime claim.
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
  if _,ok:=typedIRReadableScalarBody(p,fn,owners[3],q.branchOnly);ok{t.Fatal("strict scalar-only custody changed",name)}
  extra,ok:=typedIRReadableExtras(p,fn,owners[3])
  if !ok||extra==nil{t.Fatal("actual checked extra presentation receipt refused",name)}
  if _,ok:=typedIRReadablePresentationBody(p,fn,owners[3],q.branchOnly,extra);!ok{t.Fatal("actual checked string body refused",name)}
  if name=="main"{
   if len(extra.remainders)!=1||len(extra.stringParams)!=0{t.Fatal("different actual main receipt census")}
   for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
    if op.Op==IRCall&&!typedIRReadableCallInstructionReceipt(p,fn,owners[3],op,sites[op.Span],extra){t.Fatal("actual checked direct string call receipt refused",op)}
   }}
  }else if len(extra.remainders)!=0||len(extra.stringParams)!=1{t.Fatal("different actual helper receipt census")}
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatal("actual official structured region refused",name)}
  for _,profile:=range programs[:3]{
   body:=readableStraightFunctionText(t,profile,readableStraightActualFunction(t,profile,name))
   if !strings.Contains(body,"match pc {")||readableLocalRawControl(body){t.Fatal("different actual default/separate presentation",name,body)}
  }
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("actual official combined structure refused",name,combined)}
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],name))
  want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
  if name=="main"{
   legacyTarget:=readableStraightActualFunction(t,programs[1],"assertequal")
   legacyEmitter:=irRustEmitter{p:programs[1]}
   readableEmitter:=irRustEmitter{p:p}
   oldABI,newABI:=legacyEmitter.unqualified(legacyTarget.Symbol),readableEmitter.unqualified(helper.Symbol)
   alias:=owners[3].packages[helper.Package]
   if oldABI!=newABI||alias==""{t.Fatal("different actual checked target owner")}
   oldCall:="crate::"+legacyEmitter.packageName(legacyTarget.Package)+"::"+oldABI+"("
   newCall:="crate::"+alias+"::"+newABI+"("
   if oldCall==newCall||strings.Count(want,oldCall)!=5||strings.Count(want,newCall)!=0||
    strings.Count(combined,newCall)!=5||strings.Count(combined,oldCall)!=0{t.Fatal("different actual five direct target qualifiers")}
   want=strings.Replace(want,oldCall,newCall,5)
  }
  if combined!=want{t.Fatalf("actual official structured body differs beyond checked presentation: %s\nwant %s",combined,want)}
 }
}
