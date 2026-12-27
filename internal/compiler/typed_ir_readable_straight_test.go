package compiler

import(
 "bytes"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const readableStraightSource=`package main
var global int64
func affine(left,right int64)int64{
 total:=left+right
 adjusted:=total*left
 return adjusted-right
}
func less(a,b uint64)bool{return a<b}
func invert(a int64)int64{return ^a}
func choose(n int64)int64{if n>0{return n};return -n}
func quotient(a,b int64)int64{return a/b}
func callOther(a,b int64)int64{return affine(a,b)}
func named(a int64)(result int64){result=a;return}
func fromGlobal(n int64)int64{return n+global}
func dereference(p *int64)int64{return *p}
func main(){
 value:=int64(4)
 println(affine(3,4),less(1,2),invert(8),choose(-2),quotient(8,2),callOther(1,2),named(5),fromGlobal(3),dereference(&value))
}
`

func readableStraightActualSource(t *testing.T,source string)*IRProgram{
 t.Helper()
 dir:=t.TempDir()
 for name,raw:=range map[string]string{"go.mod":"module example.test/readable_straight\n\ngo 1.26.0\n","main.go":source}{
  if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil||p.Compiler==nil||p.archiveSource!=nil||p.Entry==0{t.Fatal("actual ordinary straight source",err)}
 return p
}

func readableStraightActualOutput(t *testing.T,source string,locals,modules bool)(*IRProgram,*typedIRReadableModulePlan){
 t.Helper()
 p:=readableStraightActualSource(t,source)
 bindings,planner:=typedIRLocalReusablePrepare(t,p)
 plan,err:=planTypedIRReadableModules(p,bindings,nil,nil)
 if err!=nil||plan==nil{t.Fatal("actual checked declaration ownership plan",err)}
 p.Compiler.typedIRReadableLocals=locals
 p.Compiler.typedIRReadableModules=modules
 if err:=emitTypedIR(p,planner);err!=nil{t.Fatal("actual ordinary source emission",err)}
 if p.readableModulePlan!=nil{t.Fatal("temporary readable module plan leaked")}
 return p,plan
}

func readableStraightActualFunction(t *testing.T,p *IRProgram,name string)*IRFunction{
 t.Helper()
 for _,fn:=range p.Functions{
  if fn!=nil&&fn.Decl!=nil&&fn.Decl.Name!=nil&&fn.Decl.Name.Name==name&&fn.Closure==0&&!fn.InitOwner{return fn}
 }
 t.Fatalf("missing actual checked ordinary function %s",name)
 return nil
}

func readableStraightFunctionText(t *testing.T,p *IRProgram,fn *IRFunction)string{
 t.Helper()
 if fn==nil||fn.File==0||int(fn.File)>=len(p.Files){t.Fatal("missing actual function source file")}
 file:=p.Files[fn.File]
 path:="src/go/"+strings.TrimSuffix(file.Path,".go")+".rs"
 raw:=string(p.Compiler.files[path])
 emitter:=irRustEmitter{p:p}
 marker:="pub fn "+emitter.unqualified(fn.Symbol)+"("
 if strings.Count(raw,marker)!=1{t.Fatalf("different actual emitted function marker %s in %s",marker,path)}
 start:=strings.Index(raw,marker)
 body:=raw[start:]
 // Each ordinary counterpart emits its public function declarations
 // consecutively. These scalar fixtures contain no nested pub fn item.
 if next:=strings.Index(body[len(marker):],"\npub fn ");next>=0{body=body[:len(marker)+next]}
 return body
}

// Compatibility view for the original single-block source regression.
// The production emitter uses only the general region proof.
func typedIRReadableStraightBlock(p *IRProgram,fn *IRFunction,plan *typedIRReadableModulePlan)bool{
 return fn!=nil&&len(fn.Blocks)==2&&typedIRReadableRegions(p,fn,plan)!=nil
}

func TestTypedIRReadableStraightSingleBlockActualSource(t *testing.T){
 profiles:=[]struct{locals,modules bool}{
  {false,false},{true,false},{false,true},{true,true},
 }
 var emitted []*IRProgram
 var ownership []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,plan:=readableStraightActualOutput(t,readableStraightSource,profile.locals,profile.modules)
  emitted=append(emitted,p);ownership=append(ownership,plan)
 }
 defaultManifest:=emitted[0].Compiler.files["go2rust-manifest.json"]
 for _,p:=range emitted[1:]{if !bytes.Equal(defaultManifest,p.Compiler.files["go2rust-manifest.json"]){t.Fatal("straight presentation changed checked source manifest")}}
 const header="let mut pc: u32 = 1;\nloop {\nmatch pc {\n1 => {\n"
 const footer="}\n_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n"
 for _,name:=range []string{"affine","less","invert"}{
  fn:=readableStraightActualFunction(t,emitted[3],name)
  if !typedIRReadableStraightBlock(emitted[3],fn,ownership[3]){t.Fatalf("actual straight primitive source not admitted: %s blocks=%+v",name,fn.Blocks)}
  combined:=readableStraightFunctionText(t,emitted[3],fn)
  if strings.Contains(combined,"match pc {")||strings.Contains(combined,"invalid Go IR program counter")||readableLocalRawControl(combined){
   t.Fatalf("eligible combined source retained dispatch: %s",combined)
  }
  for _,p:=range emitted[:3]{
   ordinary:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,name))
   if !strings.Contains(ordinary,header)||!strings.Contains(ordinary,footer){
    t.Fatalf("separate/default layout unexpectedly changed dispatch: %s",ordinary)
   }
  }
  // For these scalar operations the module qualified names are not used
  // inside the body. The two actual local-readable emissions must be
  // byte-identical except the single dispatch shell and invalid arm.
  local:=readableStraightFunctionText(t,emitted[1],readableStraightActualFunction(t,emitted[1],name))
  if strings.Count(local,header)!=1||strings.Count(local,footer)!=1{t.Fatal("different actual baseline dispatch shell")}
  want:=strings.Replace(strings.Replace(local,header,"",1),footer,"",1)
  want=readableSSAExpected(t,emitted[3],fn,typedIRReadableRegions(emitted[3],fn,ownership[3]),want,combined)
  if combined!=want{t.Fatalf("actual straight body/return differs beyond dispatch shell: %s\nwant: %s",combined,want)}
 }
 choose:=readableStraightActualFunction(t,emitted[3],"choose")
 if typedIRReadableStraightBlock(emitted[3],choose,ownership[3])||typedIRReadableTerminalIf(emitted[3],choose,ownership[3])==nil{
  t.Fatal("actual early return should use the distinct terminal conditional proof")
 }
 assertReadableDirectStructured(t,emitted[3],ownership[3],"callOther")
 // The original fromGlobal witness now has the separate exact
 // checked scalar-global receipt. Keep the full single-block body
 // oracle and normalize only its actual global module qualification.
 {
  p:=emitted[3];owner:=ownership[3]
  fn:=readableStraightActualFunction(t,p,"fromGlobal")
  if !typedIRReadableStraightBlock(p,fn,owner){t.Fatal("actual scalar global read did not structure")}
  pkg:=p.SourcePackage(fn.Package)
  if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checked global read package")}
  object,ok:=pkg.Type.Scope().Lookup("global").(*types.Var)
  if !ok||object==nil{t.Fatal("missing actual checked global object")}
  id:=p.symbolIDs[object]
  receipt,ok:=typedIRReadableGlobals(p,fn,owner)
  if id==0||owner.globalPresentation[id]==0||!ok||receipt==nil||len(receipt.operations)!=1{
   t.Fatal("missing actual exact global read receipt")
  }
  for _,place:=range receipt.places{if place.symbol!=id{t.Fatal("different actual global place",place)}}
  combined:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(combined,"match pc {")||readableLocalRawControl(combined){t.Fatal("actual combined global read retained dispatcher",combined)}
  for _,other:=range emitted[:3]{
   ordinary:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,"fromGlobal"))
   if !strings.Contains(ordinary,header)||!strings.Contains(ordinary,footer){t.Fatal("separate/default global read dispatcher changed")}
  }
  oldFn:=readableStraightActualFunction(t,emitted[1],"fromGlobal")
  oldPkg:=emitted[1].SourcePackage(oldFn.Package)
  if oldPkg==nil||oldPkg.Type==nil{t.Fatal("missing actual local-only checked package")}
  oldObject,ok:=oldPkg.Type.Scope().Lookup("global").(*types.Var)
  if !ok||oldObject==nil{t.Fatal("missing actual local-only checked global")}
  oldID:=emitted[1].symbolIDs[oldObject]
  oldEmitter,newEmitter:=irRustEmitter{p:emitted[1]},irRustEmitter{p:p}
  alias:=owner.packages[fn.Package]
  if oldID==0||alias==""||oldEmitter.unqualified(oldID)!=newEmitter.unqualified(id){t.Fatal("different actual global read ABI")}
  oldPath:=oldEmitter.symbol(oldID)
  newPath:="crate::"+alias+"::"+newEmitter.unqualified(id)
  local:=readableStraightFunctionText(t,emitted[1],oldFn)
  if strings.Count(local,header)!=1||strings.Count(local,footer)!=1{t.Fatal("different actual global read baseline shell")}
  want:=strings.Replace(strings.Replace(local,header,"",1),footer,"",1)
  want=readableSSAExpected(t,p,fn,typedIRReadableRegions(p,fn,owner),want,combined)
  if oldPath==newPath||strings.Count(want,oldPath)!=1||strings.Count(want,newPath)!=0||
   strings.Count(combined,newPath)!=1||strings.Count(combined,oldPath)!=0{t.Fatal("different actual single global read qualification")}
  want=strings.Replace(want,oldPath,newPath,1)
  if combined!=want{t.Fatalf("actual global straight body differs beyond checked presentation: %s\nwant: %s",combined,want)}
 }
 for _,name:=range []string{"quotient","named","dereference","main"}{
  fn:=readableStraightActualFunction(t,emitted[3],name)
  if typedIRReadableStraightBlock(emitted[3],fn,ownership[3]){t.Fatalf("unsupported-to-straight actual source admitted: %s",name)}
  if text:=readableStraightFunctionText(t,emitted[3],fn);!strings.Contains(text,"match pc {"){
   t.Fatalf("ineligible actual combined source lost ordinary dispatch: %s",name)
  }
 }
 // Verify the proof does not drop an extra physical block, even when
 // that block is not reachable from this actual entry and return.
 p:=emitted[3]
 fn:=readableStraightActualFunction(t,p,"affine")
 if typedIRReadableStraightBlock(p,fn,nil)||typedIRReadableStraightBlock(p,fn,ownership[0]){
  t.Fatal("missing or independently checked foreign declaration ownership admitted")
 }
 missing:=*ownership[3]
 missing.declarations=make(map[*ast.FuncDecl]IRFileID,len(ownership[3].declarations))
 for decl,file:=range ownership[3].declarations{if decl!=fn.Decl{missing.declarations[decl]=file}}
 if typedIRReadableStraightBlock(p,fn,&missing){t.Fatal("missing actual indexed declaration admitted")}
 original:=fn.Blocks
 fn.Blocks=append(append([]IRBlock(nil),original...),IRBlock{ID:2,Term:IRTerminator{Kind:IRUnreachable}})
 if typedIRReadableStraightBlock(p,fn,ownership[3]){t.Fatal("extra physical tail block admitted")}
 fn.Blocks=original
 if !typedIRReadableStraightBlock(p,fn,ownership[3]){t.Fatal("restored actual source proof refused")}
}

func TestTypedIRReadableStraightRejectsActualDeferredBody(t *testing.T){
 p:=readableStraightActualSource(t,`package main
func cleanup(){}
func deferred(n int64)int64{defer cleanup();return n}
func main(){println(deferred(3))}
`)
 bindings,_:=typedIRLocalReusablePrepare(t,p)
 plan,err:=planTypedIRReadableModules(p,bindings,nil,nil)
 if err!=nil||plan==nil{t.Fatal("actual checked deferred declaration ownership",err)}
 fn:=readableStraightActualFunction(t,p,"deferred")
 found:=false
 for _,block:=range fn.Blocks{for _,op:=range block.Instrs{if op.Op==IRDefer{found=true}}}
 if !found||typedIRReadableStraightBlock(p,fn,plan){t.Fatal("exact actual deferred source was not refused by straight admission")}
}
