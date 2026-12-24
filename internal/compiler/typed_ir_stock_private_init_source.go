package compiler

// Selected physical source facts for the real iter private initializer.
// These facts alone grant no operation or startup import. A separate
// same-program action constructs and retains the actual checked
// allocation and determines its dependency-first initialization boundary.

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

func typedIRStockIterPrivateSourceSpec() typedIRStockInventorySpec {
    return typedIRStockInventorySpec{path:"iter",name:"iter",selected:[]string{"iter.go"},
        sources:map[string]string{"iter.go":"ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"}}
}
func typedIRStockNonraceSourceSpec() typedIRStockInventorySpec {
    return typedIRStockInventorySpec{path:"internal/race",name:"race",
        selected:[]string{"doc.go","norace.go"},sources:map[string]string{
            "doc.go":"4e6670414ce0c94fffd41e26536671f0122f8ac54bdfe65277de014a8d1fd4dd",
            "norace.go":"d195ef03f406d7a3e636709cccf6fc55e0fc99aa4a6a5291800364b4c308d828",
            "race.go":"f5244134310fc209a46a5fe4864029c896b9d10a3acca5e757bea5854c01ffc9",
        }}
}

type typedIRStockPrivateInitTypeUse struct {
    source IRPackageID
    owner *Package
    id *ast.Ident
    object *types.TypeName
}
type typedIRStockPrivateInitSourceFacts struct {
    program *IRProgram
    planner *typedIRInterfacePlanner
    profile *typedIRStockProfile
    stock *types.Package // actual canonical imported checker object only
    inventory,nonrace *typedIRStockInventoryReceipt
    runtimeFile string
    typeUses []typedIRStockPrivateInitTypeUse
    // These facts refer to the separate pinned-source checker, not to
    // canonical runtime Go TypeIDs. Only the exact source member and
    // semantic census are retained; no second package object is installed.
    privateName string
    privateUseCount int
    consumers []string
}

func typedIRPrivateInitReadPinned(dir,name,sum string) ([]byte,error) {
    if !typedIRStockInventoryName(name)||len(sum)!=64 {
        return nil,fmt.Errorf("invalid private-init selected source pin")
    }
    path:=filepath.Join(dir,name)
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path {
        return nil,fmt.Errorf("noncanonical private-init source: %s",path)
    }
    info,err:=os.Lstat(path)
    if err!=nil||!info.Mode().IsRegular() {
        return nil,fmt.Errorf("nonregular private-init source: %s",path)
    }
    raw,err:=os.ReadFile(path)
    if err!=nil{return nil,err}
    if fmt.Sprintf("%x",sha256.Sum256(raw))!=sum {
        return nil,fmt.Errorf("private-init source differs: %s",path)
    }
    return raw,nil
}

// Source imports are read from independently pinned physical selected
// files. Export-data Package.Imports alone is not an init graph: GC
// export may omit a dependency not referenced by public types.
func typedIRPrivateInitParseSelected(profile *typedIRStockProfile,spec typedIRStockInventorySpec,receipt *typedIRStockInventoryReceipt) (*token.FileSet,[]*ast.File,error) {
    if receipt==nil||receipt.profile!=profile||receipt.path!=spec.path {
        return nil,nil,fmt.Errorf("private-init source lacks its selected inventory")
    }
    metadata,ok:=profile.packages[spec.path]
    if !ok||len(metadata.ImportMap)!=0 {
        return nil,nil,fmt.Errorf("private-init source lacks canonical actual imports")
    }
    fset:=token.NewFileSet()
    var files []*ast.File
    deps:=map[string]bool{}
    for _,name:=range strings.Split(receipt.goOrder,"\x00") {
        raw,err:=typedIRPrivateInitReadPinned(receipt.dir,name,spec.sources[name])
        if err!=nil{return nil,nil,err}
        file,err:=parser.ParseFile(fset,filepath.Join(receipt.dir,name),raw,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,nil,err}
        if file.Name==nil||file.Name.Name!=spec.name {
            return nil,nil,fmt.Errorf("different private-init package declaration")
        }
        for _,im:=range file.Imports {
            path,err:=strconv.Unquote(im.Path.Value)
            if err!=nil||path==""{return nil,nil,fmt.Errorf("invalid private-init import")}
            deps[path]=true
        }
        files=append(files,file)
    }
    actual:=make([]string,0,len(deps))
    for path:=range deps{actual=append(actual,path)}
    if !typedIRStockInventorySameSet(actual,metadata.Imports) {
        return nil,nil,fmt.Errorf("private-init source/import metadata differs")
    }
    return fset,files,nil
}

func typedIRPrivateInitActualStockMetadata(profile *typedIRStockProfile,path,name string) (GoPackage,error) {
    if profile==nil {
        return GoPackage{},fmt.Errorf("missing actual stock initialization profile")
    }
    pkg,ok:=profile.packages[path]
    if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!=path||pkg.Name!=name||pkg.ForTest!=""||
        !filepath.IsAbs(pkg.Dir) {
        return GoPackage{},fmt.Errorf("missing actual selected stock dependency: %s",path)
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{return GoPackage{},err}
    want:=filepath.Join(root,"src",filepath.FromSlash(path))
    dir,err:=filepath.EvalSymlinks(pkg.Dir)
    if err!=nil||dir!=want {
        return GoPackage{},fmt.Errorf("different actual stock dependency directory: %s",path)
    }
    return pkg,nil
}

// Runtime is not a no-work package. These facts establish only that
// its ordinary mandatory process initialization is baseline, not a delta
// caused by a type-only import, and that the selected baseline already
// imports the two dependencies needed by the non-race helper package.
// No runtime observer/operation/initialization equivalence grant.
func typedIRPrivateInitRuntimeBaselineFacts(profile *typedIRStockProfile) (string,error) {
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64" {
        return "",fmt.Errorf("private-init baseline requires the ordinary pinned stock target")
    }
    runtime,err:=typedIRPrivateInitActualStockMetadata(profile,"runtime","runtime")
    if err!=nil{return "",err}
    if runtime.Export=="" {return "",fmt.Errorf("missing selected runtime export")}
    dir,err:=filepath.EvalSymlinks(runtime.Dir)
    if err!=nil{return "",err}
    selected:=0
    for _,name:=range runtime.GoFiles {if name=="proc.go"{selected++}}
    compiled:=0
    for _,name:=range profile.compiledGoFiles["runtime"] {
        if name=="proc.go"||name==filepath.Join(dir,"proc.go"){compiled++}
    }
    if selected!=1||compiled!=1 {
        return "",fmt.Errorf("private-init baseline lacks exact selected runtime proc.go member")
    }
    // Pinned Go1.26.3 runtime.main invokes runtime_inittasks before
    // module initialization. This exact file imports abi and unsafe.
    raw,err:=typedIRPrivateInitReadPinned(dir,"proc.go","b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6")
    if err!=nil{return "",err}
    parsed,err:=parser.ParseFile(token.NewFileSet(),filepath.Join(dir,"proc.go"),raw,parser.ImportsOnly)
    if err!=nil{return "",err}
    if parsed.Name==nil||parsed.Name.Name!="runtime" {
        return "",fmt.Errorf("different checked runtime baseline package")
    }
    deps:=map[string]bool{}
    for _,im:=range parsed.Imports {
        path,err:=strconv.Unquote(im.Path.Value)
        if err!=nil{return "",err}
        deps[path]=true
    }
    for _,pair:=range [][2]string{{"internal/abi","abi"},{"unsafe","unsafe"}} {
        path,name:=pair[0],pair[1]
        found:=false
        for _,got:=range runtime.Imports{if got==path{found=true;break}}
        if mapped:=runtime.ImportMap[path];mapped!=""&&mapped!=path {
            return "",fmt.Errorf("different actual runtime baseline import mapping: %s",path)
        }
        if !deps[path]||!found {
            return "",fmt.Errorf("missing actual runtime baseline dependency: %s",path)
        }
        if _,err=typedIRPrivateInitActualStockMetadata(profile,path,name);err!=nil{return "",err}
    }
    return filepath.Join(dir,"proc.go"),nil
}

// The selected non-race package has no own initialization and only
// baseline dependencies. The exact ignored race alternative remains
// pinned by the ordinary selected-source inventory.
func typedIRPrivateInitNonraceFacts(profile *typedIRStockProfile) (*typedIRStockInventoryReceipt,error) {
    spec:=typedIRStockNonraceSourceSpec()
    inventory,err:=authenticateTypedIRStockInventory(profile,spec)
    if err!=nil{return nil,err}
    _,files,err:=typedIRPrivateInitParseSelected(profile,spec,inventory)
    if err!=nil{return nil,err}
    metadata:=profile.packages[spec.path]
    if !typedIRStockInventorySameSet(metadata.Imports,[]string{"internal/abi","unsafe"}) {
        return nil,fmt.Errorf("non-race startup has a dependency outside the proved baseline")
    }
    for _,file:=range files {
        for _,g:=range file.Comments {
            for _,c:=range g.List {
                if strings.HasPrefix(c.Text,"//go:")&&!strings.HasPrefix(c.Text,"//go:build ") {
                    return nil,fmt.Errorf("unmodeled non-race source directive")
                }
            }
        }
        for _,decl:=range file.Decls {
            switch d:=decl.(type) {
            case *ast.GenDecl:
                if d.Tok!=token.IMPORT&&d.Tok!=token.CONST&&d.Tok!=token.TYPE {
                    return nil,fmt.Errorf("non-race package has an initializer or unmodeled declaration")
                }
            case *ast.FuncDecl:
                if d.Name==nil||d.Body==nil||(d.Recv==nil&&d.Name.Name=="init") {
                    return nil,fmt.Errorf("non-race package has unmodeled function linkage or initialization")
                }
            default:return nil,fmt.Errorf("non-race package has an unmodeled declaration")
            }
        }
    }
    return inventory,nil
}

// Source proof of the actual sole private allocation in iter. The
// separate source checker never supplies runtime nominal identities.
// The startup action constructs the checked ordinary *int payload and
// canonical any box using the real program's types, rather than eliding it.
func typedIRPrivateInitAllocationFacts(p *IRProgram,spec typedIRStockInventorySpec,fset *token.FileSet,files []*ast.File) (string,int,[]string,error) {
    fail:=func() (string,int,[]string,error) {
        return "",0,nil,fmt.Errorf("unproved private stock initializer/consumer source")
    }
    if p==nil||p.Compiler==nil||p.Compiler.ext==nil||p.StockProfile==nil||fset==nil||len(files)==0 {
        return fail()
    }
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{}}
    config:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,
        Sizes:types.SizesFor("gc",p.StockProfile.GoArch)}
    if config.Sizes==nil {return fail()}
    // Check exact selected bytes in a separate package checker. It may
    // consume the actual importer's dependency exports but must not
    // replace the imported canonical stock package itself.
    checked,err:=config.Check(spec.path,fset,files,info)
    if err!=nil{return "",0,nil,err}
    if checked==nil||!checked.Complete()||len(info.InitOrder)!=1 {
        return fail()
    }
    var sentinel *types.Var
    for _,name:=range checked.Scope().Names() {
        if v,ok:=checked.Scope().Lookup(name).(*types.Var);ok {
            if sentinel!=nil||v.Exported()||v.Pkg()!=checked{return fail()}
            sentinel=v
        }
    }
    if sentinel==nil{return fail()}
    empty,ok:=sentinel.Type().Underlying().(*types.Interface)
    if !ok||!empty.IsMethodSet()||empty.NumMethods()!=0||
        !types.Identical(sentinel.Type(),types.Universe.Lookup("any").Type()){return fail()}
    init:=info.InitOrder[0]
    if init==nil||len(init.Lhs)!=1||init.Lhs[0]!=sentinel{return fail()}
    call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return fail()}
    builtin,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok||info.Uses[builtin]!=types.Universe.Lookup("new"){return fail()}
    arg:=ast.Unparen(call.Args[0])
    tv,ok:=info.Types[arg]
    if !ok||!tv.IsType()||tv.Type==nil||!types.Identical(tv.Type,types.Typ[types.Int]){return fail()}
    scalar,ok:=types.Unalias(tv.Type).Underlying().(*types.Basic)
    if !ok||scalar.Info()&types.IsUntyped!=0||scalar.Kind()==types.UnsafePointer||
        config.Sizes.Sizeof(tv.Type)<=0{return fail()}
    pointer,ok:=info.TypeOf(call).(*types.Pointer)
    if !ok||!types.Identical(pointer.Elem(),tv.Type)||!types.AssignableTo(pointer,sentinel.Type()){
        return fail()
    }
    // Census every physical package variable declaration, explicit init
    // body, and actual checked use of the private sentinel. Bodyless
    // declarations and private coroutine linkage are not granted an
    // operation by this proof; they have no package initializer body.
    declarations:=0
    actualUses:=map[*ast.Ident]bool{}
    consumers:=map[*types.Func]bool{}
    bodyless:=map[string]*types.Func{}
    for _,file:=range files {
        for _,decl:=range file.Decls {
            switch d:=decl.(type) {
            case *ast.GenDecl:
                if d.Tok==token.VAR {
                    for _,spec:=range d.Specs {
                        v,ok:=spec.(*ast.ValueSpec)
                        if !ok||len(v.Names)!=1||len(v.Values)!=1||info.Defs[v.Names[0]]!=sentinel||
                            ast.Unparen(v.Values[0])!=call{return fail()}
                        declarations++
                    }
                }
            case *ast.FuncDecl:
                if d.Name==nil||(d.Recv==nil&&d.Name.Name=="init"){return fail()}
                fn,ok:=info.Defs[d.Name].(*types.Func)
                if !ok||fn.Pkg()!=checked{return fail()}
                if d.Body==nil{
                    if d.Recv!=nil||fn.Parent()!=checked.Scope(){return fail()}
                    bodyless[fn.Name()]=fn
                    continue
                }
                ast.Inspect(d.Body,func(n ast.Node)bool{
                    if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==sentinel{
                        actualUses[id]=true
                        consumers[fn]=true
                    }
                    return true
                })
            default:return fail()
            }
        }
    }
    if declarations!=1||len(actualUses)==0||len(consumers)==0{return fail()}
    // A hidden linker alias could expose a private package variable
    // without a Go AST use. Allow only selected-source linkage for an
    // actual bodyless function, never for the private allocation.
    linked:=map[string]bool{}
    for _,file:=range files {
        for _,group:=range file.Comments {
            for _,comment:=range group.List {
                if !strings.HasPrefix(comment.Text,"//go:"){continue}
                if strings.HasPrefix(comment.Text,"//go:build "){continue}
                fields:=strings.Fields(comment.Text)
                if len(fields)!=3||fields[0]!="//go:linkname"||
                    bodyless[fields[1]]==nil||linked[fields[1]]||fields[2]=="" {
                    return fail()
                }
                linked[fields[1]]=true
            }
        }
    }
    if len(linked)!=len(bodyless){return fail()}
    total:=0
    for id,obj:=range info.Uses {
        if obj!=sentinel {continue}
        if !actualUses[id]{return fail()}
        total++
    }
    if total!=len(actualUses){return fail()}
    names:=make([]string,0,len(consumers))
    for fn:=range consumers{
        sig,_:=fn.Type().(*types.Signature)
        if sig==nil||sig.Recv()!=nil||fn.Parent()!=checked.Scope()||checked.Scope().Lookup(fn.Name())!=fn{return fail()}
        names=append(names,fn.Name())
    }
    sort.Strings(names)
    if sentinel.Name()!="goexitPanicValue"||!typedIRStockInventorySameSet(names,[]string{"Pull","Pull2"}){return fail()}
    return sentinel.Name(),total,names,nil
}

// Prove actual physical type-only use of the canonical imported stock
// object independently from the private source checker. This does not
// infer an operation or observer capability from a type declaration.
func typedIRPrivateInitTypeUses(p *IRProgram,dep *types.Package) ([]typedIRStockPrivateInitTypeUse,error) {
    if p==nil||dep==nil||!dep.Complete()||p.packageIDs[dep]!=0||!p.StockPaths[dep.Path()] {
        return nil,fmt.Errorf("private-init type-only use lacks canonical actual package")
    }
    var out []typedIRStockPrivateInitTypeUse
    for _,pkg:=range p.Packages[1:] {
        source:=pkg.Source
        if source==nil||source.Type==nil||source.Info==nil||p.packageIDs[source.Type]!=pkg.ID {
            return nil,fmt.Errorf("missing actual private-init type-only source owner")
        }
        direct:=false
        for _,im:=range source.Type.Imports(){
            if im!=nil&&im.Path()==dep.Path(){
                if im!=dep{return nil,fmt.Errorf("different canonical private-init stock import identity")}
                direct=true
            }
        }
        count:=0
        physical:=map[*ast.Ident]bool{}
        for _,file:=range source.Files {
            ast.Inspect(file,func(n ast.Node)bool{
                if id,ok:=n.(*ast.Ident);ok{physical[id]=true}
                return true
            })
        }
        for id,obj:=range source.Info.Uses {
            if obj==nil||obj.Pkg()!=dep{continue}
            name,ok:=obj.(*types.TypeName)
            if !direct||!physical[id]||!ok||!name.Exported()||name.IsAlias()||
                dep.Scope().Lookup(name.Name())!=name||(name.Name()!="Seq"&&name.Name()!="Seq2") {
                return nil,fmt.Errorf("private-init stock use is not a checked exported type name")
            }
            named,ok:=name.Type().(*types.Named)
            if !ok||named.Obj()!=name||named.NumMethods()!=0 {
                return nil,fmt.Errorf("private-init stock type has an unproved method/state representation")
            }
            if _,ok:=named.Underlying().(*types.Signature);!ok {
                return nil,fmt.Errorf("private-init stock type is not an ordinary named function type")
            }
            count++
            out=append(out,typedIRStockPrivateInitTypeUse{source:pkg.ID,owner:source,id:id,object:name})
        }
        if direct&&count==0 {
            return nil,fmt.Errorf("private-init source edge has no proved type-only use")
        }
    }
    // A selected stock dependency may reach iter with no direct user
    // identifier; that actual dependency relation is proved separately.
    sort.Slice(out,func(i,j int)bool{
        if out[i].source!=out[j].source{return out[i].source<out[j].source}
        return out[i].id.Pos()<out[j].id.Pos()
    })
    return out,nil
}

// Authenticate the actual private initializer and its independently
// checked type-only source uses. A direct use and a transitive selected
// stock dependency are distinct startup origins. This source fact
// receipt itself grants neither a runtime operation nor an import.
func prepareTypedIRStockIterPrivateSourceFacts(q *typedIRInterfacePlanner,dep *types.Package) (*typedIRStockPrivateInitSourceFacts,error) {
    if q==nil||q.program==nil||q.program.StockProfile==nil||len(q.program.Packages)==0||dep==nil {
        return nil,fmt.Errorf("missing actual private-init source graph")
    }
    p:=q.program
    profile:=p.StockProfile
    canonical,err:=typedIRStockPushIteratorPackage(q)
    if err!=nil{return nil,err}
    if canonical!=dep{return nil,fmt.Errorf("different canonical private-init stock package")}
    spec:=typedIRStockIterPrivateSourceSpec()
    uses,err:=typedIRPrivateInitTypeUses(p,dep)
    if err!=nil{return nil,err}
    inventory,err:=authenticateTypedIRStockInventory(profile,spec)
    if err!=nil{return nil,err}
    fset,files,err:=typedIRPrivateInitParseSelected(profile,spec,inventory)
    if err!=nil{return nil,err}
    metadata:=profile.packages[spec.path]
    if !typedIRStockInventorySameSet(metadata.Imports,[]string{"internal/race","runtime","unsafe"}) {
        return nil,fmt.Errorf("private-init dependency outside proved source class")
    }
    runtimeFile,err:=typedIRPrivateInitRuntimeBaselineFacts(profile)
    if err!=nil{return nil,err}
    nonrace,err:=typedIRPrivateInitNonraceFacts(profile)
    if err!=nil{return nil,err}
    name,count,consumers,err:=typedIRPrivateInitAllocationFacts(p,spec,fset,files)
    if err!=nil{return nil,err}
    return &typedIRStockPrivateInitSourceFacts{program:p,planner:q,profile:profile,stock:dep,
        inventory:inventory,nonrace:nonrace,runtimeFile:runtimeFile,typeUses:uses,
        privateName:name,privateUseCount:count,consumers:consumers},nil
}
