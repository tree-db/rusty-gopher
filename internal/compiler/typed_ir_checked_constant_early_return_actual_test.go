package compiler

// A fresh multi-package ordinary source, actual common graph, verified
// IR and ordinary production Rust emitter in one transaction. The
// separate target runner can build this actual crate and the exact same
// authored Go module; no hand adapter or named fixture gate participates.
import(
    "encoding/json"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
    "go/ast"
    "go/types"
)

const typedIRConstantEarlyReturnNeutralModule="example.test/constearly"
type typedIRConstantEarlyReturnNeutralPhysical struct{
    Bytes int `json:"bytes"`
    SHA256 string `json:"sha256"`
}
type typedIRConstantEarlyReturnNeutralReceipt struct{
    Schema string `json:"schema"`
    Status string `json:"status"`
    SourceFiles map[string]typedIRConstantEarlyReturnNeutralPhysical `json:"actual_checked_source_files"`
    GraphInstances int `json:"actual_graph_instances"`
    GeneratedFrames int `json:"actual_generated_frames"`
    Positive []*typedIRCheckedConstantEarlyReturnIRReceipt `json:"actual_constant_return_ir"`
    NegativeGenerated []string `json:"ordinary_nonreduced_generated_frames"`
    FlagsInit IRInstanceID `json:"original_imported_package_init_instance"`
    HiddenTailNotDemanded bool `json:"actual_hidden_tail_function_not_demanded"`
    AtomicAddNotDemanded bool `json:"actual_unreachable_atomic_add_not_demanded"`
    ActiveAtomicAddUint64 IRInstanceID `json:"actual_active_atomic_add_uint64_instance"`
    Emitted map[string]typedIRConstantEarlyReturnNeutralPhysical `json:"actual_emitted_rust_files"`
    RuntimeExecuted bool `json:"runtime_executed"`
}

func typedIRConstantEarlyReturnNeutralInput(t *testing.T)(*IRProgram,map[string]typedIRConstantEarlyReturnNeutralPhysical){
    t.Helper()
    base:=filepath.Join("..","..","testdata","typed_ir","constant_early_return_neutral")
    root:=t.TempDir()
    pins:=map[string]typedIRConstantEarlyReturnNeutralPhysical{}
    for _,row:=range []struct{fixture,dst string;bytes int;sha string}{
        {"go.mod.txt","go.mod",42,"989f8540e82d7626e1bce66896c8d221c48d6df3c013ed92b8439eb230de1281"},
        {"flags/flags.go.txt","flags/flags.go",80,"47391a87fa6ce0f94315b20dea9a0073d4b05af789c539016dc6246384645c96"},
        {"cmd/probe/main.go.txt","cmd/probe/main.go",1497,"ffefb51c582c8fe549eec0fc5ec9cc73295bbc3c57b6531cf87dab931f555013"},
    }{
        raw,e:=os.ReadFile(filepath.Join(base,filepath.FromSlash(row.fixture)))
        if e!=nil||len(raw)!=row.bytes||typedIRManualDigest(raw)!=row.sha{t.Fatal("different exact original neutral source fixture",row.fixture,e)}
        target:=filepath.Join(root,filepath.FromSlash(row.dst))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
        pins[row.dst]=typedIRConstantEarlyReturnNeutralPhysical{row.bytes,row.sha}
    }
    p,e:=loadTypedIR(root,"./cmd/probe","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.manualPlan!=nil||p.archiveSource!=nil||p.ownedV7!=nil||p.selectedSourceDispositions!=nil{
        t.Fatal("actual unconfigured ordinary checked neutral source",e)
    }
    actual:=map[string]bool{}
    for _,f:=range p.Files[1:]{
        rel,e:=filepath.Rel(root,f.Physical)
        if e!=nil{t.Fatal(e)}
        rel=filepath.ToSlash(rel);pin,ok:=pins[rel]
        if !ok||rel=="go.mod"||actual[rel]||len(f.Source)!=pin.Bytes||typedIRManualDigest(f.Source)!=pin.SHA256{
            t.Fatal("different exact actual selected neutral Go source leaf",rel)
        }
        actual[rel]=true
    }
    if len(actual)!=2{t.Fatal("missing actual two selected original source files")}
    return p,pins
}

// This ordinary test suite may run on other supported Go toolchains.
// The deployed atomic source provider has an explicit pinned non-race
// Go1.26.3 linux/amd64 profile. Discover the actual effective driver and
// selected package inventory rather than assuming the test binary's
// runtime version or host architecture. An explicit artifact request
// must never turn an unsupported profile into a successful skipped test.
func typedIRConstantEarlyReturnRequireAtomicProfile(t *testing.T,explicit bool){
    t.Helper()
    unsupported:=func(detail string){
        if explicit{t.Fatalf("explicit constant-return atomic qualification requires the pinned actual Go profile: %s",detail)}
        t.Skipf("ordinary constant-return atomic source profile not selected: %s",detail)
    }
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil{
        unsupported("unavailable effective local Go driver profile")
        return
    }
    if env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        unsupported("different effective Go version/target/flags")
        return
    }
    raw,e=typedIRGoOutput(root,"list","-json","sync/atomic")
    var selected struct{
        ImportPath string
        Standard,Goroot bool
        GoFiles,SFiles,CgoFiles,CFiles,CXXFiles,MFiles,FFiles,SwigFiles,SwigCXXFiles,SysoFiles,EmbedFiles,EmbedPatterns []string
    }
    if e!=nil||json.Unmarshal(raw,&selected)!=nil{
        unsupported("unavailable effective selected atomic inventory")
        return
    }
    sort.Strings(selected.GoFiles)
    if selected.ImportPath!="sync/atomic"||!selected.Standard||!selected.Goroot||
        strings.Join(selected.GoFiles,",")!="doc.go,doc_64.go,type.go,value.go"||
        len(selected.SFiles)!=1||selected.SFiles[0]!="asm.s"||
        len(selected.CgoFiles)+len(selected.CFiles)+len(selected.CXXFiles)+len(selected.MFiles)+len(selected.FFiles)+
        len(selected.SwigFiles)+len(selected.SwigCXXFiles)+len(selected.SysoFiles)+len(selected.EmbedFiles)+len(selected.EmbedPatterns)!=0{
        unsupported("different effective selected non-race atomic inventory")
    }
}

func TestTypedIRCheckedConstantEarlyReturnActualEmit(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,os.Getenv("RG_CONSTANT_EARLY_RETURN_OUT")!="")
    p,pins:=typedIRConstantEarlyReturnNeutralInput(t)
    main,flags:=p.Compiler.pkgs[typedIRConstantEarlyReturnNeutralModule+"/cmd/probe"],p.Compiler.pkgs[typedIRConstantEarlyReturnNeutralModule+"/flags"]
    if main==nil||flags==nil||main.Type==nil||flags.Type==nil{t.Fatal("actual checked original neutral source packages")}
    imported:=false
    for _,owner:=range main.Type.Imports(){if owner==flags.Type{imported=true}}
    if !imported{t.Fatal("actual selected checked imported constant package before graph")}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||!b.Graph.constantEarlyReturnOrdinaryGraph(){t.Fatal("actual ordinary complete neutral graph",e)}
    graph:=b.Graph
    if graph.expanded!=len(graph.instances){t.Fatal("incomplete actual graph")}
    hidden,_:=main.Type.Scope().Lookup("hidden").(*types.Func)
    if hidden==nil||len(graph.byOrigin[hidden])!=0{t.Fatal("unreachable original hidden tail function incorrectly demanded")}
    // The actual original source contains atomic.Uint64.Add calls, including
    // a direct call inside disabledStats. They remain selected source
    // content but are not reachable callable instances.
    var activeAtomic *typedIRInstance
    for _,x:=range graph.Instances(){
        if x.Origin==nil||x.Origin.Pkg()==nil||x.Origin.Pkg().Path()!="sync/atomic"{continue}
        if x.Origin.Name()=="Add"{t.Fatal("unreachable original typed atomic.Add source call incorrectly demanded")}
        if x.Origin.Name()=="AddUint64"{
            if activeAtomic!=nil||!x.External||x.Origin.Pkg().Scope().Lookup("AddUint64")!=x.Origin{
                t.Fatal("actual unique canonical active receiverless atomic AddUint64")
            }
            activeAtomic=x
        }
    }
    if activeAtomic==nil{t.Fatal("active independent original atomic.AddUint64 call must remain demanded")}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual common checked graph lowering",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary verifier",e)}
    positive:=map[string]int{"disabledStats":3,"skip":2,"arithmetic":1}
    negative:=map[string]bool{"falseGuard":false,"runtimeGuard":false,"initializedGuard":false,"prefixEffect":false,"mark":false,"activeAtomic":false}
    receipt:=&typedIRConstantEarlyReturnNeutralReceipt{
        Schema:"typed-ir-ordinary-constant-return-neutral-source-ir-emission/v1",
        Status:"checked_actual_ordinary_constant_return_source_graph_ir_and_emitted_rust_not_executed",
        SourceFiles:pins,GraphInstances:len(graph.Instances()),GeneratedFrames:len(p.Functions),
        HiddenTailNotDemanded:true,AtomicAddNotDemanded:true,ActiveAtomicAddUint64:activeAtomic.ID,
    }
    found:=map[string]bool{}
    for _,f:=range p.Functions{
        if f==nil||f.Closure!=0||f.InitOwner{continue}
        x:=graph.Instance(f.Instance)
        if x==nil||x.Origin==nil{t.Fatal("actual generated frame lost checked instance")}
        name:=x.Origin.Name()
        proof,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,f)
        if e!=nil{t.Fatal("actual checked constant-return receipt",name,e)}
        if n,ok:=positive[name];ok&&x.Package==main{
            if found[name]||proof==nil||len(proof.UnreachableTail)!=n||!proof.TailUnreachable||proof.TailOperationsEmitted||
                proof.Status!="checked_actual_ordinary_constant_return_source_graph_ir_unreachable_tail"||
                x.constantEarlyReturn==nil||len(graph.refs[x.ID])!=0{
                t.Fatal("actual original generated constant-return frame",name)
            }
            found[name]=true
            receipt.Positive=append(receipt.Positive,proof)
        }else{
            if proof!=nil{t.Fatal("unexpected actual reduced frame",name)}
            if _,ok:=negative[name];ok&&x.Package==main{
                if negative[name]||x.constantEarlyReturn!=nil{t.Fatal("ordinary active source was incorrectly reduced",name)}
                negative[name]=true
                receipt.NegativeGenerated=append(receipt.NegativeGenerated,name)
            }
        }
    }
    if len(found)!=len(positive){t.Fatal("missing actual ordinary generated constant-return source frames")}
    for n,ok:=range negative{if !ok{t.Fatal("missing actual ordinary nonreduced generated frame",n)}}
    sort.Slice(receipt.Positive,func(i,j int)bool{return receipt.Positive[i].Declaration<receipt.Positive[j].Declaration})
    sort.Strings(receipt.NegativeGenerated)
    pkgID:=p.packageIDs[flags.Type]
    if pkgID==0||int(pkgID)>=len(p.Packages)||len(p.Packages[pkgID].InitFuncs)!=1{t.Fatal("actual imported original initializer not retained")}
    initFrame:=p.Function(p.Packages[pkgID].InitFuncs[0])
    if initFrame==nil||initFrame.InitOwner||initFrame.Decl==nil{t.Fatal("actual original imported explicit init frame")}
    initInst:=graph.Instance(initFrame.Instance)
    if initInst==nil||initInst.Origin==nil||initInst.Origin.Name()!="init"||initInst.constantEarlyReturn!=nil{
        t.Fatal("actual imported original init independent from constant source proof")
    }
    receipt.FlagsInit=initInst.ID
    activeFn,_:=main.Type.Scope().Lookup("activeAtomic").(*types.Func)
    activeIDs:=graph.byOrigin[activeFn]
    if activeFn==nil||len(activeIDs)!=1{t.Fatal("actual source active atomic control frame")}
    activeFrame:=p.Function(b.functions[activeIDs[0]])
    if activeFrame==nil||activeFrame.Decl==nil{t.Fatal("actual lowered active atomic control frame")}
    var activeCall *ast.CallExpr
    ast.Inspect(activeFrame.Decl.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if ok&&main.Info.Uses[sel.Sel]==activeAtomic.Origin{
            if activeCall!=nil{t.Fatal("duplicate actual original active atomic source call")}
            activeCall=call
        }
        return true
    })
    if activeCall==nil{t.Fatal("missing actual source atomic control call")}
    ref,ok:=graph.Resolve(activeFrame.Instance,activeCall.Fun)
    if !ok||ref.Origin!=activeAtomic.Origin||ref.Instance!=activeAtomic.ID||ref.Kind!=typedIRDirectFunction{
        t.Fatal("actual active atomic source graph call")
    }
    var activeSymbol IRSymbolID
    for _,block:=range activeFrame.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Span!=p.SpanNode(activeCall)||i.Op!=IRCall{continue}
        if activeSymbol!=0||i.Symbol==0||i.Instance!=activeAtomic.ID||i.Callee!=0||
            int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=activeAtomic.Origin{
            t.Fatal("different actual active source atomic IR call")
        }
        activeSymbol=i.Symbol
    }}
    if activeSymbol==0{t.Fatal("missing exact actual active atomic IR call")}
    // This is the common ordinary emitter, not a custom neutral renderer.
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal(e)}
    roots,e:=inventory.localRoots()
    if e!=nil||len(roots)!=0{t.Fatal("different actual neutral ordinary local interface root",e)}
    planner,e:=inventory.finish()
    if e!=nil{t.Fatal(e)}
    stock,e:=prepareTypedIRStock(planner,b)
    if e!=nil||stock==nil||stock.atomics==nil||!stock.atomics.ownsStandardImport(main.Type,activeAtomic.Origin.Pkg())||
        !stock.atomics.usedBy[activeFrame][activeSymbol]{t.Fatal("actual ordinary independently active canonical atomic provider",e)}
    roots,e=planner.dynamicMethodRoots()
    if e!=nil||len(roots)!=0{t.Fatal("different actual neutral ordinary dynamic method root",e)}
    if e=graph.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual ordinary Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary neutral emitted crate")}
    receipt.Emitted=map[string]typedIRConstantEarlyReturnNeutralPhysical{}
    names:=[]string{}
    for name,data:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||
            strings.HasPrefix(name,"../")||len(data)==0{t.Fatal("different actual ordinary emitted file path",name)}
        receipt.Emitted[name]=typedIRConstantEarlyReturnNeutralPhysical{len(data),typedIRManualDigest([]byte(data))}
        names=append(names,name)
    }
    sort.Strings(names)
    if out:=os.Getenv("RG_CONSTANT_EARLY_RETURN_OUT");out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute emitted actual neutral destination required")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out))
        if e!=nil||parent!=filepath.Dir(out){t.Fatal("actual neutral output parent custody",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("actual neutral output already exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("actual neutral receipt already exists")}
        if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
        for _,name:=range names{
            target:=filepath.Join(out,filepath.FromSlash(name))
            if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
            if e=os.WriteFile(target,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
        }
        raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
        if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
    }
}
