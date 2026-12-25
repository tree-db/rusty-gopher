package compiler

// Measured explicit Linux filepath Base/Dir/FromSlash source preflight
// expansion. This proof authenticates only the original selected source
// operation chain. It neither implements nor admits a new Rust provider.

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

const typedIRByteLexicalExtendedPathRole = "stock_filepath_base_dir_fromslash_checked"
// The runtime role is distinct: the measured empty-observer source role
// retains its unconditional refusal to emit either instructions or assets.
const typedIRByteLexicalExtendedPathRuntimeRole = "stock_filepath_base_dir_fromslash_runtime_checked"
// Exact separately qualified pinned Linux raw-byte kernel from #903.
const typedIRByteLexicalExtendedPathRuntimeKernelSHA = "b9bfc14af7e81c632308ec50125cbd5da5f8074c4afbfc9f0a3746dd86a72448"

func typedIRByteLexicalOperationsForScope(extended bool)[]typedIRByteLexicalOperation{
    original:=typedIRByteLexicalOperations()
    if !extended{return original}
    out:=append([]typedIRByteLexicalOperation{},original[:1]...)
    out=append(out,
        typedIRByteLexicalOperation{"path/filepath","Dir","dir","filepath-dir",[]types.BasicKind{types.String},types.String},
        typedIRByteLexicalOperation{"path/filepath","FromSlash","from_slash","filepath-from-slash",[]types.BasicKind{types.String},types.String})
    return append(out,original[1:]...)
}

func typedIRByteLexicalLazyMethod(source *typedIRCheckedStockStartupSource,named *types.Named,name string,
    params,results []types.Type)(*ast.FuncDecl,*types.Func,error){
    fail:=func()(*ast.FuncDecl,*types.Func,error){return nil,nil,fmt.Errorf("different actual selected filepath lazybuf method: %s",name)}
    if source==nil||source.checked==nil||source.info==nil||named==nil||named.Obj()==nil||named.Obj().Pkg()!=source.checked{return fail()}
    ptr:=types.NewPointer(named)
    selection:=types.NewMethodSet(ptr).Lookup(source.checked,name)
    if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return fail()}
    fn,_:=selection.Obj().(*types.Func)
    if fn==nil||fn.Origin()!=fn||fn.Pkg()!=source.checked||fn.Name()!=name||fn.Exported(){return fail()}
    declared,_:=fn.Type().(*types.Signature)
    bound:=typedIRSignatureWithoutReceiver(selection.Type())
    if declared==nil||declared.Recv()==nil||!types.Identical(declared.Recv().Type(),ptr)||
        typedIRParamLen(declared.TypeParams())!=0||typedIRParamLen(declared.RecvTypeParams())!=0||
        bound==nil||!irStdSignature(bound,false,params,results){return fail()}
    d:=source.declaration(fn)
    if d==nil||d.Body==nil||source.info.Defs[d.Name]!=fn{return fail()}
    return d,fn,nil
}

// Independently enumerate the actual direct original call objects in
// each full physically pinned function. A method call must be a direct
// canonical lazybuf selection on the one original local value. No other
// method, imported function, unknown call or host operation is admitted.
func typedIRByteLexicalPathCallCensus(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,
    funcs map[types.Object]int,receiver *types.Var,methods map[*types.Func]int)bool{
    if source==nil||source.info==nil||d==nil||d.Body==nil{return false}
    seen:=map[types.Object]int{}
    seenMethods:=map[*types.Func]int{}
    for obj,count:=range funcs{if obj==nil||count<=0{return false}}
    for method,count:=range methods{if method==nil||count<=0||receiver==nil{return false}}
    valid:=true
    ast.Inspect(d.Body,func(n ast.Node)bool{
        if !valid{return false}
        if _,nested:=n.(*ast.FuncLit);nested{valid=false;return false}
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        if call.Ellipsis.IsValid(){valid=false;return false}
        if sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);ok{
            selection:=source.info.Selections[sel]
            if selection!=nil{
                method,_:=selection.Obj().(*types.Func)
                if receiver==nil||methods[method]==0||selection.Kind()!=types.MethodVal||
                    len(selection.Index())!=1||!typedIRMethodSiteIdentical(selection.Recv(),receiver.Type())||
                    typedIRStockRootExprObject(sel.X,source.info)!=receiver||
                    !typedIRMethodSiteIdentical(source.info.TypeOf(sel.X),receiver.Type()){
                    valid=false;return false
                }
                seenMethods[method]++
                return true
            }
        }
        obj:=typedIRStockRootExprObject(call.Fun,source.info)
        if funcs[obj]==0{valid=false;return false}
        seen[obj]++
        return true
    })
    if !valid||len(seen)!=len(funcs)||len(seenMethods)!=len(methods){return false}
    for obj,count:=range funcs{if seen[obj]!=count{return false}}
    for method,count:=range methods{if seenMethods[method]!=count{return false}}
    return true
}

func typedIRByteLexicalCleanLocal(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,
    nominal *types.Named,fields *types.Struct,post *types.Func)(*types.Var,bool){
    if source==nil||source.info==nil||d==nil||d.Body==nil||nominal==nil||fields==nil||fields.NumFields()!=5||post==nil{return nil,false}
    var local *types.Var
    found:=0
    ast.Inspect(d.Body,func(n ast.Node)bool{
        assignment,ok:=n.(*ast.AssignStmt)
        if !ok||assignment.Tok!=token.DEFINE||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1{return true}
        literal,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.CompositeLit)
        if !ok||!typedIRMethodSiteIdentical(source.info.TypeOf(literal),nominal){return true}
        found++
        id,_:=ast.Unparen(assignment.Lhs[0]).(*ast.Ident)
        if id==nil||typedIRStockRootExprObject(literal.Type,source.info)!=nominal.Obj()||len(literal.Elts)!=3{return true}
        v,_:=source.info.Defs[id].(*types.Var)
        if v==nil||v.Pkg()!=source.checked||v.Parent()==source.checked.Scope()||!types.Identical(v.Type(),nominal){return true}
        for j,fieldIndex:=range []int{0,3,4}{
            kv,_:=literal.Elts[j].(*ast.KeyValueExpr)
            if kv==nil{return true}
            key,_:=kv.Key.(*ast.Ident)
            if key==nil||source.info.Uses[key]!=fields.Field(fieldIndex){return true}
        }
        local=v
        return true
    })
    if found!=1||local==nil{return nil,false}
    count:=0
    valid:=true
    ast.Inspect(d.Body,func(n ast.Node)bool{
        if !valid{return false}
        call,ok:=n.(*ast.CallExpr)
        if !ok||typedIRStockRootExprObject(call.Fun,source.info)!=post{return true}
        count++
        if call.Ellipsis.IsValid()||len(call.Args)!=1{valid=false;return false}
        addressed,_:=ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
        if addressed==nil||addressed.Op!=token.AND||typedIRStockRootExprObject(addressed.X,source.info)!=local||
            !typedIRMethodSiteIdentical(source.info.TypeOf(addressed),types.NewPointer(nominal)){
            valid=false;return false
        }
        return true
    })
    return local,valid&&count==1
}

func proveTypedIRByteLexicalExtendedPathSource(source,lite *typedIRCheckedStockStartupSource,
    decl *ast.FuncDecl,op typedIRByteLexicalOperation,
    pinned func(*typedIRCheckedStockStartupSource,string)(ast.Node,types.Object,error),
    keep func(typedIRByteLexicalSourcePin)error,known map[string]typedIRByteLexicalSourcePin)error{
    fail:=func(clause string)error{return fmt.Errorf("unproved actual selected Linux %s checked source: %s",op.name,clause)}
    if source==nil||source.owner==nil||source.owner.Path()!="path/filepath"||lite==nil||
        lite.owner==nil||lite.owner.Path()!="internal/filepathlite"||pinned==nil||keep==nil||
        decl==nil||op.path!="path/filepath"||(op.name!="Dir"&&op.name!="FromSlash"){return fail("transaction")}
    str,integer,byteType,truth:=types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Uint8],types.Typ[types.Bool]
    params,results:=[]types.Type{str},[]types.Type{str}
    from,fromFn,err:=typedIRByteLexicalFunc(lite,"FromSlash",params,results);if err!=nil{return err}
    node,_,err:=pinned(lite,"FromSlash");if err!=nil{return err}
    if _,_,err=pinned(lite,"Separator");err!=nil{return err}
    if node!=from||!typedIRByteLexicalFromSlashLinux(lite,from,fromFn){return fail("exact Linux FromSlash checked constant identity")}
    if op.name=="FromSlash"{
        actual,_:=lite.owner.Scope().Lookup("FromSlash").(*types.Func)
        if actual==nil||!types.Identical(actual.Type(),fromFn.Type())||!typedIRByteLexicalForward(source,decl,actual){
            return fail("public canonical FromSlash forward")
        }
        return nil
    }
    dir,dirFn,err:=typedIRByteLexicalFunc(lite,"Dir",params,results);if err!=nil{return err}
    clean,cleanFn,err:=typedIRByteLexicalFunc(lite,"Clean",params,results);if err!=nil{return err}
    volume,volumeFn,err:=typedIRByteLexicalFunc(lite,"VolumeName",params,results);if err!=nil{return err}
    volumeLen,volumeLenFn,err:=typedIRByteLexicalFunc(lite,"volumeNameLen",params,[]types.Type{integer});if err!=nil{return err}
    sep,sepFn,err:=typedIRByteLexicalFunc(lite,"IsPathSeparator",[]types.Type{byteType},[]types.Type{truth});if err!=nil{return err}
    for _,row:=range []struct{name string;node ast.Node}{
        {"Dir",dir},{"Clean",clean},{"VolumeName",volume},{"volumeNameLen",volumeLen},{"IsPathSeparator",sep},
    }{
        node,_,err:=pinned(lite,row.name);if err!=nil{return err}
        if node!=row.node{return fail("canonical physical source declaration "+row.name)}
    }
    actual,_:=lite.owner.Scope().Lookup("Dir").(*types.Func)
    if actual==nil||!types.Identical(actual.Type(),dirFn.Type())||!typedIRByteLexicalForward(source,decl,actual){
        return fail("public canonical Dir forward")
    }
    if !typedIRByteLexicalVolumeName(lite,volume,volumeFn,volumeLenFn,fromFn)||
        !typedIRByteLexicalUint(lite,typedIRStockErrorReturn(volumeLen),0)||
        !typedIRByteLexicalUses(lite,sep.Body,lite.checked.Scope().Lookup("Separator")){
        return fail("same original Linux volume/separator source")
    }
    _,obj,err:=pinned(lite,"lazybuf");if err!=nil{return err}
    typeName,_:=obj.(*types.TypeName)
    if typeName==nil||typeName.IsAlias()||typeName.Exported()||typeName.Pkg()!=lite.checked{return fail("actual private lazybuf TypeSpec")}
    named,_:=typeName.Type().(*types.Named)
    if named==nil||named.Obj()!=typeName||typedIRParamLen(named.TypeParams())!=0{return fail("actual private lazybuf named type")}
    fields,_:=named.Underlying().(*types.Struct)
    shape:=[]struct{name string;t types.Type}{
        {"path",str},{"buf",types.NewSlice(byteType)},{"w",integer},{"volAndPath",str},{"volLen",integer},
    }
    if fields==nil||fields.NumFields()!=len(shape){return fail("actual private lazybuf layout")}
    for j,row:=range shape{
        field:=fields.Field(j)
        if field.Pkg()!=lite.checked||field.Name()!=row.name||field.Exported()||field.Embedded()||fields.Tag(j)!=""||
            !types.Identical(field.Type(),row.t){return fail("actual private lazybuf field "+row.name)}
    }
    index,indexFn,err:=typedIRByteLexicalLazyMethod(lite,named,"index",[]types.Type{integer},[]types.Type{byteType});if err!=nil{return err}
    appendDecl,appendFn,err:=typedIRByteLexicalLazyMethod(lite,named,"append",[]types.Type{byteType},nil);if err!=nil{return err}
    stringDecl,stringFn,err:=typedIRByteLexicalLazyMethod(lite,named,"string",nil,[]types.Type{str});if err!=nil{return err}
    for _,row:=range []struct{name string;node *ast.FuncDecl}{
        {"lazybuf.index",index},{"lazybuf.append",appendDecl},{"lazybuf.string",stringDecl},
    }{
        pin,ok:=known[lite.owner.Path()+"\x00"+row.name]
        if !ok{return fail("missing prior actual lazybuf physical pin "+row.name)}
        if err:=typedIRByteLexicalCheckRegion(lite,row.node,pin);err!=nil{return err}
        if err:=keep(pin);err!=nil{return err}
    }
    post,postFn,err:=typedIRByteLexicalFunc(lite,"postClean",[]types.Type{types.NewPointer(named)},nil);if err!=nil{return err}
    postNode,_,err:=pinned(lite,"postClean");if err!=nil{return err}
    if postNode!=post||len(post.Body.List)!=0{return fail("exact Linux postClean no-op")}
    local,ok:=typedIRByteLexicalCleanLocal(lite,clean,named,fields,postFn)
    if !ok{return fail("actual private Clean lazybuf value and postClean address")}
    lenBuiltin,makeBuiltin,copyBuiltin,stringType:=types.Universe.Lookup("len"),types.Universe.Lookup("make"),types.Universe.Lookup("copy"),types.Universe.Lookup("string")
    if !typedIRByteLexicalPathCallCensus(lite,dir,map[types.Object]int{volumeFn:1,lenBuiltin:4,sepFn:1,cleanFn:1},nil,nil){
        return fail("actual Dir lexical helper call census")
    }
    if !typedIRByteLexicalPathCallCensus(lite,clean,map[types.Object]int{volumeLenFn:1,sepFn:8,fromFn:2,lenBuiltin:1,postFn:1},
        local,map[*types.Func]int{indexFn:1,appendFn:7,stringFn:1}){
        return fail("actual Clean lexical and same lazybuf direct method census")
    }
    if !typedIRByteLexicalPathCallCensus(lite,index,nil,nil,nil)||
        !typedIRByteLexicalPathCallCensus(lite,appendDecl,map[types.Object]int{lenBuiltin:2,makeBuiltin:1,copyBuiltin:1},nil,nil)||
        !typedIRByteLexicalPathCallCensus(lite,stringDecl,map[types.Object]int{stringType:1},nil,nil){
        return fail("actual private lazybuf direct builtin-only helper census")
    }
    // The actual original Dir/Clean bodies and all entered lexical
    // helper shapes are pinned source, not a provider implementation.
    // No filesystem or platform-dependent API is bound here.
    return nil
}
