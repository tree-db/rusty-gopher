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

// This checker compares an independent fixture expectation against the
// physical pre-Cargo census. A digest-stable extra file is not admitted.
func readableModuleQualificationExactRoster(expected map[string]bool,actual map[string][32]byte)error{
 for path:=range expected{if _,ok:=actual[path];!ok{return fmt.Errorf("missing expected generated qualification file %s",path)}}
 for path:=range actual{if !expected[path]{return fmt.Errorf("unexpected generated qualification file %s",path)}}
 return nil
}

func TestTypedIRReadableModuleQualificationRosterControls(t *testing.T){
 expected:=map[string]bool{"Cargo.lock":true,"src/readable.rs":true}
 actual:=map[string][32]byte{"Cargo.lock":{},"src/readable.rs":{}}
 if err:=readableModuleQualificationExactRoster(expected,actual);err!=nil{t.Fatal(err)}
 actual["src/ir_pkg_1_g_legacy.rs"]=[32]byte{}
 if err:=readableModuleQualificationExactRoster(expected,actual);err==nil||!strings.Contains(err.Error(),"unexpected generated qualification file"){
  t.Fatal("extra legacy wrapper accepted",err)
 }
 delete(actual,"src/ir_pkg_1_g_legacy.rs")
 delete(actual,"Cargo.lock")
 if err:=readableModuleQualificationExactRoster(expected,actual);err==nil||!strings.Contains(err.Error(),"missing expected generated qualification file"){
  t.Fatal("missing fixed output accepted",err)
 }
}

// Both independent complete commands use this exact ordinary CLI,
// native and Go-free generated Rust custody. Keep fixture-specific
// source/alias checks separate from the shared physical build proof.
type typedIRReadableNamingParityFixture struct{
 layout string
 source map[string]string
 sourceLoader func(*testing.T)map[string]string // optional pinned input, after host eligibility
 aliases map[string]string
 packages map[string]string
 expectedStderr string
 expectedExit int // ordinary success (zero default) or canonical fatal (2)
 retainedNative *typedIRReadableRetainedNativeObservation
 observeBothLayouts bool // source outcomes before native; runtime layouts isolated after common source proof
 freshCheckedOrdinaryAssets bool // exact independent current source re-emission, before fresh native and both layouts/profiles
 verifySources func(*testing.T,func(string,string)[]byte,string,string)
 verifyCheckedSources func(*testing.T,string,[]string,func(string,string)[]byte,string,string) // exact same physical input, source-only
}

// An independently reviewed, exact earlier native outcome. The original
// native program is not executed by this retained-native continuation.
// No native binary or separately archived transcript digest is claimed.
type typedIRReadableRetainedNativeObservation struct {
 jobID uint64
 head string
 sourcePath,sourceSHA256 string
 status int
 stdout,stderr string
 canonicalChannel bool
 canonicalStockFmt bool
}

func typedIRReadableNamingFixtureSource(t *testing.T,fixture typedIRReadableNamingParityFixture)map[string]string{
 t.Helper()
 source:=fixture.source
 if fixture.sourceLoader!=nil{source=fixture.sourceLoader(t)}
 if len(source)<2||len(fixture.packages)!=len(source)-1{t.Fatal("different actual readable source loader contract")}
 return source
}

func TestTypedIRReadableNamingFixtureSourceControls(t *testing.T){
 static:=map[string]string{"go.mod":"module example.test/fixture\n","main.go":"package main\n"}
 packages:=map[string]string{"main.go":"example.test/fixture"}
 got:=typedIRReadableNamingFixtureSource(t,typedIRReadableNamingParityFixture{source:static,packages:packages})
 if len(got)!=len(static)||got["main.go"]!=static["main.go"]{t.Fatal("different static fixture input")}
 calls:=0
 got=typedIRReadableNamingFixtureSource(t,typedIRReadableNamingParityFixture{packages:packages,sourceLoader:func(*testing.T)map[string]string{calls++;return static}})
 if calls!=1||len(got)!=len(static)||got["main.go"]!=static["main.go"]{t.Fatal("different lazy fixture input")}
}

// Existing independently qualified readable-module regression. Its
// original input bytes and source/call checks remain unchanged.
func TestTypedIRReadableModuleCurrentCLIParity(t *testing.T){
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
 aliases:=map[string]string{module:"lexical_graph_demo",module+"/alpha/format":"alpha_format_codec",module+"/beta/format":"beta_format_codec",module+"/storage":"pkg_go_memory"}
 actualPackages:=map[string]string{"main.go":module,"sequence.go":module,"alpha/format/pack.go":module+"/alpha/format","alpha/format/helper.go":module+"/alpha/format","beta/format/factory.go":module+"/beta/format","storage/memory.go":module+"/storage"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable-modules",source:source,aliases:aliases,packages:actualPackages,expectedStderr:"7 12 6 13\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
 left:=readFile(readable,"src/go/alpha/format/pack.rs")
 main:=readFile(readable,"src/go/main.rs")
 if !regexp.MustCompile("crate::alpha_format_codec::s_[0-9]+_g_twice\\b").Match(left)||
  !regexp.MustCompile("crate::alpha_format_codec::s_[0-9]+_g_Pack\\b").Match(main)||
  !regexp.MustCompile("crate::beta_format_codec::s_[0-9]+_g_Factory\\b").Match(main)||
  !regexp.MustCompile("crate::pkg_go_memory::s_[0-9]+_g_Value\\b").Match(main){
  t.Fatal("actual readable qualified callsites missing")
 }
  },
 })
}

// Fresh combined layout command, distinct from the source-only combined
// four-profile test and from the previous module-only runtime fixture.
func TestTypedIRCombinedReadableCurrentCLIParity(t *testing.T){
 const module="example.test/combined_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import (
 east "example.test/combined_live/east/stream"
 west "example.test/combined_live/west/stream"
)
var initial = east.Encode(3)
func main(){
 west_stream_counter := initial
 apply := west.Make(west_stream_counter)
 { west_stream_counter := apply(5); println(west_stream_counter) }
 total := 0
 for n:=range sequence { total += n }
 println(west_stream_counter,total)
}
`,
  "sequence.go":`package main
func sequence(yield func(int)bool){
 for n:=2;n<5;n++ {if !yield(n){return}}
}
`,
  "east/stream/encode.go":"package counter\nfunc Encode(n int)int{return twice(n)+1}\n",
  "east/stream/private.go":"package counter\nfunc twice(n int)int{return n*2}\n",
  "west/stream/factory.go":"package counter\nfunc Make(seed int)func(int)int{return func(delta int)int{return seed+delta}}\n",
 }
 aliases:=map[string]string{module:"combined_live",module+"/east/stream":"east_stream_counter",module+"/west/stream":"west_stream_counter"}
 packages:=map[string]string{"main.go":module,"sequence.go":module,"east/stream/encode.go":module+"/east/stream","east/stream/private.go":module+"/east/stream","west/stream/factory.go":module+"/west/stream"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,expectedStderr:"12\n7 9\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   east:=readFile(readable,"src/go/east/stream/encode.rs")
   now:=readFile(readable,"src/go/main.rs")
   old:=readFile(plain,"src/go/main.rs")
   if !regexp.MustCompile("crate::east_stream_counter::s_[0-9]+_g_twice\\b").Match(east)||
    !regexp.MustCompile("crate::east_stream_counter::s_[0-9]+_g_Encode\\b").Match(now)||
    !regexp.MustCompile("crate::west_stream_counter::s_[0-9]+_g_Make\\b").Match(now){
    t.Fatal("actual combined qualified callsites missing")
   }
   // The actual range callback selects Place storage for this
   // function. Match its exact declared storage type in both layouts;
   // the naming profile must not hide or change that representation.
   legacy:=regexp.MustCompile("let mut v_[0-9]+_g_west_stream_counter: crate::go_memory::Place<i64>")
   if len(legacy.FindAll(old,-1))!=2||legacy.Match(now)||
    bytes.Contains(now,[]byte("let mut west_stream_counter: crate::go_memory::Place<i64>"))||
    bytes.Count(now,[]byte("let mut west_stream_counter_2: crate::go_memory::Place<i64>"))!=1||
    bytes.Count(now,[]byte("let mut west_stream_counter_3: crate::go_memory::Place<i64>"))!=1||
    readableLocalRawControl(string(now)){
    t.Fatalf("actual combined module alias/shadow bindings differ: %s",now)
   }
  },
 })
}

// The fresh checked entry's source module, package export and final
// executable call are independently linked. Private stock startup calls
// may precede that call, but cannot replace or follow it.
func typedIRFreshOrdinaryEntrySourceMatches(root,wrapper,leaf,module,symbol string)(string,string,bool){
 if module==""||symbol==""||strings.Count(root,"fn main() {\n")!=1||strings.Count(root,"pub mod "+module+";\n")!=1{return "","",false}
 defs:=regexp.MustCompile("(?m)^pub fn "+regexp.QuoteMeta(symbol)+"\\(")
 if len(defs.FindAllStringIndex(leaf,-1))!=1||len(defs.FindAllStringIndex(wrapper,-1))!=0{return "","",false}
 exported:=regexp.MustCompile("(?m)^pub use self::([a-zA-Z_][a-zA-Z0-9_]*)::"+regexp.QuoteMeta(symbol)+";$").FindAllStringSubmatch(wrapper,-1)
 if len(exported)!=1||strings.Count(wrapper,"#[path = \"go/main.rs\"]\nmod "+exported[0][1]+";\n")!=1{return "","",false}
 call:="    crate::"+module+"::"+symbol+"();\n"
 start:=strings.Index(root,"fn main() {\n")+len("fn main() {\n")
 if strings.Count(root,call)!=1||!strings.HasSuffix(root[start:],call+"}\n"){return "","",false}
 return call,exported[0][0],true
}

func typedIRReadableNamingCurrentCLIParity(t *testing.T,fixture typedIRReadableNamingParityFixture){
 t.Helper()
 if fixture.expectedExit!=0&&fixture.expectedExit!=2{t.Fatal("different ordinary runtime exit contract")}
 if fixture.freshCheckedOrdinaryAssets&&(!fixture.observeBothLayouts||fixture.retainedNative!=nil||fixture.expectedExit!=0){t.Fatal("different fresh checked ordinary whole-command contract")}
 if (fixture.layout!="readable-modules"&&fixture.layout!="readable")||
  (!fixture.freshCheckedOrdinaryAssets&&(fixture.verifySources==nil)==(fixture.verifyCheckedSources==nil))||
  (fixture.freshCheckedOrdinaryAssets&&fixture.verifySources!=nil&&fixture.verifyCheckedSources!=nil)||len(fixture.aliases)==0||
  (fixture.sourceLoader==nil&&(len(fixture.source)<2||len(fixture.packages)!=len(fixture.source)-1))||
  (fixture.sourceLoader!=nil&&(fixture.source!=nil||len(fixture.packages)==0)){
  t.Fatal("different ordinary readable fixture qualification contract")
 }
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
  t.Skip("exact readable module SDK profile unavailable")
 }
 rustup,err:=exec.LookPath("rustup")
 if err!=nil{t.Skip("optional Rust host toolchain manager unavailable")}
 runOn:=func(t *testing.T,label,cwd string,env []string,want int,limit time.Duration,bin string,args ...string)([]byte,[]byte){
  t.Helper()
  ctx,cancel:=context.WithTimeout(context.Background(),limit);defer cancel()
  cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
  var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
  err:=cmd.Run();status:=0
  if e,ok:=err.(*exec.ExitError);ok{status=e.ExitCode()}else if err!=nil{status=-1}
  if status!=want||ctx.Err()!=nil{t.Fatalf("%s exit %d wanted %d: %v %v\n%s",label,status,want,err,ctx.Err(),stderr.Bytes())}
  return out.Bytes(),stderr.Bytes()
 }
 run:=func(label,cwd string,env []string,want int,limit time.Duration,bin string,args ...string)([]byte,[]byte){return runOn(t,label,cwd,env,want,limit,bin,args...)}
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
 // Lazy upstream source loading is deliberately after all pinned
 // host/Rust/link-tool eligibility checks above. Ordinary static
 // fixtures still use precisely their original input maps.
 source:=typedIRReadableNamingFixtureSource(t,fixture)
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
 for path,raw:=range source{
  dst:=filepath.Join(input,filepath.FromSlash(path))
  if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
  if err=os.WriteFile(dst,[]byte(raw),0600);err!=nil{t.Fatal(err)}
 }
 checkInputOn:=func(t *testing.T){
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
 checkInput:=func(){checkInputOn(t)}
 checkInput()
 args:=[]string{"translate","--source",input,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none"}
 plain,readable,rejected:=filepath.Join(work,"plain crate"),filepath.Join(work,"readable crate"),filepath.Join(work,"rejected")
 defaultArgs:=append(append([]string(nil),args...),"--out",plain)
 readableArgs:=append(append([]string(nil),args...),"--out",readable,"--rust-layout",fixture.layout)
 if fixture.observeBothLayouts{
  defaultEntered,defaultComplete:=false,false
  readableEntered,readableComplete:=false,false
  defaultOK:=t.Run("default-source",func(st *testing.T){
   defaultEntered=true
   runOn(st,"actual default production CLI",input,goEnv,0,60*time.Second,compiler,defaultArgs...)
   defaultComplete=true
  })
  checkInput()
  readableOK:=t.Run("readable-source",func(st *testing.T){
   readableEntered=true
   runOn(st,"actual readable naming production CLI",input,goEnv,0,60*time.Second,compiler,readableArgs...)
   readableComplete=true
  })
  checkInput()
  t.Logf("actual source outcomes default=%t entered=%t completed=%t readable=%t entered=%t completed=%t; native authorized only when both admit",defaultOK,defaultEntered,defaultComplete,readableOK,readableEntered,readableComplete)
  if !defaultOK||!readableOK||!defaultEntered||!defaultComplete||!readableEntered||!readableComplete{t.FailNow()}
 }else{
  run("actual default production CLI",input,goEnv,0,60*time.Second,compiler,defaultArgs...)
  run("actual readable naming production CLI",input,goEnv,0,60*time.Second,compiler,readableArgs...)
 }
 _,refusal:=run("actual readable naming source-map exclusion",input,goEnv,2,60*time.Second,compiler,append(append([]string(nil),args...),"--out",rejected,"--rust-layout",fixture.layout,"--rust-source-map")...)
 var refusalDetail struct{Code,Detail string}
 if json.Unmarshal(refusal,&refusalDetail)!=nil||refusalDetail.Code!="typed-ir-"+fixture.layout||!strings.Contains(refusalDetail.Detail,"source-map profile"){t.Fatalf("different actual opt-in exclusion: %s",refusal)}
 if _,err=os.Lstat(rejected);!os.IsNotExist(err){t.Fatal("refused opt-in wrote output")}
 readFileOn:=func(t *testing.T,dir,path string)[]byte{
  t.Helper()
  full:=filepath.Join(dir,filepath.FromSlash(path))
  if info,err:=os.Lstat(full);err!=nil||!info.Mode().IsRegular(){t.Fatalf("missing actual source %s: %v",path,err)}
  raw,err:=os.ReadFile(full);if err!=nil{t.Fatal(err)}
  return raw
 }
 readFile:=func(dir,path string)[]byte{return readFileOn(t,dir,path)}
 defaultManifest,readableManifest:=readFile(plain,"go2rust-manifest.json"),readFile(readable,"go2rust-manifest.json")
 var manifest struct{Schema,Backend string;Files []Entry}
 if !bytes.Equal(defaultManifest,readableManifest)||json.Unmarshal(readableManifest,&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=len(source)-1{
  t.Fatal("default/readable actual source ownership differs")
 }
 aliases,actualPackages:=fixture.aliases,fixture.packages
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
 // Independently derive the default wrapper names from this fixture's
 // actual checked package identities, not the output file census or an
 // arbitrary package ID literal. The readable names remain constrained
 // by the four explicit source-path expectations above.
 loadChecked:=func()(*IRProgram,*typedIRInstanceBindings){
  if fixture.freshCheckedOrdinaryAssets{
   // This sequential fixture uses the exact same CLI environment, even
   // when ordinary stock package ownership depends on it.
   original:=os.Environ()
   apply:=func(env []string){os.Clearenv();for _,entry:=range env{name,value,ok:=strings.Cut(entry,"=");if !ok||os.Setenv(name,value)!=nil{t.Fatal("cannot apply exact ordinary command environment",name)}}}
   defer apply(original);apply(goEnv)
  }
  checked,err:=loadTypedIR(input,".","omit")
  if err!=nil||checked==nil||checked.Compiler==nil||checked.archiveSource!=nil{t.Fatal("different actual checked fixture profile",err)}
  bindings,_:=typedIRLocalReusablePrepare(t,checked)
  return checked,bindings
 }
 checked,bindings:=loadChecked()
 checkedPlan,err:=planTypedIRReadableModules(checked,bindings,nil,nil)
 if err!=nil||len(checkedPlan.packages)!=len(aliases){t.Fatal("different actual checked package roster",err)}
 legacyEmitter:=irRustEmitter{p:checked}
 legacyExpected:=make(map[string]bool)
 var legacyWrappers []string
 for id,alias:=range checkedPlan.packages{
  path:=checked.Packages[id].Path
  if want,ok:=aliases[path];!ok||want!=alias{t.Fatal("different independently checked readable package owner",path,alias)}
  name:=legacyEmitter.packageName(id)
  if legacyExpected[name]{t.Fatal("duplicate independently checked legacy package",name)}
  legacyExpected[name]=true
  legacyWrappers=append(legacyWrappers,"src/"+name+".rs")
 }
 for _,match:=range legacyRoots{
  if !legacyExpected[match[1]]{t.Fatal("unexpected actual default root wrapper",match[1])}
  delete(legacyExpected,match[1])
 }
 if len(legacyExpected)!=0{t.Fatal("actual default root omitted checked package wrappers")}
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
 if fixture.verifyCheckedSources!=nil{fixture.verifyCheckedSources(t,input,goEnv,readFile,plain,readable)}else if fixture.verifySources!=nil{fixture.verifySources(t,readFile,plain,readable)}
 // Re-emit from the actual checked physical input, not from an output
 // listing, to authenticate both complete crates before the fresh native
 // reference. The extra stock assets must be independently selected by
 // the same ordinary source graph. No guessed filename or arbitrary output
 // becomes a permitted dependency, and no absent asset is synthesized.
 checkedAssets:=map[string]map[string][32]byte{}
 checkCheckedAssets:=func(t *testing.T,dir string,allowTarget bool){
  t.Helper()
  expected:=checkedAssets[dir]
  if len(expected)==0{t.Fatal("missing independent checked ordinary source assets")}
  seen:=map[string]bool{}
  if actual,err:=filepath.EvalSymlinks(dir);err!=nil||actual!=dir{t.Fatal("different generated crate owner",err)}
  if err:=filepath.WalkDir(dir,func(path string,entry os.DirEntry,walkErr error)error{
   if walkErr!=nil{return walkErr}
   if path==dir{return nil}
   if entry.Type()&os.ModeSymlink!=0{return fmt.Errorf("generated symlink %s",path)}
   rel,err:=filepath.Rel(dir,path);if err!=nil||!filepath.IsLocal(rel){return fmt.Errorf("different local generated asset path %s",path)}
   if allowTarget&&rel=="target"&&entry.IsDir(){return filepath.SkipDir}
   if entry.Name()==".cargo"||entry.Name()=="build.rs"||entry.Name()=="target"||entry.Name()=="Cargo.toml"&&rel!="Cargo.toml"{return fmt.Errorf("unexpected generated Cargo input %s",path)}
   if entry.IsDir(){return nil}
   info,err:=entry.Info();if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("nonregular generated input %s",path)}
   name:=filepath.ToSlash(rel);raw,err:=os.ReadFile(path);want,ok:=expected[name]
   if err!=nil||!ok||seen[name]||sha256.Sum256(raw)!=want{return fmt.Errorf("different independently checked ordinary generated asset %s",name)}
   seen[name]=true;return nil
  });err!=nil||len(seen)!=len(expected){t.Fatal("different complete independently checked ordinary generated asset roster",err)}
 }
 if fixture.freshCheckedOrdinaryAssets{
  for _,dir:=range []string{plain,readable}{
   checkedAssets[dir]=func()map[string][32]byte{
    original:=os.Environ()
    apply:=func(env []string){os.Clearenv();for _,entry:=range env{name,value,ok:=strings.Cut(entry,"=");if !ok||os.Setenv(name,value)!=nil{t.Fatal("cannot apply exact ordinary re-emission environment",name)}}}
    defer apply(original);apply(goEnv)
    p,err:=loadTypedIR(input,".","omit")
    if err!=nil||p==nil||p.Compiler==nil||p.Entry==0||p.archiveSource!=nil{t.Fatal("different actual checked ordinary command source",err)}
    p.Compiler.typedIRReadableLocals=dir==readable&&fixture.layout=="readable"
    p.Compiler.typedIRReadableModules=dir==readable
    planner,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||planner==nil||stock==nil||!stock.matches(p,planner)||verifyTypedIR(p)!=nil{t.Fatal("different actual independently checked ordinary preparation",err)}
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Decl==nil||entry.Decl.Name.Name!="main"||entry.File==0||int(entry.File)>=len(p.Files)||p.Files[entry.File].Path!="main.go"{t.Fatal("different actual checked executable entry")}
    owner:=p.SourcePackage(entry.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil||entry.Symbol==0||int(entry.Symbol)>=len(p.Symbols)||owner.Info.Defs[entry.Decl.Name]!=p.Symbols[entry.Symbol].Object||owner.Type.Scope().Lookup("main")!=p.Symbols[entry.Symbol].Object{t.Fatal("different original checked entry object")}
    if err=emitTypedIR(p,planner);err!=nil{t.Fatal("different actual independently checked ordinary source emission",err)}
    out:=map[string][32]byte{}
    for name,raw:=range p.Compiler.files{
     if !filepath.IsLocal(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||
       !(name=="Cargo.toml"||name=="Cargo.lock"||name=="LICENSE-Go"||name=="PATENTS-Go"||strings.HasPrefix(name,"go2rust-")&&strings.HasSuffix(name,".json")||strings.HasPrefix(name,"src/")&&strings.HasSuffix(name,".rs")){t.Fatal("different independently selected ordinary generated asset",name)}
     out[name]=sha256.Sum256(raw)
    }
    for _,name:=range []string{"Cargo.toml","Cargo.lock","LICENSE-Go","PATENTS-Go","go2rust-manifest.json","go2rust-typed-ir.json","src/main.rs","src/go/main.rs"}{if _,ok:=out[name];!ok{t.Fatal("missing required exact ordinary generated asset",name)}}
    emitter:=irRustEmitter{p:p}
    symbol:=emitter.unqualified(entry.Symbol)
    root:=string(p.Compiler.files["src/main.rs"]);leaf:=string(p.Compiler.files["src/go/main.rs"])
    wrapper:="";if dir==plain{if len(legacyWrappers)==1{wrapper=strings.TrimSuffix(strings.TrimPrefix(legacyWrappers[0],"src/"),".rs")}}else if len(readableWrappers)==1{wrapper=strings.TrimSuffix(strings.TrimPrefix(readableWrappers[0],"src/"),".rs")}
    wrapped:=string(p.Compiler.files["src/"+wrapper+".rs"])
    call,export,ok:=typedIRFreshOrdinaryEntrySourceMatches(root,wrapped,leaf,wrapper,symbol)
    if !ok{t.Fatal("different exact independently checked executable entry/source export")}
    if _,_,accepted:=typedIRFreshOrdinaryEntrySourceMatches(strings.Replace(root,call,"",1),wrapped,leaf,wrapper,symbol);accepted{t.Fatal("copied omitted executable entry accepted")}
    wrong:="pub use self::wrong_source_module::"+symbol+";"
    if _,_,accepted:=typedIRFreshOrdinaryEntrySourceMatches(root,strings.Replace(wrapped,export,wrong,1),leaf,wrapper,symbol);accepted{t.Fatal("copied wrong entry export source accepted")}
    t.Logf("actual independently checked ordinary source layout=%s entry=%s assets=%d",filepath.Base(dir),symbol,len(out))
    return out
   }()
   checkCheckedAssets(t,dir,false)
  }
 }
 checkInput()
 runEnv:=[]string{"PATH="+runtimePath,"HOME="+empty,"TMPDIR="+isolatedTmp,"LC_ALL=C","GOTRACEBACK=none"}
 checkRunIsolation:=func(){
  t.Helper()
  if entries,err:=os.ReadDir(runtimePath);err!=nil||len(entries)!=0{t.Fatal("runtime executable path is not empty")}
  if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("native run cwd not empty")}
 }
 var nativeOut,nativeErr []byte
 if retained:=fixture.retainedNative;retained!=nil{
  // The previous actual first-party test reached its generated-crate
  // roster check only after its native status and both streams passed.
  // Match the independent reviewed source and exact outcome, but do not
  // pretend the native binary or transcript file was retained.
  checkRunIsolation()
  inputRaw,ok:=source[retained.sourcePath]
  if !ok||len(source)!=2||retained.jobID==0||
   !regexp.MustCompile("^[0-9a-f]{40}$").MatchString(retained.head)||
   fmt.Sprintf("%x",sha256.Sum256([]byte(inputRaw)))!=retained.sourceSHA256||
   retained.status!=0||retained.stdout!=""||retained.stderr!=fixture.expectedStderr||
   retained.canonicalChannel==retained.canonicalStockFmt{t.Fatal("different exact retained native source/outcome scope")}
  nativeOut,nativeErr=[]byte(retained.stdout),[]byte(retained.stderr)
  if _,err:=os.Lstat(native);!os.IsNotExist(err){t.Fatal("retained continuation unexpectedly built a native command")}
  t.Logf("retained independently reviewed native outcome: job=%d head=%s source=%s SHA256=%s status=%d stdout=%q stderr=%q; no native executable/transcript file custody, no native replay",retained.jobID,retained.head,retained.sourcePath,retained.sourceSHA256,retained.status,nativeOut,nativeErr)
 }else{
  run("actual new native Go build",input,goEnv,0,120*time.Second,goBin,"build","-buildvcs=false","-trimpath","-mod=readonly","-o",native,".")
  if info,err:=os.Lstat(native);err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual freshly linked native")}
  checkRunIsolation()
  nativeOut,nativeErr=run("fresh native Go command",empty,runEnv,fixture.expectedExit,10*time.Second,native)
  if len(nativeOut)!=0||string(nativeErr)!=fixture.expectedStderr{t.Fatalf("unexpected exact native streams %q %q",nativeOut,nativeErr)}
 }
 if fixture.freshCheckedOrdinaryAssets{for _,crate:=range []string{plain,readable}{checkCheckedAssets(t,crate,false)}}
 qualifyCrate:=func(t *testing.T,crate string){
  t.Helper()
  run:=func(label,cwd string,env []string,want int,limit time.Duration,bin string,args ...string)([]byte,[]byte){return runOn(t,label,cwd,env,want,limit,bin,args...)}
  readFile:=func(dir,path string)[]byte{return readFileOn(t,dir,path)}
  // Inspect the entire physical generated crate before Cargo sees it.
  // Only this root manifest is admitted; build scripts, nested manifests,
  // ambient configs, symlinks and already-generated targets are refused.
  if actual,err:=filepath.EvalSymlinks(crate);err!=nil||actual!=crate{t.Fatal("different generated crate owner",crate,err)}
  census:=func(t *testing.T,allowTarget bool)map[string][32]byte{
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
  before:=census(t,false)
  // The standard ordinary emitter contributes these fixed assets for the
  // exact fixture (no stock import, shared worker, channel, complex,
  // recovery, manual/source map or archive profile). The checked source
  // manifest and layout package names supply the remaining paths.
  expected:=map[string]bool{
   "Cargo.toml":true,"Cargo.lock":true,"go2rust-manifest.json":true,"go2rust-typed-ir.json":true,"LICENSE-Go":true,"PATENTS-Go":true,
   "src/main.rs":true,"src/typed_ir_runtime.rs":true,"src/go_memory.rs":true,"src/go_map.rs":true,"src/go_callable.rs":true,
   "src/go_interface.rs":true,"src/go_interface_std.rs":true,"src/go_fmt_scalar.rs":true,"src/go_string_range.rs":true,"src/go_exit.rs":true,"src/go_memory_types.rs":true,
  }
  addExpected:=func(path string){
   t.Helper()
   if expected[path]{t.Fatal("duplicate independent expected generated file",path)}
   expected[path]=true
  }
  if retained:=fixture.retainedNative;retained!=nil&&retained.canonicalChannel{
   // This one explicit channel source qualification adds exactly the
   // real canonical runtime; neither arbitrary extras nor a missing or
   // counterfeit runtime become a new roster allowance.
   addExpected("src/go_channel.rs")
   if !bytes.Equal(readFile(crate,"src/go_channel.rs"),[]byte(genericTypedChannelRuntime))||
    bytes.Count(readFile(crate,"src/main.rs"),[]byte("mod go_channel;\n"))!=1{
    t.Fatal("different actual canonical emitted channel runtime")
   }
  }
  if retained:=fixture.retainedNative;retained!=nil&&retained.canonicalStockFmt{
   // This exact stock formatter command adds the independently
   // selected iter private startup and no-work receipts, never
   // arbitrary generated extras. Compare canonical checked asset
   // emission against both physically generated CLI layouts.
   assets:=func()map[string][]byte{
    // This test is sequential. Match the exact production CLI's
    // environment rather than the ambient Go test process profile;
    // restore all variables even on an independent source failure.
    original:=os.Environ()
    apply:=func(env []string){
     os.Clearenv()
     for _,entry:=range env{
      name,value,ok:=strings.Cut(entry,"=")
      if !ok||os.Setenv(name,value)!=nil{t.Fatal("cannot apply exact retained stock qualification environment",name)}
     }
    }
    defer apply(original)
    apply(goEnv)
    checked,err:=loadTypedIR(input,".","omit")
    if err!=nil||checked==nil||checked.Compiler==nil{t.Fatal("actual retained stock fmt source graph",err)}
    checked.Compiler.typedIRReadableLocals=crate==readable
    checked.Compiler.typedIRReadableModules=crate==readable
    planner,stock,err:=typedIRErrorsJoinPrepareOrdinary(checked)
    if err!=nil||planner==nil||stock==nil||!stock.matches(checked,planner)||stock.iterStartup==nil{t.Fatal("actual retained stock fmt prepared startup",err)}
    if err=emitTypedIR(checked,planner);err!=nil{t.Fatal("actual retained stock fmt canonical asset emission",err)}
    return checked.Compiler.files
   }()
   // The actual checked formatter's stock private iter initializer
   // is selected; this source has no separate no-work import edge
   // receipt. Its independently prepared absence and the physical
   // census must agree, never silently admit an optional extra.
   const absentNoop="go2rust-stock-noop-init.json"
   if _,exists:=assets[absentNoop];exists{t.Fatal("unexpected independently prepared stock no-work receipt")}
   if _,exists:=before[absentNoop];exists{t.Fatal("unexpected actual stock no-work receipt")}
   for _,asset:=range []string{"src/go_iter_startup.rs","go2rust-stock-iter-init.json"}{
    addExpected(asset)
    want,got:=assets[asset],readFile(crate,asset)
    if len(want)==0||!bytes.Equal(got,want){
     // Diagnostic only: retain strict complete-byte equality and
     // identify the first actual JSON field/byte difference, rather
     // than normalize or silently admit a distinct stock receipt.
     field:="raw"
     x,y:=want,got
     var expectedFields,actualFields map[string]json.RawMessage
     if json.Unmarshal(want,&expectedFields)==nil&&json.Unmarshal(got,&actualFields)==nil{
      for _,key:=range []string{"schema","go_version","goos","goarch","effective_goflags","packages","direct_import_edges"}{
       if !bytes.Equal(expectedFields[key],actualFields[key]){field,x,y=key,expectedFields[key],actualFields[key];break}
      }
     }
     at:=0;for at<len(x)&&at<len(y)&&x[at]==y[at]{at++}
     left:=at-48;if left<0{left=0}
     endX,endY:=at+96,at+96;if endX>len(x){endX=len(x)};if endY>len(y){endY=len(y)}
     t.Fatalf("different actual retained canonical stock startup asset %s field=%s byte=%d expected_len=%d actual_len=%d expected=%q actual=%q",asset,field,at,len(x),len(y),x[left:endX],y[left:endY])
    }
   }
   rootBytes:=readFile(crate,"src/main.rs")
   if bytes.Count(rootBytes,[]byte("mod go_iter_startup;\n"))!=1||bytes.Count(rootBytes,[]byte("crate::go_iter_startup::initialize();\n"))!=1{
    t.Fatal("different actual retained canonical stock startup module/call")
   }
  }
  for _,row:=range manifest.Files{addExpected(row.Rust)}
  wrappers:=legacyWrappers
  if crate==readable{wrappers=readableWrappers}
  for _,path:=range wrappers{addExpected(path)}
  if fixture.freshCheckedOrdinaryAssets{
   checkCheckedAssets(t,crate,false)
   expected=map[string]bool{}
   for path:=range checkedAssets[crate]{expected[path]=true}
  }
  if err:=readableModuleQualificationExactRoster(expected,before);err!=nil{t.Fatal(err)}
  recheckGenerated:=func(t *testing.T){
   t.Helper()
   after:=census(t,true)
   if len(after)!=len(before){t.Fatal("generated input roster changed during qualification")}
   for name,digest:=range before{if got,ok:=after[name];!ok||got!=digest{t.Fatal("generated input changed during qualification",name)}}
  }
  _=readFile(crate,"Cargo.toml");_=readFile(crate,"Cargo.lock")
  privateCargoConfigAbsent:=func(t *testing.T){
   t.Helper()
   for _,name:=range []string{"config","config.toml"}{
    if _,err:=os.Lstat(filepath.Join(cargoHome,name));!os.IsNotExist(err){t.Fatalf("unexpected private Cargo configuration %s: %v",name,err)}
   }
  }
  privateCargoConfigAbsent(t)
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
  required=append(required,wrappers...)
  qualifyProfile:=func(t *testing.T,profile string){
   run:=func(label,cwd string,env []string,want int,limit time.Duration,bin string,args ...string)([]byte,[]byte){return runOn(t,label,cwd,env,want,limit,bin,args...)}
   privateCargoConfigAbsent(t)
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
   if fixture.retainedNative!=nil||fixture.freshCheckedOrdinaryAssets{
    dependencies,err:=typedIRBitsDepInfoSelectedPrerequisites(dep,crate,binary)
    if err!=nil{t.Fatal("different retained generated command dep-info",err)}
    exact:=map[string]bool{}
    for path:=range expected{
     if strings.HasPrefix(path,"src/")&&strings.HasSuffix(path,".rs"){
      exact[filepath.Join(crate,filepath.FromSlash(path))]=true
     }
    }
    for _,path:=range dependencies{
     if !exact[path]{t.Fatal("unexpected or duplicate retained generated command prerequisite",path)}
     if info,err:=os.Lstat(path);err!=nil||!info.Mode().IsRegular(){t.Fatal("nonphysical retained generated command source",path)}
     if actual,err:=filepath.EvalSymlinks(path);err!=nil||actual!=path{t.Fatal("different retained generated source owner",path)}
     delete(exact,path)
    }
    if len(exact)!=0{t.Fatal("omitted exact retained generated source dependencies",exact)}
    if fixture.retainedNative!=nil{
     runtimeAsset:="src/go_channel.rs"
     if fixture.retainedNative.canonicalStockFmt{runtimeAsset="src/go_iter_startup.rs"}
     t.Logf("retained native continuation fresh layout=%s profile=%s exact physical generated Rust prerequisite count=%d; canonical runtime %s SHA256=%x; counterpart SHA256=%x",filepath.Base(crate),profile,len(dependencies),runtimeAsset,sha256.Sum256(readFile(crate,runtimeAsset)),sha256.Sum256(readFile(crate,"src/go/"+strings.TrimSuffix(fixture.retainedNative.sourcePath,".go")+".rs")))
    }else{t.Logf("fresh ordinary generated layout=%s profile=%s exact physical linked source count=%d",filepath.Base(crate),profile,len(dependencies))}
   }
   if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("Rust run cwd not empty")}
   stdout,stderr:=run("actual generated command "+profile,empty,runEnv,fixture.expectedExit,10*time.Second,binary)
   if !bytes.Equal(stdout,nativeOut)||!bytes.Equal(stderr,nativeErr){t.Fatalf("different current native/generated stream %s: %q %q",profile,stdout,stderr)}
   if fixture.retainedNative!=nil{
    if _,err:=os.Lstat(native);!os.IsNotExist(err){t.Fatal("unexpected native executable in retained continuation")}
    t.Logf("actual fresh Go-free Rust layout=%s profile=%s status=0 stdout=%q stderr=%q matched retained native outcome; no native replay",filepath.Base(crate),profile,stdout,stderr)
   }
   recheckGenerated(t)
   checkInputOn(t)
   if fixture.freshCheckedOrdinaryAssets{checkCheckedAssets(t,crate,true)}
  }
  if fixture.observeBothLayouts{
   debugEntered,debugComplete:=false,false
   releaseEntered,releaseComplete:=false,false
   debugOK:=t.Run("debug",func(st *testing.T){debugEntered=true;qualifyProfile(st,"debug");debugComplete=true})
   // An actual debug failure must not hide release evidence. Only
   // continue if the same generated/source/runtime custody still holds.
   recheckGenerated(t);checkInputOn(t);privateCargoConfigAbsent(t)
   if entries,err:=os.ReadDir(runtimePath);err!=nil||len(entries)!=0{t.Fatal("runtime path changed before independent release qualification")}
   if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("runtime cwd changed before independent release qualification")}
   releaseOK:=t.Run("release",func(st *testing.T){releaseEntered=true;qualifyProfile(st,"release");releaseComplete=true})
   recheckGenerated(t);checkInputOn(t);privateCargoConfigAbsent(t)
   t.Logf("actual profile outcomes debug=%t entered=%t completed=%t release=%t entered=%t completed=%t",debugOK,debugEntered,debugComplete,releaseOK,releaseEntered,releaseComplete)
   if !debugOK||!releaseOK||!debugEntered||!debugComplete||!releaseEntered||!releaseComplete{t.FailNow()}
  }else{for _,profile:=range []string{"debug","release"}{qualifyProfile(t,profile)}}
 }
 if fixture.observeBothLayouts{
  defaultEntered,defaultComplete:=false,false
  readableEntered,readableComplete:=false,false
  defaultOK:=t.Run("default-runtime",func(st *testing.T){defaultEntered=true;qualifyCrate(st,plain);defaultComplete=true})
  checkInput()
  if entries,err:=os.ReadDir(runtimePath);err!=nil||len(entries)!=0{t.Fatal("runtime path changed before readable qualification")}
  if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("runtime cwd changed before readable qualification")}
  readableOK:=t.Run("readable-runtime",func(st *testing.T){readableEntered=true;qualifyCrate(st,readable);readableComplete=true})
  t.Logf("actual generated runtime outcomes default=%t entered=%t completed=%t readable=%t entered=%t completed=%t (one native reference)",defaultOK,defaultEntered,defaultComplete,readableOK,readableEntered,readableComplete)
  if !defaultOK||!readableOK||!defaultEntered||!defaultComplete||!readableEntered||!readableComplete{t.FailNow()}
 }else{
  for _,crate:=range []string{plain,readable}{qualifyCrate(t,crate)}
 }
 checkInput()
 if entries,err:=os.ReadDir(empty);err!=nil||len(entries)!=0{t.Fatal("runtime cwd changed after qualification")}
 if entries,err:=os.ReadDir(runtimePath);err!=nil||len(entries)!=0{t.Fatal("runtime executable path changed after qualification")}
}


// Independent checked straight-block command. The old module-only and
// combined naming fixtures remain unchanged; this one exercises direct
// scalar emission at integer boundaries plus the ordinary fallback.
func TestTypedIRReadableStraightCurrentCLIParity(t *testing.T){
 const module="example.test/straight_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/straight_live/ops"
func main(){
 println(ops.Affine(9223372036854775807,2),ops.Less(0,18446744073709551615),ops.Invert(0),ops.Choose(-3),ops.Quotient(9,2))
}
`,
  "ops/straight.go":`package ops
func Affine(a,b int64)int64{
 sum:=a+b
 return sum*b
}
func Less(a,b uint64)bool{return a<b}
func Invert(a int64)int64{return ^a}
`,
  "ops/fallback.go":`package ops
func Choose(n int64)int64{if n>0{return n};return -n}
func Quotient(a,b int64)int64{return a/b}
`,
 }
 aliases:=map[string]string{module:"straight_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/straight.go":module+"/ops","ops/fallback.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,expectedStderr:"2 true -1 3 4\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    t.Helper()
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual generated function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   old:=readFile(plain,"src/go/ops/straight.rs")
   now:=readFile(readable,"src/go/ops/straight.rs")
   for _,name:=range []string{"Affine","Less","Invert"}{
    before,after:=function(old,name),function(now,name)
    if !strings.Contains(before,"match pc {")||strings.Contains(after,"match pc {")||
     strings.Contains(after,"invalid Go IR program counter")||readableLocalRawControl(after){
     t.Fatalf("different actual default/direct scalar body %s: %s",name,after)
    }
   }
   affine:=function(now,"Affine")
   if !strings.Contains(affine,"wrapping_add(")||!strings.Contains(affine,"wrapping_mul(")||
    !strings.Contains(affine,"let mut sum: i64"){
    t.Fatal("actual direct integer overflow operations or local name changed")
   }
   oldFallback:=readFile(plain,"src/go/ops/fallback.rs")
   nowFallback:=readFile(readable,"src/go/ops/fallback.rs")
   choose:=function(nowFallback,"Choose")
   if !strings.Contains(function(oldFallback,"Choose"),"match pc {")||strings.Contains(choose,"match pc {")||
    !strings.Contains(choose,"if t_")||!strings.Contains(choose,"} else {"){
    t.Fatal("actual terminal conditional presentation changed")
   }
   if !strings.Contains(function(oldFallback,"Quotient"),"match pc {")||!strings.Contains(function(nowFallback,"Quotient"),"match pc {"){
    t.Fatal("ordinary actual quotient fallback dispatcher removed")
   }
   main:=readFile(readable,"src/go/main.rs")
   for _,name:=range []string{"Affine","Less","Invert","Choose","Quotient"}{
    if !regexp.MustCompile("crate::ops::s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\b").Match(main){
     t.Fatal("actual combined package call marker missing",name)
    }
   }
  },
 })
}

// Independent checked terminal conditional command. Exercise both actual
// edge orders, typed and condition-only untyped boolean comparisons,
// scalar wrap at the negative boundary, and unchanged legal fallbacks.
func TestTypedIRReadableTerminalIfCurrentCLIParity(t *testing.T){
 const module="example.test/terminal_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/terminal_live/ops"
func main(){
 println(ops.Early(3),ops.Early(-3),ops.Early(-9223372036854775808))
 println(ops.Alternate(4,1),ops.Alternate(1,4),ops.Typed(true,5),ops.Typed(false,5))
 println(ops.SharedJoin(2),ops.SharedJoin(-2),ops.Both(2,1),ops.Both(1,2))
}
`,
  "ops/conditional.go":`package ops
func Early(n int64)int64{if n>0{return n};return -n}
func Alternate(a,b int64)int64{if a>b{a-=b}else{return b+a};return a*b}
func Typed(flag bool,n int64)int64{if flag{return n};return -n}
`,
  "ops/fallback.go":`package ops
func SharedJoin(n int64)int64{value:=n;if n>0{value+=2};return value}
func Both(a,b int64)int64{if a>b{return a}else{return b}}
`,
 }
 aliases:=map[string]string{module:"terminal_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/conditional.go":module+"/ops","ops/fallback.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"3 3 -9223372036854775808\n3 5 5 -5\n4 -2 2 2\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual generated conditional function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   old:=readFile(plain,"src/go/ops/conditional.rs")
   now:=readFile(readable,"src/go/ops/conditional.rs")
   for _,name:=range []string{"Early","Alternate","Typed"}{
    before,after:=function(old,name),function(now,name)
    if !strings.Contains(before,"match pc {")||strings.Contains(after,"match pc {")||
     strings.Contains(after,"invalid Go IR program counter")||!strings.Contains(after,"if t_")||
     !strings.Contains(after,"} else {")||readableLocalRawControl(after){
     t.Fatalf("different actual default/structured terminal function %s: %s",name,after)
    }
   }
   oldJoin:=function(readFile(plain,"src/go/ops/fallback.rs"),"SharedJoin")
   newJoin:=function(readFile(readable,"src/go/ops/fallback.rs"),"SharedJoin")
   if !strings.Contains(oldJoin,"match pc {")||strings.Contains(newJoin,"match pc {")||
    !strings.Contains(newJoin,"if t_")||!strings.Contains(newJoin,"} else {"){
    t.Fatal("actual shared join did not use general acyclic structured region")
   }
   if !strings.Contains(function(readFile(plain,"src/go/ops/fallback.rs"),"Both"),"match pc {")||
    !strings.Contains(function(readFile(readable,"src/go/ops/fallback.rs"),"Both"),"match pc {"){
    t.Fatal("ordinary actual unreachable-tail fallback dispatcher removed")
   }
   main:=readFile(readable,"src/go/main.rs")
   for _,name:=range []string{"Early","Alternate","Typed","SharedJoin","Both"}{
    if !regexp.MustCompile("crate::ops::s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\b").Match(main){
     t.Fatal("actual combined package call marker missing",name)
    }
   }
  },
 })
}

// Independent checked general acyclic region command. The prior four
// maintained fixtures remain unchanged; this one exercises nested arms,
// joins, sequential conditions and signed wrap plus legal fallback.
func TestTypedIRReadableGeneralRegionCurrentCLIParity(t *testing.T){
 const module="example.test/region_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/region_live/ops"
func main(){
 println(ops.Branches(4,2),ops.Branches(4,-2),ops.Branches(-4,2),ops.Branches(8,5),ops.Branches(8,-5),ops.Branches(9223372036854775807,1))
 println(ops.Serial(true,4),ops.Serial(false,-4),ops.Serial(true,9),ops.Serial(false,12),ops.Serial(false,-9223372036854775808),ops.Serial(true,-2))
 println(ops.Cycle(3),ops.Both(1,2))
}
`,
  "ops/regions.go":`package ops
func Branches(a,b int64)int64{
 result:=a
 if a>0{
  if b>0{result+=b}else{result-=b}
 }else{result=b}
 if result>10{return result-1}
 return result+1
}
func Serial(flag bool,n int64)int64{
 if flag{n+=3}
 if n<0{n=-n}
 if n>9{n-=2}
 return n
}
`,
  "ops/fallback.go":`package ops
func Cycle(n int64)int64{for n>0{n--};return n}
func Both(a,b int64)int64{if a>b{return a}else{return b}}
`,
 }
 aliases:=map[string]string{module:"region_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/regions.go":module+"/ops","ops/fallback.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"7 7 3 12 12 -9223372036854775807\n7 4 10 10 -9223372036854775808 1\n0 2\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual generated region function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   old:=readFile(plain,"src/go/ops/regions.rs")
   now:=readFile(readable,"src/go/ops/regions.rs")
   for _,name:=range []string{"Branches","Serial"}{
    before,after:=function(old,name),function(now,name)
    if !strings.Contains(before,"match pc {")||strings.Contains(after,"match pc {")||
     strings.Contains(after,"invalid Go IR program counter")||strings.Count(after,"if t_")!=3||
     strings.Count(after,"} else {")!=3||readableLocalRawControl(after){
     t.Fatalf("different actual default/structured general function %s: %s",name,after)
    }
   }
   oldCycle:=function(readFile(plain,"src/go/ops/fallback.rs"),"Cycle")
   newCycle:=function(readFile(readable,"src/go/ops/fallback.rs"),"Cycle")
   if !strings.Contains(oldCycle,"match pc {")||strings.Contains(newCycle,"match pc {")||
    !strings.Contains(newCycle,"continue;")||!strings.Contains(newCycle,"break;"){
    t.Fatal("actual natural loop did not use structured control")
   }
   if !strings.Contains(function(readFile(plain,"src/go/ops/fallback.rs"),"Both"),"match pc {")||
    !strings.Contains(function(readFile(readable,"src/go/ops/fallback.rs"),"Both"),"match pc {"){
    t.Fatal("ordinary actual unreachable-tail fallback dispatcher removed")
   }
   main:=readFile(readable,"src/go/main.rs")
   for _,name:=range []string{"Branches","Serial","Cycle","Both"}{
    if !regexp.MustCompile("crate::ops::s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\b").Match(main){
     t.Fatal("actual combined package call marker missing",name)
    }
   }
  },
 })
}

// Independent checked natural-loop command. Actual post counters make
// continue/break chronology observable, including a nested labeled
// fallback where the target loop's post must run exactly once.
func TestTypedIRReadableNaturalLoopCurrentCLIParity(t *testing.T){
 const module="example.test/loop_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/loop_live/ops"
func main(){
 println(ops.Count(0),ops.Count(2),ops.Count(3),ops.Count(5),ops.Count(7))
 println(ops.Nested(0),ops.Nested(1),ops.Nested(2),ops.Nested(3),ops.Nested(4))
 println(ops.Early(true,true,0),ops.Early(true,true,3),ops.Early(true,false,3),ops.Early(false,false,3),ops.NoPost(true,true,3),ops.NoPost(true,false,3),ops.NoPost(false,false,3))
 println(ops.While(3),ops.Disjoint(4),ops.MultiExit(4),ops.MultiExit(1),ops.Irreducible(0),ops.Irreducible(1))
}
`,
  "ops/loops.go":`package ops
func Count(n int)int{
 sum,posts,i:=0,0,0
 for ;i<n;i,posts=i+1,posts+1{
  if i==2{continue}
  if i==5{break}
  sum+=i
 }
 return sum*100+posts*10+i
}
func Early(a,b bool,n int)int{
 x,posts,i:=0,0,0
 for ;i<n;i,posts=i+1,posts+1{
  if a{if b{continue};x++}else{x--}
  x+=2
 }
 return x*100+posts*10+i
}
func NoPost(a,b bool,n int)int{
 x:=0
 for n>0{
  n--
  if a{if b{continue};x++}else{x--}
  x+=2
 }
 return x
}
func While(n int)int{
 sum:=n
 for n>0{sum+=n;n--}
 return sum
}
func Disjoint(n int)int{
 sum:=0
 for i:=0;i<n;i++{sum+=i}
 for j:=n;j>0;j--{sum+=j}
 return sum
}
`,
  "ops/fallback.go":`package ops
func Nested(n int)int{
 sum,outerPost,innerPost:=0,0,0
 outer:
 for i:=0;i<n;i,outerPost=i+1,outerPost+1{
  for j:=0;j<n;j,innerPost=j+1,innerPost+1{
   sum+=10*i+j
   if i==1{continue outer}
   if i==2{if j==2{break outer}}
  }
 }
 return sum*100+outerPost*10+innerPost
}
func MultiExit(n int)int{
 for n>0{if n==2{return n};n--}
 return n+1
}
func Irreducible(n int)int{
 value:=0
 if n>0{goto A}
 B:
 value+=2
 if value>=5{goto Done}
 A:
 value++
 if value<5{goto B}
 Done:
 return value
}
`,
 }
 aliases:=map[string]string{module:"loop_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/loops.go":module+"/ops","ops/fallback.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"0 122 133 855 855\n0 11 1122 7625 7926\n0 33 933 333 0 9 3\n9 16 2 1 5 6\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual generated loop function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   old:=readFile(plain,"src/go/ops/loops.rs")
   now:=readFile(readable,"src/go/ops/loops.rs")
   for _,row:=range []struct{name string;loops,continues,breaks int}{{"Count",1,1,2},{"While",1,1,1},{"Disjoint",2,2,2}}{
    before,after:=function(old,row.name),function(now,row.name)
    if !strings.Contains(before,"match pc {")||strings.Contains(after,"match pc {")||
     strings.Contains(after,"invalid Go IR program counter")||strings.Count(after,"loop {")!=row.loops||
     strings.Count(after,"continue;")!=row.continues||strings.Count(after,"break;")!=row.breaks||readableLocalRawControl(after){
     t.Fatalf("different actual default/structured natural loop %s: %s",row.name,after)
    }
   }
   for _,name:=range []string{"Early","NoPost"}{
    before,after:=function(old,name),function(now,name)
    label:=regexp.MustCompile("'rg_loop_([0-9]+): loop \\{").FindStringSubmatch(after)
    if !strings.Contains(before,"match pc {")||strings.Contains(after,"match pc {")||len(label)!=2||
     !strings.Contains(after,"'rg_body_"+label[1]+": {")||
     !strings.Contains(after,"break 'rg_body_"+label[1]+";")||
     !strings.Contains(after,"break 'rg_loop_"+label[1]+";")||readableLocalRawControl(after){
     t.Fatalf("different actual default/labeled unique latch %s: %s",name,after)
    }
   }
   for _,name:=range []string{"Nested","MultiExit","Irreducible"}{
    if !strings.Contains(function(readFile(plain,"src/go/ops/fallback.rs"),name),"match pc {")||
     !strings.Contains(function(readFile(readable,"src/go/ops/fallback.rs"),name),"match pc {"){
     t.Fatal("ordinary actual nested/multi-exit/irreducible fallback removed",name)
    }
   }
   main:=readFile(readable,"src/go/main.rs")
   for _,name:=range []string{"Count","Early","NoPost","While","Disjoint","Nested","MultiExit","Irreducible"}{
    if !regexp.MustCompile("crate::ops::s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\b").Match(main){
     t.Fatal("actual combined package call marker missing",name)
    }
   }
  },
 })
}

// Independent checked immutable-SSA command. Parallel assignments
// preserve the evaluated operands and original store order; arithmetic
// boundaries and branch/loop control remain native-Go equivalent.
func TestTypedIRReadableSSACurrentCLIParity(t *testing.T){
 const module="example.test/ssa_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/ssa_live/ops"
func main(){
 println(ops.Snapshot(3,8),ops.Snapshot(-4,6))
 println(ops.Wrap(9223372036854775807),ops.Wrap(-9223372036854775808),ops.Wrap(5))
 println(ops.Branch(5,true),ops.Branch(5,false),ops.Branch(-9223372036854775808,false))
 println(ops.Loop(4),ops.Loop(0),ops.Fallback(3))
}
`,
  "ops/scalar.go":`package ops
func Snapshot(a,b int64)int64{
 a,b=b+1,a-1
 return a*100+b
}
func Wrap(a int64)int64{
 saved:=a+1
 a=-a
 return saved-a
}
`,
  "ops/control.go":`package ops
func Branch(n int64,flag bool)int64{
 x:=n
 if flag{x+=2}else{x-=3}
 return x*2
}
func Loop(n int64)int64{
 var x int64
 for n>0{x,n=x+n,n-1}
 return x
}
func Fallback(n int64)int64{return Snapshot(n,2)}
`,
 }
 aliases:=map[string]string{module:"ssa_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/scalar.go":module+"/ops","ops/control.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"902 695\n-1 1 11\n14 4 -6\n10 0 302\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual generated SSA function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   for _,row:=range []struct{name,path string;straight bool}{{"Snapshot","src/go/ops/scalar.rs",true},{"Wrap","src/go/ops/scalar.rs",true},{"Branch","src/go/ops/control.rs",false},{"Loop","src/go/ops/control.rs",false}}{
    old:=function(readFile(plain,row.path),row.name)
    now:=function(readFile(readable,row.path),row.name)
    if !strings.Contains(old,"match pc {")||!strings.Contains(old,"let mut t_")||strings.Contains(old,"let t_")||
     strings.Contains(now,"match pc {")||!strings.Contains(now,"let t_")||
     row.straight&&strings.Contains(now,"let mut t_")||readableLocalRawControl(now){
     t.Fatalf("different actual default/scoped SSA output %s: %s",row.name,now)
    }
   }
   snapshot:=function(readFile(readable,"src/go/ops/scalar.rs"),"Snapshot")
   if !strings.Contains(snapshot,"wrapping_add(")||!strings.Contains(snapshot,"wrapping_sub(")||!strings.Contains(snapshot,"wrapping_mul("){
    t.Fatal("actual SSA parallel assignment arithmetic changed")
   }
   oldCall:=function(readFile(plain,"src/go/ops/control.rs"),"Fallback")
   newCall:=function(readFile(readable,"src/go/ops/control.rs"),"Fallback")
   if !strings.Contains(oldCall,"match pc {")||!strings.Contains(oldCall,"let mut t_")||strings.Contains(oldCall,"let t_")||
    strings.Contains(newCall,"match pc {")||!strings.Contains(newCall,"let mut t_")||!strings.Contains(newCall,"let t_")||
    !regexp.MustCompile("crate::ops::s_[0-9]+_g_Snapshot\\b").MatchString(newCall){
    t.Fatal("actual direct call result/argument SSA presentation changed outside admitted scope",newCall)
   }
   main:=readFile(readable,"src/go/main.rs")
   for _,name:=range []string{"Snapshot","Wrap","Branch","Loop","Fallback"}{
    if !regexp.MustCompile("crate::ops::s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\b").Match(main){
     t.Fatal("actual combined package call marker missing",name)
    }
   }
  },
 })
}

// Distinct whole-command witness: effectful direct scalar calls across
// physical regions and packages, sampled argument order, and both
// void and discarded-result direct calls in the ordinary Go/Rust ABI.
func TestTypedIRReadableDirectCallCurrentCLIParity(t *testing.T){
 const module="example.test/call_order_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import e "example.test/call_order_live/ops"
func effect(n int64)int64{return e.Touch(n)}
func collect(flag bool,n int64)int64{
 a:=effect(n)
 e.Note(a)
 if flag{a+=effect(2)}else{a-=effect(3)}
 return a+effect(4)
}
func loop(n int64)int64{
 var sum int64
 for i:=int64(0);i<n;i++{
  if i==1{continue}
  sum+=effect(i+5)
 }
 return sum
}
func pair(a,b int64)int64{return a*10+b}
func discard(n int64){e.Touch(n)}
func main(){
 a:=collect(true,1)
 b:=collect(false,5)
 l:=loop(3)
 d:=pair(effect(9),effect(0))
 discard(8)
 println(a,b,l,d,e.Final())
 e.Emit(9)
}
`,
  "ops/effects.go":`package effects
var history int64
func Touch(n int64)int64{history=history*10+n;print(n);return n+1}
func Final()int64{return history}
func Note(n int64){print(-n)}
func Emit(n int64){print(n);println(n+1)}
`,
 }
 aliases:=map[string]string{module:"call_order_live",module+"/ops":"effects"}
 packages:=map[string]string{"main.go":module,"ops/effects.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"1-2245-6345790810 7 14 101 12453457908\n910\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual direct-call function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   mainPath,effectsPath:="src/go/main.rs","src/go/ops/effects.rs"
   for _,row:=range []struct{name,path string}{{"effect",mainPath},{"collect",mainPath},{"loop",mainPath},{"pair",mainPath},{"discard",mainPath},{"main",mainPath},{"Note",effectsPath},{"Emit",effectsPath}}{
    old:=function(readFile(plain,row.path),row.name)
    now:=function(readFile(readable,row.path),row.name)
    if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||readableLocalRawControl(now){
     t.Fatalf("different actual default/structured effectful presentation %s: %s",row.name,now)
    }
   }
   // The same actual ordinary history global is now admitted only
   // in combined structured presentation; default dispatch and
   // original effect-order/runtime oracle remain unchanged.
   var historyABI string
   for _,row:=range []struct{name string;uses int}{{"Touch",2},{"Final",1}}{
    old:=function(readFile(plain,effectsPath),row.name)
    now:=function(readFile(readable,effectsPath),row.name)
    if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||readableLocalRawControl(now){
     t.Fatal("different actual default/structured global callee",row.name,now)
    }
    oldPath:=regexp.MustCompile("crate::ir_pkg_[0-9]+_g_effects::(s_[0-9]+_g_history)\\.with\\(").FindAllStringSubmatch(old,-1)
    newPath:=regexp.MustCompile("crate::effects::(s_[0-9]+_g_history)\\.with\\(").FindAllStringSubmatch(now,-1)
    if len(oldPath)!=row.uses||len(newPath)!=row.uses{t.Fatal("different actual history access count",row.name,oldPath,newPath)}
    for i:=range oldPath{
     if historyABI==""{historyABI=oldPath[i][1]}
     if oldPath[i][1]!=historyABI||newPath[i][1]!=historyABI{t.Fatal("different actual unqualified history identity",row.name)}
    }
   }
   effect:=function(readFile(readable,mainPath),"effect")
   result:=regexp.MustCompile("(?m)^t_([0-9]+) = crate::effects::s_[0-9]+_g_Touch\\(").FindAllStringSubmatch(effect,-1)
   if len(result)!=1||strings.Count(effect,"\nlet mut t_"+result[0][1]+": i64 = ")!=1||
    strings.Contains(effect,"\nlet t_"+result[0][1]+": "){
    t.Fatal("actual direct call result did not retain mutable assignment",effect)
   }
   discarded:=function(readFile(readable,mainPath),"discard")
   if len(regexp.MustCompile("(?m)^let _ = crate::effects::s_[0-9]+_g_Touch\\(").FindAllString(discarded,-1))!=1{
    t.Fatal("actual source-dropped scalar result was not one ordinary direct call",discarded)
   }
   marker:=func(pkg,name string)*regexp.Regexp{
    return regexp.MustCompile("crate::"+regexp.QuoteMeta(pkg)+"::s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
   }
   call:=marker("call_order_live","effect")
   collect:=function(readFile(readable,mainPath),"collect")
   loop:=function(readFile(readable,mainPath),"loop")
   branchCalls:=call.FindAllStringIndex(collect,-1)
   note:=marker("effects","Note").FindAllStringIndex(collect,-1)
   if len(branchCalls)!=4||len(note)!=1||branchCalls[0][0]>=note[0][0]||note[0][0]>=branchCalls[1][0]||
    !strings.Contains(collect,"if t_")||len(call.FindAllStringIndex(loop,-1))!=1||
    !strings.Contains(loop,"loop {")||!strings.Contains(loop,"continue;"){
    t.Fatal("actual entry/void/branch or loop direct effect census differs",collect,loop)
   }
   main:=function(readFile(readable,mainPath),"main")
   samples:=call.FindAllStringIndex(main,-1)
   paired:=marker("call_order_live","pair").FindStringIndex(main)
   dropped:=marker("call_order_live","discard").FindStringIndex(main)
   total:=marker("effects","Final").FindStringIndex(main)
   emitted:=marker("effects","Emit").FindStringIndex(main)
   output:=strings.Index(main,"crate::typed_ir_runtime::write_bytes(&output);")
   if len(samples)!=2||paired==nil||dropped==nil||total==nil||emitted==nil||
    samples[0][0]>=samples[1][0]||samples[1][0]>=paired[0]||paired[0]>=dropped[0]||
    dropped[0]>=total[0]||total[0]>=output||output>=emitted[0]{
    t.Fatal("actual nested direct operands, discard, print, and void call order changed",main)
   }
   noteBody:=function(readFile(readable,effectsPath),"Note")
   emit:=function(readFile(readable,effectsPath),"Emit")
   if strings.Count(noteBody,"crate::typed_ir_runtime::write_bytes(&output);")!=1||
    strings.Count(emit,"crate::typed_ir_runtime::write_bytes(&output);")!=2{t.Fatal("actual void effect lost print/println",noteBody,emit)}
  },
 })
}

// Distinct whole-command scalar local declaration witness: branch
// shadowing with effects before initialization, zero each iteration,
// and an actual labeled loop body with early continue.
func TestTypedIRReadableLocalSlotsCurrentCLIParity(t *testing.T){
 const module="example.test/local_slots_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/local_slots_live/ops"
func main(){
 a:=ops.Run(true,4)
 b:=ops.Run(false,5)
 println(a,b,ops.Latched(true,true,3),ops.Latched(true,false,3),ops.Latched(false,false,3))
}
`,
  "ops/local.go":`package ops
func Mark(n int64)int64{print(n);return n+1}
func Run(flag bool,n int64)int64{
 var total int64
 condition:=flag
 if condition{v:=Mark(n);total+=v}else{v:=Mark(n+1);total-=v}
 for i:=int64(0);i<n;i++{
  var iteration_value int64
  iteration_value+=i
  if iteration_value==1{continue}
  total+=iteration_value
 }
 return total
}
func Latched(a,b bool,n int64)int64{
 var total int64
 for i:=int64(0);i<n;i++{
  inside_value:=i+10
  if a{if b{continue};total+=inside_value}else{total-=inside_value}
  total+=2
 }
 return total
}
`,
 }
 aliases:=map[string]string{module:"local_slots_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/local.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"4610 2 0 39 -27\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual local-slot function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   const opsPath="src/go/ops/local.rs"
   for _,row:=range []struct{name,path string}{{"Run",opsPath},{"Latched",opsPath},{"Mark",opsPath},{"main","src/go/main.rs"}}{
    old:=function(readFile(plain,row.path),row.name)
    now:=function(readFile(readable,row.path),row.name)
    if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||readableLocalRawControl(now){
     t.Fatal("actual scalar local-slot presentation changed outside structured combined",row.name,now)
    }
   }
   run:=function(readFile(readable,opsPath),"Run")
   sites:=regexp.MustCompile("(?m)^let mut (v(_[0-9]+)?): i64 = 0;").FindAllStringSubmatchIndex(run,-1)
   calls:=regexp.MustCompile("crate::ops::s_[0-9]+_g_Mark\\(").FindAllStringIndex(run,-1)
   branchAt:=strings.Index(run,"if t_")
   elseAt:=strings.Index(run,"} else {")
   if len(sites)!=2||len(calls)!=2||branchAt<0||elseAt<0||
    run[sites[0][2]:sites[0][3]]==run[sites[1][2]:sites[1][3]]||
    calls[0][0]<=branchAt||calls[0][0]>=sites[0][0]||sites[0][0]>=elseAt||
    calls[1][0]<=elseAt||calls[1][0]>=sites[1][0]{
    t.Fatal("actual distinct branch locals were declared before sampled direct calls or outside arms",run)
   }
   for i,site:=range sites{
    name:=run[site[2]:site[3]]
    store:=strings.Index(run,"\n"+name+" = t_")
    if store<=site[0]||i==0&&store>=elseAt{t.Fatal("actual branch-local store moved before its declaration",run)}
   }
   loopAt:=strings.Index(run,"loop {")
   iterAt:=strings.Index(run,"\nlet mut iteration_value: i64 = 0;\n")
   conditionAt:=strings.Index(run,"\nlet mut condition: bool = false;\n")
   initAt:=strings.Index(run,"\nlet mut i: i64 = 0;\n")
   reset:="\ni = 0;\n"
   if conditionAt<0||conditionAt>=branchAt||loopAt<0||iterAt<=loopAt||initAt<0||initAt>=loopAt||
    strings.Count(run,reset)!=2||strings.Index(run,reset)>=loopAt||strings.LastIndex(run,reset)<=loopAt||
    !strings.Contains(run,"continue;"){
    t.Fatal("actual iteration-local zero or retained fresh-loop control slot changed",run)
   }
   latched:=function(readFile(readable,opsPath),"Latched")
   label:=strings.Index(latched,"'rg_body_")
   inside:=strings.Index(latched,"\nlet mut inside_value: i64 = 0;\n")
   exit:=strings.Index(latched,"break 'rg_body_")
   if label<0||inside<=label||exit<=inside||!strings.Contains(latched,"continue;"){
    t.Fatal("actual body-local declaration escaped its labeled loop",latched)
   }
  },
 })
}

// Distinct ordinary nested-loop witness: real side effects in each post
// distinguish an inner continue from break and a named ancestor transfer.
// Existing named-transfer dispatcher and prior fixture inputs remain intact.
func TestTypedIRReadableNestedForestCurrentCLIParity(t *testing.T){
 const module="example.test/forest_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/forest_live/ops"
func main(){
 println(ops.Sum(2,5))
 println(ops.Sum(0,5))
 println(ops.Sum(1,2))
 println(ops.Pair(3),ops.Pair(0))
 println(ops.Labeled(3,4))
}
`,
  "ops/forest.go":`package ops
func StepI(i int64)int64{println(100+i);return i+1}
func StepJ(j int64)int64{println(10+j);return j+1}
func Sum(n,m int64)int64{
 var total int64
 for i:=int64(0);i<n;i=StepI(i){
  for j:=int64(0);j<m;j=StepJ(j){
   if j==1{continue}
   if j==3{break}
   total+=i+j
  }
  total+=10
 }
 return total
}
func Pair(n int64)int64{
 var total int64
 for i:=int64(0);i<n;i++{
  for j:=int64(0);j<n;j++{total+=j}
  total+=20
  for k:=n;k>0;k--{if k==2{continue};total+=i+k}
  total++
 }
 return total
}
func Labeled(n,m int64)int64{
 var total int64
 outer:
 for i:=int64(0);i<n;i=StepI(i){
  for j:=int64(0);j<m;j=StepJ(j){
   if j==1{continue outer}
   if i==2{break outer}
   total+=i+j
  }
  total+=20
 }
 return total
}
`,
 }
 aliases:=map[string]string{module:"forest_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/forest.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"10\n11\n12\n100\n10\n11\n12\n101\n26\n0\n10\n11\n100\n10\n90 0\n10\n100\n10\n101\n1\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual forest function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   const path="src/go/ops/forest.rs"
   for _,row:=range []struct{name string;loops int}{{"Sum",2},{"Pair",3}}{
    old:=function(readFile(plain,path),row.name)
    now:=function(readFile(readable,path),row.name)
    if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
     strings.Count(now,"loop {")!=row.loops||readableLocalRawControl(now){
     t.Fatal("actual nested forest presentation changed",row.name,now)
    }
   }
   sum:=function(readFile(readable,path),"Sum")
   i:=regexp.MustCompile("crate::ops::s_[0-9]+_g_StepI\\(").FindAllStringIndex(sum,-1)
   j:=regexp.MustCompile("crate::ops::s_[0-9]+_g_StepJ\\(").FindAllStringIndex(sum,-1)
   loops:=regexp.MustCompile("loop \\{").FindAllStringIndex(sum,-1)
   continues:=regexp.MustCompile("(?m)^continue;").FindAllStringIndex(sum,-1)
   if len(i)!=1||len(j)!=1||len(loops)!=2||len(continues)!=2||
    loops[0][0]>=loops[1][0]||loops[1][0]>=j[0][0]||
    j[0][0]>=continues[0][0]||continues[0][0]>=i[0][0]||i[0][0]>=continues[1][0]||
    !strings.Contains(sum,"break;"){
    t.Fatal("actual child and parent post call/continue chronology differs",sum)
   }
   for _,name:=range []string{"StepI","StepJ"}{
    body:=function(readFile(readable,path),name)
    if strings.Contains(body,"match pc {")||strings.Count(body,"crate::typed_ir_runtime::write_bytes(&output);")!=1{
     t.Fatal("actual post effect lost its single println",name,body)
    }
   }
   labeled:=function(readFile(readable,path),"Labeled")
   if strings.Contains(labeled,"match pc {")||!strings.Contains(function(readFile(plain,path),"Labeled"),"match pc {")||
    strings.Count(labeled,"loop {")!=2||!strings.Contains(labeled,"break 'rg_body_")||!strings.Contains(labeled,"break 'rg_loop_"){
    t.Fatal("actual checked named ancestor transfer lacks its structured labels",labeled)
   }
  },
 })
}

// Distinct ordinary witness of checked nested factored latches. The
// observable post calls distinguish both early escapes and shared tails.
func TestTypedIRReadableNestedForestLatchCurrentCLIParity(t *testing.T){
 const module="example.test/forest_latch_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/forest_latch_live/ops"
func main(){
 println(ops.Both(true,true,true,false,2,3))
 println(ops.Both(true,false,true,true,2,3))
 println(ops.Both(true,false,true,false,2,3))
 println(ops.Both(false,false,false,false,2,3))
 println(ops.EmptyInner(true,true,2),ops.EmptyInner(true,false,2),ops.EmptyInner(false,false,2),ops.EmptyInner(true,true,0))
}
`,
  "ops/latch.go":`package ops
func StepOuter(i int64)int64{println(100+i);return i+1}
func StepInner(j int64)int64{println(10+j);return j+1}
func Both(a,b,c,d bool,n,m int64)int64{
 var total int64
 for i:=int64(0);i<n;i=StepOuter(i){
  if a{if b{continue};total+=i+1}else{total-=i+1}
  total+=10
  for j:=int64(0);j<m;j=StepInner(j){
   if c{if d{continue};total+=j+1}else{total-=j+1}
   total+=2
  }
  total+=20
 }
 return total
}
func EmptyInner(a,b bool,n int64)int64{
 var total int64
 for i:=int64(0);i<n;i++{
  j:=n
  for j>0{
   j--
   if a{if b{continue};total++}else{total--}
   total+=2
  }
  total+=10
 }
 return total
}
`,
 }
 aliases:=map[string]string{module:"forest_latch_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/latch.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"100\n101\n0\n10\n11\n12\n100\n10\n11\n12\n101\n63\n10\n11\n12\n100\n10\n11\n12\n101\n87\n10\n11\n12\n100\n10\n11\n12\n101\n57\n20 32 24 0\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual nested latch function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   const path="src/go/ops/latch.rs"
   for _,row:=range []struct{name string;labels int}{{"Both",2},{"EmptyInner",1}}{
    old:=function(readFile(plain,path),row.name)
    now:=function(readFile(readable,path),row.name)
    labels:=regexp.MustCompile("(?m)^'rg_body_([0-9]+): \\{").FindAllStringSubmatch(now,-1)
    if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
     strings.Count(now,"loop {")!=2||len(labels)!=row.labels||readableLocalRawControl(now){
     t.Fatal("actual nested factored layout differs",row.name,now)
    }
    for _,label:=range labels{
     if strings.Count(now,"'rg_loop_"+label[1]+": loop {")!=1||
      !strings.Contains(now,"break 'rg_body_"+label[1]+";"){
      t.Fatal("actual unique physical label missing",row.name,now)
     }
    }
    if len(labels)==2&&labels[0][1]==labels[1][1]{t.Fatal("actual nested body labels merged",now)}
   }
   both:=function(readFile(readable,path),"Both")
   outer:=regexp.MustCompile("crate::ops::s_[0-9]+_g_StepOuter\\(").FindAllStringIndex(both,-1)
   inner:=regexp.MustCompile("crate::ops::s_[0-9]+_g_StepInner\\(").FindAllStringIndex(both,-1)
   labels:=regexp.MustCompile("(?m)^'rg_body_([0-9]+): \\{").FindAllStringSubmatchIndex(both,-1)
   continues:=regexp.MustCompile("(?m)^continue;").FindAllStringIndex(both,-1)
   if len(outer)!=1||len(inner)!=1||len(labels)!=2||len(continues)!=2||
    labels[0][0]>=labels[1][0]||labels[1][0]>=inner[0][0]||
    inner[0][0]>=continues[0][0]||continues[0][0]>=outer[0][0]||outer[0][0]>=continues[1][0]{
    t.Fatal("actual factored inner/outer post chronology differs",both)
   }
   for _,name:=range []string{"StepOuter","StepInner"}{
    body:=function(readFile(readable,path),name)
    if strings.Contains(body,"match pc {")||strings.Count(body,"crate::typed_ir_runtime::write_bytes(&output);")!=1{
     t.Fatal("actual post effect lost its single println",name,body)
    }
   }
  },
 })
}

// Distinct ordinary named ancestor witness. Different runtime guards
// exercise named continue, named break, and normal child completion
// with independently observable actual inner and ancestor post calls.
func TestTypedIRReadableNamedForestCurrentCLIParity(t *testing.T){
 const module="example.test/named_forest_live"
 source:=map[string]string{
  "go.mod":"module "+module+"\n\ngo 1.26.0\n",
  "main.go":`package main
import "example.test/named_forest_live/ops"
func main(){
 println(ops.Run(3,4,2,1))
 println(ops.Run(2,4,2,9))
 println(ops.Run(3,2,9,1))
 println(ops.Run(2,2,9,9))
 println(ops.Run(0,4,2,1))
 println(ops.BreakOnly(3,2))
}
`,
  "ops/named.go":`package ops
func StepOuter(i int64)int64{println(100+i);return i+1}
func StepInner(j int64)int64{println(10+j);return j+1}
func Run(n,m,continueAt,breakAt int64)int64{
 var total int64
 parent:
 for i:=int64(0);i<n;i=StepOuter(i){
  for j:=int64(0);j<m;j=StepInner(j){
   if j==continueAt{continue parent}
   if i==breakAt{break parent}
   total+=i+j
  }
  total+=20
 }
 return total
}
func BreakOnly(n,m int64)int64{
 var total int64
 target:
 for i:=int64(0);i<n;i=StepOuter(i){
  for j:=int64(0);j<m;j=StepInner(j){
   if j==1{if i==1{break target}}
   total+=i+j
  }
  total+=7
 }
 return total
}
`,
 }
 aliases:=map[string]string{module:"named_forest_live",module+"/ops":"ops"}
 packages:=map[string]string{"main.go":module,"ops/named.go":module+"/ops"}
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:source,aliases:aliases,packages:packages,
  expectedStderr:"10\n11\n100\n1\n10\n11\n100\n10\n11\n101\n4\n10\n11\n100\n21\n10\n11\n100\n10\n11\n101\n44\n0\n10\n11\n100\n10\n9\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)string{
    marker:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
    matches:=marker.FindAllIndex(raw,-1)
    if len(matches)!=1{t.Fatalf("different actual named forest function %s",name)}
    body:=string(raw[matches[0][0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return body
   }
   const path="src/go/ops/named.rs"
   for _,name:=range []string{"Run","BreakOnly"}{
    old:=function(readFile(plain,path),name)
    now:=function(readFile(readable,path),name)
    if !strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")||
     strings.Count(now,"loop {")!=2||readableLocalRawControl(now){
     t.Fatal("actual named ancestor layout differs",name,now)
    }
    labels:=regexp.MustCompile("(?m)^'rg_loop_([0-9]+): loop \\{").FindAllStringSubmatch(now,-1)
    if len(labels)==0{t.Fatal("actual named ancestor loop label missing",name,now)}
    outerLabel:="'rg_loop_"+labels[0][1]+": "
    if strings.Index(now,"loop {")!=strings.Index(now,outerLabel)+len(outerLabel)||
     !strings.Contains(now,"break 'rg_loop_"+labels[0][1]+";"){t.Fatal("actual named break target label differs",name,now)}
    if name=="Run"&&(!strings.Contains(now,"'rg_body_"+labels[0][1]+": {")||
     !strings.Contains(now,"break 'rg_body_"+labels[0][1]+";")){t.Fatal("actual named continue didn't target ancestor body",now)}
    outer:=regexp.MustCompile("crate::ops::s_[0-9]+_g_StepOuter\\(").FindAllStringIndex(now,-1)
    inner:=regexp.MustCompile("crate::ops::s_[0-9]+_g_StepInner\\(").FindAllStringIndex(now,-1)
    continues:=regexp.MustCompile("(?m)^continue;").FindAllStringIndex(now,-1)
    if len(outer)!=1||len(inner)!=1||len(continues)!=2||
     inner[0][0]>=continues[0][0]||continues[0][0]>=outer[0][0]||outer[0][0]>=continues[1][0]{
     t.Fatal("actual inner/ancestor post chronology differs",name,now)
    }
   }
   for _,name:=range []string{"StepOuter","StepInner"}{
    body:=function(readFile(readable,path),name)
    if strings.Contains(body,"match pc {")||strings.Count(body,"crate::typed_ir_runtime::write_bytes(&output);")!=1{
     t.Fatal("actual post effect lost its single println",name,body)
    }
   }
  },
 })
}
