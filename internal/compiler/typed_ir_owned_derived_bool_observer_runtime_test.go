package compiler

import (
    "bufio"
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Fresh neutral component parity only. Its exact observer expression is
// produced by the checked Go source receipt; hand code supplies two
// independent scalar readings under the unchanged live-owner runtime.
// This is not an ordinary CLI or actual TreeDB resource admission.
func TestTypedIROwnedDerivedBoolObserverFreshRuntime(t *testing.T){
    t.Helper()
    if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{
        t.Skip("neutral owner observer requires Go 1.26.3 Linux/amd64")
    }
    for key,value:=range map[string]string{
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
        "CGO_ENABLED":"0","GOEXPERIMENT":"","GOCOMPILEDEBUG":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
        "GOMAXPROCS":"2","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","RUSTUP_TOOLCHAIN":"1.93.1",
    }{t.Setenv(key,value)}
    need:=func(name string)string{
        t.Helper()
        path,e:=exec.LookPath(name)
        if e!=nil{
            if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatalf("required pinned tool %s: %v",name,e)}
            t.Skipf("optional local pinned tool %s unavailable: %v",name,e)
        }
        path,e=filepath.Abs(path);if e!=nil{t.Fatal(e)}
        return path
    }
    output:=func(path string,args ...string)string{
        t.Helper()
        out,e:=exec.Command(path,args...).CombinedOutput()
        if e!=nil{t.Fatalf("%s %v: %v: %s",path,args,e,out)}
        return strings.TrimSpace(string(out))
    }
    goTool:=need("go")
    if got:=output(goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64");got!="go1.26.3\nlinux\namd64\nv1"{t.Fatal("different native Go profile",got)}
    rustup:=need("rustup")
    pinned:=false
    for _,line:=range strings.Split(output(rustup,"toolchain","list"),"\n"){
        fields:=strings.Fields(line);if len(fields)!=0&&fields[0]=="1.93.1-x86_64-unknown-linux-gnu"{pinned=true}
    }
    if !pinned{
        if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required pinned Rust toolchain absent")}
        t.Skip("optional local pinned Rust toolchain absent")
    }
    cargo,rustc:=output(rustup,"which","cargo"),output(rustup,"which","rustc")
    if !filepath.IsAbs(cargo)||!filepath.IsAbs(rustc){t.Fatal("unpinned Rust tool paths")}
    if v:=strings.Fields(output(rustc,"--version"));len(v)<2||v[1]!="1.93.1"{t.Fatal("different Rust version",v)}
    root,e:=filepath.Abs(t.TempDir());if e!=nil{t.Fatal(e)}
    root,e=filepath.EvalSymlinks(root);if e!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical fresh root",root,e)}
    root=filepath.Join(root,"owned observer parity")
    fixture,component:=filepath.Join(root,"fixture"),filepath.Join(root,"component")
    linkers,emptyPath,cargoHome,home,tmp:=filepath.Join(root,"linkers"),filepath.Join(root,"empty-runtime-path"),
        filepath.Join(root,"cargo-home"),filepath.Join(root,"home"),filepath.Join(root,"tmp")
    for _,d:=range []string{fixture,filepath.Join(component,"src"),linkers,emptyPath,cargoHome,home,tmp}{
        if e:=os.MkdirAll(d,0700);e!=nil{t.Fatal(e)}
    }
    for _,tool:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
        if e:=os.Symlink(need(tool),filepath.Join(linkers,tool));e!=nil{t.Fatal(e)}
    }
    buildPath:=filepath.Dir(cargo)+string(os.PathListSeparator)+linkers
    for _,path:=range []string{buildPath,emptyPath}{for _,dir:=range filepath.SplitList(path){
        if dir==""||!filepath.IsAbs(dir){t.Fatal("unexpected build/runtime path",dir)}
        if _,e:=os.Stat(filepath.Join(dir,"go"));!os.IsNotExist(e){t.Fatal("Go must be absent from Rust build/runtime path",dir,e)}
    }}
    for dir:=component;;dir=filepath.Dir(dir){
        for _,name:=range []string{"config","config.toml"}{
            if _,e:=os.Lstat(filepath.Join(dir,".cargo",name));!os.IsNotExist(e){t.Fatal("unexpected external Cargo config",dir,e)}
        }
        if filepath.Dir(dir)==dir{break}
    }
    source:=`package main
type Failure int
func(Failure) Error()string{return "unavailable"}
type NilFailure struct{}
func(*NilFailure) Error()string{return "typed nil"}
type Parent struct{ marker int }
type Observer interface{ Healthy()bool; Marker()int }
type Cursor struct{ parent *Parent; current bool; trouble error }
func NewParent(marker int)(*Parent,error){return &Parent{marker:marker},nil}
func(p *Parent) Open(current bool,kind uint8)(Observer,error){
    if kind==2{var typed *NilFailure;return &Cursor{parent:p,current:current,trouble:typed},nil}
    if kind==1{return &Cursor{parent:p,current:current,trouble:Failure(9)},nil}
    return &Cursor{parent:p,current:current},nil
}
func(c *Cursor) Healthy()bool{return c.current&&c.trouble==nil}
func(c *Cursor) Marker()int{return c.parent.marker}
func main(){
    a,_:=NewParent(11); b,_:=NewParent(23)
    w,_:=a.Open(true,0); x,_:=b.Open(false,0)
    y,_:=a.Open(true,1); z,_:=b.Open(false,1)
    boxed,_:=b.Open(true,2)
    println(w.Marker(),w.Healthy())
    println(x.Marker(),x.Healthy())
    println(y.Marker(),y.Healthy())
    println(z.Marker(),z.Healthy())
    println(boxed.Marker(),boxed.Healthy())
}
`
    goFiles:=map[string][]byte{"go.mod":[]byte("module example.test/fresh-owned-bool-observer\n\ngo 1.26.0\n"),"main.go":[]byte(source)}
    for name,data:=range goFiles{if e:=os.WriteFile(filepath.Join(fixture,name),data,0600);e!=nil{t.Fatal(e)}}
    p,e:=loadTypedIR(fixture,".","omit")
    if e!=nil||p==nil{t.Fatal("actual fresh checked source",e)}
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil{t.Fatal("actual fresh ordinary source proof",e)}
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    parent:=pkg.Type.Scope().Lookup("Parent").Type().(*types.Named)
    cursor:=pkg.Type.Scope().Lookup("Cursor").Type().(*types.Named)
    constructor:=pkg.Type.Scope().Lookup("NewParent").(*types.Func)
    open:=types.NewMethodSet(types.NewPointer(parent)).Lookup(pkg.Type,"Open").Obj().(*types.Func)
    methods:=types.NewMethodSet(types.NewPointer(cursor))
    healthy:=methods.Lookup(pkg.Type,"Healthy").Obj().(*types.Func)
    marker:=methods.Lookup(pkg.Type,"Marker").Obj().(*types.Func)
    build:=func(n *types.Named,fn *types.Func,mode string,derived *types.Named)*typedIROwnedLifecycleContract{
        c,e:=typedIROwnedLifecycleContractFor(p,n,fn,mode,derived)
        if e!=nil||c==nil{t.Fatal("actual fresh checked source contract",mode,e)}
        return c
    }
    ac,ad,ao,am:=build(parent,constructor,"construct_owned",nil),build(parent,open,"derive_owned_interface",cursor),
        build(cursor,healthy,"generated_method",nil),build(cursor,marker,"observe_scalar",nil)
    fields:=cursor.Underlying().(*types.Struct)
    receipt,e:=typedIROwnedDerivedBoolObserverSource(p,q,ac,ad,ao,[]*typedIROwnedLifecycleContract{ao,am},
        []typedIROwnedObserverFieldBinding{
            {Owner:cursor,Field:fields.Field(1),Ordinal:1,Slot:0,Kind:typedIROwnedObserverBoolValue},
            {Owner:cursor,Field:fields.Field(2),Ordinal:2,Slot:1,Kind:typedIROwnedObserverErrorNil},
        })
    if e!=nil||receipt==nil||receipt.expression==""||!receipt.needsIndependentLiveOwnerObservation{
        t.Fatal("actual fresh generated observer expression",e)
    }
    // Actual checked typed nil pointer is boxed into the ordinary
    // error interface; its interface header is therefore nonnil.
    typedNil:=pkg.Type.Scope().Lookup("NilFailure").Type()
    deriveIDs:=q.familyBindings.Graph.byOrigin[open]
    if len(deriveIDs)!=1{t.Fatal("actual unique derive frame for typed nil")}
    deriveFrame:=p.Function(q.familyBindings.functions[deriveIDs[0]])
    if deriveFrame==nil{t.Fatal("actual derived typed-nil source frame")}
    var typedSymbol IRSymbolID
    var typedObject *types.Var
    for _,id:=range deriveFrame.Locals{
        obj,ok:=p.Symbols[id].Object.(*types.Var)
        if ok&&obj.Name()=="typed"&&types.Identical(obj.Type(),types.NewPointer(typedNil)){
            if typedSymbol!=0{t.Fatal("duplicate original typed nil source object")}
            typedSymbol,typedObject=id,obj
        }
    }
    if typedSymbol==0||typedObject==nil{t.Fatal("actual original typed nil local slot")}
    var declaration *ast.ValueSpec
    var sample *ast.Ident
    ast.Inspect(deriveFrame.Body,func(n ast.Node)bool{
        if spec,ok:=n.(*ast.ValueSpec);ok&&len(spec.Names)==1&&pkg.Info.Defs[spec.Names[0]]==typedObject{
            if declaration!=nil||len(spec.Values)!=0{t.Fatal("different actual no-init typed nil declaration")}
            declaration=spec
        }
        if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==typedObject{
            if sample!=nil{t.Fatal("extra source typed nil local use")}
            sample=id
        }
        return true
    })
    if declaration==nil||sample==nil{t.Fatal("actual original no-init and sole typed nil sample")}
    for _,roster:=range [][]IRSymbolID{deriveFrame.Params,deriveFrame.Results,deriveFrame.Captures,deriveFrame.CapturedCells}{
        for _,id:=range roster{if id==typedSymbol{t.Fatal("typed nil local has alternate physical role")}}
    }
    if deriveFrame.Receiver==typedSymbol{t.Fatal("typed nil local is not a receiver")}
    defs:=map[IRValueID]typedIRArchivedOwnerProjectionActualInstr{}
    places:=map[IRPlaceID]bool{}
    for _,place:=range deriveFrame.Places[1:]{
        if place.Symbol!=typedSymbol{continue}
        if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,place.Type),types.NewPointer(typedNil)){t.Fatal("actual canonical typed nil local place")}
        places[place.ID]=true
    }
    var declare,store,load,boxed typedIRArchivedOwnerProjectionActualInstr
    declares,stores,loads,boxes:=0,0,0,0
    for _,bb:=range deriveFrame.Blocks[1:]{for at,op:=range bb.Instrs{
        row:=typedIRArchivedOwnerProjectionActualInstr{bb.ID,at,op}
        for _,v:=range op.Results{if v==0||defs[v].b!=0{t.Fatal("actual unique typed nil producer")};defs[v]=row}
        if op.Symbol==typedSymbol{
            if op.Op!=IRDeclare||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||op.Span!=p.SpanNode(declaration)||
                !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),types.NewPointer(typedNil)){t.Fatal("unproved typed nil local symbol op")}
            declares++;declare=row
        }
        for _,id:=range op.Places{
            if !places[id]{continue}
            if len(op.Places)!=1{t.Fatal("unproved multiple typed nil local place operation")}
            switch op.Op{
            case IRStore:stores++;store=row
            case IRLoad:loads++;load=row
            default:t.Fatal("typed nil local address/reset/other operation")
            }
        }
        if op.Op==IRBox&&len(op.Inputs)==1&&len(op.Results)==1&&
            typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,deriveFrame,op.Inputs[0]),types.NewPointer(typedNil))&&
            typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,deriveFrame,op.Results[0]),types.Universe.Lookup("error").Type()){
            boxes++;boxed=row
        }
    }}
    if declares!=1||stores!=1||loads!=1||boxes!=1||len(places)!=3||
        declare.b!=store.b||store.b!=load.b||load.b!=boxed.b||!(declare.i<store.i&&store.i<load.i&&load.i<boxed.i)||
        len(store.op.Inputs)!=1||len(load.op.Results)!=1||len(store.op.Results)!=0||len(load.op.Inputs)!=0||
        store.op.Span!=p.SpanNode(declaration)||load.op.Span!=p.SpanNode(sample)||boxed.op.Inputs[0]!=load.op.Results[0]||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,load.op.Type),types.NewPointer(typedNil))||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,boxed.op.Type),types.Universe.Lookup("error").Type())||
        !typedIRArchivedOwnerProjectionOneUse(deriveFrame,load.op.Results[0],typedIRArchivedOwnerProjectionUse{boxed.b,boxed.i,"input",0}){
        t.Fatal("actual original typed nil declaration/store/load/interface box custody")
    }
    // The actual lowerer first forms the ValueSpec name place, then
    // declare() creates its separate initialization place. The name
    // place is not an additional storage operation.
    if store.op.Places[0]==load.op.Places[0]{t.Fatal("actual distinct initialization/sample places")}
    for id:=range places{
        if id==store.op.Places[0]||id==load.op.Places[0]{continue}
        if deriveFrame.Places[id].Span!=p.SpanNode(declaration.Names[0]){t.Fatal("different actual inert declaration-name place")}
    }
    zero:=defs[store.op.Inputs[0]]
    if zero.b!=store.b||zero.i<=declare.i||zero.i>=store.i||zero.op.Op!=IRZero||len(zero.op.Results)!=1||
        zero.op.Results[0]!=store.op.Inputs[0]||len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||zero.op.Symbol!=0||
        zero.op.Span!=p.SpanNode(declaration)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,zero.op.Type),types.NewPointer(typedNil))||
        !typedIRArchivedOwnerProjectionOneUse(deriveFrame,zero.op.Results[0],typedIRArchivedOwnerProjectionUse{store.b,store.i,"input",0}){
        t.Fatal("actual pure typed nil pointer initialization")
    }
    for _,place:=range deriveFrame.Places[1:]{if places[place.Parent]{t.Fatal("typed nil local has alternate place ancestry")}}
    // The product receipt, not a hand expression copied into this
    // harness, supplies the only generated bool computation.
    generated:=[]byte(fmt.Sprintf("pub(crate) fn source_healthy(observer_snapshot: (bool, bool)) -> bool { %s }\n",receipt.expression))
    rustFiles:=map[string][]byte{
        "Cargo.toml":[]byte("[package]\nname = \"owned_observer_neutral\"\nversion = \"0.0.0\"\nedition = \"2021\"\nautobins = false\n[[bin]]\nname = \"owned_observer_neutral\"\npath = \"src/main.rs\"\n"),
        "Cargo.lock":[]byte("version = 4\n\n[[package]]\nname = \"owned_observer_neutral\"\nversion = \"0.0.0\"\n"),
        "src/go_memory.rs":[]byte(genericMemoryRuntime),
        "src/go_native_local_resource.rs":typedIRManualLocalResourceRuntime,
        "src/go_native_readonly_snapshot.rs":typedIRManualReadonlySnapshotRuntime,
        "src/go_native_owned_resource_lifecycle.rs":typedIROwnedV7Runtime,
        "src/observer_generated.rs":generated,
        "src/main.rs":[]byte(typedIRFreshOwnedObserverNeutralMain),
    }
    for name,data:=range rustFiles{
        if len(data)==0{t.Fatal("missing actual embedded/generated runtime source",name)}
        if e:=os.WriteFile(filepath.Join(component,name),data,0600);e!=nil{t.Fatal(e)}
    }
    native:=filepath.Join(root,"native")
    goBuild:=exec.Command(goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".")
    goBuild.Dir=fixture
    if out,e:=goBuild.CombinedOutput();e!=nil{t.Fatalf("actual fresh Go source build: %v: %s",e,out)}
    run:=func(binary string)([]byte,[]byte){
        t.Helper()
        if info,e:=os.Lstat(binary);e!=nil||!info.Mode().IsRegular(){t.Fatal("actual regular binary",binary,e)}
        cmd:=exec.Command(binary)
        cmd.Env=[]string{"PATH="+emptyPath,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        if e:=cmd.Run();e!=nil{t.Fatalf("actual fresh binary exit: %v: %s",e,stderr.Bytes())}
        return stdout.Bytes(),stderr.Bytes()
    }
    nativeOut,nativeErr:=run(native)
    if len(nativeOut)!=0||string(nativeErr)!="11 true\n23 false\n11 false\n23 false\n23 false\n"{
        t.Fatal("unexpected exact native parent/observer truth table",string(nativeOut),string(nativeErr))
    }
    manifest:=filepath.Join(component,"Cargo.toml")
    t.Setenv("CARGO_BUILD_TARGET","rusty-gopher-intentionally-invalid-test-target")
    for _,mode:=range []string{"debug","release"}{
        target:=filepath.Join(root,"target-"+mode)
        args:=[]string{"build","--manifest-path",manifest,"--target-dir",target,"--locked","--offline","--message-format=json"}
        if mode=="release"{args=append(args,"--release")}
        cmd:=exec.Command(cargo,args...)
        cmd.Dir=component
        cmd.Env=[]string{"PATH="+buildPath,"RUSTC="+rustc,"CARGO_HOME="+cargoHome,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        if e:=cmd.Run();e!=nil{t.Fatalf("actual neutral generated %s Rust build: %v\n%s\n%s",mode,e,stderr.Bytes(),stdout.Bytes())}
        candidates:=map[string]bool{}
        scanner:=bufio.NewScanner(bytes.NewReader(stdout.Bytes()));scanner.Buffer(make([]byte,4096),4<<20)
        for scanner.Scan(){
            var row struct{
                Reason string `json:"reason"`
                Manifest string `json:"manifest_path"`
                Executable string `json:"executable"`
                Target struct{Kind []string `json:"kind"`} `json:"target"`
            }
            if e:=json.Unmarshal(scanner.Bytes(),&row);e!=nil{t.Fatal(e)}
            if row.Reason!="compiler-artifact"||row.Executable==""{continue}
            bin:=false;for _,kind:=range row.Target.Kind{if kind=="bin"{bin=true}}
            if !bin{continue}
            if row.Manifest!=manifest||!filepath.IsAbs(row.Executable)||filepath.Dir(row.Executable)!=filepath.Join(target,mode){
                t.Fatal("different actual neutral binary manifest/profile",row)
            }
            if actual,e:=filepath.EvalSymlinks(row.Executable);e!=nil||actual!=row.Executable{t.Fatal("noncanonical generated binary",row.Executable,e)}
            candidates[row.Executable]=true
        }
        if e:=scanner.Err();e!=nil{t.Fatal(e)}
        if len(candidates)!=1{t.Fatal("expected one actual neutral generated executable",mode,candidates)}
        for binary:=range candidates{
            dep:=binary+".d"
            if info,e:=os.Lstat(dep);e!=nil||!info.Mode().IsRegular(){t.Fatal("actual regular dep-info",dep,e)}
            raw,e:=os.ReadFile(dep);if e!=nil{t.Fatal(e)}
            for name:=range rustFiles{
                if !strings.HasSuffix(name,".rs"){continue}
                found,e:=typedIRBitsDepInfoHasMain(raw,component,binary,filepath.Join(component,name))
                if e!=nil||!found{t.Fatal("actual binary lacks exact generated/runtime source prerequisite",name,e)}
            }
            out,errStream:=run(binary)
            if !bytes.Equal(out,nativeOut)||!bytes.Equal(errStream,nativeErr){
                t.Fatalf("actual neutral %s differs from native: stdout %q / %q stderr %q / %q",mode,out,nativeOut,errStream,nativeErr)
            }
        }
    }
    for _,set:=range []struct{dir string; files map[string][]byte}{{fixture,goFiles},{component,rustFiles}}{
        for name,want:=range set.files{
            path:=filepath.Join(set.dir,name)
            if info,e:=os.Lstat(path);e!=nil||!info.Mode().IsRegular(){t.Fatal("changed actual physical source type",name,e)}
            got,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(got,want){t.Fatal("changed exact fresh source",name,e)}
        }
    }
}

const typedIRFreshOwnedObserverNeutralMain = `mod go_memory;
mod go_native_local_resource;
mod go_native_readonly_snapshot;
mod go_native_owned_resource_lifecycle;
mod observer_generated;
use go_native_local_resource::{LocalResourceHandle,new_local_resource};
use go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,construct_derived_resource,checked_derived_read};
use go_native_readonly_snapshot::LocalResourceOperationFault;

struct Parent { marker:i64 }
enum Trouble { Value, TypedNil }
struct Cursor { captured_marker:i64, current:bool, trouble:Option<Trouble> }
fn policy()->ReceiverErrorPolicy<()>{ReceiverErrorPolicy{nil:None,retired:None}}
fn success<T>(o:Outcome<T,()>)->T{
    match o{Outcome::Success(v)=>v,_=>{eprintln!("unexpected neutral owner state");std::process::exit(1)}}
}
fn open(parent:&LocalResourceHandle<Parent>,current:bool,kind:u8)->DerivedHandle<Parent,Cursor>{
    success(construct_derived_resource(parent,policy(),move |owner|{
        let trouble=match kind{0=>None,1=>Some(Trouble::Value),2=>Some(Trouble::TypedNil),_=>return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unknown neutral error state"))};
        Outcome::Success(Cursor{captured_marker:owner.marker,current,trouble})
    }))
}
fn observe(cursor:&DerivedHandle<Parent,Cursor>)->(i64,bool){
    success(checked_derived_read(cursor,policy(),policy(),|parent,child|{
        if parent.marker!=child.captured_marker{
            return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("different neutral captured parent"));
        }
        let observer_snapshot=(child.current,child.trouble.is_none());
        Outcome::Success((parent.marker,observer_generated::source_healthy(observer_snapshot)))
    }))
}
fn main(){
    let a=new_local_resource(Parent{marker:11});let b=new_local_resource(Parent{marker:23});
    if a.same(&b){eprintln!("unexpected parent identity");std::process::exit(1);}
    let w=open(&a,true,0);let x=open(&b,false,0);
    let y=open(&a,true,1);let z=open(&b,false,1);
    let boxed=open(&b,true,2);
    let handles=[&w,&x,&y,&z,&boxed];
    for n in 0..handles.len(){for j in n+1..handles.len(){if handles[n].same(handles[j]){
        eprintln!("unexpected derived identity");std::process::exit(1);
    }}}
    for cursor in handles{let (marker,valid)=observe(cursor);eprintln!("{} {}",marker,valid);}
}
`
