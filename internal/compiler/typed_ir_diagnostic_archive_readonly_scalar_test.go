package compiler

import(
 "bytes"
 "encoding/json"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRReadOnlyScalarBase=`package base
var High int64=7
var Low int64=2
`
const typedIRReadOnlyScalarMiddle=`package middle
import "example.test/base"
const Toll=6
func Same(n uint16)bool{
 if base.High<=0{return false}
 widened:=int64(n)+int64(Toll)
 extra:=int64(n)
 return widened+extra>base.High
}
func Distinct(n uint16)bool{
 if base.High<=0{return false}
 widened:=int64(n)+int64(Toll)
 extra:=int64(n)
 return widened+extra>base.Low
}
func Direct(n int64)bool{return n>base.High}
func BadWrite(n int64)bool{base.High=n;return n>base.High}
func BadAddress(n int64)bool{_=&base.High;return n>base.High}
func BadSnapshot(n int64)bool{x:=base.High;return n>x}
func BadBranch(n int64)bool{if base.High<=0{n=n+1};return n>base.High}
func Other(n int64)int64{return n}
func BadCall(n int64)bool{return Other(n)>base.High}
`
func TestTypedIRArchiveReadOnlyScalarObservation(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRReadOnlyScalarBase,middle:typedIRReadOnlyScalarMiddle,
  main:`package main
import "example.test/middle"
func main(){_ = middle.Same(4)}
`})
 for _,probe:=range []struct{name string;fragment,admit bool;reads int}{
  {"Same",false,true,2},{"Distinct",false,true,2},{"Direct",false,true,1},{"Same",true,true,2},
  {"BadWrite",false,false,0},{"BadAddress",false,false,0},{"BadSnapshot",false,false,0},{"BadBranch",false,false,0},{"BadCall",false,false,0},
 }{
  label:=probe.name;if probe.fragment{label+="-fragment"}
  t.Run(label,func(t *testing.T){
   root:="go.func/v1:example.test/middle#"+probe.name
   work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
   out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
   args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
    "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
    "--archive-admission-focus",root,"--archive-admission-focus-root-observation"}
   if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
   oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
   log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
   oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
   raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
   var reject Reject
   if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private source-only stop",got,string(raw))}
   if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private scalar observation emitted an application")}
   raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
   var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
   a:=report.ArchiveAdmission
   if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusRootObservation||a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment!=probe.fragment||
    a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different private scalar source admission")}
   focus:=a.DiagnosticCheckedSource.FocusedSourceCalls;ir:=focus.RootObservation
   if ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||ir.CutImplementationAuthority||ir.ExecutionAuthority{t.Fatal("different actual private scalar IR scope",ir)}
   if !probe.admit{
    if ir.Status!="refused"||ir.Failure==""||ir.ReadOnlyScalar!=nil||ir.Fragment!=nil{t.Fatal("unqualified scalar source gained authority",ir)}
    return
   }
   if !focus.CompleteRootCutCensus||len(focus.CutDeclarations)!=0||ir.Status!="local_ir_observed"||ir.ReadOnlyScalar==nil||ir.MutableFormal!=0||len(ir.Calls)!=0||
    len(ir.ReadOnlyScalar.ScalarReads)!=probe.reads||len(ir.InstructionRows)!=ir.Instructions||len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places||len(ir.Terminators)!=ir.Blocks{t.Fatal("different actual independently verified scalar root",ir)}
   rc:=ir.ReadOnlyScalar
   if probe.name=="Direct"{
    if len(rc.GuardBlocks)!=0||len(rc.ReturnBlocks)!=1||len(rc.LocalSymbols)!=0||len(focus.Sites)!=0{t.Fatal("different actual direct scalar geometry",rc)}
   }else{
    if len(rc.GuardBlocks)!=1||len(rc.ReturnBlocks)!=2||len(rc.LocalSymbols)!=2||len(focus.Sites)!=3{t.Fatal("different actual guarded scalar geometry",rc)}
    first,last:=rc.ScalarReads[0],rc.ScalarReads[1]
    if first.GoOwner!="example.test/base"||last.GoOwner!=first.GoOwner||first.Type!="int64"||last.Type!="int64"||
     first.CompareOperand!=0||last.CompareOperand!=1||first.Place==last.Place||first.Value==last.Value||
     first.Block==last.Block||first.Source.Start>=last.Source.Start||first.Instruction>=first.CompareInstruction||last.Instruction>=last.CompareInstruction||
     !first.CallerOwnedRead||!last.CallerOwnedRead||(first.Symbol==last.Symbol)!=(probe.name=="Same"){t.Fatal("different exact reached source scalar read sites",rc)}
   }
   if probe.fragment{
    if ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Receipt==nil||ir.Fragment.Callback!=nil||ir.Fragment.BroadCallback!=nil{t.Fatal("checked scalar root did not emit scoped fragment",ir.Fragment)}
    r:=ir.Fragment.Receipt
    if r.ReadOnlyScalar==nil||len(r.ScalarMethods)!=1||r.ScalarMethods[0].Calls!=2||!r.ScalarMethods[0].NeedsIndependentImplementation||len(r.Cuts)!=0||len(r.Records)!=0||len(r.StockSourceSHA256)!=0||r.CallerErrorParameter!=""||r.CallerErrorLoads!=0||r.ApplicationAuthority||r.ProviderAuthority||r.ExecutionAuthority{t.Fatal("different exact read-only scalar fragment authority",r)}
   }else if ir.Fragment!=nil{t.Fatal("unrequested scalar root fragment")}
  })
 }
}

// The same production proof receives real ordinary lowered checked source
// and verifier-valid copied substitutions, not a test-only IR admission.
func TestTypedIRArchiveReadOnlyScalarPhysicalControls(t *testing.T){
 dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 if e=os.Mkdir(filepath.Join(dir,"base"),0700);e!=nil{t.Fatal(e)}
 source:=strings.Replace(typedIRReadOnlyScalarMiddle,"package middle","package main",1)+"\nfunc main(){_ = Distinct(4)}\n"
 for name,data:=range map[string]string{"go.mod":"module example.test\n\ngo 1.26\n","main.go":source,"base/base.go":typedIRReadOnlyScalarBase}{
  if e=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual ordinary scalar program",e)}
 binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="Distinct"{f=fn}}
 if f==nil{t.Fatal("missing checked scalar frame")}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{t.Fatal("missing checked scalar source owner")}
 l:=&typedIRLoader{c:p.Compiler,sizes:p.GoSizes}
 physical:=map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
 entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{}
 for _,file:=range p.Files[1:]{
  owner:=p.SourcePackage(file.Package)
  if owner==nil||owner.State!=2||file.AST==nil||len(file.Source)==0{continue}
  if physical[owner.ImportPath]==nil{physical[owner.ImportPath]=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{};entries[owner.ImportPath]=&typedIRArchiveDiagnosticSourcePackage{Package:owner.ImportPath,Status:"source_typechecked"}}
  physical[owner.ImportPath][file.AST]=typedIRArchiveDiagnosticPhysicalFile{logical:file.Path,raw:file.Source}
  entries[owner.ImportPath].Sources=append(entries[owner.ImportPath].Sources,typedIRArchiveDiagnosticSourceFile{GoFile:file.Path,SHA256:externalSHA(file.Source),Bytes:len(file.Source)})
 }
 root:=&typedIRArchiveFocusDecl{owner:pkg,file:p.Files[f.File].AST,decl:f.Decl}
 reads:=map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead{}
 parents:=typedIRArchiveRootCutParents(f.Body);cache:=map[*types.Var]typedIRRootCutImportedScalarDecl{}
 ast.Inspect(f.Body,func(n ast.Node)bool{
  x,ok:=n.(*ast.SelectorExpr);if !ok||pkg.Info.Selections[x]!=nil{return true}
  if _,ok:=pkg.Info.Uses[x.Sel].(*types.Var);!ok{return true}
  row,err:=typedIRArchiveRootCutScalarReadSource(l,entries,physical,root,x,parents,cache,&typedIRArchiveFocusBudget{})
  if err!=nil{t.Fatal("actual ordinary selected scalar source",err)};reads[x]=row;return true
 })
 object,ok:=pkg.Info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("actual checked scalar origin")}
 sig,ok:=object.Type().(*types.Signature);if !ok{t.Fatal("actual checked scalar signature")}
 plan:=&typedIRArchiveFocusRootObservationPlan{root:root,scalarReads:reads}
 scalar,e:=typedIRArchiveCheckReadOnlyScalarSource(plan,sig);if e!=nil{t.Fatal("actual ordinary scalar source receipt",e)}
 plan.readOnlyScalar=scalar
 prove:=func()(*typedIRArchiveReadOnlyScalarReceipt,error){
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{points[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
  allowed,rows,e:=typedIRArchiveRootCutScalarReadPhysical(p,f,pkg.Info,reads,points,&typedIRArchiveFocusBudget{});if e!=nil{return nil,e}
  return typedIRArchiveVerifiedReadOnlyScalarIR(p,f,scalar,pkg.Info,points,allowed,rows)
 }
 actual,e:=prove();if e!=nil||actual==nil||len(actual.ScalarReads)!=2||len(actual.LocalSymbols)!=2||len(actual.GuardBlocks)!=1{t.Fatal("actual scalar source/physical proof",actual,e)}
 first,last:=actual.ScalarReads[0],actual.ScalarReads[1]
 replace:=func(label string,apply,restore func()){
  t.Helper();apply();ordinary:=verifyTypedIR(p);_,refused:=prove();restore()
  if ordinary!=nil||refused==nil{t.Fatal("different verifier-valid copied scalar refusal",label,ordinary,refused)}
 }
 place:=&f.Places[first.Place];oldPlace:=*place
 replace("foreign scalar storage",func(){place.Symbol=last.Symbol},func(){*place=oldPlace})
 cmp:=&f.Blocks[first.Block].Instrs[first.CompareInstruction];oldCmp:=*cmp
 replace("comparison positions",func(){copied:=typedIRRecoverCopiedInstruction(oldCmp);copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0];*cmp=copied},func(){*cmp=oldCmp})
 guard:=&f.Blocks[actual.GuardBlocks[0]].Term;oldGuard:=*guard
 replace("guard successors",func(){guard.Targets=append([]IRBlockID{},oldGuard.Targets...);guard.Targets[0],guard.Targets[1]=guard.Targets[1],guard.Targets[0]},func(){*guard=oldGuard})
 var localPlace *IRPlace
 for _,op:=range f.Blocks[last.Block].Instrs{
  if op.Op==IRLoad&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==actual.LocalSymbols[0]{localPlace=&f.Places[op.Places[0]];break}
 }
 if localPlace==nil||p.Symbols[actual.LocalSymbols[0]].Type!=p.Symbols[actual.LocalSymbols[1]].Type{t.Fatal("missing actual same-type local sample")}
 oldLocal:=*localPlace
 replace("same-type local read",func(){localPlace.Symbol=actual.LocalSymbols[1]},func(){*localPlace=oldLocal})
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual ordinary source")}
 if final,e:=prove();e!=nil||final==nil{t.Fatal("restored actual read-only scalar receipt",e)}
 frag,e:=typedIREmitFocusedRootObservationFragment(nil,nil,nil,nil,p,binding,f,plan,nil,nil,nil,nil,&typedIRArchiveFocusBudget{})
 if frag!=nil||e==nil||!strings.Contains(e.Error(),"different exact receiverless report-only private root"){t.Fatal("direct private emitter acquired scalar authority",frag,e)}
}

// Exercise the exact real private scalar renderer after all source and
// physical entry guards passed. The source fixture contains the caller
// marker in its *function identifier*, not a caller-error parameter.
func TestTypedIRArchiveReadOnlyScalarFragmentIdentifierAndStaleProof(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 const name="Probe_g_observed_caller_error"
 dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 if e=os.Mkdir(filepath.Join(dir,"base"),0700);e!=nil{t.Fatal(e)}
 source:=`package main
import "example.test/base"
const Toll=6
func Probe_g_observed_caller_error(n uint16)bool{
 if base.High<=0{return false}
 widened:=int64(n)+int64(Toll)
 return widened>base.High
}
func main(){_ = Probe_g_observed_caller_error(4)}
`
 for path,data:=range map[string]string{"go.mod":"module example.test\n\ngo 1.26\n","main.go":source,"base/base.go":typedIRReadOnlyScalarBase}{
  if e=os.WriteFile(filepath.Join(dir,path),[]byte(data),0600);e!=nil{t.Fatal(e)}
 }
 // Use the ordinary actual loaded Go/typechecked packages; do not
 // manufacture any source declaration/call/variable receipt.
 ordinary,e:=loadTypedIR(dir,".","omit");if e!=nil||ordinary==nil{t.Fatal("missing actual neutral checked source",e)}
 l:=&typedIRLoader{c:ordinary.Compiler,sizes:ordinary.GoSizes}
 rows:=map[string]typedIRSelectedListPackage{}
 entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{}
 physical:=map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
 hashes:=map[*ast.File]string{}
 var root *typedIRArchiveFocusDecl
 for _,file:=range ordinary.Files[1:]{
  owner:=ordinary.SourcePackage(file.Package)
  if owner==nil||owner.State!=2||file.AST==nil||len(file.Source)==0{continue}
  if physical[owner.ImportPath]==nil{
   physical[owner.ImportPath]=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
   entries[owner.ImportPath]=&typedIRArchiveDiagnosticSourcePackage{Package:owner.ImportPath,Status:"source_typechecked"}
  }
  raw:=typedIRArchiveDiagnosticPhysicalFile{logical:file.Path,raw:file.Source}
  sha:=externalSHA(file.Source)
  physical[owner.ImportPath][file.AST]=raw;hashes[file.AST]=sha
  item:=entries[owner.ImportPath]
  item.Sources=append(item.Sources,typedIRArchiveDiagnosticSourceFile{GoFile:file.Path,SHA256:sha,Bytes:len(file.Source)})
  for _,node:=range file.AST.Decls{
   d,ok:=node.(*ast.FuncDecl);if !ok{continue}
   row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,owner,file.AST,raw,d,"example.test")
   if err!=nil{t.Fatal("actual neutral checked source declaration",err)}
   item.Declarations=append(item.Declarations,row)
   if d.Name.Name==name{
    origin,ok:=owner.Info.Defs[d.Name].(*types.Func)
    if !ok||root!=nil{t.Fatal("different exact neutral root declaration")}
    root=&typedIRArchiveFocusDecl{owner:owner,file:file.AST,decl:d,origin:origin,raw:raw,fileSHA:sha,row:row}
   }
  }
 }
 if root==nil||root.row.ID!="go.func/v1:example.test#"+name{t.Fatal("missing exact real marked scalar root",root)}
 // Use the actual explicit private observation route first, including
 // its real marker-bearing source fragment. No copied request flags.
 focus:=typedIRArchiveDiagnosticFocusCalls(l,rows,entries,physical,hashes,"example.test",root.row.ID,false,false,nil,
  typedIRArchiveFocusRoute{RootObservation:true,RootCutFragment:true})
 if focus==nil||!focus.RootCutsOnly||!focus.CompleteRootCutCensus||focus.Status!="complete_root_cut_census"||
  !focus.RootObservationRequested||!focus.RootObservationFragmentRequested||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||
  len(focus.CutDeclarations)!=0||len(focus.Sites)!=2||focus.RootObservation==nil||
  focus.RootObservation.Status!="local_ir_observed"||focus.RootObservation.Fragment==nil||
  focus.RootObservation.Fragment.Status!="fragment_rendered"||focus.RootObservation.Fragment.Receipt==nil{
  t.Fatal("actual marked scalar source/IR/fragment census",focus)
 }
 cuts:=map[string]*typedIRArchiveFocusDecl{}
 plan,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cuts,&typedIRArchiveFocusBudget{})
 if e!=nil||plan==nil||plan.readOnlyScalar==nil{t.Fatal("actual checked scalar source plan",e)}
 // Fresh private one-body IR shell as in the real archive diagnostic.
 width:=l.sizes.Sizeof(types.Typ[types.Int])*8
 p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
  Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
  packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},fileIDs:map[*ast.File]IRFileID{},
  symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
 p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,
  InitOrder:append([]*types.Initializer(nil),root.owner.Info.InitOrder...)}
 p.fileIDs[root.file]=1
 p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:root.raw.logical,
  Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(root.raw.raw),AST:root.file})
 p.Packages[1].Files=[]IRFileID{1}
 scope:=&typedIRArchiveFocusLocalScope{program:p,root:root,rootObservation:plan}
 graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{root.owner},[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
 if e!=nil||graph==nil||!plan.matchesGraph(graph,root){t.Fatal("actual checked neutral private graph",e)}
 b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{t.Fatal(e)}
 if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
 scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b,focusedExtent:scope}
 measured,e:=scratch.probe(root.origin)
 if e!=nil{t.Fatal("actual neutral private lowering",e)}
 if measured.failure!=nil||measured.stage!="local_ir_checked"||len(p.Functions)!=1||
  measured.function!=p.Functions[0]||measured.bindings!=b{t.Fatal("actual locally verified neutral frame",measured.failure)}
 f:=measured.function
 proof,e:=plan.verifiedIR(p,b,f,&typedIRArchiveFocusBudget{})
 if e!=nil||proof==nil||proof.ReadOnlyScalar==nil||len(proof.ReadOnlyScalar.ScalarReads)!=2{t.Fatal("actual checked neutral scalar IR",e)}
 emit:=func(r *typedIRArchiveRootObservationIRReport)(*typedIRFocusedRootObservationFragmentReceipt,error){
  return typedIREmitFocusedReadOnlyScalarFragment(l,rows,entries,physical,p,b,f,plan,focus,cuts,r,&typedIRArchiveFocusBudget{})
 }
 good,e:=emit(proof)
 if e!=nil||good==nil||!strings.Contains(good.RustSymbol,typedIRRootObservationCallerError)||
  !strings.Contains(good.Rust,"pub fn "+good.RustSymbol+"<Cut:")||good.CallerErrorParameter!=""||good.CallerErrorLoads!=0||
  len(good.ScalarMethods)!=1||good.ScalarMethods[0].Calls!=2||
  good.Rust!=focus.RootObservation.Fragment.Receipt.Rust||good.CutTraitRust!=focus.RootObservation.Fragment.Receipt.CutTraitRust{
  t.Fatal("valid marked scalar root did not emit exactly",e,good)
 }
 // Keep the real source, graph, frame, ordinary verified IR and all
 // entry guards unchanged. Only a copied receipt coordinate is stale.
 forged:=*proof;scalar:=*proof.ReadOnlyScalar
 scalar.ScalarReads=append([]typedIRRootCutImportedScalarReceipt(nil),proof.ReadOnlyScalar.ScalarReads...)
 scalar.ScalarReads[1].Instruction=scalar.ScalarReads[0].Instruction
 if scalar.ScalarReads[1].Instruction==proof.ReadOnlyScalar.ScalarReads[1].Instruction{t.Fatal("missing distinct actual stale coordinate control")}
 forged.ReadOnlyScalar=&scalar
 bad,e:=emit(&forged)
 if bad!=nil||e==nil||e.Error()!="unproved private read-only scalar fragment: different reauthenticated complete physical scalar proof"{
  t.Fatal("copied scalar proof did not reach exact independent emitter refusal",bad,e)
 }
 restored,e:=emit(proof)
 if e!=nil||restored==nil||restored.Rust!=good.Rust||restored.CutTraitRust!=good.CutTraitRust{
  t.Fatal("unchanged real scalar proof did not restore exact source",e)
 }
}
