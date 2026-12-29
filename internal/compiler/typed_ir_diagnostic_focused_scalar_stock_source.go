package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveScalarStockCall struct {
    call *ast.CallExpr
    methodSelector,receiver *ast.SelectorExpr
    fn *types.Func
    selection *types.Selection
    variable *types.Var
    signature *types.Signature
    site [2]int
    width int
    guards []*ast.IfStmt // nearest-first exact enclosing source lower bounds
    views map[int]*typedIRScalarStockAffineView // exact affine stock input occurrences only
}
type typedIRArchiveFocusScalarStockSource struct{
    root *typedIRArchiveFocusDecl
    signature *types.Signature
    calls map[*ast.CallExpr]typedIRArchiveScalarStockCall
    sites map[[2]int]typedIRArchiveScalarStockCall
    methods map[*types.Func]bool
    methodSelectors map[*ast.SelectorExpr]bool
    receivers map[*ast.Ident]*types.Var
    formals map[*types.Var]bool
    affine *typedIRScalarStockAffineSource // independently checked for a view or counted loop
    counted *typedIRScalarStockCountedSource
}
func typedIRArchiveScalarStockType(t types.Type)bool{
    if t==nil{return false}
    b,ok:=types.Unalias(t).Underlying().(*types.Basic)
    return ok&&b.Info()&(types.IsInteger|types.IsBoolean)!=0&&b.Kind()!=types.UnsafePointer
}
func typedIRArchiveScalarStockCandidate(sig *types.Signature,focus *typedIRArchiveDiagnosticFocusedCalls)bool{
    if sig==nil||focus==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()<1||sig.Params().Len()>8||
        sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!typedIRArchiveScalarStockType(sig.Results().At(0).Type()){
        return false
    }
    endian,lexical:=false,false
    for _,edge:=range focus.Sites{
        if edge.Site.Kind!="opaque_callable"{continue}
        if edge.Site.Package=="encoding/binary"&&edge.Site.Receiver!=""{endian=true}
        if edge.Site.Package=="bytes"&&edge.Site.Receiver==""{lexical=true}
    }
    // Only this new mixed read-only stock family; existing single
    // endian and other private local profiles retain their routes.
    return endian&&lexical
}
func typedIRArchiveFocusScalarStockSourceFor(l *typedIRLoader,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
    sig *types.Signature,checkStock func(*types.Package)bool,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusScalarStockSource,error){
    fail:=func(reason string)(*typedIRArchiveFocusScalarStockSource,error){return nil,fmt.Errorf("focused scalar stock source: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||root.file==nil||root.decl==nil||
        root.decl.Body==nil||budget==nil||checkStock==nil||focus==nil||!focus.Complete||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.Sites)>64||
        !typedIRArchiveScalarStockCandidate(sig,focus){return fail("different bounded receiverless scalar signature")}
    info:=root.owner.Info
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different exact checked source file")}
    out:=&typedIRArchiveFocusScalarStockSource{root:root,signature:sig,calls:map[*ast.CallExpr]typedIRArchiveScalarStockCall{},
        sites:map[[2]int]typedIRArchiveScalarStockCall{},methods:map[*types.Func]bool{},methodSelectors:map[*ast.SelectorExpr]bool{},
        receivers:map[*ast.Ident]*types.Var{},formals:map[*types.Var]bool{}}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    locals:=map[*types.Var]bool{}
    for i:=0;i<sig.Params().Len();i++{
        v:=sig.Params().At(i);if v.Name()==""||v.Name()=="_"{return fail("different named checked formal")}
        if types.Identical(v.Type(),byts){out.formals[v]=true
        }else if typedIRArchiveScalarStockType(v.Type()){locals[v]=true
        }else{return fail("unproved nonprimitive scalar/byte descriptor formal")}
    }
    if len(out.formals)==0{return fail("missing actual byte descriptor formal")}
    edges:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    for _,edge:=range focus.Sites{
        k:=[2]int{edge.Site.Start,edge.Site.End};if edges[k].Site.Owner!=""{return fail("duplicate checked call source")}
        if edge.Site.Owner!=root.row.ID||edge.Site.GoFile!=root.row.GoFile||edge.Site.GoSHA256!=root.fileSHA||
            edge.Site.Start<root.row.Start||edge.Site.End>root.row.End||edge.Site.End<=edge.Site.Start||edge.Site.Generic||
            edge.Site.Invocation!="call"||edge.Site.ClosureDepth!=0{return fail("different checked call source identity")}
        edges[k]=edge
    }
    formal:=func(expr ast.Expr)*types.Var{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil}
        v,ok:=info.Uses[id].(*types.Var);if !ok||!out.formals[v]{return nil};return v
    }
    directLen:=func(expr ast.Expr)*types.Var{
        call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return nil}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        if !ok||info.Uses[id]!=types.Universe.Lookup("len"){return nil}
        return formal(call.Args[0])
    }
    var bounds func(ast.Expr,map[*types.Var]int)
    bounds=func(expr ast.Expr,target map[*types.Var]int){
        x,ok:=ast.Unparen(expr).(*ast.BinaryExpr);if !ok{return}
        if x.Op==token.LAND{bounds(x.X,target);bounds(x.Y,target);return}
        if x.Op!=token.EQL&&x.Op!=token.GEQ&&x.Op!=token.GTR{return}
        v:=directLen(x.X);if v==nil{return}
        tv:=info.Types[x.Y]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int{return}
        n,ok:=constant.Int64Val(tv.Value);if !ok||n<0||n>4096{return}
        if x.Op==token.GTR{n++}
        if int(n)>target[v]{target[v]=int(n)}
    }
    parents:=parentNodes(root.decl.Body)
    affine:=typedIRScalarStockAffineCandidate(info,root.decl.Body,out.formals)
    counted:=typedIRScalarStockCountedCandidate(info,root.decl.Body,affine)
    matched:=map[[2]int]bool{}
    callSource:=func(call *ast.CallExpr,guard map[*types.Var]int)bool{
        if call==nil||call.Ellipsis.IsValid()||l.c.fs.File(call.Pos())!=tf||l.c.fs.File(call.End())!=tf{return false}
        key:=[2]int{tf.Offset(call.Pos()),tf.Offset(call.End())}
        edge,ok:=edges[key]
        if !ok||matched[key]||key[0]<0||key[1]>len(root.raw.raw)||key[0]>=key[1]||budget.spendHash(key[1]-key[0])!=nil||edge.Site.SHA256!=externalSHA(root.raw.raw[key[0]:key[1]]){return false}
        matched[key]=true
        obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,call.Fun)
        if generic{return false}
        if kind=="builtin"{return obj==types.Universe.Lookup("len")&&edge.Site.Kind=="builtin"&&edge.Site.Name=="len"&&edge.Site.Package==""&&edge.Boundary==""&&directLen(call)!=nil}
        if kind=="conversion"{return false} // conversions require a separate checked scalar dataflow scope
        fn,ok:=obj.(*types.Func)
        selector,ok2:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if !ok||!ok2||fn==nil||fn.Origin()!=fn||fn.Pkg()==nil||!checkStock(fn.Pkg())||
            edge.Site.Package!=fn.Pkg().Path()||edge.Site.Name!=fn.Name()||edge.Site.Kind!="opaque_callable"||edge.Boundary!="opaque_package"||
            edge.Site.Target!=""||info.Uses[selector.Sel]!=fn{return false}
        bound,ok:=info.TypeOf(call.Fun).(*types.Signature)
        if !ok||bound.Recv()!=nil||bound.Variadic()||bound.Results().Len()!=1||!typedIRArchiveScalarStockType(bound.Results().At(0).Type())||
            !types.Identical(info.TypeOf(call),bound.Results().At(0).Type()){return false}
        row:=typedIRArchiveScalarStockCall{call:call,fn:fn,signature:bound,site:key}
        switch fn.Pkg().Path(){
        case "encoding/binary":
            if kind!="direct_method"||sel==nil||sel.Kind()!=types.MethodVal||sel.Indirect()||len(sel.Index())!=1||
                len(edge.Site.Selection)!=1||edge.Site.Selection[0]!=sel.Index()[0]||edge.Site.Indirect||
                len(call.Args)!=1||bound.Params().Len()!=1||!types.Identical(bound.Params().At(0).Type(),byts){return false}
            receiver,ok:=ast.Unparen(selector.X).(*ast.SelectorExpr);if !ok||info.Selections[receiver]!=nil{return false}
            pn,ok:=ast.Unparen(receiver.X).(*ast.Ident);if !ok{return false}
            pkg,ok:=info.Uses[pn].(*types.PkgName);variable,ok2:=info.Uses[receiver.Sel].(*types.Var)
            if !ok||!ok2||pkg.Imported()!=fn.Pkg()||variable.Pkg()!=fn.Pkg()||fn.Pkg().Scope().Lookup(variable.Name())!=variable||
                (variable.Name()!="BigEndian"&&variable.Name()!="LittleEndian")||!types.Identical(info.TypeOf(receiver),sel.Recv())||
                !types.Identical(variable.Type(),sel.Recv()){return false}
            switch fn.Name(){case "Uint16":row.width=2;case "Uint32":row.width=4;case "Uint64":row.width=8;default:return false}
            if v:=formal(call.Args[0]);v!=nil{
                if guard[v]<row.width{return false}
                for node:=ast.Node(call);node!=nil;node=parents[node]{
                    if enclosing,ok:=parents[node].(*ast.IfStmt);ok&&enclosing.Body==node{
                        one:=map[*types.Var]int{};bounds(enclosing.Cond,one)
                        if one[v]>=row.width{row.guards=append(row.guards,enclosing)}
                    }
                }
                if len(row.guards)==0||len(row.guards)>32{return false}
            }else{
                view,ok:=affine.view(info,call.Args[0],call,row.width,parents)
                if !ok{return false}
                row.views=map[int]*typedIRScalarStockAffineView{0:view};out.affine=affine
            }
            row.methodSelector,row.receiver,row.selection,row.variable=selector,receiver,sel,variable
            out.methodSelectors[selector]=true;out.methods[fn]=true;out.receivers[receiver.Sel]=variable
        case "bytes":
            if kind!="direct_function"||sel!=nil||len(edge.Site.Selection)!=0||edge.Site.Receiver!=""||
                fn.Pkg().Scope().Lookup(fn.Name())!=fn||len(call.Args)!=2{return false}
            for i,arg:=range call.Args{
                if formal(arg)!=nil{continue}
                view,ok:=affine.view(info,arg,call,0,parents);if !ok{return false}
                if row.views==nil{row.views=map[int]*typedIRScalarStockAffineView{}}
                row.views[i]=view;out.affine=affine
            }
            op,known,e:=typedIRBytesSignature(fn)
            // These exact ordinary provider variants do not depend on
            // an ordinary command/profile side grant.
            if e!=nil||!known||(op.name!="Compare"&&op.name!="Equal")||!types.Identical(bound,fn.Type()){return false}
        default:return false
        }
        out.calls[call]=row;out.sites[key]=row;return true
    }
    var scalar func(ast.Expr,map[*types.Var]int,int)bool
    scalar=func(expr ast.Expr,guard map[*types.Var]int,depth int)bool{
        if expr==nil||depth>32||!typedIRArchiveScalarStockType(info.TypeOf(expr)){return false}
        switch x:=ast.Unparen(expr).(type){
        case *ast.BasicLit:
            tv:=info.Types[x];return x.Kind==token.INT&&tv.Value!=nil&&tv.Value.Kind()==constant.Int
        case *ast.Ident:
            if v,ok:=info.Uses[x].(*types.Var);ok{return locals[v]}
            return info.Uses[x]==types.Universe.Lookup("true")||info.Uses[x]==types.Universe.Lookup("false")
        case *ast.CallExpr:return callSource(x,guard)
        case *ast.UnaryExpr:
            return (x.Op==token.ADD||x.Op==token.SUB||x.Op==token.NOT||x.Op==token.XOR)&&scalar(x.X,guard,depth+1)
        case *ast.BinaryExpr:
            switch x.Op{case token.LAND,token.LOR,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.ADD,token.SUB,
                token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT:
                return scalar(x.X,guard,depth+1)&&scalar(x.Y,guard,depth+1)
            }
        }
        return false
    }
    count:=0
    var stmt func(ast.Stmt,map[*types.Var]int,int)bool
    stmt=func(node ast.Stmt,guard map[*types.Var]int,depth int)bool{
        if node==nil||depth>32||count>=128{return false};count++
        switch x:=node.(type){
        case *ast.BlockStmt:
            for _,s:=range x.List{if !stmt(s,guard,depth+1){return false}};return true
        case *ast.IfStmt:
            if x.Init!=nil||!scalar(x.Cond,guard,depth+1){return false}
            inside:=map[*types.Var]int{};for v,n:=range guard{inside[v]=n};bounds(x.Cond,inside)
            return stmt(x.Body,inside,depth+1)&&(x.Else==nil||stmt(x.Else,guard,depth+1))
        case *ast.AssignStmt:
            if (x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN)||len(x.Lhs)!=len(x.Rhs)||len(x.Lhs)==0{return false}
            for _,value:=range x.Rhs{if !scalar(value,guard,depth+1){return false}}
            for _,lhs:=range x.Lhs{
                id,ok:=ast.Unparen(lhs).(*ast.Ident);if !ok||id.Name=="_"{return false}
                variable,declared:=info.Defs[id].(*types.Var)
                if !declared{variable,_=info.Uses[id].(*types.Var);if !locals[variable]{return false}}
                if variable==nil||!typedIRArchiveScalarStockType(variable.Type())||variable.Pkg()!=root.owner.Type||variable.Parent()==root.owner.Type.Scope(){return false}
                locals[variable]=true
            }
            return true
        case *ast.ForStmt:
            if counted==nil||counted.node!=x||out.counted!=nil{return false}
            out.counted=counted;out.affine=affine;return true
        case *ast.ReturnStmt:
            return len(x.Results)==1&&scalar(x.Results[0],guard,depth+1)
        }
        return false
    }
    if !stmt(root.decl.Body,map[*types.Var]int{},0)||len(matched)!=len(edges)||len(out.methods)==0||len(out.calls)<2||
        len(out.calls)>24{return fail("unproved scalar source operation, descriptor write or guarded stock call")}
    return out,nil
}
