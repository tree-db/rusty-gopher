package compiler

// Reusable exact-source startup receipts for pure, selected stock Go
// packages. A semantic provider must already own the actual operations.
// This checks which stock source that provider replaces; it grants no
// package-wide callable or transitive startup authority.

import (
    "crypto/sha256"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
)

type typedIRSelectedListPackage struct {
    GoPackage
    CompiledGoFiles []string
    Deps []string // actual complete Go-list dependency closure, including linker roots for main
}

type typedIRStockInventorySpec struct {
    path, name string
    // Complete regular non-test Go file inventory in this package
    // directory, including any pinned non-selected Go alternatives.
    sources map[string]string
    // Exact selected pure Go source set for the admitted normal profile.
    selected []string
}
type typedIRStockInventoryReceipt struct {
    profile *typedIRStockProfile
    path,root,dir string
    goOrder,compiledOrder,ignoredOrder string
    commentAssemblyOrder,commentAssemblyPins string
}

func typedIRStockInventoryName(name string)bool{
    return name!=""&&name==filepath.Base(name)&&!filepath.IsAbs(name)&&
        strings.HasSuffix(name,".go")&&!strings.HasSuffix(name,"_test.go")&&
        !strings.ContainsAny(name,"/\\\r\n\x00")
}

// go list's ordinary GoFiles are package-relative. Its actual
// CompiledGoFiles field is separately requested from the same driver;
// only a canonical physical sibling is accepted if it reports an
// absolute filename. Generated/cache locations are not pure stock
// source authority and are outside this bounded receipt.
func typedIRStockInventoryNames(dir string,names []string,compiled bool)([]string,error){
    out:=make([]string,0,len(names));seen:=map[string]bool{}
    for _,raw:=range names{
        name:=raw
        if filepath.IsAbs(raw){
            if !compiled||filepath.Clean(raw)!=raw||filepath.Dir(raw)!=dir{
                return nil,fmt.Errorf("stock source inventory has a noncanonical compiled file")
            }
            name=filepath.Base(raw)
        }
        if !typedIRStockInventoryName(name)||seen[name]{
            return nil,fmt.Errorf("stock source inventory has an invalid or duplicate Go file")
        }
        seen[name]=true;out=append(out,name)
    }
    return out,nil
}
func typedIRStockInventorySameSet(a,b []string)bool{
    if len(a)!=len(b){return false}
    seen:=make(map[string]bool,len(a))
    for _,name:=range a{if seen[name]{return false};seen[name]=true}
    for _,name:=range b{if !seen[name]{return false};delete(seen,name)}
    return len(seen)==0
}

// This opt-in inventory class covers only selected physical assembly
// members whose entire authenticated bytes are blank lines or ordinary
// line comments. It is not assembly/linkage, a bodyless function
// implementation, or any callable authority. Other stock callers remain
// strictly Go-only; unsupported comment syntax also fails closed.
func typedIRStockCommentOnlyAssembly(raw []byte)bool{
    if len(raw)==0||len(raw)>64*1024{return false}
    for _,b:=range raw{if (b<0x20||b>0x7e)&&b!='\n'&&b!='\r'&&b!='\t'{return false}}
    for _,line:=range strings.Split(string(raw),"\n"){
        line=strings.TrimSuffix(line,"\r")
        if strings.ContainsRune(line,'\r'){return false}
        line=strings.TrimSpace(line)
        if line==""{continue}
        if !strings.HasPrefix(line,"//"){return false}
        text:=strings.TrimSpace(line[2:])
        for _,prefix:=range []string{"go:","+build","line ","line\t","#"}{
            if strings.HasPrefix(text,prefix){return false}
        }
    }
    return true
}

func typedIRStockCommentAssemblyInventory(dir string,selected []string,pins map[string]string)(string,string,error){
    if len(pins)==0{
        if len(selected)!=0{return "","",fmt.Errorf("stock startup inventory does not cover selected assembly")}
        return "","",nil
    }
    expected:=make([]string,0,len(pins))
    for name,sum:=range pins{
        if name==""||name!=filepath.Base(name)||filepath.IsAbs(name)||!strings.HasSuffix(name,".s")||
            strings.ContainsAny(name,"/\\\r\n\x00")||len(sum)!=64{
            return "","",fmt.Errorf("invalid pinned comment-only stock assembly source")
        }
        expected=append(expected,name)
    }
    sort.Strings(expected)
    if !typedIRStockInventorySameSet(selected,expected){return "","",fmt.Errorf("different actual selected stock comment-only assembly roster")}
    // A provider opting into this narrow physical class supplies all
    // assembly siblings. No ignored assembly alternative or other
    // foreign-source member receives authority from the comment pins.
    entries,err:=os.ReadDir(dir);if err!=nil{return "","",err}
    seen:=map[string]bool{}
    for _,entry:=range entries{
        name:=entry.Name()
        switch strings.ToLower(filepath.Ext(name)){
        case ".s":
            sum,ok:=pins[name]
            if !ok||!entry.Type().IsRegular(){return "","",fmt.Errorf("unexpected physical stock assembly source: %s",name)}
            file:=filepath.Join(dir,name)
            actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{return "","",fmt.Errorf("noncanonical pinned stock assembly: %s",name)}
            mode,err:=os.Lstat(file);if err!=nil||!mode.Mode().IsRegular()||mode.Size()>64*1024{return "","",fmt.Errorf("invalid physical pinned stock assembly: %s",name)}
            raw,err:=os.ReadFile(file);if err!=nil{return "","",err}
            if fmt.Sprintf("%x",sha256.Sum256(raw))!=sum||!typedIRStockCommentOnlyAssembly(raw){
                return "","",fmt.Errorf("different pinned comment-only stock assembly: %s",name)
            }
            seen[name]=true
        case ".c",".cc",".cpp",".cxx",".m",".h",".hh",".hpp",".f",".f90",".for",".swig",".swigcxx",".syso":
            return "","",fmt.Errorf("unexpected physical foreign source beside stock comment-only assembly")
        }
    }
    if len(seen)!=len(pins){return "","",fmt.Errorf("incomplete physical pinned stock comment-only assembly roster")}
    digest:=make([]string,0,len(expected))
    for _,name:=range expected{digest=append(digest,name+":"+pins[name])}
    return strings.Join(selected,"\x00"),strings.Join(digest,"\x00"),nil
}

func authenticateTypedIRStockInventory(profile *typedIRStockProfile,spec typedIRStockInventorySpec)(*typedIRStockInventoryReceipt,error){
    return authenticateTypedIRStockInventoryWithCommentAssembly(profile,spec,nil)
}
func authenticateTypedIRStockInventoryWithCommentAssembly(profile *typedIRStockProfile,spec typedIRStockInventorySpec,pins map[string]string)(*typedIRStockInventoryReceipt,error){
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){
        return nil,fmt.Errorf("stock startup inventory requires the selected Go 1.26.3 linux/amd64 profile")
    }
    pkg,ok:=profile.packages[spec.path]
    if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!=spec.path||pkg.Name!=spec.name||
        pkg.ForTest!=""||pkg.Export==""||!filepath.IsAbs(pkg.Dir){
        return nil,fmt.Errorf("stock startup inventory lacks actual selected package metadata: %s",spec.path)
    }
    rel:=filepath.FromSlash(spec.path)
    if rel==""||rel=="."||filepath.IsAbs(rel)||filepath.Clean(rel)!=rel||
        rel==".."||strings.HasPrefix(rel,".."+string(filepath.Separator)){
        return nil,fmt.Errorf("invalid canonical stock package path")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{return nil,err}
    dir:=filepath.Join(root,"src",rel)
    actual,err:=filepath.EvalSymlinks(pkg.Dir);if err!=nil{return nil,err}
    // Reject aliases *inside* the stock package directory as well as
    // a different selected root. A symlink to the installation root
    // itself was already canonicalized above.
    canonical,err:=filepath.EvalSymlinks(dir);if err!=nil{return nil,err}
    if actual!=dir||canonical!=dir{return nil,fmt.Errorf("different canonical stock package directory: %s",spec.path)}
    info,err:=os.Stat(dir);if err!=nil||!info.IsDir(){return nil,fmt.Errorf("missing canonical stock package directory: %s",spec.path)}
    if len(pins)==0&&len(pkg.SFiles)!=0||len(pkg.CgoFiles)+len(pkg.CFiles)+len(pkg.CXXFiles)+len(pkg.MFiles)+
        len(pkg.HFiles)+len(pkg.FFiles)+len(pkg.SwigFiles)+len(pkg.SwigCXXFiles)+len(pkg.SysoFiles)+
        len(pkg.EmbedFiles)+len(pkg.EmbedPatterns)!=0{
        return nil,fmt.Errorf("stock startup inventory does not cover foreign/generated/embedded selected sources: %s",spec.path)
    }
    if len(pins)!=0&&len(pkg.IgnoredOtherFiles)!=0{return nil,fmt.Errorf("stock comment-only assembly receipt does not cover ignored foreign metadata: %s",spec.path)}
    assemblyOrder,assemblyPins,err:=typedIRStockCommentAssemblyInventory(dir,pkg.SFiles,pins);if err!=nil{return nil,err}
    if len(spec.sources)==0||len(spec.selected)==0{return nil,fmt.Errorf("missing pinned stock source inventory: %s",spec.path)}
    remaining:=make(map[string]bool,len(spec.sources))
    for name,sum:=range spec.sources{
        if !typedIRStockInventoryName(name)||len(sum)!=64{return nil,fmt.Errorf("invalid pinned stock source inventory: %s",spec.path)}
        remaining[name]=true
    }
    for _,name:=range spec.selected{
        if !remaining[name]{return nil,fmt.Errorf("selected stock pin is absent or duplicated: %s",spec.path)}
        delete(remaining,name)
    }
    ignoredExpected:=make([]string,0,len(remaining))
    for name:=range remaining{ignoredExpected=append(ignoredExpected,name)}
    sort.Strings(ignoredExpected)
    goFiles,err:=typedIRStockInventoryNames(dir,pkg.GoFiles,false);if err!=nil{return nil,err}
    compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles[spec.path],true);if err!=nil{return nil,err}
    // Ignored test files are not production startup sources. Actual
    // selected/compiled test files above still fail the ordinary set.
    ignoredProduction:=make([]string,0,len(pkg.IgnoredGoFiles))
    for _,name:=range pkg.IgnoredGoFiles{
        if !strings.HasSuffix(name,"_test.go"){ignoredProduction=append(ignoredProduction,name)}
    }
    ignored,err:=typedIRStockInventoryNames(dir,ignoredProduction,false);if err!=nil{return nil,err}
    // Never infer CompiledGoFiles from GoFiles. The compiler-selected
    // inventory is independent custody from go list -compiled, and
    // both sets must exactly equal the pinned ordinary selection.
    if !typedIRStockInventorySameSet(goFiles,spec.selected)||!typedIRStockInventorySameSet(compiled,spec.selected)||
        !typedIRStockInventorySameSet(ignored,ignoredExpected){
        return nil,fmt.Errorf("stock startup selected Go/compiled source inventory differs: %s",spec.path)
    }
    entries,err:=os.ReadDir(dir);if err!=nil{return nil,err}
    physical:=map[string]bool{}
    for _,entry:=range entries{
        name:=entry.Name()
        if entry.IsDir()||!strings.HasSuffix(name,".go")||strings.HasSuffix(name,"_test.go"){continue}
        sum,ok:=spec.sources[name]
        if !ok||!entry.Type().IsRegular(){return nil,fmt.Errorf("unexpected stock production Go source: %s/%s",spec.path,name)}
        file:=filepath.Join(dir,name)
        actual,err:=filepath.EvalSymlinks(file);if err!=nil||actual!=file{return nil,fmt.Errorf("noncanonical pinned stock source: %s/%s",spec.path,name)}
        mode,err:=os.Lstat(file);if err!=nil||!mode.Mode().IsRegular(){return nil,fmt.Errorf("pinned stock source is not regular: %s/%s",spec.path,name)}
        raw,err:=os.ReadFile(file);if err!=nil{return nil,err}
        if fmt.Sprintf("%x",sha256.Sum256(raw))!=sum{return nil,fmt.Errorf("pinned stock startup source differs: %s/%s",spec.path,name)}
        physical[name]=true
    }
    if len(physical)!=len(spec.sources){return nil,fmt.Errorf("incomplete physical stock production Go inventory: %s",spec.path)}
    // Keep actual declared/compiled order as part of the receipt.
    // Membership alone is not a substitute for the selected lists.
    return &typedIRStockInventoryReceipt{profile:profile,path:spec.path,root:root,dir:dir,
        goOrder:strings.Join(goFiles,"\x00"),compiledOrder:strings.Join(compiled,"\x00"),ignoredOrder:strings.Join(ignored,"\x00"),
        commentAssemblyOrder:assemblyOrder,commentAssemblyPins:assemblyPins},nil
}
func(a *typedIRStockInventoryReceipt) same(b *typedIRStockInventoryReceipt)bool{
    return a!=nil&&b!=nil&&a.profile==b.profile&&a.path==b.path&&a.root==b.root&&a.dir==b.dir&&
        a.goOrder==b.goOrder&&a.compiledOrder==b.compiledOrder&&a.ignoredOrder==b.ignoredOrder&&
        a.commentAssemblyOrder==b.commentAssemblyOrder&&a.commentAssemblyPins==b.commentAssemblyPins
}

// Pinned public io package, not its io/fs or io/ioutil subpackages.
// io.go owns the stock error singletons and ordinary Copy/read loops;
// the lazy blackHolePool/Discard and other methods are not blanket
// admitted. multi.go has only interface assertions as package vars;
// pipe.go owns its distinct, currently unexposed ErrClosedPipe. No
// extra selected Go source or compiled generated init may be omitted.
func typedIRStockIOSourceSpec()typedIRStockInventorySpec{
    return typedIRStockInventorySpec{path:"io",name:"io",selected:[]string{"io.go","multi.go","pipe.go"},
        sources:map[string]string{
            "io.go":"3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
            "multi.go":"acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
            "pipe.go":"75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233",
        }}
}
type typedIRStockIOStartup struct {
    program *IRProgram
    owner *types.Package
    inventory *typedIRStockInventoryReceipt
}
func prepareTypedIRStockIOStartup(q *typedIRInterfacePlanner,profile *typedIRStockProfile)(*typedIRStockIOStartup,error){
    if q==nil||q.program==nil||profile==nil||q.program.StockProfile!=profile{
        return nil,fmt.Errorf("missing actual typed stock startup owner")
    }
    p:=q.program
    // Reader's native implementation consumes the canonical io EOF
    // contract even when the original source imports only strings.
    required:=q.nativeStringReaderRuntimeNeeded()
    var direct *types.Package
    for source,deps:=range q.standardUses{
        for dep,used:=range deps{
            if !used||dep==nil||dep.Path()!="io"{continue}
            required=true
            if source==nil||p.packageIDs[source]==0||p.packageIDs[dep]!=0||!p.StockPaths["io"]||
                (direct!=nil&&direct!=dep){return nil,fmt.Errorf("different actual io stock import identity")}
            found:=false
            for _,actual:=range source.Imports(){if actual==dep{found=true;break}}
            if !found{return nil,fmt.Errorf("io stock startup lacks an actual direct source import")}
            direct=dep
        }
    }
    if !required{return nil,nil}
    if !p.StockPaths["io"]{return nil,fmt.Errorf("missing actual selected io stock dependency")}
    actual,err:=q.actualStockPackage("io");if err!=nil{return nil,err}
    if direct!=nil&&actual!=direct{return nil,fmt.Errorf("different canonical io type/source owner")}
    inventory,err:=authenticateTypedIRStockInventory(profile,typedIRStockIOSourceSpec())
    if err!=nil{return nil,err}
    return &typedIRStockIOStartup{program:p,owner:actual,inventory:inventory},nil
}
func(s *typedIRStockIOStartup) owns(p *IRProgram,dep *types.Package)bool{
    return s!=nil&&s.program==p&&p!=nil&&dep!=nil&&s.owner==dep&&s.inventory!=nil&&
        s.inventory.path=="io"&&s.inventory.profile==p.StockProfile
}
func(s *typedIRStockIOStartup) same(other *typedIRStockIOStartup)bool{
    if s==nil||other==nil{return s==other}
    return s.program==other.program&&s.owner==other.owner&&s.inventory.same(other.inventory)
}
