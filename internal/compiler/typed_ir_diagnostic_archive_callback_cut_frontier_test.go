package compiler

import (
 "encoding/json"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "testing"
)

// Separate actual source-only frontier: a complete private immediate source
// cut retains the literal and nested append site ancestry; the bounded private
// callback observation checks both actual frames without rendering them. The identical declaration text
// also traverses the ordinary checked lowering route, establishing the real
// concrete callback method, literal instance, capture cells and append/store
// producers without granting their private-cut emission or execution.
func TestTypedIRArchiveCapturedCallbackCutSourceFrontier(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
 archiveTestProfile(t)
 const declarations=`
type Value struct{ID uint32; Offset uint64}
type Walker struct{Values []Value}
type State struct{Items []Value; IDs []uint32}
func (w *Walker) Each(fn func(Value) error)error{
 for _,v:=range w.Values{
   if err:=fn(v);err!=nil{return err}
 }
 return nil
}
func Gather(w Walker,dst *State) error{
 var items []Value
 var ids []uint32
 err:=w.Each(func(v Value) error{
   if v.ID==0{return nil}
   items=append(items,v)
   ids=append(ids,v.ID)
   return nil
 })
 if err!=nil{return err}
 dst.Items=items
 dst.IDs=ids
 return nil
}
`
 app:=archiveTestMakeFixture(t,archiveTestVariation{
  base:"package base\n"+declarations,
  middle:"package middle\nimport \"example.test/base\"\nfunc Value(){var state base.State;_ = base.Gather(base.Walker{},&state)}\n",
  main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
 })
 rootID:="go.func/v1:example.test/base#Gather"
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
  "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
  "--archive-admission-focus",rootID,"--archive-admission-focus-root-observation"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0
 func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
 if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in stop: %d %s",got,raw)}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("callback source frontier emitted a project")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport
 if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||a.DiagnosticFocus!=rootID||
  !a.DiagnosticFocusRootObservation||a.DiagnosticFocusCutsOnly||a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment||
  !a.DiagnosticFocusCutsOnlyStop||a.DiagnosticLocalBody||a.DiagnosticLocalFragment||report.NormalFailure!=reject||
  report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.Emission!=nil{t.Fatal("different private source-only frontier stage")}
 checked:=a.DiagnosticCheckedSource
 if checked==nil||!checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{t.Fatal("missing independently checked source focus")}
 focus:=checked.FocusedSourceCalls
 if !focus.RootCutsOnly||focus.Complete||!focus.CompleteRootCutCensus||len(focus.Bodies)!=1||len(focus.Sites)!=3||len(focus.CutDeclarations)!=1||
  !focus.RootObservationRequested||focus.RootObservationFragmentRequested||focus.LocalBody!=nil||focus.RootCutLocalIR!=nil{t.Fatal("different private immediate captured callback source roster")}
 cut:=focus.CutDeclarations[0]
 if cut.ID!="go.method/v1:example.test/base#Walker.Each"||cut.Signature!="func(fn func(example.test/base.Value) error) error"{t.Fatal("different actual caller-owned method callback ABI",cut)}
 outer:=focus.Sites[0]
 if outer.Site.Kind!="direct_method"||outer.Site.Target!=cut.ID||outer.Site.ClosureDepth!=0||outer.Boundary!="explicit_root_cut"||
  outer.Site.Receiver!="example.test/base.Walker"||!slices.Equal(outer.Site.Selection,[]int{0})||outer.Site.Indirect{t.Fatal("different actual bound caller-owned method source",outer)}
 for _,edge:=range focus.Sites[1:]{if edge.Site.Kind!="builtin"||edge.Site.Name!="append"||edge.Site.ClosureDepth!=1||edge.Boundary!="nested_closure"{t.Fatal("different nested callback source operation",edge)}}
 ir:=focus.RootObservation
 if ir==nil||ir.Status!="local_callback_ir_observed"||ir.Failure!=""||ir.Fragment!=nil||ir.RootCallback==nil||
  ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||ir.CutImplementationAuthority||ir.ExecutionAuthority{t.Fatalf("different exact private callback source-only receipt: %+v",ir)}
 if cb:=ir.RootCallback;cb.Cut!=cut||cb.Instance==0||cb.Closure==0||cb.RootSymbol==0||cb.ClosureSymbol==0||cb.RootSymbol==cb.ClosureSymbol||
  cb.RootOperations==0||cb.ClosureOperations==0||cb.SourceTerminals!=1||len(cb.CaptureSlots)!=2||cb.CaptureSlots[0]==cb.CaptureSlots[1]||len(cb.AppendValues)!=2||cb.AppendValues[0]==cb.AppendValues[1]{t.Fatalf("different actual private callback frame/slots: %+v",cb)}


 // Independent adjacent source and explicit fragment requests. The
 // escape-like local alias is legal Go but is outside the exact cut contract.
 for _,tc:=range []struct{name,body string; fragment bool; reason string}{
  {"fragment",declarations,true,"focused root callback is source-only; no fragment authority"},
  {"aliased_callback",strings.Replace(declarations,"for _,v:=range w.Values{","saved:=fn; _=saved; for _,v:=range w.Values{",1),false,"focused root callback source: exact synchronous nonescaping guarded callback formal uses"},
 }{
  fixture:=archiveTestMakeFixture(t,archiveTestVariation{base:"package base\n"+tc.body,
   middle:"package middle\nimport \"example.test/base\"\nfunc Value(){var state base.State;_ = base.Gather(base.Walker{},&state)}\n",
   main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
  where:=filepath.Join(work,tc.name);if e=os.Mkdir(where,0700);e!=nil{t.Fatal(e)}
  dst,proof:=filepath.Join(where,"generated"),filepath.Join(where,"proof.json")
  os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",fixture,"--package",".","--tests","omit","--postprocess","none","--out",dst,
   "--diagnostics",proof,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only","--archive-admission-focus",rootID,"--archive-admission-focus-root-observation"}
  if tc.fragment{os.Args=append(os.Args,"--archive-admission-focus-cut-fragment")}
  lf,err:=os.Create(filepath.Join(where,"stderr"));if err!=nil{t.Fatal(err)}
  func(){os.Stderr=lf;defer func(){os.Stderr=oldStderr}();got=Run()}()
  if err=lf.Close();err!=nil{t.Fatal(err)}
  if got!=2{t.Fatal("unexpected adjacent source report result",tc.name,got)}
  if _,err=os.Lstat(dst);!os.IsNotExist(err){t.Fatal("adjacent callback emitted project",tc.name)}
  raw,err:=os.ReadFile(proof);if err!=nil{t.Fatal(err)}
  var adjacent typedIRDiagnosticReport;if err=json.Unmarshal(raw,&adjacent);err!=nil{t.Fatal(err)}
  ad:=adjacent.ArchiveAdmission
  if ad==nil||ad.TypecheckStarted||ad.DiagnosticCheckedSource==nil||ad.DiagnosticCheckedSource.FocusedSourceCalls==nil||
   adjacent.GraphState!="not_built"||adjacent.Emission!=nil||len(adjacent.Functions)!=0{t.Fatal("different adjacent source-only boundary",tc.name)}
  refused:=ad.DiagnosticCheckedSource.FocusedSourceCalls.RootObservation
  if refused==nil||refused.Status!="refused"||refused.Failure!=tc.reason||refused.RootCallback!=nil||refused.Fragment!=nil{t.Fatalf("different %s callback refusal: %+v",tc.name,refused)}
 }
 os.Args=args

 ordinarySource:="package main\n"+declarations+"\nfunc main(){var state State;_ = Gather(Walker{Values:[]Value{{1,2}}},&state)}\n"
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,ordinarySource)
 if p==nil||b==nil||verifyTypedIR(p)!=nil{t.Fatal("ordinary checked graph not verified")}
 var root *IRFunction
 for _,f:=range p.Functions{if f!=nil&&f.Decl!=nil&&f.Decl.Name.Name=="Gather"{if root!=nil{t.Fatal("duplicate ordinary root")};root=f}}
 if root==nil||root.Body!=root.Decl.Body||len(root.Params)!=2{t.Fatal("different ordinary source root")}
 source:=p.SourcePackage(root.Package)
 local:=func(name string)IRSymbolID{
  var id IRSymbolID
  for _,slot:=range root.Locals{if object,ok:=p.Symbols[slot].Object.(*types.Var);ok&&object.Name()==name{if id!=0{t.Fatal("duplicate original local",name)};id=slot}}
  if id==0{t.Fatal("missing original local",name)};return id
 }
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};x:=f.Places[id]
  return x.ID==id&&x.Kind==IRPlaceSymbol&&x.Symbol==slot&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
 }
 items,ids:=local("items"),local("ids")
 if items==ids||source==nil||source.Info==nil||len(root.CapturedCells)!=2||!slices.Contains(root.CapturedCells,items)||!slices.Contains(root.CapturedCells,ids){t.Fatal("different actual two ordinary captured local cells")}
 var method,ctor,call IRInstr
 var blockID IRBlockID
 methodAt,ctorAt,callAt:=-1,-1,-1
 for _,block:=range root.Blocks[1:]{for j,op:=range block.Instrs{
  switch{
  case op.Op==IRMethodRef:
   if methodAt!=-1{t.Fatal("duplicate actual method ref")};method,methodAt,blockID=op,j,block.ID
  case op.Op==IRMakeClosure:
   if ctorAt!=-1||block.ID!=blockID{t.Fatal("different actual closure formation")};ctor,ctorAt=op,j
  case op.Op==IRCall&&op.Callee!=0:
   if callAt!=-1||block.ID!=blockID{t.Fatal("different actual method call")};call,callAt=op,j
  }
 }}
 if methodAt<0||ctorAt<=methodAt||callAt<=ctorAt||len(method.Inputs)!=1||len(method.Results)!=1||len(ctor.Inputs)!=0||len(ctor.Places)!=2||
  len(ctor.Results)!=1||len(call.Inputs)!=1||call.Inputs[0]!=ctor.Results[0]||call.Callee!=method.Results[0]||len(call.Results)!=1{t.Fatal("different actual ordinary sampled callable/closure/argument order")}
 var checkedCall *ast.CallExpr
 ast.Inspect(root.Body,func(node ast.Node)bool{if expr,ok:=node.(*ast.CallExpr);ok&&p.SpanNode(expr)==call.Span{checkedCall=expr};return true})
 if checkedCall==nil||len(checkedCall.Args)!=1{t.Fatal("missing actual original call syntax")}
 sel,ok:=ast.Unparen(checkedCall.Fun).(*ast.SelectorExpr)
 literal,yes:=ast.Unparen(checkedCall.Args[0]).(*ast.FuncLit)
 if !ok||!yes{t.Fatal("different actual original method/literal")}
 ref,rok:=b.Graph.Resolve(root.Instance,sel);litRef,lok:=b.Graph.Resolve(root.Instance,literal)
 helper,target:=p.Function(method.Symbol),p.Function(ctor.Symbol)
 closure:=b.Graph.Closure(ctor.Closure)
 if !rok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Selection!=source.Info.Selections[sel]||ref.Instance!=method.Instance||
  helper==nil||helper.Decl==nil||helper.Decl.Name.Name!="Each"||helper.Receiver==0||helper.Instance!=ref.Instance||
  !lok||litRef.Kind!=typedIRClosureValue||litRef.Closure!=ctor.Closure||closure==nil||closure.Literal!=literal||
  closure.Instance!=root.Instance||closure.Parent!=0||closure.Range!=nil||closure.Package!=source||target==nil||target.Closure!=ctor.Closure||
  target.Body!=literal.Body||len(target.Params)!=1||len(target.Results)!=1||len(target.Captures)!=2||len(closure.Captures)!=2{t.Fatal("different actual ordinary concrete callback/callee graph")}
 sig:=directFamilySignature(p,target.Signature)
 valueObj:=source.Type.Scope().Lookup("Value");errorType:=types.Universe.Lookup("error").Type()
 if valueObj==nil||sig==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||
  !types.Identical(sig.Params().At(0).Type(),valueObj.Type())||!types.Identical(sig.Results().At(0).Type(),errorType)||
  !types.Identical(ref.Signature.Params().At(0).Type(),sig)||!types.Identical(ref.Signature.Results().At(0).Type(),errorType){t.Fatal("different exact ordinary checked callback ABI")}
 seen:=map[IRSymbolID]bool{}
 for j,slot:=range target.Captures{
  if (slot!=items&&slot!=ids)||seen[slot]||!whole(root,ctor.Places[j],slot)||p.Symbols[slot].Object!=closure.Captures[j].Var||
   !closure.Captures[j].SharedCell||closure.Captures[j].Owner!=root.Decl{t.Fatal("different actual source captured shared cell mapping")};seen[slot]=true
 }
 type producer struct{block IRBlockID;index int;op IRInstr}
 defs:=map[IRValueID]producer{}
 for _,block:=range target.Blocks[1:]{for j,op:=range block.Instrs{for _,v:=range op.Results{if _,dup:=defs[v];dup{t.Fatal("duplicate actual ordinary callback SSA")};defs[v]=producer{block.ID,j,op}}}}
 stores:=map[IRSymbolID]producer{}
 for _,block:=range target.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
  var slot IRSymbolID
  for _,candidate:=range []IRSymbolID{items,ids}{if whole(target,op.Places[0],candidate){slot=candidate}}
  if slot==0{continue}
  prod:=defs[op.Inputs[0]]
  if stores[slot].block!=0||prod.block!=block.ID||prod.index>=j||prod.op.Op!=IRAppend||prod.op.Spread||len(prod.op.Inputs)!=2||len(prod.op.Results)!=1{t.Fatal("different actual captured append store")}
  base,element:=defs[prod.op.Inputs[0]],defs[prod.op.Inputs[1]]
  if base.block!=prod.block||element.block!=prod.block||base.index>=element.index||element.index>=prod.index||
   base.op.Op!=IRLoad||len(base.op.Places)!=1||!whole(target,base.op.Places[0],slot)||element.op.Op!=IRLoad||len(element.op.Places)!=1{t.Fatal("different actual ordered captured append producers")}
  var ce *ast.CallExpr
  ast.Inspect(literal.Body,func(node ast.Node)bool{if c,ok:=node.(*ast.CallExpr);ok&&p.SpanNode(c)==prod.op.Span{ce=c};return true})
  if ce==nil||len(ce.Args)!=2{t.Fatal("missing actual checked append source")}
  builtin,bok:=ast.Unparen(ce.Fun).(*ast.Ident);baseID,bid:=ast.Unparen(ce.Args[0]).(*ast.Ident)
  if !bok||!bid||source.Info.Uses[builtin]!=types.Universe.Lookup("append")||source.Info.Uses[baseID]!=p.Symbols[slot].Object||
   p.SpanNode(baseID)!=base.op.Span{t.Fatal("different original checked append header identity")}
  paramObj:=p.Symbols[target.Params[0]].Object
  if slot==items{
   elementID,ok:=ast.Unparen(ce.Args[1]).(*ast.Ident)
   if !ok||source.Info.Uses[elementID]!=paramObj||p.SpanNode(elementID)!=element.op.Span||
    !whole(target,element.op.Places[0],target.Params[0]){t.Fatal("different record by-value append operand")}
  }
  if slot==ids{place:=target.Places[element.op.Places[0]]
   selector,ok:=ast.Unparen(ce.Args[1]).(*ast.SelectorExpr)
   if !ok{t.Fatal("missing checked source record field")}
   base,yes:=ast.Unparen(selector.X).(*ast.Ident);selected:=source.Info.Selections[selector]
   if !yes||source.Info.Uses[base]!=paramObj||selected==nil||selected.Kind()!=types.FieldVal||!slices.Equal(selected.Index(),[]int{0})||
    p.SpanNode(selector)!=element.op.Span||place.Kind!=IRPlaceField||len(place.Field)!=1||place.Field[0]!=0||
    !whole(target,place.Parent,target.Params[0]){t.Fatal("different checked record-ID field append operand")}
  }
  stores[slot]=producer{block.ID,j,op}
 }}
 if len(stores)!=2||stores[items].block!=stores[ids].block||stores[items].index>=stores[ids].index{t.Fatal("different actual ordered dual captured header writeback")}
 // The ordinary callee's exact callback formal must be sampled as a
 // callable and used in one synchronous source terminal in its loop.
 if len(helper.Params)!=1{t.Fatal("different checked ordinary callee callback formal")}
 formal:=helper.Params[0]
 count:=0
 for _,block:=range helper.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRCall||op.Callee==0{continue}
  count++
  if len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("different actual callback terminal arity")}
  loads:=0
  for _,before:=range block.Instrs[:j]{if before.Op==IRLoad&&len(before.Results)==1&&before.Results[0]==op.Callee&&len(before.Places)==1&&whole(helper,before.Places[0],formal){loads++}}
  if loads!=1{t.Fatal("different exact sampled ordinary formal callback terminal")}
  var actual *ast.CallExpr
  ast.Inspect(helper.Body,func(node ast.Node)bool{if c,ok:=node.(*ast.CallExpr);ok&&p.SpanNode(c)==op.Span{actual=c};return true})
  if actual==nil||len(actual.Args)!=1{t.Fatal("missing actual ordinary source callback terminal")}
  id,ok:=ast.Unparen(actual.Fun).(*ast.Ident)
  if !ok||source.Info.Uses[id]!=p.Symbols[formal].Object{t.Fatal("different exact ordinary source callback formal")}
 }}
 if count!=1{t.Fatal("different complete ordinary callback terminal count")}
 t.Log("actual private checked immediate method+two nested append source rows; private two-frame IR observed exact callback ancestry; separate verified ordinary graph actual bound method, closure, two captured shared cells and ordered append/store producers, one sampled synchronous formal terminal; no fragment or runtime")
}
