package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "path/filepath"
    "sort"
)

// This is a pure prepared offer for the actual selected command's
// immutable, constant byte-key Replacer globals. It does not admit a
// physical import, install any flags, emit code or schedule package init.
// The caller must retain the real go/types initializer order and finish
// the checked process/startup, callback and logical makeslice-panic roles.
type preparedNativeCommandByteReplacers struct {
    compiler *Compiler
    pkg *Package
    stock *types.Package
    root string
    pointer *types.Pointer
    method *types.Func
    byInit map[*types.Initializer]*nativeCommandByteReplacerRow
    byVar map[*types.Var]*nativeCommandByteReplacerRow
    direct map[*ast.CallExpr]*nativeCommandByteReplacerRow
    values map[*ast.SelectorExpr]*nativeCommandByteReplacerValue
    qualifiers map[*ast.SelectorExpr]*types.Func
    ordered []*types.Initializer
}
type nativeCommandByteReplacerRow struct {
    binding *types.Var
    spec *ast.ValueSpec
    init *types.Initializer
    call *ast.CallExpr
    rules []stockByteReplacerRule
}
type nativeCommandByteReplacerValue struct {
    row *nativeCommandByteReplacerRow
    consumer *ast.CallExpr
    fn *types.Func
    formal *types.Var
    applications []*ast.CallExpr
}

func nativeCommandReplacerParents(p *Package) map[ast.Node]ast.Node {
    parents := make(map[ast.Node]ast.Node)
    for _, file := range p.Files {
        var stack []ast.Node
        ast.Inspect(file, func(n ast.Node) bool {
            if n == nil {
                stack = stack[:len(stack)-1]
                return true
            }
            if len(stack) != 0 { parents[n] = stack[len(stack)-1] }
            stack = append(stack,n)
            return true
        })
    }
    return parents
}
func nativeCommandReplacerOuter(n ast.Node, parents map[ast.Node]ast.Node) ast.Node {
    for {
        par, _ := parents[n].(*ast.ParenExpr)
        if par == nil || par.X != n { return n }
        n = par
    }
}
func nativeCommandReplacerImmediate(call *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
    at:=nativeCommandReplacerOuter(call,parents)
    switch parents[at].(type){case *ast.GoStmt,*ast.DeferStmt:return false}
    return true
}
func nativeCommandReplacerFunction(p *Package, n ast.Expr) *types.Func {
    switch x := ast.Unparen(n).(type) {
    case *ast.Ident:
        f,_:=p.Info.Uses[x].(*types.Func)
        return f
    case *ast.SelectorExpr:
        if p.Info.Selections[x]!=nil{return nil}
        f,_:=p.Info.Uses[x.Sel].(*types.Func)
        return f
    }
    return nil
}

func (c *Compiler) prepareNativeCommandByteReplacers(p *Package, stock *types.Package) *preparedNativeCommandByteReplacers {
    if c==nil||p==nil||p.Info==nil||p.Type==nil||stock==nil||stock.Path()!="strings"||p.Type==stock||
       !c.stockStringByte||c.heapProfileName!=heapMode||c.heapClasses==""||!filepath.IsAbs(c.heapGoRoot)||
       c.pkgs["strings"]!=nil||!pinnedStockByteReplacerSources(c.heapGoRoot,false){
        return nil
    }
    obj,_:=stock.Scope().Lookup("Replacer").(*types.TypeName)
    ctor,_:=stock.Scope().Lookup("NewReplacer").(*types.Func)
    if obj==nil||obj.IsAlias()||ctor==nil||ctor.Pkg()!=stock||ctor.Origin()!=ctor{return nil}
    named,_:=obj.Type().(*types.Named)
    if named==nil||named.Obj()!=obj||named.TypeParams().Len()!=0{return nil}
    pointer:=types.NewPointer(named)
    found:=types.NewMethodSet(pointer).Lookup(stock,"Replace")
    if found==nil||len(found.Index())!=1{return nil}
    method,_:=found.Obj().(*types.Func)
    if method==nil||method.Pkg()!=stock||method.Origin()!=method{return nil}
    sig,_:=method.Type().(*types.Signature)
    str:=types.Typ[types.String]
    if sig==nil||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),pointer)||sig.Variadic()||
        sig.TypeParams().Len()!=0||sig.RecvTypeParams().Len()!=0||sig.Params().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),str)||!types.Identical(sig.Results().At(0).Type(),str){return nil}

    parents:=nativeCommandReplacerParents(p)
    q:=&preparedNativeCommandByteReplacers{compiler:c,pkg:p,stock:stock,root:c.heapGoRoot,pointer:pointer,method:method,
        byInit:make(map[*types.Initializer]*nativeCommandByteReplacerRow),
        byVar:make(map[*types.Var]*nativeCommandByteReplacerRow),
        direct:make(map[*ast.CallExpr]*nativeCommandByteReplacerRow),
        values:make(map[*ast.SelectorExpr]*nativeCommandByteReplacerValue),
        qualifiers:make(map[*ast.SelectorExpr]*types.Func)}
    specs:=make(map[*types.Var]*ast.ValueSpec)
    fileOwner:=make(map[*ast.ValueSpec]*ast.File)
    decls:=make(map[*types.Func]*ast.FuncDecl)
    for _,file:=range p.Files{
        for _,raw:=range file.Decls{
            switch d:=raw.(type){
            case *ast.FuncDecl:
                fn,_:=p.Info.Defs[d.Name].(*types.Func)
                if fn!=nil{decls[fn]=d}
            case *ast.GenDecl:
                if d.Tok!=token.VAR{continue}
                for _,raw:=range d.Specs{
                    s,_:=raw.(*ast.ValueSpec)
                    if s==nil{continue}
                    for _,id:=range s.Names{
                        v,_:=p.Info.Defs[id].(*types.Var)
                        if v!=nil{specs[v]=s;fileOwner[s]=file}
                    }
                }
            }
        }
    }
    // Visit the actual checker order, not a named set of GoJQ fixtures.
    // Any Replacer pointer not formed by this exact constructor remains a
    // different, unadmitted provider rather than a silently installed row.
    for _,init:=range p.Info.InitOrder{
        if init==nil{ return nil }
        hasReplacer:=false
        for _,v:=range init.Lhs{if v!=nil&&types.Identical(v.Type(),pointer){hasReplacer=true}}
        if !hasReplacer{continue}
        if len(init.Lhs)!=1{return nil}
        v:=init.Lhs[0];s:=specs[v]
        if v==nil||v.Exported()||v.Pkg()!=p.Type||v.Parent()!=p.Type.Scope()||s==nil||len(s.Names)!=1||len(s.Values)!=1||
            s.Values[0]!=init.Rhs||q.byVar[v]!=nil{return nil}
        call,_:=ast.Unparen(init.Rhs).(*ast.CallExpr)
        if call==nil||nativeCommandReplacerFunction(p,call.Fun)!=ctor{return nil}
        qualifier,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if qualifier==nil{return nil}
        id,_:=ast.Unparen(qualifier.X).(*ast.Ident)
        binding,_:=p.Info.Uses[id].(*types.PkgName)
        if binding==nil||binding.Pkg()!=p.Type||binding.Imported()!=stock||binding.Name()=="."||binding.Name()=="_"{return nil}
        physical:=false
        for _,im:=range fileOwner[s].Imports{
            if testImportObject(p,im)==binding{
                if physical{return nil}
                physical=true
            }
        }
        if !physical{return nil}
        rules:=stockByteReplacerRules(p,call,ctor,pointer)
        if len(rules)==0{return nil}
        row:=&nativeCommandByteReplacerRow{binding:v,spec:s,init:init,call:call,rules:rules}
        q.byInit[init],q.byVar[v],q.qualifiers[qualifier]=row,row,ctor
        q.ordered=append(q.ordered,init)
    }
    if len(q.ordered)==0{return nil}
    for v,s:=range specs{
        if types.Identical(v.Type(),pointer)&&(q.byVar[v]==nil||q.byVar[v].spec!=s){return nil}
    }
    // All receiver references must be this exact method, never assignment,
    // shell alias, interface erasure, field access, identity or nil check.
    for use,o:=range p.Info.Uses{
        v,_:=o.(*types.Var)
        row:=q.byVar[v]
        if row==nil{continue}
        host:=nativeCommandReplacerOuter(use,parents)
        sel,_:=parents[host].(*ast.SelectorExpr)
        if sel==nil||sel.X!=host{return nil}
        selection:=p.Info.Selections[sel]
        if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||
            selection.Obj()!=method||!types.Identical(selection.Recv(),pointer){return nil}
        outer:=nativeCommandReplacerOuter(sel,parents)
        call,_:=parents[outer].(*ast.CallExpr)
        if call==nil||call.Ellipsis.IsValid()||!nativeCommandReplacerImmediate(call,parents){return nil}
        if call.Fun==outer{
            if len(call.Args)!=1||!types.Identical(p.Info.TypeOf(call.Args[0]),str){return nil}
            q.direct[call]=row
            continue
        }
        // A method value may be sampled once into a synchronous local
        // function argument such as formatJoin's actual escape formal.
        // Never permit a saved method value or a callback that returns,
        // sends, stores or otherwise escapes its function parameter.
        arg:=-1
        for i,a:=range call.Args{if a==outer{if arg!=-1{return nil};arg=i}}
        fn:=nativeCommandReplacerFunction(p,call.Fun)
        d:=decls[fn]
        if arg<0||fn==nil||d==nil||d.Recv!=nil||d.Body==nil||fn.Pkg()!=p.Type{return nil}
        fs,_:=fn.Type().(*types.Signature)
        if fs==nil||fs.Recv()!=nil||fs.Variadic()||fs.TypeParams().Len()!=0||
            len(call.Args)!=fs.Params().Len()||arg>=fs.Params().Len(){return nil}
        formal:=fs.Params().At(arg)
        if !types.Identical(formal.Type(),p.Info.TypeOf(sel)){return nil}
        // The local function itself cannot be retained, including as a
        // recursive/captured callback. All its references are actual calls.
        for id,o:=range p.Info.Uses{
            if o!=fn{continue}
            at:=nativeCommandReplacerOuter(id,parents)
            direct,_:=parents[at].(*ast.CallExpr)
            if direct==nil||direct.Fun!=at||direct.Ellipsis.IsValid()||!nativeCommandReplacerImmediate(direct,parents)||len(direct.Args)!=fs.Params().Len(){return nil}
        }
        var applications []*ast.CallExpr
        for id,o:=range p.Info.Uses{
            if o!=formal{continue}
            at:=nativeCommandReplacerOuter(id,parents)
            apply,_:=parents[at].(*ast.CallExpr)
            if apply==nil||apply.Fun!=at||apply.Ellipsis.IsValid()||len(apply.Args)!=1||
                !types.Identical(p.Info.TypeOf(apply.Args[0]),str)||!types.Identical(p.Info.TypeOf(apply),str){return nil}
            // Even a direct call nested in a new function literal or
            // deferred/goroutine operation is not this immediate lifetime.
            enclosed:=false
            for par:=parents[apply];par!=nil;par=parents[par]{
                switch n:=par.(type){
                case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:
                    return nil
                case *ast.FuncDecl:
                    enclosed=n==d
                }
                if enclosed{break}
            }
            if !enclosed{return nil}
            applications=append(applications,apply)
        }
        if len(applications)==0{return nil}
        sort.Slice(applications,func(i,j int)bool{return applications[i].Pos()<applications[j].Pos()})
        q.values[sel]=&nativeCommandByteReplacerValue{row:row,consumer:call,fn:fn,formal:formal,applications:applications}
    }
    // This offer may not authorize a disused stock provider's constructor.
    for _,row:=range q.byVar{
        live:=false
        for _,r:=range q.direct{live=live||r==row}
        for _,v:=range q.values{live=live||v.row==row}
        if !live{return nil}
    }
    return q
}

func(q *preparedNativeCommandByteReplacers) same(c *Compiler,p *Package)bool{
    return q!=nil&&q.compiler==c&&q.pkg==p&&q.root==c.heapGoRoot&&q.stock!=nil&&q.method!=nil
}
func(q *preparedNativeCommandByteReplacers) ownsInit(c *Compiler,p *Package,init *types.Initializer)bool{
    return q.same(c,p)&&q.byInit[init]!=nil
}
func(q *preparedNativeCommandByteReplacers) ownsQualifier(c *Compiler,p *Package,x *ast.SelectorExpr)bool{
    return q.same(c,p)&&q.qualifiers[x]!=nil
}
func(q *preparedNativeCommandByteReplacers) ownedGlobalType(c *Compiler,p *Package,v *types.Var)string{
    if !q.same(c,p)||q.byVar[v]==nil{return ""}
    return "crate::go_native_string_replacer::Replacer"
}
func(q *preparedNativeCommandByteReplacers) initializerExpression(c *Compiler,p *Package,init *types.Initializer)string{
    if !q.ownsInit(c,p,init){return ""}
    return c.stockByteReplacerLiteral(q.byInit[init].rules)
}
func(q *preparedNativeCommandByteReplacers) directRow(c *Compiler,p *Package,call *ast.CallExpr)*nativeCommandByteReplacerRow{
    if !q.same(c,p){return nil}
    return q.direct[call]
}
func(q *preparedNativeCommandByteReplacers) methodValue(c *Compiler,p *Package,sel *ast.SelectorExpr)*nativeCommandByteReplacerValue{
    if !q.same(c,p){return nil}
    return q.values[sel]
}

// The runtime operation returns Result<Str, ReplacementSize>. Do not
// unwrap in the production caller: an actual Go makeslice length panic
// must follow the already-proved command panic domain, or this role remains
// held. A max-length Go string times the admitted replacement width <=64
// cannot overflow Go int on the pinned Linux/amd64 heap profile. The
// runtime checks the actual final size before allocating.
