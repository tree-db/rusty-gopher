package compiler

import (
 "bytes"
 "context"
 "encoding/json"
 "io/fs"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

// Reuse the ordinary checked CLI, existing pinned tool/dep-info
// helpers, and a per-process class oracle. No raw pointer bytes are
// compared, logged, or copied to anticipated output.
func TestTypedIRDescriptorPanicProductionParity(t *testing.T){
 for _,row:=range []struct{name,source,side,label,marker string;nonzero bool}{
  {"slice",typedIRDescriptorPanicSliceSource,"eval 1 1 1 true\n","[]main.Recv","Box::new(",true},
  {"channel",typedIRDescriptorPanicChannelSource,"eval 1 true\n","main.Send",".terminal_panic_data_pointer()",false},
  {"nil_slice",`package main

type Recv <-chan int

var calls int

func payload(s []Recv) []Recv {
 calls++
 println("eval", calls, len(s), cap(s))
 return s
}

func main() {
 var s []Recv
 panic(payload(s))
}
`,"eval 1 0 0\n","[]main.Recv","Box::new(",true},
  {"live_channel",`package main

type Send chan<- int

var calls int

func payload(c Send) Send {
 calls++
 println("eval", calls, c == nil)
 return c
}

func main() {
 c := make(Send)
 panic(payload(c))
}
`,"eval 1 false\n","main.Send",".terminal_panic_data_pointer()",true},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRDescriptorPanicProduction(t,row.source,row.marker,func(raw []byte)bool{return typedIRDescriptorPanicObservation(raw,row.side,row.label,row.nonzero)})
  })
 }
}

func typedIRDescriptorPanicProduction(t *testing.T,program,marker string,oracle func([]byte)bool){
 t.Helper()
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned ordinary Linux toolchain")}
 need:=func(name string)string{
  t.Helper();path,e:=exec.LookPath(name);if e!=nil{
   if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required native/Rust qualification tool",name,e)}
   t.Skip("optional native/Rust qualification tool",name)
  }
  path,e=filepath.Abs(path);if e!=nil{t.Fatal(e)};return path
 }
 pinned:="1.93.1-x86_64-unknown-linux-gnu"
 rustup:=need("rustup")
 listing,e:=exec.Command(rustup,"toolchain","list").CombinedOutput();if e!=nil{t.Fatal("actual Rust toolchain inventory",e)}
 found:=false
 for _,line:=range strings.Split(string(listing),"\n"){fields:=strings.Fields(line);if len(fields)>0&&fields[0]==pinned{found=true}}
 if !found{
  if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required exact pinned Rust compiler absent")}
  t.Skip("optional exact pinned Rust compiler absent")
 }
 rustTool:=func(name string)string{
  t.Helper();raw,e:=exec.Command(rustup,"which","--toolchain",pinned,name).Output();if e!=nil{t.Fatal(e)}
  path,e:=filepath.EvalSymlinks(strings.TrimSpace(string(raw)));if e!=nil||!filepath.IsAbs(path){t.Fatal("actual pinned tool path",name,e)}
  return path
 }
 cargo,rustc:=rustTool("cargo"),rustTool("rustc")
 version,e:=exec.Command(rustc,"-vV").Output()
 if e!=nil||!bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){t.Fatal("actual exact pinned Rust compiler",e)}
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil||!filepath.IsAbs(root){t.Fatal(e)}
 input,tools,home,empty,tmp:=filepath.Join(root,"input"),filepath.Join(root,"tools"),filepath.Join(root,"home"),filepath.Join(root,"empty"),filepath.Join(root,"tmp")
 for _,path:=range []string{input,tools,home,empty,tmp}{if e:=os.Mkdir(path,0700);e!=nil{t.Fatal(e)}}
 for _,name:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{if e:=os.Symlink(need(name),filepath.Join(tools,name));e!=nil{t.Fatal(e)}}
 if _,e:=os.Lstat(filepath.Join(tools,"go"));!os.IsNotExist(e){t.Fatal("Go present in Rust linker path")}
 inputs:=map[string]string{"go.mod":"module example.test/descriptor-panic\n\ngo 1.23\n","main.go":program}
 for name,raw:=range inputs{if e:=os.WriteFile(filepath.Join(input,name),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
 for _,readable:=range []bool{false,true}{
  label:="default";if readable{label="readable"}
  generated:=filepath.Join(root,label)
  if readable{
   if status:=runTypedIRWithOrdinaryResourcesLayout(input,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",true,true);status!=0{t.Fatal("actual readable descriptor panic source",status)}
  }else if status:=runTypedIR(input,".",generated,"none","","omit");status!=0{t.Fatal("actual default descriptor panic source",status)}
  raw,e:=os.ReadFile(filepath.Join(generated,"src","go","main.rs"))
  if e!=nil||!bytes.Contains(raw,[]byte(marker))||!bytes.Contains(raw,[]byte("std::process::exit(2)")){t.Fatal("actual generated terminal descriptor counterpart",e)}
 }
 goTool:=need("go")
 native:=filepath.Join(root,"native")
 goEnv:=[]string{"PATH="+filepath.Dir(goTool)+":/usr/bin:/bin","HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","GOCACHE="+filepath.Join(root,"go-cache"),"GOMODCACHE="+filepath.Join(root,"go-modcache"),"GOENV=off","GOTOOLCHAIN=local","GOWORK=off","GOPROXY=off","GOSUMDB=off","GOVCS=*:off","GOFLAGS=","GOEXPERIMENT=","GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0","GOMAXPROCS=2","GOTELEMETRY=off"}
 for _,dir:=range []string{filepath.Join(root,"go-cache"),filepath.Join(root,"go-modcache")}{if e:=os.Mkdir(dir,0700);e!=nil{t.Fatal(e)}}
 ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second)
 build:=exec.CommandContext(ctx,goTool,"build","-mod=readonly","-p=1","-buildvcs=false","-o",native,".")
 build.Dir=input;build.Env=goEnv
 raw,err:=build.CombinedOutput();cancel()
 if err!=nil{t.Fatal("actual native diagnostic build",err,string(raw))}
 observe:=func(bin string){
  t.Helper();ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,bin);cmd.Env=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","GOTRACEBACK=none"}
  var out,errOut bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&errOut
  e:=cmd.Run();exit,ok:=e.(*exec.ExitError)
  if !ok||exit.ExitCode()!=2||ctx.Err()!=nil||out.Len()!=0||!oracle(errOut.Bytes()){
   t.Fatalf("actual fatal descriptor class/status mismatch %s: %v stdout_bytes=%d stderr_bytes=%d",bin,e,out.Len(),errOut.Len())
  }
  t.Logf("actual fatal descriptor %s status=2 exact side-effect/type/pointer-class; no raw address oracle",filepath.Base(bin))
 }
 observe(native)
 for _,readable:=range []bool{false,true}{
  label:="default";if readable{label="readable"}
  generated:=filepath.Join(root,label)
  source:=filepath.Join(generated,"src","go","main.rs")
  expected:=map[string]bool{}
  if e:=filepath.WalkDir(filepath.Join(generated,"src"),func(path string,d fs.DirEntry,err error)error{
   if err!=nil{return err};if d.IsDir(){return nil}
   if d.Type()&os.ModeSymlink!=0||!d.Type().IsRegular(){t.Fatal("nonregular emitted source",path)}
   if strings.HasSuffix(path,".rs"){expected[path]=true}
   return nil
  });e!=nil||!expected[source]||!expected[filepath.Join(generated,"src","main.rs")]{t.Fatal("different actual generated source roster",e)}
  for _,mode:=range []string{"debug","release"}{
   target:=filepath.Join(root,label+"-"+mode)
   manifest:=filepath.Join(generated,"Cargo.toml")
   cargoHome:=filepath.Join(root,"cargo-home-"+label+"-"+mode);if e:=os.Mkdir(cargoHome,0700);e!=nil{t.Fatal(e)}
   args:=[]string{"build","--manifest-path",manifest,"--target-dir",target,"--locked","--offline","--jobs","1","--message-format=json"}
   if mode=="release"{args=append(args,"--release")}
   ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second)
   cmd:=exec.CommandContext(ctx,cargo,args...);cmd.Dir=generated;cmd.Env=[]string{"PATH="+tools,"HOME="+home,"TMPDIR="+tmp,"CARGO_HOME="+cargoHome,"RUSTC="+rustc,"LC_ALL=C","CARGO_NET_OFFLINE=true","CARGO_INCREMENTAL=0"}
   var output,errOut bytes.Buffer;cmd.Stdout=&output;cmd.Stderr=&errOut
   e:=cmd.Run();cancel()
   if e!=nil{t.Fatalf("actual %s %s Go-free Cargo build: %v %s %s",label,mode,e,errOut.Bytes(),output.Bytes())}
   binaries:=map[string]bool{}
   for _,line:=range bytes.Split(output.Bytes(),[]byte{'\n'}){
    if len(line)==0{continue}
    var row struct{Reason string `json:"reason"`;Manifest string `json:"manifest_path"`;Executable string `json:"executable"`;Fresh bool `json:"fresh"`;Target struct{Kind []string `json:"kind"`;Source string `json:"src_path"`} `json:"target"`}
    if e:=json.Unmarshal(line,&row);e!=nil{t.Fatal(e)}
    if row.Reason!="compiler-artifact"||row.Executable==""{continue}
    for _,kind:=range row.Target.Kind{if kind=="bin"{
     if row.Fresh||row.Target.Source!=filepath.Join(generated,"src","main.rs")||row.Manifest!=manifest||filepath.Dir(row.Executable)!=filepath.Join(target,mode){t.Fatal("different actual linked binary",row)}
     binaries[row.Executable]=true
    }}
   }
   if len(binaries)!=1{t.Fatal("different actual binary inventory",binaries)}
   for binary:=range binaries{
    dep,e:=os.ReadFile(binary+".d");if e!=nil{t.Fatal(e)}
    got,e:=typedIRBitsDepInfoSelectedPrerequisites(dep,generated,binary);if e!=nil||len(got)!=len(expected){t.Fatal("different actual linked prerequisite count",e)}
    seen:=map[string]bool{}
    for _,path:=range got{if !expected[path]||seen[path]{t.Fatal("different actual linked source prerequisite",path)};seen[path]=true}
    observe(binary)
   }
  }
 }
 for name,want:=range inputs{raw,e:=os.ReadFile(filepath.Join(input,name));if e!=nil||string(raw)!=want{t.Fatal("actual original descriptor source changed",name,e)}}
}
