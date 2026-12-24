package compiler

import (
    "fmt"
    "go/token"
    "go/types"
)

// Only the actual canonical ordinary logging methods are candidates
// for this first delayed opaque testing receiver provider. Failure or
// Goexit methods, arbitrary external methods and retained opaque
// method values do not inherit this authority.
func testingDeferredLogMethod(p *IRProgram,fn *types.Func)*types.Selection{
    if fn==nil||(fn.Name()!="Log"&&fn.Name()!="Logf"){return nil}
    return testingCanonicalMethod(p,fn)
}

func testingDeferredNativeReceiver(p *IRProgram,ref typedIRCallableRef)(types.Type,bool,error){
    if testingDeferredLogMethod(p,ref.Origin)==nil{return nil,false,nil}
    return testingNativeReceiver(p,ref)
}

type typedIRDeferredTestingSite struct{
    fn *IRFunction
    receiver,format,pack IRValueID
}
type typedIRDeferredTestingReceipt struct{
    q *typedIRInterfacePlanner
    fn *IRFunction
    receiver,format,pack IRValueID
    symbol IRSymbolID
    instance IRInstanceID
    typ,receiverType IRTypeID
    span IRSpan
    path []int
    block,index,guardIndex int
    stock *preparedTypedIRStock
}

// Authenticate the actual direct delayed method shape before presenting
// an ordinary call view to the existing shared formatter contract. The
// opaque handle is the real sampled *testing.T, never testing.common.
func(e irRustEmitter) testingDeferredOperands(i IRInstr)(receiver,format,pack IRValueID,handled bool,err error){
    if e.p==nil||i.Op!=IRDefer||i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return 0,0,0,false,nil}
    fn,_:=e.p.Symbols[i.Symbol].Object.(*types.Func)
    selected:=testingDeferredLogMethod(e.p,fn)
    if selected==nil{return 0,0,0,false,nil}
    fail:=func()(IRValueID,IRValueID,IRValueID,bool,error){
        return 0,0,0,true,irUnsupported(i.Span,"unsupported actual deferred testing logging method shape")
    }
    if i.Instance==0||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverPointer||
        i.DeclaringReceiver!=0||len(i.Places)!=0||len(i.Results)!=0||i.Ellipsis||i.Spread||
        i.Type==0||int(i.Type)>=len(e.p.Types)||e.p.Types[i.Type].Go==nil{
        return fail()
    }
    actual:=typedIRSignatureWithoutReceiver(e.p.Types[i.Type].Go)
    declared:=typedIRSignatureWithoutReceiver(selected.Type())
    if actual==nil||declared==nil||!types.Identical(actual,declared){return fail()}
    path:=selected.Index()
    // In this selected Go source both logging methods project the
    // actual embedded testing.common from *T at method formation.
    if len(path)<=1||len(i.FieldPath)!=len(path)-1{return fail()}
    for j,k:=range i.FieldPath{if path[j]!=k{return fail()}}
    // This view checks the actual canonical method, receiver, exact
    // ordinary signature and normalized variadic slice form only.
    call:=i;call.Op=IRCall
    runtime,formatted,operands,ok,err:=e.testingFormatOperands(call)
    if err!=nil{return 0,0,0,true,err}
    if !ok||runtime!="log"||len(i.Inputs)==0||i.Inputs[0]==0{return fail()}
    if formatted{
        if len(operands)!=2{return fail()}
        return i.Inputs[0],operands[0],operands[1],true,nil
    }
    if len(operands)!=1{return fail()}
    return i.Inputs[0],0,operands[0],true,nil
}

func(r *typedIRDeferredTestingReceipt) sameOp(i IRInstr)bool{
    if r==nil||i.Op!=IRDefer||i.Symbol!=r.symbol||i.Instance!=r.instance||
        i.Type!=r.typ||i.Span!=r.span||i.Callee!=0||i.Closure!=0||
        i.Receiver!=IRReceiverPointer||i.DeclaringReceiver!=0||i.Ellipsis||i.Spread||
        len(i.Places)!=0||len(i.Results)!=0||len(i.FieldPath)!=len(r.path){
        return false
    }
    for j,v:=range r.path{if i.FieldPath[j]!=v{return false}}
    if r.format==0{return len(i.Inputs)==2&&i.Inputs[0]==r.receiver&&i.Inputs[1]==r.pack}
    return len(i.Inputs)==3&&i.Inputs[0]==r.receiver&&i.Inputs[1]==r.format&&i.Inputs[2]==r.pack
}

// This guard has the original deferred method identity and source
// span, but its Type is the sampled opaque receiver, not the method
// signature. It is not an independent external method invocation.
func(r *typedIRDeferredTestingReceipt) sameGuard(i IRInstr)bool{
    if r==nil||i.Op!=IRNativeReceiverGuard||i.Symbol!=r.symbol||i.Instance!=r.instance||
        i.Type!=r.receiverType||i.Span!=r.span||i.Callee!=0||i.Closure!=0||
        i.Receiver!=IRReceiverPointer||i.DeclaringReceiver!=0||i.Ellipsis||i.Spread||
        i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||i.BoundMask!=0||len(i.CompositeKeys)!=0||
        len(i.Places)!=0||len(i.Results)!=0||len(i.Inputs)!=1||i.Inputs[0]!=r.receiver||
        len(r.path)==0||len(i.FieldPath)!=len(r.path){return false}
    for j,v:=range r.path{if i.FieldPath[j]!=v{return false}}
    return true
}

func(r *typedIRDeferredTestingReceipt) matches(q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)bool{
    if r==nil||q==nil||q.program==nil||f==nil||q.program.Function(f.Symbol)!=f||r.q!=q||r.fn!=f||
        !r.sameOp(i)||r.block<=0||r.block>=len(f.Blocks)||f.Blocks[r.block].ID!=IRBlockID(r.block)||
        r.index<0||r.index>=len(f.Blocks[r.block].Instrs)||r.guardIndex<1||r.guardIndex>=r.index||
        r.receiver==0||int(r.receiver)>=len(f.Values)||f.Values[r.receiver].Type!=r.receiverType{return false}
    block:=f.Blocks[r.block]
    producer:=block.Instrs[r.guardIndex-1]
    return len(producer.Results)==1&&producer.Results[0]==r.receiver&&
        r.sameGuard(block.Instrs[r.guardIndex])&&r.sameOp(block.Instrs[r.index])
}

// The actual stock transaction is already prepared when the testing
// formatter prepass contributes its demands. Reuse that transaction;
// never treat an ordinary fmtPieces row as delayed receiver authority.
func(q *typedIRInterfacePlanner) planDeferredTesting(f *IRFunction,i IRInstr)(bool,error){
    if q==nil||q.program==nil||f==nil{return false,nil}
    e:=irRustEmitter{p:q.program,fn:f,interfaces:q}
    receiver,format,pack,handled,err:=e.testingDeferredOperands(i)
    if !handled||err!=nil{return handled,err}
    if q.stock==nil||!q.stock.matches(q.program,q){return true,fmt.Errorf("different deferred testing stock transaction")}
    if err=q.stock.checkExternalInstance(i);err!=nil{return true,err}
    source:=q.program.SourcePackage(f.Package)
    obj:=q.program.Symbols[i.Symbol].Object
    if source==nil||source.Type==nil||obj==nil||obj.Pkg()==nil||
        !q.program.testingOwnsStandardImport(source.Type,obj.Pkg()){
        return true,irUnsupported(i.Span,"deferred testing method lacks actual original testing import")
    }
    plan,err:=q.nativeFormatContract(format!=0)
    if err!=nil{return true,err}
    if plan==nil{return true,fmt.Errorf("deferred testing method lacks ordinary formatter contract")}
    r:=&typedIRDeferredTestingReceipt{q:q,fn:f,receiver:receiver,format:format,pack:pack,
        symbol:i.Symbol,instance:i.Instance,typ:i.Type,receiverType:f.Values[receiver].Type,span:i.Span,path:append([]int(nil),i.FieldPath...),
        block:-1,index:-1,guardIndex:-1,stock:q.stock}
    at,err:=q.proveStableDeferredFmtOperands(f,i,plan,format,pack,receiver,r.sameOp,r.sameGuard)
    if err!=nil{return true,err}
    r.block,r.index,r.guardIndex=at.block,at.index,at.guardIndex
    if !r.matches(q,f,i){return true,irUnsupported(i.Span,"different actual deferred testing method site")}
    call:=i;call.Op=IRCall
    ordinary,err:=q.proveNativeFormatOperands(f,call,format!=0,call.Inputs[1:])
    if err!=nil{return true,err}
    if ordinary==nil||ordinary.kind!=plan.kind{return true,fmt.Errorf("different deferred testing formatter plan")}
    if q.deferredTesting==nil{q.deferredTesting=map[typedIRDeferredTestingSite]*typedIRDeferredTestingReceipt{}}
    site:=typedIRDeferredTestingSite{fn:f,receiver:receiver,format:format,pack:pack}
    if q.deferredTesting[site]!=nil{return true,fmt.Errorf("duplicate actual deferred testing site")}
    q.deferredTesting[site]=r
    return true,nil
}

func(q *typedIRInterfacePlanner) ownsDeferredTesting(f *IRFunction,i IRInstr)bool{
    if q==nil||q.program==nil||q.stock==nil||!q.stock.matches(q.program,q)||f==nil{return false}
    e:=irRustEmitter{p:q.program,fn:f,interfaces:q}
    receiver,format,pack,handled,err:=e.testingDeferredOperands(i)
    if !handled||err!=nil{return false}
    r:=q.deferredTesting[typedIRDeferredTestingSite{fn:f,receiver:receiver,format:format,pack:pack}]
    if r==nil||r.stock!=q.stock||!r.matches(q,f,i)||q.stock.checkExternalInstance(i)!=nil{return false}
    source:=q.program.SourcePackage(f.Package)
    obj:=q.program.Symbols[i.Symbol].Object
    if source==nil||source.Type==nil||obj==nil||obj.Pkg()==nil||
        !q.program.testingOwnsStandardImport(source.Type,obj.Pkg()){return false}
    _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:format,pack:pack,symbol:i.Symbol}]
    return ok
}

// A formation guard may emit only as part of the exact final original
// deferred call receipt. Its matching deferred operation must still
// pass the same stock/provider/formatter/source identity checks.
func(q *typedIRInterfacePlanner) ownsDeferredTestingGuard(f *IRFunction,i IRInstr)bool{
    if q==nil||f==nil||i.Op!=IRNativeReceiverGuard{return false}
    var matched *typedIRDeferredTestingReceipt
    for _,r:=range q.deferredTesting{
        if r==nil||r.fn!=f||!r.sameGuard(i){continue}
        if matched!=nil{return false}
        matched=r
    }
    if matched==nil||matched.block<=0||matched.block>=len(f.Blocks)||
        matched.index<0||matched.index>=len(f.Blocks[matched.block].Instrs){return false}
    return q.ownsDeferredTesting(f,f.Blocks[matched.block].Instrs[matched.index])
}
