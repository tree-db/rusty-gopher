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

// Fresh source-only production CLI qualification of the combined layout.
// It verifies that readable module aliases become actual local-template
// reservations, not textual substitutions. No fixture executable is built.
func TestTypedIRCombinedReadableCurrentSource(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
  t.Skip("exact combined readable CLI SDK profile unavailable")
 }
 work,err:=filepath.Abs(t.TempDir());if err!=nil{t.Fatal(err)}
 work,err=filepath.EvalSymlinks(work);if err!=nil||!filepath.IsAbs(work){t.Fatal("noncanonical source qualification root",err)}
 repo,err:=filepath.Abs(filepath.Join("..",".."));if err!=nil{t.Fatal(err)}
 for _,path:=range []string{"cli.go","go.mod"}{
  if info,err:=os.Lstat(filepath.Join(repo,path));err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual current CLI build input",path)}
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
 home,input:=filepath.Join(work,"home"),filepath.Join(work,"input")
 for _,dir:=range []string{home,input}{if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
 goCache:=os.Getenv("GOCACHE")
 if !filepath.IsAbs(goCache){
  raw,_:=run("normal Go cache",repo,os.Environ(),0,15*time.Second,goBin,"env","GOCACHE")
  goCache=strings.TrimSpace(string(raw))
 }
 if !filepath.IsAbs(goCache){goCache=filepath.Join(home,"go-cache")}
 goEnv:=[]string{"PATH="+filepath.Join(runtime.GOROOT(),"bin"),"GOROOT="+runtime.GOROOT(),"HOME="+home,
  "GOCACHE="+goCache,"GOENV=off","GOTOOLCHAIN=local","GOWORK=off","GO111MODULE=on","GOOS=linux","GOARCH=amd64","GOAMD64=v1",
  "CGO_ENABLED=0","GOPROXY=off","GOSUMDB=off","GOFLAGS=","LC_ALL=C"}
 compiler:=filepath.Join(work,"actual-current-go2rust")
 run("fresh actual production CLI",repo,goEnv,0,120*time.Second,goBin,"build","-buildvcs=false","-trimpath","-o",compiler,".")
 if info,err:=os.Lstat(compiler);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual freshly linked production CLI")}

 const module="example.test/combined_readable"
 files:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import (
 left "example.test/combined_readable/left/util"
 right "example.test/combined_readable/right/util"
)
func main(){
 right_util := left.Value(3)
 { right_util := right.Value(right_util); println(right_util) }
 println(right_util)
}
`,
  "left/util/value.go":`package util
func Value(rawCount int)int{
 adjustedCount:=rawCount+1
 return privateHelper(adjustedCount)
}
`,
  "left/util/helper.go":"package util\nfunc privateHelper(n int)int{return n*2}\n",
  "right/util/value.go":"package util\nfunc Value(rawCount int)int{return rawCount+5}\n",
 }
 for path,raw:=range files{
  dst:=filepath.Join(input,filepath.FromSlash(path))
  if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
  if err=os.WriteFile(dst,[]byte(raw),0600);err!=nil{t.Fatal(err)}
 }
 readFile:=func(dir,path string)[]byte{
  t.Helper()
  full:=filepath.Join(dir,filepath.FromSlash(path))
  if info,err:=os.Lstat(full);err!=nil||!info.Mode().IsRegular(){t.Fatalf("missing actual readable source %s: %v",path,err)}
  data,err:=os.ReadFile(full);if err!=nil{t.Fatal(err)}
  return data
 }
 args:=[]string{"translate","--source",input,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none"}
 type profile struct{label,layout,dir string}
 profiles:=[]profile{
  {"default","",filepath.Join(work,"default")},
  {"locals","readable-locals",filepath.Join(work,"locals")},
  {"modules","readable-modules",filepath.Join(work,"modules")},
  {"combined","readable",filepath.Join(work,"combined")},
 }
 for _,p:=range profiles{
  actual:=append(append([]string(nil),args...),"--out",p.dir)
  if p.layout!=""{actual=append(actual,"--rust-layout",p.layout)}
  run("actual production "+p.label+" source",input,goEnv,0,60*time.Second,compiler,actual...)
 }
 defaultManifest:=readFile(profiles[0].dir,"go2rust-manifest.json")
 var manifest struct{Schema,Backend string;Files []Entry}
 if json.Unmarshal(defaultManifest,&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=len(files)-1{
  t.Fatalf("different actual default source receipt: %s",defaultManifest)
 }
 for _,p:=range profiles[1:]{if !bytes.Equal(defaultManifest,readFile(p.dir,"go2rust-manifest.json")){t.Fatal("readable profile changed actual source ownership",p.label)}}
 packageByFile:=map[string]string{"main.go":module,"left/util/value.go":module+"/left/util","left/util/helper.go":module+"/left/util","right/util/value.go":module+"/right/util"}
 seen:=make(map[string]bool)
 abi:=regexp.MustCompile("\\b(?:pub fn|pub static(?: mut)?) (s_[0-9]+_[a-zA-Z0-9_]+)\\b")
 for _,row:=range manifest.Files{
  path,ok:=packageByFile[row.Go]
  if !ok||seen[row.Go]||row.Package!=path||row.Role!="production"||row.Rust!="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(files[row.Go]))){
   t.Fatalf("different actual source mapping: %+v",row)
  }
  seen[row.Go]=true
  names:=abi.FindAllStringSubmatch(string(readFile(profiles[0].dir,row.Rust)),-1)
  if len(names)==0{t.Fatal("missing actual default unqualified ABI",row.Go)}
  for _,p:=range profiles[1:]{
   body:=readFile(p.dir,row.Rust)
   next:=abi.FindAllStringSubmatch(string(body),-1)
   if len(next)!=len(names)||readableLocalRawControl(string(body)){t.Fatal("different actual generated ABI or raw local marker",p.label,row.Go)}
   for i:=range names{if names[i][1]!=next[i][1]{t.Fatal("different unqualified callable ABI",p.label,row.Go)}}
  }
 }
 rootDefault,rootLocals:=readFile(profiles[0].dir,"src/main.rs"),readFile(profiles[1].dir,"src/main.rs")
 rootModules,rootCombined:=readFile(profiles[2].dir,"src/main.rs"),readFile(profiles[3].dir,"src/main.rs")
 if !bytes.Equal(rootDefault,rootLocals)||!bytes.Equal(rootModules,rootCombined)||bytes.Equal(rootDefault,rootModules){
  t.Fatal("combined layout did not preserve the appropriate ordinary module root")
 }
 for _,alias:=range []string{"combined_readable","left_util","right_util"}{
  if strings.Count(string(rootCombined),"pub mod "+alias+";\n")!=1{t.Fatal("missing actual combined root alias",alias)}
  if !bytes.Equal(readFile(profiles[2].dir,"src/"+alias+".rs"),readFile(profiles[3].dir,"src/"+alias+".rs")){
   t.Fatal("combined local names changed actual module wrapper",alias)
  }
 }
 bodyDefault:=readFile(profiles[0].dir,"src/go/main.rs")
 bodyLocals:=readFile(profiles[1].dir,"src/go/main.rs")
 bodyModules:=readFile(profiles[2].dir,"src/go/main.rs")
 bodyCombined:=readFile(profiles[3].dir,"src/go/main.rs")
 legacyLocal:=regexp.MustCompile("let mut v_[0-9]+_g_right_util: i64")
 if len(legacyLocal.FindAll(bodyDefault,-1))!=2||len(legacyLocal.FindAll(bodyModules,-1))!=2||legacyLocal.Match(bodyLocals)||legacyLocal.Match(bodyCombined){
  t.Fatal("ordinary default/modules-only local names not preserved")
 }
 // Both local bindings have the same actual Go spelling. In locals-only
 // mode the first is free. In combined mode the real qualified module
 // alias appears in the typed emission template and is reserved.
 if !bytes.Contains(bodyLocals,[]byte("let mut right_util: i64"))||!bytes.Contains(bodyLocals,[]byte("let mut right_util_2: i64"))||
  bytes.Contains(bodyCombined,[]byte("let mut right_util: i64"))||
  !bytes.Contains(bodyCombined,[]byte("let mut right_util_2: i64"))||!bytes.Contains(bodyCombined,[]byte("let mut right_util_3: i64")){
  t.Fatalf("combined actual alias/shadow reservation differs: locals=%s combined=%s",bodyLocals,bodyCombined)
 }
 for _,body:=range [][]byte{bodyModules,bodyCombined}{
  if !regexp.MustCompile("crate::left_util::s_[0-9]+_g_Value\\b").Match(body)||
   !regexp.MustCompile("crate::right_util::s_[0-9]+_g_Value\\b").Match(body){t.Fatal("combined actual cross-package qualified calls missing")}
 }
 for _,p:=range profiles[2:]{
  left:=readFile(p.dir,"src/go/left/util/value.rs")
  if !regexp.MustCompile("crate::left_util::s_[0-9]+_g_privateHelper\\b").Match(left){
   t.Fatal("actual private cross-file call lost readable package alias",p.label)
  }
  if p.label=="combined"&&(!bytes.Contains(left,[]byte("mut raw_count: i64"))||!bytes.Contains(left,[]byte("let mut adjusted_count: i64"))){
   t.Fatal("actual combined readable parameter/local names missing")
  }
 }
 // Readable unit mode now reaches selection. This input deliberately has
 // no test files. The incompatible source map still fails before selection.
 for _,tc:=range []struct{flags []string;code,detail string}{
  {[]string{"--rust-source-map"},"typed-ir-readable","requires an ordinary command"},
  {[]string{"--tests","unit"},"typed-ir-source","selected Go package has no original test source files"},
 }{
  bad:=tc.flags
  rejected:=filepath.Join(work,"rejected-"+strings.TrimPrefix(bad[0],"--"))
  actual:=append(append([]string(nil),args...),"--out",rejected,"--rust-layout","readable")
  _,stderr:=run("actual combined incompatible profile",input,goEnv,2,60*time.Second,compiler,append(actual,bad...)...)
  var failure struct{Code,Detail string}
  if json.Unmarshal(stderr,&failure)!=nil||failure.Code!=tc.code||!strings.Contains(failure.Detail,tc.detail){
   t.Fatalf("different actual combined profile refusal: %s",stderr)
  }
  if _,err:=os.Lstat(rejected);!os.IsNotExist(err){t.Fatal("refused combined profile wrote output")}
 }
 for path,raw:=range files{if !bytes.Equal(readFile(input,path),[]byte(raw)){t.Fatal("actual checked input changed",path)}}
}
