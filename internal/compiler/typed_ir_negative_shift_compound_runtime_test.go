package compiler

import (
    "bytes"
    "context"
    "encoding/json"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
    "time"
)

// A fresh, small generated-command runtime regression in recurring
// compiler CI. No historical native oracle or branch-gated matrix is
// reexecuted. The distinct source checks nested LIFO and the actual
// language-trap command status, rather than only the renderer strings.
func TestTypedIRNegativeShiftCompoundRuntimeRegression(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("exact negative shift diagnostic SDK profile unavailable")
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
    cargo,err:=filepath.EvalSymlinks(filepath.Join(rustbin,"cargo"));if err!=nil||!filepath.IsAbs(cargo){t.Fatal("missing actual cargo")}
    tools,home,empty,crate:=filepath.Join(work,"tools"),filepath.Join(work,"home"),filepath.Join(work,"empty"),filepath.Join(work,"crate")
    for _,d:=range []string{tools,home,empty,crate}{if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)}}
    for _,name:=range []string{"cc","gcc","ld","as","ar"}{
        bin,err:=exec.LookPath(name);if err!=nil{t.Fatal(err)}
        bin,err=filepath.EvalSymlinks(bin);if err!=nil||!filepath.IsAbs(bin){t.Fatalf("missing actual link tool %s",name)}
        if err=os.Symlink(bin,filepath.Join(tools,name));err!=nil{t.Fatal(err)}
    }
    if _,err=os.Lstat(filepath.Join(tools,"go"));!os.IsNotExist(err){t.Fatal("Go in Rust tool path")}
    rustEnv:=[]string{"PATH="+tools,"HOME="+home,"CARGO_HOME="+filepath.Join(home,"cargo"),
        "RUSTC="+rustc,"CARGO_NET_OFFLINE=true","CARGO_INCREMENTAL=0","LC_ALL=C"}
    version,_:=run("rust-version",work,rustEnv,0,15*time.Second,rustc,"-vV")
    if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){
        if os.Getenv("CI")=="true"{t.Fatal("different Rust compiler on qualification CI")}
        t.Skip("exact Rust compiler unavailable outside qualification CI")
    }

    p:=diagnosticCheckedCommand(t,`package main
func note(n int){println(n)}
func deep(n int){defer note(73);x:=uint32(5);x<<=n;println(x)}
func outer(n int){defer note(62);deep(n);println(63)}
func main(){defer note(51);outer(-2);println(52)}
`)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
    roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different local dynamic owner: %v",err)}
    q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
    if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
    roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different dynamic method roots: %v",err)}
    if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
    if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
    if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    if len(p.Compiler.files["src/main.rs"])==0||len(p.Compiler.files["src/go/program.rs"])==0||
        len(p.Compiler.files["src/go_exit.rs"])==0||len(p.Compiler.files["Cargo.toml"])==0||
        len(p.Compiler.files["Cargo.lock"])==0{t.Fatal("missing actual generated command sources")}
    for path,raw:=range p.Compiler.files{
        if !filepath.IsLocal(path)||filepath.Clean(path)!=path{t.Fatalf("nonlocal generated source %q",path)}
        dst:=filepath.Join(crate,path)
        if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
        if err=os.WriteFile(dst,raw,0600);err!=nil{t.Fatal(err)}
    }
    messages,_:=run("generated cargo",crate,rustEnv,0,90*time.Second,cargo,
        "build","--offline","--locked","--jobs","1","--message-format=json-render-diagnostics")
    binary:=""
    for _,line:=range bytes.Split(bytes.TrimSpace(messages),[]byte{'\n'}){
        var msg struct{
            Reason,Executable string
            ManifestPath string `json:"manifest_path"`
            Fresh bool
            Target struct{Kind []string}
        }
        if err=json.Unmarshal(line,&msg);err!=nil{t.Fatalf("invalid actual Cargo message: %v",err)}
        if msg.Reason=="compiler-artifact"&&msg.Executable!=""&&len(msg.Target.Kind)==1&&msg.Target.Kind[0]=="bin"{
            if binary!=""||msg.Fresh||msg.ManifestPath!=filepath.Join(crate,"Cargo.toml")||
                filepath.Dir(msg.Executable)!=filepath.Join(crate,"target","debug"){t.Fatal("different actual generated executable")}
            binary=msg.Executable
        }
    }
    if binary==""{t.Fatal("missing actual freshly linked generated executable")}
    stat,err:=os.Lstat(binary);if err!=nil||!stat.Mode().IsRegular(){t.Fatal("nonphysical generated executable")}
    stdout,stderr:=run("generated negative shift",empty,[]string{"PATH=","HOME="+empty,"LC_ALL=C","GOTRACEBACK=none"},
        2,10*time.Second,binary)
    if len(stdout)!=0||string(stderr)!="73\n62\n51\npanic: runtime error: negative shift amount\n"{
        t.Fatalf("different generated nested LIFO/status transcript: stdout=%q stderr=%q",stdout,stderr)
    }
}
