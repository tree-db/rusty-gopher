package compiler

// Controlled neutral source/checker ownership only; no pretend SDK install
// or export encoding. The actual selected UTF8 observation below uses the
// real common Go list, physical export importer and ordinary loader.
import (
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
)

type typedIRSDKInitNeutralImporter struct{selected *types.Package}
func(i typedIRSDKInitNeutralImporter)Import(path string)(*types.Package,error){
 if i.selected==nil||i.selected.Path()!=path{return nil,fmt.Errorf("unexpected neutral import %s",path)}
 return i.selected,nil
}
func typedIRSDKInitNeutralFixture(t *testing.T,path string,source []string)(*typedIRSDKInitializedSourceIntent,typedIRGoEnvironment,GoPackage,GoPackage,*types.Package,string){
 t.Helper()
 root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 goroot:=filepath.Join(root,"goroot");dir:=filepath.Join(goroot,"src",filepath.FromSlash(path))
 if err=os.MkdirAll(dir,0700);err!=nil{t.Fatal(err)}
 userRoot:=filepath.Join(root,"user");if err=os.Mkdir(userRoot,0700);err!=nil{t.Fatal(err)}
 // Controlled neutral tool marker checks input custody only, never executes.
 if err=os.Mkdir(filepath.Join(goroot,"bin"),0700);err!=nil{t.Fatal(err)}
 toolRaw:=[]byte("neutral nonexecuted tool marker "+path)
 tool:=filepath.Join(goroot,"bin","go")
 if err=os.WriteFile(tool,toolRaw,0755);err!=nil{t.Fatal(err)}
 if err=os.Chmod(tool,0755);err!=nil{t.Fatal(err)}
 // This regular input tests the independent physical export custody
 // guard, not actual gc export decoding; the fake importer uses a
 // completely independent go/types check below.
 export:=filepath.Join(root,"neutral-independent-export-marker")
 if err=os.WriteFile(export,[]byte("neutral export custody "+path),0600);err!=nil{t.Fatal(err)}
 meta:=GoPackage{ImportPath:path,Name:"samples",Dir:dir,Export:export,DepOnly:true,Standard:true,Goroot:true}
 i:=&typedIRSDKInitializedSourceIntent{Path:path,Name:"samples",Language:"1.26",GoRoot:goroot,GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1",CGO:"0",GoFIPS140:"off",GoToolSHA256:typedIRManualDigest(toolRaw),ExportSHA256:typedIRManualDigest([]byte("neutral export custody "+path))}
 env:=typedIRGoEnvironment{GOROOT:goroot,GOVERSION:i.GoVersion,GOOS:i.GoOS,GOARCH:i.GoArch,GOAMD64:i.GoAMD64,CGO_ENABLED:i.CGO,GOFIPS140:i.GoFIPS140,GOPROXY:"off",GONOPROXY:"none",GOSUMDB:"off",GOVCS:"*:off"}
 names:=[]string{};raws:=map[string][]byte{}
 for index,s:=range source{
  name:=fmt.Sprintf("f%d.go",index);physical:=filepath.Join(dir,name)
  if err=os.WriteFile(physical,[]byte(s),0644);err!=nil{t.Fatal(err)}
  if err=os.Chmod(physical,0644);err!=nil{t.Fatal(err)}
  i.Files=append(i.Files,typedIRSDKInitFilePin{Name:name,Digest:typedIRManualDigest([]byte(s)),Bytes:len(s),Mode:0644})
  meta.GoFiles=append(meta.GoFiles,name);names=append(names,physical);raws[physical]=[]byte(s)
 }
 independent,err:=typedIRSDKInitChecker(path,"go1.26",names,raws);if err!=nil{t.Fatal(err)}
 user:=GoPackage{ImportPath:"example.test/user",Name:"user",Dir:userRoot,Imports:[]string{path}}
 return i,env,meta,user,independent.pkg,userRoot
}
func typedIRSDKInitNeutralLoader(user GoPackage,exported *types.Package,root string)*typedIRLoader{
 c:=&Compiler{root:root,fs:token.NewFileSet(),pkgs:map[string]*Package{user.ImportPath:{GoPackage:user}}}
 return &typedIRLoader{c:c,external:typedIRSDKInitNeutralImporter{exported},sizes:types.SizesFor("gc","amd64"),captured:map[*ast.File][]byte{}}
}
func TestTypedIRPrivateInitializedSDKInputOwnedNeutral(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 cases:=[]struct{path string;source []string;actions int}{
  {"neutral/records",[]string{
   "package samples\nconst (First=iota; Second; Third)\ntype Row struct{N int}\nvar Alias=Root\nvar Root=&Row{N:Second}\n",
   "package samples\nvar Other=&Row{N:Second}\nfunc Get()*Row{return Alias}\nfunc count[T string | []byte](s T) int { n:=len(s); n++; return n }\n"},3},
  {"neutral/tables",[]string{
   "package samples\ntype Row struct{N int}\nvar Fixed=[2]Row{{1},{2}}\n",
   "package samples\nvar Index=map[string]Row{\"first\":Fixed[0]}\nfunc Get()Row{return Index[\"first\"]}\nfunc smaller(n int) int { n--; return n }\n"},2},
 }
 receipts:=map[string]*typedIRPureSDKDiagnosticSource{}
 // Keep both physical fixture owners alive through the root cross-owner
 // borrowed TypeName control, which runs after both subtests return.
 fixtureLifetime:=t
 for _,c:=range cases{t.Run(c.path,func(t *testing.T){
  i,env,meta,user,exported,root:=typedIRSDKInitNeutralFixture(fixtureLifetime,c.path,c.source)
  makeLoader:=func()*typedIRLoader{return typedIRSDKInitNeutralLoader(user,exported,root)}
  compiled:=append([]string(nil),meta.GoFiles...)
  prepare:=func(l *typedIRLoader,w *typedIRSDKInitializedSourceIntent,row GoPackage,list []GoPackage,selected []string)(*typedIRPureSDKDiagnosticSource,error){
   return prepareTypedIRInitializedSDKSource(l,env,list,map[string]GoPackage{c.path:row},map[string][]string{c.path:selected},w)
  }
  frozen,err:=typedIRSDKFreezeInitializedIntent(i);if err!=nil{t.Fatal(err)}
  old:=i.Files[0].Digest;i.Files[0].Digest=i.Files[1].Digest
  if frozen.Files[0].Digest!=old{t.Fatal("caller changed frozen input roster")}
  i.Files[0].Digest=old
  // Decline every copy before installation in the actual loader map.
  refuse:=func(w *typedIRSDKInitializedSourceIntent,row GoPackage,list []GoPackage,selected []string){
   l:=makeLoader();r,e:=prepare(l,w,row,list,selected)
   if e==nil||r!=nil||l.c.pkgs[c.path]!=nil||l.pureSDK!=nil{t.Fatal("unsupported/stale selected owner installed")}
  }
  wrong:=*frozen;wrong.Files=append([]typedIRSDKInitFilePin(nil),frozen.Files...);wrong.Files[0].Digest=wrong.Files[1].Digest
  refuse(&wrong,meta,[]GoPackage{meta,user},compiled)
  wrong=*frozen;wrong.Files=append([]typedIRSDKInitFilePin(nil),frozen.Files...);wrong.Files[0],wrong.Files[1]=wrong.Files[1],wrong.Files[0]
  refuse(&wrong,meta,[]GoPackage{meta,user},compiled)
  extra:=append(append([]string(nil),compiled...),"extra.go")
  refuse(frozen,meta,[]GoPackage{meta,user},extra)
  wrong=*frozen;wrong.ExportSHA256=typedIRManualDigest([]byte("different independent export"))
  refuse(&wrong,meta,[]GoPackage{meta,user},compiled)
  other:=GoPackage{ImportPath:"neutral/opaque",Standard:true,Goroot:true,Imports:[]string{c.path}}
  refuse(frozen,meta,[]GoPackage{meta,user,other},compiled)
  remapped:=user;remapped.ImportMap=map[string]string{"other/path":c.path}
  refuse(frozen,meta,[]GoPackage{meta,remapped},compiled)
  imported:=meta;imported.Imports=[]string{"fmt"}
  refuse(frozen,imported,[]GoPackage{imported,user},compiled)
  refuse(frozen,meta,[]GoPackage{meta,meta,user},compiled)
  // Real source/checker object beats its independent corroborating
  // export in the existing ordinary import resolver.
  l:=makeLoader();r,err:=prepare(l,frozen,meta,[]GoPackage{meta,user},compiled)
  if err!=nil{t.Fatal(err)};l.pureSDK=r
  selected,err:=l.check(c.path);if err!=nil{t.Fatal(err)}
  if err=r.checkChecked(l);err!=nil{t.Fatal(err)}
  if selected==exported||selected!=r.owner.Type||r.initProof.actions!=c.actions||r.initProof.globals!=c.actions{t.Fatal("different neutral checked source owner/action receipt")}
  u,err:=parser.ParseFile(l.c.fs,filepath.Join(root,"user.go"),"package user\nimport q \""+c.path+"\"\nvar Visible=q.Get()\n",parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
  info:=&types.Info{Uses:map[*ast.Ident]types.Object{}}
  config:=types.Config{Importer:typedIRPackageImporter{l,l.c.pkgs[user.ImportPath]},GoVersion:"go1.26",Sizes:l.sizes}
  consumer,err:=config.Check(user.ImportPath,l.c.fs,[]*ast.File{u},info);if err!=nil{t.Fatal(err)}
  chosen:=selected.Scope().Lookup("Get");exportGet:=exported.Scope().Lookup("Get")
  calls:=0
  for id,obj:=range info.Uses{if id.Name=="Get"{if obj!=chosen||obj==exportGet{t.Fatal("consumer imported export instead of actual source")};calls++}}
  if calls!=1||len(consumer.Imports())!=1||consumer.Imports()[0]!=selected||
    !types.Identical(consumer.Scope().Lookup("Visible").Type(),chosen.Type().(*types.Signature).Results().At(0).Type())||
    types.Identical(consumer.Scope().Lookup("Visible").Type(),exportGet.Type().(*types.Signature).Results().At(0).Type()){t.Fatal("different actual independent nominal source import identity")}
  restores:=0
  adverse:=func(change,restore func()){
   t.Helper();change();if r.revalidateInitializedProof()==nil{t.Fatal("copied initialized source receipt accepted")};restore()
   if err:=r.revalidateInitializedProof();err!=nil{t.Fatal("actual initialized source receipt did not restore",err)};restores++
  }
  f0,f1:=r.owner.Files[0],r.owner.Files[1]
  adverse(func(){r.owner.Files[0]=f1},func(){r.owner.Files[0]=f0})
  oldIntent:=r.initializedIntent.Files[0]
  adverse(func(){r.initializedIntent.Files[0]=r.initializedIntent.Files[1]},func(){r.initializedIntent.Files[0]=oldIntent})
  original:=r.owner.Type
  adverse(func(){r.owner.Type=exported},func(){r.owner.Type=original})
  exportRaw,err:=os.ReadFile(meta.Export);if err!=nil{t.Fatal(err)}
  write:=func(path string,b []byte,mode os.FileMode){t.Helper();if err:=os.WriteFile(path,b,mode);err!=nil{t.Fatal(err)}}
  adverse(func(){write(meta.Export,[]byte("changed neutral export bytes"),0600)},func(){write(meta.Export,exportRaw,0600)})
  physical:=r.initializedFiles[0].physical;raw:=r.initializedFiles[0].raw
  adverse(func(){write(physical,append(append([]byte(nil),raw...),byte('\n')),0644)},func(){write(physical,raw,0644)})
  adverse(func(){r.owner.GoFiles=append([]string(nil),r.owner.GoFiles[1:]...)},func(){r.owner.GoFiles=append([]string(nil),compiled...)})
  tool:=filepath.Join(i.GoRoot,"bin","go");toolRaw,err:=os.ReadFile(tool);if err!=nil{t.Fatal(err)}
  adverse(func(){write(tool,[]byte("changed neutral tool marker"),0755)},func(){write(tool,toolRaw,0755)})
  receipts[c.path]=r
  t.Logf("GENERIC_INITIALIZED_OWNER_NEUTRAL %s files=%d actions=%d copied=%d restored",c.path,len(r.initializedFiles),r.initProof.actions,restores)
 })}
 a,b:=receipts[cases[0].path],receipts[cases[1].path]
 if a==nil||b==nil||a.checked==b.checked||a.exported==b.exported||reflect.DeepEqual(a.initProof.exportReceipt,b.initProof.exportReceipt)||
  types.Identical(a.checked.Scope().Lookup("Row").Type(),b.checked.Scope().Lookup("Row").Type()){t.Fatal("neutral selected source owners merged")}
 var borrowed *ast.Ident
 for id,obj:=range a.owner.Info.Uses{if id.Name=="Row"&&obj==a.checked.Scope().Lookup("Row"){borrowed=id;break}}
 if borrowed==nil{t.Fatal("missing actual neutral named source occurrence")}
 own:=a.owner.Info.Uses[borrowed]
 a.owner.Info.Uses[borrowed]=b.checked.Scope().Lookup("Row")
 if a.revalidateInitializedProof()==nil{t.Fatal("borrowed equal-spelling foreign nominal occurrence accepted")}
 a.owner.Info.Uses[borrowed]=own
 if err:=a.revalidateInitializedProof();err!=nil{t.Fatal("actual neutral owner did not restore",err)}
 t.Log("GENERIC_INITIALIZED_OWNER_CROSS_OWNER_COPY_RESTORED")
 // Real generic constraint and increment/decrement checked metadata are
 // nonlexical Types entries. They are unavailable through the published
 // source owner, even though the source has the same checked semantics.
 for _,r:=range []*typedIRPureSDKDiagnosticSource{a,b}{
  p:=r.initializedProjection
  if p==nil||r.owner.Info!=p.info||len(p.detached)==0||len(p.detached)!=r.initProof.detached{t.Fatal("missing independently checked detached metadata census")}
  hasLiteral,hasInterface:=false,false
  for x,tv:=range p.detached{
   if _,ok:=r.owner.Info.Types[x];ok||p.owned[x]{t.Fatal("detached Types metadata leaked to source")}
   switch x.(type){case *ast.BasicLit:hasLiteral=true;case *ast.InterfaceType:hasInterface=true}
   // Inject the actual detached checker key (not a lexical node) into the
   // ordinary live map and require refusal/restoration.
   r.owner.Info.Types[x]=tv
   if r.revalidateInitializedProof()==nil{t.Fatal("detached Types key accepted as owned")}
   delete(r.owner.Info.Types,x)
   if err:=r.revalidateInitializedProof();err!=nil{t.Fatal("actual source partition did not restore",err)}
   // No other semantic map may promote an implementation-only AST node.
   r.owner.Info.Implicits[x]=r.checked.Scope().Lookup("Row")
   if r.revalidateInitializedProof()==nil{t.Fatal("detached implicit object occurrence accepted")}
   delete(r.owner.Info.Implicits,x)
   if err:=r.revalidateInitializedProof();err!=nil{t.Fatal("actual implicit source inverse did not restore",err)}
  }
  if !hasLiteral||r==a&&!hasInterface{t.Fatal("missing actual neutral checker-generated literal or implicit interface")}
  t.Logf("GENERIC_INITIALIZED_OWNER_DETACHED_DIAGNOSTIC_ONLY count=%d literal=%t implicit=%t",len(p.detached),hasLiteral,hasInterface)
 }
 // A foreign detached node is never a source key in another owner.
 for x,tv:=range a.initializedProjection.detached{
  b.owner.Info.Types[x]=tv
  if b.revalidateInitializedProof()==nil{t.Fatal("foreign detached Types key accepted as owned")}
  delete(b.owner.Info.Types,x)
  if err:=b.revalidateInitializedProof();err!=nil{t.Fatal("foreign detached metadata restore failed",err)}
  break
 }
 // Replacing an actual parser occurrence with a copied identifier of the
 // same spelling and position cannot acquire source authority.
 var sourceID *ast.Ident
 for _,f:=range a.owner.Files{ast.Inspect(f,func(n ast.Node)bool{
  if v,ok:=n.(*ast.ValueSpec);ok&&len(v.Names)>0&&v.Names[0].Name=="Alias"{sourceID=v.Names[0];clone:=*sourceID;v.Names[0]=&clone
   if a.revalidateInitializedProof()==nil{t.Fatal("copied lexical source node accepted")}
   v.Names[0]=sourceID;return false}
  return sourceID==nil
 })}
 if sourceID==nil||a.revalidateInitializedProof()!=nil{t.Fatal("actual lexical source did not restore")}
 t.Log("GENERIC_INITIALIZED_OWNER_DETACHED_CROSS_AND_LEXICAL_COPY_RESTORED")
}

// Prospective holdout: exact independently read untouched SDK source is
// caller intent, not a package key or grant. Preserve honest first STOP
// for any unmeasured ordinary source/graph/provider boundary. No emission.
func TestTypedIRPrivateInitializedSDKInputOwnedUTF8Observation(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 t.Setenv("GOENV","off");t.Setenv("GODEBUG","");t.Setenv("GOFIPS140","off");t.Setenv("GOCACHEPROG","")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 rawRoot,err:=typedIRGoOutput(t.TempDir(),"env","GOROOT");if err!=nil{t.Fatal(err)}
 root:=runtime.GOROOT()
 if string(rawRoot)!=root+"\n"{t.Fatal("different current Go driver GOROOT")}
 physical:=filepath.Join(root,"src","unicode","utf8","utf8.go")
 st,err:=os.Lstat(physical);if err!=nil||!st.Mode().IsRegular(){t.Fatal("missing exact holdout source",err)}
 toolRaw,toolMode,err:=typedIRSDKInitReadPhysical(filepath.Join(root,"bin","go"),typedIRSDKInitMaxExport);if err!=nil||toolMode.Perm()&0111==0{t.Fatal("missing actual pinned Go tool",err)}
 intent:=&typedIRSDKInitializedSourceIntent{Path:"unicode/utf8",Name:"utf8",Language:"1.26",GoRoot:root,GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1",CGO:"0",GoFIPS140:"off",GoToolSHA256:typedIRManualDigest(toolRaw),Files:[]typedIRSDKInitFilePin{{Name:"utf8.go",Digest:"3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",Bytes:17440,Mode:uint32(st.Mode().Perm())}}}
 if _,err=typedIRSDKFreezeInitializedIntent(intent);err!=nil{t.Fatal(err)}
 source,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 inputs:=map[string]string{"go.mod":"module example.test/utf8holdout\n\ngo 1.26.3\n","main.go":"package main\nimport \"unicode/utf8\"\nfunc main(){r,n:=utf8.DecodeRuneInString(\"λ\");println(r,n,utf8.RuneCountInString(\"aλ\"),utf8.ValidString(\"\\xff\"))}\n"}
 for name,body:=range inputs{if err=os.WriteFile(filepath.Join(source,name),[]byte(body),0600);err!=nil{t.Fatal(err)}}
 verify:=func(){t.Helper();entries,e:=os.ReadDir(source);if e!=nil||len(entries)!=len(inputs){t.Fatal("different untouched caller roster",e)};for name,want:=range inputs{file:=filepath.Join(source,name);info,e:=os.Lstat(file);if e!=nil||!info.Mode().IsRegular()||info.Mode().Perm()!=0600{t.Fatal("different untouched caller input",name,e)};got,e:=os.ReadFile(file);if e!=nil||string(got)!=want{t.Fatal("changed untouched caller",name,e)}}}
 verify();t.Cleanup(verify)
 p,e:=loadTypedIRWithPrivateInitializedSDKSource(source,".",intent)
 if e!=nil{t.Logf("GENERIC_INITIALIZED_OWNER_HONEST_STOP stage=load err=%v",e);return}
 if p==nil||p.pureSDKDiagnostic==nil||p.pureSDKDiagnostic.checkProgram(p)!=nil||p.checkSourceSnapshot()!=nil{t.Fatal("different actual initialized source owner")}
 r:=p.pureSDKDiagnostic
 p.StockPaths[r.path]=true
 if r.checkProgram(p)==nil{t.Fatal("copied stock source owner overlap admitted")}
 delete(p.StockPaths,r.path)
 if r.checkProgram(p)!=nil{t.Fatal("actual source owner did not restore after copied stock overlap")}
 t.Logf("GENERIC_INITIALIZED_OWNER_ACTUAL_SOURCE files=%d actions=%d globals=%d rows=%d detached=%d",len(r.initializedFiles),r.initProof.actions,r.initProof.globals,r.initProof.rows,r.initProof.detached)
 q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil{t.Logf("GENERIC_INITIALIZED_OWNER_HONEST_STOP stage=ordinary err=%v",e);return}
 if q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual ordinary graph")}
 roles,roleErr:=typedIRSDKInitSourceSymbolRoles(p,r.owner,q.familyBindings)
 if roleErr!=nil{t.Logf("GENERIC_INITIALIZED_OWNER_HONEST_STOP stage=symbol-role canonical=%d concrete=%d locals=%d err=%v",roles.Canonical,roles.Functions,roles.Locals,roleErr);return}
 t.Logf("GENERIC_INITIALIZED_OWNER_ACTUAL_SYMBOL_ROLES selected canonical=%d concrete=%d locals=%d",roles.Canonical,roles.Functions,roles.Locals)
 if e=r.checkInitializedOrdinary(p,q);e!=nil{t.Logf("GENERIC_INITIALIZED_OWNER_HONEST_STOP stage=provider-overlap err=%v",e);return}
 // Before commitment the original canonical-only source gate cannot be
 // used as a post-prepare source snapshot. Observe both paths separately.
 if p.checkSourceSnapshot()==nil{t.Fatal("uncommitted ordinary source snapshot admitted instance rows")}
 if e=r.commitInitializedOrdinary(p,q);e!=nil{t.Fatal("actual prepared owner commit",e)}
 if e=p.checkSourceSnapshot();e!=nil{t.Fatal("actual prepared source snapshot",e)}
 committed:=r.initializedPrepared
 if committed==nil{t.Fatal("missing actual prepared owner receipt")}
 checkPrepared:=func(){t.Helper();if e:=p.checkSourceSnapshot();e!=nil{t.Fatal("actual prepared owner inverse",e)};if e:=r.checkInitializedOrdinary(p,q);e!=nil{t.Fatal("actual ordinary owner inverse",e)}}
 rejectPrepared:=func(){t.Helper();if p.checkSourceSnapshot()==nil{t.Fatal("copied prepared owner receipt admitted")}}
 r.initializedPrepared=nil;rejectPrepared();r.initializedPrepared=committed;checkPrepared()
 copied:=*committed;r.initializedPrepared=&copied;rejectPrepared();r.initializedPrepared=committed;checkPrepared()
 foreignProgram:=*p;oldProgram:=committed.program;committed.program=&foreignProgram;rejectPrepared();committed.program=oldProgram;checkPrepared()
 oldBindings:=q.familyBindings;q.familyBindings=nil;rejectPrepared();q.familyBindings=oldBindings;checkPrepared()
 oldStock:=q.stock;q.stock=nil;rejectPrepared();q.stock=oldStock;checkPrepared()
 if r.commitInitializedOrdinary(p,q)==nil{t.Fatal("repeated prepared owner transaction admitted")};checkPrepared()
 t.Log("GENERIC_INITIALIZED_OWNER_PREPARED_PHASE actual initial and restored source snapshot copied=6")
 var consumer *types.Package
 for _,pkg:=range p.Packages[1:]{for _,dep:=range pkg.Source.Type.Imports(){if dep==r.checked{consumer=pkg.Source.Type;break}}}
 if consumer==nil{t.Fatal("missing actual ordinary direct source importer")}
 original:=q.standardUses
 copyUses:=make(map[*types.Package]map[*types.Package]bool,len(original)+1)
 for src,uses:=range original{cloned:=map[*types.Package]bool{};for dep,used:=range uses{cloned[dep]=used};copyUses[src]=cloned}
 if copyUses[consumer]==nil{copyUses[consumer]=map[*types.Package]bool{}}
 copyUses[consumer][r.checked]=true
 q.standardUses=copyUses
 if r.checkInitializedOrdinary(p,q)==nil{t.Fatal("copied standard provider ownership overlap admitted")}
 if p.checkSourceSnapshot()==nil{t.Fatal("copied provider overlap admitted by prepared snapshot")}
 q.standardUses=original
 if e=r.checkInitializedOrdinary(p,q);e!=nil{t.Fatal("different actual ordinary inverse",e)}
 if e=p.checkSourceSnapshot();e!=nil{t.Fatal("different actual prepared source inverse",e)}
 t.Log("GENERIC_INITIALIZED_OWNER_ACTUAL_GRAPH copied provider overlap restored; no emission or runtime grant")
}

// Independent ordinary compiler graphs exercise real concrete binding tables,
// without substituting an export owner or selecting an SDK package.
func TestTypedIRPrivateInitializedSDKInputOwnedSymbolRoles(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const module="example.test/symbolroles"
 const body="package main\nvar Root=3\nfunc sample[T ~int|~int64](v T) T { local:=v;return local }\nfunc main(){a:=sample[int](Root);b:=sample[int64](4);println(a,b)}\n"
 makeGraph:=func()(*IRProgram,*Package,*typedIRInstanceBindings){
  t.Helper()
  dir,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
  inputs:=map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":body}
  for name,raw:=range inputs{if err=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
  verify:=func(){t.Helper();rows,e:=os.ReadDir(dir);if e!=nil||len(rows)!=len(inputs){t.Fatal("different role fixture roster",e)};for name,want:=range inputs{path:=filepath.Join(dir,name);st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()!=0600{t.Fatal("different role fixture input",name,e)};raw,e:=os.ReadFile(path);if e!=nil||string(raw)!=want{t.Fatal("different role fixture bytes",name,e)}}}
  verify();t.Cleanup(verify)
  p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
  q,_,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||q.familyBindings==nil{t.Fatal("actual role fixture ordinary preparation",e)}
  if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
  var source *Package
  for _,pkg:=range p.Packages[1:]{if pkg.Path==module{if source!=nil{t.Fatal("duplicate role fixture owner")};source=pkg.Source}}
  if source==nil{t.Fatal("missing role fixture owner")}
  return p,source,q.familyBindings
 }
 p,s,b:=makeGraph()
 p2,s2,b2:=makeGraph()
 if s==s2||s.Type==s2.Type||s.Type.Path()!=s2.Type.Path(){t.Fatal("missing independent same-path source worlds")}
 a,e:=typedIRSDKInitSourceSymbolRoles(p,s,b);if e!=nil{t.Fatal(e)}
 z,e:=typedIRSDKInitSourceSymbolRoles(p2,s2,b2);if e!=nil||a!=z||a.Canonical==0||a.Functions!=2||a.Locals<4{t.Fatal("different actual role census",a,z,e)}
 check:=func(){t.Helper();if got,e:=typedIRSDKInitSourceSymbolRoles(p,s,b);e!=nil||got!=a{t.Fatal("role fixture inverse failed",got,e)}}
 reject:=func(){t.Helper();if _,e:=typedIRSDKInitSourceSymbolRoles(p,s,b);e==nil{t.Fatal("copied physical source role admitted")}}
 root:=p.symbolIDs[s.Type.Scope().Lookup("Root")]
 foreign:=s2.Type.Scope().Lookup("Root")
 if root==0||foreign==nil{t.Fatal("missing canonical root")}
 old:=p.Symbols[root];p.Symbols[root].Object=foreign;reject();p.Symbols[root]=old;check()
 // A canonical row must never be replaced with a second source-owned
 // noncanonical row, even under a fresh physical row number.
 duplicate:=old;duplicate.ID=IRSymbolID(len(p.Symbols));p.Symbols=append(p.Symbols,duplicate);reject();p.Symbols=p.Symbols[:len(p.Symbols)-1];check()
 // Paired canonical table and row fabrication with the live package,
 // spelling, position and type is not an original checked declaration.
 fake:=types.NewVar(old.Object.Pos(),s.Type,old.Name,old.Object.Type())
 duplicate.Object=fake
 p.Symbols=append(p.Symbols,duplicate);p.symbolIDs[fake]=duplicate.ID;reject()
 delete(p.symbolIDs,fake);p.Symbols=p.Symbols[:len(p.Symbols)-1];check()
 var instances []IRInstanceID
 for _,x:=range b.Graph.Instances(){if x.Package==s&&len(x.Args)!=0&&x.Origin.Name()=="sample"{instances=append(instances,x.ID)}}
 if len(instances)!=2{t.Fatal("missing exact concrete sample instances")}
 ia,ib:=instances[0],instances[1]
 sa,sb:=b.functions[ia],b.functions[ib]
 b.functions[ia]=sb;reject();b.functions[ia]=sa;check()
 var o types.Object
 for key:=range b.locals[ia]{if key.Name()=="local"{o=key;break}}
 if o==nil{t.Fatal("missing actual specialized lexical local")}
 la,lb:=b.locals[ia][o],b.locals[ib][o]
 if la==0||lb==0||la==lb||p.Symbols[la].Type==p.Symbols[lb].Type{t.Fatal("different physical local specialization absent")}
 b.locals[ia][o]=lb;reject();b.locals[ia][o]=la;check()
 ls:=p.Symbols[la];p.Symbols[la].Type=p.Symbols[lb].Type;reject();p.Symbols[la]=ls;check()
 delete(b.locals[ia],o);reject();b.locals[ia][o]=la;check()
 if _,e:=typedIRSDKInitSourceSymbolRoles(p,s,b2);e==nil{t.Fatal("foreign concrete binding tables admitted")}
 if verifyTypedIR(p)!=nil||p.checkSourceSnapshot()!=nil||verifyTypedIR(p2)!=nil||p2.checkSourceSnapshot()!=nil{t.Fatal("ordinary source/graph inverse")}
 t.Logf("GENERIC_INITIALIZED_OWNER_ACTUAL_SYMBOL_ROLES independent=2 canonical=%d concrete=%d locals=%d copied=8",a.Canonical,a.Functions,a.Locals)
}
