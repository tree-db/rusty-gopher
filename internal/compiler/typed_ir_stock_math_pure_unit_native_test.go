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

func TestTypedIRMathPureOriginalUnitProductionParity(t *testing.T){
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
    source:=map[string]string{
        "go.mod":"module example.invalid/mathunit\n\ngo 1.23\n",
        "mathunit.go":"package mathunit\nimport \"math\"\nfunc Magnitude(v float64) float64{return math.Abs(v)}\n",
        "mathunit_test.go":typedIRMathUnitOrdinarySame,
        "abs_test.go":typedIRMathUnitOrdinaryExternal,
    }
    for name,data:=range source{if err=os.WriteFile(filepath.Join(fixture,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
    requireUnchanged:=func(){
        t.Helper()
        entries,err:=os.ReadDir(fixture);if err!=nil||len(entries)!=len(source){t.Fatal("changed fresh unit source roster",err)}
        for name,want:=range source{
            raw,err:=os.ReadFile(filepath.Join(fixture,name));if err!=nil||string(raw)!=want{t.Fatal("changed original unit input",name,err)}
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
        if status:=runTypedIR(fixture,".",generated,"none","","unit");status!=0{t.Fatal("actual ordinary math unit translation",status)}
    }()
    requireUnchanged()
    readJSON:=func(path string,dst any){
        t.Helper()
        data,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
        if err=json.Unmarshal(data,dst);err!=nil{t.Fatal(path,err)}
    }
    var ir struct{Backend string;LegacyFallback *bool `json:"legacy_fallback"`;Roots int `json:"original_test_roots"`;Files int;Functions int}
    readJSON(filepath.Join(generated,"go2rust-typed-ir.json"),&ir)
    if ir.Backend!="typed-ir"||ir.LegacyFallback==nil||*ir.LegacyFallback||ir.Roots!=2||ir.Files!=3||ir.Functions<3{t.Fatal("different actual original unit IR receipt",ir)}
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
    type testRoot struct{Name,Package,Go string;Symbol uint32}
    var roots struct{Schema string;Roots []testRoot}
    readJSON(filepath.Join(generated,"go2rust-original-test-roots.json"),&roots)
    rootWant:=map[string]testRoot{
        "TestMathUnitScalar":{Name:"TestMathUnitScalar",Package:"example.invalid/mathunit",Go:"mathunit_test.go"},
        "TestMathUnitAbsBits":{Name:"TestMathUnitAbsBits",Package:"example.invalid/mathunit_test",Go:"abs_test.go"},
    }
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
    cmd:=exec.Command(goTool,"test","-json","-mod=readonly","-count=1","-parallel=1","-run","^Test",".")
    cmd.Dir=fixture
    var stdout,stderr bytes.Buffer
    cmd.Stdout=&stdout;cmd.Stderr=&stderr
    if err=cmd.Run();err!=nil||stderr.Len()!=0{t.Fatalf("actual native original unit failure: %v / %s / %s",err,stdout.Bytes(),stderr.Bytes())}
    type event struct{Name,Action string}
    var nativeEvents []event
    scan:=bufio.NewScanner(bytes.NewReader(stdout.Bytes()))
    for scan.Scan(){
        var row struct{Action,Package,Test string}
        if err=json.Unmarshal(scan.Bytes(),&row);err!=nil{t.Fatal(err)}
        if row.Test==""{continue}
        if row.Package!="example.invalid/mathunit"{t.Fatal("unknown actual native test package",row)}
        switch row.Action{
        case "run","pass":if !seenRoots[row.Test]{t.Fatal("unknown actual native root",row)};nativeEvents=append(nativeEvents,event{row.Test,row.Action})
        case "output":
        default:t.Fatal("nonpassing native root event",row)
        }
    }
    if err=scan.Err();err!=nil{t.Fatal(err)}
    if len(nativeEvents)!=2*len(roots.Roots){t.Fatal("different actual native root timeline",nativeEvents)}
    for i,r:=range roots.Roots{
        if nativeEvents[2*i]!=(event{r.Name,"run"})||nativeEvents[2*i+1]!=(event{r.Name,"pass"}){t.Fatal("actual native root order differs",nativeEvents)}
    }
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
        if err!=nil||stdout.Len()!=0||stderr.Len()!=0{t.Fatalf("actual %s original unit run failure: %v / %s / %s",mode,err,stdout.Bytes(),stderr.Bytes())}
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
            if r.Symbol!=want.Symbol||r.Declared!=hx(want.Name)||r.Package!=hx(want.Package)||r.Source!=hx(want.Go)||
                r.Report.Name!=hx(want.Name)||r.Report.Failed==nil||*r.Report.Failed||r.Report.Skipped==nil||*r.Report.Skipped||r.Report.Finished==nil||!*r.Report.Finished||
                len(r.Report.Logs)!=0||len(r.Report.Children)!=0{t.Fatal("actual Rust original test root mismatch",mode,r)}
        }
        for n,e:=range result.Events{if e.Name!=hx(nativeEvents[n].Name)||e.Action!=nativeEvents[n].Action{t.Fatal("actual original Test timeline differs",mode,e,nativeEvents[n])}}
        requireUnchanged()
    }
    t.Log("actual original math unit source admission, two unchanged Go test roots, both native and Go-free Rust debug/release all passed with 21 checked math APIs and exact Abs bit assertions")
}
