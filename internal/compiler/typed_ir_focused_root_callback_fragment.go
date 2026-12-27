package compiler

import(
 "bytes"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "regexp"
 "slices"
 "strings"
)

// This receipt binds exactly the two locally verified ordinary frames.
// The cut remains a typed caller contract, not a generated implementation.
type typedIRFocusedRootCallbackFragmentReceipt struct{
 Schema string `json:"schema"`
 Root typedIRArchiveDiagnosticSourceDeclaration `json:"root"`
 PackageModule string `json:"package_module"`
 RootSymbol string `json:"root_symbol"`
 RootRust string `json:"root_rust"`
 RootSHA256 string `json:"root_sha256"`
 ClosureSymbol string `json:"closure_symbol"`
 ClosureRust string `json:"closure_rust"`
 ClosureSHA256 string `json:"closure_sha256"`
 TypesRust string `json:"types_rust"`
 TypesSHA256 string `json:"types_sha256"`
 TraitRust string `json:"trait_rust"`
 TraitSHA256 string `json:"trait_sha256"`
 Params []typedIRFocusedMethodFragmentABI `json:"params"`
 Results []typedIRFocusedMethodFragmentABI `json:"results"`
 Cut typedIRFocusedRootCutABI `json:"cut"`
 Callback typedIRArchiveRootCallbackReceipt `json:"callback"`
 Records []typedIRFocusedMethodFragmentRecord `json:"records"`
 HeapProfile string `json:"heap_profile"`
 HeapReceipt string `json:"heap_receipt"`
 HeapSHA256 string `json:"heap_sha256"`
 RuntimeSources []typedIRFocusedRootObservationRuntimeSource `json:"runtime_sources"`
 StartupAuthority bool `json:"startup_authority"`
 ApplicationAuthority bool `json:"application_authority"`
 CutImplementationAuthority bool `json:"cut_implementation_authority"`
 ExecutionAuthority bool `json:"execution_authority"`
}
type typedIRFocusedRootCallbackSite struct{
 instruction IRInstr
}
type typedIRFocusedRootCallbackFragment struct{
 p *IRProgram
 b *typedIRInstanceBindings
 root,child *IRFunction
 source *typedIRArchiveFocusRootCallbackPlan
 proof *typedIRArchiveRootObservationIRReport
 cut typedIRFocusedRootCutABI
 sites map[typedIRFocusedRootCutSite]typedIRFocusedRootCallbackSite
 seen map[typedIRFocusedRootCutSite]bool
}
func(c *typedIRFocusedRootCallbackFragment)matches(e irRustEmitter)bool{
 return c!=nil&&e.focusedRootCallback==c&&e.p==c.p&&e.fn==c.root&&e.interfaces==nil&&
  c.p!=nil&&c.b!=nil&&c.b.Program==c.p&&c.source!=nil&&c.source.matchesGraph(c.b.Graph,c.source.root)&&
  c.proof!=nil&&c.proof.Status=="local_callback_ir_observed"&&c.proof.RootCallback!=nil&&
  c.p.Entry==0&&len(c.p.InitPackages)==0&&len(c.p.Functions)==2&&c.p.Functions[0]==c.root&&c.p.Functions[1]==c.child&&
  c.p.Compiler.heapProfileName==heapMode&&c.p.Compiler.heapClasses!=""&&c.p.StockProfile==nil&&len(c.p.StockPaths)==0
}
func(c *typedIRFocusedRootCallbackFragment)instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 fail:=func()(string,bool,error){return "",true,fmt.Errorf("different exact private root callback render site")}
 if !c.matches(e){return fail()}
 key:=typedIRFocusedRootCutSite{e.block,e.instructionIndex};site,ok:=c.sites[key]
 if !ok{
  switch i.Op{case IRMethodRef,IRCall,IRMakeClosure,IRIsNil,IRFuncRef,IRCallInterface:return fail()}
  return "",false,nil
 }
 if c.seen[key]||!reflect.DeepEqual(i,site.instruction)||key.block==0||int(key.block)>=len(c.root.Blocks)||
  key.index<0||key.index>=len(c.root.Blocks[key.block].Instrs)||!reflect.DeepEqual(c.root.Blocks[key.block].Instrs[key.index],site.instruction){return fail()}
 var raw string;var handled bool;var err error
 switch i.Op{
 case IRMethodRef:raw,handled,err=typedIRRenderVerifiedCutBinding(e,i,c.cut,true)
 case IRCall:raw,handled,err=typedIRRenderVerifiedCutBinding(e,i,c.cut,false)
 case IRMakeClosure:raw,handled,err=e.callableInstruction(i)
 case IRIsNil:raw,handled,err=e.interfaceNilInstruction(i)
 default:return fail()
 }
 if err!=nil{return "",true,err};if !handled||raw==""{return fail()}
 c.seen[key]=true
 return raw,true,nil
}
func typedIRObserveFocusedRootCallbackFragment(l *typedIRLoader,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
 cutRefs map[string]*typedIRArchiveFocusDecl,p *IRProgram,b *typedIRInstanceBindings,result typedIRBodyDiagnosticResult,source *typedIRArchiveFocusRootCallbackPlan,
 proof *typedIRArchiveRootObservationIRReport,profile *typedIRStockProfile,mode string,budget *typedIRArchiveFocusBudget)(out *typedIRFocusedRootObservationFragmentObservation){
 fail:=func(reason string)*typedIRFocusedRootObservationFragmentObservation{return &typedIRFocusedRootObservationFragmentObservation{Status:"refused",Failure:reason}}
 defer func(){if recover()!=nil{out=fail("private checked callback fragment renderer interrupted")}}()
 receipt,err:=typedIREmitFocusedRootCallbackFragment(l,root,focus,cutRefs,p,b,result,source,proof,profile,mode,budget)
 if err!=nil{return fail(err.Error())}
 return &typedIRFocusedRootObservationFragmentObservation{Status:"fragment_rendered",Callback:receipt}
}
func typedIREmitFocusedRootCallbackFragment(l *typedIRLoader,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
 cutRefs map[string]*typedIRArchiveFocusDecl,p *IRProgram,b *typedIRInstanceBindings,result typedIRBodyDiagnosticResult,source *typedIRArchiveFocusRootCallbackPlan,
 proof *typedIRArchiveRootObservationIRReport,profile *typedIRStockProfile,mode string,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCallbackFragmentReceipt,error){
 fail:=func(reason string)(*typedIRFocusedRootCallbackFragmentReceipt,error){return nil,fmt.Errorf("unproved private callback fragment: %s",reason)}
 if l==nil||p==nil||p.Compiler!=l.c||b==nil||b.Program!=p||root==nil||source==nil||source.root!=root||!source.matchesGraph(b.Graph,root)||
  proof==nil||proof.Status!="local_callback_ir_observed"||proof.RootCallback==nil||proof.Fragment!=nil||
  proof.StartupExpanded||proof.EmissionAuthority||proof.ProviderAuthority||proof.CutImplementationAuthority||proof.ExecutionAuthority||
  focus==nil||!focus.RootObservationRequested||!focus.RootObservationFragmentRequested||profile==nil||mode!=heapMode||budget==nil||
  p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=2||len(result.frames)!=2||
  p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
  p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.StockProfile!=nil||len(p.StockPaths)!=0||p.IntBits!=64||
  p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{return fail("different exact disposable source/IR/heap scope")}
 frame,child:=result.frames[0],result.frames[1]
 rejoin:=func()error{
  if p.SourcePackage(frame.Package)!=root.owner||p.fileIDs[root.file]!=frame.File||p.Files[frame.File].AST!=root.file||
   !bytes.Equal(p.Files[frame.File].Source,root.raw.raw)||externalSHA(root.raw.raw)!=root.fileSHA||externalSHA(source.cut.raw.raw)!=source.cut.fileSHA{return fmt.Errorf("different exact original checked source")}
  fresh,e:=typedIRArchiveRootCallbackSource(l,root,focus,cutRefs,budget);if e!=nil{return e}
  if !reflect.DeepEqual(fresh,source){return fmt.Errorf("different checked source callback objects")}
  for _,f:=range result.frames{if e=typedIRFocusedLocalExtent(f);e!=nil{return e};if e=verifyTypedIRFunction(p,f);e!=nil{return e}}
  actual,e:=fresh.verifiedIR(p,b,result,budget);if e!=nil{return e}
  if !reflect.DeepEqual(actual,proof){return fmt.Errorf("different locally verified callback frames")}
  return nil
 }
 if err:=rejoin();err!=nil{return nil,err}
 environment:=map[string]string{"GOVERSION":profile.GoVersion,"GOOS":profile.GoOS,"GOARCH":profile.GoArch,"GOAMD64":profile.GoAMD64,
  "GOEXPERIMENT":profile.GoExperiment,"GOFLAGS":profile.GoFlags,"GOROOT":profile.GoRoot}
 classes,heap,flag,goRoot,err:=verifiedHeapProfileFromEnvironment(mode,environment)
 if err!=nil{return nil,err}
 if classes==""||len(heap)==0||len(heap)>16<<10||flag!=heapBuildFlag||goRoot!=profile.GoRoot{return fail("different actual authenticated heap source")}
 p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName=classes,goRoot,mode
 defer func(){p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName="","",""}()
 cap:=&typedIRFocusedRootCallbackFragment{p:p,b:b,root:frame,child:child,source:source,proof:proof,
  sites:map[typedIRFocusedRootCutSite]typedIRFocusedRootCallbackSite{},seen:map[typedIRFocusedRootCutSite]bool{}}
 emitter:=irRustEmitter{p:p,fn:frame,focusedRootCallback:cap}
 abi:=func(t types.Type)(typedIRFocusedMethodFragmentABI,error){
  for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,t){
   g,e:=budget.typeText(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e};r,e:=emitter.rustType(row.ID)
   return typedIRFocusedMethodFragmentABI{GoType:g,RustType:r},e
  }}
  return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing actual canonical callback ABI type")
 }
 cs:=source.cut.origin.Type().(*types.Signature)
 receiver,err:=abi(cs.Recv().Type());if err!=nil{return nil,err}
 param,err:=abi(cs.Params().At(0).Type());if err!=nil{return nil,err}
 returned,err:=abi(cs.Results().At(0).Type());if err!=nil{return nil,err}
 cutName:="cut_"+name(source.cut.origin.Name())+"_"+externalSHA([]byte(source.cut.row.ID))[:16]
 cap.cut=typedIRFocusedRootCutABI{Declaration:source.cut.row,Instance:proof.RootCallback.Instance,Symbol:0,RustName:cutName,
  Receiver:&receiver,Params:[]typedIRFocusedMethodFragmentABI{param},Results:[]typedIRFocusedMethodFragmentABI{returned},Calls:1,NeedsIndependentImplementation:true}
 if !strings.HasPrefix(receiver.RustType,"crate::go_memory::Ptr<")||!strings.HasPrefix(param.RustType,"crate::go_callable::Func<")||
  returned.GoType!="error"||returned.RustType!="crate::go_interface::InterfaceValue"{return fail("different checked method/callback cut ABI")}
 cap.cut.Symbol,err=b.FunctionSymbol(cap.cut.Instance);if err!=nil{return nil,err}
 // Authenticate the actual source error assignment and nil comparison;
 // this is the sole direct interface operation granted without planner.
 parents:=parentNodes(root.decl.Body);info:=root.owner.Info
 assign,ok:=parents[source.call].(*ast.AssignStmt)
 if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Rhs[0]!=source.call{return fail("exact sampled callback error assignment")}
 ident,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail("checked callback error object")}
 errorObj:=info.Defs[ident];if errorObj==nil||!types.Identical(errorObj.Type(),types.Universe.Lookup("error").Type()){return fail("checked canonical callback error")}
 var guard *ast.BinaryExpr;var guardIf *ast.IfStmt
 ast.Inspect(root.decl.Body,func(n ast.Node)bool{
  x,ok:=n.(*ast.IfStmt);if !ok{return true};c,ok:=ast.Unparen(x.Cond).(*ast.BinaryExpr);if !ok||c.Op!=token.NEQ{return true}
  a,aok:=ast.Unparen(c.X).(*ast.Ident);nilID,nok:=ast.Unparen(c.Y).(*ast.Ident)
  if aok&&nok&&info.Uses[a]==errorObj&&info.Uses[nilID]==types.Universe.Lookup("nil"){if guard!=nil{guardIf=nil;return false};guard=c;guardIf=x}
  return true
 })
 if guard==nil||guardIf==nil||guardIf.Else!=nil||len(guardIf.Body.List)!=1{return fail("one checked callback error guard")}
 ret,ok:=guardIf.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("callback error precisely forwarded")}
 rID,ok:=ast.Unparen(ret.Results[0]).(*ast.Ident);if !ok||info.Uses[rID]!=errorObj{return fail("different checked returned callback error")}
 type pt struct{block IRBlockID;index int;op IRInstr}
 defs:=map[IRValueID]pt{};counts:=map[IROp]int{};var invoke,check pt
 for _,block:=range frame.Blocks[1:]{for j,op:=range block.Instrs{
  for _,id:=range op.Results{defs[id]=pt{block.ID,j,op}}
  switch op.Op{case IRMethodRef,IRMakeClosure,IRCall,IRIsNil:
   counts[op.Op]++;if op.Op==IRCall{invoke=pt{block.ID,j,op}};if op.Op==IRIsNil{check=pt{block.ID,j,op}}
   cap.sites[typedIRFocusedRootCutSite{block.ID,j}]=typedIRFocusedRootCallbackSite{instruction:typedIRRecoverCopiedInstruction(op)}
  }
 }}
 if len(cap.sites)!=4||counts[IRMethodRef]!=1||counts[IRMakeClosure]!=1||counts[IRCall]!=1||counts[IRIsNil]!=1||
  check.block!=invoke.block||check.index<=invoke.index||check.op.Span!=p.SpanNode(guard)||check.op.Token!=token.NEQ||
  len(check.op.Inputs)!=1||len(check.op.Results)!=1||len(invoke.op.Results)!=1{return fail("exact physical sampled error guard and callback site roster")}
 loaded:=defs[check.op.Inputs[0]]
 if loaded.block!=check.block||loaded.index<=invoke.index||loaded.index>=check.index||loaded.op.Op!=IRLoad||len(loaded.op.Places)!=1||
  loaded.op.Span!=p.SpanNode(ast.Unparen(guard.X)){return fail("exact sampled callback result error load")}
 place:=frame.Places[loaded.op.Places[0]]
 if place.Kind!=IRPlaceSymbol||place.Symbol==0||p.Symbols[place.Symbol].Object!=errorObj{return fail("different actual local callback error slot")}
 stores:=0
 for _,op:=range frame.Blocks[invoke.block].Instrs[invoke.index+1:loaded.index]{
  if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&op.Inputs[0]==invoke.op.Results[0]{
   dest:=frame.Places[op.Places[0]];if dest.Kind!=IRPlaceSymbol||dest.Symbol!=place.Symbol{return fail("different sampled callback error store")};stores++
  }
 }
 term:=frame.Blocks[check.block].Term
 if stores!=1||term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=check.op.Results[0]||len(term.Targets)!=2{return fail("different actual checked callback error branch")}
 reachable:=func(start,target IRBlockID)bool{
  seen:=map[IRBlockID]bool{};work:=[]IRBlockID{start}
  for len(work)!=0{at:=work[len(work)-1];work=work[:len(work)-1];if at==0||int(at)>=len(frame.Blocks)||seen[at]{continue};if at==target{return true};seen[at]=true;work=append(work,frame.Blocks[at].Term.Targets...)}
  return false
 }
 badTerm:=frame.Blocks[term.Targets[0]].Term
 if badTerm.Kind!=IRReturn||badTerm.UseResultSlots||len(badTerm.Inputs)!=1{return fail("exact callback error return terminator")}
 badLoad:=defs[badTerm.Inputs[0]]
 if badLoad.block!=term.Targets[0]||badLoad.op.Op!=IRLoad||len(badLoad.op.Places)!=1||badLoad.op.Span!=p.SpanNode(rID)||
  frame.Places[badLoad.op.Places[0]].Kind!=IRPlaceSymbol||frame.Places[badLoad.op.Places[0]].Symbol!=place.Symbol{return fail("different actual forwarded callback error value")}

 // Independently rejoin the two projected result writes to their exact
 // checked captured-header expressions and sampled destination formal.
 type write struct{source *ast.AssignStmt; field *ast.SelectorExpr; input *ast.Ident; receiver *ast.Ident; selected *types.Selection; slot IRSymbolID}
 writes:=map[IRSpan]write{}
 ast.Inspect(root.decl.Body,func(node ast.Node)bool{
  stmt,ok:=node.(*ast.AssignStmt);if !ok||stmt.Pos()<guardIf.End()||stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1{return true}
  field,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.SelectorExpr);if !ok{return true}
  input,ok:=ast.Unparen(stmt.Rhs[0]).(*ast.Ident);if !ok{return true}
  base,ok:=ast.Unparen(field.X).(*ast.Ident);if !ok{return true}
  selected:=info.Selections[field];if selected==nil||selected.Kind()!=types.FieldVal||len(selected.Index())!=1{return true}
  for j,obj:=range source.captures{if info.Uses[input]==obj{
   writes[p.SpanNode(stmt)]=write{stmt,field,input,base,selected,proof.RootCallback.CaptureSlots[j]}
  }}
  return true
 })
 if len(writes)!=2{return fail("exact checked projected captured-header destination roster")}
 seenWrites:=map[IRSpan]bool{}
 for _,block:=range frame.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRStore{continue}
  for _,id:=range op.Places{
   pl:=frame.Places[id];if pl.Kind==IRPlaceSymbol{continue}
   row,ok:=writes[op.Span]
   if !ok||seenWrites[op.Span]||len(op.Places)!=1||len(op.Inputs)!=1||pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=row.selected.Index()[0]||
    pl.Span!=p.SpanNode(row.field)||pl.Parent==0||int(pl.Parent)>=len(frame.Places)||!reachable(term.Targets[1],block.ID)||reachable(term.Targets[0],block.ID){return fail("different physical projected captured-header result write")}
   deref:=frame.Places[pl.Parent];if deref.Kind!=IRPlaceDeref||deref.Base==0{return fail("different sampled destination formal dereference")}
   receiverLoad,inputLoad:=defs[deref.Base],defs[op.Inputs[0]]
   if receiverLoad.block!=block.ID||inputLoad.block!=block.ID||receiverLoad.index>=inputLoad.index||inputLoad.index>=j||
    receiverLoad.op.Op!=IRLoad||inputLoad.op.Op!=IRLoad||len(receiverLoad.op.Places)!=1||len(inputLoad.op.Places)!=1||
    receiverLoad.op.Span!=p.SpanNode(row.receiver)||inputLoad.op.Span!=p.SpanNode(row.input){return fail("different ordered destination and captured-header samples")}
   receiverPlace,inputPlace:=frame.Places[receiverLoad.op.Places[0]],frame.Places[inputLoad.op.Places[0]]
   if receiverPlace.Kind!=IRPlaceSymbol||!slices.Contains(frame.Params,receiverPlace.Symbol)||p.Symbols[receiverPlace.Symbol].Object!=info.Uses[row.receiver]||
    inputPlace.Kind!=IRPlaceSymbol||inputPlace.Symbol!=row.slot||!types.Identical(p.Types[inputPlace.Type].Go,row.selected.Obj().Type()){return fail("different original captured-header root field storage")}
   seenWrites[op.Span]=true
  }
 }}
 if len(seenWrites)!=len(writes){return fail("complete physical projected result write roster")}
 records,typesRust,err:=typedIRRenderFocusedNominalRecords(emitter,p,budget);if err!=nil{return nil,err}
 params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
 for _,id:=range frame.Params{x,e:=abi(p.Types[p.Symbols[id].Type].Go);if e!=nil{return nil,e};params=append(params,x)}
 for _,id:=range frame.Results{x,e:=abi(p.Types[p.Symbols[id].Type].Go);if e!=nil{return nil,e};results=append(results,x)}
 if len(results)!=1||results[0]!=returned{return fail("different checked root canonical error ABI")}
 trait:="pub trait RootCuts: 'static {\n    fn "+cutName+"(receiver: "+receiver.RustType+", arg0: "+param.RustType+") -> "+returned.RustType+";\n}\n"
 typeCount:=len(p.Types);rootSymbol,childSymbol:=emitter.unqualified(frame.Symbol),emitter.unqualified(child.Symbol)
 rootRust,err:=emitter.function(frame);if err!=nil{return nil,err}
 childEmitter:=irRustEmitter{p:p,fn:child}
 childRust,err:=childEmitter.function(child);if err!=nil{return nil,err}
 if len(cap.seen)!=4||len(p.Types)!=typeCount||len(rootRust)==0||len(childRust)==0||len(rootRust)+len(childRust)>256<<10||
  !strings.HasPrefix(rootRust,"pub fn "+rootSymbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||!strings.HasPrefix(childRust,"pub fn "+childSymbol+"("){return fail("exact complete ordinary two-frame renderer")}
 module:=emitter.packageName(frame.Package)
 code,err:=typedIRRustCodeOnly(rootRust+"\n"+childRust+"\n"+typesRust+"\n"+trait);if err!=nil{return nil,err}
 if strings.Count(code,"Cut::"+cutName+"(")!=1||strings.Count(code,"crate::"+module+"::"+childSymbol+"(")!=1||
  strings.Count(code,".is_nil()")!=1||strings.Count(code,".append_values(")!=2{return fail("different actual complete callable, error and append marker census")}
 required:=map[string]bool{};primitive:=false
 for _,row:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code,-1){
  switch row[1]{case "go_memory","go_memory_types","go_callable","go_interface","go_root_observation_abi",module:required[row[1]]=true
  case "typed_ir_runtime":primitive=true
  default:return fail("unexpected private renderer module "+row[1])
  }
 }
 for _,name:=range []string{"go_memory","go_memory_types","go_callable","go_interface","go_root_observation_abi",module}{if !required[name]{return fail("missing exact actual runtime or callback module "+name)}}
 fmtRuntime,err:=typedIRFmtRuntimeAssets(l.c);if err!=nil{return nil,err}
 assets:=[]struct{path string;raw []byte}{{"go_memory.rs",[]byte(genericMemoryRuntime)},{"go_callable.rs",typedIRCallableRuntime()},
  {"go_interface.rs",typedIRInterfaceRuntime},{"go_interface_std.rs",typedIRInterfaceStdRuntime},{"go_fmt_scalar.rs",fmtRuntime}}
 if primitive{assets=append(assets,struct{path string;raw []byte}{"typed_ir_runtime.rs",[]byte(typedIRRustRuntime)})}
 runtime:=[]typedIRFocusedRootObservationRuntimeSource{}
 for _,asset:=range assets{h:=externalSHA(asset.raw);if err=budget.spendReceipt(1,asset.path,h,string(asset.raw));err!=nil{return nil,err}
  runtime=append(runtime,typedIRFocusedRootObservationRuntimeSource{Path:asset.path,SHA256:h,Source:string(asset.raw)})}
 again,heapAgain,flagAgain,rootAgain,err:=verifiedHeapProfileFromEnvironment(mode,environment)
 if err!=nil||again!=classes||!bytes.Equal(heapAgain,heap)||flagAgain!=flag||rootAgain!=goRoot{return fail("different final actual authenticated heap source")}
 if err=rejoin();err!=nil{return nil,err}
 if err=budget.spendReceipt(0,rootRust,childRust,typesRust,trait,string(heap),module,rootSymbol,childSymbol);err!=nil{return nil,err}
 return &typedIRFocusedRootCallbackFragmentReceipt{Schema:"go2rust-focused-root-callback-fragment/v1",Root:root.row,PackageModule:module,
  RootSymbol:rootSymbol,RootRust:rootRust,RootSHA256:externalSHA([]byte(rootRust)),ClosureSymbol:childSymbol,ClosureRust:childRust,ClosureSHA256:externalSHA([]byte(childRust)),
  TypesRust:typesRust,TypesSHA256:externalSHA([]byte(typesRust)),TraitRust:trait,TraitSHA256:externalSHA([]byte(trait)),Params:params,Results:results,Cut:cap.cut,
  Callback:*proof.RootCallback,Records:records,HeapProfile:mode,HeapReceipt:string(heap),HeapSHA256:externalSHA(heap),RuntimeSources:runtime},nil
}
