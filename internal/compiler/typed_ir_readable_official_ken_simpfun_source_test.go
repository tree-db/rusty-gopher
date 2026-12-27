package compiler

import (
 "bytes"
 "crypto/sha1"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// Independent source-only reuse of existing scalar direct-call and
// checked int panic presentation on an untouched official command.
func TestTypedIRUntouchedOfficialKenSimpfunReadableSource(t *testing.T){
 if runtime.Version()!="go1.26.3"{t.Skip("requires the pinned Go1.26.3 official test source")}
 source,err:=os.ReadFile(filepath.Join(runtime.GOROOT(),"test","ken","simpfun.go"))
 if os.IsNotExist(err){t.Skip("optional upstream official ken/simpfun.go fixture absent")}
 if err!=nil{t.Fatal("missing pinned official ken/simpfun.go",err)}
 hash:=sha1.New()
 fmt.Fprintf(hash,"blob %d",len(source))
 hash.Write([]byte{0})
 hash.Write(source)
 if got:=fmt.Sprintf("%x",hash.Sum(nil));got!="e5dc2b24955bfcc7a09163d383f183af1d6ba25a"{t.Fatal("different official source object",got)}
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
 target:=readableStraightActualFunction(t,p,"fun")
 for _,row:=range []struct{name string;direct int}{{"main",1},{"fun",0}}{
  fn:=readableStraightActualFunction(t,p,row.name)
  q:=typedIRReadableGraph(p,fn)
  if q==nil{t.Fatalf("official scalar function actual CFG refused: %s blocks=%+v",row.name,fn.Blocks)}
  slots,ok:=typedIRReadableScalarBody(p,fn,owners[3],q.branchOnly)
  if !ok||!typedIRReadableBranchSources(p,fn,q.branchOnly){t.Fatal("official scalar branch admission refused",row.name)}
  sites,ok:=typedIRReadableCallSites(p,fn,owners[3])
  if !ok||len(sites)!=row.direct+1{t.Fatal("different actual official call-site census",row.name,sites)}
  seen:=make(map[IRSpan]bool)
  direct,panics:=0,0
  pkg:=p.SourcePackage(fn.Package)
  if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked official package")}
  for _,block:=range fn.Blocks[1:]{
   for _,op:=range block.Instrs{
    if op.Op!=IRCall{continue}
    site,ok:=sites[op.Span]
    if !ok||seen[op.Span]||!typedIRReadableCallInstruction(p,fn,owners[3],op,site){t.Fatalf("actual official call receipt refused: %s %+v",row.name,op)}
    seen[op.Span]=true
    object:=typedIRReadableCallObject(pkg.Info,site.call.Fun)
    if object==types.Universe.Lookup("panic"){
     if len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("different actual checked panic receipt")}
     panics++
    }else{
     if op.Symbol!=target.Symbol||object!=p.Symbols[target.Symbol].Object||len(op.Inputs)!=3||len(op.Results)!=1{t.Fatal("different actual scalar direct function target")}
     direct++
    }
   }
  }
  if direct!=row.direct||panics!=1||len(seen)!=len(sites){t.Fatal("different actual complete source/physical call census",row.name)}
  dom:=typedIRReadableAncestorTree(q,false)
  if dom==nil||!typedIRReadableRegionValues(p,fn,q,dom,slots,owners[3]){t.Fatal("actual official value/call dominance proof refused",row.name)}
  plan:=typedIRReadableRegions(p,fn,owners[3])
  if plan==nil{t.Fatalf("actual official existing support did not structure %s: blocks=%+v",row.name,fn.Blocks)}
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("official existing structured body not emitted",row.name,combined)}
  for _,other:=range programs[:3]{
   raw:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,row.name))
   if !strings.Contains(raw,"match pc {")||readableLocalRawControl(raw){t.Fatal("official default/separate presentation changed",row.name)}
  }
  local:=readableStraightFunctionText(t,programs[1],readableStraightActualFunction(t,programs[1],row.name))
  want:=readableSSAExpected(t,p,fn,plan,readableRegionsExpected(t,local,fn,plan),combined)
  if row.direct==1{
   // Only the independently owned target module qualifier may differ
   // between the local-name baseline and combined layout. Keep the
   // exact checked unqualified function identity and all other bytes.
   legacyTarget:=readableStraightActualFunction(t,programs[1],"fun")
   legacyEmitter:=irRustEmitter{p:programs[1]}
   readableEmitter:=irRustEmitter{p:p}
   oldABI,newABI:=legacyEmitter.unqualified(legacyTarget.Symbol),readableEmitter.unqualified(target.Symbol)
   alias:=owners[3].packages[target.Package]
   if oldABI!=newABI||alias==""{t.Fatal("different actual checked direct target ABI/owner")}
   oldCall:="crate::"+legacyEmitter.packageName(legacyTarget.Package)+"::"+oldABI+"("
   newCall:="crate::"+alias+"::"+newABI+"("
   if oldCall==newCall||strings.Count(want,oldCall)!=1||strings.Count(want,newCall)!=0||
    strings.Count(combined,newCall)!=1||strings.Count(combined,oldCall)!=0{t.Fatal("different actual single checked direct target qualifier",oldCall,newCall)}
   want=strings.Replace(want,oldCall,newCall,1)
  }
  if combined!=want{t.Fatalf("official function body differs beyond checked presentation: %s\nwant %s",combined,want)}
 }
}
