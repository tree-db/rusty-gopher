package compiler

// Existing canonical bytes provider, independently exercised by a
// previously unseen ordinary program. No new stock operation or
// startup-provider permission is introduced by this test.
import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

func TestTypedIRStockBytesDifferentLengthOrderingActualEmit(t *testing.T){
    root:=t.TempDir()
    out:=os.Getenv("RG_STOCK_BYTES_LENGTH_ORDER_OUT")
    unsupported:=func(detail string){
        if out!=""{t.Fatalf("explicit actual stock bytes qualification requires pinned Go source profile: %s",detail)}
        t.Skipf("ordinary stock bytes profile not selected: %s",detail)
    }
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil{unsupported("unavailable effective Go driver");return}
    if env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        unsupported("different effective Go version/target/flags");return
    }
    base:=filepath.Join("..","..","testdata","typed_ir","stock_bytes_length_order")
    sourcePins:=map[string]typedIRProjectedHasNeutralPhysicalRow{}
    for _,row:=range []struct{name,sha string;size int}{
        {"go.mod","cf26ef1dd20930ed11e94f5350a5baa12c4fcf5d188636a1a8dfb221ef5b968a",46},
        {"main.go","ce9451af09ea88259f0cc756b3bfa5ac57309b4147301ecda7f6fd7a8dc52811",318},
    }{
        raw,e:=os.ReadFile(filepath.Join(base,row.name+".txt"))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different exact unseen checked Go fixture",row.name,e)}
        if e=os.WriteFile(filepath.Join(root,row.name),raw,0600);e!=nil{t.Fatal(e)}
        sourcePins[row.name]=typedIRProjectedHasNeutralPhysicalRow{row.name,row.sha,row.size,"actual_checked_go_source"}
    }
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.StockProfile==nil{t.Fatal("actual ordinary checked bytes fixture",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual complete ordinary graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal(e)}
    roots,e:=inventory.localRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic local roots",e)}
    planner,e:=inventory.finish()
    if e!=nil{t.Fatal(e)}
    stock,e:=prepareTypedIRStock(planner,b)
    if e!=nil||stock==nil||stock.bytesProvider==nil{t.Fatal("actual existing canonical stock bytes provider",e)}
    provider:=stock.bytesProvider
    pkg:=p.Compiler.pkgs["example.test/byteslengthorder"]
    if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1||provider.stock!=pkg.Type.Imports()[0]||
        provider.profile==nil||len(provider.owners)!=1||!provider.ownsStandardImport(pkg.Type,provider.stock){
        t.Fatal("actual direct importer and selected native stock comparison source")
    }
    profile,e:=authenticateTypedIRBytesSource(p.StockProfile)
    if e!=nil||profile==nil||*profile!=*provider.profile{t.Fatal("actual pinned stock bytes/bytealg source",e)}
    found:=map[string]int{}
    sourceSites:=map[IRSpan]*ast.CallExpr{}
    for _,file:=range pkg.Files{ast.Inspect(file,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr);if !ok{return true}
        sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok{return true}
        fn,_:=pkg.Info.Uses[sel.Sel].(*types.Func)
        if fn!=nil&&fn.Pkg()==provider.stock{
            span:=p.SpanNode(c)
            if sourceSites[span]!=nil{t.Fatal("duplicate actual checked bytes call span")}
            sourceSites[span]=c
        }
        return true
    })}
    for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
        obj,_:=provider.symbol(i.Symbol).(*types.Func)
        if obj==nil||obj.Pkg()!=provider.stock{continue}
        if _,e=provider.checkCall(f,i);e!=nil{t.Fatal("actual exact checked sampled byte descriptors",e)}
        call:=sourceSites[i.Span]
        if call==nil{t.Fatal("actual source bytes call missing from IR")}
        ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
        if !ok||ref.Origin!=obj||ref.Instance!=i.Instance||ref.Kind!=typedIRDirectFunction{t.Fatal("actual checked direct canonical callable identity")}
        delete(sourceSites,i.Span)
        found[obj.Name()]++
    }}}
    if len(sourceSites)!=0||len(found)!=2||found["Equal"]!=1||found["Compare"]!=1{t.Fatal("complete actual unseen bytes call census",found)}
    roots,e=planner.dynamicMethodRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",e)}
    if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual common ordinary Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual common emitted ordinary crate")}
    physical:=[]typedIRProjectedHasNeutralPhysicalRow{}
    names:=[]string{}
    for name,data:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted file path",name)}
        physical=append(physical,typedIRProjectedHasNeutralPhysicalRow{name,typedIRManualDigest([]byte(data)),len(data),"actual_emitted_ordinary_source"})
        names=append(names,name)
    }
    sort.Strings(names)
    sort.Slice(physical,func(i,j int)bool{return physical[i].Path<physical[j].Path})
    receipt:=struct{
        Schema,Status string
        Source map[string]typedIRProjectedHasNeutralPhysicalRow
        ActualCanonicalCallSites map[string]int
        PhysicalFiles []typedIRProjectedHasNeutralPhysicalRow
        RustExecuted bool
    }{"typed-ir-stock-bytes-different-length-order-source-emission/v1","actual_checked_existing_bytes_provider_and_common_emitted_rust_not_executed",sourcePins,found,physical,false}
    if out==""{return}
    if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("canonical absolute fresh output")}
    parent,e:=filepath.EvalSymlinks(filepath.Dir(out))
    if e!=nil||parent!=filepath.Dir(out){t.Fatal("actual canonical fresh output parent",e)}
    if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("actual fresh emitted output required")}
    if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("actual fresh receipt required")}
    if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
    for _,name:=range names{
        path:=filepath.Join(out,filepath.FromSlash(name))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
    }
    raw,e=json.MarshalIndent(receipt,"","  ")
    if e!=nil{t.Fatal(e)}
    if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
}
