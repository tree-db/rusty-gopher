package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A distinct command-line smoke test, executed by the ordinary first-party
// suite. It uses the current production executable, not the emitter flag
// directly, and never runs the frozen first-reference workflow.
func TestTypedIRReadableLocalCurrentCLI(t *testing.T) {
	if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
		t.Skip("exact readable-local CLI SDK profile unavailable")
	}
	work:=t.TempDir()
	repo,err:=filepath.Abs(filepath.Join("..",".."));if err!=nil{t.Fatal(err)}
	for _,path:=range []string{"cli.go","go.mod"}{
		info,err:=os.Lstat(filepath.Join(repo,path));if err!=nil||!info.Mode().IsRegular(){t.Fatalf("missing current CLI build source %s",path)}
	}
	goBin:=filepath.Join(runtime.GOROOT(),"bin","go")
	run:=func(label,cwd string,env []string,want int,limit time.Duration,bin string,args ...string)([]byte,[]byte){
		t.Helper()
		ctx,cancel:=context.WithTimeout(context.Background(),limit);defer cancel()
		cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
		var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
		err:=cmd.Run();status:=0
		if e,ok:=err.(*exec.ExitError);ok{status=e.ExitCode()}else if err!=nil{status=-1}
		if status!=want||ctx.Err()!=nil{t.Fatalf("%s exit %d wanted %d: %v %v\n%s",label,status,want,err,ctx.Err(),stderr.Bytes())}
		return out.Bytes(),stderr.Bytes()
	}
	home:=filepath.Join(work,"home")
	if err=os.Mkdir(home,0700);err!=nil{t.Fatal(err)}
	// Reuse only the normal SDK/build cache, not an already built compiler.
	// A fresh executable is always linked from the actual current checkout.
	goCache:=os.Getenv("GOCACHE")
	if !filepath.IsAbs(goCache){
		raw,_:=run("normal Go cache",repo,os.Environ(),0,15*time.Second,goBin,"env","GOCACHE")
		goCache=strings.TrimSpace(string(raw))
	}
	if !filepath.IsAbs(goCache){goCache=filepath.Join(home,"go-cache")}
	goEnv:=[]string{"PATH="+filepath.Join(runtime.GOROOT(),"bin"),"GOROOT="+runtime.GOROOT(),"HOME="+home,
		"GOCACHE="+goCache,"GOENV=off","GOTOOLCHAIN=local","GOWORK=off","GO111MODULE=on",
		"GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0","GOPROXY=off","GOSUMDB=off","GOFLAGS=","LC_ALL=C"}
	compiler:=filepath.Join(work,"current-go2rust")
	run("build current production CLI",repo,goEnv,0,120*time.Second,goBin,"build","-buildvcs=false","-trimpath","-o",compiler,".")
	if info,err:=os.Lstat(compiler);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual freshly linked compiler")}

	const source=`package main
func calculate(userCount int)int {
 adjustedCount:=userCount+2
 return adjustedCount
}
func main(){println(calculate(9))}
`
	const module="example.invalid/readable_cli_smoke"
	input:=filepath.Join(work,"input")
	if err=os.Mkdir(input,0700);err!=nil{t.Fatal(err)}
	if err=os.WriteFile(filepath.Join(input,"go.mod"),[]byte("module "+module+"\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
	if err=os.WriteFile(filepath.Join(input,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
	args:=[]string{"translate","--source",input,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none"}
	plain,readable,rejected:=filepath.Join(work,"plain"),filepath.Join(work,"readable"),filepath.Join(work,"rejected")
	run("actual default CLI",input,goEnv,0,60*time.Second,compiler,append(append([]string(nil),args...),"--out",plain)...)
	run("actual readable CLI",input,goEnv,0,60*time.Second,compiler,append(append([]string(nil),args...),"--out",readable,"--rust-layout","readable-locals")...)
	rawSource,err:=os.ReadFile(filepath.Join(input,"main.go"));if err!=nil||string(rawSource)!=source{t.Fatal("actual input source changed")}
	readFile:=func(dir,path string)[]byte{
		t.Helper()
		file:=filepath.Join(dir,path)
		info,err:=os.Lstat(file);if err!=nil||!info.Mode().IsRegular(){t.Fatalf("missing actual generated source %s: %v",path,err)}
		b,err:=os.ReadFile(file);if err!=nil{t.Fatal(err)}
		return b
	}
	plainManifest:=readFile(plain,"go2rust-manifest.json")
	readableManifest:=readFile(readable,"go2rust-manifest.json")
	var manifest struct{Schema,Backend string;Files []Entry}
	if !bytes.Equal(plainManifest,readableManifest)||json.Unmarshal(readableManifest,&manifest)!=nil||
		manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=1{
		t.Fatalf("different actual default/readable CLI source ownership: %s / %s",plainManifest,readableManifest)
	}
	row:=manifest.Files[0]
	if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!=module||row.Role!="production"||
		row.SHA256!=fmt.Sprintf("%x",sha256.Sum256(rawSource)){
		t.Fatalf("different actual CLI mapped source identity: %+v",row)
	}
	legacy:=readFile(plain,row.Rust)
	now:=readFile(readable,row.Rust)
	if bytes.Equal(legacy,now)||!regexp.MustCompile(`\bv_[0-9]+_g_userCount\b`).Match(legacy)||
		!bytes.Contains(now,[]byte("mut user_count: i64"))||!bytes.Contains(now,[]byte("let mut adjusted_count: i64"))||
		readableLocalRawControl(string(now)){
		t.Fatalf("actual CLI did not select the readable naming route: %s / %s",legacy,now)
	}
	// Package ABI and command wrapper are unaffected by local spelling.
	if !bytes.Equal(readFile(plain,"src/main.rs"),readFile(readable,"src/main.rs")){t.Fatal("actual command ABI changed")}
	packages,err:=filepath.Glob(filepath.Join(readable,"src","ir_pkg_*.rs"))
	if err!=nil||len(packages)!=1{t.Fatalf("different actual package wrapper census: %v %v",packages,err)}
	modulePath:=filepath.Join("src",filepath.Base(packages[0]))
	if !bytes.Equal(readFile(plain,modulePath),readFile(readable,modulePath)){t.Fatal("actual package ABI changed")}

	_,stderr:=run("actual CLI rejects readable source map",input,goEnv,2,30*time.Second,compiler,
		append(append([]string(nil),args...),"--out",rejected,"--rust-layout","readable-locals","--rust-source-map")...)
	var refusal Reject
	if json.Unmarshal(stderr,&refusal)!=nil||refusal.Code!="typed-ir-readable-locals"||!strings.Contains(refusal.Detail,"source-map profile"){
		t.Fatalf("different actual CLI source-map rejection: %s",stderr)
	}
	if _,err=os.Lstat(rejected);!os.IsNotExist(err){t.Fatal("rejected readable source-map command published output")}
}
