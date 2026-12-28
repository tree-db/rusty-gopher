package compiler

import(
 "encoding/json"
 "go/ast"
 "go/types"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRRootCutSliceArgumentSource=`package middle
type State struct{A,B []byte; Arr [8]byte}
func use(a,b []byte)bool{return len(a)+len(b)>0}
func(s *State) Check(data []byte,lo,hi int)bool{
 if lo<0{return false}
 return use(s.A[:hi],s.B[lo:hi])
}
func New()*State{return &State{}}
`

func typedIRRequirePinnedRootCutSliceArgumentTest(t *testing.T){
 t.Helper()
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 goPath,err:=exec.LookPath("go");if err!=nil{t.Skip("requires external pinned Go SDK on PATH")}
 t.Setenv("GOENV","off");t.Setenv("GOTOOLCHAIN","local")
 cmd:=exec.Command(goPath,"env","GOVERSION");cmd.Dir=t.TempDir()
 raw,err:=cmd.Output();if err!=nil||strings.TrimSpace(string(raw))!="go1.26.3"{t.Skip("external Go SDK on PATH differs from pinned source proof")}
 archiveTestProfile(t)
}
func TestTypedIRPrivateRootCutSliceArgumentSource(t *testing.T){
 typedIRRequirePinnedRootCutSliceArgumentTest(t)
 const root="go.method/v1:example.test/middle#State.Check"
 for _,row:=range []struct{name,source string;fragment,admit bool}{
  {"receiver_field",typedIRRootCutSliceArgumentSource,false,true},
  {"constant_upper",strings.Replace(typedIRRootCutSliceArgumentSource,"s.A[:hi]","s.A[:0]",1),false,true},
  {"formal_descriptor",strings.Replace(typedIRRootCutSliceArgumentSource,"s.A[:hi]","data[:hi]",1),false,true},
  {"fragment_refused",typedIRRootCutSliceArgumentSource,true,true},
  {"three_index",strings.Replace(typedIRRootCutSliceArgumentSource,"s.A[:hi]","s.A[:hi:hi]",1),false,false},
  {"array_storage",strings.Replace(typedIRRootCutSliceArgumentSource,"s.A[:hi]","s.Arr[:hi]",1),false,false},
 }{t.Run(row.name,func(t *testing.T){
  app:=archiveTestMakeFixture(t,archiveTestVariation{base:"package base\n",middle:row.source,
   main:`package main
import "example.test/middle"
func main(){_ = middle.New().Check(nil,0,0)}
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
  if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private root slice source emitted an application")}
  raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
  var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
  a:=report.ArchiveAdmission
  if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment!=row.fragment||
     a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different actual explicit root slice local-IR admission")}
  ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootCutLocalIR
  if ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("different actual private root scope",ir)}
  if !row.admit{
   if ir.Status!="refused"||!strings.Contains(ir.Failure,"different checked source root-cut argument producer or order")||
      ir.Instructions!=0||len(ir.TerminatorRows)!=0||ir.SliceArgumentViews!=0||ir.Fragment!=nil{t.Fatal("unqualified root slice source gained authority",ir)}
   return
  }
  if ir.Status!="local_ir_checked"||ir.SliceArgumentViews!=2||len(ir.Calls)!=1||len(ir.Calls[0].Inputs)!=2||len(ir.Calls[0].Results)!=1||
     len(ir.InstructionRows)!=ir.Instructions||len(ir.TerminatorRows)!=ir.Blocks||ir.Entry==0{t.Fatal("different actual checked root slice/terminator receipt",ir)}
  terms:=map[IRBlockID]bool{};branches,returns:=0,0
  for _,term:=range ir.TerminatorRows{
   if term.Block==0||terms[term.Block]{t.Fatal("different actual unique physical term rows",term)};terms[term.Block]=true
   switch term.Kind{
   case "branch":if len(term.Inputs)!=1||len(term.Targets)!=2{t.Fatal("different actual branch operands",term)};branches++
   case "return":if len(term.Targets)!=0||len(term.Inputs)!=1{t.Fatal("different actual return operands",term)};returns++
   case "jump":if len(term.Inputs)!=0||len(term.Targets)!=1{t.Fatal("different actual jump operands",term)}
   case "unreachable":if len(term.Inputs)!=0||len(term.Targets)!=0{t.Fatal("different unreachable term",term)}
   default:t.Fatal("unrecognized actual terminator",term)
   }
  }
  if !terms[ir.Entry]||branches!=1||returns!=2{t.Fatal("different actual complete root slice CFG",branches,returns,ir.TerminatorRows)}
  viewMasks:=[]uint8{}
  for _,v:=range ir.InstructionRows{if v.Op=="slice_view"{viewMasks=append(viewMasks,v.BoundMask);if len(v.Places)!=0||len(v.Results)!=1{t.Fatal("different descriptor view physical row",v)}}}
  if len(viewMasks)!=2||viewMasks[0]!=2||viewMasks[1]!=3{t.Fatal("different actual checked omitted/explicit bound masks",viewMasks)}
  if row.fragment{
   if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked slice-view cut arguments are private local IR only"){t.Fatal("source-only slice arguments acquired fragment authority",ir.Fragment)}
  }else if ir.Fragment!=nil{t.Fatal("source-only root slice acquired unsolicited fragment")}
 })}
}

func TestTypedIRPrivateRootCutSliceArgumentPhysicalCopies(t *testing.T){
 typedIRRequirePinnedRootCutSliceArgumentTest(t)
 dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 source:=strings.Replace(typedIRRootCutSliceArgumentSource,"package middle","package main",1)+"\nfunc main(){_ = New().Check(nil,0,0)}\n"
 for name,data:=range map[string]string{"go.mod":"module example.test\n\ngo 1.26\n","main.go":source}{
  if e=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual ordinary checked slice fixture",e)}
 binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="Check"{f=fn}}
 if f==nil{t.Fatal("missing actual ordinary checked method")}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked source owner")}
 var call *ast.CallExpr
 selectors:=map[IRSpan]*ast.SelectorExpr{}
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if c,ok:=n.(*ast.CallExpr);ok{if id,ok:=ast.Unparen(c.Fun).(*ast.Ident);ok&&id.Name=="use"{if call!=nil{t.Fatal("duplicate checked use call")};call=c}}
  if x,ok:=n.(*ast.SelectorExpr);ok&&pkg.Info.Selections[x]!=nil{selectors[p.SpanNode(x)]=x}
  return true
 })
 if call==nil||len(call.Args)!=2||len(selectors)!=2{t.Fatal("different actual checked source argument roster")}
 target,ok:=pkg.Info.Uses[ast.Unparen(call.Fun).(*ast.Ident)].(*types.Func);if !ok{t.Fatal("different actual direct checked function")}
 fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
 for _,pl:=range f.Places[1:]{
  if pl.Kind!=IRPlaceField{continue}
  x:=selectors[pl.Span];if x==nil{t.Fatal("unmatched actual field source")}
  sel:=pkg.Info.Selections[x];v,ok:=sel.Obj().(*types.Var)
  if !ok||len(sel.Index())!=1||len(pl.Field)!=1||pl.Field[0]!=sel.Index()[0]||!types.Identical(p.Types[pl.Type].Go,v.Type()){t.Fatal("different actual checked field ordinal")}
  fields[pl.ID]=typedIRArchiveRootCutField{expr:x,field:v,ordinal:sel.Index()[0]}
 }
 if len(fields)!=2{t.Fatal("different actual checked field places")}
 points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
  out:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{out[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
  return out
 }
 var invocation typedIRArchiveRootCutProducer
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==target{
  if invocation.block!=0{t.Fatal("duplicate actual ordinary direct call")};invocation=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
 }}}
 if invocation.block==0||len(invocation.op.Inputs)!=2{t.Fatal("different actual ordinary cut argument ABI")}
 prove:=func()error{
  rows:=points();prior:=-1
  for j,arg:=range call.Args{next,e:=typedIRArchiveRootCutArgument(p,f,pkg.Info,arg,invocation.op.Inputs[j],rows,fields,invocation.block,prior,invocation.index);if e!=nil{return e};prior=next}
  return nil
 }
 if e=prove();e!=nil{t.Fatal("actual checked slice arguments refused",e)}
 rows:=points();first,second:=rows[invocation.op.Inputs[0]],rows[invocation.op.Inputs[1]]
 if first.op.Op!=IRSliceView||second.op.Op!=IRSliceView||first.op.BoundMask!=2||second.op.BoundMask!=3||
    len(first.op.Inputs)!=2||len(second.op.Inputs)!=3||
    f.Values[first.op.Inputs[0]].Type!=f.Values[second.op.Inputs[0]].Type||
    f.Values[second.op.Inputs[1]].Type!=f.Values[second.op.Inputs[2]].Type{t.Fatal("different actual same-typed view operands")}
 refused:=func(name string,at typedIRArchiveRootCutProducer,mutate func(*IRInstr)){
  place:=&f.Blocks[at.block].Instrs[at.index];saved:=*place
  copied:=typedIRRecoverCopiedInstruction(saved);mutate(&copied);*place=copied
  ordinary:=verifyTypedIR(p);bad:=prove();*place=saved
  if ordinary!=nil||bad==nil{t.Fatal("different ordinary-verifier-valid refused copied source",name,ordinary,bad)}
  if verifyTypedIR(p)!=nil||prove()!=nil{t.Fatal("restored actual source refused",name)}
 }
 refused("same-type prior descriptor",second,func(op *IRInstr){op.Inputs[0]=first.op.Inputs[0]})
 refused("same-type low/high swapped",second,func(op *IRInstr){op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]})
 refused("different single explicit bound mask",first,func(op *IRInstr){op.BoundMask=1})
 refused("different same-existing instruction type",first,func(op *IRInstr){op.Type=f.Values[second.op.Inputs[1]].Type})
 // Copied same-source object symbol in a second owned local slot.
 // The ordinary structural verifier may accept this metadata, but
 // checked argument provenance must identify the unique real slot.
 bound:=rows[second.op.Inputs[1]]
 if bound.op.Op!=IRLoad||len(bound.op.Places)!=1{t.Fatal("different actual checked low-bound storage load")}
 slot:=&f.Places[bound.op.Places[0]];savedSlot:=*slot
 oldSymbols,oldLocals:=p.Symbols,f.Locals
 copySymbol:=p.Symbols[slot.Symbol];copySymbol.ID=IRSymbolID(len(oldSymbols))
 p.Symbols=append(append([]IRSymbol{},oldSymbols...),copySymbol)
 f.Locals=append(append([]IRSymbolID{},oldLocals...),copySymbol.ID)
 slot.Symbol=copySymbol.ID
 ordinary:=verifyTypedIR(p);bad:=prove()
 *slot=savedSlot;p.Symbols=oldSymbols;f.Locals=oldLocals
 if ordinary!=nil||bad==nil{t.Fatal("different ordinary-verifier-valid duplicate same-object bound slot",ordinary,bad)}
 if verifyTypedIR(p)!=nil||prove()!=nil{t.Fatal("restored unique owned low-bound slot refused")}
 // Direct fragment renderer use must not acquire authority from this
 // actual checked root cut source and physical argument proof.
 var exactTarget *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&pkg.Info.Defs[fn.Decl.Name]==target{exactTarget=fn}}
 if exactTarget==nil{t.Fatal("missing actual checked target body")}
 plan:=&typedIRArchiveFocusRootCutPlan{calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{
  call:{call:call,target:&typedIRArchiveFocusDecl{owner:pkg,decl:exactTarget.Decl,origin:target}},
 }}
 fragment,e:=typedIREmitFocusedRootCutFragment(&typedIRLoader{c:p.Compiler,sizes:p.GoSizes},nil,nil,p,binding,f,plan,nil,&typedIRArchiveFocusBudget{})
 if fragment!=nil||e==nil||!strings.Contains(e.Error(),"checked slice-view cut arguments are private local IR only"){t.Fatal("direct private fragment acquired checked slice authority",fragment,e)}
}
