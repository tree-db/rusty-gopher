package compiler

import (
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "testing"
)

// Independent source-only startup custody measurement. The blank
// import creates a real initialization edge without a stock callable
// or callback. No application, generated source or runtime runs.
func TestTypedIROrdinarySortStartupClosureBoundary(t *testing.T){
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/ordinarysortstartup\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    const source="package main\nimport _ \"sort\"\nfunc main(){}\n"
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil||q.program!=p||q.stock==nil||
        !q.stock.matches(p,q)||p.StockProfile==nil{
        t.Fatal("actual ordinary stock startup inventory preparation",e)
    }
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Type==nil||owner.Info==nil{t.Fatal("actual ordinary source owner")}
    var checked *types.Package
    for _,dep:=range owner.Type.Imports(){
        if dep.Path()=="sort"{if checked!=nil{t.Fatal("duplicate actual direct sort import")};checked=dep}
    }
    if checked==nil||!checked.Complete()||p.packageIDs[checked]!=0||!p.StockPaths["sort"]{
        t.Fatal("actual checked canonical external sort initialization edge")
    }
    actual,e:=q.actualStockPackage("sort")
    if e!=nil||actual!=checked{t.Fatal("actual stock package identity",e)}

    // Pin complete physical production inventory of the selected
    // official SDK package, including the non-selected generator.
    // This authenticates source only and conveys no ownership.
    spec:=typedIRStockInventorySpec{path:"sort",name:"sort",
        selected:[]string{"search.go","slice.go","sort.go","zsortfunc.go","zsortinterface.go"},
        sources:map[string]string{
            "gen_sort_variants.go":"0c2986c0c298521ccace8efceb71d6d3703f58b1b2aaefea1c335b87054dc207",
            "search.go":"78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686",
            "slice.go":"842b1095d5a97a239e0d88726de1e7a7bbcf5bb7417e2d6a4dd7706dd6645ae9",
            "sort.go":"100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1",
            "zsortfunc.go":"35cdbcbc3a63372e12eebc815c249adfd420e9d783a99b0405998a7ccb00ac1a",
            "zsortinterface.go":"8978a49cc4174b0c35a84a2ddf73175d41254eb340ebeda29f21d3e546088a3b",
        }}
    profile:=p.StockProfile
    receipt,e:=authenticateTypedIRStockInventory(profile,spec)
    if e!=nil||receipt==nil||receipt.profile!=profile||receipt.path!="sort"{
        t.Fatal("actual selected physical stock sort inventory",e)
    }
    if !typedIRStockInventorySameSet(strings.Split(receipt.goOrder,"\x00"),spec.selected)||
        !typedIRStockInventorySameSet(strings.Split(receipt.compiledOrder,"\x00"),spec.selected)||
        receipt.ignoredOrder!="gen_sort_variants.go"{
        t.Fatal("actual independent selected, compiled and ignored source inventories")
    }
    selectedImports:=map[string]bool{}
    generators:=0
    for _,name:=range spec.selected{
        filename:=filepath.Join(receipt.dir,name)
        f,e:=parser.ParseFile(token.NewFileSet(),filename,nil,parser.ParseComments|parser.SkipObjectResolution)
        if e!=nil||f.Name==nil||f.Name.Name!="sort"{t.Fatal("actual selected canonical source",name,e)}
        for _,edge:=range f.Imports{
            path,e:=strconv.Unquote(edge.Path.Value)
            if e!=nil||path==""{t.Fatal("actual selected stock dependency edge",name,e)}
            selectedImports[path]=true
        }
        for _,decl:=range f.Decls{
            switch d:=decl.(type){
            case *ast.GenDecl:
                if d.Tok!=token.CONST&&d.Tok!=token.TYPE&&d.Tok!=token.IMPORT{
                    t.Fatal("unexpected actual selected sort package variable/declaration",name,d.Tok)
                }
            case *ast.FuncDecl:
                if d.Name==nil||d.Body==nil||(d.Recv==nil&&d.Name.Name=="init"){
                    t.Fatal("unexpected actual selected sort initializer/bodyless declaration",name)
                }
            default:t.Fatal("unexpected actual selected sort declaration",name)
            }
        }
        for _,group:=range f.Comments{for _,c:=range group.List{
            if strings.HasPrefix(c.Text,"//go:"){
                if name!="sort.go"||c.Text!="//go:generate go run gen_sort_variants.go"{
                    t.Fatal("unexpected actual selected stock directive",name,c.Text)
                }
                generators++
            }
        }}
    }
    if generators!=1||len(selectedImports)!=3||!selectedImports["internal/reflectlite"]||
        !selectedImports["math/bits"]||!selectedImports["slices"]{
        t.Fatal("actual selected source dependency census",selectedImports)
    }
    metadata,ok:=profile.packages["sort"]
    if !ok||!typedIRStockInventorySameSet(metadata.Imports,[]string{"internal/reflectlite","math/bits","slices"}){
        t.Fatal("actual Go-list direct startup dependency census")
    }
    // Walk the actual selected metadata dependency graph, without
    // treating a metadata edge as a checked initializer receipt.
    // The first direct dependency is still unowned by the existing
    // no-work startup class. Do not parse or authorize nested foreign
    // or generated code, and do not run any initializer.
    complete:=map[string]bool{}
    active:=map[string]bool{}
    var walk func(string)
    walk=func(path string){
        if active[path]{t.Fatal("cycle in actual selected stock metadata",path)}
        if complete[path]{return}
        active[path]=true
        m,ok:=profile.packages[path]
        if !ok||!m.Standard||!m.Goroot||m.ImportPath!=path||m.ForTest!=""{
            t.Fatal("missing exact selected standard startup metadata",path)
        }
        if path!="unsafe"&&m.Export==""{t.Fatal("missing actual checked stock export metadata",path)}
        for _,child:=range m.Imports{walk(child)}
        delete(active,path);complete[path]=true
    }
    walk("sort")
    // The compiled export-data types.Package can name dependencies
    // needed by exported types through a transitive package. These
    // are not direct source initialization edges. The actual selected
    // input measured cmp here; authenticate its transitive metadata
    // route while preserving the exact independent direct AST census.
    checkedRefs:=map[string]bool{}
    for _,dep:=range checked.Imports(){
        if dep==nil||dep.Path()=="sort"||!complete[dep.Path()]||checkedRefs[dep.Path()]{
            t.Fatal("unexpected checked sort export dependency outside selected closure",dep)
        }
        if dep.Path()=="unsafe"&&dep!=types.Unsafe{t.Fatal("different checked unsafe pseudo-package")}
        if p.packageIDs[dep]!=0||!p.StockPaths[dep.Path()]{t.Fatal("unexpected checked export dependency owner",dep)}
        checkedRefs[dep.Path()]=true
    }
    if !checkedRefs["cmp"]||selectedImports["cmp"]||!complete["cmp"]{
        t.Fatal("missing measured checked transitive export reference without direct startup edge")
    }
    for _,path:=range metadata.Imports{
        if !complete[path]{t.Fatal("missing actual direct dependency closure",path)}
        m:=profile.packages[path]
        if len(m.GoFiles)==0||len(profile.compiledGoFiles[path])==0{t.Fatal("missing actual direct selected source metadata",path)}
    }

    // This is an explicit attempt to apply the existing source-only
    // receipt validator to actual sort, not registration or a waiver.
    // It must correctly stop on the actual dependency edge. No new
    // startup receipt is installed and no generated output is made.
    node,e:=authenticateTypedIRStockNoopNode(q,profile,checked,spec)
    if e==nil||node!=nil||e.Error()!="stock no-work startup has an unowned dependency: sort"{
        t.Fatalf("different actual existing no-work receipt result: %v",e)
    }
    if q.stock.noopStartup.registered("sort")||q.ownsStandardImport(owner.Type,checked){
        t.Fatal("unexpected ownership of actual sort import")
    }
    if len(p.Compiler.files["src/go/main.rs"])!=0{t.Fatal("unexpected generated source")}
    same,e:=os.ReadFile(filepath.Join(root,"main.go"))
    if e!=nil||string(same)!=source{t.Fatal("actual unchanged authored source",e)}
}
