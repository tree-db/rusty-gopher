package compiler

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
 "time"
)

const typedIRSDKPackageUTF8Caller="package main\nimport \"unicode/utf8\"\nfunc main(){r,n:=utf8.DecodeRuneInString(\"λ\");println(r,n,utf8.RuneCountInString(\"aλ\"),utf8.ValidString(\"\\xff\"))}\n"
const typedIRSDKPackageUnicodeCaller="package main\nimport \"unicode\"\nfunc main(){println(unicode.IsLetter('A'),unicode.IsDigit('9'),unicode.ToUpper('a'))}\n"

func TestTypedIRSDKSourcePackageCLIChild(t *testing.T){
 if os.Getenv("RG_SDK_SOURCE_PACKAGE_CLI_CHILD")!="1"{return}
 for j,arg:=range os.Args{if arg=="--"{os.Args=append([]string{"go2rust"},os.Args[j+1:]...);os.Exit(Run())}}
 t.Fatal("missing selected SDK package actual CLI arguments")
}
func typedIRSDKPackageTestProfile(t *testing.T){
 t.Helper()
 t.Setenv("CGO_ENABLED","0");t.Setenv("GOENV","off");t.Setenv("GODEBUG","");t.Setenv("GOFIPS140","off");t.Setenv("GOCACHEPROG","")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
}
func typedIRSDKPackageTestSource(t *testing.T,caller string)string{
 t.Helper();root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 inputs:=map[string]string{"go.mod":"module example.test/selectedsdkproduct\n\ngo 1.26.3\n","main.go":caller}
 for name,raw:=range inputs{if err=os.WriteFile(filepath.Join(root,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
 verify:=func(){entries,err:=os.ReadDir(root);if err!=nil||len(entries)!=len(inputs){t.Fatal("different actual selected SDK caller roster",err)};for name,want:=range inputs{file:=filepath.Join(root,name);st,e:=os.Lstat(file);raw,e2:=os.ReadFile(file);if e!=nil||e2!=nil||!st.Mode().IsRegular()||st.Mode().Perm()!=0600||string(raw)!=want{t.Fatal("changed actual selected SDK caller",name,e,e2)}}}
 verify();t.Cleanup(verify);return root
}
func typedIRSDKPackageCLIRun(t *testing.T,dir,out,path,layout string,extra ...string)(int,[]byte,[]byte){
 t.Helper();binary,e:=os.Executable();if e!=nil{t.Fatal(e)}
 args:=[]string{"-test.run=^TestTypedIRSDKSourcePackageCLIChild$","--","translate","--source",dir,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out}
 if layout!="default"{args=append(args,"--rust-layout",layout)}
 if path!=""{args=append(args,"--sdk-source-package",path)}
 args=append(args,extra...)
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,binary,args...);cmd.Dir=dir;cmd.Env=append(os.Environ(),"RG_SDK_SOURCE_PACKAGE_CLI_CHILD=1")
 var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
 status:=0;if err:=cmd.Run();err!=nil{exit,ok:=err.(*exec.ExitError);if !ok||ctx.Err()!=nil{t.Fatal("actual selected SDK package command error",err,ctx.Err())};status=exit.ExitCode()}
 return status,stdout.Bytes(),stderr.Bytes()
}
func typedIRSDKPackageCLINoOutput(t *testing.T,out string,status int,stdout,stderr []byte,code,detail string){
 t.Helper();var reject Reject
 if status!=2||len(stdout)!=0||json.Unmarshal(stderr,&reject)!=nil||reject.Code==""||reject.Detail==""||code!=""&&reject.Code!=code||detail!=""&&!strings.Contains(reject.Detail,detail){t.Fatalf("different selected SDK package refusal status=%d stdout=%q stderr=%q",status,stdout,stderr)}
 if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("refused selected SDK request published output",out,err)}
 t.Logf("SDK_SOURCE_PACKAGE_ACTUAL_STOP code=%s detail=%s",reject.Code,reject.Detail)
}
func typedIRSDKPackageCLIReceipt(t *testing.T,out,path,caller string,expectedSDK int,status int,stdout,stderr []byte)typedIRSDKInitializedPublicReceipt{
 t.Helper()
 if status!=0||len(stderr)!=0{t.Fatalf("actual selected SDK ordinary CLI failed status=%d stdout=%q stderr=%q",status,stdout,stderr)}
 read:=func(name string)[]byte{t.Helper();p:=filepath.Join(out,filepath.FromSlash(name));st,e:=os.Lstat(p);raw,e2:=os.ReadFile(p);if !filepath.IsLocal(name)||e!=nil||e2!=nil||!st.Mode().IsRegular()||len(raw)==0{t.Fatal("missing actual selected SDK emitted file",name,e,e2)};return raw}
 var r typedIRSDKInitializedPublicReceipt
 if json.Unmarshal(read(typedIRSDKInitializedSourceReceiptPath),&r)!=nil||r.Schema!="go2rust-sdk-source-owner/v1"||r.Package!=path||r.Language!="1.26"||r.GoVersion!="go1.26.3"||r.GOOS!="linux"||r.GOARCH!="amd64"||r.GOAMD64!="v1"||r.CGOEnabled!="0"||r.PackageID==0||!typedIRSDKInitSHA(r.GoToolSHA256)||!typedIRSDKInitSHA(r.ExportSHA256)||len(r.Files)==0||expectedSDK>0&&len(r.Files)!=expectedSDK{t.Fatal("different actual selected SDK package public receipt",r)}
 if string(stdout)!=fmt.Sprintf("typed-ir: generated %d Go source counterparts\n",len(r.Files)+1){t.Fatal("different actual selected SDK output count",string(stdout))}
 var m struct{Schema,Backend string;Files []Entry;NotSelected []string `json:"not_selected"`}
 if json.Unmarshal(read("go2rust-manifest.json"),&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(r.Files)+1||len(m.NotSelected)!=0{t.Fatal("different actual selected SDK source manifest")}
 ownerRows:=map[string]Entry{}
 for _,e:=range m.Files{
  if e.Package==path{if _,dup:=ownerRows[e.Go];dup{t.Fatal("duplicate selected SDK manifest")};ownerRows[e.Go]=e
  }else if e.Go!="main.go"||e.Package!="example.test/selectedsdkproduct"||e.SHA256!=typedIRManualDigest([]byte(caller))||e.Role!="production"{t.Fatal("different actual caller source manifest",e)}
 }
 rawRoot,e:=typedIRGoOutput(out,"env","GOROOT");if e!=nil{t.Fatal(e)}
 goroot:=strings.TrimSuffix(string(rawRoot),"\n")
 tool,_,e:=typedIRSDKInitReadPhysical(filepath.Join(goroot,"bin","go"),typedIRSDKInitMaxExport);if e!=nil||typedIRManualDigest(tool)!=r.GoToolSHA256{t.Fatal("different actual emitted Go tool reference",e)}
 seen:=map[int]bool{}
 for _,f:=range r.Files{
  ent,ok:=ownerRows[f.GoSource];prefix:="__go2rust_sdk__/"+path+"/"
  if !ok||!strings.HasPrefix(f.GoSource,prefix)||filepath.Base(f.GoSource)!=strings.TrimPrefix(f.GoSource,prefix)||f.FileID==0||seen[f.FileID]||ent.Rust!=f.RustSource||ent.Role!="production"||ent.SHA256!=f.SourceSHA256{t.Fatal("different actual selected SDK counterpart",f)}
  seen[f.FileID]=true
  data,mode,e:=typedIRSDKInitReadPhysical(filepath.Join(goroot,"src",filepath.FromSlash(path),filepath.Base(f.GoSource)),typedIRSDKInitMaxFile)
  if e!=nil||len(data)!=f.SourceBytes||uint32(mode.Perm())!=f.SourceMode||typedIRManualDigest(data)!=f.SourceSHA256||typedIRManualDigest(read(f.RustSource))!=f.RustSHA256{t.Fatal("different actual selected SDK source or Rust bytes",f,e)}
  delete(ownerRows,f.GoSource)
 }
 if len(ownerRows)!=0||!bytes.Equal(read("LICENSE-Go"),go1263License)||!bytes.Equal(read("PATENTS-Go"),go1263Patents){t.Fatal("missing actual selected SDK source owner or license")}
 if _,e=os.Lstat(filepath.Join(out,typedIRSDKSourceSpecReceiptPath));!os.IsNotExist(e){t.Fatal("generic route emitted legacy whitelist receipt",e)}
 return r
}

// Independent physical counterpart check for the previously measured large
// initializer. This is a test metric, never source selection authority.
func typedIRSDKPackageLargePhysical(t *testing.T,out string,r typedIRSDKInitializedPublicReceipt){
 t.Helper();owners,total,max,n:=0,0,0,0
 for _,f:=range r.Files{
  raw,e:=os.ReadFile(filepath.Join(out,filepath.FromSlash(f.RustSource)));if e!=nil{t.Fatal(e)}
  lines:=strings.Split(string(raw),"\n");names:=[]string{}
  for i,line:=range lines{
   if !strings.HasPrefix(line,"fn __rg_init_action_"){continue}
   name,_,ok:=strings.Cut(strings.TrimPrefix(line,"fn "),"(");if !ok||!strings.HasSuffix(name,fmt.Sprintf("_%d",len(names)+1))||strings.Count(string(raw),name+"(")!=2{t.Fatal("different actual selected SDK action helper")}
   names=append(names,name);count:=0
   for j:=i+1;j<len(lines)&&strings.HasPrefix(lines[j],"let mut t_");j++{count++}
   total+=count;if count>max{max=count}
  }
  if len(names)==0{continue};owners++;n+=len(names)
  calls:=strings.Join(names,"();\n")+"();\n"
  if strings.Count(string(raw),calls)!=1{t.Fatal("different actual selected SDK initializer chronological wrapper")}
 }
 if owners!=1||n!=507||total!=32065||max!=2496{t.Fatalf("different actual selected SDK large initializer geometry: %d/%d/%d/%d",owners,n,total,max)}
 t.Logf("SDK_SOURCE_PACKAGE_LARGE_ACTUAL actions=%d values=%d max=%d",n,total,max)
}

func TestTypedIRSDKSourcePackageCLI(t *testing.T){
 typedIRSDKPackageTestProfile(t)
 type fixture struct{path,caller string;files,actions int;required bool}
 cases:=[]fixture{
  {"unicode/utf8",typedIRSDKPackageUTF8Caller,1,2,true},
  {"unicode",typedIRSDKPackageUnicodeCaller,5,507,true},
  // New independent SDK source shapes, deliberately not selection keys.
  // Their first actual ordinary barrier is reported, not bypassed.
  {"image/color","package main\nimport \"image/color\"\nfunc main(){r,g,b,a:=(color.RGBA{R:7,G:9,B:11,A:255}).RGBA();println(r,g,b,a)}\n",2,0,false},
  {"container/ring","package main\nimport \"container/ring\"\nfunc main(){var r ring.Ring;println(r.Len())}\n",1,0,false},
 }
 for _,f:=range cases{t.Run(strings.ReplaceAll(f.path,"/","-"),func(t *testing.T){
  dir:=typedIRSDKPackageTestSource(t,f.caller)
  root:=t.TempDir()
  for _,layout:=range []string{"default","readable-modules"}{t.Run(layout,func(t *testing.T){
   out:=filepath.Join(root,layout)
   rc,o,e:=typedIRSDKPackageCLIRun(t,dir,out,f.path,layout)
   if !f.required&&rc!=0{typedIRSDKPackageCLINoOutput(t,out,rc,o,e,"","");return}
   receipt:=typedIRSDKPackageCLIReceipt(t,out,f.path,f.caller,f.files,rc,o,e)
   if f.required&&len(receipt.InitOrder)!=f.actions{t.Fatal("different actual checked SDK initializer order")}
   if f.required&&f.actions==507{typedIRSDKPackageLargePhysical(t,out,receipt)}
   t.Logf("SDK_SOURCE_PACKAGE_ACTUAL path=%s layout=%s files=%d actions=%d",f.path,layout,len(receipt.Files),len(receipt.InitOrder))
  })}
 })}
 t.Run("refusals",func(t *testing.T){
  dir:=typedIRSDKPackageTestSource(t,typedIRSDKPackageUTF8Caller);root:=t.TempDir()
  for _,f:=range []struct{name,path,layout,detail string;extra []string}{
   {"invalid","../unicode","default","exactly one clean",nil},
   {"unknown","image/color","default","not one selected",nil},
   {"repeated","unicode/utf8","default","exactly one clean",[]string{"--sdk-source-package","unicode/utf8"}},
   {"legacy-conflict","unicode/utf8","default","exactly one clean",[]string{"--sdk-source-spec","go1.26.3-linux-amd64-v1/cmp"}},
   {"combined-readable","unicode/utf8","readable","not combined readable",nil},
   {"invalid-profile","unicode/utf8","default","incompatible explicit option",[]string{"--rust-source-map"}},
  }{out:=filepath.Join(root,f.name);rc,o,e:=typedIRSDKPackageCLIRun(t,dir,out,f.path,f.layout,f.extra...);typedIRSDKPackageCLINoOutput(t,out,rc,o,e,"typed-ir-sdk-source-package",f.detail)}
  for _,f:=range []struct{path,source string}{
   {"container/heap","package main\nimport \"container/heap\"\nfunc main(){_ = heap.Init}\n"},
   {"image/color/palette","package main\nimport \"image/color/palette\"\nfunc main(){println(len(palette.WebSafe))}\n"},
   {"math/bits","package main\nimport \"math/bits\"\nfunc main(){println(bits.OnesCount(7))}\n"},
  }{s:=typedIRSDKPackageTestSource(t,f.source);out:=filepath.Join(root,strings.ReplaceAll(f.path,"/","-"));rc,o,e:=typedIRSDKPackageCLIRun(t,s,out,f.path,"default");typedIRSDKPackageCLINoOutput(t,out,rc,o,e,"typed-ir-sdk-source-package","not one selected")}
  // Ordinary no-flag path remains its existing stock owner or refusal;
  // it can never acquire the new explicit source receipt.
  out:=filepath.Join(root,"no-flag")
  rc,o,e:=typedIRSDKPackageCLIRun(t,dir,out,"","default")
  if rc==0{if _,err:=os.Lstat(filepath.Join(out,typedIRSDKInitializedSourceReceiptPath));!os.IsNotExist(err){t.Fatal("ordinary no-flag path adopted SDK source",err)}}else{typedIRSDKPackageCLINoOutput(t,out,rc,o,e,"","")}
  // Legacy source selection remains deliberately independent.
  if typedIRSDKSourceSelectionKey("go1.26.3-linux-amd64-v1/cmp")!="cmp"||typedIRSDKSourceSelectionKey("go1.26.3-linux-amd64-v1/unicode")!=""{t.Fatal("old SDK versioned selection was broadened")}
 })
}

func TestTypedIRSDKSourcePackagePublicationFreshness(t *testing.T){
 typedIRSDKPackageTestProfile(t)
 dir:=typedIRSDKPackageTestSource(t,typedIRSDKPackageUTF8Caller)
 p,e:=loadTypedIRWithSDKSourcePackage(dir,".","unicode/utf8")
 if e!=nil||p==nil||p.pureSDKDiagnostic==nil{t.Fatal("actual selected SDK package source",e)}
 s:=p.pureSDKDiagnostic
 q,_,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil{t.Fatal(e)}
 if emitTypedIR(p,q)==nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("uncommitted selected SDK emission")}
 if e=s.commitInitializedOrdinary(p,q);e!=nil{t.Fatal(e)}
 actualPrepared:=s.initializedPrepared;copiedPrepared:=*actualPrepared;s.initializedPrepared=&copiedPrepared
 if emitTypedIR(p,q)==nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("copied prepared SDK emitter accepted")}
 s.initializedPrepared=actualPrepared
 stock:=q.stock;q.stock=nil
 if emitTypedIR(p,q)==nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("stale selected SDK stock emitter accepted")}
 q.stock=stock
 independent,e:=loadTypedIRWithSDKSourcePackage(dir,".","unicode/utf8");if e!=nil||independent==p{t.Fatal("different independent selected SDK source owner",e)}
 foreign,_,e:=typedIRErrorsJoinPrepareOrdinary(independent);if e!=nil||foreign==q{t.Fatal("different independent selected SDK planner",e)}
 if emitTypedIR(p,foreign)==nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("foreign selected SDK planner emitter accepted")}
 if p.checkSourceSnapshot()!=nil{t.Fatal("selected SDK emission controls changed source")}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 if e=s.commitInitializedPublicOutput(p,s.path);e!=nil{t.Fatal("actual common emitter output receipt",e)}
 emitted:=map[string][]byte{};for name,raw:=range p.Compiler.files{emitted[name]=append([]byte(nil),raw...)}
 if emitTypedIR(p,q)==nil||!reflect.DeepEqual(p.Compiler.files,emitted){t.Fatal("repeated selected SDK emission changed output")}
 out:=filepath.Join(t.TempDir(),"out")
 originalRoot:=p.Compiler.files["src/main.rs"];mutatedRoot:=append([]byte(nil),originalRoot...);mutatedRoot[len(mutatedRoot)-1]^=1
 p.Compiler.files["src/main.rs"]=mutatedRoot
 if s.addInitializedPublicReceipt(p,s.path)==nil{t.Fatal("accepted root mutation before adding publication receipt")}
 p.Compiler.files["src/main.rs"]=originalRoot
 if !reflect.DeepEqual(p.Compiler.files,emitted){t.Fatal("prepublication emitted inverse")}
 if e=s.addInitializedPublicReceipt(p,s.path);e!=nil{t.Fatal(e)}
 if e=s.validateInitializedPublicPublication(p,s.path,out);e!=nil{t.Fatal("actual selected SDK publication receipt",e)}
 baseline:=map[string][]byte{};for name,raw:=range p.Compiler.files{baseline[name]=append([]byte(nil),raw...)}
 receipt:=p.Compiler.files[typedIRSDKInitializedSourceReceiptPath];mut:=append([]byte(nil),receipt...);mut[0] ^= 1
 p.Compiler.files[typedIRSDKInitializedSourceReceiptPath]=mut
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted modified publication receipt")}
 p.Compiler.files[typedIRSDKInitializedSourceReceiptPath]=receipt
 original:=s.initializedPrepared;copyReceipt:=*original;s.initializedPrepared=&copyReceipt
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted copied prepared owner publication")}
 s.initializedPrepared=original
 rust:="src/go/"+strings.TrimSuffix(s.initializedFiles[0].logical,".go")+".rs";src:=p.Compiler.files[rust];changed:=append([]byte(nil),src...);changed[len(changed)-1]^=1;p.Compiler.files[rust]=changed
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted modified emitted source counterpart")}
 // Even a matching recomputed selected-source receipt cannot authorize
 // altered Rust after the successful common emitter was frozen.
 paired,e:=s.initializedPublicReceipt(p,s.path);if e!=nil||bytes.Equal(paired,receipt){t.Fatal("missing actual paired changed receipt control",e)}
 p.Compiler.files[typedIRSDKInitializedSourceReceiptPath]=paired
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted paired selected source body and recomputed publication receipt")}
 p.Compiler.files[typedIRSDKInitializedSourceReceiptPath]=receipt
 p.Compiler.files[rust]=src
 for _,path:=range []string{"src/main.rs","src/go/main.rs","src/go_memory.rs"}{
  raw:=p.Compiler.files[path];if len(raw)==0{t.Fatal("missing actual emitted source control",path)}
  change:=append([]byte(nil),raw...);change[len(change)-1]^=1;p.Compiler.files[path]=change
  if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted modified actual emitted caller/runtime/root",path)}
  p.Compiler.files[path]=raw
 }
 p.Compiler.files["unexpected-source.rs"]=[]byte("unexpected")
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted unexpected actual output path")}
 delete(p.Compiler.files,"unexpected-source.rs")
 owner:=s.initializedPublication;ownerCopy:=*owner;s.initializedPublication=&ownerCopy
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted copied emitted output owner")}
 s.initializedPublication=owner
 originalRow:=owner.final[rust];owner.final[rust]=typedIRSDKInitializedOutputFile{Bytes:len(changed),SHA256:typedIRManualDigest(changed)};p.Compiler.files[rust]=changed
 if s.validateInitializedPublicPublication(p,s.path,out)==nil{t.Fatal("accepted changed output roster and matching file")}
 owner.final[rust]=originalRow;p.Compiler.files[rust]=src
 if s.validateInitializedPublicPublication(p,"unicode",out)==nil{t.Fatal("accepted foreign publication selection")}
 if s.validateInitializedPublicPublication(p,s.path,filepath.Join(dir,"inside"))==nil{t.Fatal("source-inside publication accepted")}
 if !reflect.DeepEqual(p.Compiler.files,baseline)||s.validateInitializedPublicPublication(p,s.path,out)!=nil{t.Fatal("actual selected SDK publication inverse")}
 if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("read-only publication controls wrote output",err)}
 // The output map and receipt are deliberately unchanged; mutate only
 // actual private staged files after the initial positive stage check.
 for _,fixture:=range []struct{name string;mutate func(string)error}{
  {"body",func(stage string)error{path:=filepath.Join(stage,"src","main.rs");raw,e:=os.ReadFile(path);if e!=nil{return e};raw[len(raw)-1]^=1;return os.WriteFile(path,raw,0644)}},
  {"extra",func(stage string)error{return os.WriteFile(filepath.Join(stage,"unexpected.rs"),[]byte("unexpected"),0644)}},
  {"missing",func(stage string)error{return os.Remove(filepath.Join(stage,"src","main.rs"))}},
  {"symlink",func(stage string)error{path:=filepath.Join(stage,"src","main.rs");if e:=os.Remove(path);e!=nil{return e};return os.Symlink(filepath.Join(stage,"Cargo.toml"),path)}},
  {"extra-dir",func(stage string)error{return os.Mkdir(filepath.Join(stage,"unexpected-dir"),0700)}},
 }{
  dst:=filepath.Join(t.TempDir(),"out");reached:=false
  err:=p.Compiler.publishFilesCheckedStage(dst,"none",func(stage string)error{
   if e:=typedIRSDKInitializedStageFiles(stage,owner.final);e!=nil{return e}
   if e:=fixture.mutate(stage);e!=nil{t.Fatal("could not mutate actual staged fixture",fixture.name,e)}
   reached=true
   return typedIRSDKInitializedStageFiles(stage,owner.final)
  })
  if !reached||err==nil||!reflect.DeepEqual(p.Compiler.files,baseline){t.Fatal("accepted different actual staged output",fixture.name,err)}
  if _,e:=os.Lstat(dst);!os.IsNotExist(e){t.Fatal("refused staged output published",fixture.name,e)}
 }
 // A copied driver owner or mutated saved selected source order cannot
 // authorize a new command, regardless of current physical SDK bytes.
 selection:=s.initializedSelection
 if selection==nil{t.Fatal("missing actual selected driver receipt")}
 selectionCopy:=*selection;s.initializedSelection=&selectionCopy
 if s.recheckInitializedPublicSelection()==nil{t.Fatal("accepted copied driver owner")}
 s.initializedSelection=selection
 savedCompiled:=selection.compiled
 selection.compiled=append(append([]string(nil),savedCompiled...), "copied-sibling.go")
 if s.recheckInitializedPublicSelection()==nil{t.Fatal("accepted different frozen driver roster")}
 selection.compiled=savedCompiled
 // New build-eligible sibling in an owned neutral module: actual Go driver
 // selection first, copied test source only, then true fresh selection.
 // No modification of the real SDK or private initial graph.
 neutral:=typedIRSDKPackageTestSource(t,"package main\nfunc main(){}\n")
 raw,e:=typedIRGoOutput(neutral,"list","-mod=readonly","-deps","-export","-compiled","-json",".");if e!=nil{t.Fatal(e)}
 const neutralPath="example.test/selectedsdkproduct"
 initialMeta,initialCompiled,e:=typedIRSDKInitializedSelectionRow(raw,neutralPath)
 if e!=nil||len(initialCompiled)!=1||typedIRSDKInitializedCompareSelection(raw,neutralPath,initialMeta,initialCompiled)!=nil{t.Fatal("different initial neutral real Go selection",e)}
 sibling:=filepath.Join(neutral,"sibling.go")
 if e=os.WriteFile(sibling,[]byte("package main\nvar Added=1\n"),0600);e!=nil{t.Fatal(e)}
 defer os.Remove(sibling)
 changedRaw,e:=typedIRGoOutput(neutral,"list","-mod=readonly","-deps","-export","-compiled","-json",".");if e!=nil{t.Fatal(e)}
 _,changedCompiled,e:=typedIRSDKInitializedSelectionRow(changedRaw,neutralPath)
 if e!=nil||len(changedCompiled)!=2||typedIRSDKInitializedCompareSelection(changedRaw,neutralPath,initialMeta,initialCompiled)==nil{t.Fatal("accepted actual added build-eligible source sibling",e)}
 if e=os.Remove(sibling);e!=nil{t.Fatal(e)}
 restoredRaw,e:=typedIRGoOutput(neutral,"list","-mod=readonly","-deps","-export","-compiled","-json",".");if e!=nil||typedIRSDKInitializedCompareSelection(restoredRaw,neutralPath,initialMeta,initialCompiled)!=nil{t.Fatal("different actual restored neutral driver source selection",e)}
 if s.validateInitializedPublicPublication(p,s.path,out)!=nil||!reflect.DeepEqual(p.Compiler.files,baseline){t.Fatal("different physical/driver controls inverse")}
 // Exact public caller package rows and root module preimages are sealed
 // independently of the selected SDK row. Copied driver metadata cannot
 // authorize either a new caller selection or a new module input.
 callerPath:="example.test/selectedsdkproduct"
 callerRow,ok:=selection.callers[callerPath]
 if !ok||len(callerRow.Compiled)!=1||len(selection.callerModules)!=2||selection.callerModules[0].identity==nil{t.Fatal("missing actual selected caller provenance")}
 changedCaller:=callerRow
 changedCaller.Compiled=append(append([]string(nil),callerRow.Compiled...),"copied-caller.go")
 selection.callers[callerPath]=changedCaller
 if s.recheckInitializedPublicSelection()==nil{t.Fatal("accepted copied caller compiled roster")}
 selection.callers[callerPath]=callerRow
 savedIdentity:=selection.callerModules[0].identity
 foreignIdentity,e:=os.Lstat(filepath.Join(neutral,"go.mod"));if e!=nil||os.SameFile(savedIdentity,foreignIdentity){t.Fatal("missing independent module identity control",e)}
 selection.callerModules[0].identity=foreignIdentity
 if e=s.recheckInitializedPublicSelection();e==nil||!strings.Contains(e.Error(),"caller module file"){t.Fatal("accepted foreign physical caller module identity",e)}
 selection.callerModules[0].identity=savedIdentity
 // Mutations occur in the actual owned caller fixture after staging and
 // before the real pre-rename callback. The SDK distribution is untouched.
 callerModule:=filepath.Join(dir,"go.mod")
 moduleRaw,e:=os.ReadFile(callerModule);if e!=nil{t.Fatal(e)}
 olderModule:=bytes.Replace(moduleRaw,[]byte("go 1.26.3"),[]byte("go 1.25.0"),1)
 if bytes.Equal(olderModule,moduleRaw){t.Fatal("missing real caller language version")}
 actualSibling:=filepath.Join(dir,"sibling.go")
 for _,fixture:=range []struct{name string;mutate,restore func()error;reason string}{
  {"sibling",func()error{return os.WriteFile(actualSibling,[]byte("package main\nvar Added=1\n"),0600)},func()error{return os.Remove(actualSibling)},"caller driver source roster"},
  {"language",func()error{return os.WriteFile(callerModule,olderModule,0600)},func()error{return os.WriteFile(callerModule,moduleRaw,0600)},"caller driver source roster"},
  {"module-bytes",func()error{return os.WriteFile(callerModule,append(append([]byte(nil),moduleRaw...),[]byte("// custodied module bytes\n")...),0600)},func()error{return os.WriteFile(callerModule,moduleRaw,0600)},"caller"},
 }{
  dst:=filepath.Join(t.TempDir(),"out");reached:=false
  err:=p.Compiler.publishFilesCheckedStage(dst,"none",func(stage string)error{
   if e:=typedIRSDKInitializedStageFiles(stage,owner.final);e!=nil{return e}
   if e:=fixture.mutate();e!=nil{return e}
   reached=true
   defer func(){if e:=fixture.restore();e!=nil{t.Fatal("could not restore actual owned caller",fixture.name,e)}}()
   if fixture.name=="module-bytes"&&typedIRSDKInitializedCompareCallerModules(dir,selection.callerModules)==nil{t.Fatal("accepted changed physical module bytes alone")}
   return s.validateInitializedStagedPublication(p,s.path,dst,stage)
  })
  if !reached||err==nil||!strings.Contains(err.Error(),fixture.reason)||!reflect.DeepEqual(p.Compiler.files,baseline){t.Fatal("accepted different actual caller/module",fixture.name,err)}
  if _,e:=os.Lstat(dst);!os.IsNotExist(e){t.Fatal("refused caller/module output published",fixture.name,e)}
 }
 // The same real frozen Go driver has already returned when the owned caller
 // changes. Driver row names and the immutable staged bytes alone cannot
 // detect a body edit; exercise the exact final publication phase.
 callerFile:=filepath.Join(dir,"main.go")
 callerRaw,e:=os.ReadFile(callerFile);if e!=nil{t.Fatal(e)}
 postDriverCaller:=bytes.Replace(callerRaw,[]byte("aλ"),[]byte("bλ"),1)
 if bytes.Equal(postDriverCaller,callerRaw)||len(postDriverCaller)!=len(callerRaw){t.Fatal("missing owned caller body edit")}
 postDriverDst:=filepath.Join(t.TempDir(),"out");postDriverReached:=false
 e=p.Compiler.publishFilesCheckedStage(postDriverDst,"none",func(stage string)error{
  if err:=s.validateInitializedPublicPublication(p,s.path,postDriverDst);err!=nil{return err}
  if err:=s.recheckInitializedPublicSelection();err!=nil{return err}
  if err:=os.WriteFile(callerFile,postDriverCaller,0600);err!=nil{t.Fatal(err)}
  defer func(){if err:=os.WriteFile(callerFile,callerRaw,0600);err!=nil{t.Fatal("could not restore actual caller after driver return",err)}}()
  postDriverReached=true
  if err:=typedIRSDKInitializedStageFiles(stage,owner.final);err!=nil{t.Fatal("unexpected staged output change",err)}
  return s.validateInitializedStagedSnapshot(p,stage)
 })
 if !postDriverReached||e==nil||!strings.Contains(e.Error(),"source changed during translation")||!reflect.DeepEqual(p.Compiler.files,baseline){t.Fatal("accepted caller body changed after driver return",e)}
 if _,err:=os.Lstat(postDriverDst);!os.IsNotExist(err){t.Fatal("refused post-driver caller output published",err)}
 if p.checkSourceSnapshot()!=nil{t.Fatal("actual post-driver caller body inverse")}
 t.Log("SDK_SOURCE_PACKAGE_POST_DRIVER_CALLER restored=1")
 // The final source-only snapshot must also retain the caller's physical
 // module identity after the same external driver has returned.
 callerSum:=filepath.Join(dir,"go.sum")
 if _,err:=os.Lstat(callerSum);!os.IsNotExist(err){t.Fatal("expected absent owned caller sum",err)}
 for _,fixture:=range []struct{name,path string;mutate,restore func()error}{
  {"module",callerModule,func()error{return os.WriteFile(callerModule,olderModule,0600)},func()error{return os.WriteFile(callerModule,moduleRaw,0600)}},
  {"sum",callerSum,func()error{return os.WriteFile(callerSum,[]byte("example.invalid/changed v0.0.0 h1:changed\n"),0600)},func()error{return os.Remove(callerSum)}},
 }{
  dst:=filepath.Join(t.TempDir(),"out");reached:=false
  err:=p.Compiler.publishFilesCheckedStage(dst,"none",func(stage string)error{
   if e:=s.validateInitializedPublicPublication(p,s.path,dst);e!=nil{return e}
   if e:=s.recheckInitializedPublicSelection();e!=nil{return e}
   if e:=fixture.mutate();e!=nil{return e}
   reached=true
   defer func(){if e:=fixture.restore();e!=nil{t.Fatal("could not restore actual post-driver module",fixture.name,e)}}()
   if e:=p.checkSourceSnapshot();e!=nil{t.Fatal("unexpected Go source change",e)}
   if e:=typedIRSDKInitializedStageFiles(stage,owner.final);e!=nil{t.Fatal("unexpected staged output change",e)}
   return s.validateInitializedStagedSnapshot(p,stage)
  })
  if !reached||err==nil||!strings.Contains(err.Error(),"caller module")||!reflect.DeepEqual(p.Compiler.files,baseline){t.Fatal("accepted post-driver caller module change",fixture.name,err)}
  if _,e:=os.Lstat(dst);!os.IsNotExist(e){t.Fatal("refused post-driver caller module output published",fixture.path,e)}
  if e:=typedIRSDKInitializedCompareCallerModules(dir,selection.callerModules);e!=nil{t.Fatal("actual post-driver module inverse",fixture.name,e)}
 }
 t.Log("SDK_SOURCE_PACKAGE_POST_DRIVER_MODULE restored=2")
 if s.recheckInitializedPublicSelection()!=nil||s.validateInitializedPublicPublication(p,s.path,out)!=nil||!reflect.DeepEqual(p.Compiler.files,baseline){t.Fatal("actual caller selection/module inverse")}
 t.Log("SDK_SOURCE_PACKAGE_STAGED_COPIED restored=5 DRIVER_COPIED restored=2 SIBLING restored=1")
 t.Log("SDK_SOURCE_PACKAGE_CALLER_COPIED restored=2 CALLER_ACTUAL restored=3")
 t.Log("SDK_SOURCE_PACKAGE_EMISSION_COPIED restored=5 PUBLICATION_COPIED restored=13")
}
