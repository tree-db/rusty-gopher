package compiler

import (
    "go/ast"
    "go/types"
    "testing"
)

// This diagnostic reads the ordinary checked source and physical frame
// before final recovery eligibility. It never emits or runs either backend.
func TestTypedIRFmtRecoveryControlMeasuredGeometry(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    defer t.Error("diagnostic-only retained red geometry; no product qualification")
    for _,row:=range []struct{name,source string}{
        {"scalar",typedIRFmtRecoveryFreshSource},
        {"pointer",typedIRFmtPointerRecoveryFreshSource},
        {"control",typedIRFmtRecoveryControlFreshSource},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,row.source)
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary source receipt",err)}
            for _,f:=range p.Functions{
                if f==nil||f.Decl==nil||f.Decl.Recv==nil{continue}
                pkg:=p.SourcePackage(f.Package)
                if pkg==nil||pkg.Info==nil{t.Fatal("missing source")}
                obj,_:=pkg.Info.Defs[f.Decl.Name].(*types.Func)
                if obj==nil||!typedIRFmtRecoverySource(f.Decl,pkg){continue}
                sig,_:=obj.Type().(*types.Signature)
                if sig==nil||sig.Recv()==nil{t.Fatal("missing receiver")}
                var pointer *typedIRFmtPointerFrame
                if _,_,ok:=typedIRFmtPointerReceiver(sig.Recv().Type());ok{
                    source,yes:=typedIRFmtPointerSource(f.Decl,pkg)
                    if !yes{t.Fatal("pointer source")}
                    pointer,yes=typedIRFmtPointerFrameProof(p,f,source,pkg,q.familyBindings)
                    if !yes{t.Fatal("pointer frame")}
                }
                t.Logf("method=%s receiver=%v symbol=%v instance=%v entry=%v locals=%v blocks=%d values=%d places=%d",obj.FullName(),sig.Recv().Type(),f.Receiver,f.Instance,f.Entry,f.Locals,len(f.Blocks),len(f.Values),len(f.Places))
                ast.Inspect(f.Body,func(n ast.Node)bool{
                    if n==nil{return true}
                    if x,ok:=n.(ast.Expr);ok{t.Logf("source %T span=%+v type=%v",n,p.SpanNode(n),pkg.Info.TypeOf(x))}else{t.Logf("source %T span=%+v",n,p.SpanNode(n))}
                    return true
                })
                for _,b:=range f.Blocks[1:]{
                    for j,i:=range b.Instrs{t.Logf("b%d:%d op=%+v type=%v",b.ID,j,i,p.Types[i.Type].Go)}
                    t.Logf("b%d term=%+v",b.ID,b.Term)
                }
                for _,v:=range f.Values[1:]{t.Logf("value=%+v go=%v",v,p.Types[v.Type].Go)}
                for _,v:=range f.Places[1:]{t.Logf("place=%+v go=%v",v,p.Types[v.Type].Go)}
                c:=&typedIRFmtRecoveryControl{p:p,f:f,pkg:pkg,b:q.familyBindings,pointer:pointer,nextBlock:2,
                    entered:map[IRBlockID]bool{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},temporaryTargets:map[IRSymbolID]IRPlaceID{},locals:map[IRSymbolID]bool{}}
                for _,s:=range f.Locals{c.locals[s]=true}
                if !c.enter(1){t.Fatal("cannot enter")}
                for _,statement:=range f.Body.List{
                    passed:=c.stmt(statement)
                    t.Logf("control statement %T span=%+v passed=%t block=%d cursor=%d next=%d seen=%d/%d",statement,p.SpanNode(statement),passed,c.current,c.cursor,c.nextBlock,len(c.values),len(c.places))
                    if !passed{break}
                }
                t.Logf("full control=%t",typedIRFmtRecoveryControlProof(p,f,pkg,q.familyBindings,pointer))
            }
        })
    }
}
