package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "go/types"
)

// First explicit manual route only reads a canonical local manifest
// under the same captured Go module root. It is never discovered by a
// source-name convention and never enables the legacy backend.
func typedIRManualInputBytes(p *IRProgram,name string)(string,[]byte,error){
    if p==nil||p.Compiler==nil||name==""{return "",nil,fmt.Errorf("missing explicit manual manifest")}
    root,err:=filepath.Abs(p.Compiler.root);if err!=nil{return "",nil,err}
    root,err=filepath.EvalSymlinks(root);if err!=nil{return "",nil,err}
    path:=name
    if !filepath.IsAbs(path){path=filepath.Join(root,path)}
    path,err=filepath.Abs(path);if err!=nil{return "",nil,err}
    if filepath.Ext(path)!=".json"||!in(root,path){return "",nil,fmt.Errorf("manual manifest must be inside the selected local module")}
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path{return "",nil,fmt.Errorf("manual manifest is not a canonical physical file")}
    info,err:=os.Lstat(actual)
    if err!=nil||!info.Mode().IsRegular(){return "",nil,fmt.Errorf("manual manifest is not a regular file")}
    raw,err:=os.ReadFile(actual)
    return actual,raw,err
}

func prepareTypedIRManualInput(p *IRProgram,name string)error{
    if p==nil||p.manualPlan!=nil||p.manualManifestPath!=""||len(p.manualBodies)!=0||
        len(p.manualInitializers)!=0||len(p.manualInitializerOwners)!=0||p.Entry==0||len(p.TestRoots)!=0{return fmt.Errorf("invalid repeated or noncommand manual adapter opt-in")}
    path,raw,err:=typedIRManualInputBytes(p,name);if err!=nil{return err}
    var m *typedIRManualPlan
    if p.ownedV7!=nil{
        if path!=p.ownedV7.path||!bytes.Equal(raw,p.ownedV7.raw){return fmt.Errorf("different v7 prebound manifest source")}
        m,err=p.ownedV7.prepareManualPlan(p)
    }else{m,err=prepareTypedIRManualPlan(p,filepath.Dir(path),raw)}
    if err!=nil{return err}
    p.manualPlan=m;p.manualManifestPath=path
    p.manualBodies=make(map[IRSymbolID]*typedIRManualBinding)
    if len(m.initializers)!=0{
        p.manualInitializers=make(map[int]*typedIRManualInitializerBinding)
        p.manualInitializerOwners=make(map[IRSymbolID]*typedIRManualInitOwner)
    }
    return nil
}
func(p *IRProgram) recheckManualInput()error{
    if p==nil||p.manualPlan==nil||p.manualManifestPath==""||p.manualPlan.program!=p{
        return fmt.Errorf("missing actual manual manifest transaction")
    }
    path,raw,err:=typedIRManualInputBytes(p,p.manualManifestPath);if err!=nil{return err}
    if path!=p.manualManifestPath||filepath.Dir(path)!=p.manualPlan.root||
        !bytes.Equal(raw,p.manualPlan.manifest){return fmt.Errorf("explicit manual manifest changed during translation")}
    return p.manualPlan.recheckSources()
}

func sameTypedIRManualBinding(a,b *typedIRManualBinding)bool{
    return a!=nil&&b!=nil&&a.decl==b.decl&&a.bindings==b.bindings&&a.function==b.function&&a.receiver==b.receiver&&a.receiverValue==b.receiverValue&&
        typedIRManualSameTypeIDs(a.params,b.params)&&typedIRManualSameTypeIDs(a.results,b.results)
}

// Whole program check in addition to the common type/dominance and
// per-body checker. All explicit manifest entries must actually be
// bound, and ordinary references to a manual declaration may only be
// checked receiverless direct calls in this first ABI scope.
func verifyTypedIRManualProgram(p *IRProgram)error{
    if p==nil{return fmt.Errorf("missing manual program verification owner")}
    initProof,err:=verifyTypedIRManualInitializers(p);if err!=nil{return err}
    if p.manualPlan==nil{
        if p.manualManifestPath!=""||len(p.manualBodies)!=0{return fmt.Errorf("unexpected manual adapter metadata")}
        for _,f:=range p.Functions{if f.ManualAdapter!=0{return fmt.Errorf("unowned manual body marker")}}
        return nil
    }
    if p.Entry==0||len(p.TestRoots)!=0||p.manualPlan.program!=p||p.manualManifestPath==""||
        len(p.manualBodies)==0&&initProof==nil{return fmt.Errorf("missing complete actual local manual body or initializer set")}
    var graph *typedIRInstanceBindings
    if initProof!=nil{graph=initProof.bindings}
    actual:=map[IRSymbolID]*typedIRManualBinding{}
    for _,f:=range p.Functions{
        if err:=verifyTypedIRManualBody(p,f);err!=nil{return err}
        if f.ManualAdapter==0{continue}
        own:=p.manualBodies[f.Symbol]
        if own==nil||own.bindings==nil||own.bindings.Program!=p||own.function!=f||
            own.decl==nil||f.Symbol==p.Entry{return fmt.Errorf("different actual manual local body owner")}
        if graph==nil{graph=own.bindings}
        if graph!=own.bindings||actual[f.Symbol]!=nil{return fmt.Errorf("different actual manual body graph")}
        actual[f.Symbol]=own
    }
    if graph==nil||len(actual)!=len(p.manualBodies){return fmt.Errorf("incomplete actual manual body census")}
    bound,err:=p.manualPlan.bindAll(graph);if err!=nil{return err}
    if len(bound)!=len(actual){return fmt.Errorf("incomplete actual reached manual manifest")}
    for _,b:=range bound{if b==nil||b.function==nil||!sameTypedIRManualBinding(actual[b.function.Symbol],b){return fmt.Errorf("different final manual manifest binding")}}
    if err:=verifyTypedIRManualMethodUses(p,graph,actual);err!=nil{return err}
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            own:=actual[i.Symbol]
            if own==nil{continue}
            if i.Op==IRManualInvoke{
                // The exact self marker and sole invocation were checked
                // by verifyTypedIRManualBody in this physical body.
                if own.function!=f{return irUnsupported(i.Span,"manual invocation has different body owner")}
                continue
            }
            if own.decl.receiver!=nil{
                // The separate exact source/graph/physical method proof
                // above accounts for each sole ordinary direct use.
                if i.Op!=IRMethodRef{return irUnsupported(i.Span,"manual value method reference has no checked direct use")}
                continue
            }
            target:=own.function
            if i.Op!=IRCall||i.Instance!=target.Instance||i.Callee!=0||i.Closure!=0||
                i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
                i.Spread||i.Ellipsis||len(i.Places)!=0||
                i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||
                !types.Identical(p.Types[i.Type].Go,p.Types[target.Signature].Go)||
                len(i.Inputs)!=len(own.params)||(len(i.Results)!=0&&len(i.Results)!=len(own.results)){
                return irUnsupported(i.Span,"manual adapter reference requires an actual direct checked call")
            }
            for j,id:=range i.Inputs{
                if id==0||int(id)>=len(f.Values)||f.Values[id].Type!=own.params[j]{
                    return irUnsupported(i.Span,"different actual manual call parameter")
                }
            }
            for j,id:=range i.Results{
                if id==0||int(id)>=len(f.Values)||f.Values[id].Type!=own.results[j]{
                    return irUnsupported(i.Span,"different actual manual call result")
                }
            }
        }}
    }
    return nil
}

type typedIRManualAssetReceipt struct {
    Schema string `json:"schema"`
    ManifestPath string `json:"manifest_path"`
    ManifestSHA256 string `json:"manifest_sha256"`
    ManualBodies int `json:"manual_bodies"`
    GeneratedConcreteInstances int `json:"generated_concrete_instances"`
    GeneratedClosureBodies int `json:"generated_closure_bodies"`
    GeneratedPackageInitializers int `json:"generated_package_initializers"`
    GeneratedOperations int `json:"generated_operations"`
    ManualWrapperOperations int `json:"manual_wrapper_operations"`
    ReadOnlyRuntimePath string `json:"readonly_runtime_path,omitempty"`
    ReadOnlyRuntimeSHA256 string `json:"readonly_runtime_sha256,omitempty"`
    ReceiverRuntimePath string `json:"receiver_runtime_path,omitempty"`
    ReceiverRuntimeSHA256 string `json:"receiver_runtime_sha256,omitempty"`
    ResultRuntimePath string `json:"result_runtime_path,omitempty"`
    ResultRuntimeSHA256 string `json:"result_runtime_sha256,omitempty"`
    Adapters []*typedIRManualArtifact `json:"adapters"`
    OwnedResource *typedIROwnedV7ResourceReceipt `json:"owned_resource,omitempty"`
}

// Emit manual ABI wrappers and the exact supplied Rust source as
// distinct physical modules. The original Go counterpart already has
// a verified typed wrapper; do not label that wrapper as generated Go
// body coverage. No manual receipt or asset is present without opt-in.
func appendTypedIRManualAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    p:=e.p
    if p==nil||p.manualPlan==nil||root==nil||out==nil{return fmt.Errorf("missing actual manual asset owner")}
    if p.ownedV7!=nil{return appendTypedIROwnedV7Assets(e,root,out)}
    if err:=verifyTypedIRManualProgram(p);err!=nil{return err}
    for _,own:=range p.manualBodies{
        if own!=nil&&own.decl!=nil&&own.decl.receiver!=nil{
            if err:=verifyTypedIRManualMethodInterfaceScope(p,own.bindings,e.interfaces);err!=nil{return err}
            break // verification covers the complete selected method set
        }
    }
    if err:=p.recheckManualInput();err!=nil{return err}
    moduleRoot,err:=filepath.EvalSymlinks(p.Compiler.root);if err!=nil{return err}
    moduleRoot,err=filepath.Abs(moduleRoot);if err!=nil{return err}
    relative,err:=filepath.Rel(moduleRoot,p.manualManifestPath)
    if err!=nil||!in(moduleRoot,p.manualManifestPath){return fmt.Errorf("different actual manual manifest path")}
    receipt:=typedIRManualAssetReceipt{Schema:"go2rust-manual-adapters/receipt-v1",
        ManifestPath:filepath.ToSlash(relative),ManifestSHA256:typedIRManualDigest(p.manualPlan.manifest)}
    manifest,err:=typedIRManualDecode(p.manualPlan.manifest);if err!=nil{return err}
    if manifest.Schema=="go2rust-manual-adapters/v4"{receipt.Schema="go2rust-manual-adapters/receipt-v3"}
    if manifest.Schema=="go2rust-manual-adapters/v5"{receipt.Schema="go2rust-manual-adapters/receipt-v4"}
    if manifest.Schema=="go2rust-manual-adapters/v6"{receipt.Schema="go2rust-manual-adapters/receipt-v5"}
    if manifest.Schema==typedIRManualBodylessSchema{
        if !p.manualPlan.bodylessOnly||!typedIRManualBodylessProfile(p){return fmt.Errorf("different actual bodyless manual asset owner")}
        receipt.Schema="go2rust-manual-bodyless-adapters/receipt-v1"
    }
    byID:=map[int]*typedIRManualBinding{}
    for _,f:=range p.Functions{
        count:=0;for _,b:=range f.Blocks[1:]{count+=len(b.Instrs)}
        if f.ManualAdapter!=0{
            if byID[f.ManualAdapter]!=nil{return fmt.Errorf("duplicate actual manual adapter ID")}
            byID[f.ManualAdapter]=p.manualBodies[f.Symbol]
            receipt.ManualBodies++;receipt.ManualWrapperOperations+=count
            continue
        }
        receipt.GeneratedOperations+=count
        switch{case f.InitOwner:receipt.GeneratedPackageInitializers++
        case f.Closure!=0:receipt.GeneratedClosureBodies++
        case f.Instance!=0:receipt.GeneratedConcreteInstances++}
    }
    add:=func(path string,data []byte)error{
        if len(data)==0{return fmt.Errorf("empty actual manual asset %s",path)}
        if _,ok:=out[path];ok{return fmt.Errorf("duplicate actual manual asset %s",path)}
        out[path]=append([]byte(nil),data...);return nil
    }
    readonly,receiverBorrow,mediatedResult:=false,false,false
    for _,decl:=range p.manualPlan.decls{
        bound:=byID[decl.id]
        if bound==nil||bound.decl!=decl{return fmt.Errorf("missing actual emitted manual adapter")}
        local:=e;local.fn=bound.function
        artifact,err:=p.manualPlan.artifact(local,bound);if err!=nil{return err}
        original,ok:=out[artifact.OriginalRust]
        if !ok||len(original)==0||artifact.Role!="manual"||
            artifact.Symbol!=bound.function.Symbol{return fmt.Errorf("missing actual original manual source counterpart")}
        if err:=add(artifact.WrapperPath,artifact.Wrapper);err!=nil{return err}
        if err:=add(artifact.SourcePath,artifact.Source);err!=nil{return err}
        fmt.Fprintf(root,"mod %s;\n",artifact.Module)
        readonly=readonly||artifact.NeedsReadOnlyBytes
        receiverBorrow=receiverBorrow||artifact.NeedsReceiverBorrow
        if artifact.ResultModes!=nil{
            if !typedIRManualFreshBytesErrorModes(artifact.ResultModes)||artifact.FreshResultSource==nil||artifact.FreshResultErrorBridge==nil{return fmt.Errorf("different actual emitted mediated result bridge")}
            mediatedResult=true
        }else if artifact.FreshResultSource!=nil||artifact.FreshResultErrorBridge!=nil{return fmt.Errorf("unexpected actual mediated result bridge")}
        receipt.Adapters=append(receipt.Adapters,artifact)
    }
    if readonly{
        receipt.ReadOnlyRuntimePath="src/go_manual_readonly.rs"
        receipt.ReadOnlyRuntimeSHA256=typedIRManualDigest(typedIRManualReadOnlyRuntime)
        if err:=add(receipt.ReadOnlyRuntimePath,typedIRManualReadOnlyRuntime);err!=nil{return err}
        root.WriteString("mod go_manual_readonly;\n")
    }
    if receiverBorrow{
        if manifest.Schema!="go2rust-manual-adapters/v5"{return fmt.Errorf("different explicit pointer receiver manifest")}
        receipt.ReceiverRuntimePath="src/go_manual_receiver.rs"
        receipt.ReceiverRuntimeSHA256=typedIRManualDigest(typedIRManualReceiverRuntime)
        if err:=add(receipt.ReceiverRuntimePath,typedIRManualReceiverRuntime);err!=nil{return err}
        root.WriteString("mod go_manual_receiver;\n")
    }
    if mediatedResult{
        if manifest.Schema!="go2rust-manual-adapters/v6"{return fmt.Errorf("different explicit mediated result manifest")}
        receipt.ResultRuntimePath="src/go_manual_results.rs"
        receipt.ResultRuntimeSHA256=typedIRManualDigest(typedIRManualResultRuntime)
        if err:=add(receipt.ResultRuntimePath,typedIRManualResultRuntime);err!=nil{return err}
        root.WriteString("mod go_manual_results;\n")
    }else if manifest.Schema=="go2rust-manual-adapters/v6"{return fmt.Errorf("missing actual emitted mediated result body")}
    if len(p.manualPlan.initializers)!=0{
        v2,err:=appendTypedIRManualInitializerAssets(e,root,out,receipt,add);if err!=nil{return err}
        raw,err:=json.MarshalIndent(v2,"","  ");if err!=nil{return err}
        return add("go2rust-manual-adapters.json",append(raw,'\n'))
    }
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
    return add("go2rust-manual-adapters.json",append(raw,'\n'))
}
