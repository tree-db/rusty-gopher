package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "sort"
 "strings"
)

// Generic explicit selected-package source route. Import path chooses only
// an actual Go driver dependency row; no package name grants semantics.
func typedIRSDKInitSelectionPath(path string)bool{
 if path==""||!filepath.IsLocal(path)||filepath.ToSlash(filepath.Clean(path))!=path||strings.ContainsAny(path,"\\:") {return false}
 for _,part:=range strings.Split(path,"/"){
  if part==""||strings.HasPrefix(part,"."){return false}
  for _,c:=range part{if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='_'||c=='-'||c=='.'){return false}}
 }
 return true
}

func typedIRSDKInitCaptureLauncher(env typedIRGoEnvironment,launcher string)(string,error){
 if env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOAMD64!="v1"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""||env.CGO_ENABLED!="0"||env.GOFIPS140!="off"||env.GODEBUG!=""||env.GOCACHEPROG!=""||
    env.GOPROXY!="off"||env.GONOPROXY!="none"||env.GOSUMDB!="off"||env.GOVCS!="*:off"||!filepath.IsAbs(env.GOROOT)||filepath.Clean(env.GOROOT)!=env.GOROOT||!filepath.IsAbs(launcher){
  return "",fmt.Errorf("selected SDK package requires the exact ordinary local Go profile")
 }
 canonical,e:=filepath.EvalSymlinks(env.GOROOT);if e!=nil||canonical!=env.GOROOT{return "",fmt.Errorf("different selected SDK toolchain root")}
 actual,e:=filepath.EvalSymlinks(launcher);wanted:=filepath.Join(env.GOROOT,"bin","go")
 if e!=nil||actual!=wanted{return "",fmt.Errorf("different selected SDK Go launcher")}
 raw,mode,e:=typedIRSDKInitReadPhysical(wanted,typedIRSDKInitMaxExport)
 if e!=nil||mode.Perm()&0111==0{return "",fmt.Errorf("different selected SDK physical Go tool")}
 return typedIRManualDigest(raw),nil
}

func typedIRSDKInitCheckLicenses(root string)error{
 for _,row:=range []struct{name string;want []byte}{{"LICENSE",go1263License},{"PATENTS",go1263Patents}}{
  raw,_,err:=typedIRSDKInitReadPhysical(filepath.Join(root,row.name),typedIRSDKInitMaxFile)
  if err!=nil||!bytes.Equal(raw,row.want){return fmt.Errorf("different selected SDK distribution license %s",row.name)}
 }
 return nil
}

func typedIRSDKInitCaptureSelectedIntent(env typedIRGoEnvironment,launcher,toolDigest string,list []GoPackage,stock map[string]GoPackage,compiled map[string][]string,path string)(*typedIRSDKInitializedSourceIntent,error){
 if !typedIRSDKInitSelectionPath(path)||!typedIRSDKInitSHA(toolDigest){return nil,fmt.Errorf("different requested SDK dependency")}
 now,e:=typedIRSDKInitCaptureLauncher(env,launcher);if e!=nil||now!=toolDigest{return nil,fmt.Errorf("selected SDK launcher changed during source selection")}
 if e=typedIRSDKInitCheckLicenses(env.GOROOT);e!=nil{return nil,e}
 meta,ok:=stock[path];dir:=filepath.Join(env.GOROOT,"src",filepath.FromSlash(path))
 if !ok||!meta.Standard||!meta.Goroot||!meta.DepOnly||meta.ImportPath!=path||meta.Name==""||meta.Module!=nil||meta.ForTest!=""||meta.Dir!=dir||meta.Export==""||len(meta.GoFiles)==0||len(meta.GoFiles)>256||len(compiled[path])!=len(meta.GoFiles)||
    len(meta.Imports)+len(meta.ImportMap)+len(meta.CgoFiles)+len(meta.SFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.FFiles)+len(meta.HFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)+len(meta.IgnoredGoFiles)+len(meta.IgnoredOtherFiles)!=0{
  return nil,fmt.Errorf("requested SDK dependency is not one selected ordinary no-import source owner")
 }
 rawMeta,e:=json.Marshal(meta);if e!=nil{return nil,e}
 matches:=0
 for _,row:=range list{if row.ImportPath==path{got,e:=json.Marshal(row);if e!=nil||!bytes.Equal(got,rawMeta){return nil,fmt.Errorf("different actual SDK selection evidence")};matches++}}
 if matches!=1{return nil,fmt.Errorf("missing unique actual requested SDK dependency")}
 i:=&typedIRSDKInitializedSourceIntent{Path:path,Name:meta.Name,Language:"1.26",GoRoot:env.GOROOT,GoVersion:env.GOVERSION,GoOS:env.GOOS,GoArch:env.GOARCH,GoAMD64:env.GOAMD64,GoFlags:env.GOFLAGS,GoExperiment:env.GOEXPERIMENT,CGO:env.CGO_ENABLED,GoFIPS140:env.GOFIPS140,GoDebug:env.GODEBUG,GoCacheProg:env.GOCACHEPROG,GoToolSHA256:toolDigest}
 seen:=map[string]bool{};total:=0
 for ordinal,name:=range meta.GoFiles{
  if name==""||!filepath.IsLocal(name)||filepath.Base(name)!=name||strings.ContainsAny(name,"\\:")||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go")||seen[name]{return nil,fmt.Errorf("different selected SDK file name")}
  seen[name]=true
  path:=filepath.Join(dir,name)
  if compiled[i.Path][ordinal]!=name&&compiled[i.Path][ordinal]!=path{return nil,fmt.Errorf("different actual SDK compiled source order")}
  raw,mode,e:=typedIRSDKInitReadPhysical(path,typedIRSDKInitMaxFile)
  if e!=nil||mode.Perm()!=0444&&mode.Perm()!=0644||!in(filepath.Join(env.GOROOT,"src"),path){return nil,fmt.Errorf("different actual selected SDK source file")}
  total+=len(raw);if total>typedIRSDKInitMaxSource{return nil,fmt.Errorf("selected SDK source exceeds exact bounded scope")}
  i.Files=append(i.Files,typedIRSDKInitFilePin{Name:name,Digest:typedIRManualDigest(raw),Bytes:len(raw),Mode:uint32(mode.Perm())})
 }
 i.ExportSHA256,e=typedIRSDKInitReadExport(meta.Export);if e!=nil{return nil,e}
 return typedIRSDKFreezeInitializedIntent(i)
}


// The public route has exactly one actual driver selection recheck, using
// the same captured launcher, root, profile and arguments as the initial
// load. Private diagnostics and legacy source routes have no such receipt.
type typedIRSDKInitializedSelectionOwner struct{
 self *typedIRSDKInitializedSelectionOwner
 source *typedIRPureSDKDiagnosticSource
 launcher,root,path string
 env,envArgs,listArgs []string
 environment typedIRGoEnvironment
 selectedMeta []byte
 compiled []string
 seal string
}
func typedIRSDKInitializedSelectionSeal(r *typedIRSDKInitializedSelectionOwner)string{
 if r==nil{return ""}
 raw,e:=json.Marshal(struct{Launcher,Root,Path string;Env,EnvArgs,ListArgs []string;Environment typedIRGoEnvironment;Meta []byte;Compiled []string}{r.launcher,r.root,r.path,r.env,r.envArgs,r.listArgs,r.environment,r.selectedMeta,r.compiled})
 if e!=nil{return ""};return typedIRManualDigest(raw)
}
func(s *typedIRPureSDKDiagnosticSource)bindInitializedPublicSelection(probe *exec.Cmd,frozen,envArgs,listArgs []string,environment typedIRGoEnvironment)error{
 if s==nil||s.initializedIntent==nil||s.initializedSelection!=nil||s.compiler==nil||probe==nil||probe.Dir!=s.compiler.root||
    !typedIRExampleGOENVDisabled(frozen,environment.GOENV)||len(listArgs)!=7||!reflect.DeepEqual(listArgs[:6],[]string{"list","-mod=readonly","-deps","-export","-compiled","-json"})||
    len(envArgs)<2||envArgs[0]!="env"||envArgs[1]!="-json"||len(s.selectedMeta)==0||len(s.selectedCompiled)==0{return fmt.Errorf("different actual selected SDK frozen driver selection")}
 digest,e:=typedIRSDKInitCaptureLauncher(environment,probe.Path)
 if e!=nil||digest!=s.initializedIntent.GoToolSHA256{return fmt.Errorf("different actual selected SDK frozen driver launcher")}
 r:=&typedIRSDKInitializedSelectionOwner{source:s,launcher:probe.Path,root:probe.Dir,path:s.path,env:append([]string(nil),frozen...),envArgs:append([]string(nil),envArgs...),listArgs:append([]string(nil),listArgs...),environment:environment,selectedMeta:append([]byte(nil),s.selectedMeta...),compiled:append([]string(nil),s.selectedCompiled...)}
 r.self=r;r.seal=typedIRSDKInitializedSelectionSeal(r);if r.seal==""{return fmt.Errorf("missing actual frozen selection seal")};s.initializedSelection=r;return nil
}
func typedIRSDKInitializedSelectionRow(raw []byte,path string)([]byte,[]string,error){
 dec:=json.NewDecoder(bytes.NewReader(raw));seen:=map[string]bool{}
 var meta []byte;var compiled []string
 for {
  var row typedIRSelectedListPackage
  if e:=dec.Decode(&row);e==io.EOF{break}else if e!=nil{return nil,nil,e}
  q:=row.GoPackage
  if q.ImportPath==""||seen[q.ImportPath]{return nil,nil,fmt.Errorf("different final Go selected package roster")}
  seen[q.ImportPath]=true
  if q.ImportPath==path{var e error;meta,e=json.Marshal(q);if e!=nil{return nil,nil,e};compiled=append([]string(nil),row.CompiledGoFiles...)}
 }
 if len(meta)==0||len(compiled)==0{return nil,nil,fmt.Errorf("missing final selected package")}
 return meta,compiled,nil
}
func typedIRSDKInitializedCompareSelection(raw []byte,path string,expected []byte,compiled []string)error{
 now,files,e:=typedIRSDKInitializedSelectionRow(raw,path)
 if e!=nil||!bytes.Equal(now,expected)||!reflect.DeepEqual(files,compiled){return fmt.Errorf("different final selected SDK driver source roster: %v",e)}
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)recheckInitializedPublicSelection()error{
 if s==nil||s.initializedIntent==nil||s.initializedSelection==nil||s.compiler==nil||s.owner==nil{return fmt.Errorf("missing actual selected SDK frozen driver receipt")}
 r:=s.initializedSelection
 if r.self!=r||r.source!=s||r.seal==""||r.seal!=typedIRSDKInitializedSelectionSeal(r)||r.path!=s.path||r.root!=s.compiler.root||!bytes.Equal(r.selectedMeta,s.selectedMeta)||!reflect.DeepEqual(r.compiled,s.selectedCompiled)||
    !typedIRExampleGOENVDisabled(r.env,r.environment.GOENV)||len(r.listArgs)!=7||!reflect.DeepEqual(r.listArgs[:6],[]string{"list","-mod=readonly","-deps","-export","-compiled","-json"})||len(r.envArgs)<2||r.envArgs[0]!="env"||r.envArgs[1]!="-json"{return fmt.Errorf("different actual selected SDK frozen driver receipt")}
 if e:=typedIRSDKInitCheckGoTool(s.initializedIntent,r.launcher);e!=nil{return e}
 probe:=&exec.Cmd{Path:r.launcher,Dir:r.root}
 raw,e:=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,r.env,r.envArgs...),"env")
 var actual typedIRGoEnvironment
 if e!=nil||json.Unmarshal(raw,&actual)!=nil||actual!=r.environment{return fmt.Errorf("different final selected SDK frozen Go profile")}
 digest,e:=typedIRSDKInitCaptureLauncher(actual,r.launcher);if e!=nil||digest!=s.initializedIntent.GoToolSHA256{return fmt.Errorf("different final selected SDK launcher")}
 raw,e=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,r.env,r.listArgs...),"list");if e!=nil{return e}
 if e=typedIRSDKInitializedCompareSelection(raw,r.path,r.selectedMeta,r.compiled);e!=nil{return e}
 // The actual selected physical bytes and export still must match after the
 // final driver selection, not merely its names or cached metadata.
 for _,pin:=range s.initializedIntent.Files{
  physical:=filepath.Join(s.sdkRoot,filepath.FromSlash(s.path),pin.Name)
  if _,e=typedIRSDKInitReadPinned(s.sdkRoot,physical,pin);e!=nil{return e}
 }
 if now,e:=typedIRSDKInitReadExport(s.owner.Export);e!=nil||now!=s.initializedExportDigest{return fmt.Errorf("different final selected SDK physical export")}
 if e=typedIRSDKInitCheckGoTool(s.initializedIntent,r.launcher);e!=nil{return e}
 return typedIRSDKInitCheckLicenses(s.initializedIntent.GoRoot)
}
// Compare the actual staged regular files and expected directory closure to
// the final immutable emitted receipt, immediately before rename. The stage
// is private, not a claim of protection against unrelated same-UID mutation
// after validation.
func typedIRSDKInitializedStageFiles(stage string,expected map[string]typedIRSDKInitializedOutputFile)error{
 bad:=func()error{return fmt.Errorf("different actual selected SDK staged output roster")}
 if !filepath.IsAbs(stage)||filepath.Clean(stage)!=stage||len(expected)==0{return bad()}
 base,e:=filepath.EvalSymlinks(stage);if e!=nil||base!=stage{return bad()}
 root,e:=os.Lstat(stage);if e!=nil||!root.IsDir()||root.Mode().Perm()&0077!=0{return bad()}
 dirs:=map[string]bool{".":true}
 for name,row:=range expected{
  if name==""||!filepath.IsLocal(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||row.Bytes<0||!typedIRSDKInitSHA(row.SHA256){return bad()}
  for parent:=filepath.Dir(name);parent!=".";parent=filepath.Dir(parent){dirs[filepath.ToSlash(parent)]=true}
 }
 seen:=map[string]bool{};seenDirs:=map[string]bool{}
 e=filepath.WalkDir(stage,func(path string,d os.DirEntry,err error)error{
  if err!=nil{return err}
  rel,e:=filepath.Rel(stage,path);if e!=nil||!filepath.IsLocal(rel){return bad()};name:=filepath.ToSlash(rel)
  st,e:=os.Lstat(path);if e!=nil{return e}
  if st.IsDir(){if !dirs[name]||seenDirs[name]{return bad()};seenDirs[name]=true;return nil}
  want,ok:=expected[name]
  if !ok||seen[name]||!st.Mode().IsRegular()||st.Size()!=int64(want.Bytes){return bad()}
  f,e:=os.Open(path);if e!=nil{return e};defer f.Close()
  before,e:=f.Stat();if e!=nil||!os.SameFile(st,before)||before.Mode()!=st.Mode()||before.Size()!=st.Size(){return bad()}
  raw,e:=io.ReadAll(io.LimitReader(f,int64(want.Bytes)+1))
  if e!=nil||len(raw)!=want.Bytes||typedIRManualDigest(raw)!=want.SHA256{return bad()}
  after,e:=f.Stat();if e!=nil||!os.SameFile(st,after)||after.Mode()!=st.Mode()||after.Size()!=st.Size()||!after.ModTime().Equal(st.ModTime()){return bad()}
  live,e:=os.Lstat(path);if e!=nil||!os.SameFile(st,live)||live.Mode()!=st.Mode()||live.Size()!=st.Size()||!live.ModTime().Equal(st.ModTime()){return bad()}
  seen[name]=true;return nil
 })
 if e!=nil{return e}
 live,e:=os.Lstat(stage);if e!=nil||!os.SameFile(root,live)||!live.IsDir()||live.Mode()!=root.Mode()||len(seen)!=len(expected)||len(seenDirs)!=len(dirs){return bad()}
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)validateInitializedStagedPublication(p *IRProgram,path,out,stage string)error{
 if e:=s.validateInitializedPublicPublication(p,path,out);e!=nil{return e}
 if e:=s.recheckInitializedPublicSelection();e!=nil{return e}
 return typedIRSDKInitializedStageFiles(stage,s.initializedPublication.final)
}

const typedIRSDKInitializedSourceReceiptPath="go2rust-sdk-source-owner.json"

// Complete immutable output custody belongs to the actual successful common
// emitter and committed source/ordinary transaction, not to a recomputed
// mutable manifest or runtime file. The only later additions are the exact
// publication receipt and canonical license bytes.
type typedIRSDKInitializedOutputFile struct{
 Bytes int
 SHA256 string
}
type typedIRSDKInitializedOutputOwner struct{
 self *typedIRSDKInitializedOutputOwner
 source *typedIRPureSDKDiagnosticSource
 program *IRProgram
 prepared *typedIRSDKInitPreparedOwner
 emitted,final map[string]typedIRSDKInitializedOutputFile
 emittedSeal,finalSeal string
}
func typedIRSDKInitializedOutputRoster(files map[string][]byte)(map[string]typedIRSDKInitializedOutputFile,error){
 if len(files)==0{return nil,fmt.Errorf("missing actual selected SDK emitted output")}
 out:=make(map[string]typedIRSDKInitializedOutputFile,len(files))
 for name,raw:=range files{
  if name==""||!filepath.IsLocal(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||raw==nil{return nil,fmt.Errorf("different selected SDK output roster")}
  out[name]=typedIRSDKInitializedOutputFile{Bytes:len(raw),SHA256:typedIRManualDigest(raw)}
 }
 return out,nil
}
func typedIRSDKInitializedOutputSeal(rows map[string]typedIRSDKInitializedOutputFile)string{
 raw,e:=json.Marshal(rows);if e!=nil{panic(e)}
 return typedIRManualDigest(raw)
}
func typedIRSDKInitializedOutputMatches(a,b map[string]typedIRSDKInitializedOutputFile)bool{
 if len(a)==0||len(a)!=len(b){return false}
 for name,row:=range a{if other,ok:=b[name];!ok||other!=row{return false}}
 return true
}
func(s *typedIRPureSDKDiagnosticSource)commitInitializedPublicOutput(p *IRProgram,path string)error{
 if s==nil||p==nil||p.Compiler==nil||p.pureSDKDiagnostic!=s||s.initializedIntent==nil||s.initializedIntent.Path!=path||s.path!=path||s.initializedPrepared==nil||s.initializedPublication!=nil{return fmt.Errorf("different actual selected SDK emitted output owner")}
 if e:=p.checkSourceSnapshot();e!=nil{return e}
 if _,exists:=p.Compiler.files[typedIRSDKInitializedSourceReceiptPath];exists{return fmt.Errorf("selected SDK source owner receipt collision")}
 rows,e:=typedIRSDKInitializedOutputRoster(p.Compiler.files);if e!=nil{return e}
 owner:=&typedIRSDKInitializedOutputOwner{source:s,program:p,prepared:s.initializedPrepared,emitted:rows,emittedSeal:typedIRSDKInitializedOutputSeal(rows)}
 owner.self=owner;s.initializedPublication=owner
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)initializedPublicOutputOwner(p *IRProgram,final bool)(*typedIRSDKInitializedOutputOwner,error){
 if s==nil||p==nil||p.Compiler==nil||p.pureSDKDiagnostic!=s||s.initializedPublication==nil{return nil,fmt.Errorf("missing selected SDK emitted output receipt")}
 r:=s.initializedPublication
 if r.self!=r||r.source!=s||r.program!=p||r.prepared==nil||r.prepared!=s.initializedPrepared||r.emittedSeal!=typedIRSDKInitializedOutputSeal(r.emitted){return nil,fmt.Errorf("different selected SDK emitted output receipt")}
 expected:=r.emitted
 if final{
  if len(r.final)==0||r.finalSeal!=typedIRSDKInitializedOutputSeal(r.final){return nil,fmt.Errorf("missing exact final selected SDK publication roster")}
  expected=r.final
 }else if r.final!=nil||r.finalSeal!=""{return nil,fmt.Errorf("repeated selected SDK publication receipt")}
 actual,e:=typedIRSDKInitializedOutputRoster(p.Compiler.files)
 if e!=nil||!typedIRSDKInitializedOutputMatches(actual,expected){return nil,fmt.Errorf("different actual selected SDK emitted output bytes")}
 return r,nil
}

type typedIRSDKInitializedPublicFile struct{
 GoSource string `json:"go_source"`
 RustSource string `json:"rust_source"`
 SourceSHA256 string `json:"source_sha256"`
 RustSHA256 string `json:"rust_sha256"`
 SourceBytes int `json:"source_bytes"`
 SourceMode uint32 `json:"source_mode"`
 FileID int `json:"file_id"`
}
type typedIRSDKInitializedPublicReceipt struct{
 Schema string `json:"schema"`
 Package string `json:"package"`
 Language string `json:"language"`
 GoVersion string `json:"go_version"`
 GOOS string `json:"goos"`
 GOARCH string `json:"goarch"`
 GOAMD64 string `json:"goamd64"`
 CGOEnabled string `json:"cgo_enabled"`
 GoToolSHA256 string `json:"go_tool_sha256"`
 ExportSHA256 string `json:"export_sha256"`
 PackageID int `json:"package_id"`
 InitFunction int `json:"initializer_function"`
 InitFuncs []int `json:"initializer_functions"`
 InitOrder [][]int `json:"init_order_lhs_symbols"`
 InitPackages []int `json:"init_package_order"`
 Files []typedIRSDKInitializedPublicFile `json:"files"`
}

func(s *typedIRPureSDKDiagnosticSource)initializedPublicReceipt(p *IRProgram,path string)([]byte,error){
 if s==nil||p==nil||p.Compiler==nil||p.pureSDKDiagnostic!=s||s.initializedIntent==nil||s.initializedIntent.Path!=path||s.path!=path||
    !typedIRSDKInitSelectionPath(path)||s.initializedPrepared==nil||s.initializedIntent.ExportSHA256==""||s.initializedIntent.ExportSHA256!=s.initializedExportDigest||p.Compiler.typedIRReadableLocals||p.readableModulePlan!=nil{
  return nil,fmt.Errorf("different actual selected SDK publication owner")
 }
 if err:=p.checkSourceSnapshot();err!=nil{return nil,err}
 if err:=typedIRSDKInitCheckLicenses(s.initializedIntent.GoRoot);err!=nil{return nil,err}
 c:=p.Compiler
 expected:=[]Entry{}
 for i:=1;i<len(p.Files);i++{
  f:=p.Files[i];if f.ID!=IRFileID(i)||f.Package==0||int(f.Package)>=len(p.Packages)||len(f.Source)==0{return nil,fmt.Errorf("different actual selected SDK emitted source file")}
  rust:="src/go/"+strings.TrimSuffix(f.Path,".go")+".rs"
  if len(c.files[rust])==0||!bytes.HasPrefix(c.files[rust],[]byte("// Typed Go source counterpart: "+f.Path+"\n")){return nil,fmt.Errorf("missing actual selected SDK source counterpart")}
  expected=append(expected,Entry{Go:f.Path,Rust:rust,Package:p.Packages[f.Package].Path,Role:"production",SHA256:typedIRManualDigest(f.Source)})
 }
 sort.Slice(expected,func(i,j int)bool{return expected[i].Go<expected[j].Go})
 var actual struct{Schema,Backend string;Files []Entry;NotSelected []string `json:"not_selected"`}
 if err:=json.Unmarshal(c.files["go2rust-manifest.json"],&actual);err!=nil||actual.Schema!="go2rust-manifest/v1"||actual.Backend!="typed-ir"||len(actual.NotSelected)!=0||len(expected)!=len(actual.Files)||len(expected)!=len(c.manifest){return nil,fmt.Errorf("different actual selected SDK emitted manifest")}
 for i,row:=range expected{if row!=actual.Files[i]||row!=c.manifest[i]{return nil,fmt.Errorf("different selected SDK source manifest inverse")}}
 id:=p.packageIDs[s.checked];if id==0||int(id)>=len(p.Packages){return nil,fmt.Errorf("missing actual selected SDK package")}
 pkg:=p.Packages[id];profile:=p.StockProfile;intent:=s.initializedIntent
 if profile==nil||len(pkg.Files)!=len(intent.Files)||len(pkg.Files)!=len(s.initializedFiles){return nil,fmt.Errorf("different actual selected SDK output package")}
 receipt:=typedIRSDKInitializedPublicReceipt{Schema:"go2rust-sdk-source-owner/v1",Package:path,Language:s.language,GoVersion:profile.GoVersion,GOOS:profile.GoOS,GOARCH:profile.GoArch,GOAMD64:profile.GoAMD64,CGOEnabled:s.checkedCGO,GoToolSHA256:intent.GoToolSHA256,ExportSHA256:s.initializedExportDigest,PackageID:int(id),InitFunction:int(pkg.InitFunction),InitFuncs:[]int{},InitOrder:[][]int{},InitPackages:[]int{},Files:[]typedIRSDKInitializedPublicFile{}}
 for _,symbol:=range pkg.InitFuncs{receipt.InitFuncs=append(receipt.InitFuncs,int(symbol))}
 for _,init:=range pkg.InitOrder{
  if init==nil{return nil,fmt.Errorf("missing actual selected SDK initializer")}
  symbols:=[]int{}
  for _,lhs:=range init.Lhs{if lhs==nil{return nil,fmt.Errorf("different actual selected SDK initializer lhs")};sid:=p.symbolIDs[lhs];if lhs.Name()!="_"&&(sid==0||int(sid)>=len(p.Symbols)||p.Symbols[sid].Object!=lhs){return nil,fmt.Errorf("different actual selected SDK initializer symbol")};symbols=append(symbols,int(sid))}
  receipt.InitOrder=append(receipt.InitOrder,symbols)
 }
 for _,owner:=range p.InitPackages{receipt.InitPackages=append(receipt.InitPackages,int(owner))}
 for i,r:=range s.initializedFiles{
  fid:=p.fileIDs[r.file];if fid==0||int(fid)>=len(p.Files)||pkg.Files[i]!=fid{return nil,fmt.Errorf("different selected SDK source file receipt")}
  rust:="src/go/"+strings.TrimSuffix(r.logical,".go")+".rs";raw:=c.files[rust]
  if len(raw)==0||typedIRManualDigest(r.raw)!=intent.Files[i].Digest||len(r.raw)!=intent.Files[i].Bytes{return nil,fmt.Errorf("different actual selected SDK file bytes")}
  receipt.Files=append(receipt.Files,typedIRSDKInitializedPublicFile{GoSource:r.logical,RustSource:rust,SourceSHA256:intent.Files[i].Digest,RustSHA256:typedIRManualDigest(raw),SourceBytes:intent.Files[i].Bytes,SourceMode:intent.Files[i].Mode,FileID:int(fid)})
 }
 raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{return nil,e}
 return append(raw,'\n'),nil
}
func(s *typedIRPureSDKDiagnosticSource)addInitializedPublicReceipt(p *IRProgram,path string)error{
 owner,e:=s.initializedPublicOutputOwner(p,false);if e!=nil{return e}
 raw,e:=s.initializedPublicReceipt(p,path);if e!=nil{return e}
 if _,exists:=p.Compiler.files[typedIRSDKInitializedSourceReceiptPath];exists{return fmt.Errorf("selected SDK source owner receipt collision")}
 for name,want:=range map[string][]byte{"LICENSE-Go":go1263License,"PATENTS-Go":go1263Patents}{if prior,ok:=p.Compiler.files[name];ok&&!bytes.Equal(prior,want){return fmt.Errorf("selected SDK source owner license collision")}}
 expected:=make(map[string]typedIRSDKInitializedOutputFile,len(owner.emitted)+3)
 for name,row:=range owner.emitted{expected[name]=row}
 for name,content:=range map[string][]byte{"LICENSE-Go":go1263License,"PATENTS-Go":go1263Patents,typedIRSDKInitializedSourceReceiptPath:raw}{expected[name]=typedIRSDKInitializedOutputFile{Bytes:len(content),SHA256:typedIRManualDigest(content)}}
 p.Compiler.emitGo1263Licenses()
 p.Compiler.files[typedIRSDKInitializedSourceReceiptPath]=raw
 actual,e:=typedIRSDKInitializedOutputRoster(p.Compiler.files)
 if e!=nil||!typedIRSDKInitializedOutputMatches(actual,expected){return fmt.Errorf("different selected SDK publication additions")}
 owner.final=expected;owner.finalSeal=typedIRSDKInitializedOutputSeal(expected)
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)validateInitializedPublicPublication(p *IRProgram,path,out string)error{
 if _,e:=s.initializedPublicOutputOwner(p,true);e!=nil{return e}
 dst,e:=s.publicOutput(p,out);if e!=nil||dst!=out{return fmt.Errorf("different selected SDK source owner output at publication: %v",e)}
 raw,e:=s.initializedPublicReceipt(p,path);if e!=nil{return e}
 if !bytes.Equal(raw,p.Compiler.files[typedIRSDKInitializedSourceReceiptPath])||!bytes.Equal(p.Compiler.files["LICENSE-Go"],go1263License)||!bytes.Equal(p.Compiler.files["PATENTS-Go"],go1263Patents){return fmt.Errorf("different selected SDK source owner publication receipt")}
 return nil
}
