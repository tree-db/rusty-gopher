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
    run:=func(label,cwd string,env []string,want int,limit time.Duration,bin string,args ...string)([]byte,[]byte){
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),limit);defer cancel()
        cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
        var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
        err:=cmd.Run();status:=0
        if e,ok:=err.(*exec.ExitError);ok{status=e.ExitCode()}else if err!=nil{status=-1}
        if ctx.Err()!=nil||status!=want{t.Fatalf("%s exit%d expected%d: %v\n%s",label,status,want,err,stderr.Bytes())}
        return out.Bytes(),stderr.Bytes()
    }
    work:=t.TempDir()
    rs,_:=run("rust-sysroot",work,os.Environ(),0,15*time.Second,rustupRustc,"--print","sysroot")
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
    version,_:=run("rust-version",work,rustEnv,0,15*time.Second,rustc,"-vV")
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
    run("current recovery runtime test build",work,rustEnv,0,60*time.Second,rustc,"--edition=2021","-C","panic=unwind","--test",source,"-o",binary)
    info,err:=os.Lstat(binary);if err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical freshly linked runtime unit")}
    out,stderr:=run("current recovery runtime unit",empty,[]string{"PATH=","HOME="+empty,"LC_ALL=C"},0,10*time.Second,binary,
        "--exact","bounded_recovery_lifo_and_foreign_payload","--test-threads=1")
    if len(stderr)!=0||!bytes.Contains(out,[]byte("1 passed; 0 failed; 0 ignored")){
        t.Fatalf("different current LIFO/direct recover/foreign payload unit result: %q %q",out,stderr)
    }
    // A separate new standalone Rust command includes the exact same
    // current optional generated runtime. No historical Go/native
    // application, old generated crate, or old dedicated target runs.
    childModule:=filepath.Join(work,"recover_runtime_child.rs")
    childSource:=filepath.Join(work,"fatal_recovery_child.rs")
    if err=os.WriteFile(childModule,raw,0600);err!=nil{t.Fatal(err)}
    const child=`#[path = "recover_runtime_child.rs"]
mod go_recover;

fn main() {
    match std::env::args().nth(1).as_deref() {
        Some("escaped") => go_recover::run_recover_command(|| {
            go_recover::with_recover_defers(|queue| {
                queue.push(Box::new(|permit| {
                    assert!(!go_recover::observe_recovery(permit).is_nil());
                    assert!(go_recover::observe_recovery(permit).is_nil());
                    go_recover::recover_string_panic(b"replacement child\nnext".to_vec());
                }));
                go_recover::recover_string_panic(b"first child".to_vec());
            });
        }),
        Some("separate") => go_recover::run_recover_command(|| {
            go_recover::with_recover_defers(|queue| {
                queue.push(Box::new(|permit| {
                    assert!(go_recover::observe_recovery(permit).is_nil());
                    go_recover::recover_string_panic(b"independent child".to_vec());
                }));
                queue.push(Box::new(|permit| {
                    assert!(!go_recover::observe_recovery(permit).is_nil());
                }));
                go_recover::recover_string_panic(b"finished child".to_vec());
            });
        }),
        _ => panic!("unknown standalone child mode"),
    }
}
`
    if err=os.WriteFile(childSource,[]byte(child),0600);err!=nil{t.Fatal(err)}
    fatalChild:=filepath.Join(work,"fatal-recovery-child")
    run("current fatal child unwind build",work,rustEnv,0,60*time.Second,rustc,"--edition=2021","--crate-type","bin","-C","panic=unwind",childSource,"-o",fatalChild)
    info,err=os.Lstat(fatalChild);if err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical freshly linked fatal child")}
    childEnv:=[]string{"PATH=","HOME="+empty,"LC_ALL=C","GOTRACEBACK=none"}
    for _,row:=range []struct{mode,stderr string}{
        {"escaped","panic: first child [recovered]\n\tpanic: replacement child\n\tnext\n"},
        {"separate","panic: independent child\n"},
    }{
        out,stderr=run("current fatal child "+row.mode,empty,childEnv,2,10*time.Second,fatalChild,row.mode)
        if len(out)!=0||string(stderr)!=row.stderr{t.Fatalf("different current fatal history/status %s: %q %q",row.mode,out,stderr)}
    }
    abortChild:=filepath.Join(work,"abort-recovery-child")
    _,abortStderr:=run("current optional recovery module abort build",work,rustEnv,1,60*time.Second,rustc,"--edition=2021","--crate-type","bin","-C","panic=abort",childSource,"-o",abortChild)
    if !bytes.Contains(abortStderr,[]byte("generated Go recovery requires Rust panic=unwind")){t.Fatalf("abort build did not refuse the exact recovery module: %s",abortStderr)}
    if _,err=os.Lstat(abortChild);!os.IsNotExist(err){t.Fatal("abort build unexpectedly produced an executable")}

}
