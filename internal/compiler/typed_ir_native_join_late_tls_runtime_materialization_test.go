package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

const typedIRNativeJoinLateTLSMaterialMod = `module example.test/joinlatetlsmaterial

go 1.26.3
`
const typedIRNativeJoinLateTLSMaterialMain = `package main
import "errors"
func main(){ e:=errors.Join(errors.New("fresh late TLS runtime material")); println(e.Error()) }
`

// New ordinary checked source only. The generated application is never
// invoked by this component; its normal emitter materializes the real
// generic runtime including the compiler-generated formatting tables.
func TestTypedIRNativeJoinLateTLSRuntimeModulesActualEmission(t *testing.T){
    out:=os.Getenv("RG_NATIVE_JOIN_LATE_TLS_RUNTIME_OUT")
    typedIRErrorsJoinRequireOrdinaryProfile(t,out!="")
    mod,main:=[]byte(typedIRNativeJoinLateTLSMaterialMod),[]byte(typedIRNativeJoinLateTLSMaterialMain)
    dir:=t.TempDir()
    for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e:=os.WriteFile(filepath.Join(dir,name),raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{
        t.Fatal("actual ordinary new late TLS runtime source",e)
    }
    q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||stock==nil||stock.errorWrapping==nil{t.Fatal("actual checked canonical Join materialization",e)}
    n:=0
    for _,site:=range stock.errorWrapping.sites{
        if site.kind!=typedIRStdErrorJoin||site.function==nil||site.owner==nil||site.owner.Path()!="errors"||
            !stock.errorWrapping.owns(stock,site.function,site.original)||len(site.original.Inputs)!=1||len(site.original.Results)!=1{
            t.Fatal("different actual selected new canonical Join site")
        }
        n++
    }
    if n!=1{t.Fatal("actual one fresh ordinary Join materialization call",n)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual common ordinary compiler emission",e)}
    modules:=map[string]typedIRErrorsJoinPhysical{}
    for _,name:=range []string{"src/go_interface.rs","src/go_interface_std.rs","src/go_memory.rs","src/go_fmt_scalar.rs"}{
        raw:=[]byte(p.Compiler.files[name])
        if len(raw)==0{t.Fatal("actual requested generic runtime source",name)}
        modules[name]=typedIRErrorsJoinPhysical{len(raw),typedIRManualDigest(raw)}
    }
    if !bytes.Equal([]byte(p.Compiler.files["src/go_interface_std.rs"]),typedIRInterfaceStdRuntime){
        t.Fatal("actual emitted native Join runtime differs from current compiler runtime")
    }
    fmtAsset,e:=typedIRFmtRuntimeAssets(p.Compiler)
    if e!=nil||!bytes.Equal([]byte(p.Compiler.files["src/go_fmt_scalar.rs"]),fmtAsset){
        t.Fatal("actual emitted formatting module differs from current normal compiler asset",e)
    }
    for _,marker:=range []string{"GO_FMT_PRINT_RANGES","fn append_go_shortest_f32","fn append_go_shortest_f64"}{
        if !bytes.Contains(fmtAsset,[]byte(marker)){t.Fatal("actual generated formatter lacks selected material",marker)}
    }
    all:=map[string]typedIRErrorsJoinPhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){
            t.Fatal("different actual physical output path",name)
        }
        all[name]=typedIRErrorsJoinPhysical{len(code),typedIRManualDigest([]byte(code))};names=append(names,name)
    }
    sort.Strings(names)
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRErrorsJoinPhysical
        PhysicalFiles,ActualRuntimeModules map[string]typedIRErrorsJoinPhysical
        ActualJoinSites int
        OriginalGeneratedMainExecuted,RustExecuted bool
    }{"typed-ir-native-join-late-tls-runtime-materialization/v1","actual_fresh_ordinary_source_emitted_current_runtime_without_execution",
        map[string]typedIRErrorsJoinPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        all,modules,n,false,false}
    if out==""{return}
    if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute output")}
    parent,e:=filepath.EvalSymlinks(filepath.Dir(out));if e!=nil||parent!=filepath.Dir(out){t.Fatal("exact output parent",e)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("output exists")}
    if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("receipt exists")}
    if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
    for _,name:=range names{
        path:=filepath.Join(out,filepath.FromSlash(name))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
    }
    raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
    if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
}
