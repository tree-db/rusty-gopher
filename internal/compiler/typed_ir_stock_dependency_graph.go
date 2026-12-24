package compiler

// A selected stock *source* dependency graph is independent of callable
// provider ownership and runtime initialization ownership. In Go 1.26.3
// gcimporter fills an exported package's Imports with the transitive
// packages it loaded (go/internal/gcimporter/ureader.go), not the precise
// direct source import list. Use pinned actual selected files plus the
// same go-list metadata for edges; use the canonical importer only for
// checked object identity. This helper grants no ownsStandardImport
// permission and does not execute, erase, or fabricate startup actions.

import (
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
)

// One registered source inventory, not a package-wide provider.
// hash's selected source has type declarations and a real io import;
// the graph proof below does not special-case hash or io.
func typedIRStockHashSourceSpec() typedIRStockInventorySpec {
    return typedIRStockInventorySpec{path:"hash",name:"hash",selected:[]string{"hash.go"},
        sources:map[string]string{"hash.go":"2784a10b0be2f58c2a0157a5457df5a8e3ad4dfebce5dfb118b7df22ab812776"}}
}

type typedIRStockStartupImportSite struct {
    file string
    offset int
    spelling, name, path string
    target *types.Package
}

type typedIRStockStartupLocalSite struct {
    file string
    offset int
    kind, name string
}

type typedIRStockStartupSourceNode struct {
    owner *types.Package
    spec typedIRStockInventorySpec
    inventory *typedIRStockInventoryReceipt
    imports []typedIRStockStartupImportSite
    deps []*types.Package // unique actual direct source edges, sorted by path
    local []typedIRStockStartupLocalSite // variable/explicit-init census, NOT Go InitOrder
    blockers []typedIRStockStartupLocalSite // unsupported directives/linkage
}

func(n *typedIRStockStartupSourceNode) noLocalInit() bool {
    return n!=nil && n.owner!=nil && n.inventory!=nil &&
        len(n.local)==0 && len(n.blockers)==0
}

type typedIRStockStartupRoot struct {
    source IRPackageID
    file IRFileID
    span IRSpan
    owner, dep *types.Package
    syntax *ast.ImportSpec // the actual checked local source, not a new parse
}

type typedIRStockDependencyGraph struct {
    program *IRProgram
    planner *typedIRInterfacePlanner
    profile *typedIRStockProfile
    specs map[string]typedIRStockInventorySpec
    roots []typedIRStockStartupRoot
    owners map[string]*types.Package
    nodes map[string]*typedIRStockStartupSourceNode
    unresolved map[string]*types.Package // actual dependency without source proof
    // Dependency-first order only when the entire registered source
    // closure is represented. It is not an execution/init plan.
    order []string
}

func typedIRStockStartupCopySpec(s typedIRStockInventorySpec) typedIRStockInventorySpec {
    out:=typedIRStockInventorySpec{path:s.path,name:s.name,selected:append([]string(nil),s.selected...),sources:map[string]string{}}
    for name,sum:=range s.sources {out.sources[name]=sum}
    return out
}

func typedIRStockStartupSameSpec(a,b typedIRStockInventorySpec) bool {
    if a.path!=b.path || a.name!=b.name || strings.Join(a.selected,"\x00")!=strings.Join(b.selected,"\x00") ||
        len(a.sources)!=len(b.sources) {return false}
    for name,sum:=range a.sources {if b.sources[name]!=sum{return false}}
    return true
}

// Only this program's existing loader importer may supply a package
// object, including a direct source dependency omitted from (or merely
// reached transitively by) an export-data import list. Compare all
// already visible objects with the result; never install a second
// source-checker object or infer a direct edge from export reachability.
func(g *typedIRStockDependencyGraph) canonicalOwner(path string) (*types.Package,error) {
    p:=g.program
    if p==nil||p.Compiler==nil||p.Compiler.ext==nil||path==""||
        !p.StockPaths[path]||p.StockProfile!=g.profile {
        return nil,fmt.Errorf("stock startup lacks actual selected import owner: %s",path)
    }
    meta,ok:=g.profile.packages[path]
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.Name==""||meta.ForTest!=""||
        (path!="unsafe"&&meta.Export=="") {
        return nil,fmt.Errorf("stock startup lacks actual selected export metadata: %s",path)
    }
    visible,err:=g.planner.actualStockPackage(path);if err!=nil{return nil,err}
    actual,err:=p.Compiler.ext.Import(path);if err!=nil{return nil,err}
    if actual==nil||actual.Path()!=path||actual.Name()!=meta.Name||!actual.Complete()||
        p.packageIDs[actual]!=0||(visible!=nil&&visible!=actual)||
        (path=="unsafe"&&actual!=types.Unsafe) {
        return nil,fmt.Errorf("different actual stock startup type identity: %s",path)
    }
    visible,err=g.planner.actualStockPackage(path);if err!=nil{return nil,err}
    if visible!=nil&&visible!=actual {
        return nil,fmt.Errorf("different final stock startup type identity: %s",path)
    }
    if old:=g.owners[path];old!=nil&&old!=actual {
        return nil,fmt.Errorf("conflicting actual stock startup owner: %s",path)
    }
    g.owners[path]=actual
    return actual,nil
}

// Complete exact selected pure-Go inventory is a prerequisite. An
// import map is interpreted only at its real selected physical source
// use and checked against the actual listed direct dependency union.
// Blank and type-only imports are retained alike. This is a source
// dependency proof, not a use census of callable IR.
func(g *typedIRStockDependencyGraph) sourceNode(owner *types.Package,spec typedIRStockInventorySpec) (*typedIRStockStartupSourceNode,error) {
    if owner==nil||owner.Path()!=spec.path||owner.Name()!=spec.name||g.owners[spec.path]!=owner {
        return nil,fmt.Errorf("missing canonical selected stock startup node")
    }
    inventory,err:=authenticateTypedIRStockInventory(g.profile,spec);if err!=nil{return nil,err}
    metadata,ok:=g.profile.packages[spec.path]
    if !ok{return nil,fmt.Errorf("missing actual selected stock startup metadata")}
    n:=&typedIRStockStartupSourceNode{owner:owner,spec:typedIRStockStartupCopySpec(spec),inventory:inventory}
    fset:=token.NewFileSet()
    deps:=map[string]*types.Package{}
    usedMap:=map[string]bool{}
    declaredVars:=map[string]bool{}
    for _,name:=range strings.Split(inventory.goOrder,"\x00") {
        raw,err:=typedIRPrivateInitReadPinned(inventory.dir,name,spec.sources[name]);if err!=nil{return nil,err}
        file,err:=parser.ParseFile(fset,filepath.Join(inventory.dir,name),raw,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err}
        if file.Name==nil||file.Name.Name!=spec.name{return nil,fmt.Errorf("different selected stock startup package declaration")}
        offset:=func(pos token.Pos) int {return fset.PositionFor(pos,false).Offset}
        for _,im:=range file.Imports {
            rawPath,err:=strconv.Unquote(im.Path.Value)
            if err!=nil||rawPath==""{return nil,fmt.Errorf("invalid selected stock direct source import")}
            targetPath:=rawPath
            if target,exists:=metadata.ImportMap[rawPath];exists {
                if target==""{return nil,fmt.Errorf("empty actual stock source import mapping")}
                targetPath=target;usedMap[rawPath]=true
            }
            dep,err:=g.canonicalOwner(targetPath);if err!=nil{return nil,err}
            if dep==owner || (deps[targetPath]!=nil&&deps[targetPath]!=dep) {
                return nil,fmt.Errorf("different or cyclic actual stock source import: %s",targetPath)
            }
            deps[targetPath]=dep
            alias:="";if im.Name!=nil{alias=im.Name.Name}
            n.imports=append(n.imports,typedIRStockStartupImportSite{name,offset(im.Pos()),rawPath,alias,targetPath,dep})
        }
        for _,group:=range file.Comments {
            for _,comment:=range group.List {
                if strings.HasPrefix(comment.Text,"//go:")&&!strings.HasPrefix(comment.Text,"//go:build ") {
                    n.blockers=append(n.blockers,typedIRStockStartupLocalSite{name,offset(comment.Pos()),"directive",comment.Text})
                }
            }
        }
        for _,decl:=range file.Decls {
            switch d:=decl.(type) {
            case *ast.GenDecl:
                switch d.Tok {
                case token.IMPORT,token.CONST,token.TYPE:
                case token.VAR:
                    for _,raw:=range d.Specs {
                        v,ok:=raw.(*ast.ValueSpec)
                        if !ok||len(v.Names)==0{return nil,fmt.Errorf("invalid selected stock package variable")}
                        for _,id:=range v.Names {
                            declaredVars[id.Name]=true
                            n.local=append(n.local,typedIRStockStartupLocalSite{name,offset(id.Pos()),"variable",id.Name})
                        }
                    }
                default:return nil,fmt.Errorf("unmodeled selected stock package declaration")
                }
            case *ast.FuncDecl:
                if d.Name==nil{return nil,fmt.Errorf("missing selected stock function name")}
                if d.Recv==nil&&d.Name.Name=="init" {
                    n.local=append(n.local,typedIRStockStartupLocalSite{name,offset(d.Name.Pos()),"init",d.Name.Name})
                }
                if d.Body==nil {
                    n.blockers=append(n.blockers,typedIRStockStartupLocalSite{name,offset(d.Name.Pos()),"bodyless",d.Name.Name})
                }
            default:return nil,fmt.Errorf("unmodeled selected stock package declaration")
            }
        }
    }
    if len(usedMap)!=len(metadata.ImportMap) {
        return nil,fmt.Errorf("selected stock startup import mapping differs from physical source")
    }
    paths:=make([]string,0,len(deps));for path:=range deps{paths=append(paths,path)};sort.Strings(paths)
    if !typedIRStockInventorySameSet(paths,metadata.Imports) {
        return nil,fmt.Errorf("selected stock startup direct imports differ from physical source: %s",spec.path)
    }
    for _,path:=range paths{n.deps=append(n.deps,deps[path])}
    // The export package scope can omit private and blank variables.
    // Its visible variables may not contradict the selected source
    // census. Source syntax, not absence from exports, proves no locals.
    for _,name:=range owner.Scope().Names() {
        if v,ok:=owner.Scope().Lookup(name).(*types.Var);ok {
            if v.Pkg()!=owner||!declaredVars[name] {
                return nil,fmt.Errorf("checked stock startup variable differs from selected source: %s.%s",spec.path,name)
            }
        }
    }
    return n,nil
}

func(g *typedIRStockDependencyGraph) visit(owner *types.Package,active map[string]bool) error {
    if owner==nil||g.owners[owner.Path()]!=owner{return fmt.Errorf("missing actual dependency graph owner")}
    path:=owner.Path()
    if active[path]{return fmt.Errorf("cyclic actual stock source dependency: %s",path)}
    if g.nodes[path]!=nil || g.unresolved[path]!=nil{return nil}
    spec,registered:=g.specs[path]
    if !registered {
        // A real unregistered dependency is a remaining obligation,
        // not a harmless leaf, even if its export has only interfaces.
        g.unresolved[path]=owner
        return nil
    }
    n,err:=g.sourceNode(owner,spec);if err!=nil{return err}
    g.nodes[path]=n
    active[path]=true
    for _,dep:=range n.deps {if err:=g.visit(dep,active);err!=nil{return err}}
    delete(active,path)
    return nil
}

// Go package initialization chooses the first still-uninitialized
// package in import-path order whose imported packages are initialized.
// Produce that order for a fully represented source dependency graph.
// Real actions and process/runtime baseline proof remain separate.
func(g *typedIRStockDependencyGraph) completeSourceOrder() ([]string,error) {
    if len(g.unresolved)!=0{return nil,nil}
    paths:=make([]string,0,len(g.nodes));for path:=range g.nodes{paths=append(paths,path)};sort.Strings(paths)
    done:=map[string]bool{}
    var out []string
    for len(out)<len(paths) {
        selected:=""
        for _,path:=range paths {
            if done[path]{continue}
            ready:=true
            for _,dep:=range g.nodes[path].deps {
                if !done[dep.Path()] {ready=false;break}
            }
            if ready{selected=path;break}
        }
        if selected==""{return nil,fmt.Errorf("incomplete or cyclic actual selected stock source graph")}
        done[selected]=true
        out=append(out,selected)
    }
    return out,nil
}

// Each root is an actual checked local ImportSpec. No provider call
// or manifest spelling can invent a source root. Registered source
// nodes reachable through another registered source node are merged
// by the same canonical owner and inventory. The caller may inspect
// local init obligations but cannot consume this as operation or
// initialization authority.
func prepareTypedIRStockDependencyGraph(q *typedIRInterfacePlanner,profile *typedIRStockProfile,
    specs ...typedIRStockInventorySpec) (*typedIRStockDependencyGraph,error) {
    if q==nil||q.program==nil||q.program.Compiler==nil||q.program.Compiler.ext==nil||
        profile==nil||q.program.StockProfile!=profile||len(q.program.Packages)<2 {
        return nil,fmt.Errorf("missing actual stock source dependency graph owner")
    }
    p:=q.program
    g:=&typedIRStockDependencyGraph{program:p,planner:q,profile:profile,
        specs:map[string]typedIRStockInventorySpec{},owners:map[string]*types.Package{},
        nodes:map[string]*typedIRStockStartupSourceNode{},unresolved:map[string]*types.Package{}}
    for _,spec:=range specs {
        if spec.path==""||spec.name==""||len(spec.selected)==0||len(spec.sources)==0||g.specs[spec.path].path!="" {
            return nil,fmt.Errorf("invalid registered stock startup source inventory")
        }
        g.specs[spec.path]=typedIRStockStartupCopySpec(spec)
    }
    for _,pkg:=range p.Packages[1:] {
        if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||p.packageIDs[pkg.Source.Type]!=pkg.ID {
            return nil,fmt.Errorf("missing actual checked local stock dependency root")
        }
        source:=pkg.Source
        direct:=map[*types.Package]bool{}
        for _,dep:=range source.Type.Imports() {
            if dep==nil{return nil,fmt.Errorf("missing actual local direct source dependency")}
            if _,registered:=g.specs[dep.Path()];!registered{continue}
            if p.packageIDs[dep]!=0{return nil,fmt.Errorf("registered stock dependency is an actual local package")}
            actual,err:=g.canonicalOwner(dep.Path());if err!=nil{return nil,err}
            if actual!=dep{return nil,fmt.Errorf("different actual checked local stock dependency")}
            direct[dep]=true
        }
        if len(direct)==0{continue}
        found:=map[*types.Package]bool{}
        for _,fid:=range pkg.Files {
            if fid==0||int(fid)>=len(p.Files)||p.Files[fid].Package!=pkg.ID||p.Files[fid].AST==nil {
                return nil,fmt.Errorf("missing actual local source import file")
            }
            file:=p.Files[fid].AST
            for _,im:=range file.Imports {
                importer:=source.Info.PkgNameOf(im)
                if importer==nil||importer.Imported()==nil{return nil,fmt.Errorf("missing checked local package import identity")}
                dep:=importer.Imported()
                if !direct[dep]{continue}
                raw,err:=strconv.Unquote(im.Path.Value);if err!=nil{return nil,err}
                if mapped:=source.ImportMap[raw];mapped!=""{raw=mapped}
                if raw!=dep.Path(){return nil,fmt.Errorf("different actual local stock import mapping")}
                span:=p.Span(fid,im)
                if span.File!=fid||span.End<=span.Start{return nil,fmt.Errorf("missing exact local stock import source span")}
                found[dep]=true
                g.roots=append(g.roots,typedIRStockStartupRoot{pkg.ID,fid,span,source.Type,dep,im})
            }
        }
        for dep:=range direct {if !found[dep]{return nil,fmt.Errorf("actual stock dependency lacks checked physical local import")}}
    }
    for _,root:=range g.roots {
        if err:=g.visit(root.dep,map[string]bool{});err!=nil{return nil,err}
    }
    order,err:=g.completeSourceOrder();if err!=nil{return nil,err}
    g.order=order
    return g,nil
}

func(g *typedIRStockDependencyGraph) allNodesNoLocalInit() bool {
    if g==nil||len(g.roots)==0||len(g.unresolved)!=0||len(g.nodes)!=len(g.order){return false}
    for _,n:=range g.nodes{if !n.noLocalInit(){return false}}
    return true // source facts only; no runtime/process baseline claim
}

func(a *typedIRStockStartupSourceNode) same(b *typedIRStockStartupSourceNode) bool {
    if a==nil||b==nil||a.owner!=b.owner||!a.inventory.same(b.inventory)||
        !typedIRStockStartupSameSpec(a.spec,b.spec)||len(a.imports)!=len(b.imports)||
        len(a.deps)!=len(b.deps)||len(a.local)!=len(b.local)||len(a.blockers)!=len(b.blockers){return false}
    for j,x:=range a.imports{if x!=b.imports[j]{return false}}
    for j,x:=range a.deps{if x!=b.deps[j]{return false}}
    for j,x:=range a.local{if x!=b.local[j]{return false}}
    for j,x:=range a.blockers{if x!=b.blockers[j]{return false}}
    return true
}

func(g *typedIRStockDependencyGraph) same(other *typedIRStockDependencyGraph) bool {
    if g==nil||other==nil{return g==other}
    if g.program!=other.program||g.planner!=other.planner||g.profile!=other.profile||
        len(g.specs)!=len(other.specs)||len(g.roots)!=len(other.roots)||
        len(g.owners)!=len(other.owners)||len(g.nodes)!=len(other.nodes)||
        len(g.unresolved)!=len(other.unresolved)||strings.Join(g.order,"\x00")!=strings.Join(other.order,"\x00"){return false}
    for path,spec:=range g.specs{if !typedIRStockStartupSameSpec(spec,other.specs[path]){return false}}
    for j,root:=range g.roots{if root!=other.roots[j]{return false}}
    for path,owner:=range g.owners{if other.owners[path]!=owner{return false}}
    for path,node:=range g.nodes{if !node.same(other.nodes[path]){return false}}
    for path,owner:=range g.unresolved{if other.unresolved[path]!=owner{return false}}
    return true
}

// Rebuild only from the same final program, physical selected files,
// loaded metadata and actual canonical importer; no startup grant.
func(g *typedIRStockDependencyGraph) revalidateSource() error {
    if g==nil||g.program==nil||g.planner==nil||g.planner.program!=g.program||g.profile!=g.program.StockProfile {
        return fmt.Errorf("different actual final stock source dependency owner")
    }
    paths:=make([]string,0,len(g.specs));for path:=range g.specs{paths=append(paths,path)};sort.Strings(paths)
    specs:=make([]typedIRStockInventorySpec,0,len(paths));for _,path:=range paths{specs=append(specs,g.specs[path])}
    now,err:=prepareTypedIRStockDependencyGraph(g.planner,g.profile,specs...);if err!=nil{return err}
    if !g.same(now){return fmt.Errorf("different final actual stock source dependency graph")}
    return nil
}
