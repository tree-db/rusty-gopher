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

// Fresh complete command qualification, independent of the source-only
// emitted-inventory fixture. Exercise current production CLI and both
// default/readable generated Rust profiles against one native command.
func TestTypedIRReadableModuleCurrentCLIParity(t *testing.T) {
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
  t.Skip("exact readable module SDK profile unavailable")
 }
 rustup,err:=exec.LookPath("rustup")
 if err!=nil{t.Skip("optional Rust host toolchain manager unavailable")}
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
 work,err:=filepath.Abs(t.TempDir());if err!=nil{t.Fatal(err)}
 work,err=filepath.EvalSymlinks(work);if err!=nil||!filepath.IsAbs(work){t.Fatal("noncanonical fresh qualification root",err)}
 repo,err:=filepath.Abs(filepath.Join("..",".."));if err!=nil{t.Fatal(err)}
 for _,name:=range []string{"cli.go","go.mod"}{
  if info,err:=os.Lstat(filepath.Join(repo,name));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual current CLI source",name)}
 }
 input,tools,home,empty:=filepath.Join(work,"input"),filepath.Join(work,"tools"),filepath.Join(work,"home"),filepath.Join(work,"empty")
 runtimePath,cargoHome,isolatedTmp:=filepath.Join(work,"empty-path"),filepath.Join(work,"cargo-home"),filepath.Join(work,"tmp")
 for _,dir:=range []string{input,tools,home,empty,runtimePath,cargoHome,isolatedTmp}{if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
 const pinnedRust="1.93.1-x86_64-unknown-linux-gnu"
 installed,_:=run("locally installed Rust toolchains",work,os.Environ(),0,15*time.Second,rustup,"toolchain","list")
 pinned:=false
 for _,line:=range strings.Split(string(installed),"\n"){fields:=strings.Fields(line);if len(fields)!=0&&fields[0]==pinnedRust{pinned=true}}
 if !pinned{t.Skip("optional exact Rust host toolchain unavailable")}
 actualRustTool:=func(name string)string{
  t.Helper()
  raw,_:=run("locally installed exact "+name,work,os.Environ(),0,15*time.Second,rustup,"which","--toolchain",pinnedRust,name)
  path,err:=filepath.EvalSymlinks(strings.TrimSpace(string(raw)))
  if err!=nil||!filepath.IsAbs(path){t.Fatal("missing actual pinned Rust tool",name,err)}
  return path
 }
 rustc,cargo:=actualRustTool("rustc"),actualRustTool("cargo")
 for _,name:=range []string{"cc","gcc","ld","as","ar"}{
  bin,err:=exec.LookPath(name);if err!=nil{t.Skipf("optional local Rust link tool %s unavailable: %v",name,err)}
  bin,err=filepath.EvalSymlinks(bin);if err!=nil||!filepath.IsAbs(bin){t.Fatalf("missing actual link tool %s",name)}
  if err=os.Symlink(bin,filepath.Join(tools,name));err!=nil{t.Fatal(err)}
 }
 if entries,err:=os.ReadDir(tools);err!=nil||len(entries)!=5{t.Fatal("different isolated Rust link tool inventory")}
 if _,err=os.Lstat(filepath.Join(tools,"go"));!os.IsNotExist(err){t.Fatal("Go in isolated Rust tool path")}
 rustEnv:=[]string{"PATH="+tools,"HOME="+home,"CARGO_HOME="+cargoHome,"TMPDIR="+isolatedTmp,"RUSTC="+rustc,"CARGO_NET_OFFLINE=true","CARGO_INCREMENTAL=0","LC_ALL=C"}
 version,_:=run("actual Rust version",work,rustEnv,0,15*time.Second,rustc,"-vV")
 if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){
  t.Fatal("different actual installed pinned Rust compiler profile")
 }
 goBin:=filepath.Join(runtime.GOROOT(),"bin","go")
 goCache:=os.Getenv("GOCACHE")
 if !filepath.IsAbs(goCache){raw,_:=run("normal Go cache",repo,os.Environ(),0,15*time.Second,goBin,"env","GOCACHE");goCache=strings.TrimSpace(string(raw))}
 if !filepath.IsAbs(goCache){goCache=filepath.Join(home,"go-cache")}
 goEnv:=[]string{"PATH="+filepath.Join(runtime.GOROOT(),"bin"),"GOROOT="+runtime.GOROOT(),"HOME="+home,
  "GOCACHE="+goCache,"GOENV=off","GOTOOLCHAIN=local","GOWORK=off","GO111MODULE=on","GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0",
  "GOPROXY=off","GOSUMDB=off","GOFLAGS=","LC_ALL=C"}
 compiler,native:=filepath.Join(work,"current-go2rust"),filepath.Join(work,"native")
 run("actual current production CLI build",repo,goEnv,0,120*time.Second,goBin,"build","-buildvcs=false","-trimpath","-o",compiler,".")
 if info,err:=os.Lstat(compiler);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual freshly linked compiler")}
 const module="example.test/lexical_graph_demo"
 source:=map[string]string{
  "go.mod":`module example.test/lexical_graph_demo

go 1.26.0
`,
  "main.go":`package main
import (
 left "example.test/lexical_graph_demo/alpha/format"
 right "example.test/lexical_graph_demo/beta/format"
 memory "example.test/lexical_graph_demo/storage"
)
var starting = left.Pack(3)
func main(){
 apply := right.Factory(starting)
 total := 0
 for n := range sequence { total += n }
 println(starting,apply(5),total,memory.Value())
}
`,
  "sequence.go":`package main
func sequence(yield func(int)bool){
 for n:=1;n<4;n++ {if !yield(n){return}}
}
`,
  "alpha/format/pack.go":`package codec
func Pack(n int)int{return twice(n)+1}
`,
  "alpha/format/helper.go":`package codec
func twice(n int)int{return n*2}
`,
  "beta/format/factory.go":`package codec
func Factory(seed int)func(int)int{return func(delta int)int{return seed+delta}}
`,
  "storage/memory.go":`package go_memory
func Value()int{return 13}
`,
 }
 for path,raw:=range source{
  dst:=filepath.Join(input,filepath.FromSlash(path))
  if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
  if err=os.WriteFile(dst,[]byte(raw),0600);err!=nil{t.Fatal(err)}
 }
 checkInput:=func(){
  t.Helper()
  seen:=make(map[string]bool)
  if err:=filepath.WalkDir(input,func(path string,entry os.DirEntry,walkErr error)error{
   if walkErr!=nil{return walkErr}
   if entry.Type()&os.ModeSymlink!=0{return fmt.Errorf("source input symlink %s",path)}
   if entry.IsDir(){return nil}
   info,err:=entry.Info();if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("nonregular source input %s: %v",path,err)}
   rel,err:=filepath.Rel(input,path);if err!=nil{return err}
   name:=filepath.ToSlash(rel);expected,ok:=source[name]
   raw,err:=os.ReadFile(path);if err!=nil{return err}
   if !ok||seen[name]||string(raw)!=expected{return fmt.Errorf("different actual source input %s",name)}
   seen[name]=true
   return nil
  });err!=nil||len(seen)!=len(source){t.Fatal("different actual source input inventory",err)}
 }
 checkInput()
 args:=[]string{"translate","--source",input,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none"}
 plain,readable,rejected:=filepath.Join(work,"plain crate"),filepath.Join(work,"readable crate"),filepath.Join(work,"rejected")
 run("actual default production CLI",input,goEnv,0,60*time.Second,compiler,append(append([]string(nil),args...),"--out",plain)...)
 run("actual readable module production CLI",input,goEnv,0,60*time.Second,compiler,append(append([]string(nil),args...),"--out",readable,"--rust-layout","readable-modules")...)
 _,refusal:=run("actual readable module source-map exclusion",input,goEnv,2,60*time.Second,compiler,append(append([]string(nil),args...),"--out",rejected,"--rust-layout","readable-modules","--rust-source-map")...)
 var refusalDetail struct{Code,Detail string}
 if json.Unmarshal(refusal,&refusalDetail)!=nil||refusalDetail.Code!="typed-ir-readable-modules"||!strings.Contains(refusalDetail.Detail,"source-map profile"){t.Fatalf("different actual opt-in exclusion: %s",refusal)}
 if _,err=os.Lstat(rejected);!os.IsNotExist(err){t.Fatal("refused opt-in wrote output")}
 readFile:=func(dir,path string)[]byte{
  t.Helper()
  full:=filepath.Join(dir,filepath.FromSlash(path))
  if info,err:=os.Lstat(full);err!=nil||!info.Mode().IsRegular(){t.Fatalf("missing actual source %s: %v",path,err)}
  raw,err:=os.ReadFile(full);if err!=nil{t.Fatal(err)}
  return raw
 }
 defaultManifest,readableManifest:=readFile(plain,"go2rust-manifest.json"),readFile(readable,"go2rust-manifest.json")
 var manifest struct{Schema,Backend string;Files []Entry}
 if !bytes.Equal(defaultManifest,readableManifest)||json.Unmarshal(readableManifest,&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=len(source)-1{
  t.Fatal("default/readable actual source ownership differs")
 }
 aliases:=map[string]string{module:"lexical_graph_demo",module+"/alpha/format":"alpha_format_codec",module+"/beta/format":"beta_format_codec",module+"/storage":"pkg_go_memory"}
 actualPackages:=map[string]string{"main.go":module,"sequence.go":module,"alpha/format/pack.go":module+"/alpha/format","alpha/format/helper.go":module+"/alpha/format","beta/format/factory.go":module+"/beta/format","storage/memory.go":module+"/storage"}
 seen:=make(map[string]bool)
 for _,row:=range manifest.Files{
  pkg,ok:=actualPackages[row.Go]
  if !ok||seen[row.Go]||row.Package!=pkg||row.Role!="production"||row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source[row.Go]))){
   t.Fatalf("different actual source mapping: %+v",row)
  }
  seen[row.Go]=true
  if !bytes.Equal(readFile(input,row.Go),[]byte(source[row.Go])){t.Fatal("original checked source changed")}
  _=readFile(plain,row.Rust);_=readFile(readable,row.Rust)
 }
 plainRoot:=string(readFile(plain,"src/main.rs"))
 nowRoot:=string(readFile(readable,"src/main.rs"))
 moduleDecl:=regexp.MustCompile("(?m)^pub mod (ir_pkg_[0-9]+_[a-zA-Z0-9_]+);$")
 legacyRoots:=moduleDecl.FindAllStringSubmatch(plainRoot,-1)
 if len(legacyRoots)!=len(aliases)||moduleDecl.MatchString(nowRoot){t.Fatal("default/readable actual root namespace differs")}
 var readableWrappers []string
 for _,alias:=range aliases{
  if strings.Count(nowRoot,"pub mod "+alias+";\n")!=1{t.Fatal("missing unique actual readable root",alias)}
  readableWrappers=append(readableWrappers,"src/"+alias+".rs")
 }
 for _,row:=range manifest.Files{
  alias:=aliases[row.Package]
  leaf:=typedIRReadableModuleBase(strings.TrimSuffix(filepath.Base(row.Go),".go"))
  wrapper:=readFile(readable,"src/"+alias+".rs")
  if !bytes.Contains(wrapper,[]byte("#[path = "+quote("go/"+strings.TrimPrefix(row.Rust,"src/go/"))+"]\nmod "+leaf+";\n")){t.Fatal("missing actual readable leaf",row.Go)}
  // Same file's emitted function/static identifiers remain legacy ABI;
  // only the module namespace path changes.
  abi:=regexp.MustCompile("\\b(?:pub fn|pub static(?: mut)?) (s_[0-9]+_[a-zA-Z0-9_]+)\\b")
  oldNames:=abi.FindAllStringSubmatch(string(readFile(plain,row.Rust)),-1)
  newNames:=abi.FindAllStringSubmatch(string(readFile(readable,row.Rust)),-1)
  if len(oldNames)!=len(newNames)||len(oldNames)==0{t.Fatal("missing corresponding actual unchanged ABI",row.Go)}
  for n:=range oldNames{if oldNames[n][1]!=newNames[n][1]{t.Fatal("different actual unqualified ABI",row.Go)}}
 }
 left:=readFile(readable,"src/go/alpha/format/pack.rs")
 main:=readFile(readable,"src/go/main.rs")
 if !regexp.MustCompile("crate::alpha_format_codec::s_[0-9]+_g_twice\\b").Match(left)||
  !regexp.MustCompile("crate::alpha_format_codec::s_[0-9]+_g_Pack\\b").Match(main)||
  !regexp.MustCompile("crate::beta_format_codec::s_[0-9]+_g_Factory\\b").Match(main)||
  !regexp.MustCompile("crate::pkg_go_memory::s_[0-9]+_g_Value\\b").Match(main){
  t.Fatal("actual readable qualified callsites missing")
 }
 run("actual new native Go build",input,goEnv,0,120*time.Second,goBin,"build","-buildvcs=false","-trimpath","-mod=readonly","-o",native,".")
 if info,err:=os.Lstat(native);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual freshly linked native")}
 runEnv:=[]string{"PATH="+runtimePath,"HOME="+empty,"TMPDIR="+isolatedTmp,"LC_ALL=C","GOTRACEBACK=none"}
 if entries,err:=os.ReadDir(runtimePath);err!=nil||len(entries)!=0{t.Fatal("runtime executable path is not empty")}
 if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("native run cwd not empty")}
 nativeOut,nativeErr:=run("fresh native Go command",empty,runEnv,0,10*time.Second,native)
 if len(nativeOut)!=0||string(nativeErr)!="7 12 6 13\n"{t.Fatalf("unexpected exact native streams %q %q",nativeOut,nativeErr)}
 for _,crate:=range []string{plain,readable}{
  // Inspect the entire physical generated crate before Cargo sees it.
  // Only this root manifest is admitted; build scripts, nested manifests,
  // ambient configs, symlinks and already-generated targets are refused.
  if actual,err:=filepath.EvalSymlinks(crate);err!=nil||actual!=crate{t.Fatal("different generated crate owner",crate,err)}
  census:=func(allowTarget bool)map[string][32]byte{
   t.Helper()
   files:=make(map[string][32]byte)
   if err:=filepath.WalkDir(crate,func(path string,entry os.DirEntry,walkErr error)error{
    if walkErr!=nil{return walkErr}
    if path==crate{return nil}
    if entry.Type()&os.ModeSymlink!=0{return fmt.Errorf("generated symlink %s",path)}
    if allowTarget&&path==filepath.Join(crate,"target"){
     if !entry.IsDir(){return fmt.Errorf("different generated target directory")}
     return filepath.SkipDir
    }
    if entry.Name()==".cargo"||entry.Name()=="build.rs"||entry.Name()=="target"||entry.Name()=="Cargo.toml"&&path!=filepath.Join(crate,"Cargo.toml"){
     return fmt.Errorf("unexpected generated Cargo input %s",path)
    }
    if !entry.IsDir(){
     info,err:=entry.Info();if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("nonregular generated input %s: %v",path,err)}
     raw,err:=os.ReadFile(path);if err!=nil{return err}
     rel,err:=filepath.Rel(crate,path);if err!=nil||!filepath.IsLocal(rel){return fmt.Errorf("nonlocal generated input %s",path)}
     files[rel]=sha256.Sum256(raw)
    }
    return nil
   });err!=nil{t.Fatal(err)}
   return files
  }
  before:=census(false)
  recheckGenerated:=func(){
   t.Helper()
   after:=census(true)
   if len(after)!=len(before){t.Fatal("generated input roster changed during qualification")}
   for name,digest:=range before{if got,ok:=after[name];!ok||got!=digest{t.Fatal("generated input changed during qualification",name)}}
  }
  _=readFile(crate,"Cargo.toml");_=readFile(crate,"Cargo.lock")
  privateCargoConfigAbsent:=func(){
   t.Helper()
   for _,name:=range []string{"config","config.toml"}{
    if _,err:=os.Lstat(filepath.Join(cargoHome,name));!os.IsNotExist(err){t.Fatalf("unexpected private Cargo configuration %s: %v",name,err)}
   }
  }
  privateCargoConfigAbsent()
  for dir:=crate;;dir=filepath.Dir(dir){
   for _,name:=range []string{"config","config.toml"}{
    if _,err:=os.Lstat(filepath.Join(dir,".cargo",name));!os.IsNotExist(err){t.Fatalf("ambient Cargo configuration at %s: %v",dir,err)}
   }
   if filepath.Dir(dir)==dir{break}
  }
  metadataRaw,_:=run("actual generated Cargo metadata",crate,rustEnv,0,30*time.Second,cargo,"metadata","--offline","--locked","--format-version","1")
  var metadata struct{
   WorkspaceRoot string `json:"workspace_root"`
   TargetDirectory string `json:"target_directory"`
   WorkspaceMembers []string `json:"workspace_members"`
   WorkspaceDefaultMembers []string `json:"workspace_default_members"`
   Packages []struct{
    ID string `json:"id"`
    ManifestPath string `json:"manifest_path"`
    Source *string `json:"source"`
    Dependencies []json.RawMessage `json:"dependencies"`
    Targets []struct{
     Kind []string `json:"kind"`
     CrateTypes []string `json:"crate_types"`
     SrcPath string `json:"src_path"`
    } `json:"targets"`
   } `json:"packages"`
   Resolve *struct{
    Root string `json:"root"`
    Nodes []struct{ID string `json:"id"`;Dependencies []string `json:"dependencies"`;Deps []json.RawMessage `json:"deps"`} `json:"nodes"`
   } `json:"resolve"`
  }
  if json.Unmarshal(metadataRaw,&metadata)!=nil||metadata.WorkspaceRoot!=crate||metadata.TargetDirectory!=filepath.Join(crate,"target")||
   len(metadata.Packages)!=1||len(metadata.WorkspaceMembers)!=1||len(metadata.WorkspaceDefaultMembers)!=1||
   metadata.Resolve==nil||len(metadata.Resolve.Nodes)!=1{t.Fatalf("unexpected actual generated Cargo graph: %s",metadataRaw)}
  pkg:=metadata.Packages[0];node:=metadata.Resolve.Nodes[0]
  if pkg.Source!=nil||len(pkg.Dependencies)!=0||pkg.ManifestPath!=filepath.Join(crate,"Cargo.toml")||len(pkg.Targets)!=1||
   pkg.ID==""||pkg.ID!=metadata.WorkspaceMembers[0]||pkg.ID!=metadata.WorkspaceDefaultMembers[0]||pkg.ID!=metadata.Resolve.Root||pkg.ID!=node.ID||
   len(node.Dependencies)!=0||len(node.Deps)!=0{t.Fatal("generated Cargo graph is not the sole actual root package")}
  target:=pkg.Targets[0]
  if len(target.Kind)!=1||target.Kind[0]!="bin"||len(target.CrateTypes)!=1||target.CrateTypes[0]!="bin"||target.SrcPath!=filepath.Join(crate,"src","main.rs"){
   t.Fatal("different actual executable target, dependency or build script")
  }
  required:=[]string{"src/main.rs"}
  for _,row:=range manifest.Files{required=append(required,row.Rust)}
  if crate==readable{required=append(required,readableWrappers...)}else{
   for _,match:=range legacyRoots{required=append(required,"src/"+match[1]+".rs")}
  }
  for _,profile:=range []string{"debug","release"}{
   privateCargoConfigAbsent()
   build:=[]string{"build","--offline","--locked","--jobs","1","--message-format=json-render-diagnostics"}
   if profile=="release"{build=append(build,"--release")}
   messages,_:=run("actual generated Cargo "+profile,crate,rustEnv,0,120*time.Second,cargo,build...)
   binary:=""
   for _,line:=range bytes.Split(bytes.TrimSpace(messages),[]byte{'\n'}){
    var msg struct{Reason,Executable string;ManifestPath string `json:"manifest_path"`;Fresh bool;Target struct{Kind []string}}
    if err=json.Unmarshal(line,&msg);err!=nil{t.Fatalf("invalid actual Cargo message: %v",err)}
    if msg.Reason=="compiler-artifact"&&msg.Executable!=""&&len(msg.Target.Kind)==1&&msg.Target.Kind[0]=="bin"{
     if binary!=""||msg.Fresh||msg.ManifestPath!=filepath.Join(crate,"Cargo.toml")||filepath.Dir(msg.Executable)!=filepath.Join(crate,"target",profile){t.Fatal("different actual generated executable")}
     binary=msg.Executable
    }
   }
   if binary==""{t.Fatal("missing actual freshly linked generated executable")}
   if info,err:=os.Lstat(binary);err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical generated executable")}
   if actual,err:=filepath.EvalSymlinks(binary);err!=nil||actual!=binary{t.Fatal("different actual generated binary owner")}
   if info,err:=os.Lstat(binary+".d");err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical selected dep-info")}
   dep,err:=os.ReadFile(binary+".d");if err!=nil{t.Fatal(err)}
   for _,path:=range required{
    ok,err:=typedIRBitsDepInfoHasMain(dep,crate,binary,filepath.Join(crate,filepath.FromSlash(path)))
    if err!=nil||!ok{t.Fatalf("missing exact linked generated prerequisite %s: %v",path,err)}
   }
   if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("Rust run cwd not empty")}
   stdout,stderr:=run("actual generated command "+profile,empty,runEnv,0,10*time.Second,binary)
   if !bytes.Equal(stdout,nativeOut)||!bytes.Equal(stderr,nativeErr){t.Fatalf("different current native/generated stream %s: %q %q",profile,stdout,stderr)}
   recheckGenerated()
   checkInput()
  }
 }
 checkInput()
 if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("runtime cwd changed after qualification")}
 if entries,err:=os.ReadDir(runtimePath);err!=nil||len(entries)!=0{t.Fatal("runtime executable path changed after qualification")}
}
