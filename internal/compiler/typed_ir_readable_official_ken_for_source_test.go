package compiler

import (
 "bytes"
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// Source-only diagnosis of the next untouched official //run program.
// No native/Rust execution or alteration of the actual Go panic path.
func TestTypedIRUntouchedOfficialKenForReadableSource(t *testing.T){
 if runtime.Version()!="go1.26.3"{t.Skip("requires the pinned Go1.26.3 official test source")}
 source,err:=os.ReadFile(filepath.Join(runtime.GOROOT(),"test","ken","for.go"))
 if err!=nil{t.Fatal("missing pinned official ken/for.go",err)}
 hash:=sha1.New()
 fmt.Fprintf(hash,"blob %d",len(source))
 hash.Write([]byte{0})
 hash.Write(source)
 if got:=fmt.Sprintf("%x",hash.Sum(nil));got!="db35548db8511744778b368bd4a8d8a1702837f7"{t.Fatal("different official source object",got)}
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
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("official source ownership changed by layout")}
 }
 fn:=readableStraightActualFunction(t,p,"main")
 q:=typedIRReadablePhysicalGraph(p,fn)
 if q==nil{t.Fatalf("official counted-loop physical CFG refused before call proof: blocks=%+v",fn.Blocks)}
 slots,ok:=typedIRReadableScalarBody(p,fn,owners[3],q.branchOnly)
 if !ok||!typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatalf("official scalar/branch body refused before call proof: blocks=%+v values=%+v",fn.Blocks,fn.Values)}
 dom:=typedIRReadableCyclicDominators(q,typedIRReadableRPO(q,fn.Entry))
 if dom==nil{t.Fatal("missing actual official counted-loop dominance")}
 sites,ok:=typedIRReadableCallSites(p,fn,owners[3])
 if !ok||len(sites)!=1{t.Fatal("different actual official checked call-site census",sites)}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked official package")}
 var call *ast.CallExpr
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  expr,ok:=n.(*ast.CallExpr)
  if ok&&typedIRReadableCallObject(pkg.Info,expr.Fun)==types.Universe.Lookup("panic"){
   if call!=nil{t.Fatal("more than one actual official builtin panic")}
   call=expr
  }
  return true
 })
 if call==nil||len(call.Args)!=1||!types.Identical(pkg.Info.TypeOf(call.Args[0]),types.Typ[types.Int]){t.Fatal("different actual checked panic assertion")}
 span:=p.Span(fn.File,call)
 site,ok:=sites[span]
 if !ok||site.call!=call||!site.discarded{t.Fatal("actual official panic call source ownership differs")}
 found:=0
 for _,block:=range fn.Blocks[1:]{
  for _,op:=range block.Instrs{
   if op.Op!=IRCall||op.Span!=span{continue}
   found++
   if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Kind!=IRSymbolBuiltin||
    p.Symbols[op.Symbol].Object!=types.Universe.Lookup("panic")||len(op.Inputs)!=1||len(op.Results)!=0||
    !types.Identical(typedIRReadableCallValue(p,fn,op.Inputs[0],p.Span(fn.File,ast.Unparen(call.Args[0]))),types.Typ[types.Int]){
    t.Fatalf("different actual scalar builtin panic IR: %+v",op)
   }
   if !typedIRReadableCallInstruction(p,fn,owners[3],op,site){t.Fatal("official actual checked int panic still refused by readable-call receipt")}
  }
 }
 if found!=1{t.Fatal("different actual physical panic producer census",found)}
 if !typedIRReadableRegionValues(p,fn,q,dom,slots,owners[3]){t.Fatal("official actual region still refused after checked call receipt")}
 plan:=typedIRReadableRegions(p,fn,owners[3])
 if plan==nil{t.Fatalf("official source passed call receipt but has another structured CFG boundary: blocks=%+v",fn.Blocks)}
 combined:=readableStraightFunctionText(t,p,fn)
 if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("official actual counted loop/panic assertion did not structure",combined)}
 for _,other:=range programs[:3]{
  actual:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,"main"))
  if !strings.Contains(actual,"match pc {")||readableLocalRawControl(actual){t.Fatal("official default/separate dispatcher changed",actual)}
 }
 local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],"main"))
 want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
 if combined!=want{t.Fatalf("official panic assertion body changed beyond checked presentation: %s\nwant %s",combined,want)}
}
