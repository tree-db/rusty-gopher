package compiler

// Actual detached original archive component. This selects original
// checked function roots and one original error initializer in the
// existing retained-startup graph, then uses the common IR lowerer and
// Rust emitter for every reached local body. The other original package
// initializers remain explicitly unentered, not qualified or erased.
import (
    "encoding/json"
    "example.invalid/go2rust/licenses"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

type typedIRArchivedDetachedOriginalRoot struct{
    Package,Receiver,Function,GoFile,GoSHA256,DeclSHA256 string
}
type typedIRArchivedDetachedOriginalComponent struct{
    source,p *IRProgram
    preview *typedIROwnedArchivedRetainedStartupPreview
    b *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    stock *preparedTypedIRStock
    stockDependency *typedIRStockDependencyGraph
    errorSource *typedIRArchivedCheckedSingletonErrorSource
    errorStore typedIROwnedArchivedRetainedStartupStore
    roots []*IRFunction
    declarations []typedIRDiagnosticDeclaration
}
func typedIRArchivedDetachedOriginalCheckedRoot(source *IRProgram,spec typedIRArchivedDetachedOriginalRoot)(*types.Func,typedIRDiagnosticDeclaration,error){
    fail:=func()(*types.Func,typedIRDiagnosticDeclaration,error){return nil,typedIRDiagnosticDeclaration{},fmt.Errorf("different exact original component source root %s.%s",spec.Package,spec.Function)}
    pkg:=source.Compiler.pkgs[spec.Package]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=spec.Package||!token.IsIdentifier(spec.Function){return fail()}
    var fn *types.Func
    if spec.Receiver==""{fn,_=pkg.Type.Scope().Lookup(spec.Function).(*types.Func)}else{
        obj,ok:=pkg.Type.Scope().Lookup(spec.Receiver).(*types.TypeName)
        if !ok||obj.IsAlias(){return fail()}
        n,ok:=obj.Type().(*types.Named)
        if !ok||n.Obj()!=obj||n.Origin()!=n{return fail()}
        sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,spec.Function)
        if sel==nil||len(sel.Index())!=1{return fail()}
        fn,_=sel.Obj().(*types.Func)
        if fn==nil{return fail()}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(n)){return fail()}
    }
    if fn==nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type{return fail()}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
    owner,file,decl,e:=typedIROwnedLifecycleSource(source,fn)
    if e!=nil{return nil,typedIRDiagnosticDeclaration{},e}
    if owner!=pkg||decl.Body==nil{return fail()}
    row,e:=typedIRDiagnosticDeclarationFor(source,file,decl)
    if e!=nil{return nil,row,e}
    if row.origin!=fn||row.GoFile!=spec.GoFile||row.GoSHA256!=spec.GoSHA256||row.DeclarationSHA256!=spec.DeclSHA256{return fail()}
    return fn,row,nil
}
func typedIRArchivedDetachedOriginalComponentFor(source *IRProgram,manifest typedIROwnedV11Manifest,
    specs []typedIRArchivedDetachedOriginalRoot,errorSpec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedDetachedOriginalComponent,error){
    fail:=func(detail string)(*typedIRArchivedDetachedOriginalComponent,error){return nil,fmt.Errorf("unproved actual detached original source component: %s",detail)}
    if source==nil||source.Compiler==nil||source.StockProfile==nil||source.ownedV7==nil||source.archiveSource==nil||
        source.archiveSource.graph==nil||source.archiveSource.graph.ownedSource==nil||len(specs)==0{return fail("actual checked archive source registry")}
    pkg:=source.Compiler.pkgs[errorSpec.Package]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil{return fail("actual selected error source owner")}
    v,ok:=pkg.Type.Scope().Lookup(errorSpec.Variable).(*types.Var)
    if !ok{return fail("actual selected singleton variable")}
    var constructor *types.Func
    for _,d:=range pkg.Type.Imports(){if d.Path()=="errors"{
        if constructor!=nil||!source.StockPaths[d.Path()]||source.packageIDs[d]!=0{return fail("unique actual canonical stock constructor owner")}
        constructor,_=d.Scope().Lookup("New").(*types.Func)
    }}
    checked,e:=typedIRArchivedCheckedSingletonErrorSourceFor(pkg.Type,pkg.Info,pkg.Files,v,constructor)
    if e!=nil{return nil,e}
    decl,rhs:=source.SpanNode(checked.declaration),source.SpanNode(checked.call)
    if decl.File==0||decl.File!=rhs.File||int(decl.File)>=len(source.Files){return fail("actual singleton physical original file")}
    file:=source.Files[decl.File]
    if file.Path!=errorSpec.GoFile||typedIRManualDigest(file.Source)!=errorSpec.GoSHA256||
        decl.Start<0||decl.End<=decl.Start||decl.End>len(file.Source)||rhs.Start<decl.Start||rhs.End<=rhs.Start||rhs.End>decl.End||
        typedIRManualDigest(file.Source[decl.Start:decl.End])!=errorSpec.DeclarationSHA256||
        typedIRManualDigest(file.Source[rhs.Start:rhs.End])!=errorSpec.RHSSHA256{return fail("actual singleton declaration/RHS source pin")}
    // Other original startup is not executed or certified effect-free.
    // The selected component only uses this checked error slot. Reject
    // source writes/address uses of this exact variable in the selected
    // complete original package registry before its separate component
    // identity may be observed.
    for _,row:=range source.Packages[1:]{
        owner:=source.SourcePackage(row.ID)
        if owner==nil||owner.Info==nil{return fail("complete actual selected source reference registry")}
        seenUses:=map[*ast.Ident]bool{}
        for _,f:=range owner.Files{
            parents:=typedIRArchivedCheckedSourceParents(f)
            for id,obj:=range owner.Info.Uses{
                if obj!=v||parents[id]==nil{continue}
                if seenUses[id]||!typedIRArchivedCheckedReadOnlyPlace(id,parents){return fail("original singleton source write/address or duplicate reference")}
                seenUses[id]=true
            }
        }
        for id,obj:=range owner.Info.Uses{if obj==v&&!seenUses[id]{return fail("actual complete original singleton source references")}}
    }
    report:=source.archiveSource.graph.ownedSource.report
    if report==nil||report.StartupRoots==nil||!report.StartupRoots.Complete{return fail("actual full original startup inventory")}
    var request typedIROwnedArchivedRetainedRootRequest
    for _,row:=range report.StartupRoots.Packages{
        if row.Package!=errorSpec.Package{continue}
        if request.Owner!=""||checked.Ordinal<0||checked.Ordinal>=len(row.Initializers){return fail("unique actual selected original initializer ordinal")}
        init:=row.Initializers[checked.Ordinal]
        if init.GoFile!=errorSpec.GoFile||init.GoSHA256!=errorSpec.GoSHA256||init.SHA256!=errorSpec.RHSSHA256||
            init.Start!=rhs.Start||init.End!=rhs.End{return fail("actual retained startup root source bytes")}
        request=typedIROwnedArchivedRetainedRootRequest{row.Package,"variable_initializer",checked.Ordinal,init.Owner,init.GoFile,init.GoSHA256,init.SHA256}
    }
    if request.Owner==""{return fail("actual explicit original singleton retained root")}
    preview,e:=typedIROwnedArchivedObserveRetainedStartup(source,manifest,[]typedIROwnedArchivedRetainedRootRequest{request})
    if e!=nil{return nil,e}
    if preview==nil||preview.Status!="actual_retained_startup_cfg_observation_no_execution_or_omission_authority"||
        preview.Selection==nil||len(preview.Selection.Rows)!=1||len(preview.Stores)!=1||
        preview.Selection.Rows[0].initializer!=checked.initializer||preview.graph==nil||preview.scratch==nil||preview.bindings==nil||
        preview.Stores[0].Global!=checked.GlobalID||preview.Stores[0].Owner!=request.Owner{return fail("actual exact selected original singleton initializer CFG")}
    p,b,q:=preview.scratch,preview.bindings,preview.graph
    if b.Program!=p||b.Graph!=q||p.archiveStartupPreview!=preview.Selection||p.StockProfile!=nil||
        q.selectedSourceProgram!=source||q.archiveCutObservation==nil||q.archiveCutObservation.retainedStartup!=preview.Selection||
        len(q.archiveCutObservation.seen)!=0{return fail("same retained startup graph before explicit component demand")}
    roots:=[]typedIRRoot{};decls:=[]typedIRDiagnosticDeclaration{};seen:=map[*types.Func]bool{}
    for _,spec:=range specs{
        fn,row,e:=typedIRArchivedDetachedOriginalCheckedRoot(source,spec)
        if e!=nil{return nil,e}
        if seen[fn]{return fail("distinct actual explicit component source roots")}
        seen[fn]=true;roots=append(roots,typedIRRoot{Func:fn});decls=append(decls,row)
    }
    // Reuse actual graph expansion and common typed IR, not a second
    // source AST, source rewrite, or statement-by-statement Rust port.
    lowered:=map[*IRFunction]bool{}
    for _,f:=range p.Functions{lowered[f]=true}
    if e=q.AddRoots(roots);e!=nil{return nil,e}
    if e=b.AddConcreteBodies();e!=nil{return nil,e}
    if q.expanded!=len(q.instances)||len(q.archiveCutObservation.seen)!=0{return fail("no selected handwritten local component body")}
    for _,f:=range p.Functions{
        if f==nil||f.Instance==0||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil{return fail("actual ordinary generated component frame")}
        if !lowered[f]{if e=typedIROwnedV11LowerOneEntryIR(p,b,f);e!=nil{return nil,e}}
        if e=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    }
    actualRoots:=[]*IRFunction{}
    for _,root:=range roots{
        ids:=q.byOrigin[root.Func]
        if len(ids)!=1{return fail("actual unique selected ordinary component instance")}
        f:=p.Function(b.functions[ids[0]])
        if f==nil||f.Decl!=q.Instance(ids[0]).Decl||f.Body!=f.Decl.Body{return fail("actual checked source root frame")}
        actualRoots=append(actualRoots,f)
    }
    // The actual selected component reaches only one local package
    // singleton and the existing canonical errors.New plus stateless
    // little-endian read methods. No complete stock startup preparation
    // or ordinary whole-package emitter is enabled.
    p.StockProfile=source.StockProfile
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{return nil,e}
    local,e:=inventory.localRoots()
    if e!=nil||len(local)!=0{return fail("no additional interface dynamic component roots")}
    planner,e:=inventory.finish()
    if e!=nil{return nil,e}
    stock:=&preparedTypedIRStock{program:p,owner:planner,bindings:b,profile:p.StockProfile}
    dependency,e:=prepareTypedIRStockDependencyGraph(planner,p.StockProfile,typedIRStockErrorsSourceSpec())
    if e!=nil{return nil,e}
    owner:=dependency.owners["errors"]
    es,e:=checkTypedIRStockStartupSource(dependency,owner)
    if e!=nil{return nil,e}
    ctor,e:=proveTypedIRStockTextErrorConstructor(planner,es)
    if e!=nil{return nil,e}
    if ctor.exportedNew!=checked.constructor{return fail("same actual selected original fresh error constructor identity")}
    store:=preview.Stores[0]
    calls,stores,reads,endian:=0,0,0,0
    for _,f:=range p.Functions{
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Op==IRCallInterface||len(i.SelectCases)!=0{return fail("unsupported dynamic/concurrent component operation")}
            for _,id:=range i.Places{
                if id==0||int(id)>=len(f.Places){return fail("actual IR place")}
                reaches,valid:=typedIRArchivedSingletonPlaceReaches(f,id,store.Symbol)
                if !valid{return fail("actual complete component place parent graph")}
                if reaches{
                    if !typedIRArchivedSingletonDirectSymbolPlace(f,id,store.Symbol)||len(i.Places)!=1{return fail("actual direct selected singleton place")}
                    switch i.Op{
                    case IRStore:
                        if f.Instance!=store.Instance||bb.ID!=store.Block||j!=store.Instruction||i.Span!=store.Source||len(i.Inputs)!=1{return fail("actual sole selected original store")}
                        stores++
                    case IRLoad:if len(i.Results)!=1{return fail("actual singleton read")};reads++
                    default:return fail("unsupported singleton address or mutation")
                    }
                }else if f.Places[id].Kind==IRPlaceSymbol&&f.Places[id].Symbol!=0{
                    sym:=p.Symbols[f.Places[id].Symbol]
                    if sym.Global&&!sym.External{return fail("unexpected unselected original local global storage")}
                }
            }
            site,e:=typedIREndianPlanSite(p,b,f,i)
            if e!=nil{return nil,e}
            if site!=nil{
                if site.method!=nil&&(!site.method.owner.little||site.method.put||site.method.width!=4&&site.method.width!=8)||
                    site.global!=nil&&!site.global.little{return fail("actual canonical little-endian read-only component operations")}
                endian++;continue
            }
            if i.Symbol==0{continue}
            if int(i.Symbol)>=len(p.Symbols){return fail("actual checked component symbol")}
            sym:=p.Symbols[i.Symbol]
            if !sym.External{continue}
            if sym.Object!=checked.constructor||i.Op!=IRCall||f.Instance!=store.Instance||i.Span!=store.Source||
                i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||len(i.Inputs)!=1||len(i.Results)!=1{return fail("unexpected external component operation")}
            if e=stock.checkExternalInstance(i);e!=nil{return nil,e}
            if e=planner.recordStandardUse(f.Package,i.Symbol);e!=nil{return nil,e}
            operation,e:=planner.standardInterfaceCall(i.Symbol)
            if e!=nil||operation==nil||operation.kind!=typedIRStdErrorNew||operation.errorMethod!=ctor.method{return fail("actual canonical selected error constructor operation")}
            if bb.ID!=store.Block||j>=store.Instruction||bb.Instrs[store.Instruction].Inputs[0]!=i.Results[0]||typedIRCheckedTupleUseCounts(f)[i.Results[0]]!=1{
                return fail("actual sole original New result enters selected singleton store")
            }
            planner.demanded[ctor.method]=true;calls++
        }}
    }
    if calls!=1||stores!=1||reads==0||endian==0{return fail("complete actual selected singleton and endian operation census")}
    if e=planner.prepareStandardEndian(p.StockProfile,b);e!=nil{return nil,e}
    if e=dependency.revalidateSource();e!=nil{return nil,e}
    planner.stock=stock
    dynamic,e:=planner.dynamicMethodRoots()
    if e!=nil||len(dynamic)!=0{return fail("no additional selected dynamic component bodies")}
    if e=planner.bindDynamicMethods(b);e!=nil{return nil,e}
    for _,f:=range p.Functions{if e=verifyTypedIRFunction(p,f);e!=nil{return nil,e}}
    if e=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
    return &typedIRArchivedDetachedOriginalComponent{source:source,p:p,preview:preview,b:b,planner:planner,stock:stock,
        stockDependency:dependency,errorSource:checked,errorStore:store,roots:actualRoots,declarations:decls},nil
}

type typedIRArchivedOriginalNodeFrameReceipt struct{
    Instance IRInstanceID `json:"source_instance"`
    Declaration string `json:"original_declaration,omitempty"`
    GoFile string `json:"original_go_file"`
    GoSHA256 string `json:"original_go_sha256"`
    RustPath string `json:"actual_generated_rust_file"`
    RustStart,RustEnd int
    RustSHA256 string
}
func TestTypedIRArchivedOriginalNodePhysicalPrefixV2Component(t *testing.T){
    // The dedicated source-custody host supplies these three exact
    // paths. Ordinary package unit execution has no archived source
    // artifact, so it must not acquire one or replay an old workload.
    src,manifestPath,dst:=os.Getenv("RG_NODE_ORIGINAL_SOURCE"),os.Getenv("RG_NODE_OWNED_V11_MANIFEST"),os.Getenv("RG_NODE_LEAF_EMIT_OUT")
    if src==""&&manifestPath==""&&dst==""{t.Skip("explicit authenticated original node component inputs required")}
    fail:=func(where string,e error){t.Helper();t.Fatalf("actual original node component %s: %v",where,e)}
    for _,path:=range []string{src,manifestPath,dst}{
        if path==""||!filepath.IsAbs(path)||filepath.Clean(path)!=path{fail("canonical explicit absolute source/manifest/output",nil)}
    }
    raw,e:=os.ReadFile(manifestPath)
    if e!=nil||typedIRManualDigest(raw)!="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"{fail("exact existing original V11 source capture manifest",e)}
    owned,e:=prepareTypedIROwnedV7Input(src,manifestPath)
    if e!=nil||owned==nil||owned.archiveCut==nil{fail("actual original archived source manifest",e)}
    source,e:=loadTypedIRWithOwnedV7Intent(src,"./cmd/readonly_full_probe","omit","","","",false,nil,"","",true,owned)
    if e!=nil||source==nil||source.ownedV7!=owned{fail("actual original full archive source registry",e)}
    specs:=[]typedIRArchivedDetachedOriginalRoot{
        {"treedb.dev/internal/node","","NewNodeView","internal/node/node.go","44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33","050b3d39ab0f5e1ee4f47f08baacdffdd9c92e88aac83f51574c88753998c019"},
        {"treedb.dev/internal/node","Node","PageID","internal/node/node.go","44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33","27810c9de274c6f2fc3af3ee4df062c858158828418984e6dc180e98e3306338"},
        {"treedb.dev/internal/node","Node","Count","internal/node/node.go","44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33","e60712e46b58c7c33270c032b2b76a89bbba1d473c86271b614fcbd7f3a0bca7"},
        {"treedb.dev/internal/node","Node","leafColumnarPrefixV2ValueMetaAt","internal/node/leaf.go","a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0","421c55c43ab918affdca6902de11182088a0212230d3aebfb76ad180548778ba"},
        {"treedb.dev/internal/node","Node","leafColumnarPrefixV2RevisionAt","internal/node/leaf.go","a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0","f51d7dae7526993edf0ef26e79ec04b2caecf08b49d7274ce290767f68f09d6f"},
        {"treedb.dev/engine/page","","DecodePackedValuePtr","engine/page/page.go","912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40","60aa1af28936f5c1214dcec58f3f7b84bc1914a42e52dd4a71280672f98a507e"},
    }
    errorSpec:=typedIRArchivedCheckedSingletonErrorSpec{"treedb.dev/internal/node","ErrCorruptedNode","internal/node/node.go",
        "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33","fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6",
        "40aa7d934bc9e034c4556fdea0dc4d1f8c0fa0ac0db225aed9a2eb442f36e006"}
    component,e:=typedIRArchivedDetachedOriginalComponentFor(source,*owned.archiveCut,specs,errorSpec)
    if e!=nil||component==nil{fail("actual selected metadata/revision/packed source IR",e)}
    p,b:=component.p,component.b
    emitter:=irRustEmitter{p:p,interfaces:component.planner}
    if len(component.roots)!=6||component.stock!=component.planner.stock||!component.stock.matches(p,component.planner){fail("exact component scope",nil)}
    modules:=map[IRFileID]*strings.Builder{}
    out:=map[string][]byte{};roles:=map[string]string{}
    add:=func(path,role string,data []byte){
        if path==""||role==""||len(data)==0||out[path]!=nil||filepath.IsAbs(path)||filepath.Clean(path)!=path||strings.HasPrefix(path,"../"){fail("exact distinct physical output "+path,nil)}
        out[path]=append([]byte(nil),data...);roles[path]=role
    }
    moduleFor:=func(id IRFileID)*strings.Builder{
        if id==0||int(id)>=len(p.Files)||!typedIRManualRelative(p.Files[id].Path,".go"){fail("actual original Go counterpart",nil)}
        if modules[id]==nil{modules[id]=&strings.Builder{};modules[id].WriteString("// Actual original checked Go source counterpart: "+p.Files[id].Path+"\n")}
        return modules[id]
    }
    errSym:=p.Symbols[component.errorStore.Symbol]
    if !errSym.Global||errSym.External||errSym.Object!=component.errorSource.variable||errSym.Span.File==0{fail("actual selected error slot",nil)}
    errType,e:=emitter.rustType(errSym.Type);if e!=nil{fail("actual error type",e)}
    zero,e:=emitter.zero(errSym.Type);if e!=nil{fail("actual error zero",e)}
    fmt.Fprintf(moduleFor(errSym.Span.File),"thread_local! { pub(crate) static %s: crate::go_memory::Place<%s> = crate::go_memory::Place::new(%s); }\n",emitter.unqualified(errSym.ID),errType,zero)
    frames:=[]typedIRArchivedOriginalNodeFrameReceipt{}
    typeRoots:=[]IRTypeID{errSym.Type}
    var initFrame *IRFunction
    for _,f:=range p.Functions{
        if f.InitOwner{
            if initFrame!=nil||f.Instance!=component.errorStore.Instance{fail("one exact original retained initializer",nil)}
            initFrame=f
        }
        for _,id:=range append(append(append([]IRSymbolID{},f.Params...),f.Results...),f.Locals...){typeRoots=append(typeRoots,p.Symbols[id].Type)}
        if f.Receiver!=0{typeRoots=append(typeRoots,p.Symbols[f.Receiver].Type)}
        for _,v:=range f.Values[1:]{typeRoots=append(typeRoots,v.Type)}
        for _,place:=range f.Places[1:]{typeRoots=append(typeRoots,place.Type)}
        code,err:=emitter.function(f)
        if err!=nil||code==""{fail(fmt.Sprintf("actual common Rust function %d",f.Instance),err)}
        module:=moduleFor(f.File);row:=typedIRArchivedOriginalNodeFrameReceipt{Instance:f.Instance,GoFile:p.Files[f.File].Path,
            GoSHA256:typedIRManualDigest(p.Files[f.File].Source),RustPath:"src/go/"+strings.TrimSuffix(p.Files[f.File].Path,".go")+".rs",
            RustStart:module.Len(),RustEnd:module.Len()+len(code),RustSHA256:typedIRManualDigest([]byte(code))}
        if f.Decl!=nil{decl,err:=typedIRDiagnosticDeclarationFor(source,f.File,f.Decl);if err!=nil{fail("actual source declaration counterpart",err)};row.Declaration=decl.ID}
        frames=append(frames,row);module.WriteString(code)
    }
    if initFrame==nil{fail("actual selected original initializer frame",nil)}
    layouts,e:=emitter.memoryRecordModule(typeRoots)
    if e!=nil||layouts==""||typedIRUsesChannel(p,typeRoots){fail("actual common selected original nominal memory layout",e)}
    fmtAsset,e:=typedIRFmtRuntimeAssets(p.Compiler);if e!=nil{fail("actual common scalar runtime assets",e)}
    var root strings.Builder
    root.WriteString("#![allow(non_snake_case, non_camel_case_types, unused_mut, unused_variables, unused_assignments, dead_code, unused_imports)]\n")
    for _,a:=range []struct{name string;raw []byte}{
        {"typed_ir_runtime",[]byte(typedIRRustRuntime)},{"go_memory",[]byte(genericMemoryRuntime)},{"go_map",[]byte(genericMapRuntime)},
        {"go_callable",typedIRCallableRuntime()},{"go_interface",typedIRInterfaceRuntime},{"go_interface_std",typedIRInterfaceStdRuntime},
        {"go_fmt_scalar",fmtAsset},{"go_string_range",[]byte(genericStringRangeRuntime())},
        {"go_native_local_resource",typedIRManualLocalResourceRuntime},{"go_native_readonly_snapshot",typedIRManualReadonlySnapshotRuntime},
        {"go_native_owned_resource_lifecycle",typedIROwnedV7Runtime},{"go_native_visible_byte_input",typedIROwnedVisibleByteRuntime},
    }{
        add("src/"+a.name+".rs","compiler_runtime",a.raw);fmt.Fprintf(&root,"mod %s;\n",a.name)
    }
    add("src/go_exit.rs","compiler_runtime",typedIRGoexitRuntime);root.WriteString("#[path = \"go_exit.rs\"]\nmod typed_ir_goexit;\npub mod go_memory_types;\n")
    add("src/go_memory_types.rs","compiler_generated_selected_original_type_layouts",[]byte(layouts))
    license,patents:=licenses.Go1263();add("LICENSE-Go","compiler_runtime_license",license);add("PATENTS-Go","compiler_runtime_license",patents)
    fids:=[]int{};for id:=range modules{fids=append(fids,int(id))};sort.Ints(fids)
    byPackage:=map[IRPackageID][]string{}
    for _,n:=range fids{
        id:=IRFileID(n);file:=p.Files[id];rel:="go/"+strings.TrimSuffix(file.Path,".go")+".rs"
        add("src/"+rel,"compiler_generated_selected_original_source",[]byte(modules[id].String()))
        byPackage[file.Package]=append(byPackage[file.Package],rel)
    }
    pkgs:=[]int{};for id:=range byPackage{pkgs=append(pkgs,int(id))};sort.Ints(pkgs)
    for _,n:=range pkgs{id:=IRPackageID(n);fmt.Fprintf(&root,"mod %s {\n",emitter.packageName(id));for _,path:=range byPackage[id]{fmt.Fprintf(&root,"include!(%s);\n",quote(path))};root.WriteString("}\n")}
    // Bridge selects actual generated function symbols and exact actual
    // nominal ptr field identities. It does not implement metadata,
    // revision, or packed decoding. The explicit hand driver observes
    // inline vs pointer view from generated metadata on frozen bytes.
    fresh,pageID,count,meta,revision,packed:=component.roots[0],component.roots[1],component.roots[2],component.roots[3],component.roots[4],component.roots[5]
    if len(fresh.Params)!=1||len(fresh.Results)!=1||len(meta.Params)!=1||len(meta.Results)!=4||meta.Receiver==0||
        len(revision.Params)!=1||len(revision.Results)!=2||revision.Receiver==0||len(packed.Params)!=1||len(packed.Results)!=1||
        len(pageID.Params)!=0||len(pageID.Results)!=1||pageID.Receiver==0||len(count.Params)!=0||len(count.Results)!=1||count.Receiver==0{fail("actual bridge signature arity",nil)}
    handle,e:=emitter.rustType(p.Symbols[meta.Receiver].Type);if e!=nil{fail("actual local original Node pointer type",e)}
    for _,f:=range []*IRFunction{pageID,count,revision}{if p.Symbols[f.Receiver].Type!=p.Symbols[meta.Receiver].Type{fail("same actual original Node receiver type",nil)}}
    packedType:=p.Types[p.Symbols[packed.Results[0]].Type].Go
    rec,ok:=packedType.Underlying().(*types.Struct)
    if !ok||rec.NumFields()!=3{fail("actual original ValuePtr layout",nil)}
    fields:=[]string{"Offset","Length","FileID"};kinds:=[]types.BasicKind{types.Uint64,types.Uint32,types.Uint32}
    for j,name:=range fields{if rec.Field(j).Name()!=name||!types.Identical(rec.Field(j).Type(),types.Typ[kinds[j]]){fail("actual ordered ValuePtr field identity",nil)}}
    root.WriteString("mod node_bridge {\n")
    fmt.Fprintf(&root,"pub(crate) type NodeHandle = %s;\npub(crate) type Error = %s;\n",handle,errType)
    fmt.Fprintf(&root,"pub(crate) fn initialize() { %s(); }\n",emitter.symbol(initFrame.Symbol))
    fmt.Fprintf(&root,"pub(crate) fn fresh(data: crate::go_memory::Slice<u8>) -> NodeHandle { crate::go_memory::Ptr::new(%s(data)) }\n",emitter.symbol(fresh.Symbol))
    fmt.Fprintf(&root,"pub(crate) fn page_id(n: NodeHandle) -> u64 { %s(n) }\n",emitter.symbol(pageID.Symbol))
    fmt.Fprintf(&root,"pub(crate) fn count(n: NodeHandle) -> u16 { %s(n) }\n",emitter.symbol(count.Symbol))
    fmt.Fprintf(&root,"pub(crate) fn meta(n: NodeHandle,row:u16) -> (u8,i64,i64,Error) { %s(n,row) }\n",emitter.symbol(meta.Symbol))
    fmt.Fprintf(&root,"pub(crate) fn revision(n: NodeHandle,row:u16) -> (u64,Error) { %s(n,row) }\n",emitter.symbol(revision.Symbol))
    fmt.Fprintf(&root,"pub(crate) fn packed(data: crate::go_memory::Slice<u8>) -> (u64,u32,u32) { let p = %s(data); (p.%s,p.%s,p.%s) }\n",
        emitter.symbol(packed.Symbol),emitter.memoryFieldName(0,fields[0]),emitter.memoryFieldName(1,fields[1]),emitter.memoryFieldName(2,fields[2]))
    root.WriteString("}\nmod observation_driver;\nfn main() { observation_driver::run(); }\n")
    driver,e:=os.ReadFile("../../testdata/typed_ir/original_node_physical_prefixv2/observation_driver.rs")
    if e!=nil||typedIRManualDigest(driver)!="c99376e7c8a1ea55d304e0205a62d461d2b289ba6034d6d38d52325d78ba8f83"{fail("actual explicit hand observation driver asset",e)}
    add("src/observation_driver.rs","explicit_hand_physical_observation_driver",driver)
    add("src/main.rs","compiler_generated_explicit_component_observation_bridge",[]byte(root.String()))
    add("Cargo.toml","component_cargo_manifest",[]byte("[package]\nname = \"original_node_physical_prefixv2\"\nversion = \"0.0.0\"\nedition = \"2021\"\nautobins = false\n\n[[bin]]\nname = \"original_node_physical_prefixv2\"\npath = \"src/main.rs\"\n"))
    add("Cargo.lock","component_cargo_lock",[]byte("version = 4\n\n[[package]]\nname = \"original_node_physical_prefixv2\"\nversion = \"0.0.0\"\n"))
    physical:=[]typedIRProjectedHasNeutralPhysicalRow{}
    paths:=[]string{};for path:=range out{paths=append(paths,path)};sort.Strings(paths)
    for _,path:=range paths{physical=append(physical,typedIRProjectedHasNeutralPhysicalRow{path,typedIRManualDigest(out[path]),len(out[path]),roles[path]})}
    receipt:=struct{
        Schema,Status string
        SelectedOriginalRoots []typedIRDiagnosticDeclaration
        ActualGeneratedFrames []typedIRArchivedOriginalNodeFrameReceipt
        SelectedStartup *typedIROwnedArchivedRetainedStartupSelection
        ActualSingletonStore typedIROwnedArchivedRetainedStartupStore
        PhysicalFiles []typedIRProjectedHasNeutralPhysicalRow
        HandObservationDriver,GeneratedFullValueView,OriginalWholeStartupExecuted,RustExecuted bool
    }{"go2rust-archived-original-node-physical-prefixv2-component/v1","actual_checked_original_node_metadata_revision_packed_decoder_emission_not_executed",
        component.declarations,frames,component.preview.Selection,component.errorStore,physical,true,false,false,false}
    receiptRaw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{fail("actual emitted component receipt",e)}
    add("go2rust-original-node-physical-prefixv2-component.json","compiler_generated_selected_component_receipt",append(receiptRaw,'\n'))
    if e=component.stockDependency.revalidateSource();e!=nil{fail("final selected canonical source",e)}
    if e=typedIREndianStockProfile(source.StockProfile);e!=nil{fail("final selected canonical endian source",e)}
    if e=typedIROwnedV11RecheckSourceOnly(owned,source);e!=nil{fail("final original archive source",e)}
    checked,e:=source.archiveSource.output(dst);if e!=nil||checked!=dst{fail("actual fresh original archive output destination",e)}
    if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh output required",err)}
    parent,e:=filepath.EvalSymlinks(filepath.Dir(dst));if e!=nil||parent!=filepath.Dir(dst){fail("canonical fresh output parent",e)}
    stage,e:=os.MkdirTemp(parent,".original-node-component-");if e!=nil{fail("fresh staged component",e)};defer os.RemoveAll(stage)
    for path,data:=range out{target:=filepath.Join(stage,filepath.FromSlash(path));if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{fail("stage path",e)};if e=os.WriteFile(target,data,0600);e!=nil{fail("stage bytes",e)}}
    if e=typedIROwnedV11RecheckSourceOnly(owned,source);e!=nil{fail("final original source before publication",e)}
    if e=component.stockDependency.revalidateSource();e!=nil{fail("final canonical source before publication",e)}
    if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh destination changed",err)}
    if e=os.Rename(stage,dst);e!=nil{fail("publish actual selected component",e)}
    t.Logf("actual original node component emitted %d original frames, %d physical files, selected startup only",len(frames),len(out))
}
