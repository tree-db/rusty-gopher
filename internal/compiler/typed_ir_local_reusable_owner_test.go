package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

type typedIRLocalReusablePhysical struct {
    Bytes int `json:"bytes"`
    SHA256 string `json:"sha256"`
}
type typedIRLocalReusableObservation struct {
    Frame IRInstanceID
    Symbol IRSymbolID
    Block IRBlockID
    Instruction int
    Span IRSpan
    Operation IROp
    Callee IRValueID
    Inputs,Results int
}

func typedIRLocalReusablePrepare(t *testing.T,p *IRProgram)(*typedIRInstanceBindings,*typedIRInterfacePlanner){
    t.Helper()
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary local reusable owner graph",e)}
    var planner *typedIRInterfacePlanner
    for{
        if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual common ordinary owner lowering",e)}
        inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
        roots,e:=inventory.localRoots();if e!=nil{t.Fatal(e)}
        beforeInstances,beforeClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if b.Graph.expanded!=beforeInstances{t.Fatal("incomplete actual interface demand graph")}
        if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
        localInstances,localClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if localInstances<beforeInstances||localClosures<beforeClosures||b.Graph.expanded!=localInstances{t.Fatal("nonmonotone actual interface demand graph")}
        if localInstances!=beforeInstances||localClosures!=beforeClosures{
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            continue
        }
        planner,e=inventory.finish();if e!=nil{t.Fatal(e)}
        if _,e=prepareTypedIRStock(planner,b);e!=nil{t.Fatal(e)}
        roots,e=planner.dynamicMethodRoots();if e!=nil{t.Fatal(e)}
        beforeInstances,beforeClosures=len(b.Graph.Instances()),len(b.Graph.Closures())
        if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
        if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
        if len(b.Graph.Instances())==beforeInstances&&len(b.Graph.Closures())==beforeClosures{
            if e=planner.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
            break
        }
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary local reusable owner verifier",e)}
    return b,planner
}
func TestTypedIRLocalReusableOwnerActualSource(t *testing.T){
    fixture:=filepath.Join("..","..","testdata","typed_ir","local_reusable_owner")
    mod,e:=os.ReadFile(filepath.Join(fixture,"go.mod.txt"));if e!=nil||len(mod)!=45||typedIRManualDigest(mod)!="536c9618ef621f1362f7ad84fd6aa48c9546688cd20421e2bf88f26f8eceb4f6"{t.Fatal("exact local reusable owner module",e)}
    main,e:=os.ReadFile(filepath.Join(fixture,"main.go.txt"));if e!=nil||len(main)!=1859||typedIRManualDigest(main)!="23d74cd1a05802f93036d1ab854a0326580583008bc14e0554b908ed0353e283"{t.Fatal("exact local reusable owner source",e)}
    dir:=t.TempDir()
    for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e=os.WriteFile(filepath.Join(dir,name),raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual ordinary authored owner source",e)}
    qualificationOut:=os.Getenv("RG_LOCAL_REUSABLE_OWNER_OUT")
    var heapReceipt []byte
    if qualificationOut!=""{
        var flag string
        p.Compiler.heapClasses,heapReceipt,flag,p.Compiler.heapGoRoot=loadHeapProfile(p.Compiler.root,heapMode)
        if p.Compiler.heapClasses==""||len(heapReceipt)==0||flag!=heapBuildFlag||p.Compiler.heapGoRoot==""{
            t.Fatal("actual explicit existing heap-capacity qualification profile")
        }
        p.Compiler.heapProfileName=heapMode
    }
    b,planner:=typedIRLocalReusablePrepare(t,p)
    pkg:=p.Compiler.pkgs["example.test/reusableowner"]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Type.Imports())!=0{t.Fatal("actual ordinary local owner only, no sync import")}
    frames:=map[string]*IRFunction{}
    for _,f:=range p.Functions{
        if f==nil||f.Instance==0||f.Decl==nil{continue}
        inst:=b.Graph.Instance(f.Instance)
        if inst==nil||inst.Origin==nil||inst.Package!=pkg{continue}
        name:=inst.Origin.Name()
        switch name{
        case "Get","Put","reset","makeScratch","main":
            if frames[name]!=nil||f.ManualAdapter!=0{t.Fatal("actual unique ordinary body",name)}
            frames[name]=f
        }
    }
    if len(frames)!=5{t.Fatal("actual local owner method/caller/factory bodies",len(frames))}
    get:=frames["Get"]
    var factory *ast.CallExpr
    var selector *ast.SelectorExpr
    n:=0
    ast.Inspect(get.Decl.Body,func(node ast.Node)bool{
        call,ok:=node.(*ast.CallExpr);if !ok{return true}
        field,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||field.Sel.Name!="New"{return true}
        factory,selector=call,field;n++
        return true
    })
    selection:=pkg.Info.Selections[selector]
    if n!=1||factory==nil||selector==nil||selection==nil||selection.Kind()!=types.FieldVal{
        t.Fatal("actual checked stored factory field selection")
    }
    field,ok:=selection.Obj().(*types.Var)
    if !ok||field==nil{t.Fatal("actual checked callable field object")}
    anyType:=types.Universe.Lookup("any").Type()
    sig,_:=field.Type().(*types.Signature)
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=1||
        !types.Identical(sig.Results().At(0).Type(),anyType){t.Fatal("actual generic stored factory signature")}
    ref,ok:=b.Graph.Resolve(get.Instance,factory.Fun)
    if !ok||ref.Kind!=typedIRIndirectFunction||ref.Signature==nil||!types.Identical(ref.Signature,sig){t.Fatal("actual checked indirect factory callable")}
    observations:=map[string][]typedIRLocalReusableObservation{}
    frameIDs:=map[string]IRInstanceID{}
    for name,f:=range frames{
        frameIDs[name]=f.Instance
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            role:=""
            switch {
            case name=="Get"&&i.Op==IRCall&&i.Span==p.SpanNode(factory)&&i.Callee!=0&&i.Instance==0&&i.Symbol==0&&len(i.Inputs)==0&&len(i.Results)==1:role="actual_indirect_stored_factory_call"
            case name=="Get"&&i.Op==IRIsNil:role="actual_get_nil_tests"
            case name=="Put"&&i.Op==IRIsNil:role="actual_put_nil_tests"
            case name=="main"&&i.Op==IRTypeAssert:role="actual_main_pointer_assertions"
            case name=="reset"&&i.Op==IRSliceView:role="actual_reset_borrowed_backing_view"
            case name=="reset"&&i.Op==IRStore:role="actual_reset_source_stores"
            case name=="makeScratch"&&i.Op==IRBox:role="actual_factory_interface_box"
            }
            if role!=""{
                observations[role]=append(observations[role],typedIRLocalReusableObservation{f.Instance,f.Symbol,block.ID,index,i.Span,i.Op,i.Callee,len(i.Inputs),len(i.Results)})
            }
        }}
    }
    if len(observations["actual_indirect_stored_factory_call"])!=1||len(observations["actual_get_nil_tests"])<2||
        len(observations["actual_put_nil_tests"])<1||len(observations["actual_main_pointer_assertions"])!=5||
        len(observations["actual_reset_borrowed_backing_view"])!=1||len(observations["actual_reset_source_stores"])<1||
        len(observations["actual_factory_interface_box"])<1{
        t.Fatal(fmt.Sprintf("different actual local reusable owner typed operation roles: %v",observations))
    }
    if qualificationOut==""{return}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual common ordinary local reusable owner Rust emission",e)}
    if _,ok:=p.Compiler.files["go2rust-append-profile.json"];ok{t.Fatal("unexpected existing explicit profile file")}
    p.Compiler.files["go2rust-append-profile.json"]=heapReceipt
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary Rust output")}
    physical:=map[string]typedIRLocalReusablePhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted source path",name)}
        physical[name]=typedIRLocalReusablePhysical{len(code),typedIRManualDigest([]byte(code))}
        names=append(names,name)
    }
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRLocalReusablePhysical
        Frames map[string]IRInstanceID
        Observations map[string][]typedIRLocalReusableObservation
        OrdinaryCommonEmitter,StockSyncPoolClaim,RuntimeExecuted bool
        HeapProfile json.RawMessage
        PhysicalFiles map[string]typedIRLocalReusablePhysical
    }{"typed-ir-ordinary-local-reusable-owner-source-ir-emission/v1","checked_actual_ordinary_reusable_owner_stored_factory_typed_ir_emitted_not_executed",
        map[string]typedIRLocalReusablePhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        frameIDs,observations,true,false,false,json.RawMessage(heapReceipt),physical}
    sort.Strings(names)
    if out:=qualificationOut;out!=""{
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
}
