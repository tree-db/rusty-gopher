package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

func TestTypedIROrdinaryInitializedLibraryActualEmit(t *testing.T){
    output:=os.Getenv("RG_ORDINARY_INITIALIZED_LIBRARY_OUT")
    root:=t.TempDir()
    unsupported:=func(detail string){
        if output!=""{t.Fatalf("explicit initialized library qualification requires pinned Go profile: %s",detail)}
        t.Skipf("ordinary initialized library profile not selected: %s",detail)
    }
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil{unsupported("unavailable actual Go driver");return}
    if env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        unsupported("different actual pinned target");return
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","a43c09e89aaea8ff25e40aaeb8dc3693084b40410074d8de8cb8746668d63e9b",44},
        {"dep/dep.go.txt","23055dcae4efd156b18028874e74c6968d9becb89c6ee00b10e87fdd599d00a5",200},
        {"lib/lib.go.txt","3e3199c8eb33e98091bb9129eed94ce15967834f4da763fbef99a8d84391cecf",664},
        {"cmd/consumer/main.go.txt","82a85c523b547464a1b196debaaa1cb0d5de26b20f42cc35eb32c1ee6936d20c",278},
        {"consumer.rs","46d7ed9c4ee8643683bd31825c02ec58763a5e8b40634a28dfb98f2f4d625070",586},
    }{
        raw,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(raw)!=row.size||typedIRManualDigest(raw)!=row.sha{t.Fatal("different actual independent fixture input",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,raw,0600);e!=nil{t.Fatal(e)}
    }
    // Select the actual original library package, not the command
    // consumer, and not all exports or a synthetic Go main.
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil||p.Entry!=0||len(p.Packages)!=3{t.Fatal("actual ordinary library/dependency source closure",e)}
    for _,bad:=range [][]string{{"privateValue"},{"UnsupportedPointer"},{"missing"},{"Bump","Bump"},nil}{
        if _,_,e=typedIRInitializedLibraryNames(p,bad);e==nil{t.Fatal("unsupported public initialized-library selection",bad)}
    }
    names:=[]string{"Bump","Snapshot","Compare"}
    owner,roots,e:=typedIRInitializedLibraryNames(p,names)
    if e!=nil||owner==nil||owner.Type.Path()!="example.test/librarysession/lib"||len(roots)!=3{t.Fatal("actual selected public scalar roots",e)}
    b,e:=prepareTypedIRReachableFunctions(p,roots...)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary library instance graph",e)}
    for _,name:=range []string{"NotSelected","UnsupportedPointer","privateValue"}{
        obj:=owner.Type.Scope().Lookup(name)
        for _,i:=range b.Graph.Instances(){if i.Origin==obj{t.Fatal("unselected unrelated source body entered actual graph",name)}}
    }
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if len(p.InitPackages)!=2||p.SourcePackage(p.InitPackages[0]).Type.Path()!="example.test/librarysession/dep"||
        p.SourcePackage(p.InitPackages[1])!=owner{t.Fatal("complete actual dependency-first ordinary package init order")}
    for _,id:=range p.InitPackages{
        row:=p.Packages[id]
        if len(row.InitOrder)!=1||row.InitFunction==0||len(row.InitFuncs)!=1||
            p.Function(row.InitFunction)==nil||p.Function(row.InitFuncs[0])==nil{t.Fatal("actual source variable and explicit init both reached",row.Path)}
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal(e)}
    dynamic,e:=inventory.localRoots();if e!=nil||len(dynamic)!=0{t.Fatal("unexpected dynamic local roots",e)}
    q,e:=inventory.finish();if e!=nil{t.Fatal(e)}
    stock,e:=prepareTypedIRStock(q,b);if e!=nil||stock==nil||stock.bytesProvider==nil{t.Fatal("actual existing canonical bytes source",e)}
    if e=b.Graph.AddRoots(dynamic);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    plan,e:=typedIRInitializedLibraryFor(p,b,q,names)
    if e!=nil||plan==nil||len(plan.roots)!=3{t.Fatal("actual explicit initialized ordinary library API",e)}
    if e=emitTypedIRInitializedLibrary(p,q,plan);e!=nil{t.Fatal("actual common initialized-library Rust source emission",e)}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    if library==""||len(p.Compiler.files["src/main.rs"])!=0||strings.Contains(library,"pub mod ")||
        !strings.Contains(library,"pub struct GoLibrarySession")||
        !strings.Contains(library,"pub fn initialize() -> Option<Self>")||
        !strings.Contains(library,"pub fn call_Bump(")||!strings.Contains(library,"pub fn call_Snapshot(")||
        !strings.Contains(library,"pub fn call_Compare(")||strings.Contains(library,"pub fn call_NotSelected(")||
        len(p.Compiler.files["go2rust-initialized-library.json"])==0{t.Fatal("actual private ordinary generated modules and selected public API")}
    if output==""{return}
    if !filepath.IsAbs(output)||filepath.Clean(output)!=output{t.Fatal("canonical absolute fresh output")}
    parent,e:=filepath.EvalSymlinks(filepath.Dir(output));if e!=nil||parent!=filepath.Dir(output){t.Fatal("actual canonical output parent",e)}
    if _,e=os.Lstat(output);!os.IsNotExist(e){t.Fatal("actual fresh output required")}
    if _,e=os.Lstat(output+".receipt.json");!os.IsNotExist(e){t.Fatal("actual fresh physical receipt required")}
    namesPhysical:=[]string{}
    for name:=range p.Compiler.files{namesPhysical=append(namesPhysical,name)}
    sort.Strings(namesPhysical)
    physical:=[]typedIRProjectedHasNeutralPhysicalRow{}
    if e=os.Mkdir(output,0700);e!=nil{t.Fatal(e)}
    for _,name:=range namesPhysical{
        data:=p.Compiler.files[name]
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted file path",name)}
        physical=append(physical,typedIRProjectedHasNeutralPhysicalRow{name,typedIRManualDigest(data),len(data),"actual_emitted_ordinary_library_source"})
        path:=filepath.Join(output,filepath.FromSlash(name))
        if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(path,data,0600);e!=nil{t.Fatal(e)}
    }
    receipt:=struct{Schema,Status string;PhysicalFiles []typedIRProjectedHasNeutralPhysicalRow;RustExecuted bool}{
        "typed-ir-ordinary-initialized-library-actual-emission/v1","actual_checked_source_and_common_library_emission_not_executed",physical,false}
    raw,e=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
    if e=os.WriteFile(output+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
}
