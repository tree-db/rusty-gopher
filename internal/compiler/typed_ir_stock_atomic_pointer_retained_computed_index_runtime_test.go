package compiler

import (
    "bytes"
    "context"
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

// Maintained native and generated Rust comparison for a distinct authored
// case. The historical computed-index fixture is not opened or executed.
// Use the same installed compiler profiles as ordinary first-party CI,
// with separate temporary source, native and generated build trees.
func TestTypedIRSequentialAtomicPointerRetainedComputedIndexRuntime(t *testing.T) {
    // The required Core driver rejects every skipped Go test. The
    // optional compiler-fast-feedback job provisions only Go and runs
    // the package directly; a missing Rust profile is not a compiler
    // regression there. No actual build or parity failure is skipped.
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64" {
        t.Skip("maintained retained receiver comparison profile unavailable")
    }
    unavailable:=func(detail string){
        t.Helper()
        t.Skip(detail)
    }
    run:=func(env []string,dir,bin string,args ...string)([]byte,[]byte){
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),180*time.Second)
        defer cancel()
        cmd:=exec.CommandContext(ctx,bin,args...)
        cmd.Dir,cmd.Env=dir,env
        var stdout,stderr bytes.Buffer
        cmd.Stdout,cmd.Stderr=&stdout,&stderr
        err:=cmd.Run()
        if err!=nil||ctx.Err()!=nil{
            t.Fatalf("maintained retained receiver %s %v: %v (context %v)\nstdout=%s\nstderr=%s",filepath.Base(bin),args,err,ctx.Err(),stdout.Bytes(),stderr.Bytes())
        }
        return stdout.Bytes(),stderr.Bytes()
    }
    launcher,e:=exec.LookPath("rustc")
    if e!=nil{unavailable("maintained retained receiver comparison needs the ordinary Rust toolchain")}
    work,e:=filepath.EvalSymlinks(t.TempDir())
    if e!=nil||!filepath.IsAbs(work)||filepath.Clean(work)!=work{t.Fatal("canonical absolute temporary root",work,e)}
    profileOutput:=func(bin string,args ...string)[]byte{
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
        defer cancel()
        cmd:=exec.CommandContext(ctx,bin,args...)
        cmd.Dir,cmd.Env=work,os.Environ()
        raw,e:=cmd.Output()
        if e!=nil||ctx.Err()!=nil{unavailable("maintained retained receiver comparison: installed Rust profile unavailable")}
        return raw
    }
    raw:=profileOutput(launcher,"--print","sysroot")
    sysroot:=strings.TrimSpace(string(raw))
    if !filepath.IsAbs(sysroot){unavailable("maintained retained receiver comparison: absolute Rust toolchain sysroot unavailable")}
    rustc,cargo:=filepath.Join(sysroot,"bin","rustc"),filepath.Join(sysroot,"bin","cargo")
    for _,exe:=range []string{rustc,cargo}{
        st,e:=os.Stat(exe);if e!=nil||!st.Mode().IsRegular(){unavailable("ordinary Rust toolchain executables unavailable")}
    }
    version:=profileOutput(rustc,"-vV")
    if !strings.Contains(string(version),"release: 1.93.1\n")||
        !strings.Contains(string(version),"host: x86_64-unknown-linux-gnu\n"){
        unavailable("maintained retained receiver comparison requires the existing pinned Rust profile")
    }
    cargoVersion:=profileOutput(cargo,"--version")
    if !strings.HasPrefix(string(cargoVersion),"cargo 1.93.1 "){unavailable("maintained retained receiver comparison requires the pinned Cargo profile")}
    source,generated,tools,empty,home,cache,cargoHome,tmp:=filepath.Join(work,"source"),filepath.Join(work,"generated"),
        filepath.Join(work,"tools"),filepath.Join(work,"empty"),filepath.Join(work,"home"),
        filepath.Join(work,"go-cache"),filepath.Join(work,"cargo-home"),filepath.Join(work,"tmp")
    for _,dir:=range []string{source,generated,tools,empty,home,cache,cargoHome,tmp}{
        if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}
    }
    // Cargo must not read a project or ancestor-specific configuration.
    for parent:=generated;;parent=filepath.Dir(parent){
        for _,name:=range []string{"config","config.toml"}{
            if _,e:=os.Lstat(filepath.Join(parent,".cargo",name));!os.IsNotExist(e){
                t.Fatal("unexpected ancestor Cargo configuration",parent,name,e)
            }
        }
        if filepath.Dir(parent)==parent{break}
    }
    unchanged:=func(root string,want map[string][]byte){
        t.Helper()
        seen:=map[string]bool{}
        err:=filepath.WalkDir(root,func(path string,entry os.DirEntry,e error)error{
            if e!=nil{return e}
            if entry.IsDir(){return nil}
            if !entry.Type().IsRegular(){t.Fatalf("unexpected nonregular case file %q",path)}
            name,e:=filepath.Rel(root,path)
            if e!=nil{return e}
            expected,ok:=want[name]
            data,e:=os.ReadFile(path)
            if e!=nil{return e}
            if !ok||!bytes.Equal(data,expected)||seen[name]{t.Fatalf("unexpected new or changed case file %q",name)}
            seen[name]=true
            return nil
        })
        if err!=nil||len(seen)!=len(want){t.Fatal("incomplete unchanged case file census",root,err)}
    }
    // Follow ordinary CI's curated linker-tool path; no Go tool or
    // application runtime command is present in either controlled PATH.
    for _,name:=range []string{"cc","gcc","as","ld","ar"}{
        location,e:=exec.LookPath(name)
        if e!=nil{
            if name=="cc"||name=="as"||name=="ld"{unavailable("ordinary system compiler/linker unavailable")}
            continue
        }
        if !filepath.IsAbs(location){t.Fatal("ordinary linker tool must resolve to an absolute path")}
        if e=os.Symlink(location,filepath.Join(tools,name));e!=nil{t.Fatal(e)}
    }
    created,e:=os.ReadDir(tools)
    if e!=nil{t.Fatal(e)}
    for _,entry:=range created{
        switch entry.Name(){case "cc","gcc","as","ld","ar":default:t.Fatal("unexpected Rust build tool")}
    }
    for _,dir:=range []string{tools,empty}{
        for _,name:=range []string{"go","cargo","rustc"}{
            if _,e:=os.Lstat(filepath.Join(dir,name));!os.IsNotExist(e){t.Fatal("unexpected compiler in controlled PATH",name,e)}
        }
    }
    input:=map[string][]byte{"go.mod":[]byte("module example.test/retainedcomputedindex\n\ngo 1.26.0\n"),"main.go":[]byte(typedIRRetainedComputedFreshSource)}
    if e=os.WriteFile(filepath.Join(source,"go.mod"),input["go.mod"],0600);e!=nil{t.Fatal(e)}
    if e=os.WriteFile(filepath.Join(source,"main.go"),input["main.go"],0600);e!=nil{t.Fatal(e)}
    p,_,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(source)
    if e!=nil||p==nil||q==nil{t.Fatal("actual maintained source check",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual maintained Rust emission",e)}
    for name,data:=range p.Compiler.files{
        if !filepath.IsLocal(name)||filepath.Clean(name)!=name{t.Fatal("unexpected generated relative path",name)}
        target:=filepath.Join(generated,name)
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,data,0600);e!=nil{t.Fatal(e)}
    }
    for _,name:=range []string{"Cargo.toml","Cargo.lock","src/main.rs","src/go/main.rs"}{
        st,e:=os.Stat(filepath.Join(generated,name))
        if e!=nil||!st.Mode().IsRegular(){t.Fatal("actual emitted crate missing expected file",name,e)}
    }
    unchanged(source,input)
    unchanged(generated,p.Compiler.files)
    rustBase:=[]string{"PATH="+tools,"HOME="+home,"TMPDIR="+tmp,"CARGO_HOME="+cargoHome,"RUSTC="+rustc,
        "RUSTDOC="+filepath.Join(sysroot,"bin","rustdoc"),"CARGO_NET_OFFLINE=true",
        "CARGO_BUILD_JOBS=1","CARGO_INCREMENTAL=0","CARGO_TERM_COLOR=never","LC_ALL=C","TZ=UTC"}
    binaries:=map[string]string{}
    for _,profile:=range []string{"debug","release"}{
        target:=filepath.Join(work,"target-"+profile)
        rustEnv:=append(append([]string{},rustBase...),"CARGO_TARGET_DIR="+target)
        args:=[]string{"build","--offline","--locked","--bins","--jobs","1","--message-format=json"}
        if profile=="release"{args=append(args,"--release")}
        rows,_:=run(rustEnv,generated,cargo,args...)
        count:=0
        for _,row:=range bytes.Split(rows,[]byte{10}){
            if len(row)==0{continue}
            var artifact struct{
                Reason string `json:"reason"`
                ManifestPath string `json:"manifest_path"`
                Target struct{Kind []string `json:"kind"`} `json:"target"`
                Executable string `json:"executable"`
                Fresh bool `json:"fresh"`
            }
            if e=json.Unmarshal(row,&artifact);e!=nil{t.Fatal("invalid ordinary Cargo output JSON",e)}
            if artifact.Reason!="compiler-artifact"||len(artifact.Target.Kind)!=1||
                artifact.Target.Kind[0]!="bin"||artifact.Executable==""{continue}
            if artifact.Fresh||artifact.ManifestPath!=filepath.Join(generated,"Cargo.toml")||
                filepath.Dir(artifact.Executable)!=filepath.Join(target,profile){
                t.Fatal("unexpected generated binary provenance",artifact)
            }
            st,e:=os.Stat(artifact.Executable)
            if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0100==0{t.Fatal("missing current linked Rust binary",e)}
            depPath:=artifact.Executable+".d"
            st,e=os.Lstat(depPath)
            if e!=nil||!st.Mode().IsRegular(){t.Fatal("missing current binary dependency rule",e)}
            dependencies,e:=os.ReadFile(depPath)
            if e!=nil{t.Fatal(e)}
            targetName,paths,e:=typedIRRetainedComputedDependencyRule(dependencies)
            if e!=nil||targetName!=artifact.Executable{t.Fatal("unexpected current exact linked-binary dependency rule",targetName,e)}
            linked:=map[string]bool{}
            for _,path:=range paths{
                if !filepath.IsAbs(path){path=filepath.Join(generated,path)}
                rel,e:=filepath.Rel(generated,filepath.Clean(path))
                if e!=nil||!filepath.IsLocal(rel){t.Fatal("unknown current linked dependency",path,e)}
                if _,ok:=p.Compiler.files[rel];!ok{t.Fatal("current linked dependency was not actually emitted",rel)}
                if linked[rel]{t.Fatal("duplicate current linked dependency",rel)}
                linked[rel]=true
            }
            if !linked["src/main.rs"]||!linked["src/go/main.rs"]{
                t.Fatal("current binary dependency rule lacks the actual emitted command body")
            }
            count++;binaries[profile]=artifact.Executable
        }
        if count!=1{t.Fatal("expected one current linked Rust executable",profile,count)}
        unchanged(generated,p.Compiler.files)
        unchanged(source,input)
    }
    // Only after real source emission and both fresh Rust links, build
    // and execute this new native Go program once.
    native:=filepath.Join(work,"native")
    goTool:=filepath.Join(runtime.GOROOT(),"bin","go")
    goEnv:=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"GOTMPDIR="+tmp,"GOCACHE="+cache,"GOROOT="+runtime.GOROOT(),
        "GOENV=off","GOWORK=off","GOTOOLCHAIN=local","GOOS=linux","GOARCH=amd64","GOAMD64=v1",
        "CGO_ENABLED=0","GOFLAGS=","GOEXPERIMENT=","GOPROXY=off","GOSUMDB=off","GOTELEMETRY=off","LC_ALL=C","TZ=UTC"}
    run(goEnv,source,goTool,"build","-trimpath","-buildvcs=false","-o",native,".")
    actualEnv:=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"GOTRACEBACK=none","LC_ALL=C","TZ=UTC"}
    want:=[]byte("retained true true true true\nsaved-swap true true true\n")
    stdout,stderr:=run(actualEnv,work,native)
    if len(stdout)!=0||!bytes.Equal(stderr,want){t.Fatalf("fresh Go retained receiver result mismatch: stdout=%q stderr=%q",stdout,stderr)}
    for _,profile:=range []string{"debug","release"}{
        actualOut,actualErr:=run(actualEnv,work,binaries[profile])
        if !bytes.Equal(actualOut,stdout)||!bytes.Equal(actualErr,stderr){
            t.Fatalf("%s generated Rust retained receiver differs: stdout=%q stderr=%q",profile,actualOut,actualErr)
        }
    }
    unchanged(source,input)
    unchanged(generated,p.Compiler.files)
}

// The final Cargo binary .d has one make-style rule. Decode ordinary
// escaped paths, not Make substitutions, comments or additional rules.
// This also supports temporary parent paths containing spaces.
func typedIRRetainedComputedDependencyRule(raw []byte)(string,[]string,error){
    if len(raw)==0||len(raw)>1<<20{return "",nil,fmt.Errorf("invalid dependency rule length")}
    var targets,deps []string
    word:=[]byte{}
    separator,ended:=false,false
    flush:=func(){
        if len(word)==0{return}
        if separator{deps=append(deps,string(word))}else{targets=append(targets,string(word))}
        word=word[:0]
    }
    for i:=0;i<len(raw);i++{
        ch:=raw[i]
        if ended{
            if ch!=' '&&ch!='\t'&&ch!='\n'{return "",nil,fmt.Errorf("additional dependency rule")}
            continue
        }
        switch ch{
        case '\\':
            i++
            if i==len(raw){return "",nil,fmt.Errorf("unterminated dependency path escape")}
            switch raw[i]{
            case '\n':flush()
            case ' ','\t','\\','#',':',0x24:word=append(word,raw[i])
            default:return "",nil,fmt.Errorf("unsupported dependency path escape")
            }
        case 0x24:
            i++
            if i==len(raw)||raw[i]!=0x24{return "",nil,fmt.Errorf("unsupported make expression")}
            word=append(word,0x24)
        case ' ','\t':
            flush()
        case ':':
            if separator{return "",nil,fmt.Errorf("unexpected unescaped dependency separator")}
            flush();separator=true
        case '\n':
            flush();ended=true
        case '#','\r',0:
            return "",nil,fmt.Errorf("unsupported unescaped dependency syntax")
        default:
            word=append(word,ch)
        }
    }
    flush()
    if !separator||len(targets)!=1||len(deps)==0{return "",nil,fmt.Errorf("expected exactly one target and nonempty dependency paths")}
    return targets[0],deps,nil
}

func TestTypedIRRetainedComputedDependencyRule(t *testing.T){
    raw:=[]byte("/tmp/a\\ b/bin: /tmp/a\\ b/go/main.rs /tmp/a\\#b/lib.rs \\\n /tmp/a\\:b/p\\\\q.rs ")
    raw=append(raw,0x24,0x24,'x','\n')
    target,paths,e:=typedIRRetainedComputedDependencyRule(raw)
    want:=[]string{"/tmp/a b/go/main.rs","/tmp/a#b/lib.rs","/tmp/a:b/p\\q.rs",string([]byte{0x24,'x'})}
    if e!=nil||target!="/tmp/a b/bin"||len(paths)!=len(want){t.Fatal("exact escaped dependency rule",target,paths,e)}
    for i:=range want{if paths[i]!=want[i]{t.Fatal("escaped dependency path mismatch",i,paths[i],want[i])}}
    for _,bad:=range [][]byte{
        []byte("a b: c\n"),[]byte("a: \n"),[]byte("a: b\nc: d\n"),
        []byte("a: b\\z\n"),[]byte("a: b#comment\n"),[]byte{'a',':',' ',0x24,'x','\n'},
    }{if _,_,e:=typedIRRetainedComputedDependencyRule(bad);e==nil{t.Fatal("unexpected admitted dependency syntax",string(bad))}}
}
