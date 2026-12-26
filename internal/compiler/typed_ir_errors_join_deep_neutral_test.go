package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

func TestTypedIRErrorsJoinDeepOrdinaryActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_ERRORS_JOIN_DEEP_OUT")!="")
    fixture:=filepath.Join("..","..","testdata","typed_ir","errors_join_deep_neutral")
    mod,e:=os.ReadFile(filepath.Join(fixture,"go.mod.txt"));if e!=nil||len(mod)!=45||typedIRManualDigest(mod)!="6189490657dae0a2e021f181c0550be11ed58cdd8ec26aa4ed3710872813c610"{t.Fatal("exact deep ordinary errors.Join module",e)}
    main,e:=os.ReadFile(filepath.Join(fixture,"main.go.txt"));if e!=nil||len(main)!=1751||typedIRManualDigest(main)!="e873647d3e5a3b8b57a9712b1315afa39cbe2f6d3b22a0fd0254f72dfdf517bd"{t.Fatal("exact deep ordinary errors.Join source",e)}
    dir:=t.TempDir()
    for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e=os.WriteFile(filepath.Join(dir,name),raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual deep ordinary source",e)}
    planner,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||planner==nil||stock==nil||stock.errorWrapping==nil{t.Fatal("actual ordinary canonical deep Join graph/stock",e)}
    sites:=[]typedIRErrorsJoinSite{}
    counts:=map[string]int{}
    for _,site:=range stock.errorWrapping.sites{
        name:=""
        switch site.kind{
        case typedIRStdErrorJoin:name="Join"
        case typedIRStdErrorIs:name="Is"
        default:t.Fatal("unexpected actual deep selected canonical error operation")
        }
        if site.function==nil||site.function.Instance==0||site.owner==nil||site.owner.Path()!="errors"||site.errorMethod==0||
            site.original.Ellipsis||!stock.errorWrapping.owns(stock,site.function,site.original){
            t.Fatal("actual deep canonical stock operation identity",name)
        }
        sites=append(sites,typedIRErrorsJoinSite{site.function.Instance,site.block,site.index,site.original.Span,
            site.original.Symbol,site.original.Inputs,site.original.Results,name,false,site.errorMethod,site.unwrapManyMethod})
        counts[name]++
    }
    if len(sites)!=7||counts["Join"]!=2||counts["Is"]!=5||stock.errorWrapping.inventory["errors"]==nil||
        stock.errorWrapping.comparableSource==nil{t.Fatal("different actual deep canonical operation sites",counts)}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual common ordinary deep Join Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary Rust crate")}
    physical:=map[string]typedIRErrorsJoinPhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted source path",name)}
        physical[name]=typedIRErrorsJoinPhysical{len(code),typedIRManualDigest([]byte(code))}
        names=append(names,name)
    }
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRErrorsJoinPhysical
        Sites []typedIRErrorsJoinSite
        Counts map[string]int
        ActualCanonicalStockJoin,RuntimeExecuted bool
        PhysicalFiles map[string]typedIRErrorsJoinPhysical
    }{"typed-ir-ordinary-errors-join-deep-source-ir-emission/v1","checked_actual_ordinary_deep_errors_join_source_graph_ir_emitted_not_executed",
        map[string]typedIRErrorsJoinPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        sites,counts,true,false,physical}
    sort.Strings(names)
    if out:=os.Getenv("RG_ERRORS_JOIN_DEEP_OUT");out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute deep ordinary output")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out));if e!=nil||parent!=filepath.Dir(out){t.Fatal("exact deep ordinary output parent",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("deep ordinary output already exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("deep ordinary receipt exists")}
        if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
        for _,name:=range names{
            path:=filepath.Join(out,filepath.FromSlash(name))
            if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
            if e=os.WriteFile(path,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
        }
        raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
        if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
    }
}
