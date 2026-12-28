package compiler

import("bytes";"fmt";"go/ast";"go/types";"reflect";"regexp";"sort";"strings")

func(c *typedIRFocusedRootObservationFragment)matchesLexical(e irRustEmitter)bool{
 return c!=nil&&c.p!=nil&&c.f!=nil&&c.b!=nil&&c.b.Program==c.p&&c.b.Graph!=nil&&e.p==c.p&&e.fn==c.f&&
  e.focusedRootObservation==c&&e.focusedRootCutFragment==nil&&e.interfaces==nil&&
  c.source!=nil&&c.source.readOnlyLexical!=nil&&c.source.readOnlyTuple==nil&&c.source.formal==nil&&
  c.source.matchesRoot(c.source.root)&&c.source.matchesGraph(c.b.Graph,c.source.root)&&c.errorObject==nil&&
  c.proof!=nil&&c.proof.Status=="local_ir_observed"&&c.proof.ReadOnlyLexical!=nil&&c.proof.ReadOnlyTuple==nil&&
  c.proof.MutableFormal==0&&len(c.proof.Calls)>0&&len(c.source.scalarReads)==0&&len(c.sites)==len(c.proof.Calls)&&
  !c.proof.StartupExpanded&&!c.proof.EmissionAuthority&&!c.proof.ProviderAuthority&&!c.proof.CutImplementationAuthority&&!c.proof.ExecutionAuthority&&
  c.p.Entry==0&&len(c.p.InitPackages)==0&&len(c.p.TestRoots)==0&&len(c.p.Functions)==1&&c.p.Functions[0]==c.f&&
  c.f.Decl==c.source.root.decl&&c.f.Body==c.source.root.decl.Body&&c.f.Receiver==0&&!c.f.InitOwner&&
  c.p.StockProfile==nil&&len(c.p.StockPaths)==0
}
func typedIREmitFocusedReadOnlyLexicalFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
 source *typedIRArchiveFocusRootObservationPlan,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,
 proof *typedIRArchiveRootObservationIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootObservationFragmentReceipt,error){
 fail:=func(reason string)(*typedIRFocusedRootObservationFragmentReceipt,error){return nil,fmt.Errorf("unproved private read-only lexical fragment: %s",reason)}
 if l==nil||p==nil||p.Compiler==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||source.readOnlyLexical==nil||
  proof==nil||proof.ReadOnlyLexical==nil||proof.Status!="local_ir_observed"||proof.Fragment!=nil||proof.StartupExpanded||proof.EmissionAuthority||
  proof.ProviderAuthority||proof.CutImplementationAuthority||proof.ExecutionAuthority||budget==nil||focus==nil||!focus.RootObservationRequested||
  !focus.RootObservationFragmentRequested||focus.RootCutLocalIRRequested||focus.RootCutFragmentRequested||len(cutRefs)==0||len(proof.Calls)==0||
  source.readOnlyTuple!=nil||proof.ReadOnlyTuple!=nil||proof.MutableFormal!=0||p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||
  len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||f.Receiver!=0||f.InitOwner||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.IntBits!=64||
  len(p.StockPaths)!=0||p.StockProfile!=nil||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
  p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline||
  !source.matchesRoot(source.root)||!source.matchesGraph(b.Graph,source.root){return fail("different verified receiverless lexical mode")}
 root:=source.root
 if root.owner==nil||root.owner.Info==nil||root.decl==nil||root.file==nil||root.origin==nil||
  p.SourcePackage(f.Package)!=root.owner||p.fileIDs[root.file]!=f.File||p.Files[f.File].AST!=root.file||p.Files[f.File].Path!=root.raw.logical||
  len(root.raw.raw)>8<<20||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different exact original lexical source file")}
 if e:=budget.spendHash(len(root.raw.raw));e!=nil{return nil,e}
 if externalSHA(root.raw.raw)!=root.fileSHA{return fail("different exact original lexical source hash")}
 instance:=b.Graph.Instance(f.Instance)
 if instance==nil||instance.External||instance.Origin!=root.origin||instance.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol{return fail("different actual lexical root instance")}
 if e:=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
 if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
 fresh,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(fresh,source){return fail("different reauthenticated checked lexical source")}
 actual,e:=fresh.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(actual,proof){return fail("different reauthenticated complete physical lexical proof")}
 source,proof=fresh,actual
 cap:=&typedIRFocusedRootObservationFragment{p:p,b:b,f:f,source:source,proof:proof,sites:map[typedIRFocusedRootCutSite]typedIRFocusedRootObservationSite{},seen:map[typedIRFocusedRootCutSite]bool{}}
 emitter:=irRustEmitter{p:p,fn:f,focusedRootObservation:cap}
 contracts,e:=typedIRLexicalContracts(rows,budget,source.readOnlyLexical);if e!=nil{return nil,e}
 bounds,e:=typedIRLexicalSafeAccesses(p,f,source.readOnlyLexical,source.root.owner.Info,proof.ReadOnlyLexical,contracts);if e!=nil{return nil,e}
 abi:=func(t types.Type)(typedIRFocusedMethodFragmentABI,error){
  if !typedIRArchiveLexicalType(t,false){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different lexical concrete ABI type")}
  for j:=1;j<len(p.Types);j++{if p.Types[j].Go!=nil&&types.Identical(p.Types[j].Go,t){
   goText,e:=budget.typeText(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
   rust,e:=emitter.rustType(IRTypeID(j));if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
   return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
  }}
  return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing actual lexical concrete ABI type")
 }
 sourceCalls:=map[IRSpan]typedIRArchiveRootObservationCall{}
 for call,row:=range source.calls{if row.origin!=nil{sourceCalls[p.SpanNode(call)]=row}}
 cuts:=map[*types.Func]*typedIRFocusedRootObservationCut{}
 for _,call:=range proof.Calls{
  if call.Block==0||int(call.Block)>=len(f.Blocks)||call.Instruction<0||call.Instruction>=len(f.Blocks[call.Block].Instrs)||call.DiscardedResults||call.CrossBlockMethod||call.MethodValue!=0||call.ReceiverValue!=0{return fail("different exact direct lexical cut coordinate")}
  op:=f.Blocks[call.Block].Instrs[call.Instruction]
  row,ok:=sourceCalls[op.Span];if !ok||row.origin==nil||!reflect.DeepEqual(row.edge.Site,call.Source)||op.Op!=IRCall||op.Callee!=0||op.Symbol!=call.Symbol||len(op.Results)!=1{return fail("different actual direct lexical cut")}
  fn:=row.origin
  sig,ok:=fn.Type().(*types.Signature);if !ok||!typedIRArchiveLexicalCallableSignature(sig){return fail("different exact lexical cut signature")}
  cut:=cuts[fn]
  if cut==nil{
   key:="";var declaration *typedIRArchiveDiagnosticSourceDeclaration
   if target:=source.targets[fn];target!=nil{d:=target.row;declaration=&d;key=d.ID}else if fn.Pkg()!=nil&&call.Source.Kind=="opaque_callable"{
    key="go.func/v1:"+fn.Pkg().Path()+"#"+fn.Name()
   }else{return fail("different checked lexical caller cut")}
   cut=&typedIRFocusedRootObservationCut{Key:key,Source:row.edge.Site,Declaration:declaration,RustName:"cut_"+name(fn.Name())+"_"+externalSHA([]byte(key))[:16],
    Instance:call.Instance,Symbol:call.Symbol,Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
   for j:=0;j<sig.Params().Len();j++{x,e:=abi(sig.Params().At(j).Type());if e!=nil{return nil,e};cut.Params=append(cut.Params,x)}
   for j:=0;j<sig.Results().Len();j++{x,e:=abi(sig.Results().At(j).Type());if e!=nil{return nil,e};cut.Results=append(cut.Results,x)}
   cut.ABI=typedIRFocusedRootCutABI{Instance:cut.Instance,Symbol:cut.Symbol,RustName:cut.RustName,Params:cut.Params,Results:cut.Results,NeedsIndependentImplementation:true}
   if declaration!=nil{cut.ABI.Declaration=*declaration}
   cuts[fn]=cut
  }
  if cut.Instance!=call.Instance||cut.Symbol!=call.Symbol{return fail("different repeated checked lexical cut")}
  cut.Calls++;cut.ABI.Calls=cut.Calls
  key:=typedIRFocusedRootCutSite{call.Block,call.Instruction}
  if _,ok:=cap.sites[key];ok{return fail("duplicate physical lexical cut")}
  cap.sites[key]=typedIRFocusedRootObservationSite{kind:5,instruction:typedIRRecoverCopiedInstruction(op),cut:cut}
 }
 if !cap.matchesLexical(emitter)||len(cuts)==0{return fail("different exact lexical cut roster")}
 params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
 for _,v:=range f.Params{x,e:=abi(p.Types[p.Symbols[v].Type].Go);if e!=nil{return nil,e};params=append(params,x)}
 for _,v:=range f.Results{x,e:=abi(p.Types[p.Symbols[v].Type].Go);if e!=nil{return nil,e};results=append(results,x)}
 if len(results)!=1||results[0].GoType!="bool"||results[0].RustType!="bool"{return fail("different exact lexical result ABI")}
 methods:=[]typedIRFocusedRootObservationCut{}
 for _,cut:=range cuts{methods=append(methods,*cut)}
 sort.Slice(methods,func(i,j int)bool{return methods[i].Key<methods[j].Key})
 var trait strings.Builder;trait.WriteString("pub trait RootCuts: 'static {\n")
 for _,item:=range methods{
  arg,ret:=[]string{},[]string{}
  for j,v:=range item.Params{arg=append(arg,fmt.Sprintf("arg%d: %s",j,v.RustType))}
  for _,v:=range item.Results{ret=append(ret,v.RustType)}
  fmt.Fprintf(&trait,"    fn %s(%s) -> %s;\n",item.RustName,strings.Join(arg,", "),irResultType(ret))
 }
 trait.WriteString("}\n")
 typeCount:=len(p.Types);symbol:=emitter.unqualified(f.Symbol)
 raw,e:=emitter.function(f);if e!=nil{return nil,e}
 code,e:=typedIRRustCodeOnly(raw);if e!=nil{return nil,e}
 traitCode,e:=typedIRRustCodeOnly(trait.String());if e!=nil{return nil,e}
 if !cap.parameterAdded||len(cap.seen)!=len(cap.sites)||len(p.Types)!=typeCount||len(raw)==0||len(raw)>128<<10||trait.Len()>16<<10||
  !strings.HasPrefix(raw,"pub fn "+symbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||
  strings.Contains(code,typedIRRootObservationCallerError)||strings.Count(code,"Cut::")!=len(cap.sites){return fail("different complete ordinary lexical renderer/per-site census")}
 for _,item:=range methods{if strings.Count(code,"Cut::"+item.RustName+"(")!=item.Calls||strings.Count(traitCode,"fn "+item.RustName+"(")!=1{return fail("different repeated caller lexical ABI occurrence roster")}}
 required:=map[string]bool{}
 for _,m:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code+traitCode,-1){
  switch m[1]{case "go_memory","go_root_observation_abi","typed_ir_runtime":required[m[1]]=true
   default:return fail("unexpected ordinary lexical runtime module "+m[1])}
 }
 if !required["go_root_observation_abi"]{return fail("missing actual lexical caller ABI")}
 runtime:=[]typedIRFocusedRootObservationRuntimeSource{}
 for _,item:=range []struct{module,path string;raw []byte}{{"go_memory","go_memory.rs",[]byte(genericMemoryRuntime)},{"typed_ir_runtime","typed_ir_runtime.rs",[]byte(typedIRRustRuntime)}}{
  if !required[item.module]{continue}
  hash:=externalSHA(item.raw);if e=budget.spendReceipt(1,item.path,hash,string(item.raw));e!=nil{return nil,e}
  runtime=append(runtime,typedIRFocusedRootObservationRuntimeSource{Path:item.path,SHA256:hash,Source:string(item.raw)})
 }
 if e=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
 if e=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
 if e=budget.spendHash(len(root.raw.raw));e!=nil{return nil,e}
 if externalSHA(root.raw.raw)!=root.fileSHA||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different final original checked lexical source")}
 finalSource,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(finalSource,source){return fail("different final authenticated lexical source")}
 finalProof,e:=finalSource.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(finalProof,proof){return fail("different final complete lexical physical proof")}
 finalContracts,e:=typedIRLexicalContracts(rows,budget,finalSource.readOnlyLexical);if e!=nil{return nil,e}
 finalBounds,e:=typedIRLexicalSafeAccesses(p,f,finalSource.readOnlyLexical,finalSource.root.owner.Info,finalProof.ReadOnlyLexical,finalContracts);if e!=nil{return nil,e}
 if !reflect.DeepEqual(contracts,finalContracts)||!reflect.DeepEqual(bounds,finalBounds){return fail("different final lexical access proof")}
 if e=budget.spendReceipt(0,raw,trait.String(),symbol);e!=nil{return nil,e}
 return &typedIRFocusedRootObservationFragmentReceipt{Schema:"go2rust-focused-root-observation-fragment/v1",Declaration:root.row,
  RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:"",TypesRustSHA256:externalSHA(nil),
  CutTraitRust:trait.String(),CutTraitSHA256:externalSHA([]byte(trait.String())),Params:params,Results:results,MutableFormalIndex:-1,
  ReadOnlyLexical:proof.ReadOnlyLexical,LexicalBounds:bounds,LexicalContracts:contracts,Cuts:methods,EndianSites:[]typedIRFocusedRootObservationEndianSite{},
  Records:[]typedIRFocusedMethodFragmentRecord{},Metadata:[]typedIRFocusedRootObservationBuiltinMetadata{},StockSourceSHA256:map[string]string{},
  StockSelectedGoFiles:[]string{},StockCompiledGoFiles:[]string{},RuntimeSources:runtime},nil
}
