package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strings"
)

// First separate explicit external source-check-only route. The real
// selected package and actual source initialization proof are distinct
// from the final manual callable transaction. No external package is
// added to the generated local source registry or the stock registry.
func readTypedIRExternalPlans(root,name string)(*typedIRExternalPlan,*typedIRExternalValueStartupPlan,error){
    if name==""{return nil,nil,nil}
    if !filepath.IsAbs(root){return nil,nil,fmt.Errorf("missing actual selected module root")}
    path:=name
    if !filepath.IsAbs(path){path=filepath.Join(root,path)}
    path,err:=filepath.Abs(path);if err!=nil{return nil,nil,err}
    if filepath.Ext(path)!=".json"||!in(root,path){return nil,nil,fmt.Errorf("external manual manifest must be inside the selected local module")}
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path{return nil,nil,fmt.Errorf("external manual manifest is not a canonical physical file")}
    info,err:=os.Lstat(actual)
    if err!=nil||!info.Mode().IsRegular(){return nil,nil,fmt.Errorf("external manual manifest is not a regular file")}
    raw,err:=os.ReadFile(actual);if err!=nil{return nil,nil,err}
    // The exact version-specific raw manifest parser still checks all
    // physical input custody and canonical closed fields. No state proof
    // is synthesized from an ordinary v1 selection.
    var fields map[string]json.RawMessage
    var schema string
    if json.Unmarshal(raw,&fields)==nil&&json.Unmarshal(fields["schema"],&schema)==nil&&schema=="go2rust-external-manual/v2"{
        state,err:=prepareTypedIRExternalValueStartupPlan(root,actual,raw);if err!=nil{return nil,nil,err}
        if state==nil||state.base==nil{return nil,nil,fmt.Errorf("missing actual explicit external initialized state plan")}
        return state.base,state,nil
    }
    plan,err:=prepareTypedIRExternalPlan(root,actual,raw)
    return plan,nil,err
}

// Combined local v3/initialized value capsule remains a distinct
// explicit sole-local scope. It must use one actual bound graph.
// Before common verification do not require the final unsafe source
// disposition; it is derived only after that verification.
func checkTypedIRExternalLocalManualBinding(p *IRProgram,b *typedIRInstanceBindings)error{
    if p.manualPlan==nil{return nil}
    if p.externalValueStartup==nil||p.manualPlan.program!=p||len(p.manualPlan.omissions)==0||
        b==nil||b.Program!=p||b.Graph==nil||b.Graph.manualPlan!=p.manualPlan{
        return fmt.Errorf("different explicit combined local v3 and initialized value binding")
    }
    if err:=checkTypedIRExternalValueStartupScope(p,p.externalValueStartup);err!=nil{return err}
    for _,bound:=range p.manualBodies{
        if bound==nil||bound.bindings!=b{return fmt.Errorf("different combined manual body binding")}
    }
    for _,bound:=range p.manualInitializers{
        if bound==nil||bound.bindings!=b{return fmt.Errorf("different combined manual initializer binding")}
    }
    for _,owner:=range p.manualInitializerOwners{
        if owner==nil||owner.bindings!=b{return fmt.Errorf("different combined manual initializer owner")}
    }
    return nil
}

// Freeze direct explicit provider only after all actual bodies and
// dynamic method roots have stabilized. Preparing local types/source
// does not itself establish a callable or stock authority.
func(p *IRProgram) prepareExternalManualProgram(b *typedIRInstanceBindings)error{
    if p==nil{return fmt.Errorf("missing external manual program")}
    if p.externalPlan==nil{
        if p.externalManualProvider!=nil||p.externalValueStartup!=nil||p.externalValueEmission!=nil||len(p.externalManualEmissions)!=0{return fmt.Errorf("unowned external manual provider")}
        return nil
    }
    if p.externalManualProvider!=nil||p.externalValueEmission!=nil||len(p.externalManualEmissions)!=0||p.Entry==0||len(p.TestRoots)!=0||
        b==nil||b.Program!=p||b.Graph==nil{
        return fmt.Errorf("different explicit external manual program transaction")
    }
    if err:=checkTypedIRExternalLocalManualBinding(p,b);err!=nil{return err}
    var provider *typedIRExternalProvider
    var err error
    if p.externalValueStartup!=nil{provider,err=prepareTypedIRExternalValueProvider(p,b,p.externalValueStartup)}else{provider,err=prepareTypedIRExternalProvider(p,b,p.externalPlan)}
    if err!=nil{return err}
    p.externalManualProvider=provider
    return p.verifyExternalManualProgram()
}

func(p *IRProgram) verifyExternalManualProgram()error{
    if p==nil{return fmt.Errorf("missing external manual program receipt")}
    if p.externalPlan==nil{
        if p.externalManualProvider!=nil||p.externalValueStartup!=nil||p.externalValueEmission!=nil{return fmt.Errorf("unowned external manual provider")}
        return nil
    }
    provider:=p.externalManualProvider
    if provider==nil||provider.program!=p||provider.plan!=p.externalPlan||
        p.externalPlan.owner==nil||p.externalPlan.owner.Package==nil||
        provider.valueStartup!=p.externalValueStartup{
        return fmt.Errorf("missing matching explicit external source/call/startup transaction")
    }
    if err:=checkTypedIRExternalLocalManualBinding(p,provider.bindings);err!=nil{return err}
    if p.externalValueStartup!=nil{
        if provider.startup!=nil||provider.valueImports==nil||provider.valueImports.program!=p||
            provider.valueImports.owner!=p.externalPlan.owner||p.externalValueStartup.owner!=p.externalPlan.owner{
            return fmt.Errorf("missing actual explicit external initialized value startup transaction")
        }
    }else if provider.startup==nil||provider.startup.program!=p||provider.startup.owner!=p.externalPlan.owner||
        provider.valueImports!=nil||p.externalValueEmission!=nil{
        return fmt.Errorf("missing matching explicit external closed source startup transaction")
    }
    return provider.revalidate()
}

func(p *IRProgram) ownsExternalManualImport(source,dep *types.Package)bool{
    if p==nil||p.externalPlan==nil||p.externalManualProvider==nil{return false}
    provider:=p.externalManualProvider
    return provider.program==p&&provider.plan==p.externalPlan&&provider.valueStartup==p.externalValueStartup&&provider.ownsImport(p,source,dep)
}

func(e irRustEmitter) externalManualInstruction(i IRInstr)(string,bool,error){
    if e.p==nil||e.p.externalManualProvider==nil{return "",false,nil}
    provider:=e.p.externalManualProvider
    if e.p.externalPlan==nil||provider.program!=e.p||provider.plan!=e.p.externalPlan{
        return "",true,fmt.Errorf("different actual external manual emission transaction")
    }
    return provider.instruction(e,i)
}

// Capture actual generated source bytes of final checked external
// invocation sites in their real emitted caller, not by searching
// generated text after the fact. Only explicit external callers
// receive this optional renderer receipt.
type typedIRExternalEmissionKey struct {
    caller IRSymbolID
    block IRBlockID
    instruction int
}
type typedIRExternalCallEmission struct {
    provider *typedIRExternalProvider
    function *IRFunction
    file IRFileID
    functionStart int
    rustSymbol string
}
type typedIRExternalEmittedSite struct {
    site *typedIRCheckedExternalFunctionSite
    file IRFileID
    rustSymbol string
    start,end int
    digest string
}
func(c *typedIRExternalCallEmission) record(e irRustEmitter,block IRBlockID,index int,i IRInstr,relative int,rendered string)error{
    p:=e.p
    if c==nil||p==nil||e.fn==nil||p.externalManualProvider!=c.provider||c.provider==nil||
        c.function!=e.fn||c.file!=e.fn.File||c.rustSymbol!=e.unqualified(e.fn.Symbol)||
        p.externalManualEmissions==nil||relative<0{return fmt.Errorf("different actual external caller emission owner")}
    var site *typedIRCheckedExternalFunctionSite
    for _,candidate:=range c.provider.byCaller[e.fn]{
        if candidate!=nil&&candidate.block==block&&candidate.index==index{
            if site!=nil{return fmt.Errorf("duplicate actual external call emission site")}
            site=candidate
        }
    }
    if site==nil{return nil}
    key:=typedIRExternalEmissionKey{e.fn.Symbol,block,index}
    if _,exists:=p.externalManualEmissions[key];exists||
        !reflect.DeepEqual(site.instruction,typedIRMethodSiteCloneInstruction(i))||rendered==""{
        return fmt.Errorf("different actual external call instruction emission")
    }
    start:=c.functionStart+relative
    p.externalManualEmissions[key]=typedIRExternalEmittedSite{site:site,file:c.file,
        rustSymbol:c.rustSymbol,start:start,end:start+len(rendered),digest:typedIRManualDigest([]byte(rendered))}
    return nil
}

type typedIRExternalManualAssetReceipt struct {
    Schema string `json:"schema"`
    ManifestPath string `json:"manifest_path"`
    ManifestSHA256 string `json:"manifest_sha256"`
    ManualExternalFunctionCount int `json:"manual_external_function_count"`
    ManualExternalCallSiteCount int `json:"manual_external_call_site_count"`
    SourceCheckedExternalFiles int `json:"source_checked_external_files"`
    GeneratedLocalSourceFiles int `json:"generated_local_source_files"`
    StartupReceiptPath string `json:"startup_receipt_path"`
    ReadOnlyRuntimePath string `json:"readonly_runtime_path,omitempty"`
    ReadOnlyRuntimeSHA256 string `json:"readonly_runtime_sha256,omitempty"`
    *typedIRExternalArtifactPacket
}

// External source files are source-checked custody, NOT generated
// local file counterparts. Emit only the actual separately owned hand
// Rust implementation, typed ABI wrapper and explicit source/call/
// startup evidence, retaining the existing local source manifest.
func appendTypedIRExternalManualAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    p:=e.p
    if p==nil||root==nil||out==nil{return fmt.Errorf("missing external manual output owner")}
    if p.externalPlan==nil{
        if p.externalManualProvider!=nil{return fmt.Errorf("unowned external manual output")}
        return nil
    }
    if err:=p.verifyExternalManualProgram();err!=nil{return err}
    packet,err:=p.externalManualProvider.artifacts(e);if err!=nil{return err}
    if packet==nil||len(packet.Functions)==0{return fmt.Errorf("missing actual external callable asset receipt")}
    sourceFiles:=len(p.externalPlan.owner.files)
    schema:="go2rust-external-manual-adapters/receipt-v1"
    if p.externalValueStartup!=nil{
        if packet.Startup!=nil||sourceFiles==0||p.externalValueEmission!=nil{return fmt.Errorf("different actual initialized value external asset receipt")}
        schema="go2rust-external-manual-adapters/receipt-v2"
    }else if packet.Startup==nil||len(packet.Startup.SelectedSources)==0||packet.Startup.Role!="source_checked_no_local_initialization"||
        packet.Startup.LocalInitRows!=0||packet.Startup.LocalExplicitInits!=0||len(packet.Startup.DirectDependencies)!=0{
        return fmt.Errorf("missing actual closed external source/initializer asset receipt")
    }
    path:=p.externalPlan.manifestPath
    relative,err:=filepath.Rel(p.Compiler.root,path)
    if err!=nil||!in(p.Compiler.root,path){return fmt.Errorf("different actual external manual manifest path")}
    receipt:=typedIRExternalManualAssetReceipt{Schema:schema,
        ManifestPath:filepath.ToSlash(relative),ManifestSHA256:typedIRManualDigest(p.externalPlan.manifest),
        ManualExternalFunctionCount:len(packet.Functions),SourceCheckedExternalFiles:sourceFiles,
        GeneratedLocalSourceFiles:len(p.Files)-1,StartupReceiptPath:"go2rust-external-source-startup.json",
        typedIRExternalArtifactPacket:packet}
    add:=func(path string,data []byte)error{
        if len(data)==0{return fmt.Errorf("empty actual external manual asset %s",path)}
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate external manual asset %s",path)}
        out[path]=append([]byte(nil),data...);return nil
    }
    seenSymbols:=map[IRSymbolID]bool{}
    seenSites:=map[typedIRExternalEmissionKey]bool{}
    for j,artifact:=range packet.Functions{
        module:=fmt.Sprintf("manual_external_%d",j+1)
        if artifact==nil||artifact.Module!=module||artifact.Role!="manual_external"||
            artifact.Symbol==0||seenSymbols[artifact.Symbol]||p.Function(artifact.Symbol)!=nil||
            artifact.WrapperPath!="src/"+module+".rs"||artifact.SourcePath!="src/"+module+"_source.rs"||
            len(artifact.Sites)==0||typedIRManualDigest(artifact.Wrapper)!=artifact.WrapperSHA256||
            typedIRManualDigest(artifact.Source)!=artifact.RustSHA256{
            return fmt.Errorf("different actual manually owned external callable asset")
        }
        seenSymbols[artifact.Symbol]=true
        for index:=range artifact.Sites{
            site:=&artifact.Sites[index]
            key:=typedIRExternalEmissionKey{site.Caller,site.Block,site.Instruction}
            emitted,ok:=p.externalManualEmissions[key]
            caller:=p.Function(site.Caller)
            raw:=out[site.CallerRust]
            if !ok||seenSites[key]||caller==nil||emitted.site==nil||emitted.site.caller!=caller||
                emitted.site.symbol!=artifact.Symbol||caller.Instance!=site.CallerInstance||
                caller.Closure!=site.CallerClosure||emitted.file!=caller.File||emitted.rustSymbol!=e.unqualified(caller.Symbol)||
                emitted.file==0||int(emitted.file)>=len(p.Files)||
                site.CallerRust!="src/go/"+strings.TrimSuffix(p.Files[emitted.file].Path,".go")+".rs"||
                emitted.start<0||emitted.end<=emitted.start||emitted.end>len(raw)||
                typedIRManualDigest(raw[emitted.start:emitted.end])!=emitted.digest{
                return fmt.Errorf("missing actual generated external call counterpart/emission")
            }
            site.CallerRustSymbol=emitted.rustSymbol;site.CallerFileID=emitted.file
            site.RustStart=emitted.start;site.RustEnd=emitted.end;site.RustSHA256=emitted.digest
            seenSites[key]=true
            receipt.ManualExternalCallSiteCount++
        }
        if err:=add(artifact.WrapperPath,artifact.Wrapper);err!=nil{return err}
        if err:=add(artifact.SourcePath,artifact.Source);err!=nil{return err}
        fmt.Fprintf(root,"mod %s;\n",module)
    }
    if len(seenSites)!=len(p.externalManualEmissions){return fmt.Errorf("incomplete actual emitted external call census")}
    if packet.NeedsReadOnlyBytes{
        path:="src/go_manual_readonly.rs"
        receipt.ReadOnlyRuntimePath=path
        receipt.ReadOnlyRuntimeSHA256=typedIRManualDigest(typedIRManualReadOnlyRuntime)
        if actual,exists:=out[path];exists{
            if !bytes.Equal(actual,typedIRManualReadOnlyRuntime)||strings.Count(root.String(),"mod go_manual_readonly;\n")!=1{
                return fmt.Errorf("different actual shared read-only ABI runtime")
            }
        }else{
            if strings.Contains(root.String(),"mod go_manual_readonly;\n"){return fmt.Errorf("unbound read-only ABI runtime")}
            if err:=add(path,typedIRManualReadOnlyRuntime);err!=nil{return err}
            root.WriteString("mod go_manual_readonly;\n")
        }
    }
    if p.externalValueStartup!=nil{return prepareTypedIRExternalValueEmission(e,root,out,receipt,add)}
    startup,err:=json.MarshalIndent(packet.Startup,"","  ");if err!=nil{return err}
    if err:=add(receipt.StartupReceiptPath,append(startup,'\n'));err!=nil{return err}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
    return add("go2rust-external-manual-adapters.json",append(raw,'\n'))
}
