package compiler

// Explicit private map-lookup root-cut profile. The checked receiver's
// unobserved fields and the cut receiver's pointee remain unprojected;
// this diagnostic pass does not emit source or grant runtime authority.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveRootMapKey struct {
    expr ast.Expr
    formal *types.Var
    field *types.Var
    ordinal int
}
type typedIRArchiveRootMapFieldValue struct {
    field *types.Var
    ordinal int
    value ast.Expr
    key *typedIRArchiveRootMapKey
    constant constant.Value
}
type typedIRArchiveRootMapPlan struct {
    signature *types.Signature
    receiver *types.Named
    mapType *types.Map
    mapField *typedIRArchiveReceiverFieldSource
    mapExpr *ast.SelectorExpr
    index *ast.IndexExpr
    key typedIRArchiveRootMapKey
    assignment *ast.AssignStmt
    elementLocal,okLocal *types.Var
    nilGuard,absentGuard *ast.IfStmt
    nilIdent,okIdent *ast.Ident
    nilReturn,absentReturn,cutReturn *ast.ReturnStmt
    global *types.Var
    globalUse *ast.Ident
    globalDecl typedIRArchiveEndianReadDecl
    errorLiteral *ast.UnaryExpr
    errorRecord *types.Named
    errorFields []typedIRArchiveRootMapFieldValue
    cut *ast.CallExpr
    selected *types.Selection
    method *ast.SelectorExpr
}

func typedIRArchiveRootMapCandidate(root *typedIRArchiveFocusDecl)bool{
    if root==nil||root.owner==nil||root.owner.Info==nil||root.decl==nil||root.decl.Body==nil{return false}
    found:=false
    ast.Inspect(root.decl.Body,func(n ast.Node)bool{
        if found{return false}
        if x,ok:=n.(*ast.IndexExpr);ok{
            t:=root.owner.Info.TypeOf(x.X)
            if t!=nil{_,found=t.Underlying().(*types.Map)}
        }
        return !found
    })
    return found
}

func typedIRArchiveRootMapFormalKey(info *types.Info,sig *types.Signature,e ast.Expr)(typedIRArchiveRootMapKey,bool){
    out:=typedIRArchiveRootMapKey{expr:ast.Unparen(e),ordinal:-1}
    formal:=func(o types.Object)*types.Var{
        for j:=0;j<sig.Params().Len();j++{if sig.Params().At(j)==o{return sig.Params().At(j)}}
        return nil
    }
    switch x:=out.expr.(type){
    case *ast.Ident:
        out.formal=formal(info.Uses[x])
        return out,out.formal!=nil
    case *ast.SelectorExpr:
        id,ok:=ast.Unparen(x.X).(*ast.Ident);if !ok{return out,false}
        out.formal=formal(info.Uses[id]);if out.formal==nil{return out,false}
        // A key copied from a by-value checked formal's direct field
        // does not dereference or expose an unobserved pointer.
        named,ok:=types.Unalias(out.formal.Type()).(*types.Named);if !ok{return out,false}
        record,ok:=named.Underlying().(*types.Struct);if !ok||!typedIRFocusedRootCutSmallData(named){return out,false}
        sel:=info.Selections[x];if sel==nil||sel.Kind()!=types.FieldVal||sel.Indirect()||len(sel.Index())!=1||
            !types.Identical(sel.Recv(),out.formal.Type()){return out,false}
        j:=sel.Index()[0];if j<0||j>=record.NumFields(){return out,false}
        field:=record.Field(j)
        if field.Embedded()||sel.Obj()!=field||info.Uses[x.Sel]!=field||!types.Identical(info.TypeOf(x),field.Type()){return out,false}
        out.field=field;out.ordinal=j
        return out,true
    }
    return out,false
}

func typedIRArchiveRootMapSource(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls,
    cutRefs map[string]*typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusRootCutPlan,error){
    fail:=func(reason string)(*typedIRArchiveFocusRootCutPlan,error){return nil,fmt.Errorf("focused checked map root-cut source: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||idx==nil||focus==nil||budget==nil||
        !focus.RootCutsOnly||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(cutRefs)!=1||len(focus.CutDeclarations)!=1||
        len(focus.Sites)!=1||focus.VisitedNodes<=0||focus.VisitedNodes>4096||root.row.End-root.row.Start>64<<10{return fail("exact bounded selected map root and cut")}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    errType:=types.Universe.Lookup("error").Type()
    if e!=nil||sig==nil||owner==nil||sig.Recv()==nil||sig.Variadic()||sig.Params().Len()<1||sig.Params().Len()>8||sig.Results().Len()!=2||
        sig.Results().At(0).Name()!=""||sig.Results().At(1).Name()!=""||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])||!types.Identical(sig.Results().At(1).Type(),errType){return fail("checked pointer receiver and unnamed bool/error result")}
    info:=root.owner.Info
    formals:=map[*types.Var]bool{}
    for _,field:=range root.decl.Type.Params.List{for _,name:=range field.Names{
        v,ok:=info.Defs[name].(*types.Var);if !ok||name.Name=="_"||formals[v]||!types.Identical(info.TypeOf(field.Type),v.Type()){return fail("exact named checked formal")}
        formals[v]=true
    }}
    if len(formals)!=sig.Params().Len(){return fail("complete formal object census")}
    for j:=0;j<sig.Params().Len();j++{if !formals[sig.Params().At(j)]{return fail("different actual parameter object")}}
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw)||root.decl.Body==nil{return fail("actual physical root source")}
    statements:=root.decl.Body.List
    // This profile admits one nil-dominated selected map read, two
    // distinct early-return controls and a single direct cut. It does
    // not infer a general map provider from a name or struct layout.
    if len(statements)!=4{return fail("bounded nil/map/absence/cut effect sequence")}
    m:=&typedIRArchiveRootMapPlan{signature:sig,receiver:owner}
    var ok bool
    m.nilGuard,ok=statements[0].(*ast.IfStmt);if !ok||m.nilGuard.Init!=nil||m.nilGuard.Else!=nil||len(m.nilGuard.Body.List)!=1{return fail("nil guard before map access")}
    nilCompare,ok:=ast.Unparen(m.nilGuard.Cond).(*ast.BinaryExpr);if !ok||nilCompare.Op!=token.EQL{return fail("checked receiver nil equality")}
    ident:=func(x ast.Expr)*ast.Ident{id,_:=ast.Unparen(x).(*ast.Ident);return id}
    left,right:=ident(nilCompare.X),ident(nilCompare.Y)
    if left==nil||right==nil{return fail("checked nil operands")}
    if info.Uses[right]==sig.Recv(){left,right=right,left}
    if info.Uses[left]!=sig.Recv()||info.Uses[right]!=types.Universe.Lookup("nil"){return fail("actual checked receiver and nil objects")}
    m.nilIdent=left
    earlyReturn:=func(stmt ast.Stmt)(*ast.ReturnStmt,bool){
        r,ok:=stmt.(*ast.ReturnStmt);if !ok||len(r.Results)!=2{return nil,false}
        c:=info.Types[ast.Unparen(r.Results[0])].Value
        return r,c!=nil&&c.Kind()==constant.Bool&&!constant.BoolVal(c)
    }
    m.nilReturn,ok=earlyReturn(m.nilGuard.Body.List[0]);if !ok{return fail("receiver nil returns false and checked error")}
    m.globalUse=ident(m.nilReturn.Results[1]);if m.globalUse==nil{return fail("single caller-owned package error read")}
    m.global,ok=info.Uses[m.globalUse].(*types.Var)
    if !ok||m.global.Pkg()!=root.owner.Type||m.global.Parent()!=root.owner.Type.Scope()||!types.Identical(m.global.Type(),errType){return fail("checked canonical package error read")}
    m.globalDecl,e=typedIRArchiveEndianReadDeclFor(l,root,idx,m.global,token.VAR,budget);if e!=nil{return fail(e.Error())}
    if !types.Identical(info.TypeOf(m.globalDecl.value),errType){return fail("checked explicit package error declaration")}
    m.assignment,ok=statements[1].(*ast.AssignStmt)
    if !ok||m.assignment.Tok!=token.DEFINE||len(m.assignment.Lhs)!=2||len(m.assignment.Rhs)!=1{return fail("actual comma-ok declaration")}
    a,b:=ident(m.assignment.Lhs[0]),ident(m.assignment.Lhs[1])
    if a==nil||b==nil||a.Name=="_"||b.Name=="_"{return fail("two checked local result objects")}
    m.elementLocal,ok=info.Defs[a].(*types.Var);if !ok{return fail("actual declared map element")}
    m.okLocal,ok=info.Defs[b].(*types.Var);if !ok||m.okLocal==m.elementLocal||!types.Identical(m.okLocal.Type(),types.Typ[types.Bool]){return fail("actual declared comma-ok bool")}
    m.index,ok=ast.Unparen(m.assignment.Rhs[0]).(*ast.IndexExpr);if !ok||!info.Types[m.index].HasOk(){return fail("actual checked map comma-ok index")}
    m.mapExpr,ok=ast.Unparen(m.index.X).(*ast.SelectorExpr);if !ok{return fail("selected receiver map field")}
    m.mapField,e=typedIRArchiveCheckedDirectReceiverFieldSource(root,m.mapExpr);if e!=nil{return fail(e.Error())};if m.mapField.field.Embedded(){return fail("unembedded selected receiver map field")}
    m.mapType,ok=types.Unalias(info.TypeOf(m.mapExpr)).Underlying().(*types.Map);if !ok{return fail("checked selected map type")}
    keyBasic,ok:=types.Unalias(m.mapType.Key()).Underlying().(*types.Basic)
    if !ok||keyBasic.Info()&(types.IsInteger|types.IsString)==0{return fail("bounded scalar checked map key")}
    pointer,ok:=types.Unalias(m.mapType.Elem()).(*types.Pointer);if !ok||!types.Identical(m.elementLocal.Type(),m.mapType.Elem()){return fail("checked nominal pointer map element")}
    element,ok:=types.Unalias(pointer.Elem()).(*types.Named)
    if !ok||element.Obj()==nil||element.Obj().Pkg()==nil||element.Obj().Pkg().Scope().Lookup(element.Obj().Name())!=element.Obj()||
        typedIRParamLen(element.TypeParams())!=0||(element.TypeArgs()!=nil&&element.TypeArgs().Len()!=0){return fail("actual named opaque pointer pointee")}
    _,ok=element.Underlying().(*types.Struct);if !ok{return fail("checked record pointer map element")}
    m.key,ok=typedIRArchiveRootMapFormalKey(info,sig,m.index.Index)
    if !ok||!types.Identical(info.TypeOf(m.key.expr),m.mapType.Key()){return fail("checked scalar formal or direct by-value formal key")}
    tuple,ok:=info.TypeOf(m.index).(*types.Tuple)
    if !ok||tuple.Len()!=2||!types.Identical(tuple.At(0).Type(),m.elementLocal.Type())||!types.Identical(tuple.At(1).Type(),m.okLocal.Type()){return fail("actual comma-ok typed tuple")}
    m.absentGuard,ok=statements[2].(*ast.IfStmt)
    if !ok||m.absentGuard.Init!=nil||m.absentGuard.Else!=nil||len(m.absentGuard.Body.List)!=1{return fail("checked absence guard before direct cut")}
    not,ok:=ast.Unparen(m.absentGuard.Cond).(*ast.UnaryExpr)
    if !ok||not.Op!=token.NOT{return fail("logical negation of actual comma-ok result")}
    m.okIdent=ident(not.X);if m.okIdent==nil||info.Uses[m.okIdent]!=m.okLocal{return fail("checked comma-ok status identity")}
    m.absentReturn,ok=earlyReturn(m.absentGuard.Body.List[0]);if !ok{return fail("absence returns false and concrete error")}
    m.errorLiteral,ok=ast.Unparen(m.absentReturn.Results[1]).(*ast.UnaryExpr)
    if !ok||m.errorLiteral.Op!=token.AND{return fail("actual fresh address-of-record error")}
    literal,ok:=ast.Unparen(m.errorLiteral.X).(*ast.CompositeLit);if !ok||len(literal.Elts)==0||len(literal.Elts)>16{return fail("bounded checked keyed error record")}
    ep,ok:=types.Unalias(info.TypeOf(m.errorLiteral)).(*types.Pointer);if !ok{return fail("checked concrete error pointer")}
    m.errorRecord,ok=types.Unalias(ep.Elem()).(*types.Named)
    if !ok||m.errorRecord.Obj()==nil||m.errorRecord.Obj().Pkg()!=root.owner.Type||root.owner.Type.Scope().Lookup(m.errorRecord.Obj().Name())!=m.errorRecord.Obj()||
        typedIRParamLen(m.errorRecord.TypeParams())!=0||(m.errorRecord.TypeArgs()!=nil&&m.errorRecord.TypeArgs().Len()!=0)||
        !typedIRFocusedRootCutSmallData(m.errorRecord)||!types.Identical(info.TypeOf(literal),m.errorRecord)||
        !types.Implements(ep,errType.Underlying().(*types.Interface)){return fail("actual small named record implements canonical error")}
    fields,ok:=m.errorRecord.Underlying().(*types.Struct);if !ok{return fail("actual keyed error record")}
    seenFields:=map[int]bool{}
    for _,raw:=range literal.Elts{
        kv,ok:=raw.(*ast.KeyValueExpr);if !ok{return fail("checked keyed error fields only")}
        k:=ident(kv.Key);if k==nil{return fail("actual error field identifier")}
        field,ok:=info.Uses[k].(*types.Var);if !ok||!field.IsField(){return fail("actual error field object")}
        j:=-1;for i:=0;i<fields.NumFields();i++{if fields.Field(i)==field{j=i}}
        if j<0||seenFields[j]||field.Embedded(){return fail("unique exact error field ordinal")};seenFields[j]=true
        value:=ast.Unparen(kv.Value);tv:=info.Types[value]
        f:=typedIRArchiveRootMapFieldValue{field:field,ordinal:j,value:value}
        if tv.Value!=nil{
            if tv.Value.Kind()!=constant.Int&&tv.Value.Kind()!=constant.Bool&&tv.Value.Kind()!=constant.String{return fail("checked scalar error constant")}
            f.constant=tv.Value
        }else{
            key,ok:=typedIRArchiveRootMapFormalKey(info,sig,value)
            if !ok||key.formal!=m.key.formal||key.field!=m.key.field||key.ordinal!=m.key.ordinal||!types.Identical(info.TypeOf(value),m.mapType.Key()){return fail("error records actual lookup key or scalar constant")}
            f.key=&key
        }
        if !types.AssignableTo(info.TypeOf(value),field.Type()){return fail("checked error field value type")}
        m.errorFields=append(m.errorFields,f)
    }
    m.cutReturn,ok=statements[3].(*ast.ReturnStmt);if !ok||len(m.cutReturn.Results)!=1{return fail("direct return of checked cut tuple")}
    m.cut,ok=ast.Unparen(m.cutReturn.Results[0]).(*ast.CallExpr);if !ok||m.cut.Ellipsis.IsValid()||len(m.cut.Args)!=sig.Params().Len(){return fail("ordinary checked cut argument roster")}
    m.method,ok=ast.Unparen(m.cut.Fun).(*ast.SelectorExpr);if !ok{return fail("checked direct cut method")}
    id:=ident(m.method.X);if id==nil||info.Uses[id]!=m.elementLocal{return fail("actual sampled comma-ok element receiver")}
    object,selection,generic,kind:=typedIRArchiveDiagnosticCallObject(info,m.cut.Fun)
    target,ok:=object.(*types.Func)
    if !ok||generic||kind!="direct_method"||target.Origin()!=target||selection==nil||selection.Obj()!=target||
        !types.Identical(selection.Recv(),m.mapType.Elem())||len(selection.Index())!=1{return fail("actual checked nominal pointer method cut")}
    m.selected=selection
    cs,ok:=target.Type().(*types.Signature);if !ok||cs.Recv()==nil||cs.Variadic()||
        !types.Identical(cs.Recv().Type(),m.mapType.Elem())||cs.Params().Len()!=sig.Params().Len()||cs.Results().Len()!=2{return fail("exact cut pointer and tuple signature")}
    for j,x:=range m.cut.Args{
        id:=ident(x);if id==nil||info.Uses[id]!=sig.Params().At(j)||!types.Identical(cs.Params().At(j).Type(),sig.Params().At(j).Type()){return fail("exact forwarded root formals")}
    }
    for j:=0;j<2;j++{if !types.Identical(cs.Results().At(j).Type(),sig.Results().At(j).Type()){return fail("checked cut result ABI")}}
    edge:=focus.Sites[0]
    cut:=cutRefs[focus.CutDeclarations[0].ID]
    if cut==nil||cut.row!=focus.CutDeclarations[0]||cut.origin!=target||cut.owner==nil||cut.owner.Info==nil||cut.decl==nil||cut.decl.Body==nil||
        cut.row.Generic||cut.row.Status!="source_checked_unprobed"||cut.owner.Info.Defs[cut.decl.Name]!=target||target.Pkg()!=cut.owner.Type||
        entries[target.Pkg().Path()]==nil||entries[target.Pkg().Path()].Status!="source_typechecked"||edge.Boundary!="explicit_root_cut"||
        edge.Site.Owner!=root.row.ID||edge.Site.GoFile!=root.row.GoFile||edge.Site.GoSHA256!=root.fileSHA||edge.Site.Target!=cut.row.ID||
        edge.Site.Kind!="direct_method"||edge.Site.Invocation!="call"||edge.Site.Generic||edge.Site.ClosureDepth!=0||
        edge.Site.Name!=target.Name()||edge.Site.Package!=target.Pkg().Path()||!typedIRArchiveClosureSelectionMatches(selection,edge.Site){return fail("exact checked unexpanded cut declaration/source identity")}
    lo,hi:=tf.Offset(m.cut.Pos()),tf.Offset(m.cut.End())
    if lo!=edge.Site.Start||hi!=edge.Site.End||lo<root.row.Start||hi>root.row.End||hi<=lo||externalSHA(root.raw.raw[lo:hi])!=edge.Site.SHA256{return fail("exact physical cut source span")}
    shown,e:=budget.typeText(cs);if e!=nil||shown!=cut.row.Signature{return fail("exact checked cut declaration signature")}
    recvText,e:=budget.typeText(selection.Recv());if e!=nil||recvText!=edge.Site.Receiver{return fail("exact checked cut receiver display")}
    if e:=typedIRArchiveRootCutTypeExtent([]types.Type{sig,cs,ep,m.mapType});e!=nil{return fail(e.Error())}
    return &typedIRArchiveFocusRootCutPlan{root:root,focus:focus,targets:map[*types.Func]*typedIRArchiveFocusDecl{target:cut},
       calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{m.cut:{call:m.cut,site:edge,target:cut}},fields:map[*ast.SelectorExpr]typedIRArchiveRootCutField{},mapPlan:m},nil
}
