package compiler

import (
 "bytes"
 "fmt"
 "go/ast"
 "reflect"
 "regexp"
 "strings"
)

// A sealed scalar read is a caller-owned read of the exact same checked
// source object at this actual reached physical instruction. No value
// snapshot is stored at entry or shared across occurrences.
type typedIRFocusedRootObservationScalarSite struct{
 Read typedIRRootCutImportedScalarReceipt
 ABI typedIRFocusedRootCutScalarABI
}
func(c *typedIRFocusedRootObservationFragment)matchesScalar(e irRustEmitter)bool{
 return c!=nil&&c.p!=nil&&c.f!=nil&&c.b!=nil&&c.b.Program==c.p&&c.b.Graph!=nil&&e.p==c.p&&e.fn==c.f&&
  e.focusedRootObservation==c&&e.focusedRootCutFragment==nil&&e.interfaces==nil&&
  c.source!=nil&&c.source.readOnlyScalar!=nil&&c.source.readOnlyTuple==nil&&c.source.formal==nil&&
  c.source.matchesRoot(c.source.root)&&c.source.matchesGraph(c.b.Graph,c.source.root)&&c.errorObject==nil&&
  c.proof!=nil&&c.proof.Status=="local_ir_observed"&&c.proof.ReadOnlyScalar!=nil&&c.proof.ReadOnlyTuple==nil&&
  c.proof.MutableFormal==0&&len(c.proof.Calls)==0&&len(c.source.scalarReads)>0&&
  len(c.sites)==len(c.source.scalarReads)&&len(c.sites)==len(c.proof.ReadOnlyScalar.ScalarReads)&&
  !c.proof.StartupExpanded&&!c.proof.EmissionAuthority&&!c.proof.ProviderAuthority&&!c.proof.CutImplementationAuthority&&!c.proof.ExecutionAuthority&&
  c.p.Entry==0&&len(c.p.InitPackages)==0&&len(c.p.TestRoots)==0&&len(c.p.Functions)==1&&c.p.Functions[0]==c.f&&
  c.f.Decl==c.source.root.decl&&c.f.Body==c.source.root.decl.Body&&c.f.Receiver==0&&!c.f.InitOwner&&
  c.p.StockProfile==nil&&len(c.p.StockPaths)==0
}
func(c *typedIRFocusedRootObservationFragment)scalarInstruction(e irRustEmitter,i IRInstr,site typedIRFocusedRootObservationSite)(string,bool,error){
 fail:=func()(string,bool,error){return "",true,fmt.Errorf("different exact sealed caller-owned scalar read")}
 if !c.matchesScalar(e)||!c.parameterAdded||site.kind!=7||site.scalar==nil{return fail()}
 r,abi:=site.scalar.Read,site.scalar.ABI
 if r.Block!=e.block||r.Instruction!=e.instructionIndex||r.Symbol!=abi.Symbol||!r.CallerOwnedRead||
  abi.RustName!=fmt.Sprintf("read_scalar_%d",r.Symbol)||i.Op!=IRLoad||len(i.Places)!=1||i.Places[0]!=r.Place||
  len(i.Results)!=1||i.Results[0]!=r.Value||len(i.Inputs)!=0||i.Symbol!=0||i.Callee!=0||
  r.Place==0||int(r.Place)>=len(c.f.Places)||r.Symbol==0||int(r.Symbol)>=len(c.p.Symbols)||i.Type==0||int(i.Type)>=len(c.p.Types){return fail()}
 place,object:=c.f.Places[r.Place],c.p.Symbols[r.Symbol]
 if place.Kind!=IRPlaceSymbol||place.Symbol!=r.Symbol||place.Type!=i.Type||object.Type!=i.Type||
  !object.Global||!object.External||!typedIRRootCutImportedScalar(c.p.Types[i.Type].Go)||
  object.Object==nil||c.p.symbolIDs[object.Object]!=r.Symbol{return fail()}
 count:=0
 for expr,source:=range c.source.scalarReads{
  if c.p.SpanNode(expr)==i.Span&&source.decl.object==object.Object{count++}
 }
 rust,err:=e.rustType(i.Type)
 if err!=nil||rust!=abi.Result.RustType||count!=1{return fail()}
 return e.value(r.Value)+" = Cut::"+abi.RustName+"();\n",true,nil
}

// The actual ordinary body is rendered by e.function, just as the
// other private receiverless scopes. This capability installs only
// independently rejoined imported scalar load seams and a typed ABI.
func typedIREmitFocusedReadOnlyScalarFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
 source *typedIRArchiveFocusRootObservationPlan,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,
 proof *typedIRArchiveRootObservationIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootObservationFragmentReceipt,error){
 fail:=func(reason string)(*typedIRFocusedRootObservationFragmentReceipt,error){return nil,fmt.Errorf("unproved private read-only scalar fragment: %s",reason)}
 if l==nil||p==nil||p.Compiler==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||source.readOnlyScalar==nil||
  proof==nil||proof.ReadOnlyScalar==nil||proof.Status!="local_ir_observed"||proof.Fragment!=nil||proof.StartupExpanded||proof.EmissionAuthority||
  proof.ProviderAuthority||proof.CutImplementationAuthority||proof.ExecutionAuthority||budget==nil||focus==nil||!focus.RootObservationRequested||
  !focus.RootObservationFragmentRequested||focus.RootCutLocalIRRequested||focus.RootCutFragmentRequested||len(cutRefs)!=0||len(proof.Calls)!=0||
  source.readOnlyTuple!=nil||proof.ReadOnlyTuple!=nil||proof.MutableFormal!=0||p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||
  len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||f.Receiver!=0||f.InitOwner||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.IntBits!=64||
  len(p.StockPaths)!=0||p.StockProfile!=nil||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
  p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline||
  !source.matchesRoot(source.root)||!source.matchesGraph(b.Graph,source.root){return fail("different verified receiverless scalar mode")}
 root:=source.root
 if root.owner==nil||root.owner.Info==nil||root.decl==nil||root.file==nil||root.origin==nil||
  p.SourcePackage(f.Package)!=root.owner||p.fileIDs[root.file]!=f.File||p.Files[f.File].AST!=root.file||p.Files[f.File].Path!=root.raw.logical||
  len(root.raw.raw)>8<<20||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different exact original scalar source file")}
 if e:=budget.spendHash(len(root.raw.raw));e!=nil{return nil,e}
 if externalSHA(root.raw.raw)!=root.fileSHA{return fail("different exact original scalar source hash")}
 instance:=b.Graph.Instance(f.Instance)
 if instance==nil||instance.External||instance.Origin!=root.origin||instance.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol{return fail("different actual scalar root instance")}
 if e:=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
 if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
 fresh,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(fresh,source){return fail("different reauthenticated checked scalar source")}
 actual,e:=fresh.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(actual,proof){return fail("different reauthenticated complete physical scalar proof")}
 source,proof=fresh,actual
 cap:=&typedIRFocusedRootObservationFragment{p:p,b:b,f:f,source:source,proof:proof,sites:map[typedIRFocusedRootCutSite]typedIRFocusedRootObservationSite{},seen:map[typedIRFocusedRootCutSite]bool{}}
 emitter:=irRustEmitter{p:p,fn:f,focusedRootObservation:cap}
 abi:=func(id IRSymbolID)(typedIRFocusedMethodFragmentABI,error){
  if id==0||int(id)>=len(p.Symbols){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different scalar ABI symbol")}
  t:=p.Symbols[id].Type;if t==0||int(t)>=len(p.Types)||!typedIRRootCutImportedScalar(p.Types[t].Go){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different scalar ABI type")}
  goText,e:=budget.typeText(p.Types[t].Go);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
  rust,e:=emitter.rustType(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
  return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
 }
 methods:=[]typedIRFocusedRootCutScalarABI{};methodIndex:=map[IRSymbolID]int{}
 for _,read:=range proof.ReadOnlyScalar.ScalarReads{
  if read.Block==0||int(read.Block)>=len(f.Blocks)||read.Instruction<0||read.Instruction>=len(f.Blocks[read.Block].Instrs)||
   read.Symbol==0||int(read.Symbol)>=len(p.Symbols)||!read.CallerOwnedRead{return fail("different exact per-site scalar coordinate")}
  op:=f.Blocks[read.Block].Instrs[read.Instruction];key:=typedIRFocusedRootCutSite{read.Block,read.Instruction}
  if _,exists:=cap.sites[key];exists||op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=read.Value||len(op.Places)!=1||op.Places[0]!=read.Place||
   len(op.Inputs)!=0||op.Symbol!=0||op.Callee!=0||read.Place==0||int(read.Place)>=len(f.Places)||f.Places[read.Place].Symbol!=read.Symbol{return fail("different exact independently proved scalar load")}
  typ,e:=abi(read.Symbol);if e!=nil{return nil,e}
  item:=typedIRFocusedRootCutScalarABI{Declaration:read,Symbol:read.Symbol,RustName:fmt.Sprintf("read_scalar_%d",read.Symbol),Result:typ,Calls:1,NeedsIndependentImplementation:true}
  if at,ok:=methodIndex[read.Symbol];ok{
   prior:=methods[at];if prior.Result!=item.Result||prior.Declaration.GoOwner!=read.GoOwner||prior.Declaration.Variable!=read.Variable||
    prior.Declaration.DeclarationSHA!=read.DeclarationSHA||prior.Declaration.DeclarationFileSHA!=read.DeclarationFileSHA{return fail("different repeated checked scalar source identity")}
   methods[at].Calls++;item=methods[at]
  }else{methodIndex[read.Symbol]=len(methods);methods=append(methods,item)}
  cap.sites[key]=typedIRFocusedRootObservationSite{kind:7,instruction:typedIRRecoverCopiedInstruction(op),scalar:&typedIRFocusedRootObservationScalarSite{Read:read,ABI:item}}
 }
 if !cap.matchesScalar(emitter)||len(methods)==0{return fail("different exact read-only scalar site roster")}
 params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
 for _,id:=range f.Params{x,e:=abi(id);if e!=nil{return nil,e};params=append(params,x)}
 for _,id:=range f.Results{x,e:=abi(id);if e!=nil{return nil,e};results=append(results,x)}
 if len(results)!=1||results[0].GoType!="bool"||results[0].RustType!="bool"{return fail("different exact primitive scalar result ABI")}
 var trait strings.Builder;trait.WriteString("pub trait RootCuts: 'static {\n")
 for _,item:=range methods{fmt.Fprintf(&trait,"    fn %s() -> %s;\n",item.RustName,item.Result.RustType)}
 trait.WriteString("}\n")
 typeCount:=len(p.Types);symbol:=emitter.unqualified(f.Symbol)
 raw,e:=emitter.function(f);if e!=nil{return nil,e}
 code,e:=typedIRRustCodeOnly(raw);if e!=nil{return nil,e}
 traitCode,e:=typedIRRustCodeOnly(trait.String());if e!=nil{return nil,e}
 if !cap.parameterAdded||len(cap.seen)!=len(cap.sites)||len(p.Types)!=typeCount||len(raw)==0||len(raw)>128<<10||trait.Len()>16<<10||
  !strings.HasPrefix(raw,"pub fn "+symbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||
  regexp.MustCompile(`(?:^|[^\p{L}\p{N}\p{M}_])`+regexp.QuoteMeta(typedIRRootObservationCallerError)+`(?:[^\p{L}\p{N}\p{M}_]|$)`).MatchString(code)||strings.Count(code,"Cut::")!=len(cap.sites){return fail("different complete ordinary scalar renderer/per-site census")}
 for _,item:=range methods{if strings.Count(code,"Cut::"+item.RustName+"(")!=item.Calls||strings.Count(traitCode,"fn "+item.RustName+"(")!=1{return fail("different repeated caller scalar ABI occurrence roster")}}
 required:=map[string]bool{}
 for _,m:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code+traitCode,-1){
  switch m[1]{case "go_memory","go_root_observation_abi","typed_ir_runtime":required[m[1]]=true
   default:return fail("unexpected ordinary scalar runtime module "+m[1])}
 }
 if !required["go_root_observation_abi"]{return fail("missing actual scalar caller ABI")}
 runtime:=[]typedIRFocusedRootObservationRuntimeSource{}
 for _,item:=range []struct{module,path string;raw []byte}{{"go_memory","go_memory.rs",[]byte(genericMemoryRuntime)},{"typed_ir_runtime","typed_ir_runtime.rs",[]byte(typedIRRustRuntime)}}{
  if !required[item.module]{continue}
  hash:=externalSHA(item.raw);if e=budget.spendReceipt(1,item.path,hash,string(item.raw));e!=nil{return nil,e}
  runtime=append(runtime,typedIRFocusedRootObservationRuntimeSource{Path:item.path,SHA256:hash,Source:string(item.raw)})
 }
 if e=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
 if e=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
 if e=budget.spendHash(len(root.raw.raw));e!=nil{return nil,e}
 if externalSHA(root.raw.raw)!=root.fileSHA||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different final original checked scalar source")}
 finalSource,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(finalSource,source){return fail("different final authenticated scalar source")}
 finalProof,e:=finalSource.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(finalProof,proof){return fail("different final complete scalar physical proof")}
 if e=budget.spendReceipt(0,raw,trait.String(),symbol);e!=nil{return nil,e}
 return &typedIRFocusedRootObservationFragmentReceipt{Schema:"go2rust-focused-root-observation-fragment/v1",Declaration:root.row,
  RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:"",TypesRustSHA256:externalSHA(nil),
  CutTraitRust:trait.String(),CutTraitSHA256:externalSHA([]byte(trait.String())),Params:params,Results:results,MutableFormalIndex:-1,
  ReadOnlyScalar:proof.ReadOnlyScalar,ScalarMethods:methods,Cuts:[]typedIRFocusedRootObservationCut{},EndianSites:[]typedIRFocusedRootObservationEndianSite{},
  Records:[]typedIRFocusedMethodFragmentRecord{},Metadata:[]typedIRFocusedRootObservationBuiltinMetadata{},StockSourceSHA256:map[string]string{},
  StockSelectedGoFiles:[]string{},StockCompiledGoFiles:[]string{},RuntimeSources:runtime},nil
}
