package compiler

// Private checked byte-descriptor return profile with one canonical
// fixed-width endian read and an explicitly caller-owned error value.
// This is not a Go package initializer or a generalized global/provider.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveEndianReadDecl struct{
    file *ast.File
    spec *ast.ValueSpec
    name *ast.Ident
    value ast.Expr
    path, fileSHA, declSHA string
    span [2]int
}
type typedIRArchiveEndianReadConst struct{
    object *types.Const
    source typedIRArchiveEndianReadDecl
}
type typedIRArchiveFocusEndianReadSource struct{
    root *typedIRArchiveFocusDecl
    sig *types.Signature
    data,flag *types.Var
    locals map[*types.Var]*ast.AssignStmt
    constants map[*types.Const]typedIRArchiveEndianReadConst
    constUses map[*ast.Ident]*types.Const
    cut *types.Var
    cutSource typedIRArchiveEndianReadDecl
    cutUses map[*ast.Ident]bool
    endian *types.Var
    endianValue,methodSelector *ast.SelectorExpr
    method *types.Func
    selection *types.Selection
    bound *types.Signature
    call *ast.CallExpr
    width int
    site [2]int
    returns []*ast.ReturnStmt
    guards []*ast.IfStmt
    assignments []*ast.AssignStmt
}
func typedIRArchiveEndianReadInteger(t types.Type)bool{
    if t==nil{return false}
    b,ok:=types.Unalias(t).Underlying().(*types.Basic)
    return ok&&b.Info()&types.IsInteger!=0
}
func typedIRArchiveEndianReadBool(t types.Type)bool{
    if t==nil{return false}
    b,ok:=types.Unalias(t).Underlying().(*types.Basic)
    return ok&&b.Info()&types.IsBoolean!=0
}
// Locate a unique actual package-scope checker object in its selected
// physical file (including a companion file), with bounded source
// work and exact explicit initializer. Never synthesize a source owner.
func typedIRArchiveEndianReadDeclFor(l *typedIRLoader,root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,
    obj types.Object,kind token.Token,budget *typedIRArchiveFocusBudget)(typedIRArchiveEndianReadDecl,error){
    var none typedIRArchiveEndianReadDecl
    fail:=func(reason string)(typedIRArchiveEndianReadDecl,error){return none,fmt.Errorf("focused endian read package declaration: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||idx==nil||obj==nil||budget==nil||
        obj.Pkg()!=root.owner.Type||obj.Parent()!=root.owner.Type.Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{
        return fail("different actual checked package owner")
    }
    count:=0
    var found typedIRArchiveEndianReadDecl
    for _,file:=range root.owner.Files{
        if file==nil||len(file.Decls)>65536-count{return fail("bounded actual declaration roster")}
        count+=len(file.Decls)
        for _,node:=range file.Decls{
            gd,ok:=node.(*ast.GenDecl);if !ok||gd.Tok!=kind{continue}
            if len(gd.Specs)>65536-count{return fail("bounded actual declaration specs")};count+=len(gd.Specs)
            for _,raw:=range gd.Specs{
                spec,ok:=raw.(*ast.ValueSpec);if !ok{return fail("different actual value specification")}
                if len(spec.Names)>65536-count{return fail("bounded actual declaration names")};count+=len(spec.Names)
                for j,id:=range spec.Names{
                    if root.owner.Info.Defs[id]!=obj{continue}
                    if found.spec!=nil||id.Pos()!=obj.Pos()||id.Name!=obj.Name()||len(spec.Names)!=len(spec.Values)||
                        j>=len(spec.Values){return fail("different exact explicit package value")}
                    source,ok:=idx.files[file]
                    tf:=l.c.fs.File(file.Pos())
                    if !ok||tf==nil||tf.Size()!=len(source.raw.raw)||source.sha==""||
                        l.c.fs.File(spec.Pos())!=tf||l.c.fs.File(spec.End())!=tf{return fail("different exact selected declaration file")}
                    start,end:=tf.Offset(spec.Pos()),tf.Offset(spec.End())
                    if start<0||end<=start||end>len(source.raw.raw)||end-start>4096{return fail("bounded exact package declaration span")}
                    if e:=budget.spendHash(end-start);e!=nil{return none,e}
                    found=typedIRArchiveEndianReadDecl{file:file,spec:spec,name:id,value:spec.Values[j],
                        path:source.raw.logical,fileSHA:source.sha,declSHA:externalSHA(source.raw.raw[start:end]),span:[2]int{start,end}}
                }
            }
        }
    }
    if found.spec==nil{return fail("missing exact selected package declaration")}
    return found,nil
}

func typedIRArchiveFocusEndianReadSourceFor(l *typedIRLoader,root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,
    focus *typedIRArchiveDiagnosticFocusedCalls,sig *types.Signature,checkStock func(*types.Package)bool,
    budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusEndianReadSource,error){
    fail:=func(reason string)(*typedIRArchiveFocusEndianReadSource,error){return nil,fmt.Errorf("focused endian read source: %s",reason)}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8]);errType:=types.Universe.Lookup("error").Type()
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||root.file==nil||root.decl==nil||
        root.decl.Body==nil||idx==nil||budget==nil||checkStock==nil||focus==nil||!focus.Complete||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.Sites)>64||
        sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=2||sig.Results().Len()!=3||
        !types.Identical(sig.Params().At(0).Type(),byteSlice)||!typedIRArchiveEndianReadInteger(sig.Params().At(1).Type())||
        !types.Identical(sig.Results().At(0).Type(),byteSlice)||!types.Identical(sig.Results().At(1).Type(),byteSlice)||
        !types.Identical(sig.Results().At(2).Type(),errType)||len(root.decl.Body.List)<2||len(root.decl.Body.List)>32{
        return fail("different bounded receiverless byte descriptor/error signature")
    }
    named:=sig.Results().At(0).Name()!=""
    for j:=0;j<3;j++{if (sig.Results().At(j).Name()!="")!=named{return fail("different named result slot profile")}}
    info:=root.owner.Info
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual checked source file")}
    out:=&typedIRArchiveFocusEndianReadSource{root:root,sig:sig,data:sig.Params().At(0),flag:sig.Params().At(1),
        locals:map[*types.Var]*ast.AssignStmt{},constants:map[*types.Const]typedIRArchiveEndianReadConst{},constUses:map[*ast.Ident]*types.Const{},cutUses:map[*ast.Ident]bool{}}
    uses:=func(expr ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(expr).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
    exactConst:=func(id *ast.Ident,obj *types.Const)bool{
        if obj==nil||obj.Pkg()!=root.owner.Type||obj.Val()==nil||obj.Val().Kind()!=constant.Int||
            !typedIRArchiveEndianReadInteger(obj.Type())||out.constUses[id]!=nil{return false}
        actual:=info.Types[id].Value
        if actual==nil||actual.Kind()!=constant.Int||!constant.Compare(actual,token.EQL,obj.Val()){return false}
        if _,ok:=out.constants[obj];!ok{
            if len(out.constants)>=16{return false}
            decl,e:=typedIRArchiveEndianReadDeclFor(l,root,idx,obj,token.CONST,budget);if e!=nil{return false}
            // Actual checker constant value and explicit constant expression;
            // no inherited/iota or unproved runtime call source.
            sourceValue:=info.Types[decl.value].Value
            if sourceValue==nil||sourceValue.Kind()!=constant.Int||!constant.Compare(sourceValue,token.EQL,obj.Val()){return false}
            safe:=true;nodes:=0
            ast.Inspect(decl.value,func(n ast.Node)bool{
                if n==nil{return safe};nodes++
                switch x:=n.(type){
                case *ast.BasicLit:safe=safe&&x.Kind==token.INT
                case *ast.BinaryExpr,*ast.UnaryExpr,*ast.ParenExpr:
                default:safe=false
                }
                return safe&&nodes<=64
            })
            if !safe||nodes>64{return false}
            out.constants[obj]=typedIRArchiveEndianReadConst{obj,decl}
        }
        out.constUses[id]=obj;return true
    }
    errorExpr:=func(expr ast.Expr)bool{
        id,ok:=ast.Unparen(expr).(*ast.Ident)
        if !ok{return false}
        if info.Uses[id]==types.Universe.Lookup("nil"){return true}
        v,ok:=info.Uses[id].(*types.Var)
        if !ok||v==nil||!types.Identical(v.Type(),errType)||v.Pkg()!=root.owner.Type||v.Parent()!=v.Pkg().Scope()||out.cutUses[id]{return false}
        if out.cut!=nil&&out.cut!=v{return false}
        if out.cut==nil{
            decl,e:=typedIRArchiveEndianReadDeclFor(l,root,idx,v,token.VAR,budget);if e!=nil{return false}
            call,ok:=ast.Unparen(decl.value).(*ast.CallExpr)
            if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
            fnExpr,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
            if !ok||info.Selections[fnExpr]!=nil{return false}
            pkgIdent,ok:=ast.Unparen(fnExpr.X).(*ast.Ident);if !ok{return false}
            pn,ok:=info.Uses[pkgIdent].(*types.PkgName)
            fn,fnOK:=info.Uses[fnExpr.Sel].(*types.Func)
            if !ok||!fnOK||pn.Imported()==nil||pn.Imported().Path()!="errors"||fn.Pkg()!=pn.Imported()||
                fn.Name()!="New"||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn||!checkStock(fn.Pkg())||
                !types.Identical(info.TypeOf(call),errType){return false}
            lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
            if !ok||lit.Kind!=token.STRING||info.Types[lit].Value==nil||info.Types[lit].Value.Kind()!=constant.String{return false}
            out.cut=v;out.cutSource=decl
        }
        out.cutUses[id]=true;return true
    }
    var scalar func(ast.Expr,int)bool
    var descriptor func(ast.Expr,int,bool)bool
    descriptor=func(expr ast.Expr,depth int,nilOK bool)bool{
        if depth>32||expr==nil{return false}
        if uses(expr,out.data){return true}
        if nilOK&&uses(expr,types.Universe.Lookup("nil")){return true}
        view,ok:=ast.Unparen(expr).(*ast.SliceExpr)
        return ok&&uses(view.X,out.data)&&types.Identical(info.TypeOf(view),byteSlice)&&!view.Slice3&&view.Max==nil&&
            (view.Low==nil||scalar(view.Low,depth+1))&&(view.High==nil||scalar(view.High,depth+1))
    }
    scalar=func(expr ast.Expr,depth int)bool{
        if depth>32||expr==nil{return false}
        t:=info.TypeOf(expr)
        if !typedIRArchiveEndianReadInteger(t)&&!typedIRArchiveEndianReadBool(t){return false}
        switch x:=ast.Unparen(expr).(type){
        case *ast.BasicLit:
            v:=info.Types[x].Value;return x.Kind==token.INT&&v!=nil&&v.Kind()==constant.Int
        case *ast.Ident:
            obj:=info.Uses[x]
            if v,ok:=obj.(*types.Var);ok{return v==out.flag||out.locals[v]!=nil}
            if v,ok:=obj.(*types.Const);ok{
                if v.Pkg()==nil{return v.Parent()==types.Universe&&types.Universe.Lookup(v.Name())==v&&v.Val()!=nil&&v.Val().Kind()==constant.Bool}
                return exactConst(x,v)
            }
            return false
        case *ast.BinaryExpr:
            switch x.Op{
            case token.ADD,token.SUB,token.AND,token.OR,token.XOR,token.AND_NOT,token.SHL,token.SHR,
                token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
                return scalar(x.X,depth+1)&&scalar(x.Y,depth+1)
            }
            return false
        case *ast.CallExpr:
            if x.Ellipsis.IsValid()||len(x.Args)!=1{return false}
            if uses(x.Fun,types.Universe.Lookup("len")){
                return descriptor(x.Args[0],depth+1,false)&&types.Identical(t,types.Typ[types.Int])
            }
            if info.Types[x.Fun].IsType(){
                return typedIRArchiveEndianReadInteger(t)&&scalar(x.Args[0],depth+1)
            }
            if out.call!=nil{return false}
            methodSelector,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);if !ok{return false}
            valueSelector,ok:=ast.Unparen(methodSelector.X).(*ast.SelectorExpr);if !ok||info.Selections[valueSelector]!=nil{return false}
            pkgIdent,ok:=ast.Unparen(valueSelector.X).(*ast.Ident);if !ok{return false}
            pn,ok:=info.Uses[pkgIdent].(*types.PkgName)
            owner,ownerOK:=info.Uses[valueSelector.Sel].(*types.Var)
            if !ok||!ownerOK||pn.Imported()==nil||owner.Pkg()!=pn.Imported()||owner.Pkg().Path()!="encoding/binary"||
                !checkStock(owner.Pkg())||owner.Pkg().Scope().Lookup(owner.Name())!=owner||
                (owner.Name()!="LittleEndian"&&owner.Name()!="BigEndian"){return false}
            recv,ok:=types.Unalias(owner.Type()).(*types.Named);if !ok||recv.Obj()==nil||recv.Obj().Pkg()!=owner.Pkg()||!types.Identical(info.TypeOf(valueSelector),recv){return false}
            name:="littleEndian";if owner.Name()=="BigEndian"{name="bigEndian"}
            sh,ok:=recv.Underlying().(*types.Struct);if !ok||sh.NumFields()!=0||recv.Obj().Name()!=name{return false}
            sel:=info.Selections[methodSelector];method,ok:=info.Uses[methodSelector.Sel].(*types.Func)
            if sel==nil||sel.Kind()!=types.MethodVal||sel.Indirect()||len(sel.Index())!=1||!ok||method==nil||
                method.Origin()!=method||sel.Obj()!=method||method.Pkg()!=owner.Pkg()||!types.Identical(sel.Recv(),recv){return false}
            checked:=types.NewMethodSet(recv).Lookup(method.Pkg(),method.Name())
            if checked==nil||checked.Obj()!=method||len(checked.Index())!=1||checked.Index()[0]!=sel.Index()[0]{return false}
            width:=map[string]int{"Uint16":2,"Uint32":4,"Uint64":8}[method.Name()]
            kind:=map[int]types.BasicKind{2:types.Uint16,4:types.Uint32,8:types.Uint64}[width]
            full,ok:=method.Type().(*types.Signature);bound,boundOK:=info.TypeOf(x.Fun).(*types.Signature)
            if width==0||!ok||!boundOK||full.Recv()==nil||!types.Identical(full.Recv().Type(),recv)||
                full.Params().Len()!=1||full.Results().Len()!=1||!types.Identical(full.Params().At(0).Type(),byteSlice)||
                !types.Identical(full.Results().At(0).Type(),types.Typ[kind])||!types.Identical(t,types.Typ[kind])||
                !typedIRStockBoundSignatureMatches(bound,full)||!descriptor(x.Args[0],depth+1,false)||out.call!=nil{return false}
            if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf{return false}
            site:=[2]int{tf.Offset(x.Pos()),tf.Offset(x.End())}
            if site[0]<root.row.Start||site[1]<=site[0]||site[1]>root.row.End||site[1]>len(root.raw.raw){return false}
            if e:=budget.spendHash(site[1]-site[0]);e!=nil{return false}
            recvText,e:=budget.typeText(recv);if e!=nil{return false}
            callSHA:=externalSHA(root.raw.raw[site[0]:site[1]])
            matches:=0
            for _,edge:=range focus.Sites{row:=edge.Site;if row.Start!=site[0]||row.End!=site[1]{continue}
                if row.Owner!=root.row.ID||row.Package!=owner.Pkg().Path()||row.Name!=method.Name()||row.Kind!="opaque_callable"||
                    edge.Boundary!="opaque_package"||len(row.Selection)!=1||row.Selection[0]!=sel.Index()[0]||row.Indirect||
                    row.Generic||row.Target!=""||row.Receiver!=recvText||row.GoFile!=root.raw.logical||row.GoSHA256!=root.fileSHA||
                    row.SHA256!=callSHA||row.Invocation!="call"||row.ClosureDepth!=0{return false}
                matches++
            }
            if matches!=1{return false}
            out.endian,out.endianValue,out.methodSelector,out.method,out.selection,out.bound,out.call,out.width,out.site=
                owner,valueSelector,methodSelector,method,sel,bound,x,width,site
            return true
        }
        return false
    }
    ret:=func(r *ast.ReturnStmt)bool{
        if r==nil||len(r.Results)!=3||!descriptor(r.Results[0],0,true)||!descriptor(r.Results[1],0,true)||!errorExpr(r.Results[2]){return false}
        out.returns=append(out.returns,r);return true
    }
    list:=root.decl.Body.List
    for i,node:=range list{
        switch stmt:=node.(type){
        case *ast.IfStmt:
            if i==len(list)-1||stmt.Init!=nil||stmt.Else!=nil||stmt.Body==nil||len(stmt.Body.List)!=1||
                !typedIRArchiveEndianReadBool(info.TypeOf(stmt.Cond))||!scalar(stmt.Cond,0){return fail("different checked early-return condition")}
            r,ok:=stmt.Body.List[0].(*ast.ReturnStmt);if !ok||!ret(r){return fail("different checked early descriptor/error return")}
            out.guards=append(out.guards,stmt)
        case *ast.AssignStmt:
            if i==len(list)-1||stmt.Tok!=token.DEFINE||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1{return fail("different checked private scalar declaration")}
            id,ok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident);if !ok{return fail("different actual private scalar identifier")}
            obj,ok:=info.Defs[id].(*types.Var)
            if !ok||obj==nil||obj.Pkg()!=root.owner.Type||obj.Parent()==obj.Pkg().Scope()||obj.Name()!=id.Name||obj.Pos()!=id.Pos()||
                out.locals[obj]!=nil||!typedIRArchiveEndianReadInteger(obj.Type())||!scalar(stmt.Rhs[0],0){return fail("different actual checked private scalar value")}
            out.locals[obj]=stmt;out.assignments=append(out.assignments,stmt)
        case *ast.ReturnStmt:
            if i!=len(list)-1||!ret(stmt){return fail("different checked final live descriptor/error return")}
        default:return fail("unproved source statement outside straight early-return descriptor profile")
        }
    }
    if out.call==nil||out.cut==nil||len(out.cutUses)==0||len(out.guards)==0||len(out.returns)!=len(out.guards)+1||
        len(out.locals)==0{return fail("missing complete checked endian/error/descriptor ownership")}
    return out,nil
}
