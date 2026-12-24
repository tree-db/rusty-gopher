package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
)

// An explicit manual value initializer owns only the selected RHS,
// not its original package owner or the initialization order. The
// Go checker's actual InitOrder remains the graph's source of truth,
// including all unselected initializer and explicit init roots.
func(q *typedIRInstanceGraph) checkedManualInitializer(x *typedIRInstance,init *types.Initializer,
    ordinal int)(*typedIRManualInitializerDecl,error){
    if q==nil||x==nil||!x.InitOwner||x.External||x.Manual!=nil||x.Origin!=nil||x.Decl!=nil||
        len(x.Args)!=0||x.Signature!=nil||x.Package==nil||x.Package.Type==nil||x.Package.Info==nil||
        x.ID==0||q.Instance(x.ID)!=x||q.initOwners[x.Package.Type]!=x.ID||
        q.packages[x.Package.Type]!=x.Package||init==nil||init.Rhs==nil||
        ordinal<0||ordinal>=len(x.Package.Info.InitOrder)||x.Package.Info.InitOrder[ordinal]!=init{
        return nil,fmt.Errorf("instance graph: different actual local initializer owner/order")
    }
    m:=q.manualPlan
    if m==nil{return nil,nil}
    p:=m.program
    if p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.manualPlan!=m{return nil,fmt.Errorf("instance graph: different exact manual initializer plan")}
    owner:=p.packageIDs[x.Package.Type]
    if owner==0||p.SourcePackage(owner)!=x.Package{
        return nil,fmt.Errorf("instance graph: different checked initializer package")
    }
    d,err:=m.initializer(x.Package,init,ordinal)
    if err!=nil{return nil,err}
    if d==nil{return nil,nil}
    if d.program!=p||d.pkg!=x.Package||d.init!=init||d.ordinal!=ordinal||d.id<=0||
        m.byInitializer[init]!=d||len(init.Lhs)!=1||init.Lhs[0]==nil||d.variable!=init.Lhs[0]||
        d.variable.Name()=="_"||d.variable.Pkg()!=x.Package.Type||
        d.variable.Parent()!=x.Package.Type.Scope()||x.Package.Type.Scope().Lookup(d.variable.Name())!=d.variable||
        d.rhs==nil||ast.Unparen(init.Rhs)!=d.rhs||d.literal==nil||d.literal.Body==nil||
        ast.Unparen(d.rhs.Fun)!=d.literal||d.result==nil||!types.Identical(d.result,d.variable.Type())||
        d.file==0||int(d.file)>=len(p.Files){
        return nil,fmt.Errorf("instance graph: different actual selected manual initializer")
    }
    found:=0
    for _,decl:=range m.initializers{if decl==d{found++}}
    file:=p.Files[d.file]
    if found!=1||file.ID!=d.file||file.Package!=owner||file.Source==nil||file.AST==nil||
        p.fileIDs[file.AST]!=d.file||p.SpanNode(init.Rhs).File!=d.file{
        return nil,fmt.Errorf("instance graph: different actual selected initializer source")
    }
    return d,nil
}

// Before expansion, each explicit selected initializer must already
// belong to the actual checked initialization owner. This is a source
// receipt recheck only; it cannot reorder, invent, replace, or remove
// any InitOrder row or create a function body for the original IIFE.
func(q *typedIRInstanceGraph) checkManualInitializerRoots()error{
    if q==nil{return fmt.Errorf("instance graph: missing initializer graph")}
    m:=q.manualPlan
    if m==nil{return nil}
    if len(m.byInitializer)!=len(m.initializers){
        return fmt.Errorf("instance graph: incomplete actual manual initializer receipt set")
    }
    for _,d:=range m.initializers{
        if d==nil||d.pkg==nil||d.pkg.Type==nil{
            return fmt.Errorf("instance graph: missing actual manual initializer declaration")
        }
        x:=q.Instance(q.initOwners[d.pkg.Type])
        actual,err:=q.checkedManualInitializer(x,d.init,d.ordinal)
        if err!=nil{return err}
        if actual!=d{return fmt.Errorf("instance graph: different complete initializer receipt")}
    }
    return nil
}
