package compiler

import (
    "bufio"
    "bytes"
    "context"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
    "time"
)

// A fresh ordinary original-unit module, with independent explicit result
// assertions. Neither the test names nor its source select a provider.
const typedIRMathUnitOrdinarySame = `package mathunit
import (
    m "math"
    "testing"
)
func TestMathUnitScalar(t *testing.T) {
    if m.Float64bits(m.Float64frombits(0x4020000000000000)) != 0x4020000000000000 { t.Error("float64 bits") }
    if m.Float32bits(m.Float32frombits(0x40800000)) != 0x40800000 { t.Error("float32 bits") }
    if !m.IsInf(m.Inf(1), 1) || !m.IsInf(m.Inf(-1), -1) || !m.IsNaN(m.NaN()) { t.Error("nonfinite classification") }
    if m.Abs(-3.25) != 3.25 || m.Copysign(2,-1) != -2 || !m.Signbit(m.Copysign(0,-1)) { t.Error("sign operations") }
    if m.Sqrt(16) != 4 || m.Round(-2.5) != -3 { t.Error("sqrt round") }
    if m.Float64bits(m.Nextafter(1,2)) != 0x3ff0000000000001 || m.Float32bits(m.Nextafter32(1,2)) != 0x3f800001 { t.Error("nextafter") }
    if m.Min(2,-1) != -1 || m.Max(2,-1) != 2 { t.Error("min max") }
    if m.Logb(8) != 3 || m.Ilogb(8) != 3 || m.Ldexp(1.5,4) != 24 || m.Mod(-7,3) != -1 { t.Error("exponent remainder") }
    m.Abs(-2)
}
`
const typedIRMathUnitOrdinaryExternal = `package mathunit_test
import (
    m "math"
    "testing"
    u "example.invalid/mathunit"
)
func TestMathUnitAbsBits(t *testing.T) {
    inputs := [12]uint64{0,0x8000000000000000,1,0x8000000000000001,0x400a000000000000,0xc00a000000000000,0x7ff0000000000000,0xfff0000000000000,0x7ff8000000000042,0xfff8000000000042,0x7ff0000000000011,0xfff0000000000011}
    wants := [12]uint64{0,0,1,1,0x400a000000000000,0x400a000000000000,0x7ff0000000000000,0x7ff0000000000000,0x7ff8000000000042,0x7ff8000000000042,0x7ff0000000000011,0x7ff0000000000011}
    for i,bits := range inputs {
        if got := m.Float64bits(u.Magnitude(m.Float64frombits(bits))); got != wants[i] { t.Error("exact Abs bits") }
    }
}
`

type typedIRMathUnitTestRoot struct{Name,Package,Go string;Symbol uint32}
// Optional TEST-only semantic failure oracle. The ordinary existing
// success fixture leaves this nil and retains its original strict path.
type typedIRMathUnitFailureLog struct {
    line, offset int
    logs []string // exact formatted Go bytes, each including its trailing LF
}
type typedIRMathUnitFixture struct{
    source map[string]string
    roots map[string]typedIRMathUnitTestRoot
    nativePackage string
    stockIter bool
    packageArg string // optional exact relative nested package; empty keeps original root route
    failureLogs map[string]typedIRMathUnitFailureLog // explicit expected original Test failures, never an admission effect
}
func TestTypedIRMathPureOriginalUnitProductionParity(t *testing.T){
    typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
        return typedIRMathUnitFixture{
            source:map[string]string{
                "go.mod":"module example.invalid/mathunit\n\ngo 1.23\n",
                "mathunit.go":"package mathunit\nimport \"math\"\nfunc Magnitude(v float64) float64{return math.Abs(v)}\n",
                "mathunit_test.go":typedIRMathUnitOrdinarySame,
                "abs_test.go":typedIRMathUnitOrdinaryExternal,
            },
            roots:map[string]typedIRMathUnitTestRoot{
                "TestMathUnitScalar":{Name:"TestMathUnitScalar",Package:"example.invalid/mathunit",Go:"mathunit_test.go"},
                "TestMathUnitAbsBits":{Name:"TestMathUnitAbsBits",Package:"example.invalid/mathunit_test",Go:"abs_test.go"},
            },
            nativePackage:"example.invalid/mathunit",
        }
    })
    t.Log("actual original math unit source admission, two unchanged Go test roots, native and Go-free Rust debug/release all passed with 21 checked math APIs and exact Abs bit assertions")
}

// Exact existing staged upstream VividCortex/ewma v1.2.0
// commit 487e8c9fe1e218b64696ee0219903a3a40d0dc2b, tree
// 9f50c838f2e9ed5c0f15a9e4e6ead8ceafdc8463. The repository's original
// MIT license attribution is unchanged; this test copies only the
// authenticated existing upstream input and does not rewrite it.
func TestTypedIRMathPureOriginalEWMAParity(t *testing.T){
    typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
        t.Helper()
        const pinnedSource="github.com/VividCortex/ewma v1.2.0 commit 487e8c9fe1e218b64696ee0219903a3a40d0dc2b (tree 9f50c838f2e9ed5c0f15a9e4e6ead8ceafdc8463).\nBoth original Go files, go.mod, README, and license verified byte for byte against Git objects.\n"
        const pinnedSums="20b35c2710418fe6bc48f805fe6425c095ebd06299ac61fc9107d9b51d7c11e6  go.mod\n9a6c3aa72d265f8f5fd6068d3de786741acb89edccf1c4011bc6a8b2ca64668c  LICENSE\nb1242215c38483355f332b6c6d5fc70fd64e211aeab0cdf10b883fcc2fb409ea  README.md\n14b5475045a3f47c3447f0ccd80caf65654ffbc8314974447b6ab9629dfdd1c7  ewma.go\n8b78dcea4d95100ebfd35726a51c61df618bf1f5e77bba1dd217a2bfcea784f8  ewma_test.go\n"
        pins:=map[string]string{
            "go.mod":"20b35c2710418fe6bc48f805fe6425c095ebd06299ac61fc9107d9b51d7c11e6",
            "LICENSE":"9a6c3aa72d265f8f5fd6068d3de786741acb89edccf1c4011bc6a8b2ca64668c",
            "README.md":"b1242215c38483355f332b6c6d5fc70fd64e211aeab0cdf10b883fcc2fb409ea",
            "ewma.go":"14b5475045a3f47c3447f0ccd80caf65654ffbc8314974447b6ab9629dfdd1c7",
            "ewma_test.go":"8b78dcea4d95100ebfd35726a51c61df618bf1f5e77bba1dd217a2bfcea784f8",
        }
        dir:=filepath.Join("..","..","upstream","go-ewma")
        entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=7{t.Fatal("different exact staged EWMA input roster",err)}
        source:=map[string]string{}
        for _,entry:=range entries{
            if !entry.Type().IsRegular(){t.Fatal("nonregular original EWMA staged input",entry.Name())}
            name:=entry.Name()
            raw,err:=os.ReadFile(filepath.Join(dir,name));if err!=nil{t.Fatal(err)}
            switch name{
            case "SOURCE":if string(raw)!=pinnedSource{t.Fatal("different original EWMA provenance")}
            case "PINNED_SOURCE_SHA256SUMS":if string(raw)!=pinnedSums{t.Fatal("different original EWMA source manifest")}
            default:pin,ok:=pins[name];if !ok||fmt.Sprintf("%x",sha256.Sum256(raw))!=pin{t.Fatal("different original EWMA source leaf",name)}
            }
            source[name]=string(raw)
        }
        roots:=map[string]typedIRMathUnitTestRoot{}
        for _,name:=range []string{"TestSimpleEWMA","TestVariableEWMA","TestVariableEWMA2","TestVariableEWMAWarmup","TestVariableEWMAWarmup2"}{
            roots[name]=typedIRMathUnitTestRoot{Name:name,Package:"github.com/VividCortex/ewma",Go:"ewma_test.go"}
        }
        return typedIRMathUnitFixture{source:source,roots:roots,nativePackage:"github.com/VividCortex/ewma",stockIter:true}
    })
    t.Log("actual unchanged original EWMA v1.2.0 five native Go and Go-free Rust debug/release unit roots passed")
}

func typedIRMathPureOriginalUnitParity(t *testing.T,makeFixture func(*testing.T)typedIRMathUnitFixture){
    t.Helper()
    typedIRMathPureTestProfile(t)
    for key,value:=range map[string]string{
        "CGO_ENABLED":"0","GOPROXY":"off","GOSUMDB":"off","GODEBUG":"","GOFIPS140":"off",
        "GOCACHEPROG":"","GOMAXPROCS":"2","GOTELEMETRY":"off","RUSTUP_TOOLCHAIN":"1.93.1",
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
    checked:=func(tool string,args ...string)string{
        t.Helper()
        raw,err:=exec.Command(tool,args...).CombinedOutput()
        if err!=nil{t.Fatalf("actual %s %v: %v: %s",tool,args,err,raw)}
        return strings.TrimSpace(string(raw))
    }
    goTool:=need("go")
    if got:=checked(goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64");got!="go1.26.3\nlinux\namd64\nv1"{t.Fatal("different checked Go profile",got)}
    rustup:=need("rustup")
    pinned:=false
    for _,line:=range strings.Split(checked(rustup,"toolchain","list"),"\n"){
        fields:=strings.Fields(line)
        if len(fields)>0&&fields[0]=="1.93.1-x86_64-unknown-linux-gnu"{pinned=true}
    }
    if !pinned{
        if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required pinned Rust 1.93.1 toolchain absent")}
        t.Skip("optional local pinned Rust 1.93.1 toolchain absent")
    }
    cargo,rustc:=checked(rustup,"which","cargo"),checked(rustup,"which","rustc")
    if !filepath.IsAbs(cargo)||!filepath.IsAbs(rustc)||!strings.HasPrefix(checked(rustc,"--version"),"rustc 1.93.1 "){t.Fatal("different checked Rust tool paths/profile")}
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical fresh unit fixture",err)}
    // Direct rustc dep-info is not Cargo's escaped root .d dialect.
    // Use canonical unambiguous paths for this actual unit test.
    if strings.ContainsAny(root," \t\r\n:$#\\"){t.Fatal("ambiguous fresh unit dep-info path",root)}
    fixture,generated:=filepath.Join(root,"source"),filepath.Join(root,"generated")
    tools,emptyPath:=filepath.Join(root,"rust-tools"),filepath.Join(root,"empty-path")
    cargoHome,home,tmp:=filepath.Join(root,"cargo-home"),filepath.Join(root,"home"),filepath.Join(root,"tmp")
    for _,d:=range []string{fixture,tools,emptyPath,cargoHome,home,tmp}{
        if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)}
    }
    for _,name:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
        if err=os.Symlink(need(name),filepath.Join(tools,name));err!=nil{t.Fatal(err)}
    }
    buildPath:=filepath.Dir(cargo)+string(os.PathListSeparator)+tools
    for _,d:=range append(filepath.SplitList(buildPath),emptyPath){
        if _,err=os.Stat(filepath.Join(d,"go"));!os.IsNotExist(err){t.Fatal("Go unexpectedly available on Rust PATH",d,err)}
    }
    original:=makeFixture(t)
    source,rootWant:=original.source,original.roots
    if source["go.mod"]==""||len(rootWant)==0||original.nativePackage==""{t.Fatal("incomplete actual original unit fixture")}
    failures:=original.failureLogs
    wantFailed:=len(failures)!=0
    for name,w:=range failures{
        root,ok:=rootWant[name];body,have:=source[root.Go]
        if !ok||!have||w.line<1||w.offset<0||w.offset>=len(body)||strings.Count(body[:w.offset],"\n")+1!=w.line||len(w.logs)==0{
            t.Fatal("different explicit test-only failure log source oracle",name)
        }
        for _,log:=range w.logs{if !strings.HasSuffix(log,"\n")||strings.Count(log,"\n")!=1{t.Fatal("failure oracle requires exact single-line log bytes",name)}}
    }
    expectedAction:=func(name string)string{if _,ok:=failures[name];ok{return "fail"};return "pass"}
    exactRunExit:=func(e error)bool{
        if !wantFailed{return e==nil}
        code,ok:=e.(*exec.ExitError)
        return ok&&code.ExitCode()==1
    }
    packageArg:=original.packageArg
    if packageArg==""{packageArg="."}
    expectedGoFiles:=0
    var requireUnchanged func()
    if original.packageArg!=""{
        var check func()error
        expectedGoFiles,check,err=typedIRNestedUnitWrite(fixture,packageArg,source)
        if err!=nil||check==nil{t.Fatal("different actual nested unit fixture",err)}
        requireUnchanged=func(){t.Helper();if err:=check();err!=nil{t.Fatal(err)}}
    }else{
        for name:=range source{
            if filepath.Base(name)!=name||name=="."||name==".."{t.Fatal("different original unit file path",name)}
            if strings.HasSuffix(name,".go"){expectedGoFiles++}
        }
        for name,data:=range source{if err=os.WriteFile(filepath.Join(fixture,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
        requireUnchanged=func(){
            t.Helper()
            entries,err:=os.ReadDir(fixture);if err!=nil||len(entries)!=len(source){t.Fatal("changed fresh unit source roster",err)}
            for name,want:=range source{
                raw,err:=os.ReadFile(filepath.Join(fixture,name));if err!=nil||string(raw)!=want{t.Fatal("changed original unit input",name,err)}
            }
        }
    }
    // Actual source admission first, before any native test is executed.
    func(){
        defer func(){
            if recovered:=recover();recovered!=nil{
                if reject,ok:=recovered.(Reject);ok{t.Fatalf("actual ordinary math unit source refusal: code=%q path=%q line=%d column=%d detail=%q",reject.Code,reject.Path,reject.Line,reject.Column,reject.Detail)}
                panic(recovered)
            }
        }()
        if status:=runTypedIR(fixture,packageArg,generated,"none","","unit");status!=0{t.Fatal("actual ordinary math unit translation",status)}
    }()
    requireUnchanged()
    readJSON:=func(path string,dst any){
        t.Helper()
        data,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
        if err=json.Unmarshal(data,dst);err!=nil{t.Fatal(path,err)}
    }
    var ir struct{Backend string;LegacyFallback *bool `json:"legacy_fallback"`;Roots int `json:"original_test_roots"`;Files int;Functions int}
    readJSON(filepath.Join(generated,"go2rust-typed-ir.json"),&ir)
    if ir.Backend!="typed-ir"||ir.LegacyFallback==nil||*ir.LegacyFallback||ir.Roots!=len(rootWant)||ir.Files!=expectedGoFiles||ir.Functions<3||ir.Functions<len(rootWant){t.Fatal("different actual original unit IR receipt",ir)}
    var manifest struct{Files []struct{Go,Rust,SHA256 string}}
    readJSON(filepath.Join(generated,"go2rust-manifest.json"),&manifest)
    if len(manifest.Files)!=ir.Files{t.Fatal("missing original unit counterpart roster")}
    linked:=map[string]bool{}
    goFiles:=map[string]bool{}
    for _,f:=range manifest.Files{
        want,ok:=source[f.Go]
        path:=filepath.Join(generated,f.Rust)
        if !ok||!strings.HasSuffix(f.Go,".go")||goFiles[f.Go]||linked[path]||
            !strings.HasPrefix(path,generated+string(os.PathSeparator))||fmt.Sprintf("%x",sha256.Sum256([]byte(want)))!=f.SHA256{
            t.Fatal("different actual counterpart source",f)
        }
        info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing physical counterpart",path,err)}
        linked[path]=true;goFiles[f.Go]=true
    }
    var roots struct{Schema string;Roots []typedIRMathUnitTestRoot}
    readJSON(filepath.Join(generated,"go2rust-original-test-roots.json"),&roots)
    if roots.Schema!="go2rust-original-test-roots/v1"||len(roots.Roots)!=len(rootWant){t.Fatal("different actual original Test roots",roots)}
    seenRoots:=map[string]bool{}
    symbols:=map[uint32]bool{}
    for _,r:=range roots.Roots{
        want,ok:=rootWant[r.Name]
        if !ok||seenRoots[r.Name]||r.Go!=want.Go||r.Package!=want.Package||r.Symbol==0||symbols[r.Symbol]{
            t.Fatal("unjoined actual original Go root",r)
        }
        seenRoots[r.Name]=true;symbols[r.Symbol]=true
    }
    harness:=filepath.Join(generated,"src","go_test_main.rs")
    for _,name:=range []string{"go_test_main.rs","go_testing.rs","go_test_report.rs","go_exit.rs"}{
        path:=filepath.Join(generated,"src",name);info,err:=os.Lstat(path)
        if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual unit runtime source",path,err)}
        linked[path]=true
    }
    wantProfile,err:=typedIRTestingProfile("go1.26.3",runtime.GOROOT())
    actualProfile,readErr:=os.ReadFile(filepath.Join(generated,"go2rust-testing-profile.json"))
    if err!=nil||readErr!=nil||!bytes.Equal(wantProfile,actualProfile){t.Fatal("different actual original stock testing source receipt",err,readErr)}
    if original.stockIter{linked[typedIRMathUnitOriginalIterStartup(t,generated,harness,original.nativePackage)]=true}
    cmd:=exec.Command(goTool,"test","-json","-mod=readonly","-count=1","-parallel=1","-run","^Test",packageArg)
    cmd.Dir=fixture
    var stdout,stderr bytes.Buffer
    cmd.Stdout=&stdout;cmd.Stderr=&stderr
    if err=cmd.Run();!exactRunExit(err)||stderr.Len()!=0{t.Fatalf("actual native original unit status mismatch: %v / %s / %s",err,stdout.Bytes(),stderr.Bytes())}
    type event struct{Name,Action string}
    var nativeEvents []event
    nativeLogs:=map[string][]string{}
    nativeEnds:=map[string]int{}
    nativeStarts:=map[string]int{}
    packageFailures:=0
    scan:=bufio.NewScanner(bytes.NewReader(stdout.Bytes()))
    for scan.Scan(){
        var row struct{Action,Package,Test,Output string}
        if err=json.Unmarshal(scan.Bytes(),&row);err!=nil{t.Fatal(err)}
        if row.Test==""{
            if wantFailed&&row.Action=="fail"{
                if row.Package!=original.nativePackage{t.Fatal("different actual native package failure",row)}
                packageFailures++
            }
            continue
        }
        if row.Package!=original.nativePackage{t.Fatal("unknown actual native test package",row)}
        switch row.Action{
        case "run","pass","fail":
            if !seenRoots[row.Test]||row.Action!="run"&&row.Action!=expectedAction(row.Test){t.Fatal("different actual native root action",row)}
            nativeEvents=append(nativeEvents,event{row.Test,row.Action})
        case "output":
            if !wantFailed{continue} // keep existing positive-only native output policy exactly
            if !seenRoots[row.Test]{t.Fatal("unknown actual native output root",row)}
            if row.Output=="=== RUN   "+row.Test+"\n"{nativeStarts[row.Test]++;continue}
            ending:="--- "+strings.ToUpper(expectedAction(row.Test))+": "+row.Test+" ("
            if strings.HasPrefix(row.Output,ending)&&strings.HasSuffix(row.Output,"s)\n"){
                // Only control the actual summary envelope; duration is
                // orthogonal, never a measured equivalence.
                duration:=strings.TrimSuffix(strings.TrimPrefix(row.Output,ending),"s)\n")
                if duration==""||strings.IndexFunc(duration,func(r rune)bool{return !(r>='0'&&r<='9'||r=='.')})>=0{
                    t.Fatal("different actual native completion output",row)
                }
                nativeEnds[row.Test]++;continue
            }
            want,isFailure:=failures[row.Test]
            prefix:=fmt.Sprintf("    %s:%d: ",filepath.Base(rootWant[row.Test].Go),want.line)
            if !isFailure||!strings.HasPrefix(row.Output,prefix){t.Fatal("unexpected actual native root log",row)}
            nativeLogs[row.Test]=append(nativeLogs[row.Test],strings.TrimPrefix(row.Output,prefix))
        default:t.Fatal("nonpassing native root event",row)
        }
    }
    if err=scan.Err();err!=nil{t.Fatal(err)}
    if len(nativeEvents)!=2*len(roots.Roots){t.Fatal("different actual native root timeline",nativeEvents)}
    for i,r:=range roots.Roots{
        if nativeEvents[2*i]!=(event{r.Name,"run"})||nativeEvents[2*i+1]!=(event{r.Name,expectedAction(r.Name)}){t.Fatal("actual native root order differs",nativeEvents)}
        if wantFailed{
            want:=failures[r.Name]
            got:=nativeLogs[r.Name]
            if nativeStarts[r.Name]!=1||nativeEnds[r.Name]!=1||len(got)!=len(want.logs){
                t.Fatal("different actual native failure/continuation log roster",r.Name,got)
            }
            for j,x:=range got{if x!=want.logs[j]{t.Fatalf("different exact native log %s %d: %q != %q",r.Name,j,x,want.logs[j])}}
        }
    }
    if wantFailed&&packageFailures!=1{t.Fatal("missing unique actual native package failure")}
    requireUnchanged()
    for dir:=generated;;dir=filepath.Dir(dir){
        for _,name:=range []string{"config","config.toml"}{
            if _,err=os.Lstat(filepath.Join(dir,".cargo",name));!os.IsNotExist(err){t.Fatal("unexpected ancestor Cargo configuration",dir,err)}
        }
        if filepath.Dir(dir)==dir{break}
    }
    for _,mode:=range []string{"debug","release"}{
        target:=filepath.Join(root,"target-"+mode)
        args:=[]string{"test","--no-run","--locked","--offline","--test","original_go","--message-format=json","--target-dir",target}
        if mode=="release"{args=append(args,"--release")}
        compile:=exec.Command(cargo,args...)
        compile.Dir=generated
        compile.Env=[]string{"PATH="+buildPath,"RUSTC="+rustc,"CARGO_HOME="+cargoHome,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
        stdout.Reset();stderr.Reset();compile.Stdout=&stdout;compile.Stderr=&stderr
        if err=compile.Run();err!=nil{t.Fatalf("actual %s original unit build: %v / %s / %s",mode,err,stdout.Bytes(),stderr.Bytes())}
        scan=bufio.NewScanner(bytes.NewReader(stdout.Bytes()));scan.Buffer(make([]byte,4096),4<<20)
        executable:="";finished:=0
        for scan.Scan(){
            var row struct{
                Reason string;Manifest string `json:"manifest_path"`;Executable string;Success *bool
                Target struct{Name string;Kind []string;Source string `json:"src_path"`}
            }
            if err=json.Unmarshal(scan.Bytes(),&row);err!=nil{t.Fatal(err)}
            if row.Reason=="build-finished"{if row.Success==nil||!*row.Success{t.Fatal("actual Cargo did not finish")};finished++;continue}
            if row.Reason!="compiler-artifact"||row.Target.Name!="original_go"||row.Executable==""{continue}
            if len(row.Target.Kind)!=1||row.Target.Kind[0]!="test"||row.Target.Source!=harness||row.Manifest!=filepath.Join(generated,"Cargo.toml")||
                !filepath.IsAbs(row.Executable)||filepath.Dir(row.Executable)!=filepath.Join(target,mode,"deps")||executable!=""{t.Fatal("different actual original unit artifact",row)}
            executable=row.Executable
        }
        if err=scan.Err();err!=nil{t.Fatal(err)}
        if executable==""||finished!=1{t.Fatal("missing actual original unit executable",mode)}
        if actual,err:=filepath.EvalSymlinks(executable);err!=nil||actual!=executable{t.Fatal("noncanonical actual unit executable",err)}
        dep:=executable+".d"
        raw,err:=os.ReadFile(dep);if err!=nil{t.Fatal("missing direct original unit dep-info",err)}
        paths,err:=typedIRBitsDepInfoSelectedPrerequisites(raw,generated,executable)
        if err!=nil{t.Fatal("different selected actual original unit dep-info",err)}
        counts:=map[string]int{};for _,path:=range paths{counts[path]++}
        for path:=range linked{if counts[path]!=1{t.Fatal("missing unique actual original unit linked source",mode,path,counts[path])}}
        report:=filepath.Join(root,mode+"-original-tests.json")
        ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second)
        run:=exec.CommandContext(ctx,executable)
        run.Dir=fixture
        run.Env=[]string{"PATH="+emptyPath,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C","GO2RUST_TEST_RECEIPT="+report}
        stdout.Reset();stderr.Reset();run.Stdout=&stdout;run.Stderr=&stderr
        err=run.Run();cancel()
        if !exactRunExit(err)||stdout.Len()!=0||stderr.Len()!=0{t.Fatalf("actual %s original unit status mismatch: %v / %s / %s",mode,err,stdout.Bytes(),stderr.Bytes())}
        var result struct{
            Schema string
            Roots []struct{
                Symbol uint32
                Declared string `json:"declared_name_hex"`
                Package string `json:"package_hex"`
                Source string `json:"source_hex"`
                Report struct{Name string `json:"name_hex"`;Failed,Skipped,Finished *bool;Logs,Children []json.RawMessage}
            }
            Events []struct{Name string `json:"name_hex"`;Action string}
        }
        readJSON(report,&result)
        hx:=func(s string)string{return hex.EncodeToString([]byte(s))}
        if result.Schema!="go2rust-generic-tests/v1"||len(result.Roots)!=len(roots.Roots)||len(result.Events)!=len(nativeEvents){t.Fatal("different actual original unit report",mode)}
        for n,r:=range result.Roots{
            want:=roots.Roots[n]
            expected,isFailure:=failures[want.Name]
            if r.Symbol!=want.Symbol||r.Declared!=hx(want.Name)||r.Package!=hx(want.Package)||r.Source!=hx(want.Go)||
                r.Report.Name!=hx(want.Name)||r.Report.Failed==nil||*r.Report.Failed!=isFailure||r.Report.Skipped==nil||*r.Report.Skipped||r.Report.Finished==nil||!*r.Report.Finished||
                len(r.Report.Logs)!=len(expected.logs)||len(r.Report.Children)!=0{t.Fatal("actual Rust original test root mismatch",mode,r)}
            // The positive-only helper still requires zero logs. Only
            // explicitly authored expected-failing roots can reach this.
            var file uint32
            for j,raw:=range r.Report.Logs{
                var entry struct{Symbol,File uint32;Offset int;Text string `json:"text_hex"`}
                if err=json.Unmarshal(raw,&entry);err!=nil||entry.Symbol!=r.Symbol||entry.File==0||entry.Offset!=expected.offset||entry.Text!=hx(expected.logs[j]){
                    t.Fatal("different exact Rust semantic error log/site",mode,want.Name,j,entry,err)
                }
                if j==0{
                    file=entry.File
                    // The actual linked Go counterpart must contain the
                    // one source-attributed call-site marker read in the
                    // receipt. Do not treat a matching log string alone
                    // as evidence that the selected root ran this site.
                    count:=0
                    marker:=fmt.Sprintf("crate::go_testing::Site { symbol: %d, file: %d, offset: %d }",entry.Symbol,file,entry.Offset)
                    for _,mapping:=range manifest.Files{if mapping.Go==want.Go{
                        emitted,readErr:=os.ReadFile(filepath.Join(generated,mapping.Rust))
                        if readErr!=nil{t.Fatal("missing actual linked Go counterpart for expected failure",readErr)}
                        count+=strings.Count(string(emitted),marker)
                    }}
                    if count!=1{t.Fatal("different actual emitted expected-failure site census",mode,want.Name,count)}
                }else if file!=entry.File{t.Fatal("different Rust failure source file across same site",mode,want.Name)}
            }
        }
        for n,e:=range result.Events{if e.Name!=hx(nativeEvents[n].Name)||e.Action!=nativeEvents[n].Action{t.Fatal("actual original Test timeline differs",mode,e,nativeEvents[n])}}
        requireUnchanged()
    }
    t.Logf("actual source-first original unit parity: %s %d native Go and Go-free Rust debug/release roots",original.nativePackage,len(roots.Roots))
}

// The actual original EWMA admission selected the ordinary iter
 // private initializer via its stock dependency graph. Reconstruct
 // the existing canonical startup module with the actual payload type
 // key, not a frozen whole generated layout, and prove the real
 // sequential Test executable links and invokes it once. This is
 // the same source and renderer contract as the independent
 // neutral-dual-local-resource-physical.py verifier, not a new grant.
func typedIRMathUnitOriginalIterStartup(t *testing.T,generated,harness,module string)string{
    t.Helper()
    var receipt struct{
        Package,PrivateVar,Initializer string
        PayloadType,InterfaceType,PrivateUseCount int
        DuePackages,SelectedProviderDependencies,Consumers,GoFiles,CompiledGoFiles,IgnoredGoFiles []string
        SourcePins,NonraceSourcePins map[string]string
        RuntimeBaseline,RuntimeBaselineSHA256 string
    }
    raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-stock-iter-init.json"));if err!=nil{t.Fatal(err)}
    var shape map[string]json.RawMessage
    if err=json.Unmarshal(raw,&shape);err!=nil||len(shape)!=16{t.Fatal("different actual original stock iter source receipt schema",err)}
    if err=json.Unmarshal(raw,&receipt);err!=nil{t.Fatal(err)}
    if receipt.Package!="iter"||receipt.PrivateVar!="goexitPanicValue"||receipt.Initializer!="new(int) boxed into any"||
        receipt.PayloadType<=0||receipt.InterfaceType<=0||receipt.PrivateUseCount!=6||
        len(receipt.DuePackages)!=1||receipt.DuePackages[0]!=module||
        receipt.SelectedProviderDependencies==nil||len(receipt.SelectedProviderDependencies)!=0||
        strings.Join(receipt.Consumers,"\x00")!="Pull\x00Pull2"||strings.Join(receipt.GoFiles,"\x00")!="iter.go"||
        strings.Join(receipt.CompiledGoFiles,"\x00")!="iter.go"||len(receipt.IgnoredGoFiles)!=1||receipt.IgnoredGoFiles[0]!=""||
        receipt.RuntimeBaseline!="runtime/proc.go"||receipt.RuntimeBaselineSHA256!="b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6"{
        t.Fatal("different actual original stock iter initialization scope",receipt)
    }
    pins:=map[string]string{"iter.go":"ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"}
    nonrace:=map[string]string{
        "doc.go":"4e6670414ce0c94fffd41e26536671f0122f8ac54bdfe65277de014a8d1fd4dd",
        "norace.go":"d195ef03f406d7a3e636709cccf6fc55e0fc99aa4a6a5291800364b4c308d828",
        "race.go":"f5244134310fc209a46a5fe4864029c896b9d10a3acca5e757bea5854c01ffc9",
    }
    require:=func(name,want string){
        b,err:=os.ReadFile(filepath.Join(runtime.GOROOT(),"src",name));if err!=nil||fmt.Sprintf("%x",sha256.Sum256(b))!=want{t.Fatal("different pinned iter SDK source",name,err)}
    }
    if len(receipt.SourcePins)!=len(pins)||len(receipt.NonraceSourcePins)!=len(nonrace){t.Fatal("different pinned iter SDK source roster")}
    for name,pin:=range pins{
        if receipt.SourcePins[name]!=pin{t.Fatal("different iter source pin",name)}
        require(filepath.Join("iter",name),pin)
    }
    for name,pin:=range nonrace{
        if receipt.NonraceSourcePins[name]!=pin{t.Fatal("different iter nonrace source pin",name)}
        require(filepath.Join("internal","race",name),pin)
    }
    require(receipt.RuntimeBaseline,receipt.RuntimeBaselineSHA256)
    const expectedModule=`// Actual selected iter private initializer: goexitPanicValue any = new(int).
// Sequential runtime: one retained private interface slot, no Pull/Pull2 provider.
thread_local! { static GOEXIT_PANIC_VALUE: std::cell::OnceCell<crate::go_interface::InterfaceValue> = const { std::cell::OnceCell::new() }; }
pub(crate) fn initialize() {
    let pointer = crate::go_memory::Ptr::new(0i64);
    let boxed = crate::go_interface::BoxBuilder::<crate::go_memory::Ptr<i64>>::new(crate::go_interface::TypeInfo { key: crate::go_interface::TypeKey(%d), name: "*int", comparable: true }, (pointer).clone(), &[]).comparable(|left: &crate::go_memory::Ptr<i64>, right: &crate::go_memory::Ptr<i64>| -> Result<bool, crate::go_interface::EqualityFault> { Ok::<bool,crate::go_interface::EqualityFault>((left).same(right)) }).key_validator(|key: &crate::go_memory::Ptr<i64>| -> Result<(), crate::go_interface::EqualityFault> { Ok::<(),crate::go_interface::EqualityFault>(()) }).finish();
    GOEXIT_PANIC_VALUE.with(|slot| assert!(slot.set(boxed).is_ok(), "duplicate iter private initialization"));
}
`
    path:=filepath.Join(generated,"src","go_iter_startup.rs")
    info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual physical iter startup source",err)}
    data,err:=os.ReadFile(path)
    if err!=nil||string(data)!=fmt.Sprintf(expectedModule,receipt.PayloadType){t.Fatal("different canonical rendered iter startup module",err)}
    main,err:=os.ReadFile(harness);if err!=nil{t.Fatal(err)}
    start:=[]byte("fn main() {\n    crate::go_iter_startup::initialize();\n")
    if bytes.Count(main,[]byte("mod go_iter_startup;\n"))!=1||bytes.Count(main,[]byte("crate::go_iter_startup::initialize();"))!=1||
        !bytes.Contains(main,start)||bytes.Index(main,start)>=bytes.Index(main,[]byte("let suite =")){
        t.Fatal("missing actual once-before-Tests iter startup invocation")
    }
    return path
}
