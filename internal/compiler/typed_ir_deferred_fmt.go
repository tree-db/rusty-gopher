package compiler

import (
    "fmt"
    "go/types"
)

// A delayed fmt call has a distinct lifetime proof, even though its
// eventual invocation uses the same canonical ordinary call adapter.
// Bind the exact original IRDefer and the actual selected stock
// transaction, never grant a deferred operation from fmtPieces alone.
type typedIRDeferredFmtSite struct {
    fn *IRFunction
    pack IRValueID
}
type typedIRDeferredFmtReceipt struct {
    q *typedIRInterfacePlanner
    fn *IRFunction
    pack IRValueID
    symbol IRSymbolID
    instance IRInstanceID
    typ IRTypeID
    span IRSpan
    kind typedIRStdCallKind
    block,index int
    stock *preparedTypedIRStock
}

func typedIRDeferredFmtShape(i IRInstr)bool{
    return i.Op==IRDefer&&i.Symbol!=0&&i.Instance!=0&&i.Type!=0&&i.Callee==0&&
        i.Receiver==IRReceiverNone&&len(i.FieldPath)==0&&len(i.Places)==0&&
        len(i.Results)==0&&len(i.Inputs)==1&&i.Inputs[0]!=0&&!i.Ellipsis&&!i.Spread
}

func(r *typedIRDeferredFmtReceipt) matches(q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)bool{
    if r==nil||q==nil||q.program==nil||f==nil||q.program.Function(f.Symbol)!=f||r.q!=q||r.fn!=f||
        !typedIRDeferredFmtShape(i)||r.pack!=i.Inputs[0]||r.symbol!=i.Symbol||
        r.instance!=i.Instance||r.typ!=i.Type||r.span!=i.Span||
        r.block<=0||r.block>=len(f.Blocks)||f.Blocks[r.block].ID!=IRBlockID(r.block)||
        r.index<0||r.index>=len(f.Blocks[r.block].Instrs){
        return false
    }
    actual:=f.Blocks[r.block].Instrs[r.index]
    return typedIRDeferredFmtShape(actual)&&actual.Inputs[0]==r.pack&&
        actual.Symbol==r.symbol&&actual.Instance==r.instance&&actual.Type==r.typ&&actual.Span==r.span
}

// Reuse the existing actual packedValues checker, but first prove
// the private fresh pack's separate deferred lifetime. No interface
// forwarding, mutable aggregate/header referents, user formatter or
// unknown native payload is admitted by this first delayed domain.
func(q *typedIRInterfacePlanner) stableDeferredFmtPack(f *IRFunction,i IRInstr,plan *typedIRStdCallPlan)(*typedIRDeferredFmtReceipt,error){
    if q==nil||q.program==nil||f==nil||plan==nil||!typedIRDeferredFmtShape(i){
        return nil,irUnsupported(i.Span,"unsupported deferred native fmt operand shape")
    }
    p:=q.program
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil{
        return nil,irUnsupported(i.Span,"missing checked deferred fmt function/signature")
    }
    fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
    declared,actual:=typedIRStockFunctionSignatures(fn,p.Types[i.Type].Go)
    if declared==nil||actual==nil||!types.Identical(declared,actual){
        return nil,irUnsupported(i.Span,"deferred fmt differs from actual canonical free function")
    }
    d:=&typedIRFmtDomain{q:q,fn:f,plan:plan,defs:map[IRValueID]IRInstr{},uses:map[IRValueID]int{}}
    type position struct{block,index int}
    positions:=map[IRValueID]position{}
    count:=func(v IRValueID){if v!=0{d.uses[v]++}}
    for _,place:=range f.Places{count(place.Base);count(place.Index)}
    r:=&typedIRDeferredFmtReceipt{q:q,fn:f,pack:i.Inputs[0],symbol:i.Symbol,instance:i.Instance,
        typ:i.Type,span:i.Span,kind:plan.kind,block:-1,index:-1}
    for bi,block:=range f.Blocks{
        for _,v:=range block.Term.Inputs{count(v)}
        for oi,op:=range block.Instrs{
            for _,v:=range op.Inputs{count(v)}
            count(op.Callee)
            for _,v:=range op.Results{
                if _,exists:=d.defs[v];exists{return nil,fmt.Errorf("nonunique deferred fmt value producer")}
                d.defs[v]=op
                positions[v]=position{block:bi,index:oi}
            }
            if typedIRDeferredFmtShape(op)&&op.Inputs[0]==r.pack&&op.Symbol==r.symbol&&
                op.Instance==r.instance&&op.Type==r.typ&&op.Span==r.span{
                if r.block>=0{return nil,fmt.Errorf("nonunique actual deferred fmt site")}
                r.block,r.index=bi,oi
            }
        }
    }
    if !r.matches(q,f,i)||d.uses[r.pack]!=1{
        return nil,irUnsupported(i.Span,"deferred fmt pack is not the unique actual sampled argument")
    }
    // C currently normalizes the fresh packed slice in the same
    // actual block before registration. Requiring this exact ordered
    // shape avoids any stale previous-iteration SSA-like slot, without
    // claiming a general dominance/loop lifetime proof.
    packedAt,found:=positions[r.pack]
    if !found||packedAt.block!=r.block||packedAt.index>=r.index{
        return nil,irUnsupported(i.Span,"deferred fmt pack not freshly produced before registration")
    }
    values,err:=d.packedValues(r.pack);if err!=nil{return nil,err}
    pack:=d.defs[r.pack]
    if len(pack.Results)!=1||pack.Results[0]!=r.pack||len(pack.Places)!=0||
        (pack.Op==IRZero&&len(pack.Inputs)!=0){
        return nil,irUnsupported(i.Span,"malformed fresh deferred fmt variadic pack")
    }
    any:=types.Universe.Lookup("any").Type()
    for _,v:=range values{
        t,err:=irInterfaceValueType(p,f,v);if err!=nil{return nil,err}
        op,found:=d.defs[v]
        at,placed:=positions[v]
        if !found||!placed||at.block!=r.block||at.index>=packedAt.index||
            d.uses[v]!=1||!types.Identical(t,any)||len(op.Results)!=1||
            op.Results[0]!=v||len(op.Places)!=0{
            return nil,irUnsupported(i.Span,"deferred fmt requires freshly sampled scalar interface elements")
        }
        if op.Op==IRZero&&len(op.Inputs)==0{continue} // actual nil interface
        if op.Op!=IRBox||len(op.Inputs)!=1{
            return nil,irUnsupported(i.Span,"deferred fmt dynamic forwarding/callback lifetime not yet proved")
        }
        src,err:=irInterfaceValueType(p,f,op.Inputs[0]);if err!=nil{return nil,err}
        box,err:=q.Box(src,t);if err!=nil{return nil,err}
        if box.Dynamic==nil||!typedIRFmtDefaultScalar(box.Dynamic.Go)||len(box.Dynamic.Methods)!=0{
            return nil,irUnsupported(i.Span,"deferred fmt requires actual scalar boxes without user methods")
        }
    }
    return r,nil
}

func(q *typedIRInterfacePlanner) planDeferredFmt(f *IRFunction,i IRInstr)error{
    if i.Op!=IRDefer||i.Callee!=0||i.Symbol==0{return nil}
    if q==nil||q.program==nil||int(i.Symbol)>=len(q.program.Symbols){return fmt.Errorf("invalid deferred native fmt owner")}
    // Do not even prepare unrelated external defer providers here.
    // Only the existing canonical fmt check can grant this candidate.
    fn,_:=q.program.Symbols[i.Symbol].Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="fmt"||
        (fn.Name()!="Print"&&fn.Name()!="Println"){return nil}
    plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return err}
    if plan==nil||(plan.kind!=typedIRStdPrint&&plan.kind!=typedIRStdPrintln){return nil}
    r,err:=q.stableDeferredFmtPack(f,i,plan);if err!=nil{return err}
    // A normalized call view is only the ordinary formatter proof
    // shape. The real IR operation remains IRDefer and nothing executes
    // here or is eagerly emitted outside the existing LIFO closure.
    call:=i;call.Op=IRCall
    if err=q.proveNativeFmtDomain(f,call,plan);err!=nil{return err}
    q.demandStandardMethods(plan)
    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return err}
    if q.deferredFmt==nil{q.deferredFmt=map[typedIRDeferredFmtSite]*typedIRDeferredFmtReceipt{}}
    site:=typedIRDeferredFmtSite{fn:f,pack:r.pack}
    if q.deferredFmt[site]!=nil{return fmt.Errorf("duplicate prepared deferred fmt site")}
    q.deferredFmt[site]=r
    return nil
}

// The actual stock graph independently binds the original IRDefer,
// not a newly fabricated direct call instance.
func(s *preparedTypedIRStock) bindDeferredFmt(f *IRFunction,i IRInstr)error{
    if i.Op!=IRDefer||len(i.Inputs)!=1{return nil}
    q:=s.owner
    r:=q.deferredFmt[typedIRDeferredFmtSite{fn:f,pack:i.Inputs[0]}]
    if r==nil{return nil}
    if r.stock!=nil||!r.matches(q,f,i)||s.program!=q.program{return fmt.Errorf("different actual deferred fmt source site")}
    if err:=s.checkExternalInstance(i);err!=nil{return err}
    r.stock=s
    return nil
}

func(s *preparedTypedIRStock) finishDeferredFmt()error{
    for _,r:=range s.owner.deferredFmt{
        if r==nil||r.stock!=s||r.q!=s.owner{return fmt.Errorf("unbound deferred fmt receipt")}
    }
    return nil
}

func(q *typedIRInterfacePlanner) ownsDeferredFmt(f *IRFunction,i IRInstr)bool{
    if q==nil||q.program==nil||q.stock==nil||!q.stock.matches(q.program,q)||!typedIRDeferredFmtShape(i){return false}
    r:=q.deferredFmt[typedIRDeferredFmtSite{fn:f,pack:i.Inputs[0]}]
    if r==nil||r.stock!=q.stock||!r.matches(q,f,i)||q.stock.checkExternalInstance(i)!=nil{return false}
    plan,err:=q.standardInterfaceCall(i.Symbol)
    if err!=nil||plan==nil||plan.kind!=r.kind{return false}
    source:=q.program.SourcePackage(f.Package)
    obj:=q.program.Symbols[i.Symbol].Object
    if source==nil||source.Type==nil||obj==nil||obj.Pkg()==nil||!q.ownsStandardImport(source.Type,obj.Pkg()){return false}
    _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:r.pack,symbol:i.Symbol}]
    return ok
}
