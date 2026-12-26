package compiler

import (
    "bytes"
    "context"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
    "time"
)

// Recurring qualification of the current standalone bounded recovery
// runtime. This does not translate or execute any historical Go program.
func TestTypedIRBoundedRecoveryRuntimeUnit(t *testing.T) {
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("exact bounded recovery SDK profile unavailable")
    }
    rustupRustc,err:=exec.LookPath("rustc")
    if err!=nil{
        if os.Getenv("CI")=="true"{t.Fatal("missing Rust compiler on qualification CI")}
        t.Skip("Rust compiler unavailable outside qualification CI")
    }
    run:=func(label,cwd string,env []string,limit time.Duration,bin string,args ...string)([]byte,[]byte){
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),limit);defer cancel()
        cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
        var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
        err:=cmd.Run()
        if ctx.Err()!=nil||err!=nil{t.Fatalf("%s failed: %v\n%s",label,err,stderr.Bytes())}
        return out.Bytes(),stderr.Bytes()
    }
    work:=t.TempDir()
    rs,_:=run("rust-sysroot",work,os.Environ(),15*time.Second,rustupRustc,"--print","sysroot")
    rustbin:=filepath.Join(strings.TrimSpace(string(rs)),"bin")
    rustc,err:=filepath.EvalSymlinks(filepath.Join(rustbin,"rustc"));if err!=nil||!filepath.IsAbs(rustc){t.Fatal("missing actual rustc")}
    tools,home,empty:=filepath.Join(work,"tools"),filepath.Join(work,"home"),filepath.Join(work,"empty")
    for _,d:=range []string{tools,home,empty}{if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)}}
    for _,name:=range []string{"cc","gcc","ld","as","ar"}{
        bin,err:=exec.LookPath(name);if err!=nil{t.Fatal(err)}
        bin,err=filepath.EvalSymlinks(bin);if err!=nil||!filepath.IsAbs(bin){t.Fatalf("missing actual link tool %s",name)}
        if err=os.Symlink(bin,filepath.Join(tools,name));err!=nil{t.Fatal(err)}
    }
    rustEnv:=[]string{"PATH="+tools,"HOME="+home,"LC_ALL=C"}
    version,_:=run("rust-version",work,rustEnv,15*time.Second,rustc,"-vV")
    if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){
        if os.Getenv("CI")=="true"{t.Fatal("different Rust compiler on qualification CI")}
        t.Skip("exact Rust compiler unavailable outside qualification CI")
    }
    source,err:=filepath.Abs(filepath.Join("runtime","typed_ir_recover_test.rs"));if err!=nil{t.Fatal(err)}
    runtimeSource:=filepath.Join(filepath.Dir(source),"typed_ir_recover.rs")
    for _,path:=range []string{source,runtimeSource}{
        info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){t.Fatalf("nonphysical current runtime source %q",path)}
    }
    raw,err:=os.ReadFile(runtimeSource);if err!=nil||string(raw)!=typedIRRecoverRuntime{t.Fatal("different current embedded recovery runtime")}
    binary:=filepath.Join(work,"bounded-recovery-runtime-unit")
    run("current recovery runtime test build",work,rustEnv,60*time.Second,rustc,"--edition=2021","--test",source,"-o",binary)
    info,err:=os.Lstat(binary);if err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical freshly linked runtime unit")}
    out,stderr:=run("current recovery runtime unit",empty,[]string{"PATH=","HOME="+empty,"LC_ALL=C"},10*time.Second,binary,
        "--exact","bounded_recovery_lifo_and_foreign_payload","--test-threads=1")
    if len(stderr)!=0||!bytes.Contains(out,[]byte("1 passed; 0 failed; 0 ignored")){
        t.Fatalf("different current LIFO/direct recover/foreign payload unit result: %q %q",out,stderr)
    }
}
