package compiler

// Identify actual selected source initialization effects that allocate
// immutable *errors.errorString roots. This is a partial effect proof,
// NOT a package startup/operation grant. The selected dependency graph,
// unhandled init variables/functions and unknown provider effects remain
// separate obligations. A source variable is also not immutable merely
// because its current payload is an immutable private error value.

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "sort"
    "strings"
)

func typedIRStockErrorsSourceSpec() typedIRStockInventorySpec {
    return typedIRStockInventorySpec{path:"errors",name:"errors",selected:[]string{"errors.go","join.go","wrap.go"},
        sources:map[string]string{
            "errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e",
            "join.go":"87da7c120f71d17e37f110ae1dc6af6493ec841a22ee825e13a6a8024a014dba",
            "wrap.go":"098116636610ae87dd80e49c4dbe6a2b6c37918d7e1af35ded005be621d68a40",
        }}
}

// A source checker is deliberately separate from the canonical exported
// package owner. Its private declarations and actual InitOrder are
// proof evidence only. Its imports are the SAME checked stock dependency
// objects already authenticated by the selected source dependency graph.
// No second source-checker type/object is installed in the IR.
type typedIRCheckedStockStartupSource struct {
    graph *typedIRStockDependencyGraph
    node *typedIRStockStartupSourceNode
    owner, checked *types.Package
    fs *token.FileSet
    files []*ast.File
    info *types.Info
}
type typedIRStartupSourceImporter map[string]*types.Package
func(i typedIRStartupSourceImporter) Import(path string) (*types.Package,error) {
    dep:=i[path]
    if dep==nil||!dep.Complete(){return nil,fmt.Errorf("unowned actual selected stock source import: %s",path)}
    return dep,nil
}
func checkTypedIRStockStartupSource(g *typedIRStockDependencyGraph,owner *types.Package) (*typedIRCheckedStockStartupSource,error) {
    if g==nil||g.program==nil||g.program.GoSizes==nil||g.profile!=g.program.StockProfile||
        owner==nil||g.owners[owner.Path()]!=owner {
        return nil,fmt.Errorf("missing actual source dependency owner for initializer effects")
    }
    n:=g.nodes[owner.Path()]
    if n==nil||n.owner!=owner||n.inventory==nil||n.inventory.profile!=g.profile {
        return nil,fmt.Errorf("missing selected source receipt for initializer effects")
    }
    im:=typedIRStartupSourceImporter{}
    for _,site:=range n.imports{
        if site.target==nil||site.target!=g.owners[site.path]||
            (im[site.spelling]!=nil&&im[site.spelling]!=site.target){
            return nil,fmt.Errorf("different actual source initializer dependency")
        }
        im[site.spelling]=site.target
    }
    fset:=token.NewFileSet()
    var files []*ast.File
    for _,name:=range strings.Split(n.inventory.goOrder,"\x00"){
        raw,err:=typedIRPrivateInitReadPinned(n.inventory.dir,name,n.spec.sources[name]);if err!=nil{return nil,err}
        file,err:=parser.ParseFile(fset,filepath.Join(n.inventory.dir,name),raw,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err}
        if file.Name==nil||file.Name.Name!=owner.Name(){return nil,fmt.Errorf("different source initializer package")}
        files=append(files,file)
    }
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
        Implicits:map[ast.Node]types.Object{},FileVersions:map[*ast.File]string{}}
    cfg:=types.Config{Importer:im,Sizes:g.program.GoSizes,GoVersion:g.profile.GoVersion}
    checked,err:=cfg.Check(owner.Path(),fset,files,info);if err!=nil{return nil,err}
    if checked==nil||checked==owner||!checked.Complete()||checked.Path()!=owner.Path()||
        checked.Name()!=owner.Name()||g.program.packageIDs[checked]!=0 {
        return nil,fmt.Errorf("different selected source initializer checker identity")
    }
    direct:=map[*types.Package]bool{}
    for _,dep:=range checked.Imports(){if dep==nil||direct[dep]{return nil,fmt.Errorf("invalid checked source initializer import set")};direct[dep]=true}
    if len(direct)!=len(n.deps){return nil,fmt.Errorf("different checked source initializer import census")}
    for _,dep:=range n.deps{if !direct[dep]{return nil,fmt.Errorf("different actual checked source initializer dependency")}}
    return &typedIRCheckedStockStartupSource{g,n,owner,checked,fset,files,info},nil
}

func(s *typedIRCheckedStockStartupSource) declaration(fn *types.Func) *ast.FuncDecl {
    if fn==nil{return nil}
    var result *ast.FuncDecl
    for _,file:=range s.files{for _,decl:=range file.Decls{
        d,ok:=decl.(*ast.FuncDecl);if !ok||s.info.Defs[d.Name]!=fn{continue}
        if result!=nil{return nil}
        result=d
    }}
    return result
}

func typedIRStockErrorReturn(d *ast.FuncDecl) ast.Expr {
    if d==nil||d.Body==nil||len(d.Body.List)!=1{return nil}
    r,ok:=d.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(r.Results)!=1{return nil}
    return r.Results[0]
}

type typedIRStockTextErrorConstructor struct {
    source *typedIRCheckedStockStartupSource
    exportedNew, sourceNew, sourceError *types.Func
    private *types.Named // separate proof object; never interned in the IR
    method typedIRMethodID // actual canonical exported Error() string key
}

func proveTypedIRStockTextErrorConstructor(q *typedIRInterfacePlanner,
    s *typedIRCheckedStockStartupSource) (*typedIRStockTextErrorConstructor,error) {
    if q==nil||s==nil||s.graph==nil||s.graph.planner!=q||s.graph.program!=q.program||
        !typedIRStockStartupSameSpec(s.node.spec,typedIRStockErrorsSourceSpec())||
        len(s.node.blockers)!=0 {
        return nil,fmt.Errorf("missing actual selected errors constructor source authority")
    }
    builtinError:=types.Universe.Lookup("error").Type()
    exported,_:=s.owner.Scope().Lookup("New").(*types.Func)
    source,_:=s.checked.Scope().Lookup("New").(*types.Func)
    privateObj,_:=s.checked.Scope().Lookup("errorString").(*types.TypeName)
    if exported==nil||source==nil||privateObj==nil||exported.Pkg()!=s.owner||source.Pkg()!=s.checked||
        privateObj.Pkg()!=s.checked||privateObj.IsAlias()||privateObj.Exported() {
        return nil,fmt.Errorf("different actual errors.New declaration or private error type")
    }
    sig,_:=source.Type().(*types.Signature)
    exportedSig,_:=exported.Type().(*types.Signature)
    if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{builtinError})||
        exportedSig==nil||!types.Identical(sig,exportedSig)||typedIRParamLen(sig.TypeParams())!=0 {
        return nil,fmt.Errorf("different checked source/export errors.New signature")
    }
    private,_:=privateObj.Type().(*types.Named)
    if private==nil||private.Obj()!=privateObj||typedIRParamLen(private.TypeParams())!=0 {
        return nil,fmt.Errorf("different actual private errors.errorString identity")
    }
    st,_:=private.Underlying().(*types.Struct)
    if st==nil||st.NumFields()!=1||q.program.GoSizes.Sizeof(private)<=0 {
        return nil,fmt.Errorf("different actual nonzero-sized errorString value")
    }
    field:=st.Field(0)
    if field.Pkg()!=s.checked||field.Exported()||field.Embedded()||
        !types.Identical(field.Type(),types.Typ[types.String]){
        return nil,fmt.Errorf("different actual immutable private error text field")
    }
    ptr:=types.NewPointer(private)
    iface,_:=builtinError.Underlying().(*types.Interface)
    if iface==nil||!types.Implements(ptr,iface)||!types.Comparable(ptr) {
        return nil,fmt.Errorf("different actual private error dynamic method/comparability contract")
    }
    // Prove errors.New is the genuine fresh allocation &errorString{text},
    // not a singleton, arbitrary initializer or stock name match.
    constructor:=s.declaration(source)
    addr,_:=typedIRStockErrorReturn(constructor).(*ast.UnaryExpr)
    if addr==nil||addr.Op!=token.AND||!types.Identical(s.info.TypeOf(addr),ptr) {
        return nil,fmt.Errorf("errors.New lacks its actual fresh private allocation")
    }
    lit,_:=addr.X.(*ast.CompositeLit)
    if lit==nil||len(lit.Elts)!=1||!types.Identical(s.info.TypeOf(lit),private) {
        return nil,fmt.Errorf("different actual errors.New value construction")
    }
    typeUse,_:=lit.Type.(*ast.Ident)
    paramUse,_:=lit.Elts[0].(*ast.Ident)
    if typeUse==nil||paramUse==nil||s.info.Uses[typeUse]!=privateObj||
        s.info.Uses[paramUse]!=sig.Params().At(0) {
        return nil,fmt.Errorf("different actual errors.New sampled text parameter")
    }
    set:=types.NewMethodSet(ptr)
    if set.Len()!=1{return nil,fmt.Errorf("different actual private errorString method set")}
    selection:=set.At(0)
    method,_:=selection.Obj().(*types.Func)
    if method==nil||method.Pkg()!=s.checked||method.Name()!="Error"||!method.Exported() {
        return nil,fmt.Errorf("different actual private Error method")
    }
    methodSig,_:=method.Type().(*types.Signature)
    if methodSig==nil||methodSig.Recv()==nil||!types.Identical(methodSig.Recv().Type(),ptr)||
        methodSig.Variadic()||methodSig.Params().Len()!=0||methodSig.Results().Len()!=1||
        !types.Identical(methodSig.Results().At(0).Type(),types.Typ[types.String]){
        return nil,fmt.Errorf("different actual private Error signature")
    }
    methodDecl:=s.declaration(method)
    member,_:=typedIRStockErrorReturn(methodDecl).(*ast.SelectorExpr)
    if member==nil{return nil,fmt.Errorf("private Error is not the actual text field return")}
    receiver,_:=member.X.(*ast.Ident)
    selected:=s.info.Selections[member]
    if receiver==nil||s.info.Uses[receiver]!=methodSig.Recv()||s.info.Uses[member.Sel]!=field||
        selected==nil||selected.Kind()!=types.FieldVal||selected.Obj()!=field||
        len(selected.Index())!=1||selected.Index()[0]!=0||
        !types.Identical(s.info.TypeOf(member),field.Type()){
        return nil,fmt.Errorf("different actual Error receiver/field projection")
    }
    if methodDecl.Recv==nil||len(methodDecl.Recv.List)!=1 {
        return nil,fmt.Errorf("missing actual private method receiver source")
    }
    recvType,_:=methodDecl.Recv.List[0].Type.(*ast.StarExpr)
    if recvType==nil{return nil,fmt.Errorf("different actual private receiver syntax")}
    recvUse,_:=recvType.X.(*ast.Ident)
    if recvUse==nil||s.info.Uses[recvUse]!=privateObj{return nil,fmt.Errorf("different actual receiver type declaration")}
    // No other selected owner source obtains the private dynamic type
    // or a mutable reference to its field. Do not infer immutability
    // simply from the unexported name or the exported Error signature.
    for id,obj:=range s.info.Uses {
        if obj==privateObj&&id!=typeUse&&id!=recvUse || obj==field&&id!=member.Sel {
            return nil,fmt.Errorf("additional selected private errorString value/field use")
        }
    }
    for expr,sel:=range s.info.Selections {
        if sel.Obj()==field&&expr!=member{return nil,fmt.Errorf("additional private errorString projection")}
    }
    // Error is an exported structural method key. The separate private
    // checker type is never interned; only the receiverless actual Go
    // method's string result and the builtin error method contract meet.
    key,err:=q.nativeErrorMethod();if err!=nil{return nil,err}
    concreteKey,err:=q.methodID(method,typedIRSignatureWithoutReceiver(selection.Type()));if err!=nil{return nil,err}
    if key==0||key!=concreteKey{return nil,fmt.Errorf("different canonical runtime Error method key")}
    return &typedIRStockTextErrorConstructor{s,exported,source,method,private,key},nil
}

type typedIRStockTextErrorEffect struct {
    owner *types.Package
    sourceVar *types.Var // actual separate checked source declaration
    exportedVar *types.Var // actual canonical exported object, optional for private roots
    site typedIRStockStartupLocalSite
    initIndex int // actual checker's InitOrder, not file declaration order
    message string // exact Go constant bytes, not root identity
    readonlySource, readonlyLocal bool
}
func(e typedIRStockTextErrorEffect) immutableCandidate() bool {
    return e.readonlySource&&e.readonlyLocal
}

type typedIRStockTextErrorPackageEffects struct {
    source *typedIRCheckedStockStartupSource
    allocations []typedIRStockTextErrorEffect
    otherInit []int // unhandled actual InitOrder entries
    otherLocal []typedIRStockStartupLocalSite // unhandled variables or explicit init sites
}

type typedIRStockTextErrorEffects struct {
    graph *typedIRStockDependencyGraph
    constructor *typedIRStockTextErrorConstructor
    packages []*typedIRStockTextErrorPackageEffects
}

// Strip only parentheses around a direct addressable variable;
// error interfaces cannot supply mutable field/index places. A
// qualified object is the actual checker Use, never the text spelling.
func typedIRStockRootExprObject(expr ast.Expr,info *types.Info) types.Object {
    for {if p,ok:=expr.(*ast.ParenExpr);ok{expr=p.X;continue};break}
    switch v:=expr.(type) {
    case *ast.Ident:return info.Uses[v]
    case *ast.SelectorExpr:return info.Uses[v.Sel]
    }
    return nil
}

func typedIRStockRootHasWriteOrAddress(files []*ast.File,info *types.Info,objects map[types.Object]bool) bool {
    if info==nil{return true}
    hit:=func(e ast.Expr) bool{return e!=nil&&objects[typedIRStockRootExprObject(e,info)]}
    found:=false
    for _,file:=range files {
        ast.Inspect(file,func(node ast.Node)bool{
            if found{return false}
            switch d:=node.(type){
            case *ast.AssignStmt:
                for _,e:=range d.Lhs{if hit(e){found=true;return false}}
            case *ast.IncDecStmt:
                found=hit(d.X)
            case *ast.RangeStmt:
                if d.Tok==token.ASSIGN{found=hit(d.Key)||hit(d.Value)}
            case *ast.UnaryExpr:
                if d.Op==token.AND{found=hit(d.X)}
            }
            return !found
        })
        if found{return true}
    }
    return false
}

func(s *typedIRCheckedStockStartupSource) variableSite(v *types.Var) (typedIRStockStartupLocalSite,bool) {
    if v==nil||v.Name()=="_"||v.Pkg()!=s.checked||s.checked.Scope().Lookup(v.Name())!=v {
        return typedIRStockStartupLocalSite{},false
    }
    var site typedIRStockStartupLocalSite
    found:=false
    for _,file:=range s.files{for _,decl:=range file.Decls{
        g,ok:=decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
        for _,spec:=range g.Specs {
            val,ok:=spec.(*ast.ValueSpec);if !ok{continue}
            for _,id:=range val.Names {
                if s.info.Defs[id]!=v{continue}
                if found{return typedIRStockStartupLocalSite{},false}
                pos:=s.fs.PositionFor(id.Pos(),false)
                site=typedIRStockStartupLocalSite{filepath.Base(pos.Filename),pos.Offset,"variable",id.Name}
                found=true
            }
        }
    }}
    if !found{return typedIRStockStartupLocalSite{},false}
    for _,actual:=range s.node.local{if actual==site{return site,true}}
    return typedIRStockStartupLocalSite{},false
}

func typedIRStockTextErrorInit(s *typedIRCheckedStockStartupSource,c *typedIRStockTextErrorConstructor,
    init *types.Initializer,index int) (typedIRStockTextErrorEffect,bool,error) {
    if init==nil||len(init.Lhs)!=1{return typedIRStockTextErrorEffect{},false,nil}
    call,_:=init.Rhs.(*ast.CallExpr)
    if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return typedIRStockTextErrorEffect{},false,nil}
    // Same-package actual New declaration, or the canonical direct
    // errors.New exported object returned by this checker's importer.
    callee:=typedIRStockRootExprObject(call.Fun,s.info)
    if s.owner==c.source.owner {
        if s!=c.source||callee!=c.sourceNew{return typedIRStockTextErrorEffect{},false,nil}
    }else if callee!=c.exportedNew {
        return typedIRStockTextErrorEffect{},false,nil
    }
    errType:=types.Universe.Lookup("error").Type()
    v:=init.Lhs[0]
    if v==nil||!types.Identical(v.Type(),errType)||!types.Identical(s.info.TypeOf(call),errType){
        return typedIRStockTextErrorEffect{},false,nil
    }
    arg:=s.info.Types[call.Args[0]]
    if arg.Value==nil||arg.Value.Kind()!=constant.String {
        return typedIRStockTextErrorEffect{},false,nil
    }
    site,ok:=s.variableSite(v)
    if !ok{return typedIRStockTextErrorEffect{},false,nil}
    exported,_:=s.owner.Scope().Lookup(v.Name()).(*types.Var)
    if (v.Exported()&&exported==nil) || (exported!=nil&&
        (exported.Pkg()!=s.owner||!types.Identical(exported.Type(),v.Type()))) {
        return typedIRStockTextErrorEffect{},false,fmt.Errorf("different actual selected error root export object: %s.%s",s.owner.Path(),v.Name())
    }
    return typedIRStockTextErrorEffect{owner:s.owner,sourceVar:v,exportedVar:exported,site:site,
        initIndex:index,message:constant.StringVal(arg.Value)},true,nil
}

// Actual InitOrder is captured independently for each requested
// selected source owner. Each proven allocation has its original
// source variable, exact initializer index and message bytes. Unmatched
// initializers and variable/explicit-init sites remain obligations;
// even proven allocations still NEED an actual emitted startup action.
// No parent dependency, unknown provider effects or GC is discharged.
func prepareTypedIRStockTextErrorEffects(q *typedIRInterfacePlanner,g *typedIRStockDependencyGraph,
    owners ...*types.Package) (*typedIRStockTextErrorEffects,error) {
    if q==nil||g==nil||g.planner!=q||g.program!=q.program {
        return nil,fmt.Errorf("different selected stock initializer effect owner")
    }
    if err:=g.revalidateSource();err!=nil{return nil,err}
    errorsOwner:=g.owners["errors"]
    errorsSource,err:=checkTypedIRStockStartupSource(g,errorsOwner);if err!=nil{return nil,err}
    c,err:=proveTypedIRStockTextErrorConstructor(q,errorsSource);if err!=nil{return nil,err}
    proof:=&typedIRStockTextErrorEffects{graph:g,constructor:c}
    selected:=map[string]*typedIRCheckedStockStartupSource{"errors":errorsSource}
    for _,owner:=range owners {
        if owner==nil||g.owners[owner.Path()]!=owner||g.nodes[owner.Path()]==nil {
            return nil,fmt.Errorf("missing actual selected error initializer source owner")
        }
        if old:=selected[owner.Path()];old!=nil{if old.owner!=owner{return nil,fmt.Errorf("different selected error source owner")};continue}
        src,err:=checkTypedIRStockStartupSource(g,owner);if err!=nil{return nil,err}
        selected[owner.Path()]=src
    }
    paths:=make([]string,0,len(selected));for path:=range selected{paths=append(paths,path)};sort.Strings(paths)
    for _,path:=range paths {
        src:=selected[path]
        pkg:=&typedIRStockTextErrorPackageEffects{source:src}
        covered:=map[typedIRStockStartupLocalSite]bool{}
        for index,init:=range src.info.InitOrder {
            root,matched,err:=typedIRStockTextErrorInit(src,c,init,index);if err!=nil{return nil,err}
            if !matched{pkg.otherInit=append(pkg.otherInit,index);continue}
            if covered[root.site]{return nil,fmt.Errorf("repeated selected error root initializer")}
            covered[root.site]=true
            sourceObjects:=map[types.Object]bool{root.sourceVar:true}
            localObjects:=map[types.Object]bool{}
            if root.exportedVar!=nil{sourceObjects[root.exportedVar]=true;localObjects[root.exportedVar]=true}
            root.readonlySource=true
            // All inspected checked stock source bodies, not only one
            // constructor. Unchecked stock/provider effects remain
            // outside this candidate proof.
            for _,checked:=range selected {
                if len(checked.node.blockers)!=0||
                    typedIRStockRootHasWriteOrAddress(checked.files,checked.info,sourceObjects){
                    root.readonlySource=false;break
                }
            }
            root.readonlyLocal=true
            for _,local:=range q.program.Packages[1:] {
                if local.Source==nil||local.Source.Info==nil||
                    typedIRStockRootHasWriteOrAddress(local.Source.Files,local.Source.Info,localObjects){
                    root.readonlyLocal=false;break
                }
            }
            pkg.allocations=append(pkg.allocations,root)
        }
        for _,site:=range src.node.local{if !covered[site]{pkg.otherLocal=append(pkg.otherLocal,site)}}
        proof.packages=append(proof.packages,pkg)
    }
    return proof,nil
}

// A fresh separate source check creates fresh private source objects.
// Compare exact physical declared sites, canonical export/owner objects,
// actual initializer positions and method key, not those private pointer
// identities. The source check has re-proved them both times.
func(p *typedIRStockTextErrorEffects) revalidateSource(q *typedIRInterfacePlanner) error {
    if p==nil||p.graph==nil||p.constructor==nil||p.graph.planner!=q {
        return fmt.Errorf("missing final actual selected text-error effect proof")
    }
    owners:=make([]*types.Package,0,len(p.packages))
    for _,pkg:=range p.packages{owners=append(owners,pkg.source.owner)}
    now,err:=prepareTypedIRStockTextErrorEffects(q,p.graph,owners...);if err!=nil{return err}
    if p.constructor.exportedNew!=now.constructor.exportedNew||
        p.constructor.method!=now.constructor.method||len(p.packages)!=len(now.packages){
        return fmt.Errorf("different final selected text-error constructor")
    }
    for j,a:=range p.packages {
        b:=now.packages[j]
        if a.source.owner!=b.source.owner||len(a.allocations)!=len(b.allocations)||
            len(a.otherInit)!=len(b.otherInit)||len(a.otherLocal)!=len(b.otherLocal) {
            return fmt.Errorf("different final selected text-error effect census")
        }
        for k,x:=range a.allocations {
            y:=b.allocations[k]
            if x.owner!=y.owner||x.exportedVar!=y.exportedVar||x.sourceVar.Name()!=y.sourceVar.Name()||
                !types.Identical(x.sourceVar.Type(),y.sourceVar.Type())||
                x.site!=y.site||x.initIndex!=y.initIndex||x.message!=y.message||
                x.readonlySource!=y.readonlySource||x.readonlyLocal!=y.readonlyLocal {
                return fmt.Errorf("different final actual selected error allocation site")
            }
        }
        for k,x:=range a.otherInit{if x!=b.otherInit[k]{return fmt.Errorf("different remaining selected initializer")}}
        for k,x:=range a.otherLocal{if x!=b.otherLocal[k]{return fmt.Errorf("different remaining selected local initialization site")}}
    }
    return nil
}
