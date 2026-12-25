package compiler

// An ordinary generated initializer can sample an earlier canonical errors.New
// global for an ordinary %w wrapper without granting an arbitrary global error
// family. This is a same-generated-initializer ordering proof, not the
// selected-capsule post-startup immutable-root proof.

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
)

func typedIRSameInitOrderedErrorWrapScope(p *IRProgram,f *IRFunction)bool{
    return p!=nil&&f!=nil&&f.InitOwner&&p.Function(f.Symbol)==f&&
        p.ownedV7==nil&&p.archiveSource==nil&&typedIRProcessExitOrdinary(p)
}

func typedIRInitWrapCheckedCall(q *typedIRInterfacePlanner,source *Package,call *ast.CallExpr,path,name string)(*types.Func,error){
    if q==nil||source==nil||source.Info==nil||call==nil||call.Ellipsis.IsValid(){return nil,fmt.Errorf("missing actual ordered error initializer call")}
    stock,err:=q.actualStockPackage(path)
    if err!=nil{return nil,err}
    if stock==nil||!stock.Complete()||stock.Path()!=path||q.program.packageIDs[stock]!=0||!q.program.StockPaths[path]{return nil,fmt.Errorf("missing actual canonical ordered error initializer owner")}
    fn,ok:=stock.Scope().Lookup(name).(*types.Func)
    if !ok||fn==nil||fn.Pkg()!=stock||fn.Parent()!=stock.Scope()||fn.Origin()!=fn{return nil,fmt.Errorf("different actual canonical ordered error initializer function")}
    var observed types.Object
    switch x:=ast.Unparen(call.Fun).(type){
    case *ast.Ident:observed=source.Info.Uses[x]
    case *ast.SelectorExpr:if source.Info.Selections[x]==nil{observed=source.Info.Uses[x.Sel]}
    }
    if observed!=fn{return nil,fmt.Errorf("different checked ordered error initializer call")}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil,fmt.Errorf("different checked ordered error initializer ABI")}
    errorType:=types.Universe.Lookup("error").Type()
    switch {
    case path=="errors"&&name=="New":
        if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{errorType})||
            len(call.Args)!=1{return nil,fmt.Errorf("different canonical errors.New initializer ABI")}
    case path=="fmt"&&name=="Errorf":
        if !irStdSignature(sig,true,[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{errorType})||
            len(call.Args)<2{return nil,fmt.Errorf("different canonical fmt.Errorf initializer ABI")}
    default:return nil,fmt.Errorf("unproved ordered error initializer operation")
    }
    tv,ok:=source.Info.Types[call.Args[0]]
    if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String{return nil,fmt.Errorf("ordered error initializer requires an actual checked constant text argument")}
    return fn,nil
}

// The ordinary direct dependency receipt intentionally refuses variadic
// declarations. Errorf has a separate exact normal lowered variadic pack.
// Bind its checked call and physical IR separately here; its argument
// packing and directive proof remain the existing final formatter's job.
func typedIRInitWrapPhysicalCall(r *typedIRImmutableTextErrorGlobalRoot,f *IRFunction,b IRBlockID,n int,fn *types.Func)(*ast.CallExpr,error){
    fail:=func()(*ast.CallExpr,error){return nil,fmt.Errorf("unproved checked physical ordered error initializer call")}
    if r==nil||r.program==nil||r.bindings==nil||f==nil||b==0||int(b)>=len(f.Blocks)||n<0||n>=len(f.Blocks[b].Instrs)||fn==nil||fn.Pkg()==nil{return fail()}
    if fn.Pkg().Path()=="errors"&&fn.Name()=="New"{
        site,err:=typedIRCheckedDirectDependencyFunctionCall(r.bindings,f,b,n,fn)
        if err!=nil{return nil,err}
        if site==nil||site.source!=r.source{return fail()}
        return site.expression,nil
    }
    if fn.Pkg().Path()!="fmt"||fn.Name()!="Errorf"{return fail()}
    op:=f.Blocks[b].Instrs[n]
    if op.Op!=IRCall||op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||
        op.DeclaringReceiver!=0||len(op.FieldPath)!=0||len(op.Places)!=0||
        op.Spread||op.Ellipsis||op.Symbol==0||int(op.Symbol)>=len(r.program.Symbols)||
        op.Type==0||int(op.Type)>=len(r.program.Types)||len(op.Inputs)!=2||len(op.Results)!=1||
        r.program.Symbols[op.Symbol].Object!=fn{return fail()}
    if err:=checkTypedIRStockExternalInstance(r.program,r.bindings,op);err!=nil{return nil,err}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig==nil||!typedIRStockBoundSignatureMatches(r.program.Types[op.Type].Go,sig){return fail()}
    var call *ast.CallExpr
    count:=0
    for _,init:=range r.source.Info.InitOrder{
        if init==nil{continue}
        candidate,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
        if !ok||r.program.SpanNode(candidate)!=op.Span{continue}
        call=candidate;count++
    }
    if count!=1||call==nil{return fail()}
    checked,err:=typedIRInitWrapCheckedCall(r.planner,r.source,call,"fmt","Errorf")
    if err!=nil||checked!=fn{return fail()}
    source,parent:=typedIRMethodSiteSourceOwner(r.bindings,f,call)
    if source!=r.source||parent==nil||parent!=r.bindings.Graph.Instance(f.Instance){return fail()}
    ref,ok:=r.bindings.Graph.Resolve(f.Instance,call.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=fn||ref.Instance!=op.Instance||ref.Closure!=0||ref.Selection!=nil||
        ref.ReceiverMode!=typedIRNoReceiver||ref.Indirect||ref.DynamicInterface||ref.Signature==nil||
        !typedIRStockBoundSignatureMatches(ref.Signature,sig){return fail()}
    return call,nil
}

func(r *typedIRImmutableTextErrorGlobalRoot) sameOwnerOrderedWrapperLoad(f *IRFunction,load IRInstr,value IRValueID)error{
    fail:=func()error{return irUnsupported(load.Span,"unproved same-owner ordered text-error startup wrap")}
    if r==nil||r.site==nil||r.init.initializer==nil||r.source==nil||r.source.Info==nil||
        !typedIRSameInitOrderedErrorWrapScope(r.program,f)||r.site.caller!=f||
        r.init.ordinal<0||r.init.ordinal>=len(r.source.Info.InitOrder)||
        r.source.Info.InitOrder[r.init.ordinal]!=r.init.initializer{return fail()}
    if _,err:=typedIRInitWrapCheckedCall(r.planner,r.source,r.site.expression,"errors","New");err!=nil{return err}
    var sampled *typedIRImmutableTextErrorLoad
    for j:=range r.loads{
        row:=&r.loads[j]
        if row.function==f&&row.result==value{
            if sampled!=nil{return fail()};sampled=row
        }
    }
    if sampled==nil||sampled.source.expression==nil||sampled.block!=r.init.block||
        sampled.index<=r.init.storeIndex||sampled.source.identifier==nil||
        r.source.Info.Uses[sampled.source.identifier]!=r.variable{return fail()}
    // The actual load must be the direct %w argument in one later checked
    // initializer RHS. A later package, helper, closure or opaque observer
    // does not get this proof even if it happens to return the same error.
    var target *ast.CallExpr
    for j,init:=range r.source.Info.InitOrder{
        if j<=r.init.ordinal||init==nil||len(init.Lhs)!=1||init.Lhs[0]==nil||
            !types.Identical(init.Lhs[0].Type(),types.Universe.Lookup("error").Type()){continue}
        call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr);if !ok||len(call.Args)<2{continue}
        index:=-1
        for n,arg:=range call.Args[1:]{if ast.Unparen(arg)==sampled.source.expression{
            if index>=0{return fail()};index=n
        }}
        if index<0{continue}
        if target!=nil{return fail()}
        if _,err:=typedIRInitWrapCheckedCall(r.planner,r.source,call,"fmt","Errorf");err!=nil{return err}
        literal:=constant.StringVal(r.source.Info.Types[call.Args[0]].Value)
        pieces,err:=parseTypedIRFmtMode(literal,len(call.Args)-1,true);if err!=nil{return err}
        wraps:=0
        for _,piece:=range pieces{if piece.spec.verb=='w'{
            if piece.index!=index||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return fail()}
            wraps++
        }}
        if wraps!=1{return fail()}
        target=call
    }
    if target==nil{return fail()}

    // The already-proved original source and whole retained IR census
    // prohibit every other Store/address of the sampled global. Require the
    // load to follow the real sole Store in the same actual CFG block, with
    // only plain argument/storage instructions or exact earlier checked
    // errors.New / fmt.Errorf initializer RHS calls in between. Their existing
    // stock identity, formatting and physical inventory are checked again
    // by the final stock wrapping transaction; there is no generic call or
    // observer assumption here.
    b:=f.Blocks[sampled.block]
    if sampled.index>=len(b.Instrs){return fail()}
    for n:=r.init.storeIndex+1;n<sampled.index;n++{
        op:=b.Instrs[n]
        switch op.Op{
        case IRConst,IRLoad,IRStore,IRBox,IRConvert,IRComposite,IRZero,IRDeclare:
            if op.Symbol==r.symbol||op.Callee!=0||op.Instance!=0||op.Closure!=0{return fail()}
        case IRCall:
            if op.Symbol==0||int(op.Symbol)>=len(r.program.Symbols){return fail()}
            fn,ok:=r.program.Symbols[op.Symbol].Object.(*types.Func);if !ok||fn.Pkg()==nil{return fail()}
            path,name:=fn.Pkg().Path(),fn.Name()
            if path!="errors"||name!="New"{if path!="fmt"||name!="Errorf"{return fail()}}
            expression,err:=typedIRInitWrapPhysicalCall(r,f,sampled.block,n,fn)
            if err!=nil{return err}
            checked,err:=typedIRInitWrapCheckedCall(r.planner,r.source,expression,path,name)
            if err!=nil||checked!=fn{return fail()}
            ownerCount:=0
            for _,init:=range r.source.Info.InitOrder{
                if init!=nil&&len(init.Lhs)==1&&ast.Unparen(init.Rhs)==expression{ownerCount++}
            }
            if ownerCount!=1{return fail()}
        default:return fail()
        }
    }
    // Ensure the wrapper itself is in the same block and after the exact
    // load. The common formatter proof separately binds actual variadic
    // packing, selected concrete error family and the precise wrap index.
    calls:=0
    for n:=sampled.index+1;n<len(b.Instrs);n++{
        op:=b.Instrs[n]
        if op.Op!=IRCall||op.Span!=r.program.SpanNode(target){continue}
        if op.Symbol==0||int(op.Symbol)>=len(r.program.Symbols){return fail()}
        fn,ok:=r.program.Symbols[op.Symbol].Object.(*types.Func);if !ok{return fail()}
        checked,err:=typedIRInitWrapCheckedCall(r.planner,r.source,target,"fmt","Errorf")
        if err!=nil||checked!=fn{return fail()}
        expression,err:=typedIRInitWrapPhysicalCall(r,f,sampled.block,n,fn)
        if err!=nil{return err}
        if expression!=target{return fail()}
        calls++
    }
    if calls!=1{return fail()}
    return nil
}

// Re-prove any selected global error operand at the final stock wrapping
// call site. The ordinary formatter already rejects an unproved operand.
// This function does not manufacture a load or add a provider.
func typedIRRecheckSameInitErrorWrapLoads(q *typedIRInterfacePlanner,f *IRFunction,call IRInstr)error{
    if !typedIRSameInitOrderedErrorWrapScope(q.program,f){return fmt.Errorf("different ordinary ordered error wrapper transaction")}
    for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{
        if op.Op!=IRLoad||len(op.Results)!=1||op.Span.File!=call.Span.File||
            op.Span.Start<call.Span.Start||op.Span.End>call.Span.End{continue}
        if _,_,err:=prepareTypedIRTextErrorGlobalLoadMode(q,f,op,op.Results[0],true);err!=nil{return err}
    }}
    return nil
}
