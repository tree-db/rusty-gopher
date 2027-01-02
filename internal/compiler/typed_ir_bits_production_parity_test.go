package compiler

import (
    "bufio"
    "bytes"
    "context"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "reflect"
    "runtime"
    "strings"
    "testing"
    "time"
)

// This fixture exercises the actual typed-IR CLI route and canonical stock
// registry, not a text-only rendering of the provider. The source is fresh
// and distinct from the separate exploratory measurement.
const typedIRBitsProductionProgram = `package main
import "math/bits"
type Counter uint64
func rotate[T ~uint64](n T,k int) T { return T(bits.RotateLeft64(uint64(n),k)) }
func sample(w uint,a uint8,b uint16,c uint32,d uint64,k int){
    println(bits.LeadingZeros(w),bits.LeadingZeros8(a),bits.LeadingZeros16(b),bits.LeadingZeros32(c),bits.LeadingZeros64(d))
    println(bits.Reverse(w),bits.Reverse8(a),bits.Reverse16(b),bits.Reverse32(c),bits.Reverse64(d))
    println(bits.ReverseBytes(w),bits.ReverseBytes16(b),bits.ReverseBytes32(c),bits.ReverseBytes64(d))
    println(bits.RotateLeft(w,k),bits.RotateLeft8(a,k),bits.RotateLeft16(b,k),bits.RotateLeft32(c,k),bits.RotateLeft64(d,k),rotate(Counter(d),k))
    bits.ReverseBytes32(c)
}
func main(){
    sample(0,0,0,0,0,-9)
    sample(0x1234000000000000,0x25,0x00de,0x0acb2100,0x0705030102040608,(1<<40)+29)
    sample(0x7f00120000890001,0xfe,0x4003,0x80043210,0xc9876543210f0011,-(1<<42)+5)
    sample(0xf010101010101010,0x11,0x88fa,0x54321001,0xf0f0f0f0f0f0f0f0,0)
}
`


// Distinct wide-arithmetic input; compares both emitted words in the
// documented order, with carries and borrows confined to 0 or 1.
const typedIRBitsWideProductionProgram = `package main
import "math/bits"
type Limb uint64
type LimbAlias = Limb
func addLimb[T ~uint64](a,b,c T)(T,T){
    low,carry:=bits.Add64(uint64(a),uint64(b),uint64(c))
    return T(low),T(carry)
}
func measure(w,v,c uint,a,b,d uint32,x,y,e uint64){
    low,carry:=bits.Add(w,v,c)
    diff,borrow:=bits.Sub(w,v,c)
    w,v=bits.Mul(w,v)
    println(low,carry,diff,borrow,w,v)
    low32,carry32:=bits.Add32(a,b,d)
    diff32,borrow32:=bits.Sub32(a,b,d)
    a,b=bits.Mul32(a,b)
    println(low32,carry32,diff32,borrow32,a,b)
    low64,carry64:=bits.Add64(x,y,e)
    diff64,borrow64:=bits.Sub64(x,y,e)
    g,flag:=addLimb[LimbAlias](Limb(x),Limb(y),Limb(e))
    x,y=bits.Mul64(x,y)
    println(low64,carry64,diff64,borrow64,x,y,g,flag)
    bits.Mul64(x,y)
}
func main(){
    measure(0,2,1,0,4,1,0,7,1)
    measure(^uint(0),3,0,^uint32(0),5,1,^uint64(0),9,1)
    measure(0x99123400abcd0001,0x100000007,1,0xff010003,0x41000100,0,0x8877665544332211,0xfeed012345678913,0)
    measure(73,41,0,7,6,1,101,83,1)
}
`

func TestTypedIRBitsProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-bits-native",typedIRBitsProductionProgram,16)
}

func TestTypedIRBitsWideProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-bits-wide-native",typedIRBitsWideProductionProgram,12)
}

// Shared production route; each caller supplies a fresh independent
// module/source and native observation count, not expected result bytes.
func typedIRNumericProductionParity(t *testing.T,module,source string,rows int){
    t.Helper()
    typedIRNumericProductionParityStreams(t,module,source,rows,"")
}

// The same production/physical custody route for a fresh program that
// intentionally observes native stdout as well as guarded stderr rows.
func typedIRNumericProductionParityStreams(t *testing.T,module,source string,rows int,expectedStdout string){
    t.Helper()
    typedIRNumericProductionParityCheckedStreams(t,module,source,rows,expectedStdout,nil)
}

// Exact stream observation for a source-authenticated complete command.
// The ordinary guarded-row helpers above keep their existing behavior.
func typedIRNumericProductionParityExactStreams(t *testing.T,module,source,expectedStdout,expectedStderr string){
    t.Helper()
    typedIRNumericProductionParityCheckedStreams(t,module,source,strings.Count(expectedStderr,"\n"),expectedStdout,&expectedStderr)
}

// Optional, separately scoped fatal command observation. The existing
// pinned normal-return callers retain their previous child environment,
// source/build order, exact streams and exit-zero contract.
type typedIRNumericFatalObservation struct{markers []string;workerLaunches int}

func typedIRNumericProductionParityCheckedStreams(t *testing.T,module,source string,rows int,expectedStdout string,exactStderr *string,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    typedIRNumericProductionParityCheckedSource(t,module,source,nil,rows,expectedStdout,exactStderr,fatalOptions...)
}

// Upstream SDK test inputs may be absent on otherwise compatible local
// tool installations. Load the exact input only after every optional
// native/Rust/link prerequisite has been checked, preserving old callers.
func typedIRNumericProductionParityExactSource(t *testing.T,module string,loadSource func(*testing.T)string,expectedStdout,expectedStderr string){
    t.Helper()
    if loadSource==nil{t.Fatal("missing exact pinned source loader")}
    typedIRNumericProductionParityCheckedSource(t,module,"",loadSource,strings.Count(expectedStderr,"\n"),expectedStdout,&expectedStderr)
}

// Exact pinned ordinary command, source admission before a first
// native run. Existing normal and fatal callers retain their ordering.
func typedIRNumericProductionParityExactSourceFirst(t *testing.T,module string,loadSource func(*testing.T)string,expectedStdout,expectedStderr string){
    t.Helper()
    if loadSource==nil{t.Fatal("missing exact pinned source loader")}
    typedIRNumericProductionParityCheckedSourceMode(t,module,"",loadSource,strings.Count(expectedStderr,"\n"),expectedStdout,&expectedStderr,true)
}
func typedIRNumericProductionParityCheckedSource(t *testing.T,module,source string,loadSource func(*testing.T)string,rows int,expectedStdout string,exactStderr *string,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    typedIRNumericProductionParityCheckedSourceMode(t,module,source,loadSource,rows,expectedStdout,exactStderr,false,fatalOptions...)
}
// Explicit existing heap-profile qualification, not a different provider
// or an unverified capacity policy. All ordinary source-first callers
// retain the default empty append-profile argument.
func typedIRNumericProductionParityExactHeapSourceFirst(t *testing.T,module string,loadSource func(*testing.T)string,expectedStdout,expectedStderr string){
    t.Helper()
    if loadSource==nil{t.Fatal("missing exact heap-profile source loader")}
    typedIRNumericProductionParityCheckedSourceProfileMode(t,module,"",loadSource,strings.Count(expectedStderr,"\n"),expectedStdout,&expectedStderr,true,heapMode)
}
func typedIRNumericProductionParityCheckedSourceMode(t *testing.T,module,source string,loadSource func(*testing.T)string,rows int,expectedStdout string,exactStderr *string,sourceFirst bool,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    typedIRNumericProductionParityCheckedFixtureMode(t,module,source,loadSource,rows,expectedStdout,exactStderr,sourceFirst,nil,fatalOptions...)
}

// The exact linked fixture is test-only and uses the same source-first
// native / Cargo path. The original archive entry points retain their
// exact source/root/linked-file requirements through the alias below.
// Existing ordinary single-file callers continue to supply nil.
type typedIRNumericParityArgvCase struct{
    name string
    args []string
    status int
    stdout,stderr string
}
type typedIRNumericParityArgvMatrix struct{
    argv0 string
    rows []typedIRNumericParityArgvCase
}

type typedIRNumericParityLinkedFixture struct{
    root string
    packageSelector string // explicit relative command inside the exact fixture, default .
    inputs map[string][]byte
    mainRust string
    linkedRust []string
    verifyEmission func(*testing.T,string)
    sdkSourceSelection string // explicit registered source-only fixture, never arbitrary flags
    ordinaryProcessStatus *int // exact ordinary process exit observation, including normal return
    ordinaryArgvMatrix *typedIRNumericParityArgvMatrix // exact ordinary finite argv/status/streams, no default change
    ordinaryFileMatrix []typedIRRetainedFileCase // explicit native-first real child file descriptors, no default change
}
type typedIRNumericParityArchiveFixture = typedIRNumericParityLinkedFixture

// A fresh ordinary flat multi-file command uses the existing exact
// linked-fixture proof, not the archive loading/profile authority.
// The actual independent source manifests and both linked counterparts
// are verified before and after the same Go-free D/R Cargo observations.
func typedIRNumericProductionParityExactMultiFileSourceFirst(t *testing.T,module string,source map[string]string,mainFile,expectedStdout,expectedStderr string){
    t.Helper()
    if module==""||len(source)<2||source[mainFile]==""{t.Fatal("incomplete ordinary multi-file parity fixture")}
    typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(expectedStderr,"\n"),expectedStdout,&expectedStderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
        root,err:=filepath.EvalSymlinks(t.TempDir())
        if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary multi-file source root",root,err)}
        inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.26.0\n")}
        linked:=make([]string,0,len(source))
        expected:=map[string]string{}
        for name,data:=range source{
            if name==""||!filepath.IsLocal(name)||filepath.Base(name)!=name||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go")||data==""{t.Fatal("different ordinary flat Go source",name)}
            inputs[filepath.Join(root,name)]=[]byte(data)
            rust:="src/go/"+strings.TrimSuffix(name,".go")+".rs"
            expected[name]=rust;linked=append(linked,rust)
        }
        for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
        return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:expected[mainFile],linkedRust:linked,verifyEmission:func(t *testing.T,generated string){
            raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
            var m struct{Schema,Backend string;Files []Entry}
            if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(expected){t.Fatal("different exact ordinary multi-file manifest",err)}
            seen:=map[string]bool{}
            for _,row:=range m.Files{
                want,ok:=expected[row.Go]
                if !ok||seen[row.Go]||row.Rust!=want||row.Package!=module||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source[row.Go]))){t.Fatal("different exact ordinary multi-file source counterpart",row)}
                seen[row.Go]=true
                if info,err:=os.Lstat(filepath.Join(generated,want));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing exact regular ordinary source counterpart",want,err)}
            }
        }}
    })
}
func typedIRNumericProductionParityCheckedFixtureMode(t *testing.T,module,source string,loadSource func(*testing.T)string,rows int,expectedStdout string,exactStderr *string,sourceFirst bool,archiveFactory func(*testing.T)typedIRNumericParityArchiveFixture,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    typedIRNumericProductionParityCheckedFixtureProfileMode(t,module,source,loadSource,rows,expectedStdout,exactStderr,sourceFirst,archiveFactory,"",fatalOptions...)
}
func typedIRNumericProductionParityCheckedSourceProfileMode(t *testing.T,module,source string,loadSource func(*testing.T)string,rows int,expectedStdout string,exactStderr *string,sourceFirst bool,appendProfile string,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    typedIRNumericProductionParityCheckedFixtureProfileMode(t,module,source,loadSource,rows,expectedStdout,exactStderr,sourceFirst,nil,appendProfile,fatalOptions...)
}
func typedIRNumericProductionParityCheckedFixtureProfileMode(t *testing.T,module,source string,loadSource func(*testing.T)string,rows int,expectedStdout string,exactStderr *string,sourceFirst bool,archiveFactory func(*testing.T)typedIRNumericParityArchiveFixture,appendProfile string,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,module,source,loadSource,rows,expectedStdout,exactStderr,sourceFirst,archiveFactory,appendProfile,false,fatalOptions...)
}
// Readable is an explicit opt-in for the same exact linked archive fixture.
// All existing default/profile/fatal callers retain their original route.
func typedIRNumericProductionParityCheckedReadableFixtureMode(t *testing.T,rows int,expectedStdout string,exactStderr *string,archiveFactory func(*testing.T)typedIRNumericParityArchiveFixture){
    t.Helper()
    if archiveFactory==nil{t.Fatal("readable parity requires an exact linked fixture")}
    typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,rows,expectedStdout,exactStderr,true,archiveFactory,"",true)
}
func typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t *testing.T,module,source string,loadSource func(*testing.T)string,rows int,expectedStdout string,exactStderr *string,sourceFirst bool,archiveFactory func(*testing.T)typedIRNumericParityArchiveFixture,appendProfile string,readable bool,fatalOptions ...typedIRNumericFatalObservation){
    t.Helper()
    fatal:=len(fatalOptions)==1
    if archiveFactory!=nil&&(!sourceFirst||fatal||module!=""||source!=""||loadSource!=nil||exactStderr==nil||appendProfile!=""){t.Fatal("different exact archive parity fixture contract")}
    if appendProfile!=""&&(appendProfile!=heapMode||!sourceFirst||fatal||exactStderr==nil){t.Fatal("different exact heap-profile parity contract")}
    if len(fatalOptions)>1||fatal&&(exactStderr==nil||len(fatalOptions[0].markers)==0||fatalOptions[0].workerLaunches<0){t.Fatal("different exact fatal observation contract")}
    expectedStatus:=0
    if fatal{expectedStatus=2}
    if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{
        t.Skip("ordinary production stock profile requires Go 1.26.3 Linux/amd64")
    }
    for key,value:=range map[string]string{
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
        "CGO_ENABLED":"0","GOEXPERIMENT":"","GOCOMPILEDEBUG":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
        "GOMAXPROCS":"2","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","RUSTUP_TOOLCHAIN":"1.93.1",
    }{t.Setenv(key,value)}
    need:=func(name string)string{
        t.Helper()
        path,err:=exec.LookPath(name)
        if err!=nil{
            if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatalf("required pinned CI tool %s: %v",name,err)}
            t.Skipf("optional local tool %s unavailable: %v",name,err)
        }
        abs,err:=filepath.Abs(path);if err!=nil{t.Fatal(err)}
        return abs
    }
    checkedOutput:=func(path string,args ...string)string{
        t.Helper()
        out,err:=exec.Command(path,args...).CombinedOutput()
        if err!=nil{t.Fatalf("%s %v: %v: %s",path,args,err,out)}
        return strings.TrimSpace(string(out))
    }
    goTool:=need("go")
    if got:=checkedOutput(goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64");got!="go1.26.3\nlinux\namd64\nv1"{t.Fatalf("different checked Go profile: %q",got)}
    rustup:=need("rustup")
    // Listing installed toolchains is a local prerequisite probe, not
    // a compiler lookup. In CI the pinned host toolchain is mandatory;
    // a developer with another Rust version installed may skip only
    // when this exact toolchain is genuinely absent.
    installed:=checkedOutput(rustup,"toolchain","list")
    pinned:=false
    for _,line:=range strings.Split(installed,"\n"){
        fields:=strings.Fields(line)
        if len(fields)!=0&&fields[0]=="1.93.1-x86_64-unknown-linux-gnu"{pinned=true}
    }
    if !pinned{
        if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required pinned Rust 1.93.1 Linux/amd64 toolchain is absent")}
        t.Skip("optional local pinned Rust 1.93.1 Linux/amd64 toolchain is absent")
    }
    cargo:=checkedOutput(rustup,"which","cargo")
    rustc:=checkedOutput(rustup,"which","rustc")
    if !filepath.IsAbs(cargo)||!filepath.IsAbs(rustc){t.Fatal("unpinned Rust tool paths",cargo,rustc)}
    if fields:=strings.Fields(checkedOutput(rustc,"--version"));len(fields)<2||fields[1]!="1.93.1"{t.Fatalf("different Rust profile: %v",fields)}
    // Cargo may canonicalize paths even when TMPDIR is a symlink.
    // Derive every expected manifest, artifact and dep-info path from
    // the same absolute physical test root before any build.
    root,err:=filepath.Abs(t.TempDir())
    if err!=nil{t.Fatal(err)}
    root,err=filepath.EvalSymlinks(root)
    if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical fresh test root",root,err)}
    // Exercise Cargo's actual escaped prerequisite paths, not only a
    // synthetic rule string.
    root=filepath.Join(root,"bit parity")
    if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
    fixture:=filepath.Join(root,"fresh")
    generated:=filepath.Join(root,"generated")
    linkers:=filepath.Join(root,"linkers")
    runtimePath:=filepath.Join(root,"empty-runtime-path")
    cargoHome:=filepath.Join(root,"cargo-home")
    isolatedHome:=filepath.Join(root,"home")
    isolatedTmp:=filepath.Join(root,"tmp")
    for _,dir:=range []string{fixture,linkers,runtimePath,cargoHome,isolatedHome,isolatedTmp}{if err:=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
    for _,tool:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
        if err:=os.Symlink(need(tool),filepath.Join(linkers,tool));err!=nil{t.Fatal(err)}
    }
    buildPath:=filepath.Dir(cargo)+string(os.PathListSeparator)+linkers
    for _,path:=range []string{buildPath,runtimePath}{
        for _,dir:=range filepath.SplitList(path){
            if dir==""||!filepath.IsAbs(dir){t.Fatal("unexpected build/runtime search path",dir)}
            if _,err:=os.Stat(filepath.Join(dir,"go"));!os.IsNotExist(err){t.Fatal("Go must be absent before native and Rust pair execution",dir,err)}
        }
    }
    if loadSource!=nil{
        if source!=""{t.Fatal("both static and lazy parity source supplied")}
        source=loadSource(t)
        if source==""{t.Fatal("empty exact pinned parity source")}
    }
    // Build from fresh inputs with no expectations supplied to either program.
    mod:=[]byte("module "+module+"\n\ngo 1.23\n")
    mainSource:=[]byte(source)
    var archive typedIRNumericParityArchiveFixture
    selector := "."
    if archiveFactory==nil{
        for name,data:=range map[string][]byte{"go.mod":mod,"main.go":mainSource}{
            if err:=os.WriteFile(filepath.Join(fixture,name),data,0600);err!=nil{t.Fatal(err)}
        }
    }else{
        archive=archiveFactory(t)
        if !filepath.IsAbs(archive.root)||archive.mainRust==""||len(archive.inputs)==0||len(archive.linkedRust)==0||archive.verifyEmission==nil{
            t.Fatal("incomplete exact archive parity fixture")
        }
        if archive.sdkSourceSelection!=""&&typedIRSDKSourceSelectionKey(archive.sdkSourceSelection)==""{t.Fatal("unknown exact linked SDK source-spec fixture")}
        if archive.ordinaryProcessStatus!=nil{
            if archive.sdkSourceSelection!=""||*archive.ordinaryProcessStatus<0||*archive.ordinaryProcessStatus>255{t.Fatal("different exact ordinary process observation contract")}
            expectedStatus=*archive.ordinaryProcessStatus
        }
        if archive.ordinaryFileMatrix!=nil{
            if archive.sdkSourceSelection!=""||archive.ordinaryProcessStatus!=nil||archive.ordinaryArgvMatrix!=nil||fatal||!sourceFirst||appendProfile!=""||readable{t.Fatal("different exact retained File neutral fixture contract")}
            typedIRCheckRetainedFileMatrix(t,archive.ordinaryFileMatrix)
        }
        if matrix:=archive.ordinaryArgvMatrix;matrix!=nil{
            if archive.sdkSourceSelection!=""||archive.ordinaryProcessStatus!=nil||fatal||!sourceFirst||appendProfile!=""||
                matrix.argv0==""||strings.ContainsRune(matrix.argv0,0)||len(matrix.rows)==0||len(matrix.rows)>64{
                t.Fatal("different exact ordinary argv matrix observation contract")
            }
            seen:=map[string]bool{}
            for _,row:=range matrix.rows{
                if row.name==""||seen[row.name]||len(row.args)>64||row.status<0||row.status>255{t.Fatal("different ordinary argv matrix row",row.name)}
                seen[row.name]=true;size:=0
                for _,arg:=range row.args{size+=len(arg);if strings.ContainsRune(arg,0){t.Fatal("invalid ordinary argv value")}}
                if size>64*1024||len(row.stdout)+len(row.stderr)>1024*1024{t.Fatal("unbounded ordinary argv matrix row")}
            }
        }
        fixture=archive.root
        if archive.packageSelector!=""{
            // Explicit package selection is only for the exact ordinary
            // retained fixture. Preserve the module root and all inputs.
            rel:=strings.TrimPrefix(archive.packageSelector,"./")
            if archive.sdkSourceSelection!=""||archive.ordinaryFileMatrix!=nil||archive.ordinaryArgvMatrix!=nil||rel==archive.packageSelector||rel==""||rel=="."||rel==".."||strings.HasPrefix(rel,"../")||filepath.IsAbs(rel)||filepath.ToSlash(filepath.Clean(rel))!=rel{
                t.Fatal("different exact ordinary command package selector",archive.packageSelector)
            }
            selectedDir:=filepath.Join(fixture,filepath.FromSlash(rel))
            selectedInput:=false
            for path:=range archive.inputs{if filepath.Dir(path)==selectedDir&&strings.HasSuffix(path,".go")&&!strings.HasSuffix(path,"_test.go"){selectedInput=true}}
            if !selectedInput{t.Fatal("missing exact selected command source",archive.packageSelector)}
            selector=archive.packageSelector
        }
        for path,want:=range archive.inputs{
            got,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(got,want){t.Fatal("different exact archive input",path,err)}
        }
    }
    strictLinked:=archive.sdkSourceSelection!=""||archive.ordinaryProcessStatus!=nil||archive.ordinaryArgvMatrix!=nil||archive.ordinaryFileMatrix!=nil
    // For the explicitly scoped fatal command, prove actual ordinary
    // translation and the selected emitted source before any application
    // is executed. Normal-return callers keep their previous order
    // unless the exact pinned source-first entry point is selected.
    translate:=func(){
        t.Helper()
        if sourceFirst{
            // The internal typed route raises the same structured
            // Reject that the public CLI reports as exit 2. Preserve
            // that actual diagnostic before any application runs.
            defer func(){
                if recovered:=recover();recovered!=nil{
                    if reject,ok:=recovered.(Reject);ok{
                        t.Fatalf("actual production typed-ir source refusal: code=%q path=%q line=%d column=%d detail=%q",
                            reject.Code,reject.Path,reject.Line,reject.Column,reject.Detail)
                    }
                    panic(recovered)
                }
            }()
        }
        if archive.sdkSourceSelection!=""{
            if status:=runTypedIRWithSDKSourceSpec(fixture,selector,generated,archive.sdkSourceSelection,readable);status!=0{t.Fatalf("actual production SDK source spec returned %d",status)}
        }else if readable{
            if status:=runTypedIRWithOrdinaryResourcesLayout(fixture,selector,generated,"none",appendProfile,"omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",true,true);status!=0{
                t.Fatalf("actual production readable typed-ir route returned %d",status)
            }
        }else if status:=runTypedIR(fixture,selector,generated,"none",appendProfile,"omit");status!=0{t.Fatalf("actual production typed-ir route returned %d",status)}
    }
    if fatal||sourceFirst&&archive.ordinaryFileMatrix==nil{translate()}
    if archiveFactory!=nil&&archive.ordinaryFileMatrix==nil{archive.verifyEmission(t,generated)}
    if appendProfile!=""{
        classes,want,flag,_:=loadHeapProfile(fixture,heapMode)
        actual,err:=os.ReadFile(filepath.Join(generated,"go2rust-append-profile.json"))
        if err!=nil||classes==""||flag!=heapBuildFlag||!bytes.Equal(actual,want){
            t.Fatal("different actual authenticated heap profile receipt",err)
        }
    }
    if fatal{
        raw,err:=os.ReadFile(filepath.Join(generated,"src","go","main.rs"))
        if err!=nil{t.Fatal("actual fresh fatal source counterpart",err)}
        launches:=fatalOptions[0].workerLaunches
        if bytes.Count(raw,[]byte("std::process::exit(2)"))!=1+launches{t.Fatal("different actual sole plain fatal source exit and worker fallback roster")}
        if launches!=0&&(bytes.Count(raw,[]byte("std::thread::spawn(move ||"))!=launches||
            bytes.Count(raw,[]byte("})).is_err() { std::process::exit(2); }"))!=launches){
            t.Fatal("different actual direct worker launch/fallback source roster")
        }
        for _,marker:=range fatalOptions[0].markers{if !bytes.Contains(raw,[]byte(marker)){t.Fatal("missing actual fresh fatal source marker",marker)}}
    }
    native:=filepath.Join(root,"native")
    goArgs:=[]string{"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false"}
    if appendProfile!=""{goArgs=append(goArgs,heapBuildFlag)}
    goArgs=append(goArgs,"-o",native,selector)
    goBuild:=exec.Command(goTool,goArgs...)
    goBuild.Dir=fixture
    if out,err:=goBuild.CombinedOutput();err!=nil{t.Fatalf("actual fresh native build: %v: %s",err,out)}
    run:=func(binary string)([]byte,[]byte){
        t.Helper()
        cmd:=exec.Command(binary)
        var ctx context.Context
        if fatal||sourceFirst{
            var cancel context.CancelFunc
            ctx,cancel=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
            cmd=exec.CommandContext(ctx,binary)
        }
        cmd.Env=[]string{"PATH="+runtimePath,"HOME="+isolatedHome,"TMPDIR="+isolatedTmp,"LC_ALL=C","LANG=C"}
        if fatal{cmd.Env=append(cmd.Env,"GOTRACEBACK=none")}
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err:=cmd.Run()
        if sourceFirst&&ctx.Err()==context.DeadlineExceeded{t.Fatalf("actual source-first %s exceeded 12s command deadline: %q / %q",binary,stdout.Bytes(),stderr.Bytes())}
        if fatal||archive.ordinaryProcessStatus!=nil{
            status:=0
            if e,ok:=err.(*exec.ExitError);ok{status=e.ExitCode()}else if err!=nil{status=-1}
            if status!=expectedStatus{t.Fatalf("actual %s exit %d expected %d: %v: %q / %q",binary,status,expectedStatus,err,stdout.Bytes(),stderr.Bytes())}
        }else if err!=nil{t.Fatalf("actual %s exit: %v: %s",binary,err,stderr.Bytes())}
        return stdout.Bytes(),stderr.Bytes()
    }
    type argvObservation struct{status int;stdout,stderr string}
    runMatrix:=func(binary string)[]argvObservation{
        t.Helper()
        matrix:=archive.ordinaryArgvMatrix
        if matrix==nil{t.Fatal("missing actual ordinary argv matrix")}
        out:=make([]argvObservation,0,len(matrix.rows))
        raw,err:=os.ReadFile(binary);if err!=nil{t.Fatal(err)};digest:=sha256.Sum256(raw)
        for _,row:=range matrix.rows{
            home,tmp,cwd:=t.TempDir(),t.TempDir(),t.TempDir()
            ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second)
            cmd:=exec.CommandContext(ctx,binary,row.args...);cmd.Args[0]=matrix.argv0;cmd.Dir=cwd
            cmd.Env=[]string{"PATH="+runtimePath,"HOME="+home,"TMPDIR="+tmp,"LANG=C.UTF-8","TZ=UTC"}
            var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
            err:=cmd.Run();timedOut:=ctx.Err()!=nil;cancel()
            status:=0
            if e,ok:=err.(*exec.ExitError);ok{status=e.ExitCode()}else if err!=nil{status=-1}
            observed:=argvObservation{status,stdout.String(),stderr.String()}
            out=append(out,observed)
            if timedOut||status!=row.status||observed.stdout!=row.stdout||observed.stderr!=row.stderr{
                t.Fatalf("actual ordinary argv matrix %s %s differs: status %d/%d stdout %q/%q stderr %q/%q",binary,row.name,status,row.status,observed.stdout,row.stdout,observed.stderr,row.stderr)
            }
            for _,dir:=range []string{home,tmp,cwd,runtimePath}{
                remaining,err:=os.ReadDir(dir);if err!=nil||len(remaining)!=0{t.Fatal("unexpected ordinary argv matrix directory output",err)}
            }
            later,err:=os.ReadFile(binary);if err!=nil||sha256.Sum256(later)!=digest{t.Fatal("changed actual ordinary argv matrix binary",err)}
        }
        return out
    }
    var nativeOut,nativeErr []byte
    var nativeMatrix []argvObservation
    var nativeFileMatrix []typedIRRetainedFileObservation
    if archive.ordinaryFileMatrix!=nil{
        nativeFileMatrix=typedIRRunRetainedFileMatrix(t,native,runtimePath,archive.ordinaryFileMatrix)
    }else if archive.ordinaryArgvMatrix!=nil{
        nativeMatrix=runMatrix(native)
    }else{
        nativeOut,nativeErr=run(native)
        if !bytes.Equal(nativeOut,[]byte(expectedStdout))||bytes.Count(nativeErr,[]byte{'\n'})!=rows{t.Fatalf("unexpected observed native streams: %q / %q",nativeOut,nativeErr)}
        if exactStderr!=nil&&!bytes.Equal(nativeErr,[]byte(*exactStderr)){t.Fatalf("different exact observed native stderr: %q",nativeErr)}
    }
    if !fatal&&(!sourceFirst||archive.ordinaryFileMatrix!=nil){translate()}
    if archive.ordinaryFileMatrix!=nil{archive.verifyEmission(t,generated)}
    manifest:=filepath.Join(generated,"Cargo.toml")
    generatedMain:=filepath.Join(generated,"src","go","main.rs")
    if archiveFactory!=nil{generatedMain=filepath.Join(generated,archive.mainRust)}
    for _,file:=range []string{manifest,filepath.Join(generated,"Cargo.lock"),generatedMain}{
        if info,err:=os.Lstat(file);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing generated regular file",file,err)}
    }
    // Cargo discovers configuration from its working directory and
    // ancestors, not --manifest-path. Build in the fresh generated crate,
    // with an empty test-local Cargo home and no inherited build settings.
    // Refuse unexpected configuration on the local temporary path.
    for dir:=generated;;dir=filepath.Dir(dir){
        for _,name:=range []string{"config","config.toml"}{
            path:=filepath.Join(dir,".cargo",name)
            if _,err:=os.Lstat(path);!os.IsNotExist(err){t.Fatal("unexpected external Cargo configuration",path,err)}
        }
        if filepath.Dir(dir)==dir{break}
    }
    // An inherited target would make the default build's artifact path
    // differ. Prove the child uses the explicit environment instead.
    t.Setenv("CARGO_BUILD_TARGET","rusty-gopher-intentionally-invalid-test-target")
    for _,mode:=range []string{"debug","release"}{
        target:=filepath.Join(root,"target-"+mode)
        args:=[]string{"build","--manifest-path",manifest,"--target-dir",target,"--locked","--offline","--message-format=json"}
        if mode=="release"{args=append(args,"--release")}
        cmd:=exec.Command(cargo,args...)
        cmd.Dir=generated
        cmd.Env=[]string{
            "PATH="+buildPath,"RUSTC="+rustc,"CARGO_HOME="+cargoHome,
            "HOME="+isolatedHome,"TMPDIR="+isolatedTmp,"LC_ALL=C","LANG=C",
        }
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        if err:=cmd.Run();err!=nil{t.Fatalf("actual generated %s Rust build: %v\n%s\n%s",mode,err,stderr.Bytes(),stdout.Bytes())}
        // Select the actual Cargo binary from its manifest/profile receipt
        // and check the linked emitted Go-file counterpart in dep-info.
        candidates:=map[string]bool{}
        sdkArtifacts,sdkFinished:=0,0
        scanner:=bufio.NewScanner(bytes.NewReader(stdout.Bytes()))
        scanner.Buffer(make([]byte,4096),4<<20)
        for scanner.Scan(){
            var row struct{
                Reason string `json:"reason"`
                Manifest string `json:"manifest_path"`
                Executable string `json:"executable"`
                Target struct{Kind []string `json:"kind"`;Source string `json:"src_path"`} `json:"target"`
                Fresh *bool `json:"fresh"`
                Success *bool `json:"success"`
                Profile struct{Opt string `json:"opt_level"`;DebugAssertions *bool `json:"debug_assertions"`} `json:"profile"`
            }
            if err:=json.Unmarshal(scanner.Bytes(),&row);err!=nil{t.Fatal(err)}
            if strictLinked&&row.Reason=="build-finished"{
                if row.Success==nil||!*row.Success{t.Fatal("actual SDK linked Cargo build-finished unsuccessful")}
                sdkFinished++
            }
            if row.Reason!="compiler-artifact"||row.Executable==""{continue}
            isBinary:=false;for _,kind:=range row.Target.Kind{if kind=="bin"{isBinary=true}}
            if !isBinary{continue}
            if strictLinked{
                opt:="0";if mode=="release"{opt="3"}
                if len(row.Target.Kind)!=1||row.Target.Source!=filepath.Join(generated,"src/main.rs")||row.Fresh==nil||*row.Fresh||row.Profile.Opt!=opt||row.Profile.DebugAssertions==nil||*row.Profile.DebugAssertions!=(mode=="debug"){t.Fatal("different fresh actual SDK Cargo artifact/profile",row)}
                sdkArtifacts++
            }
            if row.Manifest!=manifest||!filepath.IsAbs(row.Executable)||filepath.Dir(row.Executable)!=filepath.Join(target,mode){t.Fatal("different actual binary manifest/profile",row)}
            if actual,err:=filepath.EvalSymlinks(row.Executable);err!=nil||actual!=row.Executable{t.Fatal("different actual emitted executable",row.Executable,err)}
            candidates[row.Executable]=true
        }
        if err:=scanner.Err();err!=nil{t.Fatal(err)}
        if len(candidates)!=1{t.Fatalf("expected one actual emitted %s binary: %v",mode,candidates)}
        if strictLinked&&(sdkArtifacts!=1||sdkFinished!=1){t.Fatal("different actual SDK Cargo event census",sdkArtifacts,sdkFinished)}
        for binary:=range candidates{
            dep:=binary+".d"
            if info,err:=os.Lstat(dep);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual emitted dep-info",dep,err)}
            data,err:=os.ReadFile(dep);if err!=nil{t.Fatal(err)}
            hasMain,err:=typedIRBitsDepInfoHasMain(data,generated,binary,generatedMain)
            if err!=nil||!hasMain{t.Fatal("actual Cargo binary dep-info lacks exact emitted Go counterpart",dep,err)}
            if archiveFactory!=nil{
                selected,err:=typedIRBitsDepInfoSelectedPrerequisites(data,generated,binary)
                if err!=nil{t.Fatal("actual archive selected binary dep-info",err)}
                if strictLinked{
                    typedIRSDKSourceSpecExactLinkedPrerequisites(t,generated,selected)
                    typedIRSDKSourceSpecNoGoELF(t,need("readelf"),binary)
                }
                for _,rel:=range archive.linkedRust{
                    want:=filepath.Join(generated,rel)
                    count:=0
                    for _,actual:=range selected{if actual==want{count++}}
                    if count!=1{t.Fatalf("actual %s Cargo binary lacks unique archived counterpart %s: %d",mode,rel,count)}
                    if info,err:=os.Lstat(want);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing regular archived counterpart",want,err)}
                }
            }
            if archive.ordinaryFileMatrix!=nil{
                got:=typedIRRunRetainedFileMatrix(t,binary,runtimePath,archive.ordinaryFileMatrix)
                if !reflect.DeepEqual(got,nativeFileMatrix){t.Fatalf("actual %s Rust retained File matrix differs from fresh native Go",mode)}
                typedIRRetainedFileRejectPipe(t,binary,runtimePath)
                later,e:=os.ReadFile(dep);if e!=nil||!bytes.Equal(later,data){t.Fatal("changed actual retained File matrix dep-info",e)}
            }else if archive.ordinaryArgvMatrix!=nil{
                got:=runMatrix(binary)
                if !reflect.DeepEqual(got,nativeMatrix){t.Fatalf("actual %s Rust ordinary argv matrix differs from fresh native Go",mode)}
                later,err:=os.ReadFile(dep);if err!=nil||!bytes.Equal(later,data){t.Fatal("changed actual ordinary argv matrix dep-info",err)}
            }else{
                out,errStream:=run(binary)
                if !bytes.Equal(out,nativeOut)||!bytes.Equal(errStream,nativeErr){
                    t.Fatalf("actual %s Rust differs from Go; stdout %q vs %q; stderr %q vs %q",mode,out,nativeOut,errStream,nativeErr)
                }
            }
        }
    }
    if archiveFactory==nil{
        for name,want:=range map[string][]byte{"go.mod":mod,"main.go":mainSource}{
            got,err:=os.ReadFile(filepath.Join(fixture,name));if err!=nil||!bytes.Equal(got,want){t.Fatal("fresh fixture changed",name,err)}
        }
    }else{
        for path,want:=range archive.inputs{
            got,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(got,want){t.Fatal("fresh archive fixture changed",path,err)}
        }
        archive.verifyEmission(t,generated)
    }
    if archive.ordinaryFileMatrix!=nil{
        t.Logf("actual production CLI native/debug/release %d matching real file descriptor/status/stream rows; independent Rust unsupported pipe refusal, Go-free isolated Cargo/runtime and exact counterpart linkage",len(nativeFileMatrix))
    }else if archive.ordinaryArgvMatrix!=nil{
        t.Logf("actual production CLI native/debug/release %d matching argv/status/stream rows; Go-free isolated Cargo/runtime and exact generated counterpart linkage",len(nativeMatrix))
    }else{t.Logf("actual production CLI native/debug/release exit %d and %d matching fresh rows; Go-free isolated Cargo/runtime paths and exact generated counterpart linkage",expectedStatus,rows)}
}

// Parse Cargo's make-style dep-info, not a whitespace search over
// unrelated targets. Paths can contain escaped separators and continued
// lines; require the exact selected binary's own prerequisite rule.
func typedIRBitsDepInfoHasMain(raw []byte,generated,binary,main string)(bool,error){
    selected,err:=typedIRBitsDepInfoSelectedPrerequisites(raw,generated,binary)
    if err!=nil{return false,err}
    for _,path:=range selected{if path==main{return true,nil}}
    return false,nil
}
func typedIRBitsDepInfoSelectedPrerequisites(raw []byte,generated,binary string)([]string,error){
    var word strings.Builder
    targets,prerequisites:=[]string{},[]string{}
    dependencySide:=false
    matches:=0
    var selected []string
    flush:=func(){
        if word.Len()==0{return}
        value:=word.String();word.Reset()
        if dependencySide{prerequisites=append(prerequisites,value)}else{targets=append(targets,value)}
    }
    normalize:=func(name string)string{
        if !filepath.IsAbs(name){name=filepath.Join(generated,name)}
        return filepath.Clean(name)
    }
    finish:=func()error{
        flush()
        if len(targets)!=0||len(prerequisites)!=0||dependencySide{
            if len(targets)==0||!dependencySide{return fmt.Errorf("malformed Cargo dep-info rule")}
            for _,target:=range targets{
                if normalize(target)!=binary{continue}
                matches++
                for _,prerequisite:=range prerequisites{selected=append(selected,normalize(prerequisite))}
            }
        }
        targets,prerequisites=nil,nil
        dependencySide=false
        return nil
    }
    for n:=0;n<len(raw);n++{
        switch raw[n]{
        case '\\':
            if n+1>=len(raw){return nil,fmt.Errorf("trailing Cargo dep-info escape")}
            n++
            if raw[n]=='\n'{flush();continue} // make continuation is a separator
            if raw[n]=='\r'&&n+1<len(raw)&&raw[n+1]=='\n'{n++;flush();continue}
            word.WriteByte(raw[n])
        case '#':
            // A literal filename # is escaped; a bare # starts a
            // Makefile comment (including Cargo's env-dep metadata).
            for n+1<len(raw)&&raw[n+1]!='\n'{n++}
        case 0x24: // Makefile literal dollar must be doubled.
            if n+1>=len(raw)||raw[n+1]!=0x24{return nil,fmt.Errorf("unescaped variable in Cargo dep-info")}
            n++;word.WriteByte(0x24)
        case ' ', '\t', '\r':flush()
        case ':':
            if !dependencySide{flush();dependencySide=true}else{word.WriteByte(':')}
        case '\n':
            if err:=finish();err!=nil{return nil,err}
        default:word.WriteByte(raw[n])
        }
    }
    if err:=finish();err!=nil{return nil,err}
    if matches!=1{return nil,fmt.Errorf("expected one selected executable dep-info rule, found %d",matches)}
    return selected,nil
}

func TestTypedIRBitsDepInfoSelectedRule(t *testing.T){
    generated:="/tmp/bit parity/generated"
    binary:="/tmp/bit parity/target/debug/program"
    main:=generated+"/src/go/main.rs"
    target:="/tmp/bit\\ parity/target/debug/program"
    prerequisite:="/tmp/bit\\ parity/generated/src/go/main.rs"
    good:=target+": other.rs \\\n "+prerequisite+"\n# env-dep:VALUE=x\n"
    if ok,err:=typedIRBitsDepInfoHasMain([]byte(good),generated,binary,main);err!=nil||!ok{t.Fatal("escaped exact prerequisite refused",err)}
    unrelated:=target+": other.rs\n/tmp/elsewhere: "+prerequisite+"\n"
    if ok,err:=typedIRBitsDepInfoHasMain([]byte(unrelated),generated,binary,main);err!=nil||ok{t.Fatal("unrelated prerequisite admitted",err)}
    if _,err:=typedIRBitsDepInfoHasMain([]byte(target+": other.rs\n"+good),generated,binary,main);err==nil{t.Fatal("duplicate selected target admitted")}
}
