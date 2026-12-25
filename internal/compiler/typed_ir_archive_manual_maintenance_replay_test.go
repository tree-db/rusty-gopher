//go:build rg_ordinary_archive_replay

package compiler

import (
    "bytes"
    "context"
    "debug/buildinfo"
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

func TestTypedIRArchivedManualMaintenanceReplay(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Fatal("requires pinned ordinary archived maintenance Go SDK")
    }
    archiveTestProfile(t)
    cli,evidence:=os.Getenv("RG_ORDINARY_ARCHIVE_CLI"),os.Getenv("RG_ORDINARY_ARCHIVE_EVIDENCE")
    if !filepath.IsAbs(cli)||!filepath.IsAbs(evidence){t.Fatal("exact compiler and fresh evidence required")}
    canonical,err:=filepath.EvalSymlinks(cli);if err!=nil||canonical!=cli{t.Fatal("different actual compiler path")}
    info,err:=buildinfo.ReadFile(cli)
    if err!=nil||info.GoVersion!="go1.26.3"||info.Main.Path!="example.invalid/go2rust"{t.Fatalf("different actual compiler identity: %v",err)}
    gitField:=func(ref string)string{t.Helper();raw,e:=exec.Command("git","--no-replace-objects","rev-parse",ref).Output();if e!=nil{t.Fatal(e)};return strings.TrimSpace(string(raw))}
    commit,tree:=gitField("HEAD"),gitField("HEAD^{tree}")
    claims:=map[string]string{};for _,row:=range info.Settings{claims[row.Key]=row.Value}
    if claims["vcs"]!="git"||claims["vcs.revision"]!=commit||claims["vcs.modified"]!="false"||
        claims["GOOS"]!="linux"||claims["GOARCH"]!="amd64"||claims["GOAMD64"]!="v1"||claims["CGO_ENABLED"]!="0"{
        t.Fatal("compiler differs from exact clean qualification checkout")
    }
    if err=os.Mkdir(evidence,0700);err!=nil{t.Fatal(err)}
    read:=func(path string)[]byte{t.Helper();raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return raw}
    write:=func(name string,raw []byte){t.Helper();path:=filepath.Join(evidence,filepath.FromSlash(name));if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)};if e:=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}}
    write("identity.txt",[]byte(fmt.Sprintf("commit %s\ntree %s\ncompiler SHA256 %s\n",commit,tree,typedIRManualDigest(read(cli)))))
    work:=t.TempDir()
    run:=func(label,cwd string,env []string,want int,bin string,args ...string)([]byte,[]byte){
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
        cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
        var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
        started:=time.Now()
        err:=cmd.Run();status:=0
        if failed,ok:=err.(*exec.ExitError);ok{status=failed.ExitCode()}else if err!=nil{status=-1}
        raw,e:=json.MarshalIndent(struct{Argv []string;CWD string;Exit int;Nanoseconds int64;StdoutSHA256,StderrSHA256 string}{
            append([]string{bin},args...),cwd,status,time.Since(started).Nanoseconds(),typedIRManualDigest(stdout.Bytes()),typedIRManualDigest(stderr.Bytes())},"","  ");if e!=nil{t.Fatal(e)}
        write(label+".process.json",append(raw,'\n'));write(label+".stdout",stdout.Bytes());write(label+".stderr",stderr.Bytes())
        if ctx.Err()!=nil||status!=want{t.Fatalf("%s exit%d expected%d: %v %s",label,status,want,err,stderr.Bytes())}
        return stdout.Bytes(),stderr.Bytes()
    }
    rustc,err:=exec.LookPath("rustc");if err!=nil{t.Fatal(err)}
    root,_:=run("rust-sysroot",work,os.Environ(),0,rustc,"--print","sysroot")
    rustbin:=filepath.Join(strings.TrimSpace(string(root)),"bin")
    tools,home,empty:=filepath.Join(work,"rust-tools"),filepath.Join(work,"home"),filepath.Join(work,"empty")
    for _,d:=range []string{tools,home,empty}{if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)}}
    for _,name:=range []string{"cargo","rustc","rustdoc","cc","gcc","as","ar","ld"}{
        bin:=filepath.Join(rustbin,name)
        if name!="cargo"&&name!="rustc"&&name!="rustdoc"{bin,err=exec.LookPath(name);if err!=nil{t.Fatal(err)}}
        actual,err:=filepath.EvalSymlinks(bin);if err!=nil||!filepath.IsAbs(actual){t.Fatalf("missing exact Rust tool %s",name)}
        if err=os.Symlink(actual,filepath.Join(tools,name));err!=nil{t.Fatal(err)}
    }
    entries,err:=os.ReadDir(tools);if err!=nil||len(entries)!=8{t.Fatal("different exact isolated Rust tool allowlist")}
    if _,err=os.Lstat(filepath.Join(tools,"go"));!os.IsNotExist(err){t.Fatal("Go in Rust tools")}
    write("rust-path.txt",[]byte("go-on-rust-path=false\nprogram-path=empty\n"))
    rustEnv:=[]string{"PATH="+tools,"HOME="+home,"CARGO_HOME="+filepath.Join(home,"cargo"),"LANG=C","CARGO_BUILD_JOBS=1","CARGO_NET_OFFLINE=true","CARGO_INCREMENTAL=0"}
    rustVersion,_:=run("rustc-version",work,rustEnv,0,filepath.Join(tools,"rustc"),"-vV")
    if !bytes.Contains(rustVersion,[]byte("release: 1.93.1\n"))||!bytes.Contains(rustVersion,[]byte("host: x86_64-unknown-linux-gnu\n")){
        t.Fatal("different exact pinned Rust compiler")
    }
    goTool,err:=exec.LookPath("go");if err!=nil{t.Fatal(err)}
    v:=archiveTestMaintenanceVariation()
    app:=archiveTestMakeFixture(t,v)
    cache:=os.Getenv("GOMODCACHE")
    env:=typedIRGoCommand(app,"version").Env
    direct:=[]string{"PATH=","LANG=C","LC_ALL=C"}
    originals:=map[string][]byte{}
    invoke:=func(label string,want int,args ...string)Reject{
        _,stderr:=run(label+"-translate",work,env,want,cli,args...)
        if want==0{return Reject{}}
        var rejection Reject
        if err:=json.Unmarshal(stderr,&rejection);err!=nil{t.Fatal(err)}
        return rejection
    }
    observe:=func(p archiveMaintenancePhase){
        t.Helper()
        write(p.name+"-original-main.go",read(filepath.Join(app,v.mainName())))
        write(p.name+"-original-donor.go",read(filepath.Join(cache,"example.test/base@v1.0.0","same.go")))
        write(p.name+"-local-hand.rs",read(filepath.Join(app,"owned","bridge.rs")))
        for path,body:=range p.files{write(p.name+"-generated/"+path,body)}
        want:=originals[p.output]
        if want==nil{
            if p.name!="active"&&p.name!="regenerated"{t.Fatal("candidate/promotion must reuse exact revised native reference")}
            stock:=filepath.Join(work,p.name+"-original-go")
            run(p.name+"-native-build",app,env,0,goTool,"build","-mod=readonly","-o",stock,".")
            var stderr []byte
            want,stderr=run(p.name+"-native",empty,direct,0,stock)
            if string(want)!=p.output||len(stderr)!=0{t.Fatalf("different actual original Go outcome %s: %q %q",p.name,want,stderr)}
            originals[p.output]=want
            if err=os.Remove(stock);err!=nil{t.Fatal(err)}
        }else{
            if p.name!="candidate"&&p.name!="promoted"{t.Fatal("different runtime reference reuse")}
            write(p.name+"-retained-native.stdout",want)
        }
        // Preserve original inputs across the four lifecycle phases,
        // but detach every Go source/cache/proxy path for the Rust
        // build and process. Restore only these test-owned directories.
        for _,src:=range []string{app,cache,filepath.Join(filepath.Dir(app),"proxy")}{
            detached:=filepath.Join(filepath.Dir(src),"detached-"+filepath.Base(src))
            if err=os.Rename(src,detached);err!=nil{t.Fatal(err)}
            defer func(a,b string){if err:=os.Rename(b,a);err!=nil{t.Error(err)}}(src,detached)
        }
        rustLeaves:=archiveTestCrateSources(t,p.path)
        for _,profile:=range []string{"debug","release"}{
            label:=p.name+"-"+profile
            target:=filepath.Join(work,"target-"+label)
            args:=[]string{"build","--offline","--locked","--target-dir",target,"--message-format=json-render-diagnostics"}
            if profile=="release"{args=append(args,"--release")}
            raw,_:=run(label+"-cargo",p.path,rustEnv,0,filepath.Join(tools,"cargo"),args...)
            executable:="";finished:=false
            for _,line:=range bytes.Split(bytes.TrimSpace(raw),[]byte{'\n'}){
                var msg struct{ Reason,Executable string; Success bool;Target struct{Kind []string} }
                if json.Unmarshal(line,&msg)!=nil{t.Fatal("different actual Cargo message")}
                if msg.Reason=="build-finished"{if finished||!msg.Success{t.Fatal("no sole actual successful build receipt")};finished=true}
                if msg.Reason!="compiler-artifact"||msg.Executable==""{continue}
                if executable!=""||len(msg.Target.Kind)!=1||msg.Target.Kind[0]!="bin"||
                    msg.Executable!=filepath.Join(target,profile,"go2rust-output"){t.Fatal("different exact Cargo executable")}
                executable=msg.Executable
            }
            if executable==""||!finished{t.Fatal("missing actual fresh Rust executable")}
            actual,stderr:=run(label,empty,direct,0,executable)
            if !bytes.Equal(actual,want)||len(stderr)!=0{t.Fatalf("different actual Go-free Rust outcome %s: %q %q",label,actual,stderr)}
            paths,err:=filepath.Glob(filepath.Join(target,profile,"deps","go2rust_output-*.d"))
            if err!=nil||len(paths)!=1{t.Fatal("missing actual linked Rust dep-info")}
            deps:=read(paths[0]);archiveTestRustDepInfo(t,p.path,paths[0],deps,rustLeaves)
            write(label+".rustc-dep-info",deps)
        }
        checked,err:=typedIRProjectReadPrevious(p.path)
        if err!=nil||!typedIRRustCheckSame(p.files,checked){t.Fatal("archive maintenance Rust build changed actual managed files")}
    }
    phases:=archiveTestMaintenanceLifecycle(t,app,work,v,invoke,observe,false)
    if len(phases)!=4||len(originals)!=2{t.Fatal("different active/regenerated/candidate/promoted runtime census")}
    write("RESULT.txt",[]byte("PASS: 2 actual native originals; 8 actual Go-free Rust debug/release histories; 4 immutable maintenance generations; explicit candidate/promotion only; no repeated revised native workload\n"))
}
