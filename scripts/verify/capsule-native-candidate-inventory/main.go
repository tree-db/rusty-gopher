// Independent source-only candidate inventory of an already retained native
// command selection. It verifies exact physical source/export custody and
// measures lexical declarations, exported member candidates and possible
// source effects. It neither executes original source nor admits a provider,
// local source omission, runtime operation, startup task or generated body.
// The earlier library-only qualification helper remains unchanged.
package main

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "flag"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "go/version"
    "io"
    "os"
    "path/filepath"
    "runtime"
    "sort"
    "strconv"
    "strings"
)

type module struct {
    Path, Version, Sum, GoModSum, GoVersion, Dir string
    Main bool
    Replace *module
}
type listRow struct {
    ImportPath, Name, Dir, Export, BuildID string
    Standard, Goroot, DepOnly, Incomplete bool
    ForTest, DefaultGODEBUG string
    Error json.RawMessage
    DepsErrors []json.RawMessage
    Module *module
    Imports, GoFiles, CompiledGoFiles, IgnoredGoFiles, CgoFiles []string
    SFiles, HFiles, CFiles, CXXFiles, MFiles, FFiles, SwigFiles, SwigCXXFiles, SysoFiles, EmbedFiles, IgnoredOtherFiles []string
    ImportMap map[string]string
}
type snapshotFile struct {
    Name string `json:"name"`
    Role string `json:"role"`
    Physical string `json:"physical"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
}
type snapshotPackage struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Dir string `json:"dir"`
    ModulePath string `json:"module_path"`
    ModuleVersion string `json:"module_version"`
    ModuleSum string `json:"module_sum"`
    GoModSum string `json:"go_mod_sum"`
    GoModSHA256 string `json:"go_mod_sha256"`
    GoVersion string `json:"go_version"`
    GoFiles []string `json:"go_files"`
    CompiledGoFiles []string `json:"compiled_go_files"`
    Files []snapshotFile `json:"files"`
    ExportPath string `json:"export_path"`
    ExportSHA256 string `json:"export_sha256"`
    Imports []string `json:"imports"`
    ImportMap map[string]string `json:"import_map"`
}
type pin struct {
    Name string `json:"name"`
    Role string `json:"role"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
    Physical string `json:"physical"`
}
type member struct {
    Name string `json:"name"`
    Kind string `json:"kind"`
    File string `json:"file"`
    Offset int `json:"offset"`
}
type effect struct {
    File string `json:"file"`
    Offset int `json:"offset"`
    Kind string `json:"kind"`
    Name string `json:"name"`
}
type moduleCandidate struct {
    Path string `json:"path"`
    Version string `json:"version"`
    Sum string `json:"sum"`
    GoModSum string `json:"go_mod_sum"`
    GoModSHA256 string `json:"go_mod_sha256"`
    GoVersion string `json:"go_version"`
}
type candidate struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Standard bool `json:"standard"`
    Module *moduleCandidate `json:"module"`
    Files []pin `json:"files"`
    ExportPath string `json:"export_path"`
    ExportSHA256 string `json:"export_sha256"`
    Imports []string `json:"imports"`
    Members []member `json:"members"`
    LocalEffects []effect `json:"local_effects"`
    Blockers []effect `json:"blockers"`
    Local bool `json:"local"`
    MemberBasis string `json:"member_basis"`
    SourceMembers []member `json:"source_members"`
    DeclarationCandidates []declarationCandidate `json:"declaration_candidates"`
    IgnoredTests []string `json:"ignored_test_files"`
}
type declarationCandidate struct {
    Name string `json:"name"`
    Kind string `json:"kind"`
    File string `json:"file"`
    Offset int `json:"offset"`
    DeclarationStart int `json:"declaration_start"`
    DeclarationEnd int `json:"declaration_end"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodyStart int `json:"body_start,omitempty"`
    BodyEnd int `json:"body_end,omitempty"`
    BodySHA256 string `json:"body_sha256,omitempty"`
    ReceiverBase string `json:"receiver_base,omitempty"`
    ReceiverPointer bool `json:"receiver_pointer,omitempty"`
    ReceiverSHA256 string `json:"receiver_sha256,omitempty"`
}

type sourceSnapshot struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Main string `json:"main"`
    Packages []snapshotPackage `json:"packages"`
}
type result struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Main string `json:"main"`
    GoVersion string `json:"go_version"`
    GoListSHA256 string `json:"go_list_sha256"`
    SourceSnapshotSHA256 string `json:"source_snapshot_sha256"`
    PhysicalContentCount int `json:"physical_content_count"`
    PackageCount int `json:"package_count"`
    LocalPackageCount int `json:"local_package_count"`
    NonlocalPackageCount int `json:"nonlocal_package_count"`
    IgnoredTestCount int `json:"ignored_test_count"`
    NoProviderGrant bool `json:"no_provider_grant"`
    SourceEffectAuthority bool `json:"source_effect_authority"`
    ProgramExecution bool `json:"program_execution"`
    RustTranslation bool `json:"rust_translation"`
    Packages []candidate `json:"packages"`
}

type retainedStore struct {
    dir string
    physical map[string]bool
    used map[string]int
}
func digest(raw []byte) string { return fmt.Sprintf("%x",sha256.Sum256(raw)) }
func sha(s string) bool {
    if len(s)!=64||strings.ToLower(s)!=s{return false}
    _,err:=hex.DecodeString(s);return err==nil
}
func canonical(path string,dir bool) error {
    if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return fmt.Errorf("noncanonical evidence path: %q",path)}
    actual,err:=filepath.EvalSymlinks(path);if err!=nil{return err}
    if actual!=path{return fmt.Errorf("symlinked evidence path: %q",path)}
    info,err:=os.Lstat(path);if err!=nil{return err}
    if (dir&&!info.IsDir())||(!dir&&!info.Mode().IsRegular()){return fmt.Errorf("different physical evidence kind: %q",path)}
    return nil
}
func regular(path string)([]byte,error){
    if err:=canonical(path,false);err!=nil{return nil,err}
    return os.ReadFile(path)
}
func pinned(path,want string)([]byte,error){
    if !sha(want){return nil,fmt.Errorf("invalid pinned digest")}
    raw,err:=regular(path);if err!=nil{return nil,err}
    if digest(raw)!=want{return nil,fmt.Errorf("changed physical evidence: %s",path)}
    return raw,nil
}
func inside(root,path string)bool{
    rel,err:=filepath.Rel(root,path)
    return err==nil&&rel!="."&&rel!=".."&&!filepath.IsAbs(rel)&&!strings.HasPrefix(rel,".."+string(filepath.Separator))
}
func relative(name string)bool{
    return name!=""&&!filepath.IsAbs(name)&&filepath.ToSlash(filepath.Clean(name))==name&&
        name!="."&&name!=".."&&!strings.HasPrefix(name,"../")&&!strings.ContainsAny(name,"\\\r\n\x00")
}
func physicalName(dir,name string,absolute bool)(string,error){
    if filepath.IsAbs(name){
        if !absolute||filepath.Clean(name)!=name||filepath.Dir(name)!=dir{return "",fmt.Errorf("different actual compiled source file")}
        name=filepath.Base(name)
    }
    if !relative(name){return "",fmt.Errorf("different actual relative physical source")}
    return name,nil
}
func names(dir string,raw []string,absolute bool)([]string,error){
    out:=[]string{};seen:=map[string]bool{}
    for _,name:=range raw{
        n,err:=physicalName(dir,name,absolute);if err!=nil{return nil,err}
        if seen[n]{return nil,fmt.Errorf("duplicate selected source name")}
        seen[n]=true;out=append(out,n)
    }
    return out,nil
}
func sameSet(a,b []string)bool{
    if len(a)!=len(b){return false}
    set:=map[string]bool{}
    for _,x:=range a{if set[x]{return false};set[x]=true}
    for _,x:=range b{if !set[x]{return false};delete(set,x)}
    return len(set)==0
}

func jsonValue(d *json.Decoder)error{
    t,err:=d.Token();if err!=nil{return err}
    delim,ok:=t.(json.Delim);if !ok{return nil}
    switch delim{
    case '{':
        seen:=map[string]bool{}
        for d.More(){
            k,err:=d.Token();if err!=nil{return err}
            key,ok:=k.(string);if !ok||seen[key]{return fmt.Errorf("duplicate or invalid JSON object key")}
            seen[key]=true
            if err=jsonValue(d);err!=nil{return err}
        }
        end,err:=d.Token();if err!=nil||end!=json.Delim('}'){return fmt.Errorf("different JSON object end")}
    case '[':
        for d.More(){if err:=jsonValue(d);err!=nil{return err}}
        end,err:=d.Token();if err!=nil||end!=json.Delim(']'){return fmt.Errorf("different JSON array end")}
    default:return fmt.Errorf("different JSON value")
    }
    return nil
}
func exactKeys(raw json.RawMessage,keys ...string)(map[string]json.RawMessage,error){
    var obj map[string]json.RawMessage
    if err:=json.Unmarshal(raw,&obj);err!=nil{return nil,err}
    if len(obj)!=len(keys){return nil,fmt.Errorf("different evidence JSON object field count")}
    for _,key:=range keys{if v:=obj[key];v==nil||bytes.Equal(bytes.TrimSpace(v),[]byte("null")){return nil,fmt.Errorf("missing exact evidence JSON key %s",key)}}
    return obj,nil
}
func readList(raw []byte)([]listRow,error){
    d:=json.NewDecoder(bytes.NewReader(raw));out:=[]listRow{};seen:=map[string]bool{}
    for {
        var object json.RawMessage
        err:=d.Decode(&object);if err==io.EOF{break};if err!=nil{return nil,err}
        scan:=json.NewDecoder(bytes.NewReader(object))
        if err=jsonValue(scan);err!=nil{return nil,err}
        var row listRow
        if err=json.Unmarshal(object,&row);err!=nil{return nil,err}
        if row.ImportPath==""||row.Name==""||row.Dir==""||row.ForTest!=""||row.Incomplete||row.Standard!=row.Goroot||
            len(row.DepsErrors)!=0||(len(row.Error)!=0&&!bytes.Equal(bytes.TrimSpace(row.Error),[]byte("null")))||
            seen[row.ImportPath]||len(row.CgoFiles)!=0{
            return nil,fmt.Errorf("different actual ordinary selected package row: %s",row.ImportPath)
        }
        seen[row.ImportPath]=true;out=append(out,row)
    }
    if len(out)==0{return nil,fmt.Errorf("missing actual selected Go list")}
    return out,nil
}
func local(row *listRow)bool{return !row.Standard&&row.Module!=nil&&row.Module.Main}

type syntaxMember struct {
    kind,file string
    offset int
}
func exportedKind(object types.Object) string {
    switch object.(type){
    case *types.Func:return "function"
    case *types.Const:return "constant"
    case *types.TypeName:return "type"
    case *types.Var:return "variable"
    case *types.Builtin:return "builtin"
    }
    return ""
}
// ReceiverBase is lexical candidate metadata only. The actual compiler
// must independently check each canonical TypeName, method and operation.
func receiverBase(expr ast.Expr)(string,bool,error){
    pointer:=false
    for {
        switch x:=expr.(type){
        case *ast.ParenExpr:expr=x.X
        case *ast.StarExpr:
            if pointer{return "",false,fmt.Errorf("different receiver pointer syntax")}
            pointer=true;expr=x.X
        case *ast.IndexExpr:expr=x.X
        case *ast.IndexListExpr:expr=x.X
        case *ast.Ident:
            if x.Name==""||x.Name=="_"||!token.IsIdentifier(x.Name){return "",false,fmt.Errorf("invalid original receiver base")}
            return x.Name,pointer,nil
        default:return "",false,fmt.Errorf("unclassified original receiver syntax %T",expr)
        }
    }
}

func inventory(row *listRow,sp *snapshotPackage,raw map[string][]byte,pkg *types.Package,basis string,ignoredTests []string)(candidate,error){
    out:=candidate{Path:row.ImportPath,Name:row.Name,Standard:row.Standard,Files:[]pin{},
        ExportPath:sp.ExportPath,ExportSHA256:sp.ExportSHA256,Imports:append([]string{},sp.Imports...),
        Members:[]member{},LocalEffects:[]effect{},Blockers:[]effect{},Local:local(row),MemberBasis:basis,
        SourceMembers:[]member{},DeclarationCandidates:[]declarationCandidate{},IgnoredTests:append([]string{},ignoredTests...)}
    if pkg==nil||pkg.Path()!=row.ImportPath||pkg.Name()!=row.Name||!pkg.Complete(){return out,fmt.Errorf("different complete actual export package identity")}
    if row.Module!=nil{
        out.Module=&moduleCandidate{sp.ModulePath,sp.ModuleVersion,sp.ModuleSum,sp.GoModSum,sp.GoModSHA256,sp.GoVersion}
    }
    physical:=map[string]snapshotFile{}
    for _,file:=range sp.Files{
        out.Files=append(out.Files,pin{file.Name,file.Role,file.SHA256,file.Bytes,file.Physical});physical[file.Name]=file
        if file.Role!="go"&&file.Role!="ignored_go"&&file.Role!="ignored_other"{
            kind:="foreign";if file.Role=="embed"{kind="embedded"}
            out.Blockers=append(out.Blockers,effect{file.Name,0,kind,file.Role})
        }
    }
    fs:=token.NewFileSet()
    decls:=map[string]syntaxMember{}
    imports,usedMap:=map[string]bool{},map[string]bool{}
    for _,name:=range sp.GoFiles{
        file:=physical[name]
        if file.Role!="go"||raw[name]==nil{return out,fmt.Errorf("missing exact selected parsed Go file")}
        f,err:=parser.ParseFile(fs,file.Physical,raw[name],parser.ParseComments|parser.SkipObjectResolution);if err!=nil{return out,err}
        tokenFile:=fs.File(f.Pos())
        if f.Name==nil||f.Name.Name!=row.Name||tokenFile==nil||tokenFile.Name()!=file.Physical||tokenFile.Size()!=len(raw[name]){return out,fmt.Errorf("different actual selected source declaration")}
        offset:=func(pos token.Pos)int{return fs.PositionFor(pos,false).Offset}
        region:=func(n ast.Node)(int,int,string,error){
            if n==nil||!n.Pos().IsValid()||!n.End().IsValid()||fs.File(n.Pos())!=tokenFile||fs.File(n.End())!=tokenFile{
                return 0,0,"",fmt.Errorf("different original physical source region")
            }
            a,b:=offset(n.Pos()),offset(n.End())
            if a<0||b<=a||b>len(raw[name]){return 0,0,"",fmt.Errorf("invalid original physical source region")}
            return a,b,digest(raw[name][a:b]),nil
        }
        addDeclaration:=func(id *ast.Ident,kind string,node,body,receiver ast.Node)(error){
            if id==nil||offset(id.Pos())<0||offset(id.Pos())+len(id.Name)>len(raw[name])||
                string(raw[name][offset(id.Pos()):offset(id.Pos())+len(id.Name)])!=id.Name{
                return fmt.Errorf("different original declaration name")
            }
            a,b,d,err:=region(node);if err!=nil{return err}
            item:=declarationCandidate{Name:id.Name,Kind:kind,File:name,Offset:offset(id.Pos()),
                DeclarationStart:a,DeclarationEnd:b,DeclarationSHA256:d}
            if body!=nil{
                a,b,d,err=region(body);if err!=nil{return err}
                item.BodyStart,item.BodyEnd,item.BodySHA256=a,b,d
            }
            if receiver!=nil{
                t,ok:=receiver.(ast.Expr);if !ok{return fmt.Errorf("different receiver syntax")}
                base,pointer,err:=receiverBase(t);if err!=nil{return err}
                _,_,d,err=region(receiver);if err!=nil{return err}
                item.ReceiverBase,item.ReceiverPointer,item.ReceiverSHA256=base,pointer,d
            }
            out.DeclarationCandidates=append(out.DeclarationCandidates,item)
            return nil
        }
        for _,imp:=range f.Imports{
            path,err:=unquoteImport(imp.Path.Value);if err!=nil{return out,err}
            if mapped:=row.ImportMap[path];mapped!=""{usedMap[path]=true;path=mapped}
            imports[path]=true
        }
        for _,group:=range f.Comments{for _,comment:=range group.List{
            if strings.HasPrefix(comment.Text,"//go:")&&!strings.HasPrefix(comment.Text,"//go:build "){
                out.Blockers=append(out.Blockers,effect{name,offset(comment.Pos()),"directive",comment.Text})
            }
        }}
        remember:=func(id *ast.Ident,kind string)error{
            if id==nil{return fmt.Errorf("missing actual source member name")}
            if id.Name=="_"||id.Name=="init"{return nil}
            off:=offset(id.Pos())
            if _,ok:=decls[id.Name];ok||off<0||off+len(id.Name)>len(raw[name])||string(raw[name][off:off+len(id.Name)])!=id.Name{return fmt.Errorf("different physical original member declaration")}
            decls[id.Name]=syntaxMember{kind,name,off};return nil
        }
        for _,decl:=range f.Decls{switch d:=decl.(type){
        case *ast.FuncDecl:
            if d.Name==nil{return out,fmt.Errorf("missing actual original function")}
            kind:="function"
            var recv, body ast.Node
            if d.Recv!=nil{
                if len(d.Recv.List)!=1||d.Recv.List[0]==nil||d.Recv.List[0].Type==nil{return out,fmt.Errorf("different original receiver fields")}
                kind="method";recv=d.Recv.List[0].Type
            }
            if d.Body!=nil{body=d.Body}
            if err:=addDeclaration(d.Name,kind,d,body,recv);err!=nil{return out,err}
            if d.Recv==nil{
                if d.Name.Name=="init"{out.LocalEffects=append(out.LocalEffects,effect{name,offset(d.Name.Pos()),"init","init"})}
                if err:=remember(d.Name,"function");err!=nil{return out,err}
            }
            if d.Body==nil{out.Blockers=append(out.Blockers,effect{name,offset(d.Name.Pos()),"bodyless",d.Name.Name})}
        case *ast.GenDecl:
            for _,spec:=range d.Specs{switch x:=spec.(type){
            case *ast.ImportSpec:
                if d.Tok!=token.IMPORT{return out,fmt.Errorf("different actual import declaration")}
            case *ast.TypeSpec:
                if d.Tok!=token.TYPE{return out,fmt.Errorf("different actual type declaration")}
                if err:=remember(x.Name,"type");err!=nil{return out,err}
                if err:=addDeclaration(x.Name,"type",x,nil,nil);err!=nil{return out,err}
            case *ast.ValueSpec:
                kind:="constant"
                if d.Tok==token.VAR{kind="variable"}else if d.Tok!=token.CONST{return out,fmt.Errorf("different actual source value declaration")}
                for _,id:=range x.Names{
                    if err:=remember(id,kind);err!=nil{return out,err}
                    if d.Tok==token.VAR{out.LocalEffects=append(out.LocalEffects,effect{name,offset(id.Pos()),"variable",id.Name})}
                }
            default:return out,fmt.Errorf("unclassified selected source specification")
            }}
        default:return out,fmt.Errorf("unclassified selected source declaration")
        }}
    }
    if len(imports)!=len(sp.Imports)||len(usedMap)!=len(row.ImportMap){return out,fmt.Errorf("different actual physical source import census")}
    for _,path:=range sp.Imports{if !imports[path]{return out,fmt.Errorf("actual selected import lacks physical source")}}
    // Export data is independent corroboration only. In particular
    // unsafe's synthetic checker builtins can have source func syntax.
    // Actual final compiler will recheck canonical owner/type/operation.
    for _,name:=range pkg.Scope().Names(){
        obj:=pkg.Scope().Lookup(name)
        if obj==nil||!obj.Exported(){continue}
        kind:=exportedKind(obj);decl,ok:=decls[name]
        sourceKind:=kind;if kind=="builtin"&&pkg==types.Unsafe{sourceKind="function"}
        if kind==""||obj.Pkg()!=pkg||!ok||decl.kind!=sourceKind{return out,fmt.Errorf("different actual exported source declaration: %s.%s",pkg.Path(),name)}
        out.Members=append(out.Members,member{name,kind,decl.file,decl.offset})
    }
    sort.Slice(out.Members,func(i,j int)bool{return out.Members[i].Name<out.Members[j].Name})
    for name,x:=range decls{out.SourceMembers=append(out.SourceMembers,member{name,x.kind,x.file,x.offset})}
    sort.Slice(out.SourceMembers,func(i,j int)bool{return out.SourceMembers[i].Name<out.SourceMembers[j].Name})
    return out,nil
}
func unquoteImport(raw string)(string,error){
    // Go import syntax accepts ordinary and raw string literals.
    return strconv.Unquote(raw)
}


func equalStrings(a,b []string)bool{
    if len(a)!=len(b){return false}
    for i,x:=range a{if x!=b[i]{return false}}
    return true
}
func equalMap(a,b map[string]string)bool{
    if len(a)!=len(b){return false}
    for k,v:=range a{if b[k]!=v{return false}}
    return true
}
func absolute(path string)bool{return filepath.IsAbs(path)&&filepath.Clean(path)==path}

func readSnapshot(raw []byte)(sourceSnapshot,error){
    var out sourceSnapshot
    scan:=json.NewDecoder(bytes.NewReader(raw))
    if err:=jsonValue(scan);err!=nil{return out,err}
    if _,err:=scan.Token();err!=io.EOF{return out,fmt.Errorf("trailing source snapshot data")}
    top,err:=exactKeys(raw,"schema","root","main","packages");if err!=nil{return out,err}
    var rows []json.RawMessage
    if err=json.Unmarshal(top["packages"],&rows);err!=nil||len(rows)==0{return out,fmt.Errorf("missing actual source snapshot owners")}
    for _,r:=range rows{
        keys,err:=exactKeys(r,"path","name","dir","module_path","module_version","module_sum","go_mod_sum","go_mod_sha256","go_version",
            "go_files","compiled_go_files","files","export_path","export_sha256","imports","import_map")
        if err!=nil{return out,err}
        var files []json.RawMessage
        if err=json.Unmarshal(keys["files"],&files);err!=nil||len(files)==0{return out,fmt.Errorf("missing actual source snapshot files")}
        for _,f:=range files{if _,err:=exactKeys(f,"name","role","physical","sha256","bytes");err!=nil{return out,err}}
    }
    d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err=d.Decode(&out);err!=nil{return out,err}
    if out.Schema!="go2rust-dependency-capsules/source-snapshot-v1"||
        !absolute(out.Root)||out.Main==""||len(out.Packages)!=len(rows){
        return out,fmt.Errorf("different actual native source snapshot profile")
    }
    return out,nil
}
func newStore(dir string)(*retainedStore,error){
    if err:=canonical(dir,true);err!=nil{return nil,err}
    entries,err:=os.ReadDir(dir);if err!=nil{return nil,err}
    store:=&retainedStore{dir:dir,physical:map[string]bool{},used:map[string]int{}}
    for _,entry:=range entries{
        name:=entry.Name()
        if !sha(name)||entry.IsDir(){return nil,fmt.Errorf("unexpected retained selected content path")}
        if err:=canonical(filepath.Join(dir,name),false);err!=nil{return nil,err}
        if store.physical[name]{return nil,fmt.Errorf("duplicate actual retained selected content")}
        store.physical[name]=true
    }
    if len(store.physical)==0{return nil,fmt.Errorf("missing actual retained selected content")}
    return store,nil
}
func(s *retainedStore)read(hash string,size int)([]byte,error){
    if s==nil||!sha(hash)||!s.physical[hash]{return nil,fmt.Errorf("missing actual retained physical source or export %s",hash)}
    raw,err:=pinned(filepath.Join(s.dir,hash),hash)
    if err!=nil{return nil,err}
    if size>=0&&len(raw)!=size||size<0&&len(raw)==0{return nil,fmt.Errorf("different selected physical content extent")}
    if old,ok:=s.used[hash];ok&&old!=len(raw){return nil,fmt.Errorf("changed retained selected content size")}
    s.used[hash]=len(raw)
    return raw,nil
}
func(s *retainedStore)revalidate()error{
    if s==nil||len(s.used)!=len(s.physical){return fmt.Errorf("different complete retained source/export content census")}
    current,err:=newStore(s.dir);if err!=nil{return err}
    if len(current.physical)!=len(s.physical){return fmt.Errorf("changed retained selected content roster")}
    for hash,size:=range s.used{
        if _,err:=current.read(hash,size);err!=nil{return err}
    }
    return nil
}

type originalBasis struct{modulePath,root,goModSHA,goVersion,stockSrc string}
func normalize(row *listRow,sp *snapshotPackage,basis *originalBasis,store *retainedStore)(map[string][]byte,[]string,error){
    fail:=func(msg string)(map[string][]byte,[]string,error){return nil,nil,fmt.Errorf("%s: %s",row.ImportPath,msg)}
    if row.ImportPath!=sp.Path||row.Name!=sp.Name||row.Dir!=sp.Dir||!absolute(row.Dir)||
        !relative(row.ImportPath)||!equalMap(row.ImportMap,sp.ImportMap){
        return fail("different actual selected source path/name/directory/import map")
    }
    if row.Standard{
        if row.Module!=nil||sp.ModulePath!=""||sp.ModuleVersion!=""||sp.ModuleSum!=""||
            sp.GoModSum!=""||sp.GoModSHA256!=""||sp.GoVersion!=runtime.Version(){
            return fail("different actual stock source module metadata")
        }
        suffix:=string(filepath.Separator)+filepath.FromSlash(row.ImportPath)
        if !strings.HasSuffix(row.Dir,suffix){return fail("different original stock source directory")}
        src:=strings.TrimSuffix(row.Dir,suffix)
        if !absolute(src)||filepath.Base(src)!="src"||basis.stockSrc!=""&&src!=basis.stockSrc{
            return fail("different actual stock source root")
        }
        basis.stockSrc=src
    }else{
        mod:=row.Module
        if mod==nil||mod.Replace!=nil||!absolute(mod.Dir)||!relative(mod.Path)||
            !version.IsValid("go"+mod.GoVersion)||!sha(sp.GoModSHA256)||
            (row.ImportPath!=mod.Path&&!strings.HasPrefix(row.ImportPath,mod.Path+"/"))||
            sp.ModulePath!=mod.Path||sp.ModuleVersion!=mod.Version||sp.ModuleSum!=mod.Sum||
            sp.GoModSum!=mod.GoModSum||sp.GoVersion!=mod.GoVersion{
            return fail("different actual selected module identity")
        }
        rem:=strings.TrimPrefix(strings.TrimPrefix(row.ImportPath,mod.Path),"/")
        if filepath.Join(mod.Dir,filepath.FromSlash(rem))!=row.Dir{
            return fail("different physical package directory in original selected module")
        }
        if mod.Main{
            if mod.Dir!=basis.root||mod.Path!=basis.modulePath||mod.Version!=""||mod.Sum!=""||mod.GoModSum!=""||
                sp.GoModSHA256!=basis.goModSHA||mod.GoVersion!=basis.goVersion{
                return fail("different original local module source identity")
            }
        }else if mod.Version==""||!strings.HasPrefix(mod.Sum,"h1:")||!strings.HasPrefix(mod.GoModSum,"h1:"){
            return fail("missing actual selected external module checksum metadata")
        }
    }
    selected,err:=names(row.Dir,row.GoFiles,false);if err!=nil{return nil,nil,err}
    compiled,err:=names(row.Dir,row.CompiledGoFiles,true);if err!=nil{return nil,nil,err}
    if len(selected)==0||!(sameSet(selected,compiled)||row.Standard&&row.ImportPath=="unsafe"&&len(compiled)==0)||
        !equalStrings(selected,sp.GoFiles)||!equalStrings(compiled,sp.CompiledGoFiles){
        return fail("different selected/compiled original Go source files")
    }
    roles:=[]struct{role string; names []string}{
        {"go",row.GoFiles},{"ignored_go",row.IgnoredGoFiles},{"assembly",row.SFiles},
        {"header",row.HFiles},{"c",row.CFiles},{"cxx",row.CXXFiles},{"objc",row.MFiles},
        {"fortran",row.FFiles},{"swig",row.SwigFiles},{"swigcxx",row.SwigCXXFiles},
        {"syso",row.SysoFiles},{"embed",row.EmbedFiles},{"ignored_other",row.IgnoredOtherFiles},
    }
    expected:=map[string]string{}
    ignoredTests:=[]string{}
    for _,group:=range roles{
        fields,err:=names(row.Dir,group.names,false);if err!=nil{return nil,nil,err}
        for _,n:=range fields{
            // Exact same original ordinary native snapshot role filter.
            // Do not parse or invent physical content for these test files.
            if group.role=="ignored_go"&&strings.HasSuffix(n,"_test.go"){
                ignoredTests=append(ignoredTests,n);continue
            }
            if expected[n]!=""{return fail("duplicate actual source file role")}
            expected[n]=group.role
        }
    }
    if len(expected)!=len(sp.Files){return fail("different actual physical file-role census")}
    raw:=map[string][]byte{}
    last:=""
    for _,file:=range sp.Files{
        if !relative(file.Name)||file.Name<=last||expected[file.Name]!=file.Role||
            file.Role==""||file.Physical!=filepath.Join(sp.Dir,filepath.FromSlash(file.Name))||
            file.Bytes<0||!sha(file.SHA256){
            return fail("different original physical source file/role")
        }
        last=file.Name
        data,err:=store.read(file.SHA256,file.Bytes);if err!=nil{return nil,nil,err}
        if file.Role=="go"{raw[file.Name]=data}
        delete(expected,file.Name)
    }
    if len(expected)!=0||len(raw)!=len(selected){return fail("incomplete actual selected source file inventory")}
    imports:=[]string{}
    seen:=map[string]bool{}
    for _,dep:=range row.Imports{
        if mapped:=row.ImportMap[dep];mapped!=""{dep=mapped}
        if dep==""||seen[dep]{return fail("duplicate actual selected direct dependency")}
        seen[dep]=true;imports=append(imports,dep)
    }
    if !equalStrings(imports,sp.Imports){return fail("different actual source import identity/order")}
    if sp.ExportPath!=row.Export{return fail("different actual selected export path")}
    if row.Standard&&row.ImportPath=="unsafe"{
        if row.Export!=""||sp.ExportSHA256!=""{return fail("different canonical unsafe pseudo-package archive")}
    }else{
        if !absolute(row.Export)||row.BuildID==""||!sha(sp.ExportSHA256){return fail("missing exact actual selected export archive")}
        if _,err:=store.read(sp.ExportSHA256,-1);err!=nil{return nil,nil,err}
    }
    return raw,ignoredTests,nil
}

// Main is not imported by an original Go package. Its real archive is
// separately hashed above; command source is independently checked instead
// of pretending the compiler's main archive is an imported dependency.
func checkedMain(row *listRow,sp *snapshotPackage,raw map[string][]byte,imp types.Importer)(*types.Package,error){
    fs:=token.NewFileSet()
    files:=[]*ast.File{}
    for _,name:=range sp.GoFiles{
        data,ok:=raw[name];if !ok{return nil,fmt.Errorf("missing captured original main source")}
        file,err:=parser.ParseFile(fs,filepath.Join(row.Dir,name),data,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err}
        files=append(files,file)
    }
    cfg:=types.Config{Importer:imp,Sizes:types.SizesFor("gc","amd64"),GoVersion:"go"+sp.GoVersion}
    if cfg.Sizes==nil||!version.IsValid(cfg.GoVersion){return nil,fmt.Errorf("invalid actual checked native main profile")}
    return cfg.Check(row.ImportPath,fs,files,nil)
}
func collect(goList,goListSHA,sourcePath,sourceSHA,contentDir string)(result,error){
    var out result
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        return out,fmt.Errorf("candidate inventory requires actual Go1.26.3 linux/amd64 toolchain")}
    rawList,err:=pinned(goList,goListSHA);if err!=nil{return out,err}
    rows,err:=readList(rawList);if err!=nil{return out,err}
    rawSource,err:=pinned(sourcePath,sourceSHA);if err!=nil{return out,err}
    snapshot,err:=readSnapshot(rawSource);if err!=nil{return out,err}
    if len(rows)!=len(snapshot.Packages){return out,fmt.Errorf("different actual selected native owner census")}
    store,err:=newStore(contentDir);if err!=nil{return out,err}
    index:=map[string]int{}
    basis:=originalBasis{root:snapshot.Root}
    rootCount:=0
    for j:=range rows{
        row,sp:=&rows[j],&snapshot.Packages[j]
        if row.ImportPath!=sp.Path{return out,fmt.Errorf("different actual selected owner order")}
        index[row.ImportPath]=j
        if !row.DepOnly{
            if row.ImportPath!=snapshot.Main||row.Name!="main"||!local(row)||row.Module.Dir!=snapshot.Root||
                row.DefaultGODEBUG!=""||!sha(sp.GoModSHA256){
                return out,fmt.Errorf("different actual original ordinary native command")
            }
            rootCount++
            basis.modulePath,basis.goModSHA,basis.goVersion=row.Module.Path,sp.GoModSHA256,row.Module.GoVersion
        }
    }
    if rootCount!=1{return out,fmt.Errorf("different actual native command root count")}
    raw:=map[string]map[string][]byte{}
    tests:=map[string][]string{}
    localCount,ignoredCount:=0,0
    for j:=range rows{
        row,sp:=&rows[j],&snapshot.Packages[j]
        content,ignored,err:=normalize(row,sp,&basis,store)
        if err!=nil{return out,err}
        raw[row.ImportPath],tests[row.ImportPath]=content,ignored
        if local(row){localCount++}
        ignoredCount+=len(ignored)
        for _,dep:=range sp.Imports{if _,ok:=index[dep];!ok{return out,fmt.Errorf("unowned selected source direct import")}}
        for _,dep:=range sp.ImportMap{if _,ok:=index[dep];!ok{return out,fmt.Errorf("unowned selected mapped import")}}
    }
    if localCount==0||localCount>=len(rows){return out,fmt.Errorf("different actual local and nonlocal owner census")}
    // The caller authenticates the original native source/profile/artifact.
    // Only these content-addressed actual exports are opened by the importer.
    // No package source is run and no Go list or dependency acquisition occurs.
    imp:=importer.ForCompiler(token.NewFileSet(),"gc",func(path string)(io.ReadCloser,error){
        j,ok:=index[path]
        if !ok||rows[j].ImportPath==snapshot.Main{return nil,fmt.Errorf("unowned actual selected dependency export %s",path)}
        ref:=snapshot.Packages[j]
        if ref.ExportSHA256==""{return nil,fmt.Errorf("missing actual selected dependency export %s",path)}
        content,err:=store.read(ref.ExportSHA256,-1);if err!=nil{return nil,err}
        return io.NopCloser(bytes.NewReader(content)),nil
    })
    if imp==nil{return out,fmt.Errorf("missing actual pinned archive importer")}
    out=result{Schema:"go2rust-dependency-capsules/native-selected-candidates-v1",
        Root:snapshot.Root,Main:snapshot.Main,GoVersion:runtime.Version(),
        GoListSHA256:goListSHA,SourceSnapshotSHA256:sourceSHA,PhysicalContentCount:len(store.physical),
        PackageCount:len(rows),LocalPackageCount:localCount,NonlocalPackageCount:len(rows)-localCount,
        IgnoredTestCount:ignoredCount,NoProviderGrant:true,SourceEffectAuthority:false,ProgramExecution:false,
        RustTranslation:false,Packages:[]candidate{}}
    for j:=range rows{
        row,sp:=&rows[j],&snapshot.Packages[j]
        var pkg *types.Package
        typeBasis:="independent_selected_export"
        if row.ImportPath==snapshot.Main{
            pkg,err=checkedMain(row,sp,raw[row.ImportPath],imp)
            typeBasis="checked_original_command_source"
        }else if row.Standard&&row.ImportPath=="unsafe"{
            pkg=types.Unsafe;typeBasis="canonical_unsafe_source_metadata"
        }else{
            pkg,err=imp.Import(row.ImportPath)
        }
        if err!=nil{return out,fmt.Errorf("selected source/archive member census %s: %w",row.ImportPath,err)}
        item,err:=inventory(row,sp,raw[row.ImportPath],pkg,typeBasis,tests[row.ImportPath])
        if err!=nil{return out,fmt.Errorf("selected source member/effect candidates %s: %w",row.ImportPath,err)}
        out.Packages=append(out.Packages,item)
    }
    if err=store.revalidate();err!=nil{return out,err}
    if _,err=pinned(goList,goListSHA);err!=nil{return out,err}
    if _,err=pinned(sourcePath,sourceSHA);err!=nil{return out,err}
    return out,nil
}

func main(){
    goList:=flag.String("go-list","","actual retained native raw go-list JSON")
    goListSHA:=flag.String("go-list-sha256","","actual retained native raw go-list SHA256")
    source:=flag.String("source","","actual retained native source snapshot JSON")
    sourceSHA:=flag.String("source-sha256","","actual retained native source snapshot SHA256")
    content:=flag.String("content-dir","","actual retained native-selected-content directory")
    flag.Parse()
    if flag.NArg()!=0{fmt.Fprintln(os.Stderr,"unexpected candidate inventory arguments");os.Exit(2)}
    out,err:=collect(*goList,*goListSHA,*source,*sourceSHA,*content)
    if err!=nil{
        _=json.NewEncoder(os.Stderr).Encode(map[string]any{"schema":"go2rust-dependency-capsules/native-selected-candidates-stop/v1","reason":err.Error(),"source_effect_authority":false})
        os.Exit(1)
    }
    d:=json.NewEncoder(os.Stdout);d.SetIndent("","  ");d.SetEscapeHTML(false)
    if err=d.Encode(out);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
