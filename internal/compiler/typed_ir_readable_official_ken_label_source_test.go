package compiler

import (
 "bytes"
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// Read the untouched official //run source from the exact pinned Go
// distribution, not a transcription or modified synthetic fixture.
// This is source diagnosis only; no Go or Rust program execution.
func TestTypedIRUntouchedOfficialKenLabelReadableSource(t *testing.T){
 if runtime.Version()!="go1.26.3"{t.Skip("requires the pinned Go1.26.3 official test source")}
 source,err:=os.ReadFile(filepath.Join(runtime.GOROOT(),"test","ken","label.go"))
 if err!=nil{t.Fatal("missing pinned official ken/label.go",err)}
 hash:=sha1.New()
 // The Git object header includes an actual NUL separator.
 fmt.Fprintf(hash,"blob %d",len(source))
 hash.Write([]byte{0})
 hash.Write(source)
 if got:=fmt.Sprintf("%x",hash.Sum(nil));got!="fcb3e611d9d6a62ab3f9bb5fed3d7da035c4b3ca"{t.Fatal("different official source object",got)}
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatalf("missing actual official manifest locals=%t modules=%t",profile.locals,profile.modules)}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("official source manifest changed by layout")}
 }
 fn:=readableStraightActualFunction(t,p,"main")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{t.Fatalf("official physical CFG refused before readable branch proof: blocks=%+v",fn.Blocks)}
 if _,ok:=typedIRReadableScalarBody(p,fn,owners[3],q.branchOnly);!ok{t.Fatalf("official scalar body refused before readable branch proof: blocks=%+v values=%+v",fn.Blocks,fn.Values)}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing checked official source package")}
 conditions:=make(map[IRSpan]IRSpan)
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  stmt,ok:=n.(*ast.IfStmt)
  if !ok{return true}
  id,isIdent:=ast.Unparen(stmt.Cond).(*ast.Ident)
  if !isIdent||id.Name!="false"{return true}
  tv,ok:=pkg.Info.Types[id]
  if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Bool||constant.BoolVal(tv.Value)||
   !types.Identical(tv.Type,types.Typ[types.UntypedBool]){t.Fatal("different actual checked constant condition")}
  span:=p.Span(fn.File,id)
  if _,exists:=conditions[span];exists{t.Fatal("duplicate actual source condition span")}
  conditions[span]=p.Span(fn.File,stmt)
  return true
 })
 falseConsts:=0
 seen:=make(map[IRSpan]int)
 for id,block:=range q.branchOnly{
  value:=fn.Values[id]
  owner,ok:=conditions[value.Span]
  if !ok{continue}
  if fn.Blocks[block].Term.Span!=owner{t.Fatal("different physical owning if statement span",block,owner)}
  seen[value.Span]++
  if seen[value.Span]!=1{t.Fatal("duplicate actual physical producer for one source condition",value.Span)}
  matches:=0
  for _,instruction:=range fn.Blocks[block].Instrs{
   if instruction.Op==IRConst&&len(instruction.Results)==1&&instruction.Results[0]==id&&
    instruction.Span==value.Span&&instruction.Constant!=nil&&instruction.Constant.Kind()==constant.Bool&&!constant.BoolVal(instruction.Constant){matches++}
  }
  if matches!=1{t.Fatalf("different physical constant branch producer: value=%+v block=%+v",value,fn.Blocks[block])}
  falseConsts++
 }
 for span:=range conditions{if seen[span]!=1{t.Fatal("missing exact physical producer for source condition",span)}}
 if len(conditions)!=3||falseConsts!=3{t.Fatalf("official constant branch hypothesis differs: source=%d physical=%d branchOnly=%+v blocks=%+v",len(conditions),falseConsts,q.branchOnly,fn.Blocks)}
 if !typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatal("official actual checked constant branch still refused")}
 plan:=typedIRReadableRegions(p,fn,owners[3])
 if plan==nil{t.Fatalf("official source passed constant admission but has another structured CFG boundary: blocks=%+v",fn.Blocks)}
 combined:=readableStraightFunctionText(t,p,fn)
 if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("official checked reducible source did not structure",combined)}
 for _,other:=range programs[:3]{
  actual:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,"main"))
  if !strings.Contains(actual,"match pc {")||readableLocalRawControl(actual){t.Fatal("official default/separate dispatcher changed",actual)}
 }
 local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],"main"))
 want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
 if combined!=want{t.Fatalf("official body differs beyond checked region/declaration presentation: %s\nwant %s",combined,want)}
}
