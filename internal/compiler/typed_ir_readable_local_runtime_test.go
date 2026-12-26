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

// An independent small source fixture exercised by recurring compiler CI.
// This is not the first-reference local naming example or its optional job.
const readableLocalRuntimeFixture = `package main
var counter int
func first(placeholderSlot int) int {
 stage:=placeholderSlot+8
 return stage
}
func second(placeholderSlot int) int {
 stage:=placeholderSlot*3
 { stage:=placeholderSlot+1; if stage>0 { placeholderSlot+=stage } }
 return stage+placeholderSlot
}
func main(){println(first(4));println(second(5))}
`

func TestTypedIRReadableLocalStaticRuntimeRegression(t *testing.T) {
	if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
		t.Skip("exact readable local command SDK profile unavailable")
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
		if err:=cmd.Run();err!=nil||ctx.Err()!=nil{t.Fatalf("%s did not exit 0: %v %v\n%s",label,err,ctx.Err(),stderr.Bytes())}
		return out.Bytes(),stderr.Bytes()
	}
	work:=t.TempDir()
	rs,_:=run("rust-sysroot",work,os.Environ(),15*time.Second,rustupRustc,"--print","sysroot")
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
	if entries,err:=os.ReadDir(tools);err!=nil||len(entries)!=5{t.Fatal("unexpected isolated Rust link tool inventory")}
	// Cargo discovers configuration from the crate directory and every
	// ancestor. The fresh HOME/CARGO_HOME alone is not that boundary.
	for dir:=crate;;dir=filepath.Dir(dir){
		for _,name:=range []string{"config","config.toml"}{
			if _,err:=os.Lstat(filepath.Join(dir,".cargo",name));!os.IsNotExist(err){
				t.Fatalf("ambient Cargo configuration at %s: %v",dir,err)
			}
		}
		if filepath.Dir(dir)==dir{break}
	}
	if _,err=os.Lstat(filepath.Join(tools,"go"));!os.IsNotExist(err){t.Fatal("Go in Rust tool path")}
	rustEnv:=[]string{"PATH="+tools,"HOME="+home,"CARGO_HOME="+filepath.Join(home,"cargo"),
		"RUSTC="+rustc,"CARGO_NET_OFFLINE=true","CARGO_INCREMENTAL=0","LC_ALL=C"}
	version,_:=run("rust-version",work,rustEnv,15*time.Second,rustc,"-vV")
	if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){
		if os.Getenv("CI")=="true"{t.Fatal("different Rust compiler on qualification CI")}
		t.Skip("exact Rust compiler unavailable outside qualification CI")
	}

	// Select the collision from the actual frontend, never a magic global ID.
	probe:=diagnosticCheckedCommand(t,readableLocalRuntimeFixture)
	globalID,globalName:=readableLocalFixtureStatic(t,probe)
	source:=strings.ReplaceAll(readableLocalRuntimeFixture,"placeholderSlot",globalName)
	p,files:=readableLocalStaticOutput(t,source,true)
	id,staticName:=readableLocalFixtureStatic(t,p)
	if id!=globalID||staticName!=globalName||string(p.Files[1].Source)!=source{
		t.Fatal("different checked new runtime source or global identity")
	}
	cache,err:=prepareTypedIRReadableStaticNames(p);if err!=nil{t.Fatal(err)}
	var actual *typedIRReadableStaticSet
	for _,function:=range []string{"first","second"}{
		fn:=ordinaryIRFunction(t,p,function)
		if fn.File!=p.Symbols[id].Span.File||len(fn.Params)!=1||p.Symbols[fn.Params[0]].Name!=staticName{
			t.Fatal("different actual same-module local/static spelling collision")
		}
		for _,place:=range fn.Places{if place.Symbol==id{t.Fatal("new runtime function unexpectedly references the static")}}
		staticSet,err:=cache.forFunction(p,fn);if err!=nil{t.Fatal(err)}
		if actual!=nil&&actual!=staticSet{t.Fatal("two functions did not reuse actual package static membership")}
		actual=staticSet
	}
	counterpart:=files["src/go/program.rs"]
	if !bytes.Contains(counterpart,[]byte("pub static "+staticName+":"))||
		bytes.Count(counterpart,[]byte("mut "+staticName+"_2: i64"))!=2||readableLocalRawControl(string(counterpart)){
		t.Fatalf("new runtime source did not emit both readable local/static disambiguations: %s",counterpart)
	}
	for _,required:=range []string{"src/main.rs","src/go/program.rs","Cargo.toml","Cargo.lock"}{
		if len(files[required])==0{t.Fatalf("missing actual generated command source %s",required)}
	}
	for path,raw:=range files{
		if !filepath.IsLocal(path)||filepath.Clean(path)!=path{t.Fatalf("nonlocal generated source %q",path)}
		dst:=filepath.Join(crate,path)
		if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
		if err=os.WriteFile(dst,raw,0600);err!=nil{t.Fatal(err)}
	}

	// One independent native compile of this fresh exact input, not a replay
	// of the earlier optional experiment. Rust does not receive Go or its
	// executable/path as part of either compilation or application runtime.
	nativeSource,native:=filepath.Join(work,"fresh.go"),filepath.Join(work,"fresh-native")
	if err=os.WriteFile(nativeSource,[]byte(source),0600);err!=nil{t.Fatal(err)}
	goBin:=filepath.Join(runtime.GOROOT(),"bin","go")
	// A preexisting normal Go build cache avoids rebuilding the whole SDK;
	// source compilation remains current and the new binary is fresh.
	goCache:=filepath.Join(home,"gocache")
	if gocache:=os.Getenv("GOCACHE");filepath.IsAbs(gocache){goCache=gocache}
	goEnv:=[]string{"PATH="+filepath.Join(runtime.GOROOT(),"bin"),"GOROOT="+runtime.GOROOT(),"HOME="+home,
		"GOCACHE="+goCache,"GOENV=off","GOTOOLCHAIN=local","GO111MODULE=off",
		"GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0","GOPROXY=off","GOSUMDB=off","GOFLAGS=","LC_ALL=C"}
	run("new native Go build",work,goEnv,120*time.Second,goBin,"build","-trimpath","-o",native,nativeSource)
	if info,err:=os.Lstat(native);err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical freshly linked native command")}
	runEnv:=[]string{"PATH=","HOME="+empty,"LC_ALL=C","GOTRACEBACK=none"}
	if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("native run cwd not empty")}
	nativeOut,nativeErr:=run("new native Go source",empty,runEnv,10*time.Second,native)
	if len(nativeOut)!=0||string(nativeErr)!="12\n26\n"{t.Fatalf("unexpected fresh native transcript: %q %q",nativeOut,nativeErr)}
	for _,profile:=range []string{"debug","release"}{
		args:=[]string{"build","--offline","--locked","--jobs","1","--message-format=json-render-diagnostics"}
		if profile=="release"{args=append(args,"--release")}
		messages,_:=run("new generated cargo "+profile,crate,rustEnv,90*time.Second,cargo,args...)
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
					filepath.Dir(msg.Executable)!=filepath.Join(crate,"target",profile){t.Fatal("different actual generated executable")}
				binary=msg.Executable
			}
		}
		if binary==""{t.Fatal("missing actual freshly linked generated executable")}
		stat,err:=os.Lstat(binary);if err!=nil||!stat.Mode().IsRegular(){t.Fatal("nonphysical generated executable")}
		deps,err:=os.ReadFile(binary+".d")
		if err!=nil||!bytes.Contains(deps,[]byte(filepath.Join(crate,"src","go","program.rs")))||
			!bytes.Contains(deps,[]byte(filepath.Join(crate,"src","main.rs"))){t.Fatalf("missing actual generated source dependency evidence: %v",err)}
		if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("Rust run cwd not empty")}
		stdout,stderr:=run("new generated readable "+profile,empty,runEnv,10*time.Second,binary)
		if !bytes.Equal(stdout,nativeOut)||!bytes.Equal(stderr,nativeErr){
			t.Fatalf("different native/actual generated readable %s transcript: stdout=%q stderr=%q",profile,stdout,stderr)
		}
	}
}
