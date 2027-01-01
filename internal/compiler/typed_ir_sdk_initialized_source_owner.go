package compiler

import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "strconv"
 "strings"
)

// An explicit input-owned request; equality with this receipt is not a
// distribution signature or independent claim that the bytes are official Go.
type typedIRSDKInitFilePin struct{Name,Digest string; Bytes int; Mode uint32}
type typedIRSDKInitializedSourceIntent struct{
 Path,Name,Language,GoRoot,GoVersion,GoOS,GoArch,GoAMD64,GoFlags,GoExperiment,CGO,GoFIPS140,GoDebug,GoCacheProg,GoToolSHA256 string
 Files []typedIRSDKInitFilePin
 ExportSHA256 string // optional independently supplied expected physical export hash
}
const typedIRSDKInitMaxFile=8<<20
const typedIRSDKInitMaxSource=32<<20
const typedIRSDKInitMaxExport=64<<20
func typedIRSDKInitSHA(s string)bool{
 b,e:=hex.DecodeString(s)
 return e==nil&&len(b)==32&&strings.ToLower(s)==s
}
func typedIRSDKFreezeInitializedIntent(i *typedIRSDKInitializedSourceIntent)(*typedIRSDKInitializedSourceIntent,error){
 bad:=func()(*typedIRSDKInitializedSourceIntent,error){return nil,fmt.Errorf("different explicit initialized SDK source intent")}
 if i==nil||i.Path==""||i.Name==""||!token.IsIdentifier(i.Name)||i.Name=="_"||
  !filepath.IsLocal(i.Path)||filepath.ToSlash(filepath.Clean(i.Path))!=i.Path||strings.ContainsAny(i.Path,"\\:")||
  !filepath.IsAbs(i.GoRoot)||filepath.Clean(i.GoRoot)!=i.GoRoot||
  i.GoVersion!="go1.26.3"||i.GoOS!="linux"||i.GoArch!="amd64"||i.GoAMD64!="v1"||i.GoFlags!=""||i.GoExperiment!=""||i.CGO!="0"||i.Language!="1.26"||i.GoFIPS140!="off"||i.GoDebug!=""||i.GoCacheProg!=""||!typedIRSDKInitSHA(i.GoToolSHA256)||
  len(i.Files)==0||len(i.Files)>256||i.ExportSHA256!=""&&!typedIRSDKInitSHA(i.ExportSHA256){return bad()}
 for _,piece:=range strings.Split(i.Path,"/"){if piece==""||piece=="."||piece==".."||strings.HasPrefix(piece,"."){return bad()}}
 seen:=map[string]bool{};total:=0
 for _,f:=range i.Files{
  if f.Name==""||!filepath.IsLocal(f.Name)||filepath.Base(f.Name)!=f.Name||strings.ContainsAny(f.Name,"\\:")||
    !strings.HasSuffix(f.Name,".go")||strings.HasSuffix(f.Name,"_test.go")||seen[f.Name]||!typedIRSDKInitSHA(f.Digest)||
    f.Bytes<=0||f.Bytes>typedIRSDKInitMaxFile||(f.Mode!=0444&&f.Mode!=0644){return bad()}
  total+=f.Bytes;if total>typedIRSDKInitMaxSource{return bad()};seen[f.Name]=true
 }
 result:=*i;result.Files=append([]typedIRSDKInitFilePin(nil),i.Files...)
 return &result,nil
}
func typedIRSDKInitIntentDigest(i *typedIRSDKInitializedSourceIntent)string{
 raw,e:=json.Marshal(i);if e!=nil{panic(e)}
 return typedIRManualDigest(raw)
}
func typedIRSDKInitReadPhysical(path string,max int)([]byte,os.FileMode,error){
 bad:=func()([]byte,os.FileMode,error){return nil,0,fmt.Errorf("different bounded physical initialized SDK input")}
 if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return bad()}
 actual,e:=filepath.EvalSymlinks(path);if e!=nil||actual!=path{return bad()}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>int64(max){return bad()}
 f,e:=os.Open(path);if e!=nil{return bad()};defer f.Close()
 before,e:=f.Stat();if e!=nil||!os.SameFile(st,before)||before.Size()!=st.Size()||before.Mode()!=st.Mode(){return bad()}
 raw,e:=io.ReadAll(io.LimitReader(f,int64(max)+1));if e!=nil||int64(len(raw))!=st.Size(){return bad()}
 after,e:=f.Stat();if e!=nil||!os.SameFile(st,after)||after.Size()!=st.Size()||after.Mode()!=st.Mode()||!after.ModTime().Equal(st.ModTime()){return bad()}
 live,e:=os.Lstat(path);if e!=nil||!os.SameFile(st,live)||live.Size()!=st.Size()||live.Mode()!=st.Mode()||!live.ModTime().Equal(st.ModTime()){return bad()}
 return raw,st.Mode(),nil
}
func typedIRSDKInitReadPinned(root,path string,pin typedIRSDKInitFilePin)([]byte,error){
 actual,e:=filepath.EvalSymlinks(root)
 if e!=nil||actual!=root||!in(root,path){return nil,fmt.Errorf("different canonical initialized SDK root")}
 raw,mode,e:=typedIRSDKInitReadPhysical(path,pin.Bytes)
 if e!=nil||len(raw)!=pin.Bytes||uint32(mode.Perm())!=pin.Mode||typedIRManualDigest(raw)!=pin.Digest{return nil,fmt.Errorf("different initialized SDK physical source bytes/extent/mode")}
 return raw,nil
}
func typedIRSDKInitCheckGoTool(intent *typedIRSDKInitializedSourceIntent,launcher string)error{
 if intent==nil||!filepath.IsAbs(launcher){return fmt.Errorf("different initialized SDK Go launcher")}
 actual,e:=filepath.EvalSymlinks(launcher)
 wanted:=filepath.Join(intent.GoRoot,"bin","go")
 if e!=nil||actual!=wanted{return fmt.Errorf("different canonical initialized SDK Go tool")}
 raw,mode,e:=typedIRSDKInitReadPhysical(wanted,typedIRSDKInitMaxExport)
 if e!=nil||mode.Perm()&0111==0||typedIRManualDigest(raw)!=intent.GoToolSHA256{return fmt.Errorf("different initialized SDK Go tool pin")}
 return nil
}
func typedIRSDKInitReadExport(path string)(string,error){
 raw,_,e:=typedIRSDKInitReadPhysical(path,typedIRSDKInitMaxExport)
 if e!=nil{return "",e}
 return typedIRManualDigest(raw),nil
}
type typedIRSDKInitSourceFile struct{
 file *ast.File
 tokenFile *token.File
 physical,logical,virtual,digest string
 raw []byte
}
type typedIRSDKInitSourceProof struct{
 owner,exported *types.Package
 compiler *Compiler
 path,sdkRoot,language,cgo,metadataDigest,intentDigest,exportDigest string
 compiled []string
 info *types.Info
 projection *typedIRSDKInitProjection
 exportReceipt *typedIRSDKInitExportReceipt
 files []*ast.File
 tokens []*token.File
 digest string
 actions,globals,nodes,rows,detached int
}
func (s *typedIRPureSDKDiagnosticSource)sourceOrigin(a *ast.File)(typedIRSDKInitSourceFile,bool){
 if s==nil||a==nil{return typedIRSDKInitSourceFile{},false}
 if s.initializedIntent!=nil{
  for _,r:=range s.initializedFiles{if r.file==a{return r,true}}
  return typedIRSDKInitSourceFile{},false
 }
 if a!=s.file{return typedIRSDKInitSourceFile{},false}
 return typedIRSDKInitSourceFile{file:s.file,physical:s.physical,logical:s.logical,virtual:s.virtual,digest:s.digest,raw:s.raw},true
}
func prepareTypedIRInitializedSDKSource(l *typedIRLoader,env typedIRGoEnvironment,list []GoPackage,stock map[string]GoPackage,compiled map[string][]string,intent *typedIRSDKInitializedSourceIntent)(*typedIRPureSDKDiagnosticSource,error){
 frozen,err:=typedIRSDKFreezeInitializedIntent(intent);if err!=nil{return nil,err}
 if l==nil||l.c==nil||l.c.fs==nil||l.c.pkgs==nil||l.captured==nil||l.external==nil||l.externalSource!=nil||l.capsulePlan!=nil||l.pureSDK!=nil||
  l.c.pkgs[frozen.Path]!=nil||env.GOVERSION!=frozen.GoVersion||env.GOOS!=frozen.GoOS||env.GOARCH!=frozen.GoArch||env.GOAMD64!=frozen.GoAMD64||
  env.GOFLAGS!=frozen.GoFlags||env.GOEXPERIMENT!=frozen.GoExperiment||env.CGO_ENABLED!=frozen.CGO||env.GOROOT!=frozen.GoRoot||env.GOFIPS140!=frozen.GoFIPS140||env.GODEBUG!=frozen.GoDebug||env.GOCACHEPROG!=frozen.GoCacheProg||env.GOPROXY!="off"||env.GONOPROXY!="none"||env.GOSUMDB!="off"||env.GOVCS!="*:off"{return nil,fmt.Errorf("different explicit initialized SDK source profile/owner")}
 if err:=typedIRSDKInitCheckGoTool(frozen,filepath.Join(frozen.GoRoot,"bin","go"));err!=nil{return nil,err}
 pins:=frozen.Files;path:=frozen.Path;meta,ok:=stock[path];sdkRoot:=filepath.Join(env.GOROOT,"src");dir:=filepath.Join(sdkRoot,filepath.FromSlash(path))
 if !ok||!meta.Standard||!meta.Goroot||!meta.DepOnly||meta.ImportPath!=path||meta.Name!=frozen.Name||meta.Module!=nil||meta.ForTest!=""||meta.Dir!=dir||meta.Export==""||
  len(meta.GoFiles)!=len(pins)||len(compiled[path])!=len(pins)||
  len(meta.Imports)+len(meta.ImportMap)+len(meta.CgoFiles)+len(meta.SFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.FFiles)+len(meta.HFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)+len(meta.IgnoredGoFiles)+len(meta.IgnoredOtherFiles)!=0{return nil,fmt.Errorf("different selected initialized SDK source corpus metadata")}
 actualMeta,err:=json.Marshal(meta);if err!=nil{return nil,err}
 matches:=0
 for _,row:=range list{if row.ImportPath==path{got,e:=json.Marshal(row);if e!=nil||!bytes.Equal(got,actualMeta){return nil,fmt.Errorf("different actual initialized SDK selected metadata row")};matches++}}
 if matches!=1{return nil,fmt.Errorf("missing unique actual initialized SDK selected metadata row")}
 if err:=typedIRPureSDKReverseImports(l,list,path);err!=nil{return nil,err}
 exportDigest,err:=typedIRSDKInitReadExport(meta.Export);if err!=nil||frozen.ExportSHA256!=""&&exportDigest!=frozen.ExportSHA256{return nil,fmt.Errorf("different explicit initialized SDK export pin")}
 prefix:=filepath.Join(l.c.root,"__go2rust_sdk__")
 if _,err:=os.Lstat(prefix);!os.IsNotExist(err){return nil,fmt.Errorf("private SDK logical prefix collides with user source")}
 records:=make([]typedIRSDKInitSourceFile,0,len(pins));files:=make([]*ast.File,0,len(pins))
 for i,pin:=range pins{
  physical:=filepath.Join(dir,pin.Name)
  if meta.GoFiles[i]!=pin.Name||(compiled[path][i]!=pin.Name&&compiled[path][i]!=physical){return nil,fmt.Errorf("different selected initialized SDK source order")}
  raw,err:=typedIRSDKInitReadPinned(sdkRoot,physical,pin);if err!=nil{return nil,fmt.Errorf("different selected initialized SDK source bytes %s: %v",pin.Name,err)}
  logical:="__go2rust_sdk__/"+path+"/"+pin.Name;virtual:=filepath.Join(l.c.root,filepath.FromSlash(logical))
  f,err:=parser.ParseFile(l.c.fs,virtual,raw,parser.ParseComments|parser.SkipObjectResolution)
  if err!=nil{return nil,err}
  if f.Name.Name!=frozen.Name||len(f.Imports)!=0{return nil,fmt.Errorf("different initialized SDK source owner")}
  for _,group:=range f.Comments{for _,c:=range group.List{if strings.HasPrefix(c.Text,"//go:")||strings.HasPrefix(c.Text,"//line ")||strings.HasPrefix(c.Text,"/*line ")||strings.HasPrefix(c.Text,"// +build"){return nil,fmt.Errorf("initialized SDK source directive")}}}
  for _,d:=range f.Decls{if fn,ok:=d.(*ast.FuncDecl);ok&&fn.Body==nil{return nil,fmt.Errorf("initialized SDK bodyless source")}}
  tf:=l.c.fs.File(f.Pos());if tf==nil||tf.Name()!=virtual||tf.Size()!=len(raw){return nil,fmt.Errorf("different initialized SDK designated token file")}
  records=append(records,typedIRSDKInitSourceFile{f,tf,physical,logical,virtual,pin.Digest,append([]byte(nil),raw...)})
  files=append(files,f)
 }
 exported,err:=l.external.Import(path)
 if err!=nil||exported==nil||!exported.Complete()||exported.Path()!=path||exported.Name()!=frozen.Name||len(exported.Imports())!=0{return nil,fmt.Errorf("missing corroborating initialized SDK export")}
 projection,err:=typedIRSDKInitParserProjection(files);if err!=nil{return nil,err}
 owner:=&Package{GoPackage:meta,Files:files}
 selectedMeta,err:=json.Marshal(meta);if err!=nil{return nil,err}
 if now,e:=typedIRSDKInitReadExport(meta.Export);e!=nil||now!=exportDigest{return nil,fmt.Errorf("initialized SDK export changed during independent import")}
 s:=&typedIRPureSDKDiagnosticSource{compiler:l.c,owner:owner,path:path,language:frozen.Language,sdkRoot:sdkRoot,exported:exported,selectedMeta:selectedMeta,selectedCompiled:append([]string(nil),compiled[path]...),checkedCGO:env.CGO_ENABLED,initializedFiles:records,initializedProjection:projection,initializedIntent:frozen,initializedIntentDigest:typedIRSDKInitIntentDigest(frozen),initializedExportDigest:exportDigest}
 l.c.pkgs[path]=owner
 for _,r:=range records{l.captured[r.file]=append([]byte(nil),r.raw...)}
 return s,nil
}
func(s *typedIRPureSDKDiagnosticSource)buildInitializedProof()(*typedIRSDKInitSourceProof,error){
 if s==nil||s.owner==nil||s.compiler==nil||s.compiler.fs==nil||s.compiler.pkgs[s.path]!=s.owner||s.owner.Info==nil||s.owner.Type==nil||s.owner.Type==s.exported||s.owner.State!=2||s.owner.Module!=nil||s.checkedCGO!="0"||s.nominalProof!=nil||s.file!=nil||s.language!="1.26"||s.owner.Type.Path()!=s.path||s.initializedIntent==nil||s.owner.Type.Name()!=s.initializedIntent.Name{return nil,fmt.Errorf("different actual initialized SDK source owner")}
 intent,err:=typedIRSDKFreezeInitializedIntent(s.initializedIntent);if err!=nil||typedIRSDKInitIntentDigest(intent)!=s.initializedIntentDigest||intent.Path!=s.path||filepath.Join(intent.GoRoot,"src")!=s.sdkRoot{return nil,fmt.Errorf("different initialized SDK input intent receipt")}
 if err:=typedIRSDKInitCheckGoTool(intent,filepath.Join(intent.GoRoot,"bin","go"));err!=nil{return nil,err}
 pins:=intent.Files;if len(pins)!=len(s.initializedFiles)||len(pins)!=len(s.owner.Files)||len(pins)!=len(s.selectedCompiled){return nil,fmt.Errorf("different actual initialized SDK source roster")}
 meta,e:=json.Marshal(s.owner.GoPackage);if e!=nil||!bytes.Equal(meta,s.selectedMeta){return nil,fmt.Errorf("different initialized SDK owner metadata")}
 if now,e:=typedIRSDKInitReadExport(s.owner.Export);e!=nil||now!=s.initializedExportDigest||intent.ExportSHA256!=""&&now!=intent.ExportSHA256{return nil,fmt.Errorf("different initialized SDK physical export receipt")}
 if _,err:=os.Lstat(filepath.Join(s.compiler.root,"__go2rust_sdk__"));!os.IsNotExist(err){return nil,fmt.Errorf("initialized SDK virtual source prefix changed")}
 names:=make([]string,0,len(pins));raws:=map[string][]byte{};tokens:=make([]*token.File,0,len(pins));files:=make([]*ast.File,0,len(pins))
 for i,pin:=range pins{
  r:=s.initializedFiles[i];physical:=filepath.Join(s.sdkRoot,filepath.FromSlash(s.path),pin.Name);logical:="__go2rust_sdk__/"+s.path+"/"+pin.Name;virtual:=filepath.Join(s.compiler.root,filepath.FromSlash(logical))
  if r.file==nil||r.file!=s.owner.Files[i]||r.tokenFile==nil||s.compiler.fs.File(r.file.Pos())!=r.tokenFile||r.tokenFile.Name()!=virtual||r.tokenFile.Size()!=pin.Bytes||r.physical!=physical||r.logical!=logical||r.virtual!=virtual||r.digest!=pin.Digest||len(r.raw)!=pin.Bytes||raws[virtual]!=nil||(s.selectedCompiled[i]!=pin.Name&&s.selectedCompiled[i]!=physical){return nil,fmt.Errorf("different initialized SDK designated source file")}
  raw,err:=typedIRSDKInitReadPinned(s.sdkRoot,physical,pin);if err!=nil||!bytes.Equal(raw,r.raw){return nil,fmt.Errorf("different initialized SDK physical source snapshot")}
  names=append(names,virtual);raws[virtual]=raw;tokens=append(tokens,r.tokenFile);files=append(files,r.file)
 }
 c:=typedIRSDKInitCheck{fs:s.compiler.fs,files:s.owner.Files,pkg:s.owner.Type,info:s.owner.Info,projection:s.initializedProjection}
 ledger,err:=typedIRSDKInitProof(s.path,"go"+s.language,names,raws,c)
 if err!=nil{return nil,err}
 exportReceipt,err:=typedIRSDKInitCompareExport(s.owner.Type,s.exported);if err!=nil{return nil,err}
 return &typedIRSDKInitSourceProof{owner:s.owner.Type,exported:s.exported,compiler:s.compiler,path:s.path,sdkRoot:s.sdkRoot,language:s.language,cgo:s.checkedCGO,metadataDigest:typedIRManualDigest(s.selectedMeta),intentDigest:s.initializedIntentDigest,exportDigest:s.initializedExportDigest,compiled:append([]string(nil),s.selectedCompiled...),info:s.owner.Info,projection:s.initializedProjection,exportReceipt:exportReceipt,files:files,tokens:tokens,digest:typedIRSDKInitDigest(ledger),actions:ledger.Actions,globals:ledger.Globals,nodes:ledger.Nodes,rows:len(ledger.Rows),detached:ledger.Detached},nil
}
func(s *typedIRPureSDKDiagnosticSource)revalidateInitializedProof()error{
 if s==nil||s.initProof==nil{return fmt.Errorf("missing actual initialized SDK source proof")}
 now,err:=s.buildInitializedProof();if err!=nil{return err}
 old:=s.initProof
 if now.owner!=old.owner||now.exported!=old.exported||now.compiler!=old.compiler||now.path!=old.path||now.sdkRoot!=old.sdkRoot||now.language!=old.language||now.cgo!=old.cgo||now.metadataDigest!=old.metadataDigest||now.intentDigest!=old.intentDigest||now.exportDigest!=old.exportDigest||!reflect.DeepEqual(now.compiled,old.compiled)||now.info!=old.info||now.projection!=old.projection||now.digest!=old.digest||now.actions!=old.actions||now.globals!=old.globals||now.nodes!=old.nodes||now.rows!=old.rows||now.detached!=old.detached||len(now.files)!=len(old.files)||len(now.tokens)!=len(old.tokens){return fmt.Errorf("different actual initialized SDK source proof")}
 for i:=range now.files{if now.files[i]!=old.files[i]||now.tokens[i]!=old.tokens[i]{return fmt.Errorf("different actual initialized SDK proof file identity")}}
 if now.exportReceipt==nil||old.exportReceipt==nil||len(now.exportReceipt.objects)!=len(old.exportReceipt.objects){return fmt.Errorf("different actual initialized SDK export correspondence receipt")}
 for pair:=range now.exportReceipt.objects{if !old.exportReceipt.objects[pair]{return fmt.Errorf("different actual initialized SDK export correspondence identity")}}
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)checkInitialized(l *typedIRLoader)error{
 if s==nil||l==nil||l.pureSDK!=s||s.compiler!=l.c||s.owner==nil||s.initProof!=nil{return fmt.Errorf("different actual initialized SDK loader transaction")}
 for _,r:=range s.initializedFiles{if !bytes.Equal(l.captured[r.file],r.raw){return fmt.Errorf("different initialized SDK captured file")}}
 proof,err:=s.buildInitializedProof();if err!=nil{return err}
 s.initProof=proof;s.checked=s.owner.Type;return nil
}
// The checked declaration object is provenance, not necessarily the
// physical symbol ID in a concrete instance. Keep the three namespaces
// separate and rejoin only the existing ordinary binding and frame tables.
type typedIRSDKInitSymbolRoles struct{ Canonical, Functions, Locals int }
func typedIRSDKInitSourceSymbolRoles(p *IRProgram,source *Package,b *typedIRInstanceBindings)(typedIRSDKInitSymbolRoles,error){
 var n typedIRSDKInitSymbolRoles
 bad:=func(reason string)(typedIRSDKInitSymbolRoles,error){return n,fmt.Errorf("different initialized SDK source/export symbol ownership: %s",reason)}
 if p==nil||source==nil||source.Type==nil||source.Info==nil{return bad("source")}
 checked:=source.Type;id:=p.packageIDs[checked]
 if id==0||p.SourcePackage(id)!=source||len(p.Symbols)==0||len(p.Types)==0{return bad("package")}
 isSource:=func(o types.Object)bool{return typedIRSDKInitObjectLive(o)&&o.Pkg()!=nil&&o.Pkg().Path()==checked.Path()}
 valid:=func(sid IRSymbolID)bool{return sid!=0&&int(sid)<len(p.Symbols)&&p.Symbols[sid].ID==sid}
 sameType:=func(sid IRSymbolID,t types.Type)bool{
  if !valid(sid)||!typedIRSDKInitTypeLive(t){return false};tid:=p.Symbols[sid].Type
  return tid!=0&&int(tid)<len(p.Types)&&p.Types[tid].ID==tid&&typedIRSDKInitTypeLive(p.Types[tid].Go)&&types.Identical(p.Types[tid].Go,t)
 }
 // Only original checked declarations may occupy the canonical namespace.
 // A fabricated same-package object and matching physical row are not a
 // checker declaration, even if their spelling, position and type agree.
 declared:=map[types.Object]bool{}
 remember:=func(o types.Object){if typedIRSDKInitObjectLive(o)&&o.Pkg()==checked{declared[o]=true}}
 for _,name:=range checked.Scope().Names(){remember(checked.Scope().Lookup(name))}
 for _,o:=range source.Info.Defs{remember(o)}
 for _,o:=range source.Info.Implicits{remember(o)}
 claims:=map[IRSymbolID]bool{}
 claim:=func(sid IRSymbolID)bool{if !valid(sid)||claims[sid]{return false};claims[sid]=true;return true}
 for o,sid:=range p.symbolIDs{
  if !isSource(o){continue}
  if o.Pkg()!=checked||!declared[o]||!claim(sid)||p.Symbols[sid].Object!=o{return bad("canonical object")}
  n.Canonical++
 }
 if b!=nil{
  if b.Program!=p||b.Graph==nil{return bad("instance bindings")}
  frames:=map[*IRFunction]int{}
  for _,f:=range p.Functions{if f!=nil{frames[f]++}}
  frame:=func(i IRInstanceID)(*typedIRInstance,*IRFunction){
   x:=b.Graph.Instance(i);if x==nil||x.ID!=i||x.Package!=source||x.External||x.InitOwner||x.Manual!=nil||x.LocalResource!=nil||x.Origin==nil||x.Decl==nil||x.Decl.Body==nil||source.Info.Defs[x.Decl.Name]!=x.Origin{return nil,nil}
   sid:=b.functions[i];if !valid(sid){return nil,nil}
   f:=p.Function(sid)
   if f==nil||frames[f]!=1||f.Symbol!=sid||f.Instance!=i||f.Package!=id||f.Closure!=0||f.Decl!=x.Decl||f.Body!=x.Decl.Body||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Package!=id||f.File!=b.sourceFile(source,x.Decl)||f.Signature!=p.Symbols[sid].Type||!sameType(sid,x.Signature){return nil,nil}
   return x,f
  }
  for i,sid:=range b.functions{
   x:=b.Graph.Instance(i);if x==nil{return bad("missing callable instance")}
   if x.Package!=source{if valid(sid)&&isSource(p.Symbols[sid].Object){return bad("cross-owner callable")};continue}
   if x.InitOwner{if !valid(sid)||p.Symbols[sid].Object!=nil||p.Packages[id].InitFunction!=sid{return bad("synthetic initializer owner")};continue}
   x,f:=frame(i);if x==nil||f==nil{return bad("callable frame")}
   sym:=p.Symbols[sid]
   if len(x.Args)==0{if p.symbolIDs[x.Origin]!=sid||!claims[sid]{return bad("canonical callable")};continue}
   if !claim(sid)||sym.Object!=x.Origin||sym.Kind!=IRSymbolFunc||sym.Name!=x.Origin.Name()+"__inst_"+strconv.Itoa(int(i))||sym.Span!=p.objectSpan(x.Origin)||sym.Global!=(x.Origin.Parent()==checked.Scope()){return bad("concrete callable")}
   n.Functions++
  }
  for i,slots:=range b.locals{
   x:=b.Graph.Instance(i);if x==nil{return bad("missing local instance")}
   for o,sid:=range slots{
    if x.Package!=source{if isSource(o)||valid(sid)&&isSource(p.Symbols[sid].Object){return bad("cross-owner local")};continue}
    x,f:=frame(i);if x==nil||f==nil{return bad("local frame")}
    v,ok:=o.(*types.Var)
    if !ok||v==nil||v.Pkg()!=checked||v.Parent()==checked.Scope()||x.sub==nil||!claim(sid){return bad("local variable role")}
    sym:=p.Symbols[sid]
    if sym.Object!=v||sym.Name!=v.Name()||sym.Kind!=IRSymbolVar||sym.Global||sym.Span!=p.objectSpan(v)||!sameType(sid,x.sub.memo[v.Type()]){return bad("local source/type")}
    // The original formal tuple may contain an unnamed object without an
    // identifier Def. Rejoin the exact original tuple and physical ordinal.
    orig,ok:=x.Origin.Type().(*types.Signature);if !ok||orig==nil{return bad("original formal signature")}
    owned:=false
    if orig.Recv()==v&&f.Receiver==sid{owned=true}
    for _,row:=range []struct{tuple *types.Tuple;ids []IRSymbolID}{{orig.Params(),f.Params},{orig.Results(),f.Results}}{
     if row.tuple.Len()!=len(row.ids){return bad("physical formal roster")}
     for j,slot:=range row.ids{if slot==sid&&row.tuple.At(j)==v{owned=true}}
    }
    // Ordinary local slots must be present in the actual owner shell AND
    // a checked lexical Def of the original declaration. No closure or
    // synthetic capture authority is inferred by this narrow proof.
    if !owned{
     def:=false
     ast.Inspect(x.Decl.Body,func(node ast.Node)bool{
      if _,nested:=node.(*ast.FuncLit);nested{return false}
      if name,ok:=node.(*ast.Ident);ok&&source.Info.Defs[name]==v{def=true}
      return !def
     })
     if def{for _,slot:=range f.Locals{if slot==sid{owned=true}}}
    }
    if !owned{return bad("physical local storage")}
    n.Locals++
   }
  }
 }
 for i,sym:=range p.Symbols[1:]{
  if sym.Object!=nil&&!typedIRSDKInitObjectLive(sym.Object){return bad("typed nil symbol object")}
  if !isSource(sym.Object){continue}
  if sym.Object.Pkg()!=checked||sym.External||sym.Package!=id||sym.ID!=IRSymbolID(i+1)||!claims[sym.ID]{return bad("foreign or residual symbol")}
 }
 return n,nil
}

func(s *typedIRPureSDKDiagnosticSource)checkInitializedProgram(p *IRProgram,bindings ...*typedIRInstanceBindings)error{
 if s==nil||p==nil||p.pureSDKDiagnostic!=s||p.Compiler!=s.compiler||p.Entry==0||len(p.TestRoots)!=0||len(p.Packages)<2||len(p.Symbols)<1||len(p.Types)<1||s.owner==nil||s.owner.Type!=s.checked||s.checked==nil||p.StockPaths==nil||p.StockPaths[s.path]||p.packageIDs[s.exported]!=0||
  p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||filepath.Join(p.StockProfile.GoRoot,"src")!=s.sdkRoot||p.IntBits!=64{return fmt.Errorf("different actual initialized SDK program owner/profile")}
 meta,ok:=p.StockProfile.packages[s.path];selected:=p.StockProfile.compiledGoFiles[s.path]
 if !ok||!reflect.DeepEqual(selected,s.selectedCompiled){return fmt.Errorf("different actual initialized SDK selected metadata")}
 actual,err:=json.Marshal(meta);if err!=nil||!bytes.Equal(actual,s.selectedMeta){return fmt.Errorf("different actual initialized SDK metadata receipt")}
 actual,err=json.Marshal(s.owner.GoPackage);if err!=nil||!bytes.Equal(actual,s.selectedMeta){return fmt.Errorf("different actual initialized SDK owner metadata")}
 if err=s.revalidateInitializedProof();err!=nil{return err}
 id:=p.packageIDs[s.checked]
 if id==0||int(id)>=len(p.Packages){return fmt.Errorf("missing initialized SDK ordinary package")}
 pkg:=p.Packages[id]
 var b *typedIRInstanceBindings
 if len(bindings)>1{return fmt.Errorf("different initialized SDK binding receipt")}
 if len(bindings)==1{b=bindings[0];if b==nil{return fmt.Errorf("missing initialized SDK ordinary binding receipt")}}
 if _,err:=typedIRSDKInitSourceSymbolRoles(p,s.owner,b);err!=nil{return err}
 for _,typ:=range p.Types[1:]{
  if !typedIRSDKInitTypeLive(typ.Go){continue}
  var obj *types.TypeName
  switch t:=typ.Go.(type){case *types.Named:obj=t.Origin().Obj();case *types.Alias:obj=t.Origin().Obj();case *types.TypeParam:obj=t.Obj()}
  if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()==s.path&&obj.Pkg()!=s.checked{return fmt.Errorf("different initialized SDK source/export nominal type ownership")}
 }
 if pkg.ID!=id||pkg.Source!=s.owner||pkg.Path!=s.path||s.initializedIntent==nil||pkg.Name!=s.initializedIntent.Name||len(pkg.Files)!=len(s.initializedFiles)||len(pkg.InitOrder)!=len(s.owner.Info.InitOrder){return fmt.Errorf("different actual initialized SDK ordinary package")}
 for i,r:=range s.initializedFiles{
  fid:=p.fileIDs[r.file];if fid==0||int(fid)>=len(p.Files)||pkg.Files[i]!=fid{return fmt.Errorf("different initialized SDK ordinary file identity")}
  f:=p.Files[fid]
  if f.ID!=fid||f.Package!=id||f.AST!=r.file||f.Physical!=r.physical||f.Path!=r.logical||!bytes.Equal(f.Source,r.raw){return fmt.Errorf("different initialized SDK ordinary physical origin")}
 }
 for i,a:=range pkg.InitOrder{if a==nil||a!=s.owner.Info.InitOrder[i]{return fmt.Errorf("different initialized SDK ordinary InitOrder")}}
 globals:=map[*types.Var]bool{}
 for _,name:=range s.checked.Scope().Names(){if v,ok:=s.checked.Scope().Lookup(name).(*types.Var);ok{globals[v]=true}}
 if len(globals)!=len(pkg.Globals){return fmt.Errorf("different initialized SDK ordinary global roster")}
 for _,sid:=range pkg.Globals{
  if sid==0||int(sid)>=len(p.Symbols){return fmt.Errorf("invalid initialized SDK ordinary global")}
  sym:=p.Symbols[sid];v,ok:=sym.Object.(*types.Var)
  if !ok||v==nil||!globals[v]||sym.ID!=sid||p.symbolIDs[v]!=sid||sym.Package!=id||sym.Kind!=IRSymbolVar||sym.Name!=v.Name()||!sym.Global||sym.External||sym.Type==0||int(sym.Type)>=len(p.Types)||!typedIRSDKInitTypeLive(p.Types[sym.Type].Go)||!types.Identical(p.Types[sym.Type].Go,v.Type()){return fmt.Errorf("different actual initialized SDK global ownership")}
  delete(globals,v)
 }
 if len(globals)!=0{return fmt.Errorf("missing initialized SDK ordinary global")}
 initDecls:=[]*types.Func{};seenInit:=map[*types.Func]bool{}
 for _,f:=range s.owner.Files{for _,d:=range f.Decls{if x,ok:=d.(*ast.FuncDecl);ok&&x.Recv==nil&&x.Name.Name=="init"{obj,ok:=s.owner.Info.Defs[x.Name].(*types.Func);if !ok||obj==nil||seenInit[obj]{return fmt.Errorf("missing initialized SDK checked init declaration")};seenInit[obj]=true;initDecls=append(initDecls,obj)}}}
 if len(initDecls)!=len(pkg.InitFuncs){return fmt.Errorf("different initialized SDK init declaration roster")}
 for n,sid:=range pkg.InitFuncs{if sid==0||int(sid)>=len(p.Symbols){return fmt.Errorf("invalid initialized SDK init declaration")};sym:=p.Symbols[sid];obj,ok:=sym.Object.(*types.Func);if !ok||obj!=initDecls[n]||sym.ID!=sid||p.symbolIDs[obj]!=sid||sym.Package!=id||sym.Kind!=IRSymbolFunc||sym.External{return fmt.Errorf("different initialized SDK ordinary init declaration order")}}
 order:=map[IRPackageID]int{}
 for i,pid:=range p.InitPackages{if pid==0||int(pid)>=len(p.Packages){return fmt.Errorf("invalid ordinary package initialization owner")};if _,exists:=order[pid];exists{return fmt.Errorf("duplicate ordinary package initialization owner")};order[pid]=i}
 at,ok:=order[id];if !ok{return fmt.Errorf("missing initialized SDK ordinary initialization owner")}
 roots:=0
 for _,other:=range p.Packages[1:]{if other.Source==nil||other.Source.Type==nil{return fmt.Errorf("missing actual ordinary source owner")}
  for _,dep:=range other.Source.Type.Imports(){if dep.Path()==s.path{idx,ok:=order[other.ID];if dep!=s.checked||!ok||idx<=at{return fmt.Errorf("different initialized SDK actual ordinary importer/order")};roots++}}
 }
 if roots==0{return fmt.Errorf("missing initialized SDK ordinary importer")}
 // Existing ordinary preparation owns the live initializer symbols and
 // actual effect/storage/renderer checks. This proof grants none of them.
 return nil
}

// Only a separate ordinary preparation may supply this proof. It confers
// no native operation/startup authority and must precede any future emission
// through the private selected source path. Stage1 tests stop at the graph.
func(s *typedIRPureSDKDiagnosticSource)checkInitializedOrdinary(p *IRProgram,q *typedIRInterfacePlanner)error{
 if s==nil||p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q){return fmt.Errorf("different initialized SDK ordinary prepared scope")}
 if err:=s.checkInitializedProgram(p,q.familyBindings);err!=nil{return err}
 for source,uses:=range q.standardUses{
  if source==nil{return fmt.Errorf("missing actual standard import owner")}
  for dep,used:=range uses{if dep==nil||used&&dep.Path()==s.path{return fmt.Errorf("selected initialized SDK stock operation overlap")}}
 }
 for _,pkg:=range p.Packages[1:]{
  for _,dep:=range pkg.Source.Type.Imports(){if dep.Path()==s.path&&q.ownsStandardImport(pkg.Source.Type,dep){return fmt.Errorf("selected initialized SDK stock import overlap")}}
 }
 for _,action:=range q.stock.initializationActions(){
  owner,err:=action.startupOwner(p,q);if err!=nil||owner==nil{return fmt.Errorf("different actual stock startup owner")}
  if owner.Path()==s.path{return fmt.Errorf("selected initialized SDK stock startup overlap")}
 }
 return nil
}

// Immutable identity of the actual completed ordinary preparation. It is
// committed once, only after all ordinary source/role/stock checks and the
// common IR verifier succeed. A copied receipt is never a live transaction.
type typedIRSDKInitPreparedOwner struct{
 self *typedIRSDKInitPreparedOwner
 source *typedIRPureSDKDiagnosticSource
 proof *typedIRSDKInitSourceProof
 program *IRProgram
 planner *typedIRInterfacePlanner
 stock *preparedTypedIRStock
 bindings *typedIRInstanceBindings
 graph *typedIRInstanceGraph
}
func(s *typedIRPureSDKDiagnosticSource)commitInitializedOrdinary(p *IRProgram,q *typedIRInterfacePlanner)error{
 if s==nil||s.initializedPrepared!=nil||s.initProof==nil||q==nil||q.stock==nil||q.familyBindings==nil||q.stock.bindings!=q.familyBindings||q.familyBindings.Graph==nil{return fmt.Errorf("missing or repeated initialized SDK prepared phase")}
 if err:=s.checkInitializedOrdinary(p,q);err!=nil{return err}
 if err:=verifyTypedIR(p);err!=nil{return err}
 r:=&typedIRSDKInitPreparedOwner{source:s,proof:s.initProof,program:p,planner:q,stock:q.stock,bindings:q.familyBindings,graph:q.familyBindings.Graph}
 r.self=r
 s.initializedPrepared=r
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)revalidateInitializedPrepared(p *IRProgram)error{
 if s==nil||p==nil||s.initializedPrepared==nil{return fmt.Errorf("missing initialized SDK prepared receipt")}
 r:=s.initializedPrepared
 if r.self!=r||r.source!=s||r.proof==nil||r.proof!=s.initProof||r.program!=p||p.pureSDKDiagnostic!=s||r.planner==nil||r.stock==nil||r.bindings==nil||r.graph==nil||
  r.planner.program!=p||r.planner.stock!=r.stock||r.planner.familyBindings!=r.bindings||r.stock.bindings!=r.bindings||r.bindings.Program!=p||r.bindings.Graph!=r.graph||!r.stock.matches(p,r.planner){return fmt.Errorf("different initialized SDK prepared receipt")}
 if err:=s.checkInitializedOrdinary(p,r.planner);err!=nil{return err}
 return verifyTypedIR(p)
}

// Private selected-source emission entry. It grants no renderer or stock
// operations: the already committed ordinary prepared receipt, source
// snapshot and the existing common ordinary emitter remain authoritative.
func(s *typedIRPureSDKDiagnosticSource)checkInitializedEmission(p *IRProgram,q *typedIRInterfacePlanner)error{
 if s==nil||p==nil||p.Compiler==nil||p.pureSDKDiagnostic!=s||s.initializedIntent==nil||s.initializedPrepared==nil||s.initializedPublication!=nil||
    s.initializedPrepared.planner!=q||q==nil||q.stock==nil||q.familyBindings==nil||p.Entry==0||len(p.TestRoots)!=0||
    p.TestingPackage!=nil||p.TestingType!=nil||p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
    p.Compiler.typedIRReadableLocals||p.Compiler.heapClasses!=""||p.readableModulePlan!=nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0||
    p.archiveSource!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
    p.manualPlan!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.manualLocalResourceSource!=nil||p.manualLocalResourcePlan!=nil||
    len(p.manualBodies)!=0||len(p.manualInitializers)!=0||len(p.manualInitializerOwners)!=0||p.manualUnsafeRegions!=nil||p.manualManifestPath!=""||
    p.externalPlan!=nil||p.externalValueStartup!=nil||p.externalValueEmission!=nil||p.externalManualProvider!=nil||len(p.externalManualEmissions)!=0||
    p.ownedV7!=nil||p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||p.selectedSourceModules!=nil||p.selectedSourceUse!=nil||
    p.privateInitializerPartition!=nil||p.selectedSubsetUse!=nil||p.selectedSubsetEndian!=nil||
    p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||
    p.boundedSpreadAppend!=nil||p.constantEarlyReturnExplicitAppend{return fmt.Errorf("different private initialized SDK ordinary emission owner")}
 return p.checkSourceSnapshot()
}
