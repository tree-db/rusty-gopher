package compiler

import (
    "go/ast"
    "go/types"
    "reflect"
)

// A bounded no-unwind leaf profile.
// Keep every existing general panic/defer/recover rule. The newly
// admitted external composition requires no actual defer/recover or
// goroutine registration anywhere in the selected generated graph.
func typedIRPlainPanicCallbackFreeComposition(p *IRProgram,q *typedIRInterfacePlanner)bool{
    if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q){return false}
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0||f.RangeDeferOwner!=0||f.ManualAdapter!=0||f.localResource!=nil{return false}
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            switch i.Op{case IRDefer,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return false}
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("recover"){return false}
        }}
    }
    return true
}

// The new operations carry no user callback. Named types, interfaces,
// pointers, maps, aggregate fields containing dynamic payloads, and
// arbitrary native fmt operations receive no authority.
func typedIRPlainPanicSimpleFmtType(t types.Type)(types.BasicKind,bool,bool){
    if t==nil{return types.Invalid,false,false}
    t=types.Unalias(t);slice:=false
    if s,ok:=t.(*types.Slice);ok{slice=true;t=types.Unalias(s.Elem())}
    basic,ok:=t.(*types.Basic)
    if !ok||basic.Info()&types.IsUntyped!=0||basic.Kind()==types.Uintptr||
        basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)==0{return types.Invalid,false,false}
    return basic.Kind(),slice,true
}

func typedIRPlainPanicSimpleSprintfLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||
        imported.Path()!="fmt"||!imported.Complete()||!q.ownsStandardImport(source,imported){return false}
    actual,err:=q.actualStockPackage("fmt");if err!=nil||actual!=imported{return false}
    origin,_:=imported.Scope().Lookup("Sprintf").(*types.Func)
    if origin==nil||origin.Origin()!=origin||origin.Pkg()!=imported{return false}
    sig,_:=origin.Type().(*types.Signature)
    if !irStdSignature(sig,true,[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{types.Typ[types.String]}){return false}
    phase:=newTypedIRDirectSprintPhase(q)
    active:=false
    for _,f:=range p.Functions{
        var proof *typedIRFmtDomain
        for _,place:=range f.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                obj:=p.Symbols[place.Symbol].Object;if obj!=nil&&obj.Pkg()==imported{return false}
            }
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()!=imported{continue}
            if obj!=origin||i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
                i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=2||len(i.Results)>1||
                q.stock.checkExternalInstance(i)!=nil{return false}
            if q.familyBindings==nil||q.familyBindings.Graph==nil{return false}
            _,src,_,ok:=phase.sourceLookup(q,f,i.Span,func(expr ast.Expr)bool{
                call,yes:=ast.Unparen(expr).(*ast.CallExpr);if !yes||call.Ellipsis.IsValid(){return false}
                ref,yes:=q.familyBindings.Graph.Resolve(f.Instance,call.Fun)
                return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==origin&&ref.Instance==i.Instance&&
                    ref.Signature!=nil&&types.Identical(ref.Signature,sig)
            })
            if !ok||src==nil||src.Type==nil||!q.ownsStandardImport(src.Type,imported){return false}
            plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil||plan==nil||plan.kind!=typedIRStdSprintf{return false}
            if proof==nil{proof,err=q.nativeFmtDomainCensus(f);if err!=nil||proof==nil{return false}}
            proof.plan=plan
            format,err:=proof.formatLiteral(i.Inputs[0],map[IRValueID]bool{});if err!=nil{return false}
            values,err:=proof.packedValues(i.Inputs[1]);if err!=nil{return false}
            pieces,err:=parseTypedIRFmtMode(format,len(values),false);if err!=nil{return false}
            prepared,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}]
            if !ok||!reflect.DeepEqual(prepared,pieces){return false}
            kinds:=make([]types.BasicKind,len(values));slices:=make([]bool,len(values))
            for j,value:=range values{
                box,ok:=proof.defs[value]
                if !ok||box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=value{return false}
                t,err:=irInterfaceValueType(p,f,box.Inputs[0]);if err!=nil{return false}
                kind,slice,yes:=typedIRPlainPanicSimpleFmtType(t);if !yes{return false}
                kinds[j],slices[j]=kind,slice
                target,err:=irInterfaceValueType(p,f,value);if err!=nil{return false}
                checked,err:=q.Box(t,target)
                if err!=nil||checked.Nil||checked.Dynamic==nil||!types.Identical(checked.Dynamic.Go,t){return false}
            }
            for _,piece:=range pieces{
                if piece.index<0{continue}
                j:=piece.index
                if j>=len(values)||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return false}
                switch piece.spec.verb{
                case 'v': // scalar or one-dimensional unnamed scalar slice
                case 'q':if kinds[j]!=types.String{return false}
                case 'd':
                    if slices[j]||types.Typ[kinds[j]].Info()&types.IsInteger==0{return false}
                default:return false
                }
                spec:=piece.spec;proof.spec=&spec
                if err:=proof.value(values[j]);err!=nil{return false}
            }
            proof.spec=nil
            active=true
        }}
    }
    return active
}

func typedIRPlainPanicCaseStringLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||imported.Path()!="strings"{return false}
    s:=q.stock.stringIndex
    if s==nil||s.program!=p||!s.sealed||s.source==nil||s.source.stock!=imported||
        s.indexActive||s.cut!=nil||s.split!=nil||s.splitN!=nil||s.join!=nil||s.equalFold==nil&&s.toLower==nil||
        !s.owns(source,imported)||s.revalidate()!=nil{return false}
    return len(s.sites)+len(s.references)>0
}

func typedIRPlainPanicNaNLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||imported.Path()!="math"{return false}
    m:=q.stock.mathPure
    if m==nil||m.program!=p||m.stock!=imported||!m.ownsStandardImport(source,imported)||m.revalidate()!=nil{return false}
    active:=false
    for _,f:=range p.Functions{
        for _,place:=range f.Places[1:]{if obj:=m.symbol(place.Symbol);obj!=nil&&obj.Pkg()==imported{return false}}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            obj:=m.symbol(i.Symbol);if obj==nil||obj.Pkg()!=imported{continue}
            op,err:=m.checkCall(f,i);if err!=nil||op.name!="NaN"{return false}
            if q.stock.checkExternalInstance(i)!=nil{return false}
            active=true
        }}
    }
    return active
}
