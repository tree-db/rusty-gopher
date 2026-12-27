package compiler

// A bounded private trailer-style byte-descriptor fragment. The source
// and complete verified frame already establish exactly two appends and
// one sampled canonical fixed-width endian put. Only those two actual
// stock preparation rows enter the existing endian renderer. Ordinary
// selection, startup, provider and append-profile routes are unchanged.
import (
    "bytes"
    "fmt"
    "go/types"
    "reflect"
    "regexp"
    "slices"
    "strings"
)

type typedIRFocusedLocalEndianAppendFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    StockReceiverSymbol IRSymbolID `json:"stock_receiver_symbol"`
    StockReceiverPackage string `json:"stock_receiver_package"`
    StockReceiverName string `json:"stock_receiver_name"`
    StockReceiverGoType string `json:"stock_receiver_go_type"`
    StockReceiverRustRecord string `json:"stock_receiver_rust_record"`
    StockReceiverExternal bool `json:"stock_receiver_external"`
    StockReceiverGlobal bool `json:"stock_receiver_global"`
    StockReceiverPlace IRPlaceID `json:"stock_receiver_place"`
    StockReceiverSpan IRSpan `json:"stock_receiver_span"`
    StockLoadBlock IRBlockID `json:"stock_load_block"`
    StockLoadIndex int `json:"stock_load_index"`
    StockMethodSymbol IRSymbolID `json:"stock_method_symbol"`
    StockMethodBlock IRBlockID `json:"stock_method_block"`
    StockMethodIndex int `json:"stock_method_index"`
    StockMethodInstance IRInstanceID `json:"stock_method_instance"`
    StockSourceSHA256 map[string]string `json:"stock_source_sha256"`
    StockSelectedGoFiles []string `json:"stock_selected_go_files"`
    StockCompiledGoFiles []string `json:"stock_compiled_go_files"`
    HeapProfile string `json:"heap_profile"`
    HeapReceipt string `json:"heap_receipt"`
    HeapReceiptSHA256 string `json:"heap_receipt_sha256"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

type typedIRFocusedEndianAppendSite struct{
    block IRBlockID
    index int
    instruction IRInstr
}
type typedIRFocusedLocalEndianAppend struct{
    p *IRProgram
    b *typedIRInstanceBindings
    f *IRFunction
    source *typedIRArchiveFocusEndianAppendSource
    proof *typedIRArchiveLocalEndianAppendReceipt
    load,method typedIRFocusedEndianAppendSite
    rendered [2]bool
}
func(c *typedIRFocusedLocalEndianAppend) matches(p *IRProgram,f *IRFunction,site typedIRFocusedEndianAppendSite,i IRInstr)bool{
    return c!=nil&&p!=nil&&c.p==p&&f!=nil&&c.f==f&&c.b!=nil&&c.b.Program==p&&c.b.Graph!=nil&&
        c.source!=nil&&c.source.root!=nil&&c.source.root.owner!=nil&&c.source.root.owner.Info!=nil&&
        c.source.root.decl!=nil&&c.source.endianValue!=nil&&c.source.methodSelector!=nil&&c.source.selection!=nil&&f.Decl==c.source.root.decl&&f.Body==c.source.root.decl.Body&&
        c.source.root.owner.Info.Defs[c.source.root.decl.Name]==c.source.root.origin&&
        c.source.root.owner.Info.Uses[c.source.endianValue.Sel]==c.source.endian&&
        c.source.root.owner.Info.Uses[c.source.methodSelector.Sel]==c.source.method&&
        c.source.root.owner.Info.Selections[c.source.methodSelector]==c.source.selection&&
        c.proof!=nil&&!c.proof.EmissionAuthority&&!c.proof.StartupAuthority&&
        p.Entry==0&&len(p.InitPackages)==0&&len(p.TestRoots)==0&&len(p.Functions)==1&&p.Functions[0]==f&&
        site.block!=0&&int(site.block)<len(f.Blocks)&&site.index>=0&&site.index<len(f.Blocks[site.block].Instrs)&&
        reflect.DeepEqual(i,site.instruction)&&reflect.DeepEqual(f.Blocks[site.block].Instrs[site.index],site.instruction)
}
func(c *typedIRFocusedLocalEndianAppend) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    fail:=func(reason string)(string,bool,error){return "",true,irUnsupported(i.Span,"different private endian append site: %s",reason)}
    if c==nil{return "",false,nil}
    if e.p==nil||e.fn==nil||e.p!=c.p||e.fn!=c.f||e.focusedEndianAppend!=c||e.interfaces!=nil{return fail("different actual emitter owner")}
    which:=-1
    var site typedIRFocusedEndianAppendSite
    if e.block==c.load.block&&e.instructionIndex==c.load.index{which=0;site=c.load}
    if e.block==c.method.block&&e.instructionIndex==c.method.index{
        if which!=-1{return fail("overlapping stock sites")}
        which=1;site=c.method
    }
    if which<0{
        if i.Op==IRMethodRef{return fail("unproved stock method")}
        if i.Op==IRLoad{for _,id:=range i.Places{
            if id==0||int(id)>=len(e.fn.Places){return fail("invalid actual load place")}
            place:=e.fn.Places[id]
            if place.Symbol!=0&&int(place.Symbol)<len(e.p.Symbols)&&
                (e.p.Symbols[place.Symbol].External||e.p.Symbols[place.Symbol].Global){return fail("unproved global load")}
        }}
        return "",false,nil
    }
    if c.rendered[which]||e.focusedEndianAppend!=c||e.interfaces!=nil||!c.matches(e.p,e.fn,site,i){
        return fail("different actual private frame credential")
    }
    checked,err:=typedIREndianPlanSite(e.p,c.b,e.fn,i)
    if err!=nil{return "",true,err}
    if checked==nil||which==0&&(i.Op!=IRLoad||checked.global==nil||checked.global.variable!=c.source.endian)||
        which==1&&(i.Op!=IRMethodRef||checked.method==nil||checked.method.method!=c.source.method||!checked.method.put||
        int64(checked.method.width)!=c.proof.Width||i.Receiver!=IRReceiverCopy){return fail("different canonical endian site")}
    raw,handled,err:=e.standardEndianInstruction(i)
    if err!=nil{return "",true,err}
    if !handled||raw==""{return fail("ordinary endian renderer did not handle actual site")}
    c.rendered[which]=true
    return raw,true,nil
}

func typedIRFocusedEndianAppendInventory(profile *typedIRStockProfile)(*typedIRStockInventoryReceipt,typedIRStockInventorySpec,error){
    spec:=typedIRStockInventorySpec{path:"encoding/binary",name:"binary",sources:map[string]string{},
        selected:[]string{"binary.go","native_endian_little.go","varint.go"}}
    for _,item:=range typedIREndianSourceFiles(){spec.sources[item.file]=item.sum}
    if err:=typedIREndianStockProfile(profile);err!=nil{return nil,spec,err}
    receipt,err:=authenticateTypedIRStockInventory(profile,spec)
    return receipt,spec,err
}
func typedIRFocusedEndianAppendHeapProfile(profile *typedIRStockProfile,mode string)(string,[]byte,string,string,error){
    if profile==nil||mode!=heapMode{return "",nil,"","",fmt.Errorf("missing actual explicit private heap profile")}
    return verifiedHeapProfileFromEnvironment(mode,map[string]string{
        "GOVERSION":profile.GoVersion,"GOOS":profile.GoOS,"GOARCH":profile.GoArch,"GOAMD64":profile.GoAMD64,
        "GOEXPERIMENT":profile.GoExperiment,"GOFLAGS":profile.GoFlags,"GOROOT":profile.GoRoot,
    })
}

func emitTypedIRFocusedLocalEndianAppendFragment(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusEndianAppendSource,proof *typedIRArchiveLocalEndianAppendReceipt,
    profile *typedIRStockProfile,mode,main string,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalEndianAppendFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalEndianAppendFragmentReceipt,error){return nil,fmt.Errorf("unproved private endian append fragment: %s",reason)}
    if p==nil||p.Compiler==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||
        source.root.owner==nil||source.root.owner.Type==nil||source.root.raw.raw==nil||proof==nil||
        source.endian==nil||source.endian.Pkg()==nil||source.method==nil||
        proof.StartupAuthority||proof.EmissionAuthority||budget==nil||mode!=heapMode||profile==nil||main==""||
        p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||f.Receiver!=0||f.InitOwner||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||p.IntBits!=64||len(p.StockPaths)!=1||!p.StockPaths["encoding/binary"]||
        len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||len(b.Graph.Instances())!=2||
        len(f.Blocks)>257||len(f.Values)>4097||len(f.Places)>4097||
        p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{
        return fail("different exact report-only private frame or requested heap profile")
    }
    root:=source.root
    if root.owner.Info==nil||root.decl==nil||root.file==nil||root.origin==nil||root.row.Role!="function"||
        root.row.Generic||root.row.Status!="source_checked_unprobed"||p.SourcePackage(f.Package)!=root.owner||
        p.fileIDs[root.file]!=f.File||p.Files[f.File].AST!=root.file||p.Files[f.File].Path!=root.raw.logical||
        len(root.raw.raw)>8<<20||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){
        return fail("different actual checked physical declaration")
    }
    direct:=false
    for _,pkg:=range root.owner.Type.Imports(){if pkg==source.endian.Pkg(){direct=true}}
    if !direct{return fail("stock object is not the actual direct checked import")}
    rootInstance:=b.Graph.Instance(f.Instance)
    if rootInstance==nil||rootInstance.External||rootInstance.Origin!=root.origin||rootInstance.Decl!=root.decl||
        b.functions[f.Instance]!=f.Symbol{return fail("different exact private root graph instance")}
    // Reuse the full actual physical source/SSA chain and ordinary
    // verifier. Never accept the diagnostic JSON as a credential.
    actual,err:=source.checkedIR(p,b,f,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,proof){return fail("different actual verified endian append proof")}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    if proof.StockReceiverPlace==0||int(proof.StockReceiverPlace)>=len(f.Places){return fail("missing actual stock symbol place")}
    place:=f.Places[proof.StockReceiverPlace]
    if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Parent!=0||place.Base!=0||
        place.Index!=0||len(place.Field)!=0||place.Type==0||int(place.Type)>=len(p.Types){return fail("different unprojected stock symbol place")}
    stockSymbol:=p.Symbols[place.Symbol]
    if stockSymbol.Kind!=IRSymbolVar||stockSymbol.Object!=source.endian||!stockSymbol.External||!stockSymbol.Global||
        stockSymbol.Type!=place.Type||p.Types[place.Type].Go==nil||!types.Identical(p.Types[place.Type].Go,source.endian.Type()){
        return fail("different actual canonical imported global symbol")
    }
    cap:=&typedIRFocusedLocalEndianAppend{p:p,b:b,f:f,source:source,proof:proof}
    sites:=0
    for _,block:=range f.Blocks[1:]{for index,op:=range block.Instrs{
        site,e:=typedIREndianPlanSite(p,b,f,op);if e!=nil{return nil,e};if site==nil{continue}
        sites++
        snapshot:=op
        snapshot.Inputs,snapshot.Results,snapshot.Places=slices.Clone(op.Inputs),slices.Clone(op.Results),slices.Clone(op.Places)
        snapshot.FieldPath=slices.Clone(op.FieldPath)
        snapshot.SelectCases=slices.Clone(op.SelectCases)
        snapshot.CompositeKeys=slices.Clone(op.CompositeKeys)
        for k:=range snapshot.CompositeKeys{snapshot.CompositeKeys[k]=slices.Clone(snapshot.CompositeKeys[k])}
        point:=typedIRFocusedEndianAppendSite{block.ID,index,snapshot}
        if site.global!=nil&&site.global.variable==source.endian&&cap.load.block==0&&site.symbol==place.Symbol&&
            len(op.Places)==1&&op.Places[0]==proof.StockReceiverPlace&&len(op.Results)==1&&op.Results[0]==proof.StockReceiverValue{
            cap.load=point
        }else if site.method!=nil&&site.method.method==source.method&&cap.method.block==0&&site.method.put&&
            op.Instance==proof.StockInstance&&len(op.Results)==1&&op.Results[0]==proof.StockCallableValue&&
            op.Receiver==IRReceiverCopy&&int64(site.method.width)==proof.Width{
            cap.method=point
        }else{return fail("different exact stock preparation inventory")}
    }}
    if sites!=2||cap.load.block==0||cap.method.block==0||cap.load.block!=cap.method.block||cap.load.index>=cap.method.index||
        !cap.matches(p,f,cap.load,cap.load.instruction)||!cap.matches(p,f,cap.method,cap.method.instruction){
        return fail("missing exact two ordered stock preparation sites")
    }
    inventory,spec,err:=typedIRFocusedEndianAppendInventory(profile)
    if err!=nil{return nil,err}
    classes,heapReceipt,goFlag,goRoot,err:=typedIRFocusedEndianAppendHeapProfile(profile,mode)
    if err!=nil{return nil,err}
    if classes==""||len(heapReceipt)==0||len(heapReceipt)>16<<10||goFlag!=heapBuildFlag||goRoot!=profile.GoRoot{
        return fail("different actual authenticated heap source receipt")
    }
    // The actual receiver is a single stateless nominal checked stock
    // record. Ordinary memoryRecordDecl supplies that same ABI; no
    // projected or handwritten receiver representation.
    emitter:=irRustEmitter{p:p,focusedEndianAppend:cap}
    owner,err:=typedIREndianVariable(p,source.endian)
    if err!=nil||owner==nil{return fail("different actual stock record owner")}
    shape,ok:=emitter.memoryShape(place.Type)
    if !ok||shape.Kind!=IRTypeStruct||len(shape.Fields)!=0{return fail("different actual stateless nominal stock record")}
    for _,v:=range f.Values[1:]{
        if sh,yes:=emitter.memoryShape(v.Type);yes&&sh.Kind==IRTypeStruct&&v.Type!=place.Type{return fail("unexpected additional runtime record")}
    }
    for _,v:=range f.Places[1:]{
        if sh,yes:=emitter.memoryShape(v.Type);yes&&sh.Kind==IRTypeStruct&&v.Type!=place.Type{return fail("unexpected additional record place")}
    }
    for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{
        if id==0||int(id)>=len(p.Symbols){return fail("different actual private slot")}
        if sh,yes:=emitter.memoryShape(p.Symbols[id].Type);yes&&sh.Kind==IRTypeStruct{return fail("unexpected local record slot")}
    }}
    typeText,err:=budget.typeText(owner.receiver)
    if err!=nil{return nil,err}
    record:=emitter.memoryRecordName(place.Type)
    typesRust,handled,err:=emitter.memoryRecordDecl(place.Type)
    if err!=nil{return nil,err}
    if !handled||typesRust==""||len(typesRust)>16<<10{return fail("missing bounded actual ordinary stock record renderer")}

    // Only the exact disposable renderer reads these authenticated
    // classes. Never set ordinary loader append options or emit project
    // state. Restore even a renderer refusal/panic.
    p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName=classes,goRoot,mode
    defer func(){p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName="","",""}()
    typeCount:=len(p.Types)
    raw,err:=emitter.function(f)
    if err!=nil{return nil,err}
    symbol:=emitter.unqualified(f.Symbol)
    if !cap.rendered[0]||!cap.rendered[1]||len(p.Types)!=typeCount||len(raw)==0||len(raw)>128<<10||
        !strings.HasPrefix(raw,"pub fn "+symbol+"(")||strings.Count(raw,".append_slice(")!=2||
        strings.Count(raw,"crate::go_memory::qualified_heap_capacity")!=2||
        strings.Count(raw,".to_"+map[bool]string{true:"le",false:"be"}[owner.little]+"_bytes()")!=1||
        !strings.Contains(raw,"crate::go_memory_types::"+record){
        return fail("different complete actual existing append/endian renderer")
    }
    assets:=[]typedIRFocusedMethodFragmentAsset{
        {Path:"go_memory.rs",SHA256:externalSHA([]byte(genericMemoryRuntime))},
        {Path:"go_callable.rs",SHA256:externalSHA(typedIRCallableRuntime())},
    }
    usedRuntime:=false
    for _,match:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(raw,-1){
        switch match[1]{
        case "go_memory","go_memory_types","go_callable":
        case "typed_ir_runtime":usedRuntime=true
        default:return fail("unexpected ordinary renderer module "+match[1])
        }
    }
    if usedRuntime{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"typed_ir_runtime.rs",SHA256:externalSHA([]byte(typedIRRustRuntime))})}
    again,specAgain,err:=typedIRFocusedEndianAppendInventory(profile)
    if err!=nil{return nil,err}
    finalClasses,finalReceipt,finalFlag,finalRoot,err:=typedIRFocusedEndianAppendHeapProfile(profile,mode)
    if err!=nil{return nil,err}
    if !inventory.same(again)||!reflect.DeepEqual(spec,specAgain)||classes!=finalClasses||
        !bytes.Equal(heapReceipt,finalReceipt)||goFlag!=finalFlag||goRoot!=finalRoot{
        return fail("different final authenticated stock or heap sources")
    }
    if err=budget.spendHash(len(root.raw.raw));err!=nil{return nil,err}
    if externalSHA(root.raw.raw)!=root.fileSHA||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different final physical checked source")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(&typedIRLoader{c:p.Compiler},root.owner,root.file,
        root.raw,root.decl,main,root.fileSHA,budget.spendHash,budget.typeText)
    if err!=nil{return nil,err}
    final,err:=source.checkedIR(p,b,f,budget)
    if err!=nil{return nil,err}
    if row!=root.row||!reflect.DeepEqual(final,proof)||!cap.matches(p,f,cap.load,cap.load.instruction)||
        !cap.matches(p,f,cap.method,cap.method.instruction){return fail("different final private checked declaration/frame")}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    if err=budget.spendReceipt(0,raw,symbol,typesRust,record,typeText,string(heapReceipt),mode,
        source.endian.Pkg().Path(),source.endian.Name());err!=nil{return nil,err}
    for name,hash:=range spec.sources{if err=budget.spendReceipt(1,name,hash);err!=nil{return nil,err}}
    for _,asset:=range assets{if err=budget.spendReceipt(1,asset.Path,asset.SHA256);err!=nil{return nil,err}}
    if err=budget.spendReceipt(2*len(spec.selected),inventory.goOrder,inventory.compiledOrder);err!=nil{return nil,err}
    return &typedIRFocusedLocalEndianAppendFragmentReceipt{
        Declaration:row,RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:typesRust,TypesRustSHA256:externalSHA([]byte(typesRust)),
        StockReceiverSymbol:place.Symbol,StockReceiverPackage:source.endian.Pkg().Path(),StockReceiverName:source.endian.Name(),
        StockReceiverGoType:typeText,StockReceiverRustRecord:record,StockReceiverExternal:stockSymbol.External,StockReceiverGlobal:stockSymbol.Global,
        StockReceiverPlace:place.ID,StockReceiverSpan:place.Span,StockLoadBlock:cap.load.block,StockLoadIndex:cap.load.index,
        StockMethodSymbol:cap.method.instruction.Symbol,StockMethodBlock:cap.method.block,StockMethodIndex:cap.method.index,
        StockMethodInstance:cap.method.instruction.Instance,StockSourceSHA256:spec.sources,
        StockSelectedGoFiles:strings.Split(inventory.goOrder,"\x00"),StockCompiledGoFiles:strings.Split(inventory.compiledOrder,"\x00"),
        HeapProfile:mode,HeapReceipt:string(heapReceipt),HeapReceiptSHA256:externalSHA(heapReceipt),RuntimeAssets:assets,
    },nil
}

func typedIRObserveFocusedLocalEndianAppendFragment(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusEndianAppendSource,proof *typedIRArchiveLocalEndianAppendReceipt,
    profile *typedIRStockProfile,mode,main string,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refusal:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refusal("private focused endian append renderer interrupted")}}()
    receipt,err:=emitTypedIRFocusedLocalEndianAppendFragment(p,b,f,source,proof,profile,mode,main,budget)
    if err!=nil{return refusal(err.Error())}
    if receipt==nil{return refusal("missing actual private endian append fragment receipt")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",EndianAppendReceipt:receipt}
}
