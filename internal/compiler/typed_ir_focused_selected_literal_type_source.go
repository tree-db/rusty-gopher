package compiler

import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A selected lexical fragment authenticates only demanded type
// declarations, not a new whole-owner source index. The local TypeSpec
// map is built from the real enclosing checked root's lexical source;
// package-level declarations use the existing bounded sparse resolver.
type typedIRSelectedLiteralTypeSource struct{
    typ *types.Named
    owner *Package
    file *ast.File
    spec *ast.TypeSpec
    checked *typedIRArchiveSparseFocusFile
}

type typedIRSelectedLiteralTypeResolver struct{
    root *typedIRArchiveFocusDecl
    lit *ast.FuncLit
    sparse *typedIRArchiveSparseFocusIndex
    local map[*types.TypeName]*ast.TypeSpec
    cache map[*types.TypeName]typedIRSelectedLiteralTypeSource
}
// A demanded lexical TypeSpec is either in an enclosing checked scope
// or declared in the actual selected leaf body. The declaration must
// belong to the canonical checked object and its own lexical scope;
// merely matching a spelling or a physical byte interval is insufficient.
func(r *typedIRSelectedLiteralTypeResolver)visibleLocal(obj *types.TypeName,ts *ast.TypeSpec)bool{
    if r==nil||r.root==nil||r.root.owner==nil||r.root.owner.Info==nil||r.root.decl==nil||r.lit==nil||r.lit.Body==nil||obj==nil||ts==nil||ts.Name==nil{return false}
    root:=r.root
    scope:=obj.Parent()
    if scope==nil||obj.Pkg()!=root.owner.Type||scope==root.owner.Type.Scope()||scope.Lookup(obj.Name())!=obj||root.owner.Info.Defs[ts.Name]!=obj||obj.Pos()!=ts.Name.Pos()||
        !ts.Pos().IsValid()||ts.Pos()<root.decl.Pos()||ts.End()>root.decl.End()||ts.End()<=ts.Pos(){return false}
    if scope.Contains(r.lit.Pos()){return true}
    return r.lit.Body.Pos()<ts.Pos()&&ts.End()<r.lit.Body.End()&&scope.Contains(ts.Name.Pos())
}
func newTypedIRSelectedLiteralTypeResolver(root *typedIRArchiveFocusDecl,lit *ast.FuncLit,sparse *typedIRArchiveSparseFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls)(*typedIRSelectedLiteralTypeResolver,error){
    if root==nil||root.owner==nil||root.owner.Info==nil||root.decl==nil||lit==nil||sparse==nil||sparse.report!=focus||focus==nil{return nil,fmt.Errorf("different exact selected type source context")}
    r:=&typedIRSelectedLiteralTypeResolver{root:root,lit:lit,sparse:sparse,local:map[*types.TypeName]*ast.TypeSpec{},cache:map[*types.TypeName]typedIRSelectedLiteralTypeSource{}}
    work:=0;var failure string
    ast.Inspect(root.decl,func(node ast.Node)bool{
        if node==nil||failure!=""{return false}
        work++
        if work>typedIRArchiveFocusMaxNodes-focus.VisitedNodes{failure="selected lexical type source work exceeded bound";return false}
        ts,ok:=node.(*ast.TypeSpec);if !ok{return true}
        obj,ok:=root.owner.Info.Defs[ts.Name].(*types.TypeName);if !ok||obj==nil||obj.Parent()==nil{return true}
        if r.visibleLocal(obj,ts){
            if r.local[obj]!=nil||len(r.local)>=128{failure="different bounded visible lexical TypeSpec roster";return false}
            r.local[obj]=ts
        }
        return true
    })
    if failure!=""{return nil,fmt.Errorf("%s",failure)}
    focus.VisitedNodes+=work
    return r,nil
}
func(r *typedIRSelectedLiteralTypeResolver)resolve(typ *types.Named)(typedIRSelectedLiteralTypeSource,error){
    fail:=func(reason string)(typedIRSelectedLiteralTypeSource,error){return typedIRSelectedLiteralTypeSource{},fmt.Errorf("unproved selected lexical nominal record: %s",reason)}
    if r==nil||typ==nil{return fail("different actual required type source")}
    obj:=typ.Obj()
    if obj==nil||obj.Pkg()==nil||obj.Parent()==nil||obj.Parent().Lookup(obj.Name())!=obj||typ.Origin()!=typ||typedIRParamLen(typ.TypeParams())!=0||(typ.TypeArgs()!=nil&&typ.TypeArgs().Len()!=0){return fail("different actual checked nongeneric nominal type")}
    if prior,ok:=r.cache[obj];ok{
        if prior.typ!=typ{return fail("different canonical cached nominal type")}
        return prior,nil
    }
    if len(r.cache)>=128{return fail("bounded demanded selected nominal types")}
    if obj.Parent()!=obj.Pkg().Scope(){
        ts:=r.local[obj];root:=r.root
        if !r.visibleLocal(obj,ts)||!types.Identical(root.owner.Info.TypeOf(ts.Name),typ)||ts.Assign.IsValid(){return fail("different exact local TypeSpec visible to selected leaf")}
        owner,err:=r.sparse.owner(root.owner.ImportPath);if err!=nil{return typedIRSelectedLiteralTypeSource{},err}
        physical,err:=r.sparse.originFile(owner,r.sparse.l.c.fs.File(root.file.Pos()));if err!=nil{return typedIRSelectedLiteralTypeSource{},err}
        if owner.p!=root.owner||physical.file!=root.file||physical.sha!=root.fileSHA{return fail("different actual local TypeSpec physical source")}
        out:=typedIRSelectedLiteralTypeSource{typ,root.owner,root.file,ts,physical}
        r.cache[obj]=out
        return out,nil
    }
    owner,err:=r.sparse.owner(obj.Pkg().Path());if err!=nil{return typedIRSelectedLiteralTypeSource{},err}
        if owner.p.Type!=obj.Pkg()||owner.p.Info==nil{return fail("different actual package TypeSpec owner")}
        file,err:=r.sparse.originFile(owner,r.sparse.l.c.fs.File(obj.Pos()));if err!=nil{return typedIRSelectedLiteralTypeSource{},err}
        if file.token==nil||!obj.Pos().IsValid(){return fail("different package TypeSpec source token")}
        lo,hi:=0,len(file.file.Decls)
        for lo<hi{
            k:=lo+(hi-lo)/2
            d,e:=r.sparse.astProbe(file,k);if e!=nil{return typedIRSelectedLiteralTypeSource{},e}
            if d.End()<=obj.Pos(){lo=k+1}else{hi=k}
        }
        if lo>=len(file.file.Decls){return fail("missing exact package TypeSpec declaration")}
        d,e:=r.sparse.astProbe(file,lo);if e!=nil{return typedIRSelectedLiteralTypeSource{},e}
        g,ok:=d.(*ast.GenDecl)
        if !ok||g.Tok!=token.TYPE||g.Pos()>obj.Pos()||g.End()<=obj.Pos(){return fail("different actual package type declaration")}
        if lo>0{prev,e:=r.sparse.astProbe(file,lo-1);if e!=nil{return typedIRSelectedLiteralTypeSource{},e};if prev.End()>g.Pos(){return fail("overlapping package TypeSpec declaration")}}
        if lo+1<len(file.file.Decls){next,e:=r.sparse.astProbe(file,lo+1);if e!=nil{return typedIRSelectedLiteralTypeSource{},e};if next.Pos()<g.End(){return fail("overlapping package TypeSpec declaration")}}
        var spec *ast.TypeSpec
        for _,raw:=range g.Specs{
            if e:=r.sparse.probe(&r.sparse.work.ASTDeclarationProbes,typedIRArchiveFocusMaxIndexDecls,"AST declaration");e!=nil{return typedIRSelectedLiteralTypeSource{},e}
            ts,ok:=raw.(*ast.TypeSpec);if !ok{return fail("different actual package TypeSpec roster")}
            if owner.p.Info.Defs[ts.Name]==obj{
                if spec!=nil||ts.Assign.IsValid()||!types.Identical(owner.p.Info.TypeOf(ts.Name),typ){return fail("different exact package TypeSpec")}
                spec=ts
            }
        }
        if spec==nil{return fail("missing exact checked package TypeSpec")}
    out:=typedIRSelectedLiteralTypeSource{typ,owner.p,file.file,spec,file}
    r.cache[obj]=out
    return out,nil
}
