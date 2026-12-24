package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/types"
    "path/filepath"
    "reflect"
    "strings"
)

// Actual emitted source and action receipt for the distinct initialized
// value capsule. It deliberately does not create an empty-startup v1
// receipt. All callable site bytes use the same physical capture as v1.
type typedIRExternalValueStartupReceipt struct {
    *typedIRExternalStartupReceipt
    InitializedValue *typedIRExternalValueInitializationReceipt `json:"initialized_value"`
    DuePackage IRPackageID `json:"due_package"`
    DuePackagePath string `json:"due_package_path"`
    RootRust string `json:"root_rust"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
}

type typedIRExternalValueManualAssetReceipt struct {
    Schema string `json:"schema"`
    ManifestPath string `json:"manifest_path"`
    ManifestSHA256 string `json:"manifest_sha256"`
    ManualExternalFunctionCount int `json:"manual_external_function_count"`
    ManualExternalCallSiteCount int `json:"manual_external_call_site_count"`
    ManualExternalInitializerCount int `json:"manual_external_initializer_count"`
    SourceCheckedExternalFiles int `json:"source_checked_external_files"`
    GeneratedLocalSourceFiles int `json:"generated_local_source_files"`
    StartupReceiptPath string `json:"startup_receipt_path"`
    ReadOnlyRuntimePath string `json:"readonly_runtime_path,omitempty"`
    ReadOnlyRuntimeSHA256 string `json:"readonly_runtime_sha256,omitempty"`
    Startup *typedIRExternalValueStartupReceipt `json:"startup"`
    Functions []*typedIRExternalManualArtifact `json:"manual_external_functions"`
    NeedsReadOnlyBytes bool `json:"readonly_runtime_needed"`
}

type typedIRExternalValueEmission struct {
    provider *typedIRExternalProvider
    assets *typedIRExternalValueStartupAssets
    startup *typedIRExternalValueStartupReceipt
    receipt *typedIRExternalValueManualAssetReceipt
    emitted bool
}

// First state-bearing external profile is deliberately closed: one
// actual local command package and its one selected external source
// dependency. Multi-local package native init-task interleavings are
// not inferred from the existing local-only InitPackages order.
func checkTypedIRExternalValueStartupScope(p *IRProgram,state *typedIRExternalValueStartupProof)error{
    return checkTypedIRExternalValueStartupSourceScope(p,state,false)
}

// Only explicit combined intent permits the provisional canonical
// unsafe pseudo-import before the local manifest has been checked.
// This source shape is never itself an unsafe import/startup grant.
func checkTypedIRExternalValueStartupSourceScope(p *IRProgram,state *typedIRExternalValueStartupProof,localV3Pending bool)error{
    if p==nil||state==nil||state.owner==nil||state.owner.Package==nil||state.owner.Package.Type==nil||
        state.plan==nil||p.externalValueStartup!=state||p.externalPlan!=state.plan.base||
        len(p.Packages)!=2||len(p.InitPackages)!=1||p.InitPackages[0]!=1||
        p.Entry==0||int(p.Entry)>=len(p.Symbols)||p.Symbols[p.Entry].Package!=1||
        len(p.TestRoots)!=0||p.Packages[1].ID!=1{
        return fmt.Errorf("first external initialized value capsule requires one actual local command package")
    }
    source:=p.SourcePackage(1)
    dep:=state.owner.Package.Type
    if source==nil||source.Type==nil||source.Type.Name()!="main"||p.packageIDs[source.Type]!=1||
        p.packageIDs[dep]!=0||p.StockPaths[dep.Path()]||len(dep.Imports())!=0{
        return fmt.Errorf("first external initialized value capsule requires only its one actual closed source dependency")
    }
    if localV3Pending&&p.manualPlan!=nil{return fmt.Errorf("different pending combined source transaction")}
    mixed:=localV3Pending||p.manualPlan!=nil
    if p.manualPlan!=nil&&(p.manualPlan.program!=p||len(p.manualPlan.omissions)==0||p.manualManifestPath==""){
        return fmt.Errorf("combined initialized value capsule requires explicit local v3 source dispositions")
    }
    imports:=source.Type.Imports()
    if !mixed{
        if len(imports)!=1||imports[0]!=dep{return fmt.Errorf("first external initialized value capsule requires only its one actual closed source dependency")}
        return nil
    }
    if len(imports)!=2||p.packageIDs[types.Unsafe]!=0||!p.StockPaths["unsafe"]||
        !((imports[0]==dep&&imports[1]==types.Unsafe)||(imports[1]==dep&&imports[0]==types.Unsafe)){
        return fmt.Errorf("combined initialized value capsule requires only its one actual closed source dependency and canonical unsafe pseudo-import")
    }
    return nil
}

func typedIRExternalValueSourceReceipt(p *typedIRExternalProvider)(*typedIRExternalStartupReceipt,error){
    if p==nil||p.plan==nil||p.valueStartup==nil||p.valueImports==nil||p.startup!=nil||
        p.valueStartup.owner!=p.plan.owner||p.valueImports.owner!=p.plan.owner||
        p.valueImports.program!=p.program{return nil,fmt.Errorf("different actual initialized external source owner")}
    if err:=p.revalidate();err!=nil{return nil,err}
    o,spec:=p.plan.owner,p.plan.spec
    imports,err:=p.valueImports.receipts();if err!=nil{return nil,err}
    out:=&typedIRExternalStartupReceipt{
        Schema:"go2rust-external-source-startup/v2",
        ModulePath:spec.ModulePath,Version:spec.Version,ModuleSum:spec.ModuleSum,GoModSum:spec.GoModSum,
        GoModSHA256:spec.GoModSHA256,GoVersion:spec.GoVersion,PackagePath:spec.PackagePath,PackageName:spec.PackageName,
        ExportSHA256:o.exportSHA256,DirectDependencies:[]string{},LocalInitRows:len(o.Package.Info.InitOrder),
        LocalExplicitInits:0,Imports:imports,Role:"source_checked_manual_owned_value_initialization",
    }
    for _,file:=range o.files{
        out.SelectedSources=append(out.SelectedSources,typedIRExternalStartupFileReceipt{file.name,file.digest,len(file.source)})
    }
    for _,name:=range o.compiled{out.CompiledSources=append(out.CompiledSources,filepath.Base(name))}
    if out.LocalInitRows!=1||len(out.SelectedSources)==0||len(imports)==0{
        return nil,fmt.Errorf("missing actual initialized external source receipt")
    }
    return out,nil
}

func prepareTypedIRExternalValueEmission(e irRustEmitter,root *strings.Builder,out map[string][]byte,
    ordinary typedIRExternalManualAssetReceipt,add func(string,[]byte)error)error{
    p:=e.p
    if p==nil||root==nil||out==nil||add==nil||p.externalValueStartup==nil||p.externalValueEmission!=nil||
        p.externalManualProvider==nil||ordinary.typedIRExternalArtifactPacket==nil||
        ordinary.Startup!=nil||ordinary.Schema!="go2rust-external-manual-adapters/receipt-v2"{
        return fmt.Errorf("different actual external initialized value emission transaction")
    }
    provider:=p.externalManualProvider
    if provider.valueStartup!=p.externalValueStartup{return fmt.Errorf("different actual external initialized value provider")}
    source,err:=typedIRExternalValueSourceReceipt(provider);if err!=nil{return err}
    assets,err:=provider.valueStartup.privateAssets();if err!=nil{return err}
    init,err:=provider.valueStartup.receipt(assets);if err!=nil{return err}
    if assets.module!="manual_external_startup"||assets.owner!=provider.plan.owner.Package.Type||
        assets.sourcePath!="src/manual_external_startup_source.rs"||assets.wrapperPath!="src/manual_external_startup.rs"||
        init.RustSHA256!=typedIRManualDigest(assets.source)||init.WrapperSHA256!=typedIRManualDigest(assets.wrapper)||
        ordinary.SourceCheckedExternalFiles!=len(source.SelectedSources)||ordinary.ManualExternalCallSiteCount==0||
        len(ordinary.Functions)!=ordinary.ManualExternalFunctionCount{
        return fmt.Errorf("different actual external initialized value linked assets")
    }
    if err:=add(assets.sourcePath,assets.source);err!=nil{return err}
    if err:=add(assets.wrapperPath,assets.wrapper);err!=nil{return err}
    if strings.Contains(root.String(),"mod "+assets.module+";"){return fmt.Errorf("duplicate external initialized value module")}
    fmt.Fprintf(root,"mod %s;\n",assets.module)
    startup:=&typedIRExternalValueStartupReceipt{typedIRExternalStartupReceipt:source,InitializedValue:init}
    receipt:=&typedIRExternalValueManualAssetReceipt{
        Schema:ordinary.Schema,ManifestPath:ordinary.ManifestPath,ManifestSHA256:ordinary.ManifestSHA256,
        ManualExternalFunctionCount:ordinary.ManualExternalFunctionCount,
        ManualExternalCallSiteCount:ordinary.ManualExternalCallSiteCount,ManualExternalInitializerCount:1,
        SourceCheckedExternalFiles:ordinary.SourceCheckedExternalFiles,GeneratedLocalSourceFiles:ordinary.GeneratedLocalSourceFiles,
        StartupReceiptPath:ordinary.StartupReceiptPath,ReadOnlyRuntimePath:ordinary.ReadOnlyRuntimePath,
        ReadOnlyRuntimeSHA256:ordinary.ReadOnlyRuntimeSHA256,Startup:startup,Functions:ordinary.Functions,
        NeedsReadOnlyBytes:ordinary.NeedsReadOnlyBytes,
    }
    p.externalValueEmission=&typedIRExternalValueEmission{provider:provider,assets:assets,startup:startup,receipt:receipt}
    return nil
}

// Once, before the first actual importing local package's own
// initializer (even if that package has no initializer function).
// This closed first state class has no dependency imports, and an
// explicit private immutable value effect. Not a claim of ordering
// arbitrary unrelated manual observable startup work.
func emitTypedIRExternalValueStartup(e irRustEmitter,root *strings.Builder,id IRPackageID)error{
    p:=e.p
    if p==nil||root==nil{return fmt.Errorf("missing actual external startup emitter")}
    if p.externalValueStartup==nil{
        if p.externalValueEmission!=nil{return fmt.Errorf("unowned initialized external source emission")}
        return nil
    }
    em:=p.externalValueEmission
    if em==nil||em.provider==nil||em.provider!=p.externalManualProvider||em.provider.valueStartup!=p.externalValueStartup||
        em.provider.valueImports==nil||em.startup==nil||id==0||int(id)>=len(p.Packages){
        return fmt.Errorf("missing actual prepared external value startup action")
    }
    if em.emitted{return nil}
    source:=p.SourcePackage(id)
    if source==nil||source.Type==nil{return fmt.Errorf("missing actual external value importing package identity")}
    if !em.provider.valueImports.ownsImport(p,source.Type,em.provider.plan.owner.Package.Type){return nil}
    if err:=em.provider.revalidate();err!=nil{return err}
    code,err:=em.provider.valueStartup.actionCode(em.assets);if err!=nil{return err}
    if code!="crate::"+em.assets.module+"::initialize();\n"{return fmt.Errorf("different actual external initialized value startup statement")}
    rendered:="    "+code
    start:=root.Len()
    root.WriteString(rendered)
    em.startup.DuePackage=id
    em.startup.DuePackagePath=source.Type.Path()
    em.startup.RootRust="src/main.rs"
    em.startup.RustStart=start
    em.startup.RustEnd=root.Len()
    em.startup.RustSHA256=typedIRManualDigest([]byte(rendered))
    em.emitted=true
    return nil
}

// Bind the retained actual emitted root statement to the actual same
// byte range and original local dependency. This runs AFTER the real
// command main is emitted, not by guessing source text for a startup
// receipt. The independent verifier also inspects the actual lexical
// caller/main and complete generated dependency link sets.
func finishTypedIRExternalValueEmission(e irRustEmitter,rootPath string,out map[string][]byte)error{
    p:=e.p
    if p==nil||out==nil{return fmt.Errorf("missing external initialized value publication owner")}
    if p.externalValueStartup==nil{
        if p.externalValueEmission!=nil{return fmt.Errorf("unowned initialized external output")}
        return nil
    }
    em:=p.externalValueEmission
    if em==nil||!em.emitted||em.provider==nil||em.provider!=p.externalManualProvider||em.provider.valueStartup!=p.externalValueStartup||
        em.receipt==nil||em.startup==nil||em.receipt.Startup!=em.startup||rootPath!="src/main.rs"||
        em.startup.RootRust!=rootPath{return fmt.Errorf("missing actual emitted external initialized root")}
    source,err:=typedIRExternalValueSourceReceipt(em.provider);if err!=nil{return err}
    init,err:=em.provider.valueStartup.receipt(em.assets);if err!=nil{return err}
    if !reflect.DeepEqual(source,em.startup.typedIRExternalStartupReceipt)||!reflect.DeepEqual(init,em.startup.InitializedValue)||
        !bytes.Equal(out[em.assets.sourcePath],em.assets.source)||!bytes.Equal(out[em.assets.wrapperPath],em.assets.wrapper){
        return fmt.Errorf("different actual external source/state output receipt")
    }
    first:=IRPackageID(0)
    for _,id:=range p.InitPackages{
        local:=p.SourcePackage(id)
        if local!=nil&&em.provider.valueImports.ownsImport(p,local.Type,em.provider.plan.owner.Package.Type){first=id;break}
    }
    if first==0||em.startup.DuePackage!=first||em.startup.DuePackagePath!=p.SourcePackage(first).Type.Path(){
        return fmt.Errorf("different actual first initialized external dependency owner")
    }
    raw:=out[rootPath]
    start,end:=em.startup.RustStart,em.startup.RustEnd
    code,err:=em.provider.valueStartup.actionCode(em.assets);if err!=nil{return err}
    if start<0||end<=start||end>len(raw)||string(raw[start:end])!="    "+code||
        typedIRManualDigest(raw[start:end])!=em.startup.RustSHA256||
        strings.Count(string(raw),"    "+code)!=1||
        strings.Count(string(raw),"mod "+em.assets.module+";\n")!=1{
        return fmt.Errorf("different actual emitted external initialized value action custody")
    }
    add:=func(path string,value any)error{
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate actual external initialized value receipt")}
        raw,err:=json.MarshalIndent(value,"","  ");if err!=nil{return err}
        out[path]=append(raw,'\n');return nil
    }
    if err:=add(em.receipt.StartupReceiptPath,em.startup);err!=nil{return err}
    return add("go2rust-external-manual-adapters.json",em.receipt)
}
