package compiler

import (
    "bufio"
    "bytes"
    "encoding/json"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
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

func TestTypedIRBitsProductionParity(t *testing.T){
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
    // Build from fresh inputs with no expectations supplied to either program.
    mod:=[]byte("module example.invalid/ordinary-bits-native\n\ngo 1.23\n")
    mainSource:=[]byte(typedIRBitsProductionProgram)
    for name,data:=range map[string][]byte{"go.mod":mod,"main.go":mainSource}{
        if err:=os.WriteFile(filepath.Join(fixture,name),data,0600);err!=nil{t.Fatal(err)}
    }
    native:=filepath.Join(root,"native")
    goBuild:=exec.Command(goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".")
    goBuild.Dir=fixture
    if out,err:=goBuild.CombinedOutput();err!=nil{t.Fatalf("actual fresh native build: %v: %s",err,out)}
    run:=func(binary string)([]byte,[]byte){
        t.Helper()
        cmd:=exec.Command(binary)
        cmd.Env=[]string{"PATH="+runtimePath,"HOME="+isolatedHome,"TMPDIR="+isolatedTmp,"LC_ALL=C","LANG=C"}
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        if err:=cmd.Run();err!=nil{t.Fatalf("actual %s exit: %v: %s",binary,err,stderr.Bytes())}
        return stdout.Bytes(),stderr.Bytes()
    }
    nativeOut,nativeErr:=run(native)
    if len(nativeOut)!=0||bytes.Count(nativeErr,[]byte{'\n'})!=16{t.Fatalf("unexpected observed native streams: %q / %q",nativeOut,nativeErr)}
    if status:=runTypedIR(fixture,".",generated,"none","","omit");status!=0{t.Fatalf("actual production typed-ir route returned %d",status)}
    manifest:=filepath.Join(generated,"Cargo.toml")
    generatedMain:=filepath.Join(generated,"src","go","main.rs")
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
        scanner:=bufio.NewScanner(bytes.NewReader(stdout.Bytes()))
        scanner.Buffer(make([]byte,4096),4<<20)
        for scanner.Scan(){
            var row struct{
                Reason string `json:"reason"`
                Manifest string `json:"manifest_path"`
                Executable string `json:"executable"`
                Target struct{Kind []string `json:"kind"`} `json:"target"`
            }
            if err:=json.Unmarshal(scanner.Bytes(),&row);err!=nil{t.Fatal(err)}
            if row.Reason!="compiler-artifact"||row.Executable==""{continue}
            isBinary:=false;for _,kind:=range row.Target.Kind{if kind=="bin"{isBinary=true}}
            if !isBinary{continue}
            if row.Manifest!=manifest||!filepath.IsAbs(row.Executable)||filepath.Dir(row.Executable)!=filepath.Join(target,mode){t.Fatal("different actual binary manifest/profile",row)}
            if actual,err:=filepath.EvalSymlinks(row.Executable);err!=nil||actual!=row.Executable{t.Fatal("different actual emitted executable",row.Executable,err)}
            candidates[row.Executable]=true
        }
        if err:=scanner.Err();err!=nil{t.Fatal(err)}
        if len(candidates)!=1{t.Fatalf("expected one actual emitted %s binary: %v",mode,candidates)}
        for binary:=range candidates{
            dep:=binary+".d"
            if info,err:=os.Lstat(dep);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual emitted dep-info",dep,err)}
            data,err:=os.ReadFile(dep);if err!=nil{t.Fatal(err)}
            hasMain:=false
            for _,word:=range strings.Fields(strings.ReplaceAll(string(data),"\\\n"," ")){
                if strings.HasSuffix(word,":"){continue}
                if !filepath.IsAbs(word){word=filepath.Join(generated,word)}
                if filepath.Clean(word)==generatedMain{hasMain=true}
            }
            if !hasMain{t.Fatal("actual Cargo binary dep-info lacks emitted Go counterpart",dep)}
            out,errStream:=run(binary)
            if !bytes.Equal(out,nativeOut)||!bytes.Equal(errStream,nativeErr){
                t.Fatalf("actual %s Rust differs from Go; stdout %q vs %q; stderr %q vs %q",mode,out,nativeOut,errStream,nativeErr)
            }
        }
    }
    for name,want:=range map[string][]byte{"go.mod":mod,"main.go":mainSource}{
        got,err:=os.ReadFile(filepath.Join(fixture,name));if err!=nil||!bytes.Equal(got,want){t.Fatal("fresh fixture changed",name,err)}
    }
    t.Log("actual production CLI native/debug/release exit 0 and 16 matching fresh rows; Go-free isolated Cargo/runtime paths and exact generated counterpart linkage")
}
