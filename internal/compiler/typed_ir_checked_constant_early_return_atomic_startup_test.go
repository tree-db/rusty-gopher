package compiler

import(
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

// This actual ordinary source has one canonical AddUint64 only in the
// checked unreachable tail. There is no live stock operation to donate
// import ownership, and the common emitter must still work.
func TestTypedIRCheckedConstantEarlyReturnAtomicStartupOnlyActualEmit(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,os.Getenv("RG_CONSTANT_EARLY_RETURN_STARTUP_OUT")!="")
    base:=filepath.Join("..","..","testdata","typed_ir","constant_early_return_atomic_startup_neutral")
    root:=t.TempDir()
    pins:=map[string]typedIRConstantEarlyReturnNeutralPhysical{}
    for _,row:=range []struct{name string;bytes int;sha string}{
        {"go.mod",44,"94c5f9f018e934b71f08d397b4d731305231f53b4d742c2254dd6b152325fa0b"},
        {"main.go",369,"b7746bb51e8efa4e8488f34006494563a10254a4d2b7000f29bdbdfce60ac6d3"},
    }{
        raw,e:=os.ReadFile(filepath.Join(base,row.name+".txt"))
        if e!=nil||len(raw)!=row.bytes||typedIRManualDigest(raw)!=row.sha{t.Fatal("different exact startup-only neutral source",row.name,e)}
        if e=os.WriteFile(filepath.Join(root,row.name),raw,0600);e!=nil{t.Fatal(e)}
        pins[row.name]=typedIRConstantEarlyReturnNeutralPhysical{row.bytes,row.sha}
    }
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil{t.Fatal("actual checked startup-only source",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||!b.Graph.constantEarlyReturnOrdinaryGraph(){t.Fatal("actual complete ordinary graph",e)}
    q:=b.Graph
    main:=p.Compiler.pkgs["example.test/conststartup"]
    if main==nil||main.Type==nil||len(main.Type.Imports())!=1{t.Fatal("actual sole selected canonical stock import")}
    dep:=main.Type.Imports()[0]
    if dep.Path()!="sync/atomic"||!p.StockPaths[dep.Path()]||p.packageIDs[dep]!=0{t.Fatal("actual selected canonical atomic source")}
    fn,_:=main.Type.Scope().Lookup("disabled").(*types.Func)
    ids:=q.byOrigin[fn]
    if fn==nil||len(ids)!=1{t.Fatal("unique actual disabled source instance")}
    for _,x:=range q.Instances(){
        if x.Origin!=nil&&x.Origin.Pkg()==dep{t.Fatal("no canonical stock operation may be demanded")}
    }
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual lowered ordinary graph",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary verified IR",e)}
    f:=p.Function(b.functions[ids[0]])
    reduced,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,f)
    if e!=nil||reduced==nil||!reduced.TailUnreachable||reduced.TailOperationsEmitted||len(reduced.UnreachableTail)!=1{
        t.Fatal("actual checked sole-call unreachable source and IR",e)
    }
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal(e)}
    roots,e:=inventory.localRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected ordinary interface root",e)}
    planner,e:=inventory.finish()
    if e!=nil{t.Fatal(e)}
    stock,e:=prepareTypedIRStock(planner,b)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual canonical startup-only stock preparation",e)}
    atomics:=stock.atomics
    if atomics.stock!=dep||atomics.source==nil||len(atomics.owners)!=0||len(atomics.usedBy)!=0||
        len(atomics.startupOnlyOwners)!=1||!atomics.startupOnlyOwners[main.Type]||!atomics.ownsStandardImport(main.Type,dep)||
        atomics.recheckSource()!=nil{t.Fatal("actual separate startup-only import receipt and zero runtime operations")}
    roots,e=planner.dynamicMethodRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected actual dynamic root",e)}
    if e=q.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual ordinary emitted Rust with startup-only import",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary emitted crate")}
    // The common emitter always materializes its memory-layout module.
    // This exact scalar-only source has no record or recursive slice
    // declarations, so its genuine generated module must be empty.
    const emptyLayoutPath="src/go_memory_types.rs"
    layout,ok:=p.Compiler.files[emptyLayoutPath]
    if !ok||len(layout)!=0||typedIRManualDigest([]byte(layout))!="e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"{
        t.Fatal("different exact empty generated memory-layout module")
    }
    emitted:=map[string]typedIRConstantEarlyReturnNeutralPhysical{}
    names:=[]string{}
    for name,data:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||
            strings.HasPrefix(name,"../")||len(data)==0&&name!=emptyLayoutPath{t.Fatal("different actual emitted file path",name)}
        emitted[name]=typedIRConstantEarlyReturnNeutralPhysical{len(data),typedIRManualDigest([]byte(data))}
        names=append(names,name)
    }
    sort.Strings(names)
    receipt:=struct{
        Schema string `json:"schema"`
        Status string `json:"status"`
        Source map[string]typedIRConstantEarlyReturnNeutralPhysical `json:"actual_checked_source_files"`
        Reduced *typedIRCheckedConstantEarlyReturnIRReceipt `json:"actual_constant_return_ir"`
        StartupOnlyOwners int `json:"actual_atomic_startup_only_owners"`
        RuntimeOwners int `json:"actual_atomic_runtime_owners"`
        RuntimeUses int `json:"actual_atomic_runtime_uses"`
        Emitted map[string]typedIRConstantEarlyReturnNeutralPhysical `json:"actual_emitted_rust_files"`
        RuntimeExecuted bool `json:"runtime_executed"`
    }{"typed-ir-ordinary-atomic-startup-only-neutral-source-ir-emission/v1",
        "checked_actual_ordinary_constant_tail_and_atomic_startup_only_import_no_runtime_operation",pins,reduced,
        len(atomics.startupOnlyOwners),len(atomics.owners),len(atomics.usedBy),emitted,false}
    if out:=os.Getenv("RG_CONSTANT_EARLY_RETURN_STARTUP_OUT");out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute emitted destination required")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out))
        if e!=nil||parent!=filepath.Dir(out){t.Fatal("actual neutral output parent custody",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("actual emitted output already exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("actual emitted receipt already exists")}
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

// Unknown external imports do not acquire a startup receipt from pruning.
// Even a checked true guard preserves the old callable expansion when the
// tail can contain real provider operations.
func TestTypedIRCheckedConstantEarlyReturnUnknownStockTailKeepsExpansion(t *testing.T){
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/unknownstartup\n\ngo 1.23.0\n"),0600);e!=nil{t.Fatal(e)}
    raw:=`package main
import "errors"
func disabled(){if true{return}; _=errors.New("unreachable")}
func pure(){if true{return};println("never")}
func main(){disabled();pure()}
`
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(raw),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil{t.Fatal("actual checked unknown-stock neutral source",e)}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual source graph",e)}
    pkg:=p.Compiler.pkgs["example.test/unknownstartup"]
    if pkg==nil||pkg.Type==nil{t.Fatal("actual checked package")}
    fn,_:=pkg.Type.Scope().Lookup("disabled").(*types.Func)
    pure,_:=pkg.Type.Scope().Lookup("pure").(*types.Func)
    ids,other:=b.Graph.byOrigin[fn],b.Graph.byOrigin[pure]
    if len(ids)!=1||len(other)!=1||b.Graph.Instance(ids[0]).constantEarlyReturn!=nil||
        b.Graph.Instance(other[0]).constantEarlyReturn==nil{t.Fatal("actual external tail preserved, independent primitive tail reduced")}
    seen:=false
    for _,x:=range b.Graph.Instances(){
        if x.Origin!=nil&&x.Origin.Pkg()!=nil&&x.Origin.Pkg().Path()=="errors"&&x.Origin.Name()=="New"&&x.External{seen=true}
    }
    if !seen{t.Fatal("actual original external callable demand lost")}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
}

// A checked reduction in another package, or a pure unrelated tail in
// the same package, is not a source edge for an otherwise unowned blank
// sync/atomic import. Both are legal Go source and preserve the previous
// conservative startup refusal without a fictional runtime operation.
func TestTypedIRCheckedConstantEarlyReturnUnrelatedAtomicImportRefused(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,tc:=range []struct{name,main,dep string;importer string}{
        {"same_importer_unrelated_tail",`package main
import _ "sync/atomic"
func disabled(){if true{return};println("never")}
func main(){disabled()}
`,"","example.test/atomicblank"},
        {"other_importer_unrelated_tail",`package main
import "example.test/atomicblank/dep"
func disabled(){if true{return};println("never")}
func main(){disabled();dep.Live()}
`,`package dep
import _ "sync/atomic"
func Live(){println("live")}
`,"example.test/atomicblank/dep"},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicblank\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(tc.main),0600);e!=nil{t.Fatal(e)}
            if tc.dep!=""{
                if e:=os.Mkdir(filepath.Join(root,"dep"),0700);e!=nil{t.Fatal(e)}
                if e:=os.WriteFile(filepath.Join(root,"dep","dep.go"),[]byte(tc.dep),0600);e!=nil{t.Fatal(e)}
            }
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil{t.Fatal("actual checked unrelated atomic importer",e)}
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual unrelated reduction graph",e)}
            main,importer:=p.Compiler.pkgs["example.test/atomicblank"],p.Compiler.pkgs[tc.importer]
            if main==nil||importer==nil||importer.Type==nil{t.Fatal("actual checked unrelated source importer")}
            fn,_:=main.Type.Scope().Lookup("disabled").(*types.Func)
            ids:=b.Graph.byOrigin[fn]
            if len(ids)!=1||b.Graph.Instance(ids[0]).constantEarlyReturn==nil{t.Fatal("actual unrelated pure reduced frame")}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if proof,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,p.Function(b.functions[ids[0]]));e!=nil||proof==nil{
                t.Fatal("actual unrelated reduced source/IR proof",e)
            }
            inventory,e:=collectTypedIRInterfaceInventory(p,b)
            if e!=nil{t.Fatal(e)}
            roots,e:=inventory.localRoots()
            if e!=nil||len(roots)!=0{t.Fatal("unexpected local roots",e)}
            planner,e:=inventory.finish()
            if e!=nil{t.Fatal(e)}
            stock,e:=prepareTypedIRStock(planner,b)
            if e!=nil||stock==nil||stock.atomics==nil||stock.atomics.stock==nil{t.Fatal("actual checked canonical atomic import",e)}
            atomic:=stock.atomics
            if len(atomic.startupOnlyOwners)!=0||len(atomic.owners)!=0||len(atomic.usedBy)!=0||
                atomic.source!=nil||atomic.ownsStandardImport(importer.Type,atomic.stock)||planner.ownsStandardImport(importer.Type,atomic.stock){
                t.Fatal("unrelated reduction acquired canonical atomic import startup ownership")
            }
            roots,e=planner.dynamicMethodRoots()
            if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",e)}
            if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if e=emitTypedIR(p,planner);e==nil||!strings.Contains(e.Error(),"typed-ir external package initialization not yet lowered: sync/atomic"){
                t.Fatal("unrelated reduced tail must retain actual unowned startup refusal",e)
            }
        })
    }
}

// Pruning a local or indirect wrapper would erase its only actual stock
// provider demand, but the pruned tail itself does not reference the
// canonical stock callable. Keep the ordinary source expansion instead.
func TestTypedIRCheckedConstantEarlyReturnTransitiveAtomicTailKeepsExpansion(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,tc:=range []struct{name,tail string}{
        {"direct_local","helper()"},
        {"indirect_local","run:=helper;run()"},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomictransitive\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            raw:=`package main
import "sync/atomic"
var counter uint64
func helper(){atomic.AddUint64(&counter,1)}
func disabled(){if true{return};`+tc.tail+`}
func main(){disabled();println(counter)}
`
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(raw),0600);e!=nil{t.Fatal(e)}
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil{t.Fatal("actual checked transitive atomic source",e)}
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual complete ordinary transitive graph",e)}
            pkg:=p.Compiler.pkgs["example.test/atomictransitive"]
            if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual checked atomic source importer")}
            dep:=pkg.Type.Imports()[0]
            disabled,_:=pkg.Type.Scope().Lookup("disabled").(*types.Func)
            helper,_:=pkg.Type.Scope().Lookup("helper").(*types.Func)
            ids,helpers:=b.Graph.byOrigin[disabled],b.Graph.byOrigin[helper]
            if len(ids)!=1||len(helpers)!=1||b.Graph.Instance(ids[0]).constantEarlyReturn!=nil{t.Fatal("actual transitive callable source demand was pruned")}
            add,_:=dep.Scope().Lookup("AddUint64").(*types.Func)
            addIDs:=b.Graph.byOrigin[add]
            if add==nil||len(addIDs)!=1||!b.Graph.Instance(addIDs[0]).External{t.Fatal("actual canonical stock operation demand lost")}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if proof,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,p.Function(b.functions[ids[0]]));e!=nil||proof!=nil{
                t.Fatal("unexpected reduced source/IR proof",e)
            }
            inventory,e:=collectTypedIRInterfaceInventory(p,b)
            if e!=nil{t.Fatal(e)}
            roots,e:=inventory.localRoots()
            if e!=nil||len(roots)!=0{t.Fatal("unexpected local roots",e)}
            planner,e:=inventory.finish()
            if e!=nil{t.Fatal(e)}
            stock,e:=prepareTypedIRStock(planner,b)
            if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual retained canonical atomic provider",e)}
            atomic:=stock.atomics
            if atomic.stock!=dep||len(atomic.startupOnlyOwners)!=0||!atomic.owners[pkg.Type]||
                len(atomic.usedBy)==0||!atomic.ownsStandardImport(pkg.Type,dep)||atomic.recheckSource()!=nil{
                t.Fatal("retained actual atomic runtime ownership, not synthetic startup-only authority")
            }
            roots,e=planner.dynamicMethodRoots()
            if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",e)}
            if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual ordinary retained transitive atomic emitted Rust",e)}
        })
    }
}

// Independently rooted direct canonical-tail demand is deterministic with
// respect to the order in which the entry's actual calls are scanned.
// A donor reached only from the candidate's own tail does not qualify.
func TestTypedIRCheckedConstantEarlyReturnIndependentRootDonor(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,tc:=range []struct{name,main,wrapper string;reduced bool}{
        {"direct_first","donor();wrapper()","hidden()",true},
        {"wrapper_first","wrapper();donor()","hidden()",true},
        {"donor_only_inside_tail","wrapper()","donor();hidden()",false},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=t.TempDir()
            raw:=`package main
import "sync/atomic"
func donor(){if true{return};var n uint64;atomic.AddUint64(&n,1)}
func hidden(){var n atomic.Uint64;n.Add(1)}
func wrapper(){if true{return};`+tc.wrapper+`}
func main(){`+tc.main+`}
`
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/atomicrootdonor\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(raw),0600);e!=nil{t.Fatal(e)}
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil{t.Fatal("actual checked donor source",e)}
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual independent donor graph",e)}
            pkg:=p.Compiler.pkgs["example.test/atomicrootdonor"]
            if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual sole canonical source importer")}
            fn,_:=pkg.Type.Scope().Lookup("wrapper").(*types.Func)
            donor,_:=pkg.Type.Scope().Lookup("donor").(*types.Func)
            hidden,_:=pkg.Type.Scope().Lookup("hidden").(*types.Func)
            ids,donors:=b.Graph.byOrigin[fn],b.Graph.byOrigin[donor]
            if len(ids)!=1||len(donors)!=1||b.Graph.Instance(donors[0]).constantEarlyReturn==nil||
                (b.Graph.Instance(ids[0]).constantEarlyReturn!=nil)!=tc.reduced||
                (len(b.Graph.byOrigin[hidden])==0)!=tc.reduced{t.Fatal("different actual independent demanded donor and wrapper source decisions")}
            if !tc.reduced{return} // genuine unsupported named storage remains demanded, no emission claim
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if proof,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,p.Function(b.functions[ids[0]]));e!=nil||proof==nil{t.Fatal("actual reduced wrapper IR",e)}
            inventory,e:=collectTypedIRInterfaceInventory(p,b)
            if e!=nil{t.Fatal(e)}
            roots,e:=inventory.localRoots()
            if e!=nil||len(roots)!=0{t.Fatal("unexpected local roots",e)}
            planner,e:=inventory.finish()
            if e!=nil{t.Fatal(e)}
            stock,e:=prepareTypedIRStock(planner,b)
            if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual independently rooted atomic startup provider",e)}
            atomic:=stock.atomics
            if len(atomic.startupOnlyOwners)!=1||!atomic.startupOnlyOwners[pkg.Type]||len(atomic.owners)!=0||len(atomic.usedBy)!=0{t.Fatal("different actual independent canonical startup-only receipt")}
            roots,e=planner.dynamicMethodRoots()
            if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic roots",e)}
            if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual ordinary emitted independent donor and wrapper",e)}
        })
    }
}

// The actual checked selected-test route and the pre-demand configured
// append marker (set by the CLI loader before graph preparation) must
// retain the ordinary original branch and tail rather than acquire a
// constant-return specialization. This is a source/IR control only.
func TestTypedIRCheckedConstantEarlyReturnConfiguredRoutesKeepExpansion(t *testing.T){
    for _,tc:=range []struct{name,tests string;appendConfigured bool}{
        {"ordinary","omit",false},
        {"explicit_append","omit",true},
        {"selected_tests","unit",false},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/configuredreturn\n\ngo 1.23.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte("package main\nfunc disabled(){if true{return};println(7)}\nfunc main(){disabled()}\n"),0600);e!=nil{t.Fatal(e)}
            if tc.tests=="unit"{
                typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
                if e:=os.WriteFile(filepath.Join(root,"main_test.go"),[]byte("package main\nimport \"testing\"\nfunc TestDisabled(t *testing.T){disabled()}\n"),0600);e!=nil{t.Fatal(e)}
            }
            p,e:=loadTypedIR(root,".",tc.tests)
            if e!=nil||p==nil{t.Fatal("actual checked configured source",e)}
            p.constantEarlyReturnExplicitAppend=tc.appendConfigured
            expect:=tc.tests=="omit"&&!tc.appendConfigured
            if typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)!=expect{t.Fatal("different pre-demand ordinary route eligibility")}
            roots:=[]typedIRRoot{}
            for _,test:=range p.TestRoots{roots=append(roots,typedIRRoot{Func:test.Object})}
            if tc.tests=="unit"&&(len(roots)==0||p.TestingGoVersion==""){t.Fatal("actual selected testing source/profile")}
            b,e:=prepareTypedIRReachableFunctions(p,roots...)
            if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual configured source graph",e)}
            var fn *types.Func
            for origin:=range b.Graph.byOrigin{if origin!=nil&&origin.Name()=="disabled"&&origin.Pkg()!=nil&&origin.Pkg().Path()=="example.test/configuredreturn"{fn=origin}}
            ids:=b.Graph.byOrigin[fn]
            if len(ids)!=1||(b.Graph.Instance(ids[0]).constantEarlyReturn!=nil)!=expect{t.Fatal("different actual configured source reduction decision")}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if len(p.TestRoots)!=0{if e=bindTypedIRTestRoots(p,b);e!=nil{t.Fatal("actual selected original Test root bindings",e)}}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            if proof,e:=typedIRCheckedConstantEarlyReturnIRFor(p,b,p.Function(b.functions[ids[0]]));e!=nil||(proof!=nil)!=expect{t.Fatal("different actual configured source/IR reduction decision",e)}
        })
    }
}
