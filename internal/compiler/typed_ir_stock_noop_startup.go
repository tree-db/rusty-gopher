package compiler

// Independently authenticated no-work startup for explicitly registered
// pure stock packages. A startup receipt is not a callable or global
// provider. Only the actual checked direct import edge may consume it.
// This first reusable class requires no package variables, init functions,
// foreign linkage, or direct dependencies. Other startup classes need
// separate semantic ownership of their initialization and dependencies.

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
)

type typedIRStockNoopNode struct {
    owner *types.Package
    inventory *typedIRStockInventoryReceipt
}
type typedIRStockNoopEdge struct {
    source IRPackageID
    owner, dep *types.Package
}
type typedIRStockNoopStartup struct {
    program *IRProgram
    planner *typedIRInterfacePlanner
    profile *typedIRStockProfile
    specs map[string]typedIRStockInventorySpec
    nodes map[string]*typedIRStockNoopNode
    edges map[typedIRStockNoopEdge]bool
}

func typedIRStockNoopFile(name, filename string, raw []byte) error {
    file,err:=parser.ParseFile(token.NewFileSet(),filename,raw,parser.ParseComments|parser.SkipObjectResolution)
    if err!=nil{return err}
    if file.Name==nil||file.Name.Name!=name||len(file.Imports)!=0{
        return fmt.Errorf("stock no-work startup must have the checked package name and no imports")
    }
    // An ordinary build constraint has already been resolved by the
    // same selected/compiled inventory receipt. Other directives need
    // their own explicit semantics rather than inferred no-work status.
    for _,group:=range file.Comments{
        for _,c:=range group.List{
            if strings.HasPrefix(c.Text,"//go:")&&!strings.HasPrefix(c.Text,"//go:build "){
                return fmt.Errorf("stock no-work startup has an unmodeled Go directive")
            }
        }
    }
    for _,decl:=range file.Decls{
        switch d:=decl.(type){
        case *ast.GenDecl:
            // Even a zero-only global or blank-variable interface
            // assertion is deliberately outside this initial class.
            if d.Tok!=token.CONST&&d.Tok!=token.TYPE{
                return fmt.Errorf("stock no-work startup has a package variable or other declaration")
            }
        case *ast.FuncDecl:
            if d.Name==nil||d.Body==nil||(d.Recv==nil&&d.Name.Name=="init"){
                return fmt.Errorf("stock no-work startup has an initializer or bodyless declaration")
            }
        default:return fmt.Errorf("stock no-work startup has an unmodeled declaration")
        }
    }
    return nil
}

func authenticateTypedIRStockNoopNode(q *typedIRInterfacePlanner,profile *typedIRStockProfile,dep *types.Package,spec typedIRStockInventorySpec)(*typedIRStockNoopNode,error){
    p:=q.program
    if dep==nil||dep.Path()!=spec.path||dep.Name()!=spec.name||!dep.Complete()||
        p.packageIDs[dep]!=0||!p.StockPaths[spec.path]{
        return nil,fmt.Errorf("stock no-work startup lacks its complete actual checked package identity: %s",spec.path)
    }
    actual,err:=q.actualStockPackage(spec.path);if err!=nil{return nil,err}
    if actual!=dep{return nil,fmt.Errorf("different actual stock no-work package identity: %s",spec.path)}
    metadata,ok:=profile.packages[spec.path]
    if !ok||len(metadata.Imports)!=0||len(metadata.ImportMap)!=0||len(dep.Imports())!=0{
        return nil,fmt.Errorf("stock no-work startup has an unowned dependency: %s",spec.path)
    }
    for _,name:=range dep.Scope().Names(){
        if _,ok:=dep.Scope().Lookup(name).(*types.Var);ok{
            return nil,fmt.Errorf("stock no-work startup has a checked package variable: %s",spec.path)
        }
    }
    inventory,err:=authenticateTypedIRStockInventory(profile,spec)
    if err!=nil{return nil,err}
    // Parse the actual selected physical source again, checking the
    // exact same byte pins before using the syntax as semantic evidence.
    // Ignored alternatives are already covered by the inventory.
    for _,name:=range strings.Split(inventory.goOrder,"\x00"){
        filename:=filepath.Join(inventory.dir,name)
        actual,err:=filepath.EvalSymlinks(filename)
        if err!=nil||actual!=filename{return nil,fmt.Errorf("noncanonical stock no-work source: %s/%s",spec.path,name)}
        info,err:=os.Lstat(filename)
        if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("nonregular stock no-work source: %s/%s",spec.path,name)}
        raw,err:=os.ReadFile(filename);if err!=nil{return nil,err}
        if fmt.Sprintf("%x",sha256.Sum256(raw))!=spec.sources[name]{
            return nil,fmt.Errorf("stock no-work source changed: %s/%s",spec.path,name)
        }
        if err=typedIRStockNoopFile(spec.name,filename,raw);err!=nil{
            return nil,fmt.Errorf("stock no-work startup %s/%s: %w",spec.path,name,err)
        }
    }
    return &typedIRStockNoopNode{owner:dep,inventory:inventory},nil
}

func prepareTypedIRStockNoopStartup(q *typedIRInterfacePlanner,profile *typedIRStockProfile,specs ...typedIRStockInventorySpec)(*typedIRStockNoopStartup,error){
    if q==nil||q.program==nil||len(q.program.Packages)==0||profile==nil||q.program.StockProfile!=profile{
        return nil,fmt.Errorf("missing actual typed stock no-work startup owner")
    }
    p:=q.program
    s:=&typedIRStockNoopStartup{program:p,planner:q,profile:profile,
        specs:map[string]typedIRStockInventorySpec{},nodes:map[string]*typedIRStockNoopNode{},edges:map[typedIRStockNoopEdge]bool{}}
    for _,spec:=range specs{
        if spec.path==""||spec.name==""||len(spec.sources)==0||len(spec.selected)==0{
            return nil,fmt.Errorf("incomplete registered stock no-work startup descriptor")
        }
        if _,exists:=s.specs[spec.path];exists{return nil,fmt.Errorf("duplicate stock no-work startup descriptor")}
        copySpec:=typedIRStockInventorySpec{path:spec.path,name:spec.name,
            selected:append([]string(nil),spec.selected...),sources:map[string]string{}}
        for name,sum:=range spec.sources{copySpec.sources[name]=sum}
        s.specs[spec.path]=copySpec
    }
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||p.packageIDs[pkg.Source.Type]!=pkg.ID{
            return nil,fmt.Errorf("missing actual source import owner in stock no-work preparation")
        }
        source:=pkg.Source.Type
        for _,dep:=range source.Imports(){
            if dep==nil{return nil,fmt.Errorf("missing actual checked dependency in no-work preparation")}
            if p.packageIDs[dep]!=0{continue} // an actual translated package owns its source initializer
            spec,claimed:=s.specs[dep.Path()]
            if !claimed{continue}
            node:=s.nodes[spec.path]
            if node==nil{
                var err error
                node,err=authenticateTypedIRStockNoopNode(q,profile,dep,spec)
                if err!=nil{return nil,err}
                s.nodes[spec.path]=node
            }
            if node.owner!=dep{return nil,fmt.Errorf("different checked stock no-work import identity: %s",spec.path)}
            s.edges[typedIRStockNoopEdge{source:pkg.ID,owner:source,dep:dep}]=true
        }
    }
    return s,nil
}

func(s *typedIRStockNoopStartup) registered(path string)bool{
    if s==nil{return false}
    _,ok:=s.specs[path];return ok
}

func(s *typedIRStockNoopStartup) owns(p *IRProgram,q *typedIRInterfacePlanner,source,dep *types.Package)bool{
    if s==nil||p==nil||q==nil||source==nil||dep==nil||s.program!=p||s.planner!=q||
        p.StockProfile!=s.profile||q.program!=p||p.packageIDs[source]==0||p.packageIDs[dep]!=0||
        !p.StockPaths[dep.Path()]||!s.registered(dep.Path()){
        return false
    }
    node:=s.nodes[dep.Path()]
    if node==nil||node.owner!=dep||node.inventory==nil||node.inventory.profile!=s.profile||
        !s.edges[typedIRStockNoopEdge{source:p.packageIDs[source],owner:source,dep:dep}]{return false}
    for _,actual:=range source.Imports(){if actual==dep{return true}}
    return false
}

func(s *typedIRStockNoopStartup) same(other *typedIRStockNoopStartup)bool{
    if s==nil||other==nil{return s==other}
    if s.program!=other.program||s.planner!=other.planner||s.profile!=other.profile||
        len(s.nodes)!=len(other.nodes)||len(s.edges)!=len(other.edges)||len(s.specs)!=len(other.specs){return false}
    for path,a:=range s.nodes{
        b:=other.nodes[path]
        if b==nil||a.owner!=b.owner||!a.inventory.same(b.inventory){return false}
    }
    for edge:=range s.edges{if !other.edges[edge]{return false}}
    for path,a:=range s.specs{
        b,ok:=other.specs[path]
        if !ok||a.name!=b.name||strings.Join(a.selected,"\x00")!=strings.Join(b.selected,"\x00")||len(a.sources)!=len(b.sources){return false}
        for name,sum:=range a.sources{if b.sources[name]!=sum{return false}}
    }
    return true
}

type typedIRStockNoopPackageReceipt struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Selected []string `json:"selected_go_files"`
    Compiled []string `json:"compiled_go_files"`
    Ignored []string `json:"ignored_go_files"`
    Sources map[string]string `json:"production_sha256"`
}
type typedIRStockNoopEdgeReceipt struct {
    Source IRPackageID `json:"source_package_id"`
    SourcePath string `json:"source_path"`
    Dependency string `json:"stock_dependency"`
}

// Reauthenticate before any generated output is published. The receipt
// records exact direct source edges and actual selected inventory, not a
// fabricated initializer count or a claim that stock functions are lowered.
func(s *typedIRStockNoopStartup) finalReceipt(p *IRProgram,q *typedIRInterfacePlanner)([]byte,error){
    if s==nil||p==nil||q==nil||s.program!=p||s.planner!=q||s.profile!=p.StockProfile{
        return nil,fmt.Errorf("different final typed stock no-work startup owner")
    }
    paths:=make([]string,0,len(s.specs));for path:=range s.specs{paths=append(paths,path)};sort.Strings(paths)
    specs:=make([]typedIRStockInventorySpec,0,len(paths));for _,path:=range paths{specs=append(specs,s.specs[path])}
    current,err:=prepareTypedIRStockNoopStartup(q,s.profile,specs...)
    if err!=nil{return nil,err}
    if !s.same(current){return nil,fmt.Errorf("different final typed stock no-work startup receipt")}
    if len(s.edges)==0{return nil,nil}
    split:=func(order string)[]string{if order==""{return []string{}};return strings.Split(order,"\x00")}
    packages:=[]typedIRStockNoopPackageReceipt{}
    for _,path:=range paths{
        node:=s.nodes[path];if node==nil{continue}
        x,spec:=node.inventory,s.specs[path]
        packages=append(packages,typedIRStockNoopPackageReceipt{Path:path,Name:spec.name,
            Selected:split(x.goOrder),Compiled:split(x.compiledOrder),Ignored:split(x.ignoredOrder),Sources:spec.sources})
    }
    edges:=[]typedIRStockNoopEdgeReceipt{}
    for edge:=range s.edges{
        if !s.owns(p,q,edge.owner,edge.dep){return nil,fmt.Errorf("lost actual stock no-work source import edge")}
        edges=append(edges,typedIRStockNoopEdgeReceipt{Source:edge.source,SourcePath:edge.owner.Path(),Dependency:edge.dep.Path()})
    }
    sort.Slice(edges,func(i,j int)bool{
        if edges[i].Source!=edges[j].Source{return edges[i].Source<edges[j].Source}
        return edges[i].Dependency<edges[j].Dependency
    })
    raw,err:=json.MarshalIndent(struct{
        Schema string `json:"schema"`
        GoVersion string `json:"go_version"`
        GoOS string `json:"goos"`
        GoArch string `json:"goarch"`
        EffectiveGoFlags string `json:"effective_goflags"`
        Packages []typedIRStockNoopPackageReceipt `json:"packages"`
        Edges []typedIRStockNoopEdgeReceipt `json:"direct_import_edges"`
    }{"go2rust-stock-noop-init/v1",s.profile.GoVersion,s.profile.GoOS,s.profile.GoArch,s.profile.GoFlags,packages,edges},"","  ")
    if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}
