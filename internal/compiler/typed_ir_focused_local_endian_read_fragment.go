package compiler

// Report-only private byte-descriptor fragment with one canonical
// existing endian read and a caller-owned error value. The original
// Go error global is source identity only; no Go package initialization
// or generated global storage is manufactured.
import (
    "bytes"
    "fmt"
    "go/types"
    "reflect"
    "regexp"
    "slices"
    "strings"
)

type typedIRFocusedEndianReadRuntimeSource struct{
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Source string `json:"source"`
}
type typedIRFocusedLocalEndianReadFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    CallerError typedIRFocusedMethodFragmentABI `json:"caller_error_abi"`
    CallerErrorParameter string `json:"caller_error_parameter"`
    ReadProof typedIRArchiveLocalEndianReadReceipt `json:"endian_read"`
    StockReceiverRustRecord string `json:"stock_receiver_rust_record"`
    StockSourceSHA256 map[string]string `json:"stock_source_sha256"`
    StockSelectedGoFiles []string `json:"stock_selected_go_files"`
    StockCompiledGoFiles []string `json:"stock_compiled_go_files"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    RuntimeSources []typedIRFocusedEndianReadRuntimeSource `json:"runtime_sources"`
    MetadataOnlyTypes []typedIRFocusedMethodFragmentMetadataType `json:"metadata_only_types,omitempty"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}
const typedIRFocusedEndianReadCallerError="_g_focused_caller_error"

type typedIRFocusedEndianReadSite struct{
    block IRBlockID
    index int
    instruction IRInstr
    kind uint8 // 1 receiver, 2 sampled method, 3 caller error load
}
type typedIRFocusedLocalEndianRead struct{
    p *IRProgram
    b *typedIRInstanceBindings
    f *IRFunction
    source *typedIRArchiveFocusEndianReadSource
    proof *typedIRArchiveLocalEndianReadReceipt
    sites map[[2]int]typedIRFocusedEndianReadSite
    rendered map[[2]int]bool
    parameterAdded bool
}
func(c *typedIRFocusedLocalEndianRead) owns(p *IRProgram,f *IRFunction)bool{
    return c!=nil&&p!=nil&&f!=nil&&c.p==p&&c.f==f&&c.b!=nil&&c.b.Program==p&&c.b.Graph!=nil&&
        c.source!=nil&&c.source.root!=nil&&c.source.root.owner!=nil&&c.source.root.owner.Info!=nil&&c.source.root.decl!=nil&&
        c.source.endianValue!=nil&&c.source.methodSelector!=nil&&c.source.selection!=nil&&c.source.cut!=nil&&
        f.Decl==c.source.root.decl&&f.Body==c.source.root.decl.Body&&
        c.source.root.owner.Info.Defs[c.source.root.decl.Name]==c.source.root.origin&&
        c.source.root.owner.Info.Uses[c.source.endianValue.Sel]==c.source.endian&&
        c.source.root.owner.Info.Uses[c.source.methodSelector.Sel]==c.source.method&&
        c.source.root.owner.Info.Selections[c.source.methodSelector]==c.source.selection&&
        c.proof!=nil&&!c.proof.EmissionAuthority&&!c.proof.StartupAuthority&&
        p.Entry==0&&len(p.InitPackages)==0&&len(p.TestRoots)==0&&len(p.Functions)==1&&p.Functions[0]==f
}
func(c *typedIRFocusedLocalEndianRead) parameter(p *IRProgram,f *IRFunction)(string,error){
    if !c.owns(p,f)||c.parameterAdded{return "",fmt.Errorf("different exact private endian read caller error parameter")}
    c.parameterAdded=true
    return typedIRFocusedEndianReadCallerError+": crate::go_interface::InterfaceValue",nil
}
func(c *typedIRFocusedLocalEndianRead) matches(site typedIRFocusedEndianReadSite,i IRInstr)bool{
    return c.owns(c.p,c.f)&&site.block!=0&&int(site.block)<len(c.f.Blocks)&&site.index>=0&&site.index<len(c.f.Blocks[site.block].Instrs)&&
        reflect.DeepEqual(i,site.instruction)&&reflect.DeepEqual(c.f.Blocks[site.block].Instrs[site.index],site.instruction)
}
func(c *typedIRFocusedLocalEndianRead) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    fail:=func(reason string)(string,bool,error){return "",true,irUnsupported(i.Span,"different private endian read site: %s",reason)}
    if c==nil{return "",false,nil}
    if !c.owns(e.p,e.fn)||e.focusedEndianRead!=c||e.interfaces!=nil||!c.parameterAdded{return fail("different actual private fragment owner")}
    key:=[2]int{int(e.block),e.instructionIndex}
    site,ok:=c.sites[key]
    if !ok{
        if i.Op==IRMethodRef{return fail("unproved stock method")}
        if i.Op==IRLoad{for _,id:=range i.Places{
            if id==0||int(id)>=len(e.fn.Places){return fail("invalid actual load place")}
            place:=e.fn.Places[id]
            if place.Symbol!=0&&int(place.Symbol)<len(e.p.Symbols)&&(e.p.Symbols[place.Symbol].External||e.p.Symbols[place.Symbol].Global){
                return fail("unproved global load")
            }
        }}
        return "",false,nil
    }
    if c.rendered[key]||!c.matches(site,i){return fail("different actual private frame credential")}
    if site.kind==3{
        if i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(e.fn.Places){
            return fail("different actual caller error load")
        }
        place:=e.fn.Places[i.Places[0]]
        if place.Kind!=IRPlaceSymbol||place.Symbol!=c.proof.CallerErrorSymbol||place.Symbol==0||int(place.Symbol)>=len(e.p.Symbols)||
            e.p.Symbols[place.Symbol].Object!=c.source.cut||!e.p.Symbols[place.Symbol].Global||e.p.Symbols[place.Symbol].External||
            place.Type==0||int(place.Type)>=len(e.p.Types)||!types.Identical(e.p.Types[place.Type].Go,types.Universe.Lookup("error").Type()){
            return fail("different actual checked caller error symbol/type")
        }
        c.rendered[key]=true
        return e.value(i.Results[0])+" = "+typedIRFocusedEndianReadCallerError+".clone();\n",true,nil
    }
    checked,err:=typedIREndianPlanSite(e.p,c.b,e.fn,i)
    if err!=nil{return "",true,err}
    if checked==nil||site.kind==1&&(i.Op!=IRLoad||checked.global==nil||checked.global.variable!=c.source.endian)||
        site.kind==2&&(i.Op!=IRMethodRef||checked.method==nil||checked.method.method!=c.source.method||checked.method.put||
        checked.method.width!=c.proof.StockWidth||i.Receiver!=IRReceiverCopy)||(site.kind!=1&&site.kind!=2){
        return fail("different actual canonical read site")
    }
    raw,handled,err:=e.standardEndianInstruction(i)
    if err!=nil{return "",true,err}
    if !handled||raw==""{return fail("ordinary endian renderer did not handle actual site")}
    c.rendered[key]=true
    return raw,true,nil
}

func emitTypedIRFocusedLocalEndianReadFragment(l *typedIRLoader,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusEndianReadSource,proof *typedIRArchiveLocalEndianReadReceipt,profile *typedIRStockProfile,
    idx *typedIRArchiveFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls,checkStock func(*types.Package)bool,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalEndianReadFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalEndianReadFragmentReceipt,error){return nil,fmt.Errorf("unproved private endian read fragment: %s",reason)}
    if l==nil||p==nil||p.Compiler==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||
        source.root.owner==nil||source.root.owner.Type==nil||source.root.raw.raw==nil||proof==nil||profile==nil||idx==nil||focus==nil||checkStock==nil||budget==nil||
        source.endian==nil||source.endian.Pkg()==nil||source.method==nil||source.cut==nil||proof.StartupAuthority||proof.EmissionAuthority||
        p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||len(p.Packages)!=2||len(p.Files)!=2||len(p.Packages[1].Globals)!=0||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||
        f.Receiver!=0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||p.IntBits!=64||len(p.StockPaths)!=2||!p.StockPaths["encoding/binary"]||!p.StockPaths["errors"]||
        len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||len(b.Graph.Instances())!=2||
        p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{
        return fail("different exact report-only private checked source/frame")
    }
    root:=source.root
    if root.owner.Info==nil||root.decl==nil||root.file==nil||root.origin==nil||root.row.Role!="function"||root.row.Generic||
        root.row.Status!="source_checked_unprobed"||p.SourcePackage(f.Package)!=root.owner||p.fileIDs[root.file]!=f.File||
        p.Files[f.File].AST!=root.file||p.Files[f.File].Path!=root.raw.logical||len(root.raw.raw)>8<<20||
        !bytes.Equal(p.Files[f.File].Source,root.raw.raw)||externalSHA(root.raw.raw)!=root.fileSHA{
        return fail("different actual checked physical declaration")
    }
    direct:=false;for _,pkg:=range root.owner.Type.Imports(){if pkg==source.endian.Pkg(){direct=true}}
    if !direct{return fail("stock object is not actual direct checked import")}
    ri:=b.Graph.Instance(f.Instance)
    if ri==nil||ri.External||ri.Origin!=root.origin||ri.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol{return fail("different actual root instance")}
    if err:=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err:=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    fresh,err:=typedIRArchiveFocusEndianReadSourceFor(l,root,idx,focus,source.sig,checkStock,budget)
    if err!=nil{return nil,err}
    if fresh==nil||fresh.root!=source.root||fresh.method!=source.method||fresh.endian!=source.endian||fresh.cut!=source.cut||
        fresh.call!=source.call||!reflect.DeepEqual(fresh,source){return fail("different reauthenticated actual checked companion const/error source")}
    source=fresh
    actual,err:=source.checkedIR(p,b,f,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,proof){return fail("different actual verified source/IR/error/descriptor proof")}
    cap:=&typedIRFocusedLocalEndianRead{p:p,b:b,f:f,source:source,proof:proof,sites:map[[2]int]typedIRFocusedEndianReadSite{},rendered:map[[2]int]bool{}}
    track:=func(row typedIRArchiveEndianReadPhysicalSite,kind uint8)bool{
        if row.Block==0||int(row.Block)>=len(f.Blocks)||row.Index<0||row.Index>=len(f.Blocks[row.Block].Instrs){return false}
        key:=[2]int{int(row.Block),row.Index};if _,ok:=cap.sites[key];ok{return false}
        op:=f.Blocks[row.Block].Instrs[row.Index]
        snapshot:=op
        snapshot.Inputs,snapshot.Results,snapshot.Places=slices.Clone(op.Inputs),slices.Clone(op.Results),slices.Clone(op.Places)
        snapshot.FieldPath=slices.Clone(op.FieldPath);snapshot.SelectCases=slices.Clone(op.SelectCases)
        snapshot.CompositeKeys=slices.Clone(op.CompositeKeys);for j:=range snapshot.CompositeKeys{snapshot.CompositeKeys[j]=slices.Clone(snapshot.CompositeKeys[j])}
        cap.sites[key]=typedIRFocusedEndianReadSite{row.Block,row.Index,snapshot,kind}
        return true
    }
    if !track(proof.StockReceiver,1)||!track(proof.StockCallable,2){return fail("missing exact checked stock preparation sites")}
    for _,cut:=range proof.CallerErrorLoads{if !track(cut,3){return fail("different actual direct caller error sites")}}
    if len(proof.CallerErrorLoads)==0||len(cap.sites)!=2+len(proof.CallerErrorLoads)||!cap.owns(p,f){return fail("incomplete exact render authority")}
    stock,err:=typedIREndianVariable(p,source.endian)
    if err!=nil||stock==nil{return fail("different actual canonical stock value")}
    place:=f.Places[proof.StockReceiver.Place]
    if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=source.endian||
        !p.Symbols[place.Symbol].Global||!p.Symbols[place.Symbol].External{return fail("different actual stock receiver symbol")}
    // Reuse canonical checked SDK inventory from the separately
    // qualified private endian append fragment. No heap profile is used.
    inventory,spec,err:=typedIRFocusedEndianAppendInventory(profile)
    if err!=nil{return nil,err}
    emitter:=irRustEmitter{p:p,focusedEndianRead:cap}
    shape,ok:=emitter.memoryShape(place.Type)
    if !ok||shape.Kind!=IRTypeStruct||len(shape.Fields)!=0{return fail("different actual stateless nominal stock receiver")}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8]);errType:=types.Universe.Lookup("error").Type()
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if len(p.Types)>256{return fail("different bounded private type roster")}
    for j:=1;j<len(p.Types);j++{
        t:=p.Types[j];if t.ID!=IRTypeID(j)||t.Go==nil{return fail("different actual private IR type")}
        if t.Go==types.Typ[types.Invalid]{
            info,e:=typedIRFocusedMethodInvalidLenMetadata(p,f,root,t.ID)
            if e!=nil{return nil,e};metadata=append(metadata,info);continue
        }
        switch{
        case typedIRArchiveEndianReadInteger(t.Go),typedIRArchiveEndianReadBool(t.Go),
            types.Identical(t.Go,byteSlice),types.Identical(t.Go,errType),types.Identical(t.Go,errType.Underlying()),
            types.Identical(t.Go,stock.receiver),types.Identical(t.Go,stock.receiver.Underlying()),
            types.Identical(t.Go,source.sig),types.Identical(t.Go,source.bound),types.Identical(t.Go,source.method.Type()):
        default:return fail("unproved private emitted concrete or metadata type")
        }
    }
    // Only the actual stateless stock receiver record is demanded by
    // the fragment. Interface, slice and callable types are existing
    // ordinary runtime carriers, not fabricated record layouts.
    for _,v:=range f.Values[1:]{if sh,yes:=emitter.memoryShape(v.Type);yes&&sh.Kind==IRTypeStruct&&v.Type!=place.Type{return fail("unexpected runtime record")}}
    for _,v:=range f.Places[1:]{if sh,yes:=emitter.memoryShape(v.Type);yes&&sh.Kind==IRTypeStruct&&v.Type!=place.Type{return fail("unexpected runtime place record")}}
    record:=emitter.memoryRecordName(place.Type)
    typesRust,handled,err:=emitter.memoryRecordDecl(place.Type)
    if err!=nil{return nil,err}
    if !handled||typesRust==""||len(typesRust)>16<<10{return fail("missing actual stateless record renderer")}
    abi:=func(id IRSymbolID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different actual fragment ABI symbol")}
        t:=p.Symbols[id].Type;goText,e:=budget.typeText(p.Types[t].Go);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        rt,e:=emitter.rustType(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        if e=budget.spendReceipt(0,goText,rt);e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rt},nil
    }
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{a,e:=abi(id);if e!=nil{return nil,e};params=append(params,a)}
    for _,id:=range f.Results{a,e:=abi(id);if e!=nil{return nil,e};results=append(results,a)}
    caller,e:=abi(proof.CallerErrorSymbol);if e!=nil{return nil,e}
    if caller.GoType!="error"||caller.RustType!="crate::go_interface::InterfaceValue"{return fail("different actual caller-owned error ABI")}
    typeCount:=len(p.Types)
    raw,err:=emitter.function(f)
    if err!=nil{return nil,err}
    symbol:=emitter.unqualified(f.Symbol)
    if !cap.parameterAdded||len(cap.rendered)!=len(cap.sites)||len(p.Types)!=typeCount||len(raw)==0||len(raw)>128<<10||
        !strings.HasPrefix(raw,"pub fn "+symbol+"(")||strings.Count(raw,typedIRFocusedEndianReadCallerError+".clone()")!=len(proof.CallerErrorLoads)||
        strings.Count(raw,fmt.Sprintf("u%d::from_%s_bytes(",source.width*8,map[bool]string{true:"le",false:"be"}[stock.little]))!=1||
        !strings.Contains(raw,"crate::go_memory_types::"+record){
        return fail("different complete private ordinary read/error/descriptor renderer")
    }
    assets:=[]typedIRFocusedMethodFragmentAsset{}
    runtimeSources:=[]typedIRFocusedEndianReadRuntimeSource{}
    needsPrimitive,needsCallable,needsInterface:=false,false,false
    for _,match:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(raw+typesRust,-1){
        switch match[1]{
        case "go_memory","go_memory_types":
        case "go_callable":needsCallable=true
        case "go_interface":needsInterface=true
        case "typed_ir_runtime":needsPrimitive=true
        default:return fail("unexpected private ordinary renderer module "+match[1])
        }
    }
    if !needsCallable||!needsInterface{return fail("missing actual callable/error runtime representation")}
    formatter,err:=typedIRFmtRuntimeAssets(l.c)
    if err!=nil{return nil,err}
    rawAssets:=[]struct{path string;raw []byte}{
        {"go_memory.rs",[]byte(genericMemoryRuntime)},
        {"go_callable.rs",typedIRCallableRuntime()},
        {"go_interface.rs",typedIRInterfaceRuntime},
        {"go_interface_std.rs",typedIRInterfaceStdRuntime},
        {"go_fmt_scalar.rs",formatter},
    }
    if needsPrimitive{rawAssets=append(rawAssets,struct{path string;raw []byte}{"typed_ir_runtime.rs",[]byte(typedIRRustRuntime)})}
    for _,item:=range rawAssets{
        hash:=externalSHA(item.raw)
        if err=budget.spendReceipt(1,item.path,hash,string(item.raw));err!=nil{return nil,err}
        assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:item.path,SHA256:hash})
        runtimeSources=append(runtimeSources,typedIRFocusedEndianReadRuntimeSource{Path:item.path,SHA256:hash,Source:string(item.raw)})
    }
    again,specAgain,err:=typedIRFocusedEndianAppendInventory(profile)
    if err!=nil{return nil,err}
    if !inventory.same(again)||!reflect.DeepEqual(spec,specAgain){return fail("different final actual pinned stock source inventory")}
    if err=budget.spendHash(len(root.raw.raw));err!=nil{return nil,err}
    if externalSHA(root.raw.raw)!=root.fileSHA||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different final physical root")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||row!=root.row{return fail("different final actual checked declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    finalSource,err:=typedIRArchiveFocusEndianReadSourceFor(l,root,idx,focus,source.sig,checkStock,budget)
    if err!=nil{return nil,err}
    if finalSource==nil||finalSource.method!=source.method||finalSource.cut!=source.cut||!reflect.DeepEqual(finalSource,source){return fail("different final actual checked companion source objects")}
    final,err:=finalSource.checkedIR(p,b,f,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(final,proof){return fail("different final actual source/IR descriptor/error proof")}
    for _,site:=range cap.sites{if !cap.matches(site,site.instruction){return fail("different final exact credential instruction")}}
    if err=budget.spendReceipt(0,raw,symbol,typesRust,record,typedIRFocusedEndianReadCallerError,inventory.goOrder,inventory.compiledOrder);err!=nil{return nil,err}
    for name,hash:=range spec.sources{if err=budget.spendReceipt(1,name,hash);err!=nil{return nil,err}}
    return &typedIRFocusedLocalEndianReadFragmentReceipt{Declaration:row,RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),
        TypesRust:typesRust,TypesRustSHA256:externalSHA([]byte(typesRust)),Params:params,Results:results,CallerError:caller,
        CallerErrorParameter:typedIRFocusedEndianReadCallerError,ReadProof:*proof,StockReceiverRustRecord:record,
        StockSourceSHA256:spec.sources,StockSelectedGoFiles:strings.Split(inventory.goOrder,"\x00"),
        StockCompiledGoFiles:strings.Split(inventory.compiledOrder,"\x00"),RuntimeAssets:assets,RuntimeSources:runtimeSources,MetadataOnlyTypes:metadata},nil
}


func typedIRObserveFocusedLocalEndianReadFragment(l *typedIRLoader,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusEndianReadSource,proof *typedIRArchiveLocalEndianReadReceipt,profile *typedIRStockProfile,
    idx *typedIRArchiveFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls,checkStock func(*types.Package)bool,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused endian read renderer interrupted")}}()
    receipt,err:=emitTypedIRFocusedLocalEndianReadFragment(l,p,b,f,source,proof,profile,idx,focus,checkStock,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private endian read fragment")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",EndianReadReceipt:receipt}
}
