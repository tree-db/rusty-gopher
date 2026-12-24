// collect-typed-ir-capsule-rows is an independent, read-only inventory
// of the actual selected source/export metadata. It neither executes
// dependency source nor chooses supported operations, startup phases,
// effect dispositions, native task absence, or an import provider.
// Its stdout is a candidate record, NOT a dependency capsule manifest.
package main

import (
    "bytes"
    "archive/zip"
    "crypto/sha1"
    "crypto/sha256"
    "encoding/base64"
    "encoding/hex"
    "encoding/json"
    "flag"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "io"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "sort"
    "strings"
    "strconv"
)

type module struct {
    Path, Version, Sum, GoModSum, GoVersion, Dir string
    Main bool
    Replace *module
}
type listRow struct {
    ImportPath, Name, Dir, Export, BuildID string
    Standard, Goroot, DepOnly, Incomplete bool
    ForTest string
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
}
type result struct {
    Schema string `json:"schema"`
    GoVersion string `json:"go_version"`
    OriginalCommit string `json:"original_commit"`
    OriginalTree string `json:"original_tree"`
    Root string `json:"root"`
    Library string `json:"library"`
    GoListSHA256 string `json:"go_list_sha256"`
    SelectionReceiptSHA256 string `json:"selection_receipt_sha256"`
    RootGoModSHA256 string `json:"root_go_mod_sha256"`
    RootGoSumSHA256 string `json:"root_go_sum_sha256"`
    Packages []candidate `json:"packages"`
}
type physicalRef struct {
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
}
type originalRef struct {
    physicalRef
    Git string `json:"git"`
}
type libraryFile struct {
    physicalRef
    Role string `json:"role"`
    Relative string `json:"relative"`
    Git string `json:"git,omitempty"`
}
type libraryPackage struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Dir string `json:"dir"`
    Imports []string `json:"imports"`
    ImportMap map[string]string `json:"import_map"`
    Files []libraryFile `json:"files"`
    GoFiles []string `json:"go_files"`
    CompiledGoFiles []string `json:"compiled_go_files"`
    BuildID string `json:"build_id"`
    Export *physicalRef `json:"export"`
}
type extracted struct {
    Bytes int `json:"bytes"`
    SHA256 string `json:"sha256"`
}
type libraryModule struct {
    Path string `json:"path"`
    Version string `json:"version"`
    Sum string `json:"sum"`
    GoModSum string `json:"go_mod_sum"`
    Root string `json:"root"`
    Archive physicalRef `json:"archive"`
    Mod physicalRef `json:"mod"`
    Info physicalRef `json:"info"`
    Ziphash physicalRef `json:"ziphash"`
    Extracted map[string]extracted `json:"extracted"`
}
type libraryInventory struct {
    Packages []libraryPackage `json:"packages"`
    Modules []libraryModule `json:"modules"`
}
type librarySelection struct {
    Schema string `json:"schema"`
    OriginalCommit string `json:"original_commit"`
    OriginalTree string `json:"original_tree"`
    OriginalFiles []originalRef `json:"original_files"`
    Go physicalRef `json:"go"`
    EffectiveProfile map[string]string `json:"effective_profile"`
    RawGoList physicalRef `json:"raw_go_list"`
    Inventory libraryInventory `json:"inventory"`
    RetainedContent []physicalRef `json:"retained_content"`
    KnownSourcePrerequisites physicalRef `json:"known_source_prerequisites"`
    NativeReaderSourceSelection bool `json:"native_reader_source_selection"`
    ProgramExecution bool `json:"program_execution"`
    RustTranslation bool `json:"rust_translation"`
    StartupEffectAuthority bool `json:"startup_effect_authority"`
}
type retainedStore struct {
    root string
    bySHA map[string]physicalRef
    used map[string]bool
}
const (
    originalCommit="2981ed978647a4c197912596e2581eec663cd9fd"
    originalTree="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
    rootModSHA="679b967af91fa4bd4ddcbe4da953fb069c840d9d1abc07e39c4bdfaa13154bdd"
    rootSumSHA="ca4e8b410ea126783110158097733d1343d66c62de721501074d60849cdf1a35"
    pageLibrary="treedb.dev/engine/page"
)
var modulePins=map[string][3]string{
    "github.com/tree-db/go-crc32-asm":{"v0.1.0","h1:E5SDZL6X4kDosvo+zV4kLtnxV6+Uc0j47wbcfWj/1pk=","h1:EpR2vvQOWOcIJAr5BhzfP6mFNkcoFwf5nE2vAKf/CQY="},
    "golang.org/x/sys":{"v0.48.0","h1:bbX/i/6MgT9BVLM9RT1thmxL04yeTAhbEz4SyadbXoo=","h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og="},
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
        if row.ImportPath==""||row.Name==""||row.Dir==""||row.ForTest!=""||row.Incomplete||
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
func inventory(row *listRow,sp *snapshotPackage,raw map[string][]byte,pkg *types.Package)(candidate,error){
    out:=candidate{Path:row.ImportPath,Name:row.Name,Standard:row.Standard,Files:[]pin{},
        ExportPath:sp.ExportPath,ExportSHA256:sp.ExportSHA256,Imports:append([]string{},sp.Imports...),
        Members:[]member{},LocalEffects:[]effect{},Blockers:[]effect{}}
    if pkg==nil||pkg.Path()!=row.ImportPath||pkg.Name()!=row.Name||!pkg.Complete(){return out,fmt.Errorf("different complete actual export package identity")}
    if row.Module!=nil{
        out.Module=&moduleCandidate{sp.ModulePath,sp.ModuleVersion,sp.ModuleSum,sp.GoModSum,sp.GoModSHA256,sp.GoVersion}
    }
    physical:=map[string]snapshotFile{}
    for _,file:=range sp.Files{
        out.Files=append(out.Files,pin{file.Name,file.Role,file.SHA256});physical[file.Name]=file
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
    return out,nil
}
func unquoteImport(raw string)(string,error){
    // Go import syntax accepts ordinary and raw string literals.
    return strconv.Unquote(raw)
}


func readSelection(raw []byte)(librarySelection,error){
    var out librarySelection
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=jsonValue(d);err!=nil{return out,err}
    if _,err:=d.Token();err!=io.EOF{return out,fmt.Errorf("trailing source selection evidence")}
    if _,err:=exactKeys(raw,"schema","original_commit","original_tree","original_files","go","effective_profile","raw_go_list","inventory","retained_content","known_source_prerequisites","native_reader_source_selection","program_execution","rust_translation","startup_effect_authority");err!=nil{return out,err}
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err:=d.Decode(&out);err!=nil{return out,err}
    if out.Schema!="treedb-page-library-selection-only/result-v1"||
        out.OriginalCommit!=originalCommit||out.OriginalTree!=originalTree||out.NativeReaderSourceSelection||
        out.ProgramExecution||out.RustTranslation||out.StartupEffectAuthority||
        len(out.Inventory.Packages)==0||len(out.RetainedContent)==0{return out,fmt.Errorf("different actual original library source-only selection receipt")}
    for key,want:=range map[string]string{
        "GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0",
        "GOENV":"","GOWORK":"off","GOTOOLCHAIN":"local","GOCACHEPROG":"",
        "GOEXPERIMENT":"","GOFLAGS":"","GOFIPS140":"off","GODEBUG":"",
        "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"",
    }{if got,ok:=out.EffectiveProfile[key];!ok||got!=want{return out,fmt.Errorf("different measured cache-only source selection profile: %s",key)}}
    for _,key:=range []string{"GOROOT","GOCACHE","GOMODCACHE"}{
        v:=out.EffectiveProfile[key];if !filepath.IsAbs(v)||filepath.Clean(v)!=v{return out,fmt.Errorf("different measured selection root %s",key)}
    }
    if out.Go.Path!=filepath.Join(out.EffectiveProfile["GOROOT"],"bin/go")||!sha(out.Go.SHA256)||out.Go.Bytes<=0||
        !filepath.IsAbs(out.RawGoList.Path)||filepath.Clean(out.RawGoList.Path)!=out.RawGoList.Path||filepath.Base(out.RawGoList.Path)!="go-list-page.stdout"||
        out.KnownSourcePrerequisites.Path!=filepath.Join(filepath.Dir(out.RawGoList.Path),"known-source-prerequisites.json")||
        !sha(out.KnownSourcePrerequisites.SHA256)||out.KnownSourcePrerequisites.Bytes<=0{
        return out,fmt.Errorf("different original measured toolchain/selection evidence record")
    }
    originals:=map[string]originalRef{}
    for _,file:=range out.OriginalFiles{
        if !relative(file.Path)||file.Bytes<0||!sha(file.SHA256)||len(file.Git)!=40||originals[file.Path].Path!=""{return out,fmt.Errorf("different original tracked file proof roster")}
        originals[file.Path]=file
    }
    for _,want:=range []originalRef{
        {physicalRef{Path:"go.mod",Bytes:1613,SHA256:rootModSHA},"01d10380cb96f256d108836a4a5dce102752068d"},
        {physicalRef{Path:"go.sum",Bytes:10487,SHA256:rootSumSHA},"fe7fef4db2959524b6e3cd89c721a31c540924ea"},
    }{if originals[want.Path]!=want{return out,fmt.Errorf("different exact original module file receipt")}}
    return out,nil
}
func newRetained(root string,rows []physicalRef)(*retainedStore,error){
    if err:=canonical(root,true);err!=nil{return nil,err}
    s:=&retainedStore{root:root,bySHA:map[string]physicalRef{},used:map[string]bool{}}
    previous:=""
    for _,ref:=range rows{
        if !sha(ref.SHA256)||ref.SHA256<=previous||ref.Bytes<0||ref.Path!="selected-content/"+ref.SHA256{return nil,fmt.Errorf("different actual retained content census")}
        file:=filepath.Join(root,filepath.FromSlash(ref.Path));if !inside(root,file){return nil,fmt.Errorf("different actual retained content location")}
        raw,err:=pinned(file,ref.SHA256);if err!=nil{return nil,err}
        if len(raw)!=ref.Bytes{return nil,fmt.Errorf("different actual retained content size")}
        s.bySHA[ref.SHA256]=ref;previous=ref.SHA256
    }
    return s,nil
}
func(s *retainedStore) read(ref physicalRef)([]byte,error){
    if s==nil||!sha(ref.SHA256)||ref.Bytes<0||!filepath.IsAbs(ref.Path)||filepath.Clean(ref.Path)!=ref.Path{return nil,fmt.Errorf("different actual original physical content reference")}
    held,ok:=s.bySHA[ref.SHA256]
    if !ok||held.Bytes!=ref.Bytes{return nil,fmt.Errorf("missing actual retained content")}
    file:=filepath.Join(s.root,filepath.FromSlash(held.Path))
    raw,err:=pinned(file,ref.SHA256);if err!=nil{return nil,err}
    if len(raw)!=ref.Bytes{return nil,fmt.Errorf("different actual retained source size")}
    s.used[ref.SHA256]=true
    return raw,nil
}
func hash1(entries map[string]string)string{
    names:=make([]string,0,len(entries));for name:=range entries{names=append(names,name)};sort.Strings(names)
    h:=sha256.New()
    for _,name:=range names{fmt.Fprintf(h,"%s  %s\n",entries[name],name)}
    return "h1:"+base64.StdEncoding.EncodeToString(h.Sum(nil))
}
func checkModule(mod *libraryModule,store *retainedStore,cache string)error{
    pins,ok:=modulePins[mod.Path]
    if !ok||mod.Version!=pins[0]||mod.Sum!=pins[1]||mod.GoModSum!=pins[2]||
        mod.Root!=filepath.Join(cache,filepath.FromSlash(mod.Path+"@"+mod.Version))||!inside(cache,mod.Root){
        return fmt.Errorf("different original pinned external module cache source")
    }
    prefix:=filepath.Join(cache,"cache","download",filepath.FromSlash(mod.Path),"@v",mod.Version)
    if mod.Archive.Path!=prefix+".zip"||mod.Mod.Path!=prefix+".mod"||mod.Info.Path!=prefix+".info"||mod.Ziphash.Path!=prefix+".ziphash"{return fmt.Errorf("different actual selected module cache artifact paths")}
    raw,err:=store.read(mod.Archive);if err!=nil{return err}
    if len(raw)==0||len(raw)>64*1024*1024{return fmt.Errorf("different retained module archive bound")}
    goMod,err:=store.read(mod.Mod);if err!=nil{return err}
    info,err:=store.read(mod.Info);if err!=nil{return err}
    ziphash,err:=store.read(mod.Ziphash);if err!=nil{return err}
    if hash1(map[string]string{"go.mod":digest(goMod)})!=mod.GoModSum||strings.TrimSpace(string(ziphash))!=mod.Sum{return fmt.Errorf("different actual pinned module hash1")}
    var infoRow struct{Version,Time string}
    if err=json.Unmarshal(info,&infoRow);err!=nil||infoRow.Version!=mod.Version||infoRow.Time==""{return fmt.Errorf("different actual selected module version metadata")}
    archive,err:=zip.NewReader(bytes.NewReader(raw),int64(len(raw)));if err!=nil{return err}
    entries:=map[string]string{};files:=map[string]extracted{}
    zipPrefix:=mod.Path+"@"+mod.Version+"/"
    total:=uint64(0)
    for _,file:=range archive.File{
        if !strings.HasPrefix(file.Name,zipPrefix)||entries[file.Name]!=""{return fmt.Errorf("different or duplicate actual ZIP member")}
        name:=strings.TrimPrefix(file.Name,zipPrefix)
        isDir:=file.FileInfo().IsDir()
        if isDir{
            if name!=""&&!relative(strings.TrimSuffix(name,"/")){return fmt.Errorf("different actual ZIP directory")}
        }else if !relative(name)||!file.Mode().IsRegular(){return fmt.Errorf("nonregular actual ZIP member")}
        if file.UncompressedSize64>256*1024*1024-total{return fmt.Errorf("actual ZIP expansion exceeds fixed custody bound")}
        total+=file.UncompressedSize64
        reader,err:=file.Open();if err!=nil{return err}
        content,err:=io.ReadAll(io.LimitReader(reader,int64(file.UncompressedSize64)+1))
        closeErr:=reader.Close()
        if err!=nil{return err};if closeErr!=nil{return closeErr}
        if uint64(len(content))!=file.UncompressedSize64||(isDir&&len(content)!=0){return fmt.Errorf("different actual ZIP entry size")}
        entries[file.Name]=digest(content)
        if !isDir{files[name]=extracted{len(content),digest(content)}}
    }
    if hash1(entries)!=mod.Sum||files["go.mod"].SHA256!=digest(goMod)||!reflect.DeepEqual(files,mod.Extracted){return fmt.Errorf("different original module content/extracted inventory")}
    return nil
}
func originalBlob(raw []byte)string{
    h:=sha1.New();fmt.Fprintf(h,"blob %d\x00",len(raw));h.Write(raw);return fmt.Sprintf("%x",h.Sum(nil))
}
func normalizeLibrary(row *listRow,observed *libraryPackage,selection *librarySelection,root string,modules map[string]*libraryModule,store *retainedStore)(snapshotPackage,map[string][]byte,error){
    sp:=snapshotPackage{Path:row.ImportPath,Name:row.Name,Dir:row.Dir,GoFiles:[]string{},CompiledGoFiles:[]string{},Files:[]snapshotFile{},
        Imports:[]string{},ImportMap:map[string]string{},GoVersion:"go1.26.3"}
    if row.ImportPath!=observed.Path||row.Name!=observed.Name||row.Dir!=observed.Dir||
        !filepath.IsAbs(row.Dir)||filepath.Clean(row.Dir)!=row.Dir{return sp,nil,fmt.Errorf("different actual selected library package owner")}
    goroot,gocache,cache:=selection.EffectiveProfile["GOROOT"],selection.EffectiveProfile["GOCACHE"],selection.EffectiveProfile["GOMODCACHE"]
    var mod *libraryModule
    if row.Standard{
        if !row.Goroot||row.Module!=nil||row.Dir!=filepath.Join(goroot,"src",filepath.FromSlash(row.ImportPath)){return sp,nil,fmt.Errorf("different actual standard library source")}
    }else{
        m:=row.Module
        if m==nil||m.Replace!=nil||row.Goroot||m.Path==""||(row.ImportPath!=m.Path&&!strings.HasPrefix(row.ImportPath,m.Path+"/")){return sp,nil,fmt.Errorf("different actual original module identity")}
        rel:=strings.TrimPrefix(strings.TrimPrefix(row.ImportPath,m.Path),"/")
        if row.Dir!=filepath.Join(m.Dir,filepath.FromSlash(rel)){return sp,nil,fmt.Errorf("different actual module package directory")}
        sp.ModulePath,sp.ModuleVersion,sp.ModuleSum,sp.GoModSum,sp.GoVersion=m.Path,m.Version,m.Sum,m.GoModSum,m.GoVersion
        if local(row){
            if m.Path!="treedb.dev"||m.Dir!=root||!inside(root,row.Dir){return sp,nil,fmt.Errorf("different measured original local module directory")}
            sp.GoModSHA256=rootModSHA
        }else{
            mod=modules[m.Path]
            if mod==nil||mod.Version!=m.Version||mod.Sum!=m.Sum||mod.GoModSum!=m.GoModSum||mod.Root!=m.Dir||!inside(cache,m.Dir){return sp,nil,fmt.Errorf("different actual selected module/cache evidence")}
            sp.GoModSHA256=mod.Mod.SHA256
        }
    }
    for raw,path:=range row.ImportMap{sp.ImportMap[raw]=path}
    seen:=map[string]bool{}
    for _,raw:=range row.Imports{
        path:=raw;if mapped:=row.ImportMap[raw];mapped!=""{path=mapped}
        if path==""||seen[path]{return sp,nil,fmt.Errorf("duplicate actual selected direct dependency")}
        seen[path]=true;sp.Imports=append(sp.Imports,path)
    }
    if !reflect.DeepEqual(sp.ImportMap,observed.ImportMap)||!reflect.DeepEqual(sp.Imports,observed.Imports)||
        !reflect.DeepEqual(append([]string{},row.GoFiles...),observed.GoFiles)||
        !reflect.DeepEqual(append([]string{},row.CompiledGoFiles...),observed.CompiledGoFiles){return sp,nil,fmt.Errorf("different actual selected file/import metadata")}
    var err error
    sp.GoFiles,err=names(row.Dir,row.GoFiles,false);if err!=nil{return sp,nil,err}
    sp.CompiledGoFiles,err=names(row.Dir,row.CompiledGoFiles,true);if err!=nil{return sp,nil,err}
    if len(sp.GoFiles)==0||(!(row.Standard&&row.ImportPath=="unsafe"&&len(sp.CompiledGoFiles)==0)&&!sameSet(sp.GoFiles,sp.CompiledGoFiles)){
        return sp,nil,fmt.Errorf("different actual selected/compiled source set")
    }
    for _,name:=range append(append([]string{},sp.GoFiles...),sp.CompiledGoFiles...){
        if filepath.Base(name)!=name||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go"){return sp,nil,fmt.Errorf("different actual ordinary selected Go source")}
    }
    // The selection-only evidence intentionally retains distinct raw
    // go and compiled_go observations of the same Go source. Final B
    // candidate files normalize to one physical selected role only.
    wanted:=map[[2]string]string{}
    for _,group:=range []struct{role string;names []string}{
        {"go",row.GoFiles},{"compiled_go",row.CompiledGoFiles},{"ignored_go",row.IgnoredGoFiles},
        {"assembly",row.SFiles},{"header",row.HFiles},{"c",row.CFiles},{"cxx",row.CXXFiles},{"objc",row.MFiles},{"fortran",row.FFiles},
        {"swig",row.SwigFiles},{"swig_cxx",row.SwigCXXFiles},{"object",row.SysoFiles},{"embed",row.EmbedFiles},{"ignored_other",row.IgnoredOtherFiles},
    }{
        for _,name:=range group.names{
            // All source names are relative; compiled Go alone may
            // carry the exact original absolute package filename.
            n,err:=physicalName(row.Dir,name,group.role=="compiled_go");if err!=nil{return sp,nil,err}
            path:=filepath.Join(row.Dir,filepath.FromSlash(n))
            key:=[2]string{group.role,path}
            if wanted[key]!=""||!inside(row.Dir,path){return sp,nil,fmt.Errorf("different measured physical file group")}
            wanted[key]=n
        }
    }
    if len(wanted)!=len(observed.Files){return sp,nil,fmt.Errorf("different complete actual physical selected file observation census")}
    rawByName:=map[string][]byte{}
    actual:=map[string]snapshotFile{}
    originalByPath:=map[string]originalRef{}
    for _,f:=range selection.OriginalFiles{originalByPath[f.Path]=f}
    // Pre-read all actual file observations, including ignored tests
    // and duplicate compiled observations, before selecting candidates.
    for _,file:=range observed.Files{
        key:=[2]string{file.Role,file.Path}
        name:=wanted[key]
        if name==""||file.Relative!=name{return sp,nil,fmt.Errorf("different actual selected file role/path")}
        delete(wanted,key)
        content,err:=store.read(file.physicalRef);if err!=nil{return sp,nil,err}
        if local(row){
            rel,err:=filepath.Rel(root,file.Path)
            if err!=nil||!relative(filepath.ToSlash(rel))||file.Git==""||originalBlob(content)!=file.Git{return sp,nil,fmt.Errorf("different actual original local source blob")}
            if important,ok:=originalByPath[filepath.ToSlash(rel)];ok&&(important.Git!=file.Git||important.SHA256!=file.SHA256||important.Bytes!=file.Bytes){
                return sp,nil,fmt.Errorf("different actual pinned original source file")}
        }else if mod!=nil{
            rel,err:=filepath.Rel(mod.Root,file.Path)
            if err!=nil||mod.Extracted[filepath.ToSlash(rel)]!=(extracted{file.Bytes,file.SHA256}){return sp,nil,fmt.Errorf("different retained selected source from authenticated module archive")}
        }else if file.Git!=""{return sp,nil,fmt.Errorf("unexpected stock source Git object")}
        if prior,ok:=rawByName[name];ok&&!bytes.Equal(prior,content){return sp,nil,fmt.Errorf("different raw actual selected/compiled content")}
        rawByName[name]=content
        if file.Role=="compiled_go"||(file.Role=="ignored_go"&&strings.HasSuffix(name,"_test.go")){continue}
        role:=file.Role
        if role=="swig_cxx"{role="swigcxx"}else if role=="object"{role="syso"}
        if _,exists:=actual[name];exists{return sp,nil,fmt.Errorf("different actual final physical selected role")}
        actual[name]=snapshotFile{name,role,file.Path,file.SHA256,file.Bytes}
    }
    if len(wanted)!=0{return sp,nil,fmt.Errorf("missing actual physical selected file observation")}
    for _,name:=range sp.GoFiles{if actual[name].Role!="go"{return sp,nil,fmt.Errorf("missing actual selected production file")}}
    ordered:=make([]string,0,len(actual));for name:=range actual{ordered=append(ordered,name)};sort.Strings(ordered)
    for _,name:=range ordered{sp.Files=append(sp.Files,actual[name])}
    if row.Standard&&row.ImportPath=="unsafe"{
        if row.Export!=""||observed.Export!=nil{return sp,nil,fmt.Errorf("different actual unsafe pseudo-package export")}
    }else{
        if row.Export==""||row.BuildID==""||row.BuildID!=observed.BuildID||observed.Export==nil||
            observed.Export.Path!=row.Export||!inside(gocache,row.Export){return sp,nil,fmt.Errorf("different actual selected archive/build identity")}
        if _,err:=store.read(*observed.Export);err!=nil{return sp,nil,err}
        sp.ExportPath,sp.ExportSHA256=row.Export,observed.Export.SHA256
    }
    return sp,rawByName,nil
}

func collect(goList,goListSHA,selectionPath,selectionSHA,selectionDir string)(result,error){
    var out result
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{return out,fmt.Errorf("inventory requires pinned Go1.26.3 linux/amd64 toolchain")}
    if err:=canonical(selectionDir,true);err!=nil{return out,err}
    if goList!=filepath.Join(selectionDir,"go-list-page.stdout")||
        selectionPath!=filepath.Join(selectionDir,"PAGE-LIBRARY-SELECTION-ONLY.json"){return out,fmt.Errorf("different actual retained selection evidence file identities")}
    rawList,err:=pinned(goList,goListSHA);if err!=nil{return out,err}
    rows,err:=readList(rawList);if err!=nil{return out,err}
    rawSelection,err:=pinned(selectionPath,selectionSHA);if err!=nil{return out,err}
    selection,err:=readSelection(rawSelection);if err!=nil{return out,err}
    if len(rows)!=len(selection.Inventory.Packages)||selection.RawGoList.SHA256!=goListSHA||selection.RawGoList.Bytes!=len(rawList){
        return out,fmt.Errorf("different actual measured selected library package stream")
    }
    known,err:=pinned(filepath.Join(selectionDir,"known-source-prerequisites.json"),selection.KnownSourcePrerequisites.SHA256);if err!=nil{return out,err}
    if len(known)!=selection.KnownSourcePrerequisites.Bytes{return out,fmt.Errorf("different actual prerequisite receipt size")}
    status,err:=regular(filepath.Join(selectionDir,"go-list-page.status.json"));if err!=nil{return out,err}
    obj,err:=exactKeys(status,"exit");if err!=nil{return out,err}
    if !bytes.Equal(bytes.TrimSpace(obj["exit"]),[]byte("0")){return out,fmt.Errorf("actual selected library metadata did not complete successfully")}
    stderr,err:=regular(filepath.Join(selectionDir,"go-list-page.stderr"));if err!=nil{return out,err}
    if len(stderr)!=0{return out,fmt.Errorf("actual selected library metadata produced unexpected stderr")}
    store,err:=newRetained(selectionDir,selection.RetainedContent);if err!=nil{return out,err}
    modules:=map[string]*libraryModule{}
    for j:=range selection.Inventory.Modules{
        mod:=&selection.Inventory.Modules[j]
        if modules[mod.Path]!=nil{return out,fmt.Errorf("duplicate actual selected external module")}
        if err:=checkModule(mod,store,selection.EffectiveProfile["GOMODCACHE"]);err!=nil{return out,err}
        modules[mod.Path]=mod
    }
    if modules["github.com/tree-db/go-crc32-asm"]==nil{return out,fmt.Errorf("missing actual selected original external CRC module")}
    root:="";rootCount:=0
    byPath:=map[string]*listRow{}
    for j:=range rows{
        row:=&rows[j];byPath[row.ImportPath]=row
        if !row.DepOnly{
            if row.ImportPath!=pageLibrary||row.Name!="page"||!local(row)||row.Module.Path!="treedb.dev"{return out,fmt.Errorf("different actual original library root")}
            root=row.Module.Dir;rootCount++
        }
    }
    if rootCount!=1||!filepath.IsAbs(root)||filepath.Clean(root)!=root{return out,fmt.Errorf("different actual original library source root")}
    out=result{Schema:"go2rust-dependency-capsules/library-selected-candidates-v1",GoVersion:runtime.Version(),
        OriginalCommit:selection.OriginalCommit,OriginalTree:selection.OriginalTree,Root:root,Library:pageLibrary,
        GoListSHA256:goListSHA,SelectionReceiptSHA256:selectionSHA,RootGoModSHA256:rootModSHA,RootGoSumSHA256:rootSumSHA,Packages:[]candidate{}}
    normalized:=make([]snapshotPackage,len(rows));raw:=map[string]map[string][]byte{}
    usedModules:=map[string]bool{}
    for j:=range rows{
        row:=&rows[j]
        sp,content,err:=normalizeLibrary(row,&selection.Inventory.Packages[j],&selection,root,modules,store)
        if err!=nil{return out,fmt.Errorf("%s: %w",row.ImportPath,err)}
        normalized[j]=sp;raw[row.ImportPath]=content
        if !row.Standard&&!local(row){usedModules[row.Module.Path]=true}
        for _,dep:=range sp.Imports{if byPath[dep]==nil{return out,fmt.Errorf("unresolved actual selected direct source import")}}
    }
    if len(usedModules)!=len(modules){return out,fmt.Errorf("different actual selected external module census")}
    // Import only retained verified actual archive bytes from this
    // measured selection. Original runner paths are custody metadata,
    // not paths opened on this machine. No dependency source executes.
    index:=map[string]int{};for j:=range rows{index[rows[j].ImportPath]=j}
    imp:=importer.ForCompiler(token.NewFileSet(),"gc",func(path string)(io.ReadCloser,error){
        j,ok:=index[path];if !ok{return nil,fmt.Errorf("unowned actual selected export %s",path)}
        ref:=selection.Inventory.Packages[j].Export
        if ref==nil{return nil,fmt.Errorf("missing actual retained selected export %s",path)}
        content,err:=store.read(*ref);if err!=nil{return nil,err}
        return io.NopCloser(bytes.NewReader(content)),nil
    })
    if imp==nil{return out,fmt.Errorf("missing pinned export-data importer")}
    for j:=range rows{
        row,sp:=&rows[j],&normalized[j]
        if local(row){continue}
        var pkg *types.Package
        if row.Standard&&row.ImportPath=="unsafe"{pkg=types.Unsafe}else{
            pkg,err=imp.Import(row.ImportPath);if err!=nil{return out,fmt.Errorf("selected export %s: %w",row.ImportPath,err)}
        }
        item,err:=inventory(row,sp,raw[row.ImportPath],pkg);if err!=nil{return out,fmt.Errorf("selected source inventory %s: %w",row.ImportPath,err)}
        out.Packages=append(out.Packages,item)
    }
    if len(store.used)!=len(store.bySHA){return out,fmt.Errorf("different complete actual retained source/export/archive content census")}
    if _,err=pinned(goList,goListSHA);err!=nil{return out,err}
    if _,err=pinned(selectionPath,selectionSHA);err!=nil{return out,err}
    // Re-authenticate all original source/archive observations, not
    // only the selected AST bytes used for exported member candidates.
    for sha,ref:=range store.bySHA{
        content,err:=pinned(filepath.Join(selectionDir,filepath.FromSlash(ref.Path)),sha);if err!=nil{return out,err}
        if len(content)!=ref.Bytes{return out,fmt.Errorf("changed actual retained source content")}
    }
    return out,nil
}
func main(){
    goList:=flag.String("go-list","","actual retained raw go-list JSON")
    goListSHA:=flag.String("go-list-sha256","","actual retained raw go-list digest")
    selected:=flag.String("selection","","actual retained page library selection-only receipt")
    selectionSHA:=flag.String("selection-sha256","","actual source selection receipt digest")
    dir:=flag.String("selection-dir","","actual local selection artifact directory containing selected-content")
    flag.Parse()
    if flag.NArg()!=0{fmt.Fprintln(os.Stderr,"unexpected inventory arguments");os.Exit(2)}
    out,err:=collect(*goList,*goListSHA,*selected,*selectionSHA,*dir)
    if err!=nil{
        _=json.NewEncoder(os.Stderr).Encode(map[string]any{"schema":"go2rust-dependency-capsules/library-selected-candidates-stop/v1","reason":err.Error(),"source_effect_authority":false})
        os.Exit(1)
    }
    d:=json.NewEncoder(os.Stdout);d.SetIndent("","  ");d.SetEscapeHTML(false)
    if err=d.Encode(out);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
