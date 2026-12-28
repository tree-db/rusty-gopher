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

const typedIRReadOnlyLexicalBase=`package base
const Marker="base"
`
const typedIRReadOnlyLexicalMiddle=`package middle
import("os";"path/filepath";"strings")
const segmentName="stage"
var saved string
func checkedID(id uint32) bool{return id!=0}
func Accept(id uint32,name string)bool{
 if name==""||!checkedID(id){return false}
 if os.PathSeparator=='/'&&name[0]!='/'{
  if pos:=strings.LastIndexByte(name,'/');pos>=2&&strings.HasSuffix(name[:pos],"/"+segmentName){name=name[pos+1:]}
 }
 vol:=filepath.VolumeName(name)
 if vol!=""{name=name[len(vol):]}
 return filepath.Base(filepath.Dir(name))=="hold"&&name!=""
}
func UnsafeIndex(id uint32,name string)bool{return checkedID(id)&&name[0]=='x'}
func UnsafeView(id uint32,name string)bool{return checkedID(id)&&name[:1]=="x"}
func BadWrite(id uint32,name string)bool{saved=name;return checkedID(id)}
func BadCall(id uint32,name string)bool{return checkedID(id)&&strings.ToUpper(name)!=""}
`
func TestTypedIRArchiveReadOnlyLexicalObservation(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRReadOnlyLexicalBase,middle:typedIRReadOnlyLexicalMiddle,
  main:`package main
import "example.test/middle"
func main(){_ = middle.Accept(4,"name")}
`})
 for _,probe:=range []struct{name string;fragment,admit bool}{
  {"Accept",false,true},{"Accept",true,true},{"UnsafeIndex",true,true},{"UnsafeView",true,true},{"BadWrite",false,false},{"BadCall",false,false},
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
   if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private lexical observation emitted an application")}
   raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
   var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
   a:=report.ArchiveAdmission
   if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusRootObservation||a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment!=probe.fragment||
    a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different private lexical source admission")}
   focus:=a.DiagnosticCheckedSource.FocusedSourceCalls;ir:=focus.RootObservation
   if ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||ir.CutImplementationAuthority||ir.ExecutionAuthority{t.Fatal("different actual private lexical IR scope",ir)}
   if !probe.admit{
    if ir.Status!="refused"||ir.Failure==""||ir.ReadOnlyLexical!=nil||ir.Fragment!=nil{t.Fatal("unqualified lexical source gained authority",ir)}
    return
   }
   if !focus.CompleteRootCutCensus||len(focus.CutDeclarations)!=1||ir.Status!="local_ir_observed"||ir.ReadOnlyLexical==nil||ir.MutableFormal!=0||
    len(ir.InstructionRows)!=ir.Instructions||len(ir.ValueRows)!=ir.Values||len(ir.PlaceRows)!=ir.Places||len(ir.Terminators)!=ir.Blocks{t.Fatal("different actual independently verified lexical root",ir)}
   if strings.HasPrefix(probe.name,"Unsafe"){
    if ir.Fragment==nil||ir.Fragment.Receipt!=nil||!strings.Contains(ir.Fragment.Failure,"unproved private lexical string access bound"){t.Fatal("unsafe string access gained private rendering",ir.Fragment)};return
   }
   rc:=ir.ReadOnlyLexical
   if len(rc.GuardBlocks)!=4||len(rc.ReturnBlocks)!=2||len(rc.LocalSymbols)!=2||len(rc.StringIndexes)!=1||len(rc.StringViews)!=3||len(rc.ShortCircuit)!=4||len(rc.StockSourceSHA256)!=3{t.Fatal("different actual lexical geometry",rc)}
   if probe.fragment{
    if ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Receipt==nil||ir.Fragment.Receipt.ReadOnlyLexical==nil||len(ir.Fragment.Receipt.LexicalBounds)!=4{t.Fatal("actual bounded lexical source failed explicit private rendering",ir.Fragment)}
   }else if ir.Fragment!=nil{t.Fatal("unrequested lexical root fragment")}
  })
 }
}



// Ordinary checked source, lowered by the same production typed IR
// front end, independently exercises the private physical receipt.
func typedIRArchiveLexicalControlFrame(t *testing.T,src string)(*IRProgram,*IRFunction,*typedIRInstanceBindings,*typedIRArchiveFocusRootObservationPlan,func()(*typedIRArchiveReadOnlyLexicalReceipt,error)){
 t.Helper()
 dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 for name,data:=range map[string]string{"go.mod":"module example.test\n\ngo 1.26\n","main.go":src}{
  if e=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual ordinary lexical program",e)}
 binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="probe"{f=fn}}
 if f==nil{t.Fatal("missing actual lexical frame")}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{t.Fatal("missing checked source owner")}
 origin,ok:=pkg.Info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing actual source origin")}
 sig,ok:=origin.Type().(*types.Signature);if !ok{t.Fatal("missing actual source signature")}
 plan:=&typedIRArchiveFocusRootObservationPlan{root:&typedIRArchiveFocusDecl{owner:pkg,file:p.Files[f.File].AST,decl:f.Decl},
  calls:map[*ast.CallExpr]typedIRArchiveRootObservationCall{},targets:map[*types.Func]*typedIRArchiveFocusDecl{}}
 ast.Inspect(f.Body,func(n ast.Node)bool{
  call,ok:=n.(*ast.CallExpr);if !ok{return true};id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{t.Fatal("different neutral call")}
  row:=typedIRArchiveRootObservationCall{source:call}
  if fn,ok:=pkg.Info.Uses[id].(*types.Func);ok{row.origin=fn;plan.targets[fn]=nil}else if pkg.Info.Uses[id]!=types.Universe.Lookup("len"){t.Fatal("different checked builtin")}
  plan.calls[call]=row;return true
 })
 lexical,e:=typedIRArchiveCheckReadOnlyLexicalSource(plan,sig,nil);if e!=nil{t.Fatal("actual lexical source proof",e)}
 plan.readOnlyLexical=lexical
 prove:=func()(*typedIRArchiveReadOnlyLexicalReceipt,error){
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{points[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}}}}
  return typedIRArchiveVerifiedReadOnlyLexicalIR(p,f,lexical,pkg.Info,points)
 }
 return p,f,binding,plan,prove
}
func TestTypedIRArchiveReadOnlyLexicalPhysicalControls(t *testing.T){
 src:="package main\nfunc cut(id uint32)bool{return id!=0}\nfunc probe(id uint32,a,b string)bool{if a==\"\"||!cut(id){return false};if a[0]!='/'{a=a[:len(b)]};a=a+\"x\";a=a+\"y\";return a==b}\nfunc main(){_=probe(1,\"abc\",\"x\")}\n"
 p,f,binding,plan,prove:=typedIRArchiveLexicalControlFrame(t,src)
 actual,e:=prove();if e!=nil||actual==nil||len(actual.StringIndexes)!=1||len(actual.StringViews)!=1||len(actual.ShortCircuit)!=1||len(actual.GuardBlocks)!=2{t.Fatal("actual lexical typed source/physical proof",actual,e)}
 replace:=func(label string,apply,restore func()){
  t.Helper();apply();ordinary:=verifyTypedIR(p);_,refused:=prove();restore()
  if ordinary!=nil||refused==nil{t.Fatal("different verifier-valid copied lexical refusal",label,ordinary,refused)}
 }
 index:=actual.StringIndexes[0];i:=f.Blocks[index.Block].Instrs[index.Instruction];pl:=f.Places[i.Places[0]]
 var sample *IRPlace
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==pl.Base&&len(op.Places)==1{sample=&f.Places[op.Places[0]]}
 }}
 if sample==nil||sample.Symbol!=f.Params[1]||p.Symbols[f.Params[1]].Type!=p.Symbols[f.Params[2]].Type{t.Fatal("missing same-type actual indexed base sample")}
 oldSample:=*sample
 replace("copied same-type index base",func(){sample.Symbol=f.Params[2]},func(){*sample=oldSample})
 view:=actual.StringViews[0];op:=&f.Blocks[view.Block].Instrs[view.Instruction];oldView:=*op
 if oldView.BoundMask!=2{t.Fatal("different actual view bound role")}
 replace("copied slice bound role",func(){op.BoundMask=1},func(){*op=oldView})
 guard:=&f.Blocks[actual.GuardBlocks[0].Block].Term;oldGuard:=*guard
 replace("copied branch successors",func(){guard.Targets=append([]IRBlockID{},oldGuard.Targets...);guard.Targets[0],guard.Targets[1]=guard.Targets[1],guard.Targets[0]},func(){*guard=oldGuard})
 // The temporary's synthetic zero has exact checked result metadata,
 // even when the ordinary verifier only sees a valid type ID/SSA row.
 logical:=actual.ShortCircuit[0];slot:=actual.LogicalTemps[0]
 var zeroOp *IRInstr
 for j:=range f.Blocks[logical.Block].Instrs{op:=&f.Blocks[logical.Block].Instrs[j]
  if op.Op==IRZero&&op.Span==p.Symbols[slot].Span{
   if zeroOp!=nil{t.Fatal("duplicate actual logical zero")};zeroOp=op
  }
 }
 if zeroOp==nil||len(zeroOp.Results)!=1||zeroOp.Type!=p.Symbols[slot].Type||zeroOp.Type==p.Symbols[f.Params[1]].Type{
  t.Fatal("different actual logical zero metadata and alternate string type")
 }
 zeroRow:=&f.Values[zeroOp.Results[0]]
 if zeroRow.Type!=zeroOp.Type||zeroRow.Span!=zeroOp.Span||zeroRow.Span==f.Values[index.Value].Span{t.Fatal("different exact logical zero source metadata")}
 metadata:=func(label string,apply,restore func()){
  t.Helper();apply();ordinary:=verifyTypedIR(p);_,refused:=prove();restore()
  if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact source lexical guard condition/true-false edges"){
   t.Fatal("different verifier-valid copied logical zero metadata refusal",label,ordinary,refused)
  }
 }
 oldZero:=zeroOp.Type
 metadata("logical zero op type",func(){zeroOp.Type=p.Symbols[f.Params[1]].Type},func(){zeroOp.Type=oldZero})
 oldZeroSpan:=zeroRow.Span
 metadata("logical zero result span",func(){zeroRow.Span=f.Values[index.Value].Span},func(){zeroRow.Span=oldZeroSpan})
 // Copy two complete, independently SSA-valid sequential mutable
 // statement groups; same source storage but reversed effects.
 var assignments []*ast.AssignStmt
 for _,stmt:=range f.Body.List{if a,ok:=stmt.(*ast.AssignStmt);ok{assignments=append(assignments,a)}}
 if len(assignments)!=2{t.Fatal("different actual mutable sibling source")}
 firstSpan,lastSpan:=p.SpanNode(assignments[0]),p.SpanNode(assignments[1])
 var statementBlock *IRBlock
 start,mid,end:=-1,-1,-1
 inside:=func(sp,other IRSpan)bool{return other.File==sp.File&&other.Start>=sp.Start&&other.End<=sp.End&&other.End>other.Start}
 for j:=1;j<len(f.Blocks);j++{b:=&f.Blocks[j];for k,op:=range b.Instrs{
  if inside(firstSpan,op.Span){
   if statementBlock==nil{statementBlock=b;start=k}
   if statementBlock!=b||mid!=-1{t.Fatal("different first physical mutable group")}
  }else if inside(lastSpan,op.Span){
   if statementBlock!=b||start<0{t.Fatal("different second physical mutable group")}
   if mid<0{mid=k};end=k+1
  }
 }}
 if statementBlock==nil||start<0||mid<=start||end<=mid{t.Fatal("missing two actual physical mutable statement groups")}
 original:=append([]IRInstr(nil),statementBlock.Instrs...)
 copied:=append([]IRInstr(nil),original[:start]...)
 copied=append(copied,original[mid:end]...);copied=append(copied,original[start:mid]...);copied=append(copied,original[end:]...)
 statementBlock.Instrs=copied
 ordinary:=verifyTypedIR(p);_,refused:=prove();statementBlock.Instrs=original
 if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact lexical sibling statement execution chronology"){t.Fatal("different verifier-valid copied reordered mutable groups refusal",ordinary,refused)}
 if verifyTypedIR(p)!=nil{t.Fatal("restored ordinary checked source")}
 if final,e:=prove();e!=nil||final==nil{t.Fatal("restored actual lexical proof",final,e)}
 frag,e:=typedIREmitFocusedRootObservationFragment(nil,nil,nil,nil,p,binding,f,plan,nil,nil,nil,nil,&typedIRArchiveFocusBudget{})
 if frag!=nil||e==nil||!strings.Contains(e.Error(),"different exact receiverless report-only private root"){t.Fatal("direct private emitter gained lexical authority",frag,e)}
}


// Distinct actual checked source: mutable if initializer and two
// nested direct calls whose final arithmetic producers stay ordered.
func TestTypedIRArchiveReadOnlyLexicalEffectChronology(t *testing.T){
 src:="package main\nfunc left(s string)int{return len(s)}\nfunc right(s string)int{return len(s)}\nfunc probe(a,b string)bool{if a=a+\"x\";a!=\"\"{a=a+\"y\"};return (left(a)+1)==(right(b)+1)}\nfunc main(){_=probe(\"abc\",\"xyz\")}\n"
 p,f,_,_,prove:=typedIRArchiveLexicalControlFrame(t,src)
 actual,e:=prove();if e!=nil||actual==nil||len(actual.GuardBlocks)!=1||actual.LocalWrites!=2{t.Fatal("actual lexical initializer/call source proof",actual,e)}
 if len(f.Body.List)!=2{t.Fatal("different actual checked effect source")}
 guard,ok:=f.Body.List[0].(*ast.IfStmt);if !ok{t.Fatal("different actual checked initializer guard")}
 cond,ok:=guard.Cond.(*ast.BinaryExpr);if !ok{t.Fatal("different actual checked condition")}
 initSpan,loadSpan:=p.SpanNode(guard.Init),p.SpanNode(cond.X)
 var initBlock *IRBlock;store,load:=-1,-1
 for n:=1;n<len(f.Blocks);n++{b:=&f.Blocks[n];for j,op:=range b.Instrs{
  if op.Op==IRStore&&op.Span==initSpan{
   if initBlock!=nil{t.Fatal("duplicate checked initializer store")}
   initBlock=b;store=j
  }
  if op.Op==IRLoad&&op.Span==loadSpan{
   if initBlock!=b||load!=-1{t.Fatal("different actual initializer condition block")}
   load=j
  }
 }}
 if initBlock==nil||store<0||load<=store{t.Fatal("missing actual initializer-before-condition operation")}
 original:=append([]IRInstr(nil),initBlock.Instrs...)
 copied:=append([]IRInstr(nil),original[:store]...)
 copied=append(copied,original[load]);copied=append(copied,original[store:load]...);copied=append(copied,original[load+1:]...)
 initBlock.Instrs=copied
 ordinary:=verifyTypedIR(p);_,refused:=prove();initBlock.Instrs=original
 if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact lexical initializer-before-condition chronology"){
  t.Fatal("different verifier-valid copied initializer/condition ordering refusal",ordinary,refused)
 }
 ret,ok:=f.Body.List[1].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{t.Fatal("different actual checked nested call return")}
 equal,ok:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr);if !ok{t.Fatal("different actual checked comparison")}
 l,r:=ast.Unparen(equal.X).(*ast.BinaryExpr),ast.Unparen(equal.Y).(*ast.BinaryExpr)
 leftSpan,rightSpan:=p.SpanNode(l.X),p.SpanNode(r.X)
 var callBlock *IRBlock;leftCall,rightCall:=-1,-1
 for n:=1;n<len(f.Blocks);n++{b:=&f.Blocks[n];for j,op:=range b.Instrs{
  if op.Op==IRCall&&op.Span==leftSpan{if callBlock!=nil{t.Fatal("duplicate checked left call")};callBlock=b;leftCall=j}
  if op.Op==IRCall&&op.Span==rightSpan{if callBlock!=b||rightCall!=-1{t.Fatal("different actual sibling call block")};rightCall=j}
 }}
 if callBlock==nil||leftCall<0||rightCall<=leftCall+1{t.Fatal("missing actual sequential nested calls")}
 original=append([]IRInstr(nil),callBlock.Instrs...)
 right:=original[rightCall];arg:=original[rightCall-1]
 if len(right.Inputs)!=1||arg.Op!=IRLoad||len(arg.Results)!=1||arg.Results[0]!=right.Inputs[0]{t.Fatal("different complete sampled right call group")}
 leftAdd,rightAdd:=-1,-1
 for j,op:=range original{if op.Op==IRBinary&&op.Span==p.SpanNode(l){leftAdd=j};if op.Op==IRBinary&&op.Span==p.SpanNode(r){rightAdd=j}}
 if leftAdd<=leftCall||rightCall-1<=leftAdd||rightAdd<=rightCall{t.Fatal("different actual final operand addition order")}
 copied=append([]IRInstr(nil),original[:leftCall]...)
 copied=append(copied,original[rightCall-1:rightCall+1]...)
 copied=append(copied,original[leftCall:rightCall-1]...);copied=append(copied,original[rightCall+1:]...)
 callBlock.Instrs=copied
 ordinary=verifyTypedIR(p);_,refused=prove();callBlock.Instrs=original
 if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact lexical sibling nested effect execution chronology"){
  t.Fatal("different verifier-valid copied nested call order refusal",ordinary,refused)
 }
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual lexical effect source")}
 if final,e:=prove();e!=nil||final==nil{t.Fatal("restored exact lexical effect chronology",e)}
}


// A nested true arm cannot borrow the enclosing if's source span and
// destination to skip a later sibling mutation. The actual copied IR
// remains ordinary verifier-valid, with the sibling still reachable
// through the inner false arm, but loses its source-owned predecessor.
func TestTypedIRArchiveReadOnlyLexicalContinuationOrigins(t *testing.T){
 src:="package main\nfunc cut(id uint32)bool{return id!=0}\nfunc probe(id uint32,a string)bool{if cut(id){if a==\"x\"{a=a+\"y\"};a=a+\"z\"};return a==\"xyz\"}\nfunc main(){_=probe(1,\"x\")}\n"
 p,f,_,_,prove:=typedIRArchiveLexicalControlFrame(t,src)
 actual,e:=prove();if e!=nil||actual==nil||len(actual.GuardBlocks)!=2||actual.LocalWrites!=2{t.Fatal("actual original nested lexical continuation proof",actual,e)}
 outer,inner:=actual.GuardBlocks[0],actual.GuardBlocks[1]
 sourceOuter,ok:=f.Body.List[0].(*ast.IfStmt);if !ok||len(sourceOuter.Body.List)!=2{t.Fatal("different checked outer source arm")}
 sourceInner,ok:=sourceOuter.Body.List[0].(*ast.IfStmt);if !ok||len(sourceInner.Body.List)!=1{t.Fatal("different checked inner source arm")}
 sibling,ok:=sourceOuter.Body.List[1].(*ast.AssignStmt);if !ok{t.Fatal("different later checked mutable sibling")}
 target:=&f.Blocks[inner.True].Term;original:=*target
 if original.Kind!=IRJump||len(original.Targets)!=1||original.Targets[0]!=inner.Join||original.Span!=p.SpanNode(sourceInner)||outer.Join==inner.Join{
  t.Fatal("different exact original inner true continuation")
 }
 // The sibling's actual store is in the inner join, still reached via
 // its unchanged false arm. The copied true arm skips it.
 siblingStore:=false
 for _,op:=range f.Blocks[inner.Join].Instrs{if op.Op==IRStore&&op.Span==p.SpanNode(sibling){siblingStore=true}}
 if !siblingStore{t.Fatal("missing exact later mutable sibling store")}
 falseTerm:=f.Blocks[inner.False].Term
 if falseTerm.Kind!=IRJump||len(falseTerm.Targets)!=1||falseTerm.Targets[0]!=inner.Join||falseTerm.Span!=p.SpanNode(sourceInner){
  t.Fatal("different unchanged false continuation")
 }
 target.Targets=[]IRBlockID{outer.Join};target.Span=p.SpanNode(sourceOuter)
 ordinary:=verifyTypedIR(p);_,refused:=prove();*target=original
 if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact lexical source continuation jump origins"){
  t.Fatal("different verifier-valid copied nested-arm continuation refusal",ordinary,refused)
 }
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual checked lexical continuation")}
 if final,e:=prove();e!=nil||final==nil{t.Fatal("restored exact nested source continuation proof",e)}
}


// A later operand's call cannot be hoisted before an earlier binary
// logical operation (and its possibly faulting byte index), even if
// the final operand producers remain in their checked lexical order.
func TestTypedIRArchiveReadOnlyLexicalShortCircuitEffects(t *testing.T){
 src:="package main\nfunc helper(s string)bool{return len(s)>0}\nfunc probe(a,b string)bool{return (a!=\"\"&&b[0]!=0)==(helper(b)==false)}\nfunc main(){_=probe(\"a\",\"b\")}\n"
 p,f,_,_,prove:=typedIRArchiveLexicalControlFrame(t,src)
 actual,e:=prove();if e!=nil||actual==nil||len(actual.ShortCircuit)!=1||len(actual.StringIndexes)!=1||len(actual.LogicalTemps)!=1{
  t.Fatal("actual lexical short-circuit source and later effect proof",actual,e)
 }
 logical:=actual.ShortCircuit[0];slot:=actual.LogicalTemps[0]
 branch,join:=&f.Blocks[logical.Block],&f.Blocks[logical.Join]
 if branch.Term.Kind!=IRBranch{t.Fatal("different actual earlier logical branch")}
 ret,ok:=f.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{t.Fatal("different actual checked effect return")}
 equal,ok:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr);if !ok{t.Fatal("different checked outer operands")}
 right,ok:=ast.Unparen(equal.Y).(*ast.BinaryExpr);if !ok{t.Fatal("different checked later operand")}
 callSpan,rightSpan:=p.SpanNode(right.X),p.SpanNode(right)
 callAt,leftAt,rightAt:=-1,-1,-1
 for j,op:=range join.Instrs{
  if op.Op==IRCall&&op.Span==callSpan{if callAt!=-1{t.Fatal("duplicate actual later call")};callAt=j}
  if op.Op==IRLoad&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==slot{if leftAt!=-1{t.Fatal("duplicate actual logical join sample")};leftAt=j}
  if op.Op==IRBinary&&op.Span==rightSpan{rightAt=j}
 }
 if callAt<=0||leftAt<0||leftAt>=callAt-1||rightAt<=callAt{t.Fatal("different actual earlier logical completion and later operand producers")}
 oldJoin:=append([]IRInstr(nil),join.Instrs...);oldBranch:=append([]IRInstr(nil),branch.Instrs...)
 call,arg:=oldJoin[callAt],oldJoin[callAt-1]
 if len(call.Inputs)!=1||arg.Op!=IRLoad||len(arg.Results)!=1||arg.Results[0]!=call.Inputs[0]||
  len(arg.Places)!=1||f.Places[arg.Places[0]].Symbol!=f.Params[1]{t.Fatal("different actual later sampled call argument")}
 // Move just the sampled right argument and its call to the earlier
 // logical predecessor; the later comparison still follows the joined
 // left logical sample, so merely ordering the final SSA producers fails.
 branch.Instrs=append(append([]IRInstr(nil),oldBranch...),oldJoin[callAt-1:callAt+1]...)
 join.Instrs=append(append([]IRInstr(nil),oldJoin[:callAt-1]...),oldJoin[callAt+1:]...)
 ordinary:=verifyTypedIR(p);_,refused:=prove();branch.Instrs=oldBranch;join.Instrs=oldJoin
 if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact lexical sibling nested effect execution chronology"){
  t.Fatal("different verifier-valid copied short-circuit/later-call hoist refusal",ordinary,refused)
 }
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual checked short-circuit source")}
 if final,e:=prove();e!=nil||final==nil{t.Fatal("restored exact short-circuit effects",e)}
}
