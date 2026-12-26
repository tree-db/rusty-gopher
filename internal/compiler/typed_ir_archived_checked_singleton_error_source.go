package compiler

// A source-only singleton role is an exact checked package variable and
// its original canonical constant-text constructor. It is not an emitted
// global, a provider, a claim of whole-program immutability, or a grant to
// compare a different error by its text. A future final binder must join
// the same pointers to the actual selected InitOrder frame/store and
// canonical stock constructor/provider in its own complete active graph.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchivedCheckedSingletonErrorSource struct {
    Package string
    GlobalID string
    Ordinal int
    Text string
    OwnerReads int
    Status string
    owner *types.Package
    variable *types.Var
    constructor *types.Func
    initializer *types.Initializer
    declaration *ast.ValueSpec
    call *ast.CallExpr
}

func typedIRArchivedCheckedSingletonErrorSourceFor(owner *types.Package, info *types.Info, files []*ast.File, variable *types.Var, canonicalNew *types.Func) (*typedIRArchivedCheckedSingletonErrorSource,error) {
    fail:=func(reason string)(*typedIRArchivedCheckedSingletonErrorSource,error){return nil,fmt.Errorf("unproved checked source singleton error: %s",reason)}
    if owner==nil||!owner.Complete()||info==nil||len(files)==0||variable==nil||variable.Pkg()!=owner||
        variable.Parent()!=owner.Scope()||owner.Scope().Lookup(variable.Name())!=variable||
        !types.Identical(variable.Type(),types.Universe.Lookup("error").Type())||canonicalNew==nil||canonicalNew.Origin()!=canonicalNew||
        canonicalNew.Pkg()==nil||canonicalNew.Pkg().Path()!="errors"||canonicalNew.Pkg().Scope().Lookup("New")!=canonicalNew{return fail("exact package variable and independently checked canonical constructor")}
    global:=typedIRArchiveDiagnosticGlobalID(variable); if global==""{return fail("canonical checked global identity")}
    sig,ok:=canonicalNew.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0||sig.Params().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||sig.Results().Len()!=1||
        !types.Identical(sig.Results().At(0).Type(),variable.Type()){return fail("canonical constructor checked signature")}
    imported:=false
    for _,pkg:=range owner.Imports(){if pkg==canonicalNew.Pkg(){imported=true}}
    if !imported{return fail("same actual imported constructor package")}

    ordinal:=-1
    var init *types.Initializer
    for i,root:=range info.InitOrder{
        if root==nil{return fail("actual complete checked InitOrder")}
        for _,lhs:=range root.Lhs{
            if lhs!=variable{continue}
            if init!=nil||len(root.Lhs)!=1{return fail("unique direct original initialization")}
            init,ordinal=root,i
        }
    }
    if init==nil{return fail("missing actual original initializer")}
    call,ok:=init.Rhs.(*ast.CallExpr)
    if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return fail("direct original constant constructor")}
    fun,ok:=call.Fun.(*ast.SelectorExpr)
    if !ok||info.Uses[fun.Sel]!=canonicalNew||info.Selections[fun]!=nil{return fail("exact checked qualified constructor operand")}
    qualifier,ok:=fun.X.(*ast.Ident)
    if !ok{return fail("exact constructor package qualifier")}
    importedName,ok:=info.Uses[qualifier].(*types.PkgName)
    if !ok||importedName.Imported()!=canonicalNew.Pkg(){return fail("same checked imported package object")}
    v:=info.Types[call.Args[0]]
    if v.Value==nil||v.Value.Kind()!=constant.String||!types.Identical(info.TypeOf(call),variable.Type()){return fail("actual Go checked constant string and result")}

    var decl *ast.ValueSpec
    fileSet:=map[*ast.File]bool{}
    ownerReads:=0
    seenUses:=map[*ast.Ident]bool{}
    seenDefs:=map[*ast.Ident]bool{}
    for _,file:=range files {
        if file==nil||fileSet[file]{return fail("distinct actual owner source files")}
        fileSet[file]=true
        parents:=typedIRArchivedCheckedSourceParents(file)
        bad:=false
        ast.Inspect(file,func(n ast.Node)bool{
            if n==nil{return true}
            id,ok:=n.(*ast.Ident);if !ok{return true}
            if info.Defs[id]==variable{
                if seenDefs[id]||decl!=nil{bad=true;return false}
                seenDefs[id]=true
                d,ok:=parents[id].(*ast.ValueSpec)
                if !ok||len(d.Names)!=1||d.Names[0]!=id||len(d.Values)!=1||d.Values[0]!=call{bad=true;return false}
                decl=d
            }
            if info.Uses[id]!=variable{return true}
            if seenUses[id]||!typedIRArchivedCheckedReadOnlyPlace(id,parents){bad=true;return false}
            seenUses[id]=true
            ownerReads++
            return true
        })
        if bad{return fail("exact sole declaration and owner-local read-only variable references")}
    }
    if decl==nil||len(seenDefs)!=1{return fail("actual checked physical declaration")}
    for id,obj:=range info.Uses{if obj==variable&&!seenUses[id]{return fail("unconsumed owner-local checked variable reference")}}
    for id,obj:=range info.Defs{if obj==variable&&!seenDefs[id]{return fail("unconsumed checked variable definition")}}
    return &typedIRArchivedCheckedSingletonErrorSource{Package:owner.Path(),GlobalID:global,Ordinal:ordinal,
        Text:constant.StringVal(v.Value),OwnerReads:ownerReads,Status:"checked_owner_local_singleton_constructor_source_only_no_runtime_identity_authority",
        owner:owner,variable:variable,constructor:canonicalNew,initializer:init,declaration:decl,call:call},nil
}

// Exact parent pointers from already checked AST; absence of a write in
// one checked source package is not absence of writes by other packages,
// hand code, opaque implementations, or a particular execution.
func typedIRArchivedCheckedSourceParents(root ast.Node)map[ast.Node]ast.Node{
    out:=map[ast.Node]ast.Node{}
    var stack []ast.Node
    ast.Inspect(root,func(n ast.Node)bool{
        if n==nil{stack=stack[:len(stack)-1];return false}
        if len(stack)!=0{out[n]=stack[len(stack)-1]}
        stack=append(stack,n)
        return true
    })
    return out
}

func typedIRArchivedCheckedReadOnlyPlace(expr ast.Expr, parents map[ast.Node]ast.Node)bool{
    n:=ast.Node(expr)
    for{
        switch p:=parents[n].(type){
        case *ast.ParenExpr:if p.X==n{n=p;continue}
        case *ast.SelectorExpr:if p.X==n||p.Sel==n{n=p;continue}
        case *ast.IndexExpr:if p.X==n{n=p;continue}
        case *ast.SliceExpr:if p.X==n{n=p;continue}
        case *ast.StarExpr:if p.X==n{n=p;continue}
        case *ast.UnaryExpr:if p.X==n&&p.Op==token.AND{return false}
        case *ast.AssignStmt:for _,lhs:=range p.Lhs{if lhs==n{return false}}
        case *ast.IncDecStmt:if p.X==n{return false}
        case *ast.RangeStmt:if p.Key==n||p.Value==n{return false}
        }
        return true
    }
}
