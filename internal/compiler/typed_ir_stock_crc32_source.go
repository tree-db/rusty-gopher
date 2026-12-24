package compiler

// Actual selected stock crc32 source custody. CRC's nonempty amd64
// assembler is authenticated as physical source, never executed or
// authorized by this source checker. Remaining dependency startup
// and portable-vs-hardware observer equivalence are separate gates.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
)

func typedIRCRC32SourcePins()map[string]string{
    return map[string]string{
        "crc32.go":"85f9b1484d31d449fda4c70b6df4e8c78455b5384d06fecd5f7a359638de2f76",
        "crc32_amd64.go":"548dc603730f2b153b1568bacb155ac57568e8b474d5be371971e4f785ab2865",
        "crc32_amd64.s":"a72c2ee64b5035a506864ce6ecba6823ee7260862353970c05a96cadda053861",
        "crc32_arm64.go":"e3c97e14322a0dd605f21797bf1aff2cbfac580ed41b109cabab909d35b7f320",
        "crc32_arm64.s":"aedb6699f5f65086add1e0b86c8824fcf5f29cfb08c390c19b55441b01bac1b5",
        "crc32_generic.go":"ab955ded37b50660ad89f448fa2d6129e73cee97e4755770c0c695d666fb065d",
        "crc32_loong64.go":"f6958e680fad377b6e618ca69ab05f8fef1c7327e180146ef85fd49a5e6d8bc7",
        "crc32_loong64.s":"1a50f09bb7542fbf165332ef94fb7e3ec44929ad5fbae62021e494122084c2d3",
        "crc32_otherarch.go":"d1ea13e0d46e3ed8ea97331f2c979f447a377a1dede1c585ff2454f500a5b38e",
        "crc32_ppc64le.go":"006fcb2fb762ee58cdb77ca4f39fd2c6cb6223de0f2ecc52949c677b50825ce1",
        "crc32_ppc64le.s":"3cf600801a7c60e8cd99689522cdceba91da134bb33cba13ff9a62cfeee8aed4",
        "crc32_s390x.go":"855e8cf7703666657defd462c18baf38654fea34d10677483a07196172deb416",
        "crc32_s390x.s":"11ee5daff62b2b6bf98c1bd322524952e30a32ba2f773ebbc597c706c52cb875",
        "crc32_table_ppc64le.s":"cda9c9ac5355861c300c83eedb26e36b75af9cceaba933ce6a7232831e342199",
        "gen.go":"b6f5dd452079fe27e1789a41dee81b24b2b933a655fcaa4ca530be8bafb2fe63",
        "gen_const_ppc64le.go":"ef40db95946c0ab4d5b72b1cf8eeeac74cc7c66b93829ae7346d3ca5862e3498",
    }
}

type typedIRCRC32SourceDep struct{path string;owner *types.Package}
type typedIRCRC32Source struct{
    program *IRProgram
    planner *typedIRInterfacePlanner
    profile *typedIRStockProfile
    owner,checked *types.Package
    root,dir,selection,syncDir,syncSelection string
    deps []typedIRCRC32SourceDep
    fs *token.FileSet
    files []*ast.File
    info *types.Info
}

func typedIRCRC32CanonicalOwner(q *typedIRInterfacePlanner,path string)(*types.Package,error){
    p:=q.program;meta,ok:=p.StockProfile.packages[path]
    if !ok||!p.StockPaths[path]||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.Name==""||
        meta.ForTest!=""||path!="unsafe"&&meta.Export==""{
        return nil,fmt.Errorf("missing actual selected CRC dependency: %s",path)
    }
    visible,err:=q.actualStockPackage(path);if err!=nil{return nil,err}
    owner,err:=p.Compiler.ext.Import(path);if err!=nil{return nil,err}
    if owner==nil||owner.Path()!=path||owner.Name()!=meta.Name||!owner.Complete()||
        p.packageIDs[owner]!=0||visible!=nil&&visible!=owner||path=="unsafe"&&owner!=types.Unsafe{
        return nil,fmt.Errorf("different actual selected CRC type package: %s",path)
    }
    return owner,nil
}
func typedIRCRC32SourceFile(dir,name,sum string)([]byte,error){
    if filepath.Base(name)!=name||name==""||len(sum)!=64{return nil,fmt.Errorf("invalid CRC source pin")}
    path:=filepath.Join(dir,name)
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path{return nil,fmt.Errorf("noncanonical pinned CRC source: %s",name)}
    info,err:=os.Lstat(path)
    if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("nonregular pinned CRC source: %s",name)}
    data,err:=os.ReadFile(path)
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(data))!=sum{return nil,fmt.Errorf("pinned CRC source differs: %s",name)}
    return data,nil
}

func prepareTypedIRCRC32Source(q *typedIRInterfacePlanner)(*typedIRCRC32Source,error){
    if q==nil||q.program==nil||q.program.Compiler==nil||q.program.Compiler.ext==nil||q.program.GoSizes==nil{
        return nil,fmt.Errorf("missing actual typed CRC source owner")
    }
    p:=q.program;profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        p.IntBits!=64||!filepath.IsAbs(profile.GoRoot){return nil,fmt.Errorf("CRC requires actual selected Go1.26.3 linux/amd64 source")}
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{return nil,err}
    const path="hash/crc32"
    visible,err:=q.actualStockPackage(path);if err!=nil{return nil,err}
    if visible==nil{return nil,fmt.Errorf("missing actual reachable selected CRC package")}
    owner,err:=typedIRCRC32CanonicalOwner(q,path);if err!=nil{return nil,err}
    if owner!=visible{return nil,fmt.Errorf("different actual CRC package identity")}
    meta:=profile.packages[path]
    if meta.Name!="crc32"||!filepath.IsAbs(meta.Dir)||len(meta.ImportMap)!=0||
        len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.HFiles)+len(meta.FFiles)+
        len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0||
        len(meta.SFiles)!=1||meta.SFiles[0]!="crc32_amd64.s"{return nil,fmt.Errorf("different actual selected CRC source/instructions")}
    dir:=filepath.Join(root,"src","hash","crc32")
    actual,err:=filepath.EvalSymlinks(meta.Dir);if err!=nil||actual!=dir{return nil,fmt.Errorf("different selected CRC source root")}
    physical,err:=filepath.EvalSymlinks(dir);if err!=nil||physical!=dir{return nil,fmt.Errorf("noncanonical CRC source root")}
    want:=[]string{"crc32.go","crc32_amd64.go","crc32_generic.go","gen.go"}
    goFiles,err:=typedIRStockInventoryNames(dir,meta.GoFiles,false);if err!=nil{return nil,err}
    compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles[path],true);if err!=nil{return nil,err}
    if !typedIRStockInventorySameSet(goFiles,want)||!typedIRStockInventorySameSet(compiled,want){
        return nil,fmt.Errorf("different actual Go/compiled CRC source selection")
    }
    pins:=typedIRCRC32SourcePins()
    var ignoredGo,ignoredOther,wantGo,wantOther []string
    for _,f:=range meta.IgnoredGoFiles{if !strings.HasSuffix(f,"_test.go"){ignoredGo=append(ignoredGo,f)}}
    ignoredGo,err=typedIRStockInventoryNames(dir,ignoredGo,false);if err!=nil{return nil,err}
    for _,f:=range meta.IgnoredOtherFiles{
        if strings.HasSuffix(f,"_test.s"){continue}
        if filepath.Base(f)!=f||!strings.HasSuffix(f,".s"){return nil,fmt.Errorf("different ignored CRC assembler source")}
        ignoredOther=append(ignoredOther,f)
    }
    for f:=range pins{
        switch f{case "crc32.go","crc32_amd64.go","crc32_generic.go","gen.go","crc32_amd64.s":continue}
        if strings.HasSuffix(f,".go"){wantGo=append(wantGo,f)}else{wantOther=append(wantOther,f)}
    }
    if !typedIRStockInventorySameSet(ignoredGo,wantGo)||!typedIRStockInventorySameSet(ignoredOther,wantOther){
        return nil,fmt.Errorf("different actual ignored CRC target alternatives")
    }
    entries,err:=os.ReadDir(dir);if err!=nil{return nil,err}
    sources:=map[string][]byte{}
    for _,entry:=range entries{
        name:=entry.Name()
        if entry.IsDir()||strings.HasSuffix(name,"_test.go")||strings.HasSuffix(name,"_test.s")||
            !strings.HasSuffix(name,".go")&&!strings.HasSuffix(name,".s"){continue}
        sum,ok:=pins[name];if !ok||!entry.Type().IsRegular(){return nil,fmt.Errorf("unexpected physical CRC production source")}
        data,err:=typedIRCRC32SourceFile(dir,name,sum);if err!=nil{return nil,err}
        sources[name]=data
    }
    if len(sources)!=len(pins){return nil,fmt.Errorf("incomplete physical CRC source inventory")}
    fs:=token.NewFileSet()
    im:=typedIRStartupSourceImporter{}
    var files []*ast.File
    for _,name:=range goFiles{
        file,err:=parser.ParseFile(fs,filepath.Join(dir,name),sources[name],parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err}
        if file.Name==nil||file.Name.Name!="crc32"{return nil,fmt.Errorf("different CRC source declaration")}
        files=append(files,file)
        for _,spec:=range file.Imports{
            depPath,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return nil,err}
            if depPath==path||depPath==""{return nil,fmt.Errorf("different CRC direct source import")}
            actual,err:=typedIRCRC32CanonicalOwner(q,depPath);if err!=nil{return nil,err}
            if im[depPath]!=nil&&im[depPath]!=actual{return nil,fmt.Errorf("different checked CRC dependency object")}
            im[depPath]=actual
        }
    }
    depPaths:=make([]string,0,len(im));for path:=range im{depPaths=append(depPaths,path)}
    sort.Strings(depPaths)
    if !typedIRStockInventorySameSet(depPaths,meta.Imports){return nil,fmt.Errorf("different actual CRC physical dependency union")}
    deps:=make([]typedIRCRC32SourceDep,0,len(depPaths));for _,path:=range depPaths{deps=append(deps,typedIRCRC32SourceDep{path,im[path]})}
    // The two actual OnceFunc closures below use the real imported
    // sync definition. Authenticate its defining source from the
    // same selected target; this is NOT complete sync startup or
    // permission for a general OnceFunc or Mutex call.
    sm:=profile.packages["sync"]
    syncDir:=filepath.Join(root,"src","sync")
    actual,err=filepath.EvalSymlinks(sm.Dir)
    if im["sync"]==nil||err!=nil||actual!=syncDir{return nil,fmt.Errorf("missing actual selected sync OnceFunc source edge")}
    syncGo,err:=typedIRStockInventoryNames(syncDir,sm.GoFiles,false);if err!=nil{return nil,err}
    syncCompiled,err:=typedIRStockInventoryNames(syncDir,profile.compiledGoFiles["sync"],true);if err!=nil{return nil,err}
    for file,sum:=range map[string]string{
        "oncefunc.go":"0853c1ad885c593d2810e601c495f00abe197b10d12b679f94badf3efe5fa365",
        "once.go":"3bc00bab32acd134ddf50c87fdbd1dd70502f224b7684a801a077dfe0a05eb3f",
    }{
        found,compiled:=false,false
        for _,name:=range syncGo{if name==file{found=true}}
        for _,name:=range syncCompiled{if name==file{compiled=true}}
        if !found||!compiled{return nil,fmt.Errorf("missing selected defining sync OnceFunc source")}
        if _,err:=typedIRCRC32SourceFile(syncDir,file,sum);err!=nil{return nil,err}
    }
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
        Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{},FileVersions:map[*ast.File]string{}}
    cfg:=types.Config{Importer:im,Sizes:p.GoSizes,GoVersion:profile.GoVersion}
    checked,err:=cfg.Check(path,fs,files,info);if err!=nil{return nil,err}
    if checked==nil||checked==owner||checked.Path()!=path||checked.Name()!=owner.Name()||
        !checked.Complete()||p.packageIDs[checked]!=0{return nil,fmt.Errorf("different actual checked CRC source identity")}
    found:=map[*types.Package]bool{}
    for _,dep:=range checked.Imports(){if dep==nil||found[dep]{return nil,fmt.Errorf("invalid actual checked CRC imports")};found[dep]=true}
    if len(found)!=len(deps){return nil,fmt.Errorf("different actual CRC checked source dependencies")}
    for _,dep:=range deps{if !found[dep.owner]{return nil,fmt.Errorf("different canonical CRC source dependency")}}
    selection:=strings.Join(goFiles,"\x00")+"\n"+strings.Join(compiled,"\x00")+"\n"+strings.Join(ignoredGo,"\x00")+
        "\n"+strings.Join(meta.SFiles,"\x00")+"\n"+strings.Join(ignoredOther,"\x00")
    syncSelection:=strings.Join(syncGo,"\x00")+"\n"+strings.Join(syncCompiled,"\x00")
    return &typedIRCRC32Source{program:p,planner:q,profile:profile,owner:owner,checked:checked,root:root,dir:dir,selection:selection,
        syncDir:syncDir,syncSelection:syncSelection,deps:deps,fs:fs,files:files,info:info},nil
}

func(a *typedIRCRC32Source) same(b *typedIRCRC32Source)bool{
    if a==nil||b==nil||a.program!=b.program||a.planner!=b.planner||a.profile!=b.profile||a.owner!=b.owner||
        a.root!=b.root||a.dir!=b.dir||a.selection!=b.selection||a.syncDir!=b.syncDir||a.syncSelection!=b.syncSelection||len(a.deps)!=len(b.deps){return false}
    for i,v:=range a.deps{if v!=b.deps[i]{return false}}
    return true
}
func(s *typedIRCRC32Source) dep(path string)*types.Package{
    for _,d:=range s.deps{if d.path==path{return d.owner}};return nil
}
func(s *typedIRCRC32Source) declaration(fn *types.Func)*ast.FuncDecl{
    if fn==nil{return nil};var d *ast.FuncDecl
    for _,f:=range s.files{for _,decl:=range f.Decls{
        actual,_:=decl.(*ast.FuncDecl)
        if actual!=nil&&s.info.Defs[actual.Name]==fn{if d!=nil{return nil};d=actual}
    }}
    return d
}
