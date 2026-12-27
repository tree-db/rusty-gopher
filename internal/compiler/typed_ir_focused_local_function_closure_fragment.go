package compiler

// A private report-only renderer for the already locally verified
// finite two-owner byte-function graph. Only actual canonical stock
// preparations enter the existing endian renderer. No ordinary Entry,
// provider, package initializer, or emitted project is manufactured.
import(
 "bytes"
 "fmt"
 "go/types"
 "reflect"
 "regexp"
 "slices"
 "strings"
)

type typedIRFocusedByteFunctionABI struct{
 GoName string `json:"go_name"`
 GoType string `json:"go_type"`
 RustType string `json:"rust_type"`
}
type typedIRFocusedByteFunctionBody struct{
 Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
 PackageModule string `json:"package_module"`
 Symbol string `json:"rust_symbol"`
 Rust string `json:"rust_fragment"`
 SHA256 string `json:"rust_sha256"`
 Params []typedIRFocusedByteFunctionABI `json:"params"`
 Result typedIRFocusedByteFunctionABI `json:"result"`
}
type typedIRFocusedByteFunctionRecord struct{
 GoType string `json:"go_type"`
 GoOwner string `json:"go_owner"`
 RustName string `json:"rust_name"`
 RustSHA256 string `json:"rust_sha256"`
}
type typedIRFocusedLocalFunctionClosureFragmentReceipt struct{
 Schema string `json:"schema"`
 Bodies []typedIRFocusedByteFunctionBody `json:"bodies"`
 TypesRust string `json:"rust_types"`
 TypesRustSHA256 string `json:"rust_types_sha256"`
 Records []typedIRFocusedByteFunctionRecord `json:"records"`
 StockCalls []typedIRArchiveCrossFunctionStockReceipt `json:"stock_calls"`
 StockSources map[string]string `json:"stock_source_sha256"`
 StockSelectedGoFiles []string `json:"stock_selected_go_files"`
 StockCompiledGoFiles []string `json:"stock_compiled_go_files"`
 HeapProfile string `json:"heap_profile"`
 HeapReceipt string `json:"heap_receipt"`
 HeapReceiptSHA256 string `json:"heap_receipt_sha256"`
 RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
 StartupAuthority bool `json:"startup_authority"`
 ApplicationAuthority bool `json:"application_authority"`
}
type typedIRFocusedByteFunctionSiteKey struct{
 frame IRInstanceID
 block IRBlockID
 index int
}
type typedIRFocusedByteFunctionSite struct{
 f *IRFunction
 source *typedIRArchiveFocusCrossBody
 stock *typedIRArchiveFocusCrossStock
 proof typedIRArchiveCrossFunctionStockReceipt
 global bool
 instruction IRInstr
}
type typedIRFocusedLocalFunctionClosure struct{
 p *IRProgram
 b *typedIRInstanceBindings
 registry *typedIRArchiveFocusOwnerRegistry
 frames map[*types.Func]*IRFunction
 source map[*types.Func]*typedIRArchiveFocusCrossBody
 proof *typedIRArchiveLocalFunctionClosureReport
 sites map[typedIRFocusedByteFunctionSiteKey]*typedIRFocusedByteFunctionSite
 rendered map[typedIRFocusedByteFunctionSiteKey]bool
}
func typedIRFocusedByteFunctionSnapshot(i IRInstr)IRInstr{
 i.Inputs=slices.Clone(i.Inputs);i.Results=slices.Clone(i.Results);i.Places=slices.Clone(i.Places)
 i.FieldPath=slices.Clone(i.FieldPath);i.SelectCases=slices.Clone(i.SelectCases)
 i.CompositeKeys=slices.Clone(i.CompositeKeys);for k:=range i.CompositeKeys{i.CompositeKeys[k]=slices.Clone(i.CompositeKeys[k])}
 return i
}
func(c *typedIRFocusedLocalFunctionClosure) sameSite(key typedIRFocusedByteFunctionSiteKey,site *typedIRFocusedByteFunctionSite,i IRInstr)bool{
 if c==nil||c.p==nil||c.b==nil||c.b.Program!=c.p||c.b.Graph==nil||c.registry==nil||c.registry.program!=c.p||
    c.proof==nil||c.proof.StartupAuthority||c.proof.EmissionAuthority||site==nil||site.f==nil||site.source==nil||site.stock==nil||
    site.stock.call==nil||site.stock.selector==nil||site.stock.receiver==nil||site.stock.owner==nil||site.stock.method==nil||
    c.p.Entry!=0||len(c.p.InitPackages)!=0||len(c.p.TestRoots)!=0||len(c.p.Functions)!=2||
    c.sites[key]!=site||key.frame!=site.f.Instance||key.block==0||int(key.block)>=len(site.f.Blocks)||key.index<0||
    key.index>=len(site.f.Blocks[key.block].Instrs)||!reflect.DeepEqual(i,site.instruction)||
    !reflect.DeepEqual(site.f.Blocks[key.block].Instrs[key.index],site.instruction){return false}
 d:=site.source.decl
 if d==nil||d.owner==nil||d.owner.Info==nil||d.origin==nil||d.decl==nil||
    c.frames[d.origin]!=site.f||c.source[d.origin]!=site.source||site.source.stocks[site.stock.call]!=site.stock||
    site.f.Decl!=d.decl||site.f.Body!=d.decl.Body||c.p.SourcePackage(site.f.Package)!=d.owner||
    d.owner.Info.Defs[d.decl.Name]!=d.origin||d.owner.Info.Uses[site.stock.receiver.Sel]!=site.stock.owner.variable||
    d.owner.Info.Uses[site.stock.selector.Sel]!=site.stock.method.method{return false}
 selected:=d.owner.Info.Selections[site.stock.selector]
 if selected==nil||selected.Kind()!=types.MethodVal||selected.Indirect()||len(selected.Index())!=1||
    selected.Obj()!=site.stock.method.method||!types.Identical(selected.Recv(),site.stock.owner.receiver){return false}
 actual:=c.b.Graph.Instance(site.proof.Instance)
 if actual==nil||!actual.External||actual.Origin!=site.stock.method.method||c.b.functions[site.proof.Instance]!=site.proof.Symbol||
    !types.Identical(actual.Signature,site.stock.method.signature){return false}
 if site.global{
  if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||i.Places[0]!=site.proof.ReceiverPlace||i.Results[0]!=site.proof.ReceiverValue||
     site.proof.ReceiverPlace==0||int(site.proof.ReceiverPlace)>=len(site.f.Places){return false}
  place:=site.f.Places[site.proof.ReceiverPlace]
  if place.Kind!=IRPlaceSymbol||place.Symbol!=site.proof.ReceiverSymbol||place.Symbol==0||int(place.Symbol)>=len(c.p.Symbols)||
     place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=c.p.SpanNode(site.stock.receiver){return false}
  sym:=c.p.Symbols[place.Symbol]
  return sym.Kind==IRSymbolVar&&sym.Object==site.stock.owner.variable&&sym.Global&&sym.External&&sym.Type==place.Type&&
      place.Type!=0&&int(place.Type)<len(c.p.Types)&&c.p.Types[place.Type].Go!=nil&&types.Identical(c.p.Types[place.Type].Go,site.stock.owner.receiver)
 }
 return i.Op==IRMethodRef&&i.Symbol==site.proof.Symbol&&i.Instance==site.proof.Instance&&i.Receiver==IRReceiverCopy&&
     len(i.Inputs)==1&&i.Inputs[0]==site.proof.ReceiverValue&&len(i.Results)==1&&i.Results[0]==site.proof.Callable&&
     i.Span==c.p.SpanNode(site.stock.call.Fun)
}
func(c *typedIRFocusedLocalFunctionClosure) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 fail:=func(reason string)(string,bool,error){return "",true,irUnsupported(i.Span,"different private two-owner byte stock site: %s",reason)}
 if c==nil{return "",false,nil}
 if e.p!=c.p||e.fn==nil||e.focusedFunctionClosure!=c||e.interfaces!=nil||e.focusedEndianAppend!=nil||e.focusedLocalFragment!=nil||
    e.focusedMethodBinarySearch!=nil||e.focusedClosureNilPredicate!=nil{return fail("different actual private emitter")}
 registered:=false
 for _,frame:=range c.frames{if e.fn==frame{registered=true;break}}
 if !registered{return fail("different registered actual body")}
 key:=typedIRFocusedByteFunctionSiteKey{e.fn.Instance,e.block,e.instructionIndex}
 site:=c.sites[key]
 if site==nil{
  if i.Op==IRMethodRef{return fail("unregistered method reference")}
  if i.Op==IRLoad{for _,id:=range i.Places{
   if id==0||int(id)>=len(e.fn.Places){return fail("invalid actual load place")}
   p:=e.fn.Places[id]
   if p.Symbol!=0&&int(p.Symbol)<len(e.p.Symbols)&&(e.p.Symbols[p.Symbol].Global||e.p.Symbols[p.Symbol].External){return fail("unregistered actual global load")}
  }}
  return "",false,nil
 }
 if c.rendered[key]||!c.sameSite(key,site,i){return fail("different actual source/call/place credential")}
 checked,err:=typedIREndianPlanSite(e.p,c.b,e.fn,i);if err!=nil{return "",true,err}
 if checked==nil||site.global&&(checked.global==nil||checked.global.variable!=site.stock.owner.variable)||
    !site.global&&(checked.method==nil||checked.method.method!=site.stock.method.method||!checked.method.put||
      checked.method.width!=site.proof.Width){return fail("different actual canonical stock preparation")}
 raw,handled,err:=e.standardEndianInstruction(i)
 if err!=nil{return "",true,err}
 if !handled||raw==""{return fail("ordinary endian renderer refused actual preparation")}
 c.rendered[key]=true
 return raw,true,nil
}
func emitTypedIRFocusedLocalFunctionClosureFragment(l *typedIRLoader,reg *typedIRArchiveFocusOwnerRegistry,b *typedIRInstanceBindings,
 frames map[*types.Func]*IRFunction,source map[*types.Func]*typedIRArchiveFocusCrossBody,proof *typedIRArchiveLocalFunctionClosureReport,
 profile *typedIRStockProfile,mode,main string,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalFunctionClosureFragmentReceipt,error){
 fail:=func(reason string)(*typedIRFocusedLocalFunctionClosureFragmentReceipt,error){return nil,fmt.Errorf("unproved private two-owner byte fragment: %s",reason)}
 if l==nil||l.c==nil||reg==nil||reg.program==nil||reg.program.Compiler!=l.c||b==nil||b.Program!=reg.program||b.Graph==nil||
    len(reg.declarations)!=2||reg.root!=reg.declarations[0]||len(reg.order)!=2||len(reg.files)!=2||
    len(frames)!=2||len(source)!=2||proof==nil||proof.Schema!="go2rust-archive-diagnostic-focused-two-owner-functions/v1"||proof.StartupAuthority||proof.EmissionAuthority||budget==nil||
    profile==nil||mode!=heapMode||main==""||len(proof.Bodies)!=2||len(proof.StockCalls)!=2||len(proof.ArgumentSources)!=3||len(proof.Constants)!=1{
  return fail("different exact verified finite private profile")
 }
 p:=reg.program
 if p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||len(p.Packages)!=3||len(p.Files)!=3||len(p.Functions)!=2||
    p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.StockProfile!=nil||p.readableModulePlan!=nil||p.IntBits!=64||
    len(p.StockPaths)!=1||!p.StockPaths["encoding/binary"]||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
    len(b.Graph.decls)!=2||len(b.Graph.Instances())!=4||b.Graph.expanded!=len(b.Graph.instances)||
    p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{
  return fail("different actual nonstartup private graph or compiler heap state")
 }
 for _,pkg:=range p.Packages[1:]{if pkg.InitFunction!=0||len(pkg.InitFuncs)!=0||len(pkg.Globals)!=0{return fail("unexpected private package initializer/global authority")}}
 rf,cf:=frames[reg.root.origin],frames[reg.declarations[1].origin]
 rs,cs:=source[reg.root.origin],source[reg.declarations[1].origin]
 if rf==nil||cf==nil||rf==cf||rf.Package==cf.Package||rs==nil||cs==nil||rs.direct==nil||cs.direct!=nil||
    rs.decl==nil||cs.decl==nil||rs.decl.owner==nil||cs.decl.owner==nil{return fail("different finite two-owner string-append/stock byte grammar")}
 // The expanded argument proof is source-only. Neither contextual
 // direct nil nor nested effectful byte builtins may acquire the
 // existing pure renderer capability merely by passing that proof.
 if nilArg,effect:=typedIRArchiveCrossArgumentExtensions(rs.decl.owner,rs.direct);nilArg||effect{
  return fail("new checked nested/direct nil argument profile is source-only")
 }
 for call:=range cs.stocks{
  if nilArg,effect:=typedIRArchiveCrossArgumentExtensions(cs.decl.owner,call);nilArg||effect{
   return fail("new checked nested/direct nil argument profile is source-only")
  }
 }
 if len(rs.stocks)!=0||len(cs.stocks)!=2||len(rs.constants)!=1||len(cs.constants)!=0||
    proof.DirectCall.Target!=cf.Instance||proof.DirectCall.TargetSymbol!=cf.Symbol||
    proof.Bodies[0].Operations["append"]!=1||proof.Bodies[1].Operations["append"]!=0||
    proof.Constants[0].Owner!=reg.root.row.ID{
  return fail("different finite two-owner string-append/stock byte grammar")
 }
 rejoin:=func()error{
  actual:=&typedIRArchiveLocalFunctionClosureReport{Schema:proof.Schema,Bodies:[]typedIRArchiveCrossFunctionFrame{},
   StockCalls:[]typedIRArchiveCrossFunctionStockReceipt{},Constants:[]typedIRArchiveCrossFunctionConstantReceipt{},ArgumentSources:[]typedIRArchiveCrossFunctionArgumentReceipt{}}
  for _,d:=range reg.declarations{
   f:=frames[d.origin];s:=source[d.origin]
   if f==nil||s==nil||s.decl!=d||d.owner==nil||d.owner.Info==nil||d.decl==nil||d.file==nil||
      f.Decl!=d.decl||f.Body!=d.decl.Body||f.Receiver!=0||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||
      len(f.Captures)!=0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0||p.Function(f.Symbol)!=f||
      p.SourcePackage(f.Package)!=d.owner||p.packageIDs[d.owner.Type]!=f.Package||p.fileIDs[d.file]!=f.File||
      f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].AST!=d.file||
      p.Files[f.File].Path!=d.raw.logical||len(d.raw.raw)>8<<20||!bytes.Equal(p.Files[f.File].Source,d.raw.raw)||
      d.owner.Info.Defs[d.decl.Name]!=d.origin{return fmt.Errorf("different actual checked private body owner/source")}
   inst:=b.Graph.Instance(f.Instance);decl,ok:=b.Graph.decls[d.origin]
   if inst==nil||inst.External||inst.Origin!=d.origin||inst.Decl!=d.decl||inst.Package!=d.owner||len(inst.Args)!=0||
      b.functions[f.Instance]!=f.Symbol||!ok||decl.p!=d.owner||decl.decl!=d.decl{return fmt.Errorf("different exact checked private body instance")}
   if e:=budget.spendHash(len(d.raw.raw));e!=nil{return e}
   if externalSHA(d.raw.raw)!=d.fileSHA{return fmt.Errorf("different actual checked private file hash")}
   row,e:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,d.owner,d.file,d.raw,d.decl,main,d.fileSHA,budget.spendHash,budget.typeText)
   if e!=nil{return e};if row!=d.row{return fmt.Errorf("different exact complete checked declaration row")}
   if e=typedIRFocusedLocalExtent(f);e!=nil{return e}
   if e=verifyTypedIRFunction(p,f);e!=nil{return e}
   frame,e:=typedIRArchiveCrossFunctionFrameReceipt(p,b,f,cf,s,actual,budget);if e!=nil{return e}
   actual.Bodies=append(actual.Bodies,*frame)
  }
  if !reflect.DeepEqual(actual,proof){return fmt.Errorf("different actual private source/SSA/argument proof")}
  return nil
 }
 if e:=rejoin();e!=nil{return nil,e}
 cap:=&typedIRFocusedLocalFunctionClosure{p:p,b:b,registry:reg,frames:frames,source:source,proof:proof,
  sites:map[typedIRFocusedByteFunctionSiteKey]*typedIRFocusedByteFunctionSite{},rendered:map[typedIRFocusedByteFunctionSiteKey]bool{}}
 recordSet:=map[IRTypeID]bool{}
 little,big:=0,0
 for _,row:=range proof.StockCalls{
  if row.Frame!=cf.Instance||row.ReceiverPlace==0||int(row.ReceiverPlace)>=len(cf.Places){return fail("different exact stock child frame/place")}
  var stock *typedIRArchiveFocusCrossStock
  for call,candidate:=range cs.stocks{
   span:=p.SpanNode(call)
   if span.File==cf.File&&span.Start==row.Site.Start&&span.End==row.Site.End{
    if stock!=nil{return fail("duplicate exact checked stock source call")}
    stock=candidate
   }
  }
  if stock==nil||stock.method==nil||stock.owner==nil||!stock.method.put||stock.method.width!=row.Width||stock.owner.little!=row.Little||
     row.Site.Owner!=cs.decl.row.ID||row.Site.Package!="encoding/binary"||row.Site.Name!=stock.method.method.Name(){
   return fail("different exact stock source/physical receipt")
  }
  imported:=false
  for _,pkg:=range cs.decl.owner.Type.Imports(){if pkg==stock.owner.variable.Pkg(){imported=true}}
  if !imported{return fail("stock value not direct actual checked import")}
  ptype:=cf.Places[row.ReceiverPlace].Type
  if ptype==0||int(ptype)>=len(p.Types)||p.Types[ptype].Go==nil||!types.Identical(p.Types[ptype].Go,stock.owner.receiver){
   return fail("different actual nominal stock record type")
  }
  recordSet[ptype]=true
  if row.Little{little++}else{big++}
  var loadKey,methodKey typedIRFocusedByteFunctionSiteKey
  for i:=1;i<len(cf.Blocks);i++{block:=&cf.Blocks[i];for j:=range block.Instrs{
   op:=&block.Instrs[j]
   global:=op.Op==IRLoad&&len(op.Places)==1&&op.Places[0]==row.ReceiverPlace&&len(op.Results)==1&&op.Results[0]==row.ReceiverValue
   method:=op.Op==IRMethodRef&&op.Instance==row.Instance&&op.Symbol==row.Symbol&&len(op.Results)==1&&op.Results[0]==row.Callable
   if !global&&!method{continue}
   key:=typedIRFocusedByteFunctionSiteKey{cf.Instance,block.ID,j}
   if cap.sites[key]!=nil||global&&loadKey.frame!=0||method&&methodKey.frame!=0{return fail("duplicate actual stock preparation site")}
   site:=&typedIRFocusedByteFunctionSite{f:cf,source:cs,stock:stock,proof:row,global:global,instruction:typedIRFocusedByteFunctionSnapshot(*op)}
   cap.sites[key]=site
   if !cap.sameSite(key,site,*op){return fail("different exact private stock preparation site")}
   check,e:=typedIREndianPlanSite(p,b,cf,*op);if e!=nil{return nil,e}
   if check==nil||global&&(check.global==nil||check.global.variable!=stock.owner.variable)||
      method&&(check.method==nil||check.method.method!=stock.method.method||!check.method.put){return fail("different actual stock plan")}
   if global{loadKey=key}else{methodKey=key}
  }}
  if loadKey.frame==0||methodKey.frame==0||loadKey.block!=methodKey.block||loadKey.index>=methodKey.index{
   return fail("missing ordered actual stock receiver preparation")
  }
 }
 if len(cap.sites)!=4||len(recordSet)==0||len(recordSet)>2{return fail("different finite exact stock site/nominal record inventory")}
 inventory,spec,err:=typedIRFocusedEndianAppendInventory(profile);if err!=nil{return nil,err};if inventory==nil{return fail("missing actual authenticated stock inventory")}
 classes,heapReceipt,goFlag,goRoot,err:=typedIRFocusedEndianAppendHeapProfile(profile,mode);if err!=nil{return nil,err}
 if classes==""||len(heapReceipt)==0||len(heapReceipt)>16<<10||goFlag!=heapBuildFlag||goRoot!=profile.GoRoot{return fail("different actual authenticated heap source")}
 emitter:=irRustEmitter{p:p,focusedFunctionClosure:cap}
 recordIDs:=[]IRTypeID{};for id:=range recordSet{recordIDs=append(recordIDs,id)};slices.Sort(recordIDs)
 records:=[]typedIRFocusedByteFunctionRecord{}
 var typesText strings.Builder
 for _,id:=range recordIDs{
  t:=p.Types[id].Go
  nominal,ok:=types.Unalias(t).(*types.Named)
  shape,shapeOK:=emitter.memoryShape(id)
  if !ok||nominal.Obj()==nil||nominal.Obj().Pkg()==nil||nominal.Obj().Pkg().Path()!="encoding/binary"||
     !shapeOK||shape.Kind!=IRTypeStruct||len(shape.Fields)!=0{return fail("different actual stateless nominal stock record")}
  raw,handled,e:=emitter.memoryRecordDecl(id);if e!=nil{return nil,e}
  if !handled||raw==""||len(raw)>16<<10{return fail("missing actual ordinary stock record rendering")}
  name:=emitter.memoryRecordName(id);display,e:=budget.typeText(t);if e!=nil{return nil,e}
  if e=budget.spendReceipt(0,name,display,raw,nominal.Obj().Pkg().Path(),externalSHA([]byte(raw)));e!=nil{return nil,e}
  typesText.WriteString(raw)
  records=append(records,typedIRFocusedByteFunctionRecord{GoType:display,GoOwner:nominal.Obj().Pkg().Path(),RustName:name,RustSHA256:externalSHA([]byte(raw))})
 }
 if typesText.Len()==0||typesText.Len()>32<<10{return fail("different bounded actual stock type module")}
 // Only this disposable renderer reads the authenticated heap classes.
 // Restore the private compiler state even on refusal/panic.
 p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName=classes,goRoot,mode
 defer func(){p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName="","",""}()
 typeCount,symbolCount:=len(p.Types),len(p.Symbols)
 for _,row:=range proof.StockCalls{
  fs:=row.Site
  if err=budget.spendReceipt(len(row.Inputs)+len(fs.Selection),fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256,fs.Receiver);err!=nil{return nil,err}
 }
 if err=budget.spendReceipt(0,mode,string(heapReceipt),externalSHA([]byte(typesText.String())));err!=nil{return nil,err}
 result:=&typedIRFocusedLocalFunctionClosureFragmentReceipt{Schema:"go2rust-focused-private-two-owner-byte-fragment/v1",
  Bodies:[]typedIRFocusedByteFunctionBody{},TypesRust:typesText.String(),TypesRustSHA256:externalSHA([]byte(typesText.String())),Records:records,
  StockCalls:slices.Clone(proof.StockCalls),StockSources:spec.sources,StockSelectedGoFiles:strings.Split(inventory.goOrder,"\x00"),
  StockCompiledGoFiles:strings.Split(inventory.compiledOrder,"\x00"),HeapProfile:mode,HeapReceipt:string(heapReceipt),HeapReceiptSHA256:externalSHA(heapReceipt)}
 useRuntime:=false
 modules:=map[string]bool{"go_memory":true,"go_memory_types":true,"go_callable":true}
 rootModule,childModule:=emitter.packageName(rf.Package),emitter.packageName(cf.Package)
 rootSymbol,childSymbol:=emitter.unqualified(rf.Symbol),emitter.unqualified(cf.Symbol)
 if rootModule==childModule||rootSymbol==childSymbol{return fail("different actual cross-owner Rust module/symbol identities")}
 for _,d:=range reg.declarations{
  f,s:=frames[d.origin],source[d.origin]
  if e:=budget.spendReceipt(0,d.row.ID,d.row.Function,d.row.Role,d.row.GoFile,d.row.GoSHA256,d.row.GoFileVersion,d.row.DeclarationSHA256,d.row.BodySHA256,d.row.Signature,d.row.Status);e!=nil{return nil,e}
  row:=typedIRFocusedByteFunctionBody{Declaration:d.row,PackageModule:emitter.packageName(f.Package),Symbol:emitter.unqualified(f.Symbol),
   Params:[]typedIRFocusedByteFunctionABI{}}
  abi:=func(id IRSymbolID,variable *types.Var)(typedIRFocusedByteFunctionABI,error){
   if id==0||int(id)>=len(p.Symbols)||variable==nil||p.Symbols[id].Object!=variable||p.Symbols[id].Type==0||
      int(p.Symbols[id].Type)>=len(p.Types)||!types.Identical(p.Types[p.Symbols[id].Type].Go,variable.Type()){
    return typedIRFocusedByteFunctionABI{},fmt.Errorf("different actual private argument/result ABI slot")
   }
   goType,e:=budget.typeText(variable.Type());if e!=nil{return typedIRFocusedByteFunctionABI{},e}
   rustType,e:=emitter.rustType(p.Symbols[id].Type);if e!=nil{return typedIRFocusedByteFunctionABI{},e}
   if e=budget.spendReceipt(0,variable.Name(),goType,rustType);e!=nil{return typedIRFocusedByteFunctionABI{},e}
   return typedIRFocusedByteFunctionABI{GoName:variable.Name(),GoType:goType,RustType:rustType},nil
  }
  for j,id:=range f.Params{a,e:=abi(id,s.sig.Params().At(j));if e!=nil{return nil,e};row.Params=append(row.Params,a)}
  if len(f.Results)!=1{return fail("different actual single byte descriptor return ABI")}
  row.Result,err=abi(f.Results[0],s.sig.Results().At(0));if err!=nil{return nil,err}
  raw,e:=emitter.function(f);if e!=nil{return nil,e}
  if len(raw)==0||len(raw)>128<<10||!strings.HasPrefix(raw,"pub fn "+row.Symbol+"("){return fail("different actual ordinary function fragment")}
  for _,match:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(raw,-1){
   name:=match[1]
   if name=="typed_ir_runtime"{useRuntime=true;continue}
   if !modules[name]&&!(f==rf&&name==childModule){return fail("unexpected ordinary renderer module "+name)}
  }
  if f==rf{
   if strings.Count(raw,"crate::"+childModule+"::"+childSymbol+"(")!=1||strings.Count(raw,".append_values(")!=1||
      strings.Count(raw,"crate::go_memory::qualified_heap_capacity")!=1{return fail("different actual cross-owner call/string append renderer")}
  }else if strings.Count(raw,".to_le_bytes()")!=little||strings.Count(raw,".to_be_bytes()")!=big||strings.Contains(raw,"qualified_heap_capacity"){
   return fail("different actual canonical stock byte renderer")
  }
  row.Rust,row.SHA256=raw,externalSHA([]byte(raw))
  if e=budget.spendReceipt(0,row.PackageModule,row.Symbol,raw,row.SHA256);e!=nil{return nil,e}
  result.Bodies=append(result.Bodies,row)
 }
 if len(cap.rendered)!=len(cap.sites)||len(p.Types)!=typeCount||len(p.Symbols)!=symbolCount||len(p.Functions)!=2{
  return fail("different complete private stock renderer/physical frame inventory")
 }
 for key,site:=range cap.sites{if !cap.rendered[key]||!cap.sameSite(key,site,site.instruction){return fail("different final actual private stock source/site")}}
 result.RuntimeAssets=[]typedIRFocusedMethodFragmentAsset{{Path:"go_memory.rs",SHA256:externalSHA([]byte(genericMemoryRuntime))},{Path:"go_callable.rs",SHA256:externalSHA(typedIRCallableRuntime())}}
 if useRuntime{result.RuntimeAssets=append(result.RuntimeAssets,typedIRFocusedMethodFragmentAsset{Path:"typed_ir_runtime.rs",SHA256:externalSHA([]byte(typedIRRustRuntime))})}
 again,specAgain,err:=typedIRFocusedEndianAppendInventory(profile);if err!=nil{return nil,err}
 finalClasses,finalHeap,finalFlag,finalRoot,err:=typedIRFocusedEndianAppendHeapProfile(profile,mode);if err!=nil{return nil,err}
 if !inventory.same(again)||!reflect.DeepEqual(spec,specAgain)||classes!=finalClasses||!bytes.Equal(heapReceipt,finalHeap)||goFlag!=finalFlag||goRoot!=finalRoot{
  return fail("different final authenticated stock or heap source")
 }
 if err=rejoin();err!=nil{return nil,err}
 for name,hash:=range spec.sources{if err=budget.spendReceipt(1,name,hash);err!=nil{return nil,err}}
 for _,asset:=range result.RuntimeAssets{if err=budget.spendReceipt(1,asset.Path,asset.SHA256);err!=nil{return nil,err}}
 if err=budget.spendReceipt(2*len(spec.selected),inventory.goOrder,inventory.compiledOrder);err!=nil{return nil,err}
 return result,nil
}
func typedIRObserveFocusedLocalFunctionClosureFragment(l *typedIRLoader,reg *typedIRArchiveFocusOwnerRegistry,b *typedIRInstanceBindings,
 frames map[*types.Func]*IRFunction,source map[*types.Func]*typedIRArchiveFocusCrossBody,proof *typedIRArchiveLocalFunctionClosureReport,
 profile *typedIRStockProfile,mode,main string,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
 refusal:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
 defer func(){if recover()!=nil{out=refusal("private focused two-owner byte renderer interrupted")}}()
 receipt,e:=emitTypedIRFocusedLocalFunctionClosureFragment(l,reg,b,frames,source,proof,profile,mode,main,budget)
 if e!=nil{return refusal(e.Error())}
 if receipt==nil{return refusal("missing verified private two-owner byte fragment")}
 return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",FunctionClosureReceipt:receipt}
}
