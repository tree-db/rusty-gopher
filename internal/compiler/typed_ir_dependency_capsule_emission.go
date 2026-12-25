package compiler

// Physical capture and final receipt of the explicit fixed dependency
// capsule. All call sites, original source expressions, sampled
// operands and startup actions come from the already verified actual
// source/IR/provider transaction, not generated-text recognition.

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)

type typedIRDependencyCapsuleSiteKey struct {
    caller IRSymbolID
    block IRBlockID
    index int
}
type typedIRDependencyCapsuleExpectedSite struct {
    function *IRFunction
    expression ast.Expr
    role string
    instruction IRInstr
    span IRSpan
}
type typedIRDependencyCapsuleEmittedSite struct {
    site *typedIRDependencyCapsuleExpectedSite
    file IRFileID
    rustSymbol string
    start,end int
    digest string
}
type typedIRDependencyCapsuleCallEmission struct {
    program *preparedTypedIRDependencyCapsules
    function *IRFunction
    file IRFileID
    functionStart int
    rustSymbol string
}
type typedIRDependencyCapsuleEmittedAction struct {
    Owner typedIRFixedInitOwnerID `json:"owner"`
    Unit string `json:"unit"`
    Action string `json:"action"`
    Start int `json:"rust_start"`
    End int `json:"rust_end"`
    SHA256 string `json:"rust_sha256"`
}

func(r *preparedTypedIRDependencyCapsules) makeSites()(map[typedIRDependencyCapsuleSiteKey]*typedIRDependencyCapsuleExpectedSite,error){
    if r==nil||r.program==nil||r.bindings==nil||r.crc==nil||r.crc.calls==nil||r.textErrors==nil||r.endian==nil{
        return nil,fmt.Errorf("missing actual selected dependency capsule operation site receipts")
    }
    p:=r.program
    out:=map[typedIRDependencyCapsuleSiteKey]*typedIRDependencyCapsuleExpectedSite{}
    add:=func(f *IRFunction,block IRBlockID,index int,expr ast.Expr,role string)error{
        if f==nil||p.Function(f.Symbol)!=f||expr==nil||role==""||block==0||int(block)>=len(f.Blocks)||
            f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs){
            return fmt.Errorf("different actual dependency capsule physical operation site")
        }
        span:=p.SpanNode(expr)
        if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source){
            return fmt.Errorf("missing actual selected capsule physical source expression")
        }
        i:=f.Blocks[block].Instrs[index]
        if i.Span.File!=span.File||i.Span.Start<0||i.Span.End<i.Span.Start||
            i.Span.End>len(p.Files[span.File].Source){return fmt.Errorf("different actual sampled capsule instruction source")}
        key:=typedIRDependencyCapsuleSiteKey{f.Symbol,block,index}
        if out[key]!=nil{return fmt.Errorf("duplicate actual selected dependency capsule operation")}
        out[key]=&typedIRDependencyCapsuleExpectedSite{function:f,expression:expr,role:role,
            instruction:typedIRMethodSiteCloneInstruction(i),span:span}
        return nil
    }
    for _,call:=range r.crc.calls.sites{
        site:=call.site
        if site==nil||site.origin==nil||call.root==nil{return nil,fmt.Errorf("missing actual selected CRC call site")}
        if err:=add(site.caller,site.block,site.index,site.expression,"crc32-call-"+site.origin.Name());err!=nil{return nil,err}
        if call.readonly==nil{
            root:=call.root
            if root.site!=site{return nil,fmt.Errorf("different actual selected CRC root site")}
            if err:=add(site.caller,root.constantProducer.block,root.constantProducer.index,site.expression,"crc32-root-polynomial");err!=nil{return nil,err}
            if len(site.instruction.Inputs)!=1{return nil,fmt.Errorf("different actual selected CRC polynomial sample")}
            op,position,ok:=typedIRSelectedCRC32Producer(site.caller,site.instruction.Inputs[0])
            if !ok{return nil,fmt.Errorf("missing actual selected CRC polynomial producer")}
            if position!=root.constantProducer{
                if op.Op!=IRConvert{return nil,fmt.Errorf("different actual selected CRC polynomial conversion")}
                if err:=add(site.caller,position.block,position.index,site.expression,"crc32-root-polynomial-convert");err!=nil{return nil,err}
            }
            if err:=add(site.caller,site.block,root.storeIndex,site.expression,"crc32-root-store");err!=nil{return nil,err}
        }else{
            if err:=add(site.caller,call.readonly.producer.block,call.readonly.producer.index,site.expression,"crc32-readonly-root-load");err!=nil{return nil,err}
        }
    }
    for _,call:=range r.textErrors.sites{
        site:=call.site
        if site==nil{return nil,fmt.Errorf("missing actual selected text error call")}
        if err:=add(site.caller,site.block,site.index,site.expression,"errors-new");err!=nil{return nil,err}
        if call.initializer!=nil{
            if err:=add(site.caller,call.initializer.block,call.initializer.storeIndex,site.expression,"errors-new-init-store");err!=nil{return nil,err}
        }
    }
    for _,call:=range r.endian.sites{
        site:=call.site
        if site==nil||call.call==nil{return nil,fmt.Errorf("missing actual selected little endian call")}
        role:="little-endian"
        if call.put{role="little-endian-put"}
        if err:=add(site.function,site.block,call.loadIndex,call.call,role+"-value-load");err!=nil{return nil,err}
        if err:=add(site.function,site.block,site.instructionIndex,call.call,role+"-method");err!=nil{return nil,err}
        if err:=add(site.function,site.block,call.invokeIndex,call.call,role+"-invoke");err!=nil{return nil,err}
    }
    if r.values!=nil{if err:=r.values.appendSites(add);err!=nil{return nil,err}}
    if r.lexical!=nil{if err:=r.lexical.appendSites(add);err!=nil{return nil,err}}
    if r.parseUint!=nil{if err:=r.parseUint.appendSites(add);err!=nil{return nil,err}}
    if p.boundedSpreadAppend!=nil{if err:=p.boundedSpreadAppend.appendSites(add);err!=nil{return nil,err}}
    if r.resource!=nil{if err:=r.resource.appendSites(add);err!=nil{return nil,err}}
    if p.manualLocalResourcePlan!=nil{if err:=p.manualLocalResourcePlan.appendSites(add);err!=nil{return nil,err}}
    if len(out)==0{return nil,fmt.Errorf("missing actual fixed dependency capsule physical operation census")}
    return out,nil
}

func(r *preparedTypedIRDependencyCapsules) prepareSites()error{
    if r.sites!=nil{return fmt.Errorf("repeated actual fixed dependency capsule site preparation")}
    sites,err:=r.makeSites();if err!=nil{return err}
    r.sites=sites
    return nil
}
func(r *preparedTypedIRDependencyCapsules) revalidateSites()error{
    now,err:=r.makeSites();if err!=nil{return err}
    if len(now)!=len(r.sites){return fmt.Errorf("different actual fixed dependency capsule site census")}
    for key,want:=range now{
        a:=r.sites[key]
        if a==nil||a.function!=want.function||a.expression!=want.expression||a.role!=want.role||
            a.span!=want.span||!reflect.DeepEqual(a.instruction,want.instruction){
            return fmt.Errorf("different actual retained dependency capsule operation site")
        }
    }
    return nil
}

func(p *IRProgram) beginDependencyCapsuleEmission(q *typedIRInterfacePlanner)error{
    if p==nil{return fmt.Errorf("missing fixed dependency capsule output")}
    if p.dependencyCapsuleInput==nil{
        if p.dependencyCapsuleProgram!=nil{return fmt.Errorf("unowned fixed dependency capsule output")}
        return nil
    }
    r:=p.dependencyCapsuleProgram
    if r==nil||r.planner!=q||r.started||r.finished||r.emitted!=nil||r.carrierPhysical!=nil||len(r.startup)!=0{
        return fmt.Errorf("different actual fixed dependency capsule emitter")
    }
    if err:=r.revalidate();err!=nil{return err}
    p.capsuleProgress.phase("capsule.emit_bodies")
    r.emitted=map[typedIRDependencyCapsuleSiteKey]typedIRDependencyCapsuleEmittedSite{}
    carrier,err:=newTypedIRManualResourceCarrierPhysical(r);if err!=nil{return err}
    r.carrierPhysical=carrier
    r.started=true
    return nil
}

func(p *IRProgram) dependencyCapsuleCapture(f *IRFunction,file IRFileID,start int,symbol string)(*typedIRDependencyCapsuleCallEmission,error){
    if p==nil||p.dependencyCapsuleInput==nil{return nil,nil}
    r:=p.dependencyCapsuleProgram
    if r==nil||!r.started||r.finished||f==nil||p.Function(f.Symbol)!=f||file!=f.File||start<0||symbol==""{
        return nil,fmt.Errorf("different actual fixed dependency capsule counterpart")
    }
    for key,site:=range r.sites{
        if key.caller!=f.Symbol{continue}
        if site==nil||site.function!=f{return nil,fmt.Errorf("different actual selected capsule caller identity")}
        return &typedIRDependencyCapsuleCallEmission{program:r,function:f,file:file,functionStart:start,rustSymbol:symbol},nil
    }
    if r.carrierPhysical!=nil&&r.carrierPhysical.contains(f){
        return &typedIRDependencyCapsuleCallEmission{program:r,function:f,file:file,functionStart:start,rustSymbol:symbol},nil
    }
    return nil,nil
}
func(c *typedIRDependencyCapsuleCallEmission) record(e irRustEmitter,block IRBlockID,index int,i IRInstr,relative int,rendered string)error{
    if c==nil||c.program==nil||e.p==nil||e.fn==nil||c.program!=e.p.dependencyCapsuleProgram||
        c.program.planner!=e.interfaces||c.function!=e.fn||c.file!=e.fn.File||
        c.rustSymbol!=e.unqualified(e.fn.Symbol)||relative<0||!c.program.started||c.program.finished{
        return fmt.Errorf("different actual dependency capsule emitted caller")
    }
    if c.program.carrierPhysical!=nil{
        if err:=c.program.carrierPhysical.record(c,e,block,index,i.Span,false,relative,rendered);err!=nil{return err}
    }
    key:=typedIRDependencyCapsuleSiteKey{e.fn.Symbol,block,index}
    site:=c.program.sites[key]
    if site==nil{return nil}
    if site.function!=e.fn||!reflect.DeepEqual(site.instruction,typedIRMethodSiteCloneInstruction(i))||rendered==""{
        return fmt.Errorf("different actual dependency capsule emitted instruction")
    }
    if _,ok:=c.program.emitted[key];ok{return fmt.Errorf("duplicate actual dependency capsule emitted instruction")}
    start:=c.functionStart+relative
    c.program.emitted[key]=typedIRDependencyCapsuleEmittedSite{site:site,file:c.file,rustSymbol:c.rustSymbol,
        start:start,end:start+len(rendered),digest:typedIRManualDigest([]byte(rendered))}
    return nil
}

func typedIRDependencyCapsuleRustPath(p *IRProgram,file IRFileID)(string,error){
    if p==nil||file==0||int(file)>=len(p.Files)||p.Files[file].ID!=file||!strings.HasSuffix(p.Files[file].Path,".go"){
        return "",fmt.Errorf("missing actual selected capsule source counterpart")
    }
    return "src/go/"+strings.TrimSuffix(p.Files[file].Path,".go")+".rs",nil
}

func(p *IRProgram) verifyDependencyCapsulePhysicalSites(out map[string][]byte)error{
    if p==nil||p.dependencyCapsuleInput==nil{return nil}
    r:=p.dependencyCapsuleProgram
    if r==nil||!r.started||len(r.emitted)!=len(r.sites){return fmt.Errorf("incomplete actual dependency capsule physical operation census")}
    keys:=make([]typedIRDependencyCapsuleSiteKey,0,len(r.sites))
    for key:=range r.sites{keys=append(keys,key)}
    sort.Slice(keys,func(i,j int)bool{
        a,b:=r.emitted[keys[i]],r.emitted[keys[j]]
        if a.file!=b.file{return a.file<b.file}
        return a.start<b.start
    })
    ends:=map[IRFileID]int{}
    for _,key:=range keys{
        want:=r.sites[key];actual,ok:=r.emitted[key]
        if !ok||actual.site!=want||actual.file!=want.function.File||actual.rustSymbol==""||
            actual.start<0||actual.end<=actual.start||actual.start<ends[actual.file]{
            return fmt.Errorf("different actual selected dependency capsule emitted site")
        }
        path,err:=typedIRDependencyCapsuleRustPath(p,actual.file);if err!=nil{return err}
        raw,ok:=out[path]
        if !ok||actual.end>len(raw)||actual.digest!=typedIRManualDigest(raw[actual.start:actual.end]){
            return fmt.Errorf("different actual selected dependency capsule emitted bytes")
        }
        ends[actual.file]=actual.end
        // A selected manual initializer may share its whole ordinary
        // local InitOrder owner with a selected dependency operation.
        // The same builder must place the latter in the unique actual
        // ordinary original RHS and its exact instruction boundaries.
        owner:=p.manualInitializerOwners[key.caller]
        if owner==nil{continue}
        capture:=owner.emission
        if owner.function!=want.function||owner.bindings!=r.bindings||capture==nil||capture.owner!=owner||
            capture.file!=actual.file||key.block!=want.function.Entry||key.index<0||
            key.index+1>=len(capture.boundaries)||capture.boundaries[key.index]!=actual.start||
            capture.boundaries[key.index+1]!=actual.end{
            return fmt.Errorf("different actual mixed local/capsule initializer physical boundary")
        }
        matched:=0
        for j,row:=range owner.rows{
            if key.index<row.begin||key.index>=row.end{continue}
            matched++
            source:=p.SourcePackage(want.function.Package)
            if row.ordinal!=j||row.manualID!=0||row.init==nil||row.init.Rhs==nil||source==nil||source.Info==nil||
                j>=len(source.Info.InitOrder)||source.Info.InitOrder[j]!=row.init||
                !typedIRMethodSiteInFrame(r.bindings,want.function.Instance,row.init.Rhs,want.expression){
                return fmt.Errorf("selected dependency operation is not in its actual ordinary original initializer row")
            }
        }
        if matched!=1{return fmt.Errorf("missing unique actual ordinary local initializer dependency operation row")}
    }
    return r.verifyCarrierPhysical(out)
}

type typedIRDependencyCapsuleFileReceipt struct {
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
    Role string `json:"role,omitempty"`
}
func appendTypedIRDependencyCapsuleAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    if e.p==nil||e.p.dependencyCapsuleInput==nil{return nil}
    r:=e.p.dependencyCapsuleProgram
    if r==nil||r.final==nil||r.projection==nil||!r.started||root==nil||out==nil{
        return fmt.Errorf("missing actual dependency capsule asset owner")
    }
    assets,err:=r.crc.assets(e)
    if err!=nil{return err}
    names:=[]string{"go_crc32_roots.rs","go_stock_crc32_roots.rs","go_selected_crc32_external.rs"}
    if len(assets)!=len(names){return fmt.Errorf("different actual selected CRC runtime asset set")}
    if r.values!=nil{
        extra,err:=r.values.assets();if err!=nil{return err}
        const name="go_selected_sha256.rs"
        if len(extra)!=1||len(extra[name])==0||assets[name]!=nil{return fmt.Errorf("different actual selected value runtime asset set")}
        assets[name]=extra[name]
        names=append(names,name)
    }
    if r.lexical!=nil{
        extra,err:=r.lexical.assets();if err!=nil{return err}
        const name="go_native_byte_lexical.rs"
        if len(extra)!=1||len(extra[name])==0||assets[name]!=nil{return fmt.Errorf("different actual selected lexical runtime asset set")}
        assets[name]=extra[name]
        names=append(names,name)
    }
    for _,name:=range names{
        data:=assets[name]
        path:="src/"+name
        module:=strings.TrimSuffix(name,".rs")
        if len(data)==0||strings.Contains(root.String(),"mod "+module+";"){return fmt.Errorf("missing or duplicate fixed dependency module")}
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate fixed dependency runtime asset")}
        fmt.Fprintf(root,"mod %s;\n",module)
        out[path]=append([]byte(nil),data...)
    }
    // Exact original external module license custody is checked by its
    // concrete selected source owner; no substitute license file or
    // overwrite of the common Go license/patent notices.
    if len(r.final.licenses)==0{return fmt.Errorf("missing actual selected external dependency license custody")}
    for path,data:=range r.final.licenses{
        if filepath.IsAbs(path)||filepath.ToSlash(filepath.Clean(path))!=path||
            (!strings.HasPrefix(path,"LICENSE-")&&!strings.HasPrefix(path,"licenses/"))||len(data)==0{
            return fmt.Errorf("different checked dependency capsule license path")
        }
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate checked dependency capsule license asset")}
        out[path]=append([]byte(nil),data...)
    }
    return nil
}

type typedIRDependencyCapsuleRefReceipt struct {
    Owner typedIRFixedInitOwnerID `json:"owner"`
    Unit string `json:"unit"`
}
func typedIRDependencyCapsuleRefs(in []typedIRFixedInitRef)[]typedIRDependencyCapsuleRefReceipt{
    rows:=[]typedIRDependencyCapsuleRefReceipt{}
    for _,ref:=range in{rows=append(rows,typedIRDependencyCapsuleRefReceipt{ref.owner,ref.unit})}
    return rows
}
type typedIRDependencyCapsuleEffectReceipt struct {
    Owner typedIRFixedInitOwnerID `json:"owner"`
    Unit string `json:"unit"`
    Phase string `json:"phase"`
    Disposition string `json:"disposition"`
    ProofSHA256 string `json:"proof_sha256"`
    Action string `json:"action,omitempty"`
    PureSHA256 string `json:"pure_sha256,omitempty"`
    NativeTaskGroupSHA256 string `json:"native_task_group_sha256,omitempty"`
    ObserverSHA256 string `json:"observer_sha256,omitempty"`
    Reason string `json:"reason,omitempty"`
    After []typedIRDependencyCapsuleRefReceipt `json:"after"`
}
type typedIRDependencyCapsuleOwnerReceipt struct {
    ID typedIRFixedInitOwnerID `json:"id"`
    Path string `json:"path"`
    LocalPackage IRPackageID `json:"local_package_id,omitempty"`
    Imports []typedIRFixedInitOwnerID `json:"imports"`
    SourceSHA256 string `json:"source_sha256"`
    CensusSHA256 string `json:"effect_census_sha256"`
    NoEffectsSHA256 string `json:"no_effects_sha256,omitempty"`
    TaskCoverageSHA256 string `json:"task_coverage_sha256,omitempty"`
    Units []string `json:"effect_units"`
    LocalSourceOnly bool `json:"local_source_only,omitempty"`
    LocalGeneratedSubset bool `json:"local_generated_subset,omitempty"`
}
type typedIRDependencyCapsuleSourceOwnerReceipt struct {
    Path string `json:"path"`
    Role string `json:"role"`
    Provider string `json:"provider"`
    Supported []typedIRDependencyCapsuleMemberSpec `json:"supported"`
    Unsupported []typedIRDependencyCapsuleMemberSpec `json:"unsupported"`
    SourceEffects []typedIRDependencyCapsuleEffectSpec `json:"original_source_effects"`
    Files []typedIRDependencyCapsuleFileReceipt `json:"source_files"`
}
type typedIRDependencyCapsuleTaskReceipt struct {
    Owner typedIRFixedInitOwnerID `json:"owner"`
    RuntimePhase bool `json:"runtime_phase"`
    Task typedIRNativeELFTask `json:"actual_linked_task"`
    Units []typedIRDependencyCapsuleRefReceipt `json:"ordered_effect_units"`
}
type typedIRDependencyCapsuleSiteReceipt struct {
    Caller IRSymbolID `json:"caller_symbol"`
    Instance IRInstanceID `json:"caller_instance"`
    Block IRBlockID `json:"block"`
    Index int `json:"instruction"`
    Role string `json:"role"`
    GoFile string `json:"go_file"`
    GoSpan IRSpan `json:"go_span"`
    InstructionSpan IRSpan `json:"instruction_span"`
    Op IROp `json:"ir_op"`
    Symbol IRSymbolID `json:"operation_symbol"`
    Callee IRValueID `json:"operation_callee"`
    OperationInstance IRInstanceID `json:"operation_instance"`
    Type IRTypeID `json:"operation_type"`
    Receiver IRReceiverMode `json:"operation_receiver"`
    Inputs []IRValueID `json:"inputs"`
    Results []IRValueID `json:"results"`
    Places []IRPlaceID `json:"places"`
    CallerRust string `json:"caller_rust_symbol"`
    RustFile string `json:"rust_file"`
    Start int `json:"rust_start"`
    End int `json:"rust_end"`
    SHA256 string `json:"rust_sha256"`
}
type typedIRDependencyCapsuleObserverReceipt struct {
    Role string `json:"role"`
    ObservedPackages []string `json:"observed_packages"`
    ProofSHA256 string `json:"proof_sha256"`
}
type typedIRDependencyCapsuleReceipt struct {
    Schema string `json:"schema"`
    ManifestSHA256 string `json:"manifest_sha256"`
    SourceSelectionSHA256 string `json:"source_selection_sha256"`
    SourceSnapshotSHA256 string `json:"source_snapshot_sha256"`
    NativeReceiptSHA256 string `json:"native_receipt_sha256"`
    NativeBinarySHA256 string `json:"native_binary_sha256"`
    LinkedEvidenceSHA256 string `json:"linked_evidence_sha256"`
    ObserverScopeSHA256 string `json:"observer_scope_sha256"`
    ImmutableRootStartupSHA256 string `json:"immutable_root_startup_sha256,omitempty"`
    Observers []typedIRDependencyCapsuleObserverReceipt `json:"provider_observers"`
    GraphSHA256 string `json:"graph_sha256"`
    Linked *typedIRNativeELFInitEvidence `json:"actual_linked_init_evidence"`
    Owners []typedIRDependencyCapsuleOwnerReceipt `json:"owners"`
    SourceOwners []typedIRDependencyCapsuleSourceOwnerReceipt `json:"source_checked_dependency_owners"`
    Effects []typedIRDependencyCapsuleEffectReceipt `json:"effects"`
    Tasks []typedIRDependencyCapsuleTaskReceipt `json:"actual_linked_task_order"`
    Static []typedIRDependencyCapsuleRefReceipt `json:"static"`
    StaticRead []typedIRDependencyCapsuleRefReceipt `json:"static_read"`
    Lazy []typedIRDependencyCapsuleRefReceipt `json:"lazy"`
    SourceOnly []typedIRDependencyCapsuleRefReceipt `json:"source_only"`
    Unrepresented []typedIRDependencyCapsuleRefReceipt `json:"unrepresented"`
    NoLinkedInvocation []typedIRFixedInitOwnerID `json:"no_linked_executable_invocation"`
    RootRust string `json:"root_rust"`
    Startup []typedIRDependencyCapsuleEmittedAction `json:"represented_startup_actions"`
    Sites []typedIRDependencyCapsuleSiteReceipt `json:"emitted_operation_sites"`
    RuntimeAssets []typedIRDependencyCapsuleFileReceipt `json:"runtime_assets"`
    CargoAssets []typedIRDependencyCapsuleFileReceipt `json:"cargo_assets,omitempty"`
    ResourceAssets []typedIRDependencyCapsuleFileReceipt `json:"resource_assets,omitempty"`
    ResourceReceiptSHA256 string `json:"resource_receipt_sha256,omitempty"`
    LocalResourceAssets []typedIRDependencyCapsuleFileReceipt `json:"local_resource_assets,omitempty"`
    LocalResourceReceiptSHA256 string `json:"local_resource_receipt_sha256,omitempty"`
    GuardedResourceErrorWrapSHA256 string `json:"guarded_resource_error_wrap_sha256,omitempty"`
    GuardedResourceErrorWrap any `json:"guarded_resource_error_wrap,omitempty"`
    BoundedSpreadAppendSHA256 string `json:"bounded_spread_append_sha256,omitempty"`
    BoundedSpreadAppend any `json:"bounded_spread_append,omitempty"`
    CopyOutReceiptSHA256 string `json:"copyout_receipt_sha256,omitempty"`
    CopyOutReceipt any `json:"copyout_receipt,omitempty"`
    LocalOwnedTypesSHA256 string `json:"local_owned_types_sha256,omitempty"`
    LocalOwnedTypes any `json:"local_owned_types,omitempty"`
    SelectedByteLexicalSourceSHA256 string `json:"selected_byte_lexical_source_sha256,omitempty"`
    SelectedByteLexicalSource any `json:"selected_byte_lexical_source,omitempty"`
    SelectedParseUintSHA256 string `json:"selected_parse_uint_sha256,omitempty"`
    SelectedParseUint any `json:"selected_parse_uint,omitempty"`
    InactiveTypeMetadataSHA256 string `json:"inactive_type_metadata_sha256,omitempty"`
    OriginalNativeManifestSHA256 string `json:"original_native_manifest_sha256,omitempty"`
    NativeProcessCWD string `json:"native_process_cwd,omitempty"`
    NativeInputFreezeSHA256 string `json:"native_input_freeze_sha256,omitempty"`
    OriginalLinkedMetadataSHA256 string `json:"original_linked_metadata_sha256,omitempty"`
    SelectedSubsetUseSHA256 string `json:"selected_subset_use_sha256,omitempty"`
    SelectedSubsetUse any `json:"selected_subset_use,omitempty"`
    SelectedSubsetForeignSource any `json:"selected_subset_foreign_source,omitempty"`
    SelectedPrivateInitializerPartition any `json:"selected_private_initializer_partition,omitempty"`
    SelectedSubsetUnsafeBodyRegions any `json:"selected_subset_unsafe_body_regions,omitempty"`
    SelectedSubsetTargetEndianInitializers any `json:"selected_subset_target_endian_initializers,omitempty"`
    Licenses []typedIRDependencyCapsuleFileReceipt `json:"licenses"`
}

func(r *preparedTypedIRDependencyCapsules) makeReceipt(rootPath string,out map[string][]byte)([]byte,error){
    n,final,projection:=r.input.native,r.final,r.projection
    receipt:=typedIRDependencyCapsuleReceipt{
        Schema:"go2rust-dependency-capsules/receipt-v2",ManifestSHA256:r.input.plan.digest,
        SourceSelectionSHA256:r.input.selection.receiptSHA,SourceSnapshotSHA256:r.input.sourceSHA,
        NativeReceiptSHA256:n.receiptSHA,NativeBinarySHA256:n.spec.BinarySHA256,LinkedEvidenceSHA256:n.linkedSHA,
        ObserverScopeSHA256:final.observerSHA,ImmutableRootStartupSHA256:final.immutableRootStartupSHA,
        Observers:[]typedIRDependencyCapsuleObserverReceipt{},
        GraphSHA256:final.graph.receiptSHA,Linked:n.linked,RootRust:rootPath,Startup:append([]typedIRDependencyCapsuleEmittedAction(nil),r.startup...),
        Static:typedIRDependencyCapsuleRefs(projection.static),StaticRead:typedIRDependencyCapsuleRefs(projection.staticRead),
        Lazy:typedIRDependencyCapsuleRefs(projection.lazy),SourceOnly:typedIRDependencyCapsuleRefs(projection.sourceOnly),
        Unrepresented:typedIRDependencyCapsuleRefs(projection.unrepresented),
        NoLinkedInvocation:append([]typedIRFixedInitOwnerID{},projection.noLinkedInvocation...),
        Owners:[]typedIRDependencyCapsuleOwnerReceipt{},SourceOwners:[]typedIRDependencyCapsuleSourceOwnerReceipt{},
        Effects:[]typedIRDependencyCapsuleEffectReceipt{},Tasks:[]typedIRDependencyCapsuleTaskReceipt{},
        Sites:[]typedIRDependencyCapsuleSiteReceipt{},RuntimeAssets:[]typedIRDependencyCapsuleFileReceipt{},Licenses:[]typedIRDependencyCapsuleFileReceipt{},
    }
    if r.resource!=nil{
        if n.spec.Schema!="go2rust-fixed-native-artifact/v2"{return nil,fmt.Errorf("missing exact separate-process source-owned resource evidence")}
        receipt.Schema="go2rust-dependency-capsules/receipt-v3"
        receipt.InactiveTypeMetadataSHA256=final.inactiveTypeMetadataSHA
        if !typedIRManualCanonicalDigest(receipt.InactiveTypeMetadataSHA256){return nil,fmt.Errorf("missing exact inactive original checked type metadata disposition")}
        receipt.OriginalNativeManifestSHA256=n.spec.OriginalManifestSHA256
        receipt.NativeProcessCWD=n.spec.ProcessCWD
        receipt.NativeInputFreezeSHA256=n.spec.InputFreezeSHA256
        receipt.OriginalLinkedMetadataSHA256=n.spec.LinkedMetadataSHA256
        if err:=r.verifyManualResourceAssets(out);err!=nil{return nil,err}
        assets,err:=r.manualResourceAssets();if err!=nil{return nil,err}
        keys:=make([]string,0,len(assets));for path:=range assets{keys=append(keys,path)};sort.Strings(keys)
        for _,path:=range keys{
            role:="manual_resource_abi_bridge"
            switch{
            case path=="src/go_native_readonly_resource.rs":role="manual_resource_runtime"
            case strings.HasSuffix(path,"_source.rs"):role="manual_resource_handwritten"
            case path=="go2rust-manual-resources.json":role="manual_resource_receipt";receipt.ResourceReceiptSHA256=typedIRManualDigest(assets[path])
            }
            receipt.ResourceAssets=append(receipt.ResourceAssets,typedIRDependencyCapsuleFileReceipt{path,typedIRManualDigest(assets[path]),len(assets[path]),role})
        }
        if !typedIRManualCanonicalDigest(receipt.ResourceReceiptSHA256){return nil,fmt.Errorf("missing actual resource source/ABI output receipt")}
    }
    if r.input.plan.localV4(){
        p:=r.program
        if r.resource==nil||receipt.Schema!="go2rust-dependency-capsules/receipt-v3"||p.selectedSubsetUse==nil||
            p.selectedSubsetUse!=final.subsetUse||final.graph.subsetUse!=p.selectedSubsetUse||
            p.selectedSourceDispositions==nil||p.selectedSubsetEndian==nil||r.carrierPhysical==nil{
            return nil,fmt.Errorf("missing actual complete generated subset resource/effect receipt")
        }
        use,err:=p.selectedSubsetUse.receipt();if err!=nil{return nil,err}
        useSHA,err:=typedIRDependencyCapsuleJSONDigest(use);if err!=nil{return nil,err}
        if useSHA!=final.subsetUseSHA||!typedIRManualCanonicalDigest(useSHA){
            return nil,fmt.Errorf("different actual complete selected subset observer receipt")
        }
        foreign,err:=p.selectedSourceDispositions.receipt();if err!=nil{return nil,err}
        endian,err:=p.selectedSubsetEndian.receipt();if err!=nil{return nil,err}
        unsafeBodies,err:=typedIRSelectedSubsetUnsafeBodyReceipt(p,r.bindings,r.planner);if err!=nil{return nil,err}
        if unsafeBodies==nil{return nil,fmt.Errorf("missing actual selected subset unsafe physical source regions")}
        receipt.Schema="go2rust-dependency-capsules/receipt-v4"
        receipt.SelectedSubsetUseSHA256,receipt.SelectedSubsetUse=useSHA,use
        receipt.SelectedSubsetForeignSource,receipt.SelectedSubsetTargetEndianInitializers=foreign,endian
        receipt.SelectedSubsetUnsafeBodyRegions=unsafeBodies
        if p.privateInitializerPartition!=nil{
            partition,err:=p.privateInitializerPartition.receipt();if err!=nil{return nil,err}
            receipt.SelectedPrivateInitializerPartition=partition
        }
    }else if final.subsetUse!=nil||final.subsetUseSHA!=""||r.carrierPhysical!=nil{
        return nil,fmt.Errorf("unowned actual generated subset receipt")
    }
    if r.input.plan.localV5(){
        local:=r.program.manualLocalResourcePlan
        if r.resource==nil||local==nil||local.program!=r.program||local.use==nil||local.dual==nil||
            local.use.planner!=r.planner||local.dual.local!=local.use||local.dual.outer!=r.resource.use||
            receipt.Schema!="go2rust-dependency-capsules/receipt-v3"||r.carrierPhysical!=nil{
            return nil,fmt.Errorf("missing actual explicit dual resource final asset receipt")
        }
        var err error
        receipt.LocalResourceAssets,receipt.LocalResourceReceiptSHA256,err=local.receiptAssets(out)
        if err!=nil{return nil,err}
        guard:=r.planner.guardedResourceWrap
        if guard==nil||guard.program!=r.program||guard.bindings!=r.bindings||final.guardedResourceWrap==nil||
            !typedIRManualCanonicalDigest(final.guardedResourceWrapSHA){return nil,fmt.Errorf("missing actual final guarded resource wrap receipt")}
        guardSHA,err:=typedIRDependencyCapsuleJSONDigest(final.guardedResourceWrap);if err!=nil{return nil,err}
        if guardSHA!=final.guardedResourceWrapSHA{return nil,fmt.Errorf("different actual guarded resource wrap receipt digest")}
        receipt.GuardedResourceErrorWrapSHA256,receipt.GuardedResourceErrorWrap=guardSHA,final.guardedResourceWrap
        if r.program.boundedSpreadAppend==nil||final.boundedSpreadAppend==nil||
            !typedIRManualCanonicalDigest(final.boundedSpreadAppendSHA){return nil,fmt.Errorf("missing actual selected bounded spread append receipt")}
        spreadSHA,err:=typedIRDependencyCapsuleJSONDigest(final.boundedSpreadAppend);if err!=nil{return nil,err}
        if spreadSHA!=final.boundedSpreadAppendSHA{return nil,fmt.Errorf("different actual bounded spread append receipt digest")}
        receipt.BoundedSpreadAppendSHA256,receipt.BoundedSpreadAppend=spreadSHA,final.boundedSpreadAppend
        if final.copyOut==nil||!typedIRManualCanonicalDigest(final.copyOutSHA){return nil,fmt.Errorf("missing actual selected readonly copy-out receipt")}
        copySHA,err:=typedIRDependencyCapsuleJSONDigest(final.copyOut);if err!=nil{return nil,err}
        if copySHA!=final.copyOutSHA{return nil,fmt.Errorf("different actual selected readonly copy-out receipt digest")}
        receipt.CopyOutReceiptSHA256,receipt.CopyOutReceipt=copySHA,final.copyOut
        if final.localOwnedTypes==nil||!typedIRManualCanonicalDigest(final.localOwnedTypesSHA){return nil,fmt.Errorf("missing actual selected local owned types receipt")}
        ownedSHA,err:=typedIRDependencyCapsuleJSONDigest(final.localOwnedTypes);if err!=nil{return nil,err}
        if ownedSHA!=final.localOwnedTypesSHA{return nil,fmt.Errorf("different actual selected local owned types receipt digest")}
        receipt.LocalOwnedTypesSHA256,receipt.LocalOwnedTypes=ownedSHA,final.localOwnedTypes
        if r.input.plan.selectedLexicalScope(){
            if r.lexical==nil||r.parseUint==nil||final.lexicalSource==nil||final.parseUintSource==nil||
                !typedIRManualCanonicalDigest(final.lexicalSourceSHA)||!typedIRManualCanonicalDigest(final.parseUintSourceSHA){
                return nil,fmt.Errorf("missing actual selected lexical/numeric source receipts")
            }
            lexicalSHA,err:=typedIRDependencyCapsuleJSONDigest(final.lexicalSource);if err!=nil{return nil,err}
            parseSHA,err:=typedIRDependencyCapsuleJSONDigest(final.parseUintSource);if err!=nil{return nil,err}
            if lexicalSHA!=final.lexicalSourceSHA||parseSHA!=final.parseUintSourceSHA{return nil,fmt.Errorf("different actual selected lexical/numeric source receipt digest")}
            receipt.SelectedByteLexicalSourceSHA256,receipt.SelectedByteLexicalSource=lexicalSHA,final.lexicalSource
            receipt.SelectedParseUintSHA256,receipt.SelectedParseUint=parseSHA,final.parseUintSource
        }
        receipt.Schema="go2rust-dependency-capsules/receipt-v5"
    }else if r.program.manualLocalResourcePlan!=nil{return nil,fmt.Errorf("unowned actual local resource asset receipt")}
    // The exact actual pointer-owner/observed-package scope has already
    // been bound to the explicit final manifest and revalidated. Its
    // receipt is not inferred from the pre-emission refusal census.
    if len(final.observers)==0||!typedIRManualCanonicalDigest(final.observerSHA){return nil,fmt.Errorf("missing final actual dependency capsule observer scope")}
    for _,observer:=range final.observers{
        if observer.key.role==""||!typedIRManualCanonicalDigest(observer.proofSHA256){return nil,fmt.Errorf("different actual bound dependency capsule observer")}
        row:=typedIRDependencyCapsuleObserverReceipt{Role:observer.key.role,ObservedPackages:[]string{},ProofSHA256:observer.proofSHA256}
        for _,pkg:=range observer.observed{if pkg==nil{return nil,fmt.Errorf("missing actual observer package identity")};row.ObservedPackages=append(row.ObservedPackages,pkg.Path())}
        receipt.Observers=append(receipt.Observers,row)
    }
    for _,owner:=range final.graph.owners{
        var effect *typedIRFixedInitOwnerEffects
        for j:=range final.effects{if final.effects[j].owner==owner.id{effect=&final.effects[j];break}}
        if effect==nil{return nil,fmt.Errorf("missing actual complete owner effect receipt")}
        subset:=final.graph.localDisposition!=nil&&final.graph.localDisposition.roles[owner.path]==typedIRDependencyCapsuleGeneratedSubset
        if subset&&(owner.local==0||owner.sourceOnly||final.subsetUse==nil||!final.subsetUse.coversOwner(r.program.SourcePackage(owner.local))){
            return nil,fmt.Errorf("different actual generated subset effect owner receipt")
        }
        receipt.Owners=append(receipt.Owners,typedIRDependencyCapsuleOwnerReceipt{owner.id,owner.path,owner.local,
            append([]typedIRFixedInitOwnerID{},owner.imports...),owner.sourceSHA,owner.censusSHA,effect.noEffectsSHA,
            effect.taskCoverageSHA,append([]string{},owner.effectUnits...),owner.sourceOnly,subset})
        for _,u:=range effect.units{
            var phase,disposition string
            switch u.phase{
            case typedIRFixedInitStatic:phase="static"
            case typedIRFixedInitStaticRead:phase="static_read"
            case typedIRFixedInitTask:phase="task"
            case typedIRFixedInitLazy:phase="lazy"
            case typedIRFixedInitSourceOnly:phase="source_only"
            default:return nil,fmt.Errorf("unknown actual selected effect phase")
            }
            switch u.disposition{
            case typedIRFixedInitRepresented:disposition="represented"
            case typedIRFixedInitExplicitlyUnrepresented:disposition="explicitly_unrepresented"
            default:return nil,fmt.Errorf("unknown actual selected effect disposition")
            }
            receipt.Effects=append(receipt.Effects,typedIRDependencyCapsuleEffectReceipt{owner.id,u.id,phase,disposition,
                u.proofSHA,u.action,u.pureSHA,u.nativeTaskGroupSHA,u.observerSHA,u.reason,typedIRDependencyCapsuleRefs(u.after)})
        }
        if owner.local!=0{continue}
        actual:=r.input.plan.owner(owner.path)
        if actual==nil||actual.spec==nil{return nil,fmt.Errorf("missing actual source checked dependency owner receipt")}
        row:=typedIRDependencyCapsuleSourceOwnerReceipt{Path:owner.path,Role:actual.spec.Role,Provider:actual.spec.Provider,
            Supported:append([]typedIRDependencyCapsuleMemberSpec{},actual.spec.Supported...),
            Unsupported:append([]typedIRDependencyCapsuleMemberSpec{},actual.spec.Unsupported...),
            SourceEffects:append([]typedIRDependencyCapsuleEffectSpec{},actual.effects...),
            Files:[]typedIRDependencyCapsuleFileReceipt{}}
        for _,file:=range actual.files{
            if file==nil{return nil,fmt.Errorf("missing actual selected dependency source receipt file")}
            row.Files=append(row.Files,typedIRDependencyCapsuleFileReceipt{file.name,file.sha256,len(file.raw),file.role})
        }
        receipt.SourceOwners=append(receipt.SourceOwners,row)
    }
    for _,task:=range projection.tasks{
        receipt.Tasks=append(receipt.Tasks,typedIRDependencyCapsuleTaskReceipt{task.owner,task.runtimePhase,task.task,typedIRDependencyCapsuleRefs(task.units)})
    }
    keys:=make([]typedIRDependencyCapsuleSiteKey,0,len(r.emitted))
    for key:=range r.emitted{keys=append(keys,key)}
    sort.Slice(keys,func(i,j int)bool{
        a,b:=keys[i],keys[j];if a.caller!=b.caller{return a.caller<b.caller}
        if a.block!=b.block{return a.block<b.block};return a.index<b.index
    })
    for _,key:=range keys{
        actual:=r.emitted[key]
        site:=actual.site
        path,err:=typedIRDependencyCapsuleRustPath(r.program,actual.file);if err!=nil{return nil,err}
        receipt.Sites=append(receipt.Sites,typedIRDependencyCapsuleSiteReceipt{
            Caller:key.caller,Instance:site.function.Instance,Block:key.block,Index:key.index,Role:site.role,
            GoFile:r.program.Files[site.span.File].Path,GoSpan:site.span,InstructionSpan:site.instruction.Span,
            Op:site.instruction.Op,Symbol:site.instruction.Symbol,Callee:site.instruction.Callee,
            OperationInstance:site.instruction.Instance,Type:site.instruction.Type,Receiver:site.instruction.Receiver,
            Inputs:append([]IRValueID{},site.instruction.Inputs...),
            Results:append([]IRValueID{},site.instruction.Results...),Places:append([]IRPlaceID{},site.instruction.Places...),
            CallerRust:actual.rustSymbol,RustFile:path,Start:actual.start,End:actual.end,SHA256:actual.digest})
    }
    runtimeNames:=[]string{"go_crc32_roots.rs","go_stock_crc32_roots.rs","go_selected_crc32_external.rs"}
    if r.values!=nil{
        extra,err:=r.values.assets();if err!=nil{return nil,err}
        const name="go_selected_sha256.rs"
        if len(extra)!=1||len(extra[name])==0||!bytes.Equal(out["src/"+name],extra[name]){
            return nil,fmt.Errorf("different actual selected SHA runtime bytes")
        }
        runtimeNames=append(runtimeNames,name)
    }
    if r.lexical!=nil{
        extra,err:=r.lexical.assets();if err!=nil{return nil,err}
        const name="go_native_byte_lexical.rs"
        if len(extra)!=1||len(extra[name])==0||!bytes.Equal(out["src/"+name],extra[name]){
            return nil,fmt.Errorf("different actual selected lexical runtime bytes")
        }
        runtimeNames=append(runtimeNames,name)
    }
    for _,name:=range runtimeNames{
        path:="src/"+name
        raw:=out[path]
        if len(raw)==0{return nil,fmt.Errorf("missing actual selected capsule runtime asset")}
        receipt.RuntimeAssets=append(receipt.RuntimeAssets,typedIRDependencyCapsuleFileReceipt{path,typedIRManualDigest(raw),len(raw),"runtime_asset"})
    }
    if r.values!=nil{
        manifest,lock,err:=r.values.cargo();if err!=nil{return nil,err}
        for _,asset:=range []struct{path,role string;raw []byte}{
            {"Cargo.toml","cargo_manifest",manifest},{"Cargo.lock","cargo_lock",lock}}{
            if len(asset.raw)==0||!bytes.Equal(out[asset.path],asset.raw){return nil,fmt.Errorf("different actual selected value Cargo asset")}
            receipt.CargoAssets=append(receipt.CargoAssets,typedIRDependencyCapsuleFileReceipt{asset.path,typedIRManualDigest(asset.raw),len(asset.raw),asset.role})
        }
    }
    names:=make([]string,0,len(final.licenses))
    for name:=range final.licenses{names=append(names,name)}
    sort.Strings(names)
    for _,name:=range names{
        raw:=out[name]
        if !bytes.Equal(raw,final.licenses[name])||len(raw)==0{return nil,fmt.Errorf("different checked dependency license bytes")}
        receipt.Licenses=append(receipt.Licenses,typedIRDependencyCapsuleFileReceipt{name,typedIRManualDigest(raw),len(raw),"license"})
    }
    raw,err:=json.MarshalIndent(receipt,"","  ")
    if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}

func(r *preparedTypedIRDependencyCapsules) verifyEmittedStartup(e irRustEmitter,rootPath string,out map[string][]byte)error{
    if r==nil||r.final==nil||r.projection==nil||!r.started||rootPath!="src/main.rs"||
        len(r.startup)==0||len(r.startup)!=len(r.projection.actions){
        return fmt.Errorf("incomplete actual fixed dependency capsule startup emission")
    }
    raw:=out[rootPath]
    header:=[]byte("fn main() {\n")
    first:=bytes.Index(raw,header)
    if first<0||bytes.Count(raw,header)!=1||first+len(header)!=r.startup[0].Start{
        return fmt.Errorf("different actual fixed dependency startup beginning")
    }
    end:=-1
    for j,action:=range r.startup{
        ref:=r.projection.actions[j]
        if action.Owner!=ref.owner||action.Unit!=ref.unit||action.Action!=r.unit(ref).action||
            action.Start<0||action.End<=action.Start||action.End>len(raw)||
            (end>=0&&action.Start!=end)||action.SHA256!=typedIRManualDigest(raw[action.Start:action.End]){
            return fmt.Errorf("different actual emitted startup action sequence")
        }
        if root:=r.final.actions[ref].resourceRoot;root!=nil{
            want:=fmt.Sprintf("    crate::go_manual_resource_errors::init_%s();\n",root.role)
            if !bytes.Equal(raw[action.Start:action.End],[]byte(want)){return fmt.Errorf("different actual emitted source-owned static error root")}
        }
        end=action.End
    }
    if !bytes.Equal(raw[end:],[]byte(fmt.Sprintf("    %s();\n}\n",e.symbol(e.p.Entry)))){
        return fmt.Errorf("different actual fixed dependency startup before command entry")
    }
    return nil
}

func finishTypedIRDependencyCapsuleEmission(e irRustEmitter,rootPath string,out map[string][]byte)error{
    if e.p==nil||e.p.dependencyCapsuleInput==nil{return nil}
    r:=e.p.dependencyCapsuleProgram
    if r==nil||r.finished{return fmt.Errorf("different actual final dependency capsule emission")}
    if err:=e.p.verifyDependencyCapsulePhysicalSites(out);err!=nil{return err}
    if err:=r.verifyEmittedStartup(e,rootPath,out);err!=nil{return err}
    if err:=r.appendManualResourceAssetsAfterBodies(out);err!=nil{return err}
    if err:=r.verifyManualResourceAssets(out);err!=nil{return err}
    if err:=verifyTypedIRManualLocalResourceAssets(e,out);err!=nil{return err}
    proof,err:=r.makeReceipt(rootPath,out)
    if err!=nil{return err}
    path:="go2rust-dependency-capsules.json"
    if _,exists:=out[path];exists{return fmt.Errorf("duplicate actual fixed dependency capsule receipt")}
    out[path]=proof
    r.sidecarSHA=typedIRManualDigest(proof)
    r.finished=true
    return nil
}
