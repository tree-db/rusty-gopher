package compiler

import(
 "encoding/json"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRImportedScalarPackage=`package base
var High int64=7
var Low int64=2
var Other []int64
`
const typedIRImportedScalarMethod=`package middle
import "example.test/base"
type State struct{Count int64}
func(s *State) note(n int64){s.Count=n}
func(s *State) Check(n int64){
 if base.High>n+1{s.note(n)}
 if n>base.Low{s.note(n)}
}
func New()*State{return &State{}}
`
func TestTypedIRPrivateImportedScalarMethodComparisons(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 const root="go.method/v1:example.test/middle#State.Check"
 for _,row:=range []struct{name,source string;fragment,admit bool}{
  {"source_ir",typedIRImportedScalarMethod,false,true},
  {"fragment_refused",typedIRImportedScalarMethod,true,true},
  {"mutable_write",strings.Replace(typedIRImportedScalarMethod,"if base.High>n+1","base.High=n\n if base.High>n+1",1),false,false},
  {"address_refused",strings.Replace(typedIRImportedScalarMethod,"if base.High>n+1","_=&base.High\n if base.High>n+1",1),false,false},
  {"noncomparison",strings.Replace(typedIRImportedScalarMethod,"if base.High>n+1","_ = base.High\n if base.High>n+1",1),false,false},
  {"aggregate",strings.Replace(typedIRImportedScalarMethod,"if base.High>n+1","if base.Other==nil",1),false,false},
 }{t.Run(row.name,func(t *testing.T){
  app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRImportedScalarPackage,middle:row.source,
   main:`package main
import "example.test/middle"
func main(){middle.New().Check(4)}
`})
  work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
  out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
  args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
   "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
   "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
  if row.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
  oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
  log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
  oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
  raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
  var reject Reject
  if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different actual source-only stop",got,string(raw))}
  if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private imported scalar source emitted an application")}
  raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
  var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
  a:=report.ArchiveAdmission
  if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment!=row.fragment||
     a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different actual explicit method local-IR admission")}
  focus:=a.DiagnosticCheckedSource.FocusedSourceCalls;ir:=focus.RootCutLocalIR
  if ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("different actual private method scalar IR scope",ir)}
  if !row.admit{
   if ir.Status!="refused"||ir.Failure==""||len(ir.ScalarReads)!=0||ir.Fragment!=nil{t.Fatal("unqualified imported scalar source gained authority",ir)}
   return
  }
  if ir.Status!="local_ir_checked"||len(ir.ScalarReads)!=2||len(ir.Calls)!=2||len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places{t.Fatal("actual neutral imported scalar read did not verify",ir)}
  first,last:=ir.ScalarReads[0],ir.ScalarReads[1]
  if first.GoOwner!="example.test/base"||last.GoOwner!=first.GoOwner||first.Variable!="High"||last.Variable!="Low"||
     first.Type!="int64"||last.Type!="int64"||first.CompareOperand!=0||last.CompareOperand!=1||
     first.Symbol==last.Symbol||first.Place==last.Place||first.Value==last.Value||!first.CallerOwnedRead||!last.CallerOwnedRead||
     first.DeclarationSHA==last.DeclarationSHA||first.DeclarationFileSHA==""||first.DeclarationFileSHA!=last.DeclarationFileSHA||
     first.Source.Start>=last.Source.Start||first.Instruction>=first.CompareInstruction||last.Instruction>=last.CompareInstruction{
     t.Fatal("different actual per-site selected imported scalar read receipts",ir.ScalarReads)
  }
  if row.fragment{
   if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked imported scalar reads are private local IR only")||
      ir.Fragment.Rust!=""||ir.Fragment.TypesRust!=""||ir.Fragment.CutTraitRust!=""{t.Fatal("source-only imported scalar reads acquired fragment",ir.Fragment)}
  }else if ir.Fragment!=nil{t.Fatal("method local IR requested fragment")}
 })}
}

// Independently mutate verifier-valid physical ordinary IR for the two
// actual imported variables from a checked multi-package program. The
// same source and physical proof functions run; no test-only admission.
func TestTypedIRPrivateImportedScalarPhysicalComparisons(t *testing.T){
 dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 if e=os.Mkdir(filepath.Join(dir,"base"),0700);e!=nil{t.Fatal(e)}
 source:=strings.Replace(typedIRImportedScalarMethod,"package middle","package main",1)+"\nfunc main(){New().Check(4)}\n"
 for name,data:=range map[string]string{"go.mod":"module example.test\n\ngo 1.26\n","main.go":source,"base/base.go":typedIRImportedScalarPackage}{
  if e=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual ordinary multi-package checked scalar program",e)}
 binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="Check"{f=fn}}
 if f==nil{t.Fatal("missing actual checked ordinary scalar fixture method")}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{t.Fatal("missing checked method owner")}
 l:=&typedIRLoader{c:p.Compiler,sizes:p.GoSizes}
 physical:=map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
 entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{}
 for _,file:=range p.Files[1:]{
  owner:=p.SourcePackage(file.Package)
  if owner==nil||owner.State!=2||file.AST==nil||len(file.Source)==0{continue}
  if physical[owner.ImportPath]==nil{
   physical[owner.ImportPath]=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
   entries[owner.ImportPath]=&typedIRArchiveDiagnosticSourcePackage{Package:owner.ImportPath,Status:"source_typechecked"}
  }
  physical[owner.ImportPath][file.AST]=typedIRArchiveDiagnosticPhysicalFile{logical:file.Path,raw:file.Source}
  entries[owner.ImportPath].Sources=append(entries[owner.ImportPath].Sources,typedIRArchiveDiagnosticSourceFile{GoFile:file.Path,SHA256:externalSHA(file.Source),Bytes:len(file.Source)})
 }
 root:=&typedIRArchiveFocusDecl{owner:pkg,file:p.Files[f.File].AST,decl:f.Decl}
 parents:=parentNodes(f.Body);cache:=map[*types.Var]typedIRRootCutImportedScalarDecl{}
 reads:=map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead{}
 ast.Inspect(f.Body,func(n ast.Node)bool{
  x,ok:=n.(*ast.SelectorExpr);if !ok||pkg.Info.Selections[x]!=nil{return true}
  if _,ok:=pkg.Info.Uses[x.Sel].(*types.Var);!ok{return true}
  row,err:=typedIRArchiveRootCutScalarReadSource(l,entries,physical,root,x,parents,cache,&typedIRArchiveFocusBudget{})
  if err!=nil{t.Fatal("actual checked ordinary selected scalar source",err)}
  reads[x]=row;return true
 })
 if len(reads)!=2{t.Fatal("different exact actual selected source read census")}
 prove:=func()([]typedIRRootCutImportedScalarReceipt,error){
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{points[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
  _,out,e:=typedIRArchiveRootCutScalarReadPhysical(p,f,pkg.Info,reads,points,&typedIRArchiveFocusBudget{});return out,e
 }
 actual,e:=prove();if e!=nil||len(actual)!=2{t.Fatal("actual ordinary checked imported scalar physical proof",e)}
 first,last:=actual[0],actual[1]
 if f.Places[first.Place].Type!=f.Places[last.Place].Type||first.Symbol==last.Symbol{t.Fatal("different actual same-type original imported variables")}
 slot:=&f.Places[first.Place];old:=*slot;slot.Symbol=last.Symbol
 ordinary:=verifyTypedIR(p);_,bad:=prove();*slot=old
 if ordinary!=nil||bad==nil{t.Fatal("different ordinary verifier-valid same-type global storage substitution",ordinary,bad)}
 cmp:=&f.Blocks[first.Block].Instrs[first.CompareInstruction];saved:=*cmp
 copied:=typedIRRecoverCopiedInstruction(saved);if len(copied.Inputs)!=2||f.Values[copied.Inputs[0]].Type!=f.Values[copied.Inputs[1]].Type{t.Fatal("different actual same-type comparison operands")}
 copied.Inputs[0],copied.Inputs[1]=copied.Inputs[1],copied.Inputs[0];*cmp=copied
 ordinary=verifyTypedIR(p);_,bad=prove();*cmp=saved
 if ordinary!=nil||bad==nil{t.Fatal("different ordinary verifier-valid actual comparison operand substitution",ordinary,bad)}
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual ordinary source")}
 if actual,e:=prove();e!=nil||len(actual)!=2{t.Fatal("restored actual selected read proof",e)}
 // Even callers invoking the private emitter directly cannot acquire
 // authority from this actual checked source registry.
 plan:=&typedIRArchiveFocusRootCutPlan{scalarReads:reads}
 fragment,e:=typedIREmitFocusedRootCutFragment(l,entries,physical,p,binding,f,plan,nil,&typedIRArchiveFocusBudget{})
 if fragment!=nil||e==nil||!strings.Contains(e.Error(),"checked imported scalar reads are private local IR only"){t.Fatal("direct private emitter acquired source-only scalar grant",fragment,e)}
}
