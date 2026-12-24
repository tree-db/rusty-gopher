package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/base64"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/build/constraint"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "go/version"
    "io"
    "os"
    "path"
    "path/filepath"
    "strings"
)

// Source-check-only custody for a single explicit selected external
// package, not ordinary generated local source and not the standard
// library. The future typed loader may return this one actual checked
// source object's package to the local importer. It must never put
// it in c.pkgs, StockPaths, or automatically grant a callable. The
// export object is separately checked corroborating ABI evidence,
// not a second package identity returned to the local checker.
// No go command, download, loader activation or callable emission
// exists in this helper.
type typedIRExternalGoSourceEntry struct {
    File string `json:"file"` // basename in the actual selected package
    SHA256 string `json:"sha256"`
}
type typedIRExternalFunctionEntry struct {
    GoFile string `json:"go_file"`
    Function string `json:"function"`
    RustFile string `json:"rust_file"`
    RustSHA256 string `json:"rust_sha256"`
    Args []typedIRManualArgMode `json:"args"`
}
type typedIRExternalPackageEntry struct {
    ModulePath string `json:"module_path"`
    Version string `json:"version"`
    ModuleSum string `json:"module_sum"`
    GoModSum string `json:"go_mod_sum"`
    GoVersion string `json:"go_version"`
    GoModSHA256 string `json:"go_mod_sha256"`
    PackagePath string `json:"package_path"`
    PackageName string `json:"package_name"`
    Sources []typedIRExternalGoSourceEntry `json:"sources"`
    Functions []typedIRExternalFunctionEntry `json:"functions"`
}
type typedIRExternalManifest struct {
    Schema string `json:"schema"`
    Dependency typedIRExternalPackageEntry `json:"dependency"`
}

type typedIRExternalManualInput struct {
    spec typedIRExternalFunctionEntry
    physical string
    raw []byte
}

type typedIRExternalPlan struct {
    mainRoot,adapterRoot,manifestPath string
    manifest []byte
    spec typedIRExternalPackageEntry
    mainMod,mainSum []byte
    sources map[string]string
    inputs map[string]*typedIRExternalManualInput
    owner *typedIRExternalSourceOwner // sole selected canonical source owner, not a loaded local package
}

type typedIRExternalCheckedFile struct {
    name,physical,digest string
    source []byte
    ast *ast.File
}

type typedIRExternalFunctionDecl struct {
    owner *typedIRExternalSourceOwner
    input *typedIRExternalManualInput
    file *typedIRExternalCheckedFile
    Decl *ast.FuncDecl
    Origin *types.Func // actual canonical checked source object
    Signature *types.Signature
    exportOrigin *types.Func // independent actual selected export evidence only
}

// Explicit no-local-work source effect receipt. In this first class
// there are also zero actual direct imports, so there is no dependency
// action to invent/skip. This is not a standard/runtime package grant,
// a per-caller import use, a callable authorization, or a general
// proof about foreign code or opaque provider state.
type typedIRExternalNoLocalInitReceipt struct {
    owner *typedIRExternalSourceOwner
    pkg *types.Package
    sourceFiles []*ast.File
}

type typedIRExternalSourceOwner struct {
    plan *typedIRExternalPlan
    Package *Package // actual checked source; not in c.pkgs
    fset *token.FileSet
    sizes types.Sizes
    selectedMetadata []byte
    compiled []string
    moduleRoot,packageDir string
    moduleGoMod []byte
    files []*typedIRExternalCheckedFile
    exportPath,exportSHA256 string
    exportPackage *types.Package
    Functions []*typedIRExternalFunctionDecl
    byOrigin map[*types.Func]*typedIRExternalFunctionDecl
    Startup *typedIRExternalNoLocalInitReceipt
}

func typedIRExternalCanonicalDir(dir string)(string,error){
    if !filepath.IsAbs(dir)||filepath.Clean(dir)!=dir{
        return "",fmt.Errorf("external source directory is not canonical")
    }
    actual,err:=filepath.EvalSymlinks(dir)
    if err!=nil||actual!=dir{return "",fmt.Errorf("different physical external source directory")}
    info,err:=os.Lstat(dir)
    if err!=nil||!info.IsDir(){return "",fmt.Errorf("missing actual external source directory")}
    return dir,nil
}
func typedIRExternalRegular(name string)error{
    if !filepath.IsAbs(name)||filepath.Clean(name)!=name{return fmt.Errorf("external source file is not canonical")}
    actual,err:=filepath.EvalSymlinks(name)
    if err!=nil||actual!=name{return fmt.Errorf("different physical external source file")}
    info,err:=os.Lstat(name)
    if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("missing regular external source file")}
    return nil
}
func typedIRExternalFileBytes(name string)([]byte,error){
    if err:=typedIRExternalRegular(name);err!=nil{return nil,err}
    return os.ReadFile(name)
}
func typedIRExternalExportDigest(name string)(string,error){
    if err:=typedIRExternalRegular(name);err!=nil{return "",err}
    f,err:=os.Open(name);if err!=nil{return "",err};defer f.Close()
    h:=sha256.New()
    if _,err:=io.Copy(h,f);err!=nil{return "",err}
    return fmt.Sprintf("%x",h.Sum(nil)),nil
}
func typedIRExternalSum(s string)bool{
    if !strings.HasPrefix(s,"h1:"){return false}
    raw,err:=base64.StdEncoding.Strict().DecodeString(strings.TrimPrefix(s,"h1:"))
    return err==nil&&len(raw)==sha256.Size&&"h1:"+base64.StdEncoding.EncodeToString(raw)==s
}
func typedIRExternalPackagePath(s string)bool{
    return s!=""&&path.Clean(s)==s&&!path.IsAbs(s)&&s!="."&&s!=".."&&
        !strings.HasPrefix(s,"../")&&!strings.ContainsAny(s,"\\:\r\n\t \x00@")
}
func typedIRExternalSourceName(s string)bool{
    return typedIRManualRelative(s,".go")&&path.Base(s)==s&&!strings.HasSuffix(s,"_test.go")
}

// Same Go module go.mod checksum equation as actual pinned
// cmd/go/internal/modfetch.goModSum and x/mod/dirhash.Hash1,
// restricted to exactly one physical go.mod file. The recorded
// module ZIP sum is independently matched against actual selected
// metadata and the local go.sum, not claimed recomputed from an
// arbitrary extracted directory. Selected source bytes are pinned
// independently of either recorded checksum.
func typedIRExternalGoModSum(data []byte)string{
    file:=sha256.Sum256(data)
    summary:=fmt.Sprintf("%x  go.mod\n",file)
    sum:=sha256.Sum256([]byte(summary))
    return "h1:"+base64.StdEncoding.EncodeToString(sum[:])
}
func typedIRExternalRecordedSums(data []byte,s typedIRExternalPackageEntry)bool{
    zip,mod:=0,0
    for _,line:=range strings.Split(string(data),"\n"){
        fields:=strings.Fields(line)
        if len(fields)==0{continue}
        if len(fields)!=3{return false}
        if fields[0]!=s.ModulePath{continue}
        switch fields[1]{
        case s.Version:
            if fields[2]!=s.ModuleSum{return false};zip++
        case s.Version+"/go.mod":
            if fields[2]!=s.GoModSum{return false};mod++
        }
    }
    return zip==1&&mod==1
}

func typedIRExternalDecode(raw []byte)(typedIRExternalManifest,error){
    var m typedIRExternalManifest
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(d);err!=nil{return m,err}
    if _,err:=d.Token();err!=io.EOF{return m,fmt.Errorf("trailing external adapter manifest JSON")}
    // Explicit external schema field spellings must be exact before
    // encoding/json's case-insensitive struct-field matching.
    var fields map[string]json.RawMessage
    if err:=json.Unmarshal(raw,&fields);err!=nil{return m,err}
    for key,data:=range fields{
        switch key{
        case "schema":
        case "dependency":
            var dependency map[string]json.RawMessage
            if err:=json.Unmarshal(data,&dependency);err!=nil{return m,err}
            for field,entriesRaw:=range dependency{
                switch field{
                case "module_path","version","module_sum","go_mod_sum","go_version","go_mod_sha256","package_path","package_name":
                case "sources","functions":
                    var entries []map[string]json.RawMessage
                    if err:=json.Unmarshal(entriesRaw,&entries);err!=nil{return m,err}
                    for _,entry:=range entries{
                        for name:=range entry{
                            switch name{
                            case "file","sha256":
                                if field!="sources"{return m,fmt.Errorf("invalid external adapter field spelling")}
                            case "go_file","function","rust_file","rust_sha256","args":
                                if field!="functions"{return m,fmt.Errorf("invalid external adapter field spelling")}
                            default:
                                return m,fmt.Errorf("invalid external adapter field spelling")
                            }
                        }
                    }
                default:
                    return m,fmt.Errorf("invalid external adapter field spelling")
                }
            }
        default:
            return m,fmt.Errorf("invalid external adapter field spelling")
        }
    }
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err:=d.Decode(&m);err!=nil{return m,err}
    s:=m.Dependency
    if m.Schema!="go2rust-external-manual/v1"||!typedIRExternalPackagePath(s.ModulePath)||
        !typedIRExternalPackagePath(s.PackagePath)||
        (s.PackagePath!=s.ModulePath&&!strings.HasPrefix(s.PackagePath,s.ModulePath+"/"))||
        !strings.HasPrefix(s.Version,"v")||strings.ContainsAny(s.Version,"\\/:@\r\n\t \x00")||
        !typedIRExternalSum(s.ModuleSum)||!typedIRExternalSum(s.GoModSum)||
        !version.IsValid("go"+s.GoVersion)||!typedIRManualCanonicalDigest(s.GoModSHA256)||
        !token.IsIdentifier(s.PackageName)||s.PackageName=="_"||s.PackageName=="main"||
        len(s.Sources)==0||len(s.Functions)==0{
        return m,fmt.Errorf("expected one explicit selected external closed-source package")
    }
    return m,nil
}

// Called before the normal loader only in a future explicit
// external opt-in route. Store the actual local manifest and manual
// files; never locate a dependency themselves by a name or download.
func prepareTypedIRExternalPlan(mainRoot,manifestPath string,raw []byte)(*typedIRExternalPlan,error){
    root,err:=typedIRExternalCanonicalDir(mainRoot);if err!=nil{return nil,err}
    adapters,err:=typedIRExternalCanonicalDir(filepath.Dir(manifestPath));if err!=nil{return nil,err}
    if !in(root,adapters)||filepath.Ext(manifestPath)!=".json"{
        return nil,fmt.Errorf("external manual manifest must be in the actual main module")
    }
    actualManifest,err:=typedIRExternalFileBytes(manifestPath);if err!=nil{return nil,err}
    if !bytes.Equal(actualManifest,raw){return nil,fmt.Errorf("different actual external manual manifest")}
    m,err:=typedIRExternalDecode(raw);if err!=nil{return nil,err}
    mainMod,err:=typedIRExternalFileBytes(filepath.Join(root,"go.mod"));if err!=nil{return nil,err}
    mainSum,err:=typedIRExternalFileBytes(filepath.Join(root,"go.sum"));if err!=nil{return nil,err}
    if !typedIRExternalRecordedSums(mainSum,m.Dependency){
        return nil,fmt.Errorf("selected external module checksums not in the actual main go.sum")
    }
    out:=&typedIRExternalPlan{mainRoot:root,adapterRoot:adapters,manifestPath:manifestPath,manifest:append([]byte(nil),raw...),
        spec:m.Dependency,mainMod:mainMod,mainSum:mainSum,sources:map[string]string{},
        inputs:map[string]*typedIRExternalManualInput{}}
    for _,f:=range out.spec.Sources{
        if !typedIRExternalSourceName(f.File)||!typedIRManualCanonicalDigest(f.SHA256)||out.sources[f.File]!=""{
            return nil,fmt.Errorf("duplicate or invalid selected external Go source")
        }
        out.sources[f.File]=f.SHA256
    }
    used:=map[string]bool{}
    for _,f:=range out.spec.Functions{
        if out.sources[f.GoFile]==""||!token.IsIdentifier(f.Function)||!ast.IsExported(f.Function)||
            f.Args==nil||!typedIRManualRelative(f.RustFile,".rs")||
            !typedIRManualCanonicalDigest(f.RustSHA256)||out.inputs[f.Function]!=nil{
            return nil,fmt.Errorf("duplicate or invalid explicit external function declaration")
        }
        physical,data,err:=typedIRManualRustBytes(adapters,f.RustFile)
        if err!=nil{return nil,err}
        if used[physical]||len(data)==0||typedIRManualDigest(data)!=f.RustSHA256{
            return nil,fmt.Errorf("different explicit external manual Rust source")
        }
        used[physical]=true
        f.Args=append([]typedIRManualArgMode{},f.Args...)
        out.inputs[f.Function]=&typedIRExternalManualInput{spec:f,physical:physical,raw:data}
    }
    return out,nil
}

func(p *typedIRExternalPlan) recheckInputs()error{
    if p==nil{return fmt.Errorf("missing explicit external source plan")}
    actualManifest,err:=typedIRExternalFileBytes(p.manifestPath);if err!=nil{return err}
    if !bytes.Equal(actualManifest,p.manifest)||filepath.Dir(p.manifestPath)!=p.adapterRoot{
        return fmt.Errorf("actual explicit external manual manifest changed")
    }
    mainMod,err:=typedIRExternalFileBytes(filepath.Join(p.mainRoot,"go.mod"));if err!=nil{return err}
    mainSum,err:=typedIRExternalFileBytes(filepath.Join(p.mainRoot,"go.sum"));if err!=nil{return err}
    if !bytes.Equal(mainMod,p.mainMod)||!bytes.Equal(mainSum,p.mainSum)||
        !typedIRExternalRecordedSums(mainSum,p.spec){return fmt.Errorf("actual main module metadata changed")}
    for _,spec:=range p.spec.Functions{
        old:=p.inputs[spec.Function]
        if old==nil{return fmt.Errorf("missing captured external manual Rust input")}
        physical,raw,err:=typedIRManualRustBytes(p.adapterRoot,spec.RustFile)
        if err!=nil{return err}
        if physical!=old.physical||!bytes.Equal(raw,old.raw)||typedIRManualDigest(raw)!=spec.RustSHA256{
            return fmt.Errorf("explicit external manual Rust input changed")
        }
    }
    return nil
}

type typedIRExternalSelectedPhysical struct {
    moduleRoot,packageDir string
    goMod []byte
    files []*typedIRExternalCheckedFile
    exportPath,exportSHA256 string
}

// Bind ONLY the real selected ordinary go-list row and compiled file
// list presented by the future loader. Pins are user explicit source
// ownership, not source-shape compiler admission or a module-cache
// replacement. The loader independently retains the actual selected
// toolchain/profile and enforces offline native/reference qualification.
func(p *typedIRExternalPlan) selectedPhysical(meta GoPackage,compiled []string)(*typedIRExternalSelectedPhysical,error){
    if p==nil||meta.Module==nil{return nil,fmt.Errorf("missing selected external dependency module metadata")}
    s,m:=p.spec,meta.Module
    if meta.ImportPath!=s.PackagePath||meta.Name!=s.PackageName||!meta.DepOnly||meta.Standard||meta.Goroot||
        meta.ForTest!=""||len(meta.Match)!=0||m.Main||m.Replace!=nil||m.Path!=s.ModulePath||m.Version!=s.Version||
        m.Sum!=s.ModuleSum||m.GoModSum!=s.GoModSum||m.GoVersion!=s.GoVersion||
        len(meta.Imports)!=0||len(meta.ImportMap)!=0||
        len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0||
        len(meta.CgoFiles)+len(meta.SFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+
            len(meta.HFiles)+len(meta.FFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)!=0||
        len(meta.IgnoredGoFiles)+len(meta.IgnoredOtherFiles)!=0||
        len(meta.GoFiles)!=len(p.sources)||len(compiled)!=len(p.sources){
        return nil,fmt.Errorf("selected external dependency is not the exact approved ordinary closed-source module/package")
    }
    root,err:=typedIRExternalCanonicalDir(m.Dir);if err!=nil{return nil,err}
    if root==p.mainRoot||in(p.mainRoot,root){
        return nil,fmt.Errorf("external selected module is not an independent physical dependency")
    }
    pkgDir,err:=typedIRExternalCanonicalDir(meta.Dir);if err!=nil{return nil,err}
    suffix:=strings.TrimPrefix(strings.TrimPrefix(s.PackagePath,s.ModulePath),"/")
    if pkgDir!=filepath.Join(root,filepath.FromSlash(suffix))||!in(root,pkgDir){
        return nil,fmt.Errorf("different actual external package directory")
    }
    goMod,err:=typedIRExternalFileBytes(filepath.Join(root,"go.mod"));if err!=nil{return nil,err}
    if typedIRManualDigest(goMod)!=s.GoModSHA256||typedIRExternalGoModSum(goMod)!=s.GoModSum{
        return nil,fmt.Errorf("different actual external module go.mod bytes")
    }
    selected:=&typedIRExternalSelectedPhysical{moduleRoot:root,packageDir:pkgDir,goMod:goMod,exportPath:meta.Export}
    byPath:=map[string]*typedIRExternalCheckedFile{}
    for _,name:=range meta.GoFiles{
        if !typedIRExternalSourceName(name)||p.sources[name]==""{
            return nil,fmt.Errorf("different selected physical external Go file")
        }
        physical:=filepath.Join(pkgDir,name)
        if byPath[physical]!=nil{return nil,fmt.Errorf("duplicate actual selected external Go file")}
        raw,err:=typedIRExternalFileBytes(physical);if err!=nil{return nil,err}
        sum:=typedIRManualDigest(raw)
        if sum!=p.sources[name]{return nil,fmt.Errorf("selected external Go source differs: %s",name)}
        f:=&typedIRExternalCheckedFile{name:name,physical:physical,digest:sum,source:raw}
        byPath[physical]=f;selected.files=append(selected.files,f)
    }
    seen:=map[string]bool{}
    for _,name:=range compiled{
        physical:=name
        if !filepath.IsAbs(name){
            if !typedIRExternalSourceName(name){return nil,fmt.Errorf("different actual compiled external source")}
            physical=filepath.Join(pkgDir,name)
        }
        if byPath[physical]==nil||seen[physical]||typedIRExternalRegular(physical)!=nil{
            return nil,fmt.Errorf("compiled external source does not match the approved ordinary source set")
        }
        // Re-read the exact compiled physical file (same actual
        // source set; no generated/cgo/foreign file additions).
        data,err:=typedIRExternalFileBytes(physical)
        if err!=nil{return nil,err}
        if !bytes.Equal(data,byPath[physical].source){return nil,fmt.Errorf("compiled external source bytes differ")}
        seen[physical]=true
    }
    if len(seen)!=len(byPath){return nil,fmt.Errorf("incomplete actual compiled external source set")}
    selected.exportSHA256,err=typedIRExternalExportDigest(meta.Export)
    if err!=nil{return nil,err}
    return selected,nil
}

type typedIRExternalClosedImporter struct{}
func(typedIRExternalClosedImporter) Import(path string)(*types.Package,error){
    return nil,fmt.Errorf("external closed-source dependency imports are not yet admitted: %s",path)
}

func typedIRExternalNoLocalSourceWork(file *ast.File)bool{
    if file==nil||len(file.Imports)!=0{return false}
    for _,group:=range file.Comments{for _,c:=range group.List{
        if c==nil{return false}
        text:=strings.TrimSpace(c.Text)
        if strings.HasPrefix(text,"//go:")||strings.HasPrefix(text,"//line")||
            strings.HasPrefix(text,"/*line")||strings.HasPrefix(text,"//export")||
            constraint.IsPlusBuild(text)||constraint.IsGoBuild(text){return false}
    }}
    for _,node:=range file.Decls{
        switch d:=node.(type){
        case *ast.GenDecl:
            if d.Tok!=token.CONST&&d.Tok!=token.TYPE{return false}
        case *ast.FuncDecl:
            if d.Body==nil||d.Name==nil||(d.Recv==nil&&d.Name.Name=="init"){return false}
        default:return false
        }
    }
    return true
}

func(o *typedIRExternalSourceOwner) checkNoLocalInit()(*typedIRExternalNoLocalInitReceipt,error){
    if o==nil||o.Package==nil||o.Package.Type==nil||o.Package.Info==nil||
        !o.Package.Type.Complete()||len(o.Package.Type.Imports())!=0||
        len(o.Package.GoPackage.Imports)!=0||len(o.Package.Info.InitOrder)!=0||
        len(o.Package.Files)!=len(o.files)||len(o.files)==0{
        return nil,fmt.Errorf("missing complete actual external no-local-init source proof")
    }
    out:=&typedIRExternalNoLocalInitReceipt{owner:o,pkg:o.Package.Type}
    for j,file:=range o.files{
        if file==nil||file.ast!=o.Package.Files[j]||!typedIRExternalNoLocalSourceWork(file.ast){
            return nil,fmt.Errorf("selected external source has unowned local initialization or foreign/directive effects")
        }
        out.sourceFiles=append(out.sourceFiles,file.ast)
    }
    return out,nil
}

// First external ABI deliberately does not expose a named external
// type or references to external physical storage. Actual structural
// primitive/array owned values and readonly []byte can be compared
// exactly against a separately imported actual selected export
// signature. The source object alone is the canonical future owner.
func typedIRExternalOwnedValue(t types.Type)bool{
    if !typedIRManualValueType(t,map[types.Type]bool{}){return false}
    switch x:=types.Unalias(t).(type){
    case *types.Basic:return true
    case *types.Array:return typedIRExternalOwnedValue(x.Elem())
    default:return false
    }
}
func typedIRExternalFunctionABI(sig *types.Signature,modes []typedIRManualArgMode)error{
    if err:=typedIRManualSignature(sig,modes);err!=nil{return err}
    for j,mode:=range modes{
        t:=sig.Params().At(j).Type()
        if mode==typedIRManualVisibleBytesArg{
            actual,ok:=types.Unalias(t).(*types.Slice)
            if !ok||!types.Identical(actual.Elem(),types.Typ[types.Uint8]){
                return fmt.Errorf("external readonly byte view has a different actual boundary")
            }
        }else if mode!=typedIRManualValueArg||!typedIRExternalOwnedValue(t){
            return fmt.Errorf("external argument is not an actual owned structural primitive/array")
        }
    }
    for j:=0;j<sig.Results().Len();j++{
        if !typedIRExternalOwnedValue(sig.Results().At(j).Type()){
            return fmt.Errorf("external result is not an actual owned structural primitive/array")
        }
    }
    return nil
}

func(o *typedIRExternalSourceOwner) checkFunctions()([]*typedIRExternalFunctionDecl,error){
    if o==nil||o.plan==nil||o.Package==nil||o.Package.Type==nil||o.Package.Info==nil||
        o.exportPackage==nil||o.exportPackage==o.Package.Type||!o.exportPackage.Complete()||
        o.exportPackage.Path()!=o.Package.Type.Path()||o.exportPackage.Name()!=o.Package.Type.Name()||
        len(o.exportPackage.Imports())!=0{
        return nil,fmt.Errorf("different actual selected external source/export package")
    }
    // Deterministic source-declaration order, independent of manifest
    // order; every selected actual exported declaration must be found.
    var out []*typedIRExternalFunctionDecl
    seen:=map[string]bool{}
    for _,file:=range o.files{
        for _,node:=range file.ast.Decls{
            d,ok:=node.(*ast.FuncDecl)
            if !ok||d.Recv!=nil||d.Name==nil{continue}
            input:=o.plan.inputs[d.Name.Name]
            if input==nil{continue}
            obj,_:=o.Package.Info.Defs[d.Name].(*types.Func)
            if obj==nil||seen[d.Name.Name]||input.spec.GoFile!=file.name||d.Body==nil||
                obj.Pkg()!=o.Package.Type||obj.Origin()!=obj||!obj.Exported()||
                obj.Parent()!=o.Package.Type.Scope()||o.Package.Type.Scope().Lookup(obj.Name())!=obj{
                return nil,fmt.Errorf("different actual explicit external source function")
            }
            sig,_:=obj.Type().(*types.Signature)
            if err:=typedIRExternalFunctionABI(sig,input.spec.Args);err!=nil{return nil,err}
            exported,_:=o.exportPackage.Scope().Lookup(obj.Name()).(*types.Func)
            if exported==nil||exported.Pkg()!=o.exportPackage||exported.Origin()!=exported||
                !exported.Exported()||exported.Parent()!=o.exportPackage.Scope(){
                return nil,fmt.Errorf("missing actual selected export function corroboration")
            }
            exportedSig,_:=exported.Type().(*types.Signature)
            if err:=typedIRExternalFunctionABI(exportedSig,input.spec.Args);err!=nil{return nil,err}
            if !types.Identical(sig,exportedSig){
                return nil,fmt.Errorf("different actual selected external source/export ABI")
            }
            seen[obj.Name()]=true
            out=append(out,&typedIRExternalFunctionDecl{owner:o,input:input,file:file,
                Decl:d,Origin:obj,Signature:sig,exportOrigin:exported})
        }
    }
    if len(out)!=len(o.plan.inputs){return nil,fmt.Errorf("omitted explicit selected external function declaration")}
    return out,nil
}

// Actual source checker identity for the proposed separate external
// owner table. The future loader provides the SAME Fset/Sizes used
// for ordinary local source and authenticates its pinned target and
// real selected GOFLAGS/module-cache metadata. This helper neither
// substitutes an alternate go-list result nor gives external code a
// local/generated source identity.
func(p *typedIRExternalPlan) checkSelected(meta GoPackage,compiled []string,fs *token.FileSet,sizes types.Sizes)(*typedIRExternalSourceOwner,error){
    if p==nil||fs==nil||sizes==nil||sizes.Sizeof(types.Typ[types.Int])!=8||
        sizes.Sizeof(types.Typ[types.Uintptr])!=8{
        return nil,fmt.Errorf("missing actual external source checker target")
    }
    if p.owner!=nil{
        if err:=p.owner.revalidate(meta,compiled,fs,sizes);err!=nil{return nil,err}
        return p.owner,nil
    }
    if err:=p.recheckInputs();err!=nil{return nil,err}
    selected,err:=p.selectedPhysical(meta,compiled);if err!=nil{return nil,err}
    canonical,err:=json.Marshal(meta);if err!=nil{return nil,err}
    pkg:=&Package{GoPackage:meta}
    pkg.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Implicits:map[ast.Node]types.Object{},
        Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
    for _,file:=range selected.files{
        actual,err:=parser.ParseFile(fs,file.physical,file.source,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err}
        if !typedIRExternalNoLocalSourceWork(actual){return nil,fmt.Errorf("external source has unsupported local initialization, dependencies or directives")}
        file.ast=actual;pkg.Files=append(pkg.Files,actual)
    }
    cfg:=types.Config{Importer:typedIRExternalClosedImporter{},Sizes:sizes,GoVersion:"go"+meta.Module.GoVersion}
    checked,err:=cfg.Check(meta.ImportPath,fs,pkg.Files,pkg.Info)
    if err!=nil{return nil,err}
    if checked==nil||checked.Path()!=meta.ImportPath||checked.Name()!=meta.Name||!checked.Complete(){
        return nil,fmt.Errorf("different actual external checked package")
    }
    for _,file:=range pkg.Files{if !version.IsValid(pkg.Info.FileVersions[file]){
        return nil,fmt.Errorf("missing actual checked external file language version")
    }}
    pkg.Type=checked;pkg.State=2
    // Independent selected export-only importer. It is evidence only;
    // the local checker must receive pkg.Type, never this second object.
    exportImporter:=importer.ForCompiler(token.NewFileSet(),"gc",func(name string)(io.ReadCloser,error){
        if name!=meta.ImportPath{return nil,fmt.Errorf("closed external export refers to another package")}
        if err:=typedIRExternalRegular(meta.Export);err!=nil{return nil,err}
        return os.Open(meta.Export)
    })
    exportPkg,err:=exportImporter.Import(meta.ImportPath)
    if err!=nil{return nil,err}
    currentExport,err:=typedIRExternalExportDigest(meta.Export)
    if err!=nil||currentExport!=selected.exportSHA256{return nil,fmt.Errorf("actual selected external export changed")}
    owner:=&typedIRExternalSourceOwner{plan:p,Package:pkg,fset:fs,sizes:sizes,
        selectedMetadata:canonical,compiled:append([]string(nil),compiled...),
        moduleRoot:selected.moduleRoot,packageDir:selected.packageDir,moduleGoMod:selected.goMod,
        files:selected.files,exportPath:selected.exportPath,exportSHA256:selected.exportSHA256,
        exportPackage:exportPkg,byOrigin:map[*types.Func]*typedIRExternalFunctionDecl{}}
    owner.Startup,err=owner.checkNoLocalInit();if err!=nil{return nil,err}
    owner.Functions,err=owner.checkFunctions();if err!=nil{return nil,err}
    for _,f:=range owner.Functions{owner.byOrigin[f.Origin]=f}
    p.owner=owner
    if err:=owner.revalidate(meta,compiled,fs,sizes);err!=nil{p.owner=nil;return nil,err}
    return owner,nil
}

func(o *typedIRExternalSourceOwner) revalidate(meta GoPackage,compiled []string,fs *token.FileSet,sizes types.Sizes)error{
    if o==nil||o.plan==nil||o.plan.owner!=o||o.Package==nil||o.fset!=fs||o.sizes!=sizes{
        return fmt.Errorf("different actual canonical external source transaction")
    }
    before,err:=json.Marshal(meta);if err!=nil{return err}
    current,err:=json.Marshal(o.Package.GoPackage);if err!=nil{return err}
    if !bytes.Equal(before,o.selectedMetadata)||!bytes.Equal(current,o.selectedMetadata)||len(compiled)!=len(o.compiled){
        return fmt.Errorf("actual selected external metadata changed")
    }
    for j,name:=range compiled{if name!=o.compiled[j]{return fmt.Errorf("actual selected compiled external file order changed")}}
    if err:=o.plan.recheckInputs();err!=nil{return err}
    selected,err:=o.plan.selectedPhysical(meta,compiled);if err!=nil{return err}
    if selected.moduleRoot!=o.moduleRoot||selected.packageDir!=o.packageDir||
        !bytes.Equal(selected.goMod,o.moduleGoMod)||selected.exportPath!=o.exportPath||
        selected.exportSHA256!=o.exportSHA256||len(selected.files)!=len(o.files){
        return fmt.Errorf("different actual external physical source/export receipt")
    }
    for j,f:=range o.files{
        now:=selected.files[j]
        if f.name!=now.name||f.physical!=now.physical||f.digest!=now.digest||!bytes.Equal(f.source,now.source)||
            o.fset.PositionFor(f.ast.Pos(),false).Filename!=f.physical{
            return fmt.Errorf("actual selected external source snapshot changed")
        }
    }
    startup,err:=o.checkNoLocalInit();if err!=nil{return err}
    if o.Startup==nil||o.Startup.owner!=o||o.Startup.pkg!=startup.pkg||len(o.Startup.sourceFiles)!=len(startup.sourceFiles){
        return fmt.Errorf("different actual no-local-init external startup receipt")
    }
    for j,file:=range startup.sourceFiles{if o.Startup.sourceFiles[j]!=file{return fmt.Errorf("different actual checked startup source")}}
    functions,err:=o.checkFunctions();if err!=nil{return err}
    if len(functions)!=len(o.Functions)||len(o.byOrigin)!=len(o.Functions){return fmt.Errorf("incomplete explicit external function receipt")}
    for j,d:=range o.Functions{
        now:=functions[j]
        if d.owner!=o||d.input!=now.input||d.file!=now.file||d.Decl!=now.Decl||
            d.Origin!=now.Origin||d.Signature!=now.Signature||d.exportOrigin!=now.exportOrigin||o.byOrigin[d.Origin]!=d{
            return fmt.Errorf("different actual selected external source function identity")
        }
    }
    return nil
}

// Only an already-canonical selected source object can match an
// explicit function ABI. Future actual call-site, ownership,
// startup and manually emitted asset proof are still independent.
func(o *typedIRExternalSourceOwner) function(origin *types.Func)*typedIRExternalFunctionDecl{
    if o==nil||origin==nil||o.Package==nil||origin.Pkg()!=o.Package.Type{return nil}
    return o.byOrigin[origin]
}
