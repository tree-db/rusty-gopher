package compiler

import (
    "go/ast"
    "go/constant"
    "go/types"
    "reflect"
)

// This helper does not grant any boxing or assertion authority. It
// further narrows the existing ordinary complex scalar interface proof
// only when the same program also has selected opaque native imports.
func typedIRComplexStockEmptyInterfaceSite(p *IRProgram,f *IRFunction,i IRInstr)bool{
    if p==nil||f==nil||len(i.Inputs)!=1||i.Type==0||int(i.Type)>=len(p.Types){return false}
    empty:=func(t types.Type)bool{
        x,ok:=typedIRRuntimeInterface(t)
        return ok&&x.NumMethods()==0
    }
    switch i.Op{
    case IRBox:
        return empty(p.Types[i.Type].Go)
    case IRTypeAssert:
        source,err:=irInterfaceValueType(p,f,i.Inputs[0])
        return err==nil&&empty(source)
    }
    return false
}

// An ordinary locally boxed scalar is not evidence for a stock
// consumer. In particular the independent fmt domain can already
// follow private interface slot writes. To preserve the preexisting
// direct-complex-format fence, this new composition admits an
// interface-bearing native operand only as a direct, source-joined
// concrete scalar format pack, never a forwarded local any.
// Everything else in this narrow native census must be a direct,
// authenticated pure scalar math operation. Existing independent
// stock/format-only profiles never call this additional proof.
// Only the exact ordinary native crossing proof constructs this local
// receipt. The method keys describe authenticated formatter bookkeeping,
// not a language dynamic method call or a callback-capable box.
type typedIRComplexStockInterfaceReceipt struct{
    program *IRProgram
    owner *typedIRInterfacePlanner
    demands map[typedIRMethodID]bool
}

func typedIRComplexStockInterfaceCrossings(p *IRProgram,q *typedIRInterfacePlanner,fmtBoxes typedIRComplexFmtBoxes)*typedIRComplexStockInterfaceReceipt{
    if p==nil||q==nil||q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||
        q.stock.bindings!=q.familyBindings||!typedIRComplexOrdinaryStockImports(p,q,false){return nil}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return nil}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep==nil||(dep.Path()!="fmt"&&dep.Path()!="math"){return nil}
        }
    }
    // No imported variable/storage endpoint can observe an ordinary
    // interface. Exact selected calls below exhaust actual stock use.
    external:=func(sym IRSymbol)bool{
        return sym.Object!=nil&&sym.Object.Pkg()!=nil&&p.packageIDs[sym.Object.Pkg()]==0
    }
    for _,sym:=range p.Symbols{
        if sym.Kind==IRSymbolVar&&(sym.External||external(sym)){return nil}
    }
    receipt:=&typedIRComplexStockInterfaceReceipt{program:p,owner:q,demands:map[typedIRMethodID]bool{}}
    b:=q.familyBindings
    files:=newTypedIRRecursiveMethodFileIndex(p)
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f{return nil}
        var domain *typedIRFmtDomain
        var frame *typedIRFormatFloatFrame
        for _,blk:=range f.Blocks[1:]{
            for row,i:=range blk.Instrs{
                // A language-level dynamic method operation can also
                // demand the same canonical method key. It is never
                // a stock-only formatting bookkeeping permission.
                if i.Op==IRCallInterface||i.Receiver==IRReceiverInterface||i.Receiver==IRReceiverConstraintInterface{return nil}
                if i.Symbol==0{continue}
                if int(i.Symbol)>=len(p.Symbols){return nil}
                sym:=p.Symbols[i.Symbol]
                outside:=external(sym)
                if sym.External!=outside{return nil}
                if !outside{continue}
                fn,ok:=sym.Object.(*types.Func)
                if !ok||fn==nil||fn.Pkg()==nil||i.Op!=IRCall||q.stock.checkExternalInstance(i)!=nil{return nil}
                source:=p.SourcePackage(f.Package)
                if source==nil||source.Type==nil||!q.ownsStandardImport(source.Type,fn.Pkg()){return nil}
                actual,err:=q.actualStockPackage(fn.Pkg().Path())
                if err!=nil||actual!=fn.Pkg()||!actual.Complete()||
                    fn.Origin()!=fn||actual.Scope().Lookup(fn.Name())!=fn{return nil}
                switch actual.Path(){
                case "math":
                    m:=q.stock.mathPure
                    if m==nil||m.stock!=actual{return nil}
                    if _,err=m.checkCall(f,i);err!=nil{return nil}
                    if _,err=typedIRCheckedDirectDependencyFunctionCall(b,f,blk.ID,row,fn);err!=nil{return nil}
                case "fmt":
                    if domain==nil{
                        domain,err=q.nativeFmtDomainCensus(f)
                        frame=typedIRStockScalarProducerFrame(p,f,nil)
                        if err!=nil||domain==nil||frame==nil{return nil}
                        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,c:=range op.SelectCases{
                            domain.uses[c.Channel]++
                            if c.Send!=0{domain.uses[c.Send]++}
                        }}}
                    }
                    if !typedIRComplexStockDirectScalarFmt(p,q,f,i,typedIRFormatFloatPoint{blk.ID,row},fn,source,
                        domain,frame,files,fmtBoxes,receipt){return nil}
                default:return nil
                }
            }
        }
    }
    for key,needed:=range q.demanded{if needed&&!receipt.demands[key]{return nil}}
    return receipt
}

func typedIRComplexStockDirectScalarFmt(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,
    at typedIRFormatFloatPoint,fn *types.Func,source *Package,d *typedIRFmtDomain,frame *typedIRFormatFloatFrame,
    files *typedIRRecursiveMethodFileIndex,fmtBoxes typedIRComplexFmtBoxes,receipt *typedIRComplexStockInterfaceReceipt)bool{
    if (fn.Name()!="Printf"&&fn.Name()!="Sprintf")||i.Callee!=0||i.Closure!=0||
        i.Receiver!=IRReceiverNone||i.Spread||i.Ellipsis||len(i.Places)!=0||
        len(i.Inputs)!=2||len(i.Results)>1||fn.Name()=="Printf"&&len(i.Results)!=0{return false}
    sig,_:=fn.Type().(*types.Signature)
    args:=[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())}
    results:=[]types.Type{types.Typ[types.String]}
    if fn.Name()=="Printf"{results=[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}}
    if !irStdSignature(sig,true,args,results){return false}
    // The physical census is intentionally provider-neutral. Rejoin
    // this exact canonical stock call's existing formatting method
    // contract before value-family revalidation; never use a nil or
    // stale plan from a different call in the same source frame.
    plan,err:=q.standardInterfaceCall(i.Symbol)
    want:=typedIRStdSprintf
    if fn.Name()=="Printf"{want=typedIRStdPrintf}
    if err!=nil||plan==nil||plan.kind!=want||receipt==nil||receipt.program!=p||receipt.owner!=q||
        plan.errorMethod==0||plan.stringer==0||!q.demanded[plan.errorMethod]||!q.demanded[plan.stringer]{return false}
    previousPlan,previousSpec:=d.plan,d.spec
    d.plan=plan
    defer func(){d.plan,d.spec=previousPlan,previousSpec}()
    pieces,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}]
    if !ok{return false}
    packed,err:=d.packedValues(i.Inputs[1]);if err!=nil{return false}
    format,err:=d.formatLiteral(i.Inputs[0],map[IRValueID]bool{});if err!=nil{return false}
    current,err:=parseTypedIRFmt(format,len(packed))
    if err!=nil||!reflect.DeepEqual(current,pieces){return false}
    b:=q.familyBindings
    expr,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(x ast.Expr)bool{
        call,yes:=ast.Unparen(x).(*ast.CallExpr)
        if !yes||call.Ellipsis.IsValid()||len(call.Args)!=len(packed)+1{return false}
        var id *ast.Ident
        switch name:=ast.Unparen(call.Fun).(type){case *ast.SelectorExpr:id=name.Sel;case *ast.Ident:id=name}
        if id==nil||source.Info.Uses[id]!=fn{return false}
        ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
        return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==fn&&ref.Instance==i.Instance
    },files)
    if !ok||owner!=source||expr==nil{return false}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{return false}
    sourceFormat:=source.Info.Types[ast.Unparen(call.Args[0])].Value
    if sourceFormat==nil||sourceFormat.Kind()!=constant.String||constant.StringVal(sourceFormat)!=format{return false}
    _,packAt,ok:=frame.producer(f,i.Inputs[1],at)
    if !ok||packAt.block!=at.block||packAt.row>=at.row{return false}
    last,budget:=-1,256
    for j,v:=range packed{
        box,boxAt,ok:=frame.producer(f,v,packAt)
        if !ok||box.Op!=IRBox||box.Span!=i.Span||len(box.Inputs)!=1||len(box.Results)!=1||
            box.Results[0]!=v||d.uses[v]!=1||boxAt.block!=at.block{return false}
        t,err:=irInterfaceValueType(p,f,box.Inputs[0]);if err!=nil||t==nil{return false}
        bb,ok:=types.Unalias(t).Underlying().(*types.Basic)
        if !ok||bb.Kind()==types.Uintptr||bb.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)==0{return false}
        to,err:=irInterfaceValueType(p,f,v)
        if err!=nil||!types.Identical(to,types.Universe.Lookup("any").Type()){return false}
        original:=ast.Unparen(call.Args[j+1])
        actual,err:=b.Graph.ActualType(f.Instance,source.Info.TypeOf(original))
        if err!=nil||actual==nil||!types.Identical(types.Default(actual),types.Default(t)){return false}
        if bb.Info()&types.IsComplex!=0{
            // This is still the old, separate direct source/physical
            // complex formatter receipt, not ordinary interface use.
            if !fmtBoxes[f][v]{return false}
            _,point,yes:=frame.producer(f,box.Inputs[0],boxAt)
            if !yes||point.block!=at.block||point.row<=last{return false}
            last=point.row
        }else{
            _,sample,yes:=typedIRStockSampledScalarArgument(p,f,frame,i,boxAt,original,box.Inputs[0],t,false)
            if !yes||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,boxAt,sample,original,box.Inputs[0],t,0,&budget,&last){return false}
        }
    }
    // Recompute each current direct concrete value family for the
    // exact independently checked format grammar and ordinary box.
    for _,piece:=range current{
        if piece.index<0{continue}
        if piece.index>=len(packed){return false}
        spec:=piece.spec
        d.spec=&spec
        err=d.value(packed[piece.index])
        d.spec=nil
        if err!=nil{return false}
    }
    receipt.demands[plan.errorMethod]=true
    receipt.demands[plan.stringer]=true
    return true
}
