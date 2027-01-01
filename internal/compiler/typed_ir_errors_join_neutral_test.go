package compiler

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

type typedIRErrorsJoinPhysical struct {
    Bytes int `json:"bytes"`
    SHA256 string `json:"sha256"`
}
type typedIRErrorsJoinSite struct {
    Frame IRInstanceID
    Block IRBlockID
    Instruction int
    Span IRSpan
    Symbol IRSymbolID
    Arguments []IRValueID
    Results []IRValueID
    Kind string
    ExplicitSpread bool
    ErrorMethod,UnwrapManyMethod typedIRMethodID
}

func typedIRErrorsJoinPrepareOrdinary(p *IRProgram)(*typedIRInterfacePlanner,*preparedTypedIRStock,error){
    return typedIRErrorsJoinPrepareOrdinaryObserved(p,nil)
}
func typedIRErrorsJoinPrepareOrdinaryObserved(p *IRProgram,observe func(*typedIRInterfacePlanner,*preparedTypedIRStock)error)(*typedIRInterfacePlanner,*preparedTypedIRStock,error){
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{return nil,nil,fmt.Errorf("actual ordinary function graph: %v",e)}
    var planner *typedIRInterfacePlanner
    var stock *preparedTypedIRStock
    for{
        if e=lowerTypedIRInstances(p,b);e!=nil{return nil,nil,e}
        inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,nil,e}
        roots,e:=inventory.localRoots();if e!=nil{return nil,nil,e}
        beforeInstances,beforeClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if b.Graph.expanded!=beforeInstances{return nil,nil,fmt.Errorf("incomplete actual local demand graph")}
        if e=b.Graph.AddRoots(roots);e!=nil{return nil,nil,e}
        localInstances,localClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if localInstances<beforeInstances||localClosures<beforeClosures||b.Graph.expanded!=localInstances{return nil,nil,fmt.Errorf("different actual local demand graph")}
        if beforeInstances!=localInstances||beforeClosures!=localClosures{
            if e=b.AddConcreteBodies();e!=nil{return nil,nil,e}
            continue
        }
        planner,e=inventory.finish();if e!=nil{return nil,nil,e}
        stock,e=prepareTypedIRStockWithStringIndexDiscovery(planner,b,true);if e!=nil{return nil,nil,e}
        if observe!=nil{if e=observe(planner,stock);e!=nil{return nil,nil,e}}
        roots,e=planner.dynamicMethodRoots();if e!=nil{return nil,nil,e}
        beforeInstances,beforeClosures=len(b.Graph.Instances()),len(b.Graph.Closures())
        if e=b.Graph.AddRoots(roots);e!=nil{return nil,nil,e}
        if e=b.AddConcreteBodies();e!=nil{return nil,nil,e}
        if len(b.Graph.Instances())==beforeInstances&&len(b.Graph.Closures())==beforeClosures{
            if e=stock.requireReaderAtConverged(p,planner);e!=nil{return nil,nil,e}
            if e=planner.bindDynamicMethods(b);e!=nil{return nil,nil,e}
            break
        }
    }
    if e=verifyTypedIR(p);e!=nil{return nil,nil,e}
    return planner,stock,nil
}

// The ordinary stock adapter source proof is intentionally tied to its
// supported Go SDK target. A different local toolchain should not make
// the ordinary compiler suite fail, but an explicit qualification or a
// supported profile with mismatched checked source must still fail.
func typedIRErrorsJoinRequireOrdinaryProfile(t *testing.T,explicit bool){
    t.Helper()
    unsupported:=func(detail string){
        if explicit{t.Fatalf("explicit errors.Join qualification requires the pinned actual Go profile: %s",detail)}
        t.Skipf("ordinary errors.Join stock source profile not selected: %s",detail)
    }
    raw,e:=typedIRGoOutput(t.TempDir(),"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","GOFLAGS","GOEXPERIMENT")
    var env struct{GOVERSION,GOOS,GOARCH,GOAMD64,GOFLAGS,GOEXPERIMENT string}
    if e!=nil||json.Unmarshal(raw,&env)!=nil{
        unsupported("unavailable effective local Go driver profile")
        return
    }
    if env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOAMD64!="v1"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        unsupported("different effective Go version/target/flags")
    }
    // On the supported profile, the existing actual stock source,
    // canonical declarations, type/IR and emission checks remain fatal.
}

func TestTypedIRErrorsJoinOrdinaryActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_ERRORS_JOIN_NEUTRAL_OUT")!="")
    fixture:=filepath.Join("..","..","testdata","typed_ir","errors_join_neutral")
    mod,e:=os.ReadFile(filepath.Join(fixture,"go.mod.txt"));if e!=nil||len(mod)!=41||typedIRManualDigest(mod)!="93b338ebe7739fee27182d71484d75af58d3474b12c20b87cdc216f2be51b1c8"{t.Fatal("exact ordinary errors.Join module",e)}
    main,e:=os.ReadFile(filepath.Join(fixture,"main.go.txt"));if e!=nil||len(main)!=2496||typedIRManualDigest(main)!="6f595d129fd3bd433c61df1b0b82ada3fad31700f6d35c96a21fb8699fa5411b"{t.Fatal("exact ordinary errors.Join source",e)}
    dir:=t.TempDir()
    for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e=os.WriteFile(filepath.Join(dir,name),raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual ordinary source",e)}
    planner,stock,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||planner==nil||stock==nil||stock.errorWrapping==nil{t.Fatal("actual common ordinary error graph/stock transaction",e)}
    sites:=[]typedIRErrorsJoinSite{}
    counts:=map[string]int{}
    spreadCount:=0
    for _,site:=range stock.errorWrapping.sites{
        name:=""
        switch site.kind{
        case typedIRStdErrorJoin:name="Join"
        case typedIRStdErrorIs:name="Is"
        case typedIRStdErrorUnwrap:name="Unwrap"
        default:t.Fatal("unexpected actual selected error wrapping operation")
        }
        if site.function==nil||site.function.Instance==0||site.owner==nil||site.owner.Path()!="errors"||site.errorMethod==0||
            !stock.errorWrapping.owns(stock,site.function,site.original){t.Fatal("actual canonical stock operation identity",name)}
        if name=="Join"&&(len(site.original.Inputs)!=1||site.unwrapManyMethod==0||site.original.Callee!=0||
            len(site.original.Results)!=1){t.Fatal("actual packed Join ABI and result",site.original)}
        if site.original.Ellipsis{if name!="Join"{t.Fatal("unexpected actual non-Join spread")};spreadCount++}
        sites=append(sites,typedIRErrorsJoinSite{site.function.Instance,site.block,site.index,site.original.Span,site.original.Symbol,
            site.original.Inputs,site.original.Results,name,site.original.Ellipsis,site.errorMethod,site.unwrapManyMethod})
        counts[name]++
    }
    if counts["Join"]!=6||counts["Is"]!=21||counts["Unwrap"]!=2||spreadCount!=1||
        stock.errorWrapping.inventory["errors"]==nil||stock.errorWrapping.comparableSource==nil{t.Fatal("different exact selected canonical error operation census",counts)}
    // Adjacent actual checked ordinary custom multi-unwrapper source
    // stays outside the canonical native Join provider's Is domain.
    negative:=t.TempDir()
    custom:=[]byte(`package main
import "errors"
type custom struct {}
func (custom) Error() string {return "custom"}
func (custom) Unwrap() []error {return nil}
func main(){ var e error=custom{}; println(errors.Is(e,errors.New("target"))) }
`)
    if e=os.WriteFile(filepath.Join(negative,"go.mod"),mod,0600);e!=nil{t.Fatal(e)}
    if e=os.WriteFile(filepath.Join(negative,"main.go"),custom,0600);e!=nil{t.Fatal(e)}
    np,e:=loadTypedIR(negative,".","omit");if e!=nil||np==nil{t.Fatal("actual checked adjacent custom multi-unwrapper source",e)}
    if _,_,e=typedIRErrorsJoinPrepareOrdinary(np);e==nil||!strings.Contains(e.Error(),"errors.Is multi-unwrapper dynamic family is not yet implemented"){
        t.Fatal("actual ordinary custom multi-unwrapper must retain explicit refusal",e)
    }
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual common ordinary errors.Join Rust emission",e)}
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
        ActualCanonicalStockJoin,CustomMultiUnwrapRefused,RuntimeExecuted bool
        PhysicalFiles map[string]typedIRErrorsJoinPhysical
    }{"typed-ir-ordinary-errors-join-neutral-source-ir-emission/v1","checked_actual_ordinary_errors_join_source_graph_ir_emitted_not_executed",
        map[string]typedIRErrorsJoinPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        sites,counts,true,true,false,physical}
    sort.Strings(names)
    if out:=os.Getenv("RG_ERRORS_JOIN_NEUTRAL_OUT");out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute ordinary control output")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out));if e!=nil||parent!=filepath.Dir(out){t.Fatal("exact ordinary output parent",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("ordinary output already exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("ordinary receipt exists")}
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
