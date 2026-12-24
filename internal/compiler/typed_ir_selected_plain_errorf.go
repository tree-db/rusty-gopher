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
    declarationStart,declarationEnd int
    zeroStart,zeroEnd int
    newStart,newEnd int
    constructor *types.Func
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

// The selected Go source was already independently parsed, checked
// with the actual canonical imports, and physically pinned. Verify the
// original Errorf zero-wrap case against that AST, not source spelling
// or a fresh checker pointer reused as canonical exported identity.
// The pinned ordinary formatter proof supplies formatting semantics;
// this leaf proves the exact fresh errors.New return path.
func typedIRSelectedPlainErrorfSourcePath(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,
    canonicalNew *types.Func)(*typedIRSelectedPlainErrorfSource,error){
    fail:=func()(*typedIRSelectedPlainErrorfSource,error){return nil,fmt.Errorf("different actual selected plain Errorf zero-wrap source")}
    if source==nil||source.owner==nil||source.checked==nil||source.info==nil||source.fs==nil||
        source.node==nil||source.node.inventory==nil||d==nil||d.Body==nil||
        canonicalNew==nil||canonicalNew.Pkg()==nil||canonicalNew.Pkg().Scope().Lookup("New")!=canonicalNew{
        return fail()
    }
    info:=source.info
    fn,_:=info.Defs[d.Name].(*types.Func)
    if fn==nil||fn.Pkg()!=source.checked||source.checked.Scope().Lookup("Errorf")!=fn||
        source.declaration(fn)!=d{return fail()}
    errType:=types.Universe.Lookup("error").Type()
    var sw *ast.SwitchStmt
    swIndex:=-1
    for j,node:=range d.Body.List{
        if v,ok:=node.(*ast.SwitchStmt);ok{
            if sw!=nil{return fail()};sw,swIndex=v,j
        }
    }
    if sw==nil||sw.Init!=nil||sw.Body==nil||swIndex<0||len(d.Body.List)!=swIndex+3{return fail()}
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
        return fail()
    }
    wrapField,_:=ast.Unparen(tag.Args[0]).(*ast.SelectorExpr)
    if wrapField==nil{return fail()}
    printer,_:=object(wrapField.X).(*types.Var)
    wrappedField,ok:=field(wrapField,printer,"wrappedErrs")
    if !ok{return fail()}
    printerType,_:=types.Unalias(printer.Type()).(*types.Pointer)
    if printerType==nil{return fail()}
    printerNamed,_:=types.Unalias(printerType.Elem()).(*types.Named)
    wrappedSlice,_:=wrappedField.Type().Underlying().(*types.Slice)
    if printerNamed==nil||printerNamed.Obj()==nil||printerNamed.Obj().Pkg()!=source.checked||
        wrappedSlice==nil||!typedIRMethodSiteIdentical(wrappedSlice.Elem(),types.Typ[types.Int]){return fail()}
    var zero *ast.CaseClause
    for _,node:=range sw.Body.List{
        c,ok:=node.(*ast.CaseClause);if !ok{return fail()}
        for _,expr:=range c.List{
            value:=info.Types[expr].Value
            if value==nil||value.Kind()!=constant.Int{continue}
            n,exact:=constant.Int64Val(value)
            if !exact||n!=0{continue}
            if zero!=nil||len(c.List)!=1{return fail()};zero=c
        }
    }
    if zero==nil||len(zero.Body)!=1{return fail()}
    assign,_:=zero.Body[0].(*ast.AssignStmt)
    if assign==nil||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail()}
    result,_:=object(assign.Lhs[0]).(*types.Var)
    call,_:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
    if result==nil||result.Pkg()!=source.checked||result.Parent()==source.checked.Scope()||
        !typedIRMethodSiteIdentical(result.Type(),errType)||call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1||
        object(call.Fun)!=canonicalNew||!typedIRMethodSiteIdentical(info.TypeOf(call),errType){return fail()}
    selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if selector==nil||info.Selections[selector]!=nil||info.Uses[selector.Sel]!=canonicalNew{return fail()}
    qualifier,_:=ast.Unparen(selector.X).(*ast.Ident)
    if qualifier==nil{return fail()}
    imported,_:=info.Uses[qualifier].(*types.PkgName)
    if imported==nil||imported.Imported()!=canonicalNew.Pkg(){return fail()}
    rendered,_:=object(call.Args[0]).(*types.Var)
    if rendered==nil||rendered.Pkg()!=source.checked||
        !typedIRMethodSiteIdentical(rendered.Type(),types.Typ[types.String]){return fail()}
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
                if a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return fail()}
                convert,_:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
                if convert==nil||len(convert.Args)!=1||convert.Ellipsis.IsValid()||
                    !info.Types[convert.Fun].IsType()||!typedIRMethodSiteIdentical(info.TypeOf(convert.Fun),types.Typ[types.String]){
                    return fail()
                }
                buffer,_:=ast.Unparen(convert.Args[0]).(*ast.SelectorExpr)
                v,ok:=field(buffer,printer,"buf");if !ok{return fail()}
                shape,_:=v.Type().Underlying().(*types.Slice)
                if shape==nil||!typedIRMethodSiteIdentical(shape.Elem(),types.Typ[types.Uint8]){return fail()}
                renderedDefs++
            }
        case *ast.DeclStmt:
            gen,_:=a.Decl.(*ast.GenDecl);if gen==nil||gen.Tok!=token.VAR{continue}
            for _,x:=range gen.Specs{
                v,_:=x.(*ast.ValueSpec);if v==nil{continue}
                for _,id:=range v.Names{if info.Defs[id]==result{
                    if len(v.Names)!=1||len(v.Values)!=0||v.Type==nil||!typedIRMethodSiteIdentical(info.TypeOf(v.Type),errType){return fail()}
                    resultDefs++
                }}
            }
        }
    }
    if renderedDefs!=1||resultDefs!=1||typedIRStockRootHasWriteOrAddress(source.files,info,map[types.Object]bool{rendered:true}){return fail()}
    addressed:=false
    ast.Inspect(d.Body,func(node ast.Node)bool{
        if u,ok:=node.(*ast.UnaryExpr);ok&&u.Op==token.AND&&object(u.X)==result{addressed=true;return false}
        return true
    })
    if addressed{return fail()}
    finish,_:=d.Body.List[swIndex+1].(*ast.ExprStmt)
    ret,_:=d.Body.List[swIndex+2].(*ast.ReturnStmt)
    if finish==nil||ret==nil||len(ret.Results)!=1||object(ret.Results[0])!=result{return fail()}
    release,_:=finish.X.(*ast.CallExpr)
    if release==nil||len(release.Args)!=0||release.Ellipsis.IsValid(){return fail()}
    method,_:=ast.Unparen(release.Fun).(*ast.SelectorExpr)
    if method==nil||object(method.X)!=printer{return fail()}
    selection:=info.Selections[method]
    if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return fail()}
    releaseFn,_:=selection.Obj().(*types.Func)
    if releaseFn==nil||releaseFn.Pkg()!=source.checked||releaseFn.Name()!="free"||info.Uses[method.Sel]!=releaseFn{return fail()}
    tf:=source.fs.File(d.Pos())
    if tf==nil||tf!=source.fs.File(d.End())||tf!=source.fs.File(zero.Pos())||
        tf!=source.fs.File(zero.End())||tf!=source.fs.File(call.Pos())||tf!=source.fs.File(call.End()){
        return fail()
    }
    name:=filepath.Base(tf.Name())
    hash:=source.node.spec.sources[name]
    if hash==""||tf.Name()!=filepath.Join(source.node.inventory.dir,name){return fail()}
    offset:=func(pos token.Pos)int{return int(pos)-tf.Base()}
    return &typedIRSelectedPlainErrorfSource{file:name,sha:hash,declarationStart:offset(d.Pos()),declarationEnd:offset(d.End()),
        zeroStart:offset(zero.Pos()),zeroEnd:offset(zero.End()),newStart:offset(call.Pos()),newEnd:offset(call.End()),constructor:canonicalNew},nil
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
    if !r.allowPlainErrorf||r.plainSource==nil||r.plainSource.constructor!=r.constructors.constructor||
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
