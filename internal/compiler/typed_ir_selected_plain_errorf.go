package compiler

// An explicitly selected plain scalar Errorf is not a wrap with a missing
// cause. Bind its separate actual canonical zero-wrap source branch and
// exact immutable format, sampled concrete operands and packed call.
// The ordinary formatter/identity implementation remains unchanged.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
    "strings"
)

type typedIRSelectedPlainErrorfSource struct{
    file,sha string
    declarationStart,declarationEnd int // exported Errorf wrapper
    helperStart,helperEnd int
    forwardStart,forwardEnd int
    fallbackStart,fallbackEnd int
    guardStart,guardEnd int
    zeroStart,zeroEnd int
    newStart,newEnd int
    constructor *types.Func
    nonemptyPack bool // actual helper's short-circuit fast path is not entered
}
type typedIRSelectedPlainErrorfArgument struct{
    expression ast.Expr
    sample,boxed IRValueID
    samplePos,boxPos typedIRStaticCallablePosition
    dynamic IRTypeID
    concrete types.Type
}
type typedIRSelectedPlainErrorfProof struct{
    format string
    samples []IRValueID
    pieces []typedIRFmtPiece
    args []typedIRSelectedPlainErrorfArgument
    result IRValueID
    method typedIRMethodID
}


// The actual exported stock Errorf is a wrapper around its checked
// private formatting helper. Prove the exact named-result forwarding,
// nonnil return, and fallback errors.New of the original format. No
// private type/object is installed into the canonical runtime IR.
func typedIRSelectedPlainErrorfWrapper(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,
    canonicalNew *types.Func)(*ast.FuncDecl,*ast.CallExpr,*ast.CallExpr,error){
    fail:=func(predicate string)(*ast.FuncDecl,*ast.CallExpr,*ast.CallExpr,error){
        return nil,nil,nil,fmt.Errorf("different actual selected plain Errorf zero-wrap source (%s)",predicate)
    }
    info:=source.info
    fn,_:=info.Defs[d.Name].(*types.Func)
    if fn==nil||fn.Pkg()!=source.checked||source.checked.Scope().Lookup("Errorf")!=fn||
        source.declaration(fn)!=d{return fail("original-errorf-declaration")}
    sig,_:=fn.Type().(*types.Signature)
    errType:=types.Universe.Lookup("error").Type()
    str:=types.Typ[types.String]
    anys:=types.NewSlice(types.Universe.Lookup("any").Type())
    if !irStdSignature(sig,true,[]types.Type{str,anys},[]types.Type{errType})||
        typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Results().At(0).Name()==""||len(d.Body.List)!=2{return fail("exported-wrapper-signature-body")}
    format,args,result:=sig.Params().At(0),sig.Params().At(1),sig.Results().At(0)
    helper,_:=source.checked.Scope().Lookup("errorf").(*types.Func)
    if helper==nil||helper.Pkg()!=source.checked||helper.Parent()!=source.checked.Scope()||
        helper.Origin()!=helper||helper.Exported(){return fail("private-format-helper-declaration")}
    helperSig,_:=helper.Type().(*types.Signature)
    if !irStdSignature(helperSig,true,[]types.Type{str,anys},[]types.Type{errType})||
        typedIRParamLen(helperSig.TypeParams())!=0||typedIRParamLen(helperSig.RecvTypeParams())!=0||
        !types.Identical(sig,helperSig){return fail("private-format-helper-signature")}
    body:=source.declaration(helper)
    if body==nil||body.Body==nil||info.Defs[body.Name]!=helper{return fail("private-format-helper-body")}
    object:=func(x ast.Expr)types.Object{return typedIRStockRootExprObject(x,info)}
    cond,_:=d.Body.List[0].(*ast.IfStmt)
    if cond==nil||cond.Else!=nil||cond.Body==nil||len(cond.Body.List)!=1{return fail("exported-wrapper-conditional")}
    assign,_:=cond.Init.(*ast.AssignStmt)
    if assign==nil||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||
        object(assign.Lhs[0])!=result{return fail("exported-wrapper-named-result-assignment")}
    forward,_:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
    if forward==nil||!forward.Ellipsis.IsValid()||len(forward.Args)!=2||
        object(forward.Fun)!=helper||object(forward.Args[0])!=format||object(forward.Args[1])!=args||
        !typedIRMethodSiteIdentical(info.TypeOf(forward),errType){return fail("exported-wrapper-variadic-forward")}
    if _,ok:=ast.Unparen(forward.Fun).(*ast.Ident);!ok{return fail("exported-wrapper-private-forward-expression")}
    compare,_:=ast.Unparen(cond.Cond).(*ast.BinaryExpr)
    if compare==nil||compare.Op!=token.NEQ||object(compare.X)!=result||
        object(compare.Y)!=types.Universe.Lookup("nil")||
        !typedIRMethodSiteIdentical(types.Default(info.TypeOf(compare)),types.Typ[types.Bool]){
        return fail("exported-wrapper-nonnil-test")
    }
    returned,_:=cond.Body.List[0].(*ast.ReturnStmt)
    if returned==nil||len(returned.Results)!=1||object(returned.Results[0])!=result{return fail("exported-wrapper-forward-return")}
    fallbackRet,_:=d.Body.List[1].(*ast.ReturnStmt)
    if fallbackRet==nil||len(fallbackRet.Results)!=1{return fail("exported-wrapper-fallback-return")}
    fallback,_:=ast.Unparen(fallbackRet.Results[0]).(*ast.CallExpr)
    if fallback==nil||fallback.Ellipsis.IsValid()||len(fallback.Args)!=1||
        object(fallback.Fun)!=canonicalNew||object(fallback.Args[0])!=format||
        !typedIRMethodSiteIdentical(info.TypeOf(fallback),errType){return fail("exported-wrapper-fallback-new")}
    selector,_:=ast.Unparen(fallback.Fun).(*ast.SelectorExpr)
    if selector==nil||info.Selections[selector]!=nil||info.Uses[selector.Sel]!=canonicalNew{return fail("exported-wrapper-fallback-selector")}
    qualifier,_:=ast.Unparen(selector.X).(*ast.Ident)
    if qualifier==nil{return fail("exported-wrapper-fallback-qualifier")}
    imported,_:=info.Uses[qualifier].(*types.PkgName)
    if imported==nil||imported.Imported()!=canonicalNew.Pkg(){return fail("exported-wrapper-fallback-import")}
    return body,forward,fallback,nil
}

// The selected Go source was already independently parsed, checked
// with the actual canonical imports, and physically pinned. Verify the
// original Errorf zero-wrap case against that AST, not source spelling
// or a fresh checker pointer reused as canonical exported identity.
// The pinned ordinary formatter proof supplies formatting semantics;
// this leaf proves the exact fresh errors.New return path.
func typedIRSelectedPlainErrorfSourcePath(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,
    canonicalNew *types.Func)(*typedIRSelectedPlainErrorfSource,error){
    fail:=func(predicate string)(*typedIRSelectedPlainErrorfSource,error){return nil,fmt.Errorf("different actual selected plain Errorf zero-wrap source (%s)",predicate)}
    if source==nil||source.owner==nil||source.checked==nil||source.info==nil||source.fs==nil||
        source.graph==nil||source.node==nil||source.node.inventory==nil||d==nil||d.Body==nil||
        canonicalNew==nil||canonicalNew.Pkg()==nil||canonicalNew.Pkg().Scope().Lookup("New")!=canonicalNew{
        return fail("checked-source-owner")
    }
    exported:=d
    helper,forward,fallback,err:=typedIRSelectedPlainErrorfWrapper(source,exported,canonicalNew)
    if err!=nil{return nil,err}
    d=helper
    info:=source.info
    fn,_:=info.Defs[d.Name].(*types.Func)
    if fn==nil||fn.Pkg()!=source.checked||source.checked.Scope().Lookup("errorf")!=fn||
        source.declaration(fn)!=d{return fail("original-private-errorf-declaration")}
    errType:=types.Universe.Lookup("error").Type()
    var sw *ast.SwitchStmt
    swIndex:=-1
    for j,node:=range d.Body.List{
        if v,ok:=node.(*ast.SwitchStmt);ok{
            if sw!=nil{return fail("unique-wrap-switch")};sw,swIndex=v,j
        }
    }
    if sw==nil||sw.Init!=nil||sw.Body==nil||swIndex<0||len(d.Body.List)!=swIndex+3{return fail("wrap-switch-tail")}
    object:=func(x ast.Expr)types.Object{return typedIRStockRootExprObject(x,info)}
    field:=func(x *ast.SelectorExpr,base *types.Var,name string)(*types.Var,bool){
        if x==nil||base==nil||object(x.X)!=base||x.Sel.Name!=name{return nil,false}
        selection:=info.Selections[x]
        if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1{return nil,false}
        v,_:=selection.Obj().(*types.Var)
        return v,v!=nil&&v.IsField()&&v.Pkg()==source.checked&&info.Uses[x.Sel]==v
    }
    tag,_:=ast.Unparen(sw.Tag).(*ast.CallExpr)
    if tag==nil||tag.Ellipsis.IsValid()||len(tag.Args)!=1||object(tag.Fun)!=types.Universe.Lookup("len"){
        return fail("wrap-count-builtin")
    }
    wrapField,_:=ast.Unparen(tag.Args[0]).(*ast.SelectorExpr)
    if wrapField==nil{return fail("wrap-count-field-expression")}
    printer,_:=object(wrapField.X).(*types.Var)
    wrappedField,ok:=field(wrapField,printer,"wrappedErrs")
    if !ok{return fail("checked-wrap-count-field")}
    printerType,_:=types.Unalias(printer.Type()).(*types.Pointer)
    if printerType==nil{return fail("printer-pointer-type")}
    printerNamed,_:=types.Unalias(printerType.Elem()).(*types.Named)
    wrappedSlice,_:=wrappedField.Type().Underlying().(*types.Slice)
    if printerNamed==nil||printerNamed.Obj()==nil||printerNamed.Obj().Pkg()!=source.checked||
        wrappedSlice==nil||!typedIRMethodSiteIdentical(wrappedSlice.Elem(),types.Typ[types.Int]){return fail("checked-printer-wrap-slice")}
    // The helper skips formatting only for the conjunction of an
    // empty variadic slice and an actual no-percent string check.
    // Every admitted plain scalar site has a nonempty physical
    // argument pack, so the left side is false and the private
    // IndexByte call is not entered. No new stringslite provider.
    if swIndex!=6{return fail("private-helper-prefix-order")}
    helperSig,_:=fn.Type().(*types.Signature)
    if helperSig==nil||helperSig.Params().Len()!=2{return fail("private-helper-formals")}
    helperFormat,helperArgs:=helperSig.Params().At(0),helperSig.Params().At(1)
    fast,_:=d.Body.List[0].(*ast.IfStmt)
    if fast==nil||fast.Init!=nil||fast.Else!=nil||fast.Body==nil||len(fast.Body.List)!=1{
        return fail("private-helper-empty-pack-guard")
    }
    conjunction,_:=ast.Unparen(fast.Cond).(*ast.BinaryExpr)
    if conjunction==nil||conjunction.Op!=token.LAND{return fail("private-helper-short-circuit-guard")}
    countTest,_:=ast.Unparen(conjunction.X).(*ast.BinaryExpr)
    noPercent,_:=ast.Unparen(conjunction.Y).(*ast.BinaryExpr)
    intConstant:=func(expr ast.Expr,want int64)bool{
        tv:=info.Types[ast.Unparen(expr)]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
        n,exact:=constant.Int64Val(tv.Value);return exact&&n==want
    }
    if countTest==nil||countTest.Op!=token.EQL||!intConstant(countTest.Y,0){
        return fail("private-helper-empty-pack-count-test")
    }
    countCall,_:=ast.Unparen(countTest.X).(*ast.CallExpr)
    if countCall==nil||countCall.Ellipsis.IsValid()||len(countCall.Args)!=1||
        object(countCall.Fun)!=types.Universe.Lookup("len")||object(countCall.Args[0])!=helperArgs||
        !typedIRMethodSiteIdentical(info.TypeOf(countCall),types.Typ[types.Int]){
        return fail("private-helper-empty-pack-count-builtin")
    }
    if noPercent==nil||noPercent.Op!=token.EQL||!intConstant(noPercent.Y,-1){
        return fail("private-helper-unentered-no-percent-test")
    }
    indexByte,_:=ast.Unparen(noPercent.X).(*ast.CallExpr)
    if indexByte==nil||indexByte.Ellipsis.IsValid()||len(indexByte.Args)!=2||
        object(indexByte.Args[0])!=helperFormat||!intConstant(indexByte.Args[1],37)||
        !typedIRMethodSiteIdentical(info.TypeOf(indexByte),types.Typ[types.Int]){
        return fail("private-helper-unentered-index-byte-call")
    }
    indexSelector,_:=ast.Unparen(indexByte.Fun).(*ast.SelectorExpr)
    if indexSelector==nil||info.Selections[indexSelector]!=nil{return fail("private-helper-unentered-index-byte-selector")}
    indexQualifier,_:=ast.Unparen(indexSelector.X).(*ast.Ident)
    if indexQualifier==nil{return fail("private-helper-unentered-index-byte-qualifier")}
    indexImport,_:=info.Uses[indexQualifier].(*types.PkgName)
    indexOwner:=source.graph.owners["internal/stringslite"]
    if indexImport==nil||indexOwner==nil||indexImport.Imported()!=indexOwner||
        indexOwner.Path()!="internal/stringslite"||!indexOwner.Complete(){
        return fail("private-helper-unentered-index-byte-import")
    }
    indexFn,_:=indexOwner.Scope().Lookup("IndexByte").(*types.Func)
    if indexFn==nil||indexFn.Pkg()!=indexOwner||indexFn.Parent()!=indexOwner.Scope()||
        object(indexByte.Fun)!=indexFn||info.Uses[indexSelector.Sel]!=indexFn{
        return fail("private-helper-unentered-index-byte-origin")
    }
    indexSig,_:=indexFn.Type().(*types.Signature)
    if !irStdSignature(indexSig,false,[]types.Type{types.Typ[types.String],types.Typ[types.Uint8]},[]types.Type{types.Typ[types.Int]})||
        typedIRParamLen(indexSig.TypeParams())!=0||typedIRParamLen(indexSig.RecvTypeParams())!=0{
        return fail("private-helper-unentered-index-byte-signature")
    }
    fastRet,_:=fast.Body.List[0].(*ast.ReturnStmt)
    if fastRet==nil||len(fastRet.Results)!=1||object(fastRet.Results[0])!=types.Universe.Lookup("nil"){return fail("private-helper-empty-pack-nil-return")}

    // Exact actual printer initialization and scalar formatting call
    // on the same local and the helper's original two formal values.
    initPrinter,_:=d.Body.List[1].(*ast.AssignStmt)
    if initPrinter==nil||initPrinter.Tok!=token.DEFINE||len(initPrinter.Lhs)!=1||len(initPrinter.Rhs)!=1{
        return fail("private-helper-printer-definition")
    }
    printerName,_:=ast.Unparen(initPrinter.Lhs[0]).(*ast.Ident)
    newPrinter,_:=ast.Unparen(initPrinter.Rhs[0]).(*ast.CallExpr)
    newPrinterFn,_:=source.checked.Scope().Lookup("newPrinter").(*types.Func)
    if printerName==nil||info.Defs[printerName]!=printer||newPrinter==nil||newPrinter.Ellipsis.IsValid()||
        len(newPrinter.Args)!=0||newPrinterFn==nil||newPrinterFn.Pkg()!=source.checked||
        newPrinterFn.Parent()!=source.checked.Scope()||object(newPrinter.Fun)!=newPrinterFn||
        !typedIRMethodSiteIdentical(info.TypeOf(newPrinter),printer.Type()){
        return fail("private-helper-printer-construction")
    }
    newPrinterSig,_:=newPrinterFn.Type().(*types.Signature)
    if !irStdSignature(newPrinterSig,false,nil,[]types.Type{printer.Type()}){
        return fail("private-helper-printer-constructor-signature")
    }
    setWrap,_:=d.Body.List[2].(*ast.AssignStmt)
    if setWrap==nil||setWrap.Tok!=token.ASSIGN||len(setWrap.Lhs)!=1||len(setWrap.Rhs)!=1{
        return fail("private-helper-printer-wrap-enable")
    }
    wrapSelector,_:=ast.Unparen(setWrap.Lhs[0]).(*ast.SelectorExpr)
    wrapEnabled,ok:=field(wrapSelector,printer,"wrapErrs")
    if !ok||!typedIRMethodSiteIdentical(wrapEnabled.Type(),types.Typ[types.Bool])||
        object(setWrap.Rhs[0])!=types.Universe.Lookup("true"){
        return fail("private-helper-printer-wrap-field")
    }
    printStmt,_:=d.Body.List[3].(*ast.ExprStmt)
    if printStmt==nil{return fail("private-helper-original-format-statement")}
    printCall,_:=ast.Unparen(printStmt.X).(*ast.CallExpr)
    if printCall==nil||printCall.Ellipsis.IsValid()||len(printCall.Args)!=2||
        object(printCall.Args[0])!=helperFormat||object(printCall.Args[1])!=helperArgs{
        return fail("private-helper-original-format-operands")
    }
    printSelector,_:=ast.Unparen(printCall.Fun).(*ast.SelectorExpr)
    if printSelector==nil||object(printSelector.X)!=printer{return fail("private-helper-original-format-receiver")}
    printSelection:=info.Selections[printSelector]
    if printSelection==nil||printSelection.Kind()!=types.MethodVal||len(printSelection.Index())!=1||
        !typedIRMethodSiteIdentical(printSelection.Recv(),printer.Type()){
        return fail("private-helper-original-format-selection")
    }
    printFn,_:=printSelection.Obj().(*types.Func)
    if printFn==nil||printFn.Pkg()!=source.checked||printFn.Name()!="doPrintf"||
        info.Uses[printSelector.Sel]!=printFn{return fail("private-helper-original-format-method")}
    if !irStdSignature(typedIRSignatureWithoutReceiver(printSelection.Type()),false,
        []types.Type{types.Typ[types.String],helperArgs.Type()},nil){
        return fail("private-helper-original-format-signature")
    }

    var zero *ast.CaseClause
    for _,node:=range sw.Body.List{
        c,ok:=node.(*ast.CaseClause);if !ok{return fail("wrap-switch-clause")}
        for _,expr:=range c.List{
            value:=info.Types[expr].Value
            if value==nil||value.Kind()!=constant.Int{continue}
            n,exact:=constant.Int64Val(value)
            if !exact||n!=0{continue}
            if zero!=nil||len(c.List)!=1{return fail("unique-zero-case")};zero=c
        }
    }
    if zero==nil||len(zero.Body)!=1{return fail("zero-case-body")}
    assign,_:=zero.Body[0].(*ast.AssignStmt)
    if assign==nil||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail("zero-case-result-assignment")}
    result,_:=object(assign.Lhs[0]).(*types.Var)
    call,_:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
    if result==nil||result.Pkg()!=source.checked||result.Parent()==source.checked.Scope()||
        !typedIRMethodSiteIdentical(result.Type(),errType)||call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1||
        object(call.Fun)!=canonicalNew||!typedIRMethodSiteIdentical(info.TypeOf(call),errType){return fail("zero-case-actual-new-result")}
    selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if selector==nil||info.Selections[selector]!=nil||info.Uses[selector.Sel]!=canonicalNew{return fail("canonical-new-selector")}
    qualifier,_:=ast.Unparen(selector.X).(*ast.Ident)
    if qualifier==nil{return fail("canonical-new-qualifier")}
    imported,_:=info.Uses[qualifier].(*types.PkgName)
    if imported==nil||imported.Imported()!=canonicalNew.Pkg(){return fail("canonical-new-import")}
    rendered,_:=object(call.Args[0]).(*types.Var)
    if rendered==nil||rendered.Pkg()!=source.checked||
        !typedIRMethodSiteIdentical(rendered.Type(),types.Typ[types.String]){return fail("owned-rendered-string")}
    // The actual source renders the printer buffer into an owned string
    // before the branch; prove the precise string conversion and original
    // error variable declaration. The pinned formatter supplies contents.
    renderedDefs,resultDefs:=0,0
    for _,node:=range d.Body.List[:swIndex]{
        switch a:=node.(type){
        case *ast.AssignStmt:
            for _,lhs:=range a.Lhs{
                id,_:=ast.Unparen(lhs).(*ast.Ident)
                if id==nil||info.Defs[id]!=rendered{continue}
                if a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return fail("rendered-string-definition")}
                convert,_:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
                if convert==nil||len(convert.Args)!=1||convert.Ellipsis.IsValid()||
                    !info.Types[convert.Fun].IsType()||!typedIRMethodSiteIdentical(info.TypeOf(convert.Fun),types.Typ[types.String]){
                    return fail("rendered-string-conversion")
                }
                buffer,_:=ast.Unparen(convert.Args[0]).(*ast.SelectorExpr)
                v,ok:=field(buffer,printer,"buf");if !ok{return fail("checked-printer-buffer-field")}
                shape,_:=v.Type().Underlying().(*types.Slice)
                if shape==nil||!typedIRMethodSiteIdentical(shape.Elem(),types.Typ[types.Uint8]){return fail("checked-printer-buffer-byte-slice")}
                renderedDefs++
            }
        case *ast.DeclStmt:
            gen,_:=a.Decl.(*ast.GenDecl);if gen==nil||gen.Tok!=token.VAR{continue}
            for _,x:=range gen.Specs{
                v,_:=x.(*ast.ValueSpec);if v==nil{continue}
                for _,id:=range v.Names{if info.Defs[id]==result{
                    if len(v.Names)!=1||len(v.Values)!=0||v.Type==nil||!typedIRMethodSiteIdentical(info.TypeOf(v.Type),errType){return fail("original-error-result-declaration")}
                    resultDefs++
                }}
            }
        }
    }
    if renderedDefs!=1||resultDefs!=1||typedIRStockRootHasWriteOrAddress(source.files,info,map[types.Object]bool{rendered:true}){return fail("rendered-string-and-result-definition-no-write")}
    addressed:=false
    ast.Inspect(d.Body,func(node ast.Node)bool{
        if u,ok:=node.(*ast.UnaryExpr);ok&&u.Op==token.AND&&object(u.X)==result{addressed=true;return false}
        return true
    })
    if addressed{return fail("error-result-address")}
    finish,_:=d.Body.List[swIndex+1].(*ast.ExprStmt)
    ret,_:=d.Body.List[swIndex+2].(*ast.ReturnStmt)
    if finish==nil||ret==nil||len(ret.Results)!=1||object(ret.Results[0])!=result{return fail("release-return-tail")}
    release,_:=finish.X.(*ast.CallExpr)
    if release==nil||len(release.Args)!=0||release.Ellipsis.IsValid(){return fail("printer-release-call")}
    method,_:=ast.Unparen(release.Fun).(*ast.SelectorExpr)
    if method==nil||object(method.X)!=printer{return fail("printer-release-receiver")}
    selection:=info.Selections[method]
    if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return fail("printer-release-method-selection")}
    releaseFn,_:=selection.Obj().(*types.Func)
    if releaseFn==nil||releaseFn.Pkg()!=source.checked||releaseFn.Name()!="free"||info.Uses[method.Sel]!=releaseFn{return fail("printer-release-canonical-method")}
    tf:=source.fs.File(exported.Pos())
    if tf==nil{return fail("physical-source-regions")}
    for _,node:=range []ast.Node{exported,d,forward,fallback,fast,zero,call}{
        if tf!=source.fs.File(node.Pos())||tf!=source.fs.File(node.End())||
            int(node.Pos())-tf.Base()<0||int(node.End())-tf.Base()>tf.Size()||node.End()<=node.Pos(){
            return fail("physical-source-regions")
        }
    }
    name:=filepath.Base(tf.Name())
    hash:=source.node.spec.sources[name]
    if hash==""||tf.Name()!=filepath.Join(source.node.inventory.dir,name){return fail("pinned-physical-source-file")}
    offset:=func(pos token.Pos)int{return int(pos)-tf.Base()}
    return &typedIRSelectedPlainErrorfSource{file:name,sha:hash,declarationStart:offset(exported.Pos()),declarationEnd:offset(exported.End()),
        helperStart:offset(d.Pos()),helperEnd:offset(d.End()),forwardStart:offset(forward.Pos()),forwardEnd:offset(forward.End()),
        fallbackStart:offset(fallback.Pos()),fallbackEnd:offset(fallback.End()),guardStart:offset(fast.Pos()),guardEnd:offset(fast.End()),
        zeroStart:offset(zero.Pos()),zeroEnd:offset(zero.End()),newStart:offset(call.Pos()),newEnd:offset(call.End()),constructor:canonicalNew,nonemptyPack:true},nil
}

// One actual constant-format source and one physical immutable SSA chain.
// The normal typed format planner accepts ordinary string conversion of a
// constant. Preserve that narrow conversion, not arbitrary loads, and
// bind the original checker constant to the same precise source expression.
func typedIRSelectedPlainErrorfFormat(p *IRProgram,f *IRFunction,source *Package,expr ast.Expr,
    value IRValueID,use,pack typedIRStaticCallablePosition,argc int,pieces []typedIRFmtPiece)(string,[]IRValueID,error){
    fail:=func()(string,[]IRValueID,error){return "",nil,irUnsupported(p.SpanNode(expr),"unproved actual selected plain scalar Errorf format")}
    if source==nil||source.Info==nil||expr==nil||argc<1{return fail()}
    expr=ast.Unparen(expr)
    cv:=source.Info.Types[expr].Value
    if cv==nil||cv.Kind()!=constant.String{return fail()}
    text:=constant.StringVal(cv)
    parsed,err:=parseTypedIRFmt(text,argc)
    if err!=nil||!reflect.DeepEqual(parsed,pieces){return fail()}
    seen:=map[IRValueID]bool{}
    var samples []IRValueID
    for{
        if value==0||seen[value]{return fail()};seen[value]=true;samples=append(samples,value)
        op,pos,ok:=typedIRSelectedValueProducer(f,value)
        if !ok||len(op.Results)!=1||op.Results[0]!=value||
            !typedIRSelectedStockOnlyValueUse(f,value,use.block,use.index,false)||
            !typedIRStaticCallableDominates(f,pos,use)||!typedIRStaticCallableDominates(f,pos,pack){return fail()}
        t:=typedIRMethodSiteValueType(p,f,value)
        if t==nil{return fail()}
        basic,_:=t.Underlying().(*types.Basic)
        if basic==nil||basic.Info()&types.IsString==0{return fail()}
        switch op.Op{
        case IRConst:
            if len(op.Inputs)!=0||op.Constant==nil||op.Constant.Kind()!=constant.String||
                constant.StringVal(op.Constant)!=text||op.Span!=p.SpanNode(expr){return fail()}
            return text,samples,nil
        case IRConvert:
            if len(op.Inputs)!=1{return fail()}
            value,use=op.Inputs[0],pos
        default:return fail()
        }
    }
}

func(r *typedIRSelectedCapsuleValueOperations) checkedPlainErrorf(f *IRFunction,block IRBlockID,index int,
    i IRInstr,source *Package,call *ast.CallExpr,pack IRInstr,pos typedIRStaticCallablePosition,
    pieces []typedIRFmtPiece)(*typedIRSelectedPlainErrorfProof,error){
    s,p,q:=r.stock,r.stock.program,r.stock.owner
    fail:=func()(*typedIRSelectedPlainErrorfProof,error){return nil,irUnsupported(i.Span,"unproved actual selected plain scalar Errorf argument or identity")}
    if !r.allowPlainErrorf||r.plainSource==nil||!r.plainSource.nonemptyPack||r.plainSource.constructor!=r.constructors.constructor||
        source==nil||source.Info==nil||call==nil||len(pack.Inputs)<1||len(call.Args)!=1+len(pack.Inputs)||
        len(i.Results)>1{return fail()}
    plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return nil,err}
    if plan==nil||plan.kind!=typedIRStdErrorf||plan.errorMethod==0||plan.errorMethod!=r.constructors.errorMethod||
        plan.formatter==0||plan.stringer==0{return fail()}
    text,samples,err:=typedIRSelectedPlainErrorfFormat(p,f,source,call.Args[0],i.Inputs[0],
        typedIRStaticCallablePosition{block:block,index:index},pos,len(pack.Inputs),pieces)
    if err!=nil{return nil,err}
    out:=&typedIRSelectedPlainErrorfProof{format:text,samples:samples,pieces:append([]typedIRFmtPiece(nil),pieces...),method:plan.errorMethod}
    if len(i.Results)==1{
        out.result=i.Results[0]
        if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,out.result),types.Universe.Lookup("error").Type()){return fail()}
    }
    anyType:=types.Universe.Lookup("any").Type()
    for j,id:=range pack.Inputs{
        box,bp,ok:=typedIRSelectedValueProducer(f,id)
        if !ok||box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=id||
            box.Span!=p.SpanNode(call)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,id),anyType)||
            !typedIRSelectedStockOnlyValueUse(f,id,pos.block,pos.index,false)||!typedIRStaticCallableDominates(f,bp,pos){return fail()}
        value:=box.Inputs[0]
        sample,sp,ok:=typedIRSelectedValueProducer(f,value)
        arg:=ast.Unparen(call.Args[j+1])
        if !ok||len(sample.Results)!=1||sample.Results[0]!=value||sample.Span!=p.SpanNode(arg)||
            !typedIRSelectedStockOnlyValueUse(f,value,bp.block,bp.index,false)||!typedIRStaticCallableDominates(f,sp,bp){return fail()}
        t:=typedIRMethodSiteValueType(p,f,value)
        expect:=source.Info.TypeOf(arg)
        if t==nil||expect==nil{return fail()}
        expect,err=s.bindings.Graph.ActualType(f.Instance,expect);if err!=nil{return nil,err}
        concrete:=types.Default(t)
        if concrete==nil||expect==nil||!typedIRMethodSiteIdentical(concrete,types.Default(expect)){return fail()}
        basic,_:=concrete.Underlying().(*types.Basic)
        if basic==nil||basic.Info()&(types.IsBoolean|types.IsString|types.IsInteger|types.IsFloat)==0{return fail()}
        var dyn *typedIRDynamicType
        for _,d:=range q.dynamic{
            if d==nil{return fail()}
            if typedIRMethodSiteIdentical(d.Go,concrete){if dyn!=nil{return fail()};dyn=d}
        }
        if dyn==nil||dyn.ID==0||!q.boxed[dyn.ID]||int(dyn.ID)>=len(p.Types)||
            !typedIRMethodSiteIdentical(p.Types[dyn.ID].Go,concrete){return fail()}
        methods:=map[typedIRMethodID]bool{}
        for _,m:=range dyn.Methods{if m.Method==nil||m.ID==0{return fail()};methods[m.ID]=true}
        selected:=0
        for _,piece:=range pieces{
            if piece.index!=j{continue};selected++
            spec:=piece.spec
            // The existing q formatter accepts this exact directive and
            // concrete scalar. Plain capsule mode independently excludes
            // any applicable user callback; %d does not use Stringer.
            if spec.verb=='T'{continue}
            if methods[plan.formatter]{return fail()}
            if typedIRFmtGoSyntaxSpec(&spec){
                if typedIRFmtSyntaxSpecialMethod(dyn.Go){return fail()}
            }else if strings.ContainsRune("vsqxX",rune(spec.verb))&&(methods[plan.errorMethod]||methods[plan.stringer]){
                return fail()
            }
        }
        if selected==0{return fail()}
        out.args=append(out.args,typedIRSelectedPlainErrorfArgument{expression:arg,sample:value,boxed:id,
            samplePos:sp,boxPos:bp,dynamic:dyn.ID,concrete:concrete})
    }
    return out,nil
}
