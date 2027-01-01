package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "strings"
)

// Exact selected SDK source owner for the explicit versioned opt-in and
// private diagnostic callers. The default stock route is unchanged; this
// is not a stock provider, imported export-owner substitution, or generated helper.
type typedIRPureSDKDiagnosticSource struct {
 compiler *Compiler
 spec typedIRPureSDKSpec
 owner *Package
 file *ast.File
 path, language, sdkRoot, physical, logical, virtual string
 digest string
 raw []byte
 exported *types.Package
 checked *types.Package
 selectedMeta []byte
 selectedCompiled []string
 checkedCGO string
 nominalProof *typedIRPrivateSDKNominalProof // authenticated nominal-source corpus only
 initializedFiles []typedIRSDKInitSourceFile // exact private whole-source physical roster
 initializedProjection *typedIRSDKInitProjection // parser-owned nodes and checker-only Types partition
 initProof *typedIRSDKInitSourceProof // independent checked source and export receipt
 initializedPrepared *typedIRSDKInitPreparedOwner // exact privately committed ordinary phase
 initializedPublication *typedIRSDKInitializedOutputOwner // exact successful common emitter output, explicit product only
 initializedSelection *typedIRSDKInitializedSelectionOwner // actual frozen public Go driver selection
 initializedIntent *typedIRSDKInitializedSourceIntent // immutable input provenance, not legacy package key
 initializedIntentDigest, initializedExportDigest string
}

func typedIRPureSDKDiagnosticFile(root,path,digest string)([]byte,error){
 if !filepath.IsAbs(root)||!filepath.IsAbs(path)||!in(root,path){return nil,fmt.Errorf("different private SDK physical path")}
 actual,err:=filepath.EvalSymlinks(root);if err!=nil||actual!=root{return nil,fmt.Errorf("noncanonical private SDK root")}
 actual,err=filepath.EvalSymlinks(path);if err!=nil||actual!=path{return nil,fmt.Errorf("noncanonical private SDK source")}
 info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("nonregular private SDK source")}
 raw,err:=os.ReadFile(path);if err!=nil||typedIRManualDigest(raw)!=digest{return nil,fmt.Errorf("different private SDK source digest")}
 return raw,nil
}

func prepareTypedIRPureSDKDiagnosticSource(l *typedIRLoader,env typedIRGoEnvironment,list []GoPackage,stock map[string]GoPackage,compiled map[string][]string,key string)(*typedIRPureSDKDiagnosticSource,error){
 spec,ok:=typedIRPureSDKSpecForKey(key)
 if !ok{return nil,fmt.Errorf("unknown exact private SDK source corpus")}
 path,name,sourceFile,digest:=spec.path,spec.name,spec.file,spec.digest
 if l==nil||l.c==nil||l.c.fs==nil||l.external==nil||l.externalSource!=nil||l.capsulePlan!=nil||l.c.pkgs[path]!=nil||l.pureSDK!=nil||
  env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOAMD64!="v1"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""||env.CGO_ENABLED!="0"{
  // Report only the profile fields required by the preceding unchanged
  // predicate; no ambient environment dump and no changed guard.
  loaderOK:=l!=nil;compilerOK,filesetOK,importerOK,externalAbsent,capsuleAbsent,packageAbsent,privateAbsent:=false,false,false,false,false,false,false
  if l!=nil{compilerOK=l.c!=nil;importerOK=l.external!=nil;externalAbsent=l.externalSource==nil;capsuleAbsent=l.capsulePlan==nil;privateAbsent=l.pureSDK==nil;if l.c!=nil{filesetOK=l.c.fs!=nil;packageAbsent=l.c.pkgs[path]==nil}}
  return nil,fmt.Errorf("different exact private SDK diagnostic source profile loader=%t compiler=%t fileset=%t importer=%t externalAbsent=%t capsuleAbsent=%t packageAbsent=%t privateAbsent=%t version=%q os=%q arch=%q amd64=%q flagsEmpty=%t experimentEmpty=%t cgo=%q",loaderOK,compilerOK,filesetOK,importerOK,externalAbsent,capsuleAbsent,packageAbsent,privateAbsent,env.GOVERSION,env.GOOS,env.GOARCH,env.GOAMD64,env.GOFLAGS=="",env.GOEXPERIMENT=="",env.CGO_ENABLED)
 }
 meta,ok:=stock[path];sdkRoot:=filepath.Join(env.GOROOT,"src")
 physical:=filepath.Join(sdkRoot,filepath.FromSlash(path),sourceFile)
 if !ok||!meta.Standard||!meta.Goroot||!meta.DepOnly||meta.ImportPath!=path||meta.Name!=name||meta.Module!=nil||meta.ForTest!=""||
  meta.Dir!=filepath.Dir(physical)||meta.Export==""||len(meta.GoFiles)!=1||meta.GoFiles[0]!=sourceFile||
  len(compiled[path])!=1||(compiled[path][0]!=sourceFile&&compiled[path][0]!=physical)||
  len(meta.Imports)+len(meta.ImportMap)+len(meta.CgoFiles)+len(meta.SFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.FFiles)+len(meta.HFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)+len(meta.IgnoredGoFiles)+len(meta.IgnoredOtherFiles)!=0{
  return nil,fmt.Errorf("different selected private SDK corpus metadata")
 }
 if err:=typedIRPureSDKReverseImports(l,list,path);err!=nil{return nil,err}
 raw,err:=typedIRPureSDKDiagnosticFile(sdkRoot,physical,digest);if err!=nil{return nil,err};if len(raw)!=spec.bytes{return nil,fmt.Errorf("different exact private SDK file extent")}
 // Reserve the entire logical prefix. No file or directory is created there.
 prefix:=filepath.Join(l.c.root,"__go2rust_sdk__")
 if _,err:=os.Lstat(prefix);!os.IsNotExist(err){return nil,fmt.Errorf("private SDK logical prefix collides with user source")}
 logical:="__go2rust_sdk__/"+path+"/"+sourceFile
 virtual:=filepath.Join(l.c.root,filepath.FromSlash(logical))
 f,err:=parser.ParseFile(l.c.fs,virtual,raw,parser.ParseComments|parser.SkipObjectResolution);if err!=nil{return nil,err}
 if f.Name.Name!=name||len(f.Imports)!=0{return nil,fmt.Errorf("different private SDK source package")}
 for _,group:=range f.Comments{for _,comment:=range group.List{
  if strings.HasPrefix(comment.Text,"//go:")||strings.HasPrefix(comment.Text,"//line ")||strings.HasPrefix(comment.Text,"/*line "){return nil,fmt.Errorf("private SDK source directive")}
 }}
 for _,d:=range f.Decls{
  switch x:=d.(type){
  case *ast.GenDecl:
   if spec.nominalRecords{
    if x.Tok!=token.TYPE{return nil,fmt.Errorf("unsupported private SDK nominal declaration")}
    for _,raw:=range x.Specs{t,ok:=raw.(*ast.TypeSpec);if !ok||t.Assign.IsValid()||t.TypeParams!=nil{return nil,fmt.Errorf("unsupported private SDK nominal type")};if _,ok:=t.Type.(*ast.StructType);!ok{return nil,fmt.Errorf("unsupported private SDK nominal record")}}
   }else if x.Tok!=token.CONST{
    if !spec.constraints||x.Tok!=token.TYPE{return nil,fmt.Errorf("private SDK package contains nonconstant declaration")}
    for _,raw:=range x.Specs{t,ok:=raw.(*ast.TypeSpec);if !ok||t.Assign.IsValid()||t.TypeParams!=nil{return nil,fmt.Errorf("private SDK package contains unsupported constraint declaration")};if _,ok:=t.Type.(*ast.InterfaceType);!ok{return nil,fmt.Errorf("private SDK package contains unsupported runtime named type")}}
   }
  case *ast.FuncDecl:
   if spec.nominalRecords{
    if x.Body==nil||x.Name.Name=="init"||x.Type.TypeParams!=nil{return nil,fmt.Errorf("unsupported private SDK nominal function")}
    if x.Recv!=nil{if len(x.Recv.List)!=1{return nil,fmt.Errorf("unsupported private SDK nominal receiver")};if _,ok:=x.Recv.List[0].Type.(*ast.StarExpr);!ok{return nil,fmt.Errorf("unsupported private SDK nonpointer nominal receiver")}}
   }else if x.Body==nil||x.Recv!=nil||x.Name.Name=="init"||x.Type.TypeParams!=nil&&!spec.constraints{return nil,fmt.Errorf("private SDK source contains nonordinary body")}
  default:return nil,fmt.Errorf("private SDK source contains unknown declaration")
  }
 }
 // Independent corroboration only. The importer used by the actual user
 // checker resolves this path through the actual source package below.
 exported,err:=l.external.Import(path);if err!=nil||exported==nil||!exported.Complete()||exported.Path()!=path||len(exported.Imports())!=0{return nil,fmt.Errorf("missing corroborating SDK export")}
 owner:=&Package{GoPackage:meta,Files:[]*ast.File{f}}
 selectedMeta,err:=json.Marshal(meta);if err!=nil{return nil,err}
 receipt:=&typedIRPureSDKDiagnosticSource{compiler:l.c,spec:spec,owner:owner,file:f,path:path,language:"1.26",sdkRoot:sdkRoot,physical:physical,logical:logical,virtual:virtual,digest:digest,raw:append([]byte(nil),raw...),exported:exported,selectedMeta:selectedMeta,selectedCompiled:append([]string(nil),compiled[path]...),checkedCGO:env.CGO_ENABLED}
 l.c.pkgs[path]=owner;l.captured[f]=append([]byte(nil),raw...)
 return receipt,nil
}

func typedIRPureSDKReverseImports(l *typedIRLoader,list []GoPackage,path string)error{
 roots:=0
 for _,row:=range list{
  if row.ImportPath==path{continue}
  for _,raw:=range row.Imports{
   dep:=raw;if mapped:=row.ImportMap[raw];mapped!=""{dep=mapped}
   if dep!=path{continue}
   if row.Standard||row.Goroot||l.c.pkgs[row.ImportPath]==nil{return fmt.Errorf("opaque reverse import into private SDK owner")}
   roots++
  }
  for _,mapped:=range row.ImportMap{if mapped==path{return fmt.Errorf("remapped private SDK source owner")}}
 }
 if roots==0{return fmt.Errorf("missing actual user dependency on private SDK source")}
 return nil
}

func typedIRPureSDKDiagnosticType(t types.Type)bool{
 switch x:=types.Unalias(t).(type){
 case *types.Basic:return x.Kind()!=types.Invalid&&x.Kind()!=types.UnsafePointer&&x.Kind()!=types.UntypedNil
 case *types.Slice:return typedIRPureSDKDiagnosticType(x.Elem())
 case *types.Tuple:
  for i:=0;i<x.Len();i++{if !typedIRPureSDKDiagnosticType(x.At(i).Type()){return false}}
  return true
 case *types.Signature:return x.Recv()==nil&&!x.Variadic()&&x.TypeParams().Len()==0&&typedIRPureSDKDiagnosticType(x.Params())&&typedIRPureSDKDiagnosticType(x.Results())
 default:return false
 }
}
func (s *typedIRPureSDKDiagnosticSource)checkChecked(l *typedIRLoader)error{
 if s!=nil&&s.initializedIntent!=nil{return s.checkInitialized(l)}
 if s!=nil&&(len(s.initializedFiles)!=0||s.initProof!=nil||s.initializedPrepared!=nil||s.initializedPublication!=nil||s.initializedSelection!=nil||s.initializedIntentDigest!=""||s.initializedExportDigest!=""){return fmt.Errorf("unexpected initialized SDK source class")}
 if s==nil||l==nil||l.pureSDK!=s||s.compiler!=l.c||l.c.pkgs[s.path]!=s.owner||s.owner.Type==nil||s.owner.Info==nil||s.owner.State!=2||s.owner.Module!=nil||s.owner.Type==s.exported||s.owner.Type.Path()!=s.path||!s.owner.Type.Complete()||len(s.owner.Type.Imports())!=0||len(s.owner.Info.InitOrder)!=0||len(s.owner.Files)!=1||s.owner.Files[0]!=s.file||!bytes.Equal(l.captured[s.file],s.raw){
  return fmt.Errorf("different actual checked pure SDK source")
 }
 if s.spec.nominalRecords{
  proof,err:=s.buildNominalProof();if err!=nil{return err};s.nominalProof=proof
 }else if s.nominalProof!=nil{return fmt.Errorf("unexpected nominal SDK source proof")}
 if err:=s.validateExportJoin(s.owner.Type);err!=nil{return err}
 s.checked=s.owner.Type
 return nil
}
func(s *typedIRPureSDKDiagnosticSource)validateExportJoin(checked *types.Package)error{
 if s==nil||checked==nil||s.owner==nil||s.owner.Type!=checked||s.exported==nil||s.exported==checked||!checked.Complete()||!s.exported.Complete()||checked.Path()!=s.path||s.exported.Path()!=s.path||len(checked.Imports())!=0||len(s.exported.Imports())!=0{return fmt.Errorf("different actual selected SDK checker/export identity")}
 if s.spec.nominalRecords{
  if s.spec.constraints{return fmt.Errorf("overlapping SDK source classes")}
  return s.revalidateNominalProof()
 }
 if s.nominalProof!=nil{return fmt.Errorf("unexpected nominal SDK source proof")}
 if s.spec.constraints{return typedIRPureSDKCompareConstraintPackage(checked,s.exported)}
 for _,name:=range s.owner.Type.Scope().Names(){
  obj:=s.owner.Type.Scope().Lookup(name)
  if obj.Pkg()!=s.owner.Type||!typedIRPureSDKDiagnosticType(obj.Type()){return fmt.Errorf("unsupported checked pure SDK package declaration: %s",name)}
  switch obj.(type){case *types.Const,*types.Func:default:return fmt.Errorf("nonpure checked SDK package declaration")}
  if !obj.Exported(){continue}
  other:=s.exported.Scope().Lookup(name)
  if other==nil||other.Pkg()!=s.exported||!types.Identical(obj.Type(),other.Type()){return fmt.Errorf("different checked/exported pure SDK signature: %s",name)}
  if a,ok:=obj.(*types.Const);ok{b,ok:=other.(*types.Const);if !ok||a.Val().ExactString()!=b.Val().ExactString(){return fmt.Errorf("different checked SDK constant")}}
 }
 for _,name:=range s.exported.Scope().Names(){if ast.IsExported(name)&&s.owner.Type.Scope().Lookup(name)==nil{return fmt.Errorf("missing actual checked SDK export: %s",name)}}
 return nil
}

func (s *typedIRPureSDKDiagnosticSource)checkProgram(p *IRProgram)error{
 if s!=nil&&s.initializedIntent!=nil{
  if s.initializedPrepared!=nil{return s.revalidateInitializedPrepared(p)}
  return s.checkInitializedProgram(p)
 }
 if s!=nil&&(len(s.initializedFiles)!=0||s.initProof!=nil||s.initializedPrepared!=nil||s.initializedPublication!=nil||s.initializedSelection!=nil||s.initializedIntentDigest!=""||s.initializedExportDigest!=""){return fmt.Errorf("unexpected initialized SDK source class")}
 if s==nil||p==nil||p.pureSDKDiagnostic!=s||p.Compiler!=s.compiler||s.compiler.pkgs[s.path]!=s.owner||s.owner.Type!=s.checked||s.checked==nil||s.owner.Info==nil||s.owner.State!=2||s.checked==s.exported||p.StockPaths[s.path]||p.packageIDs[s.exported]!=0||len(s.owner.Info.InitOrder)!=0{
  return fmt.Errorf("different actual SDK program owner")
 }
 if p.StockPaths==nil||p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||filepath.Join(p.StockProfile.GoRoot,"src")!=s.sdkRoot{return fmt.Errorf("different actual SDK source profile")}
 meta,ok:=p.StockProfile.packages[s.path]
 selected:=p.StockProfile.compiledGoFiles[s.path]
 if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=s.path||meta.Name!=s.owner.Name||meta.Dir!=filepath.Dir(s.physical)||len(meta.Imports)!=0||len(meta.GoFiles)!=1||len(selected)!=1||meta.GoFiles[0]!=filepath.Base(s.physical)||(selected[0]!=meta.GoFiles[0]&&selected[0]!=s.physical){return fmt.Errorf("different actual selected SDK metadata")}
 spec,ok:=typedIRPureSDKSpecForKey(s.path)
 if !ok||s.spec!=spec||s.digest!=spec.digest||len(s.raw)!=spec.bytes||filepath.Base(s.physical)!=spec.file{return fmt.Errorf("different exact private SDK corpus receipt")}
 if s.checkedCGO!="0"||len(s.selectedCompiled)!=1||selected[0]!=s.selectedCompiled[0]{return fmt.Errorf("different actual selected SDK profile receipt")}
 actualMeta,e:=json.Marshal(meta);if e!=nil||!bytes.Equal(actualMeta,s.selectedMeta){return fmt.Errorf("different selected SDK metadata receipt")}
 ownerMeta,e:=json.Marshal(s.owner.GoPackage);if e!=nil||!bytes.Equal(ownerMeta,s.selectedMeta){return fmt.Errorf("different selected SDK owner metadata receipt")}
 if err:=s.validateExportJoin(s.checked);err!=nil{return err}
 raw,err:=typedIRPureSDKDiagnosticFile(s.sdkRoot,s.physical,s.digest);if err!=nil||!bytes.Equal(raw,s.raw){return fmt.Errorf("different actual SDK source snapshot")}
 if _,err:=os.Lstat(filepath.Join(p.Compiler.root,"__go2rust_sdk__"));!os.IsNotExist(err){return fmt.Errorf("private SDK virtual source prefix changed")}
 id:=p.packageIDs[s.checked];fid:=p.fileIDs[s.file]
 if id==0||int(id)>=len(p.Packages)||fid==0||int(fid)>=len(p.Files){return fmt.Errorf("missing actual SDK source origin")}
 pkg,file:=p.Packages[id],p.Files[fid]
 if pkg.Source!=s.owner||pkg.Path!=s.path||len(pkg.InitOrder)+len(pkg.InitFuncs)+len(pkg.Globals)!=0||len(pkg.Files)!=1||pkg.Files[0]!=fid||file.Package!=id||file.AST!=s.file||file.Physical!=s.physical||file.Path!=s.logical||!bytes.Equal(file.Source,s.raw){return fmt.Errorf("different actual SDK source origin")}
 roots:=0;initOrder:=false
 for _,candidate:=range p.InitPackages{if candidate==id{if initOrder{return fmt.Errorf("duplicate SDK source initialization owner")};initOrder=true}}
 for _,other:=range p.Packages[1:]{
  if other.Source==nil||other.Source.Type==nil{return fmt.Errorf("missing actual user package")}
  for _,dep:=range other.Source.Type.Imports(){if dep.Path()==s.path{if dep!=s.checked{return fmt.Errorf("duplicate SDK checker owner")};roots++}}
 }
 if !initOrder||roots==0{return fmt.Errorf("missing selected SDK init/root identity")}
 return nil
}
