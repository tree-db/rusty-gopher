package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// The control cell belongs to the original lexical invocation; a
// synthetic callback has the same captured Place, never its own code.
// Keep the existing return flag/result and private defer scope separate.
func(l *irASTLower) checkedRangeBranchPlan(n ast.Node,plan *typedIRRangeBranchPlan){
    if l.binding==nil||plan==nil||plan.Owner==nil||l.program.Function(plan.Owner.Symbol)!=plan.Owner||
        plan.Owner.InitOwner||plan.Owner.Instance!=l.fn.Instance||plan.Owner.Package!=l.fn.Package||
        !l.binding.rangeBranchCodeValid(plan)||l.binding.RangeBranchOwner(plan.Owner)!=plan{
        l.bad(n,"missing actual original range branch control owner")
    }
    if l.fn==plan.Owner{
        if l.rangeCallback{l.bad(n,"synthetic callback cannot own a range branch cell")}
    }else if !l.rangeCallback||l.binding.RangeBranchClosure(l.fn.Closure)!=plan||
        typedIRRangeBranchCount(l.fn.Captures,plan.Code)!=1{
        l.bad(n,"range branch crossed a different lexical function")
    }
}
func(l *irASTLower) checkedRangeBranchSite(n ast.Node,plan *typedIRRangeBranchPlan,site *typedIRRangeBranchSite){
    if site==nil||site.Plan!=plan||site.Statement==nil||site.Statement.Label==nil||
        site.Target==nil||site.Target.Label==nil||site.Label==nil||
        site.Code<=0||site.Code>int64(len(plan.sites))||plan.sites[site.Code-1]!=site||
        site.Tok!=site.Statement.Tok||(site.Tok!=token.BREAK&&site.Tok!=token.CONTINUE)||
        l.p.Info.Uses[site.Statement.Label]!=site.Label||l.p.Info.Defs[site.Target.Label]!=site.Label||
        site.closure==nil||site.closure.Instance!=l.fn.Instance||site.closure.Package!=l.p||
        site.closure.LexicalOwner!=plan.lexical||
        l.binding.Graph.Closure(site.closure.ID)!=site.closure||
        l.binding.RangeBranchClosure(site.closure.ID)!=plan||
        l.binding.RangeBranchStatement(site.closure.ID,site.Statement)!=site{
        l.bad(n,"different actual checked labeled range transfer")
    }
    if consumer:=site.consumer;consumer!=nil{
        if consumer==site.closure||consumer.Range==nil||consumer.Instance!=l.fn.Instance||
            consumer.Package!=l.p||consumer.LexicalOwner!=plan.lexical||
            l.binding.Graph.RangeClosure(l.fn.Instance,consumer.Range)!=consumer||
            l.binding.Graph.Closure(consumer.ID)!=consumer||
            l.binding.actualRangeReturnShell(consumer)==nil||
            l.binding.RangeBranchClosure(consumer.ID)!=plan||
            !l.binding.rangeBranchHasSite(consumer.ID,site,false)||
            l.binding.rangeBranchHasSite(consumer.ID,site,true){
            l.bad(n,"different actual enclosing synthetic branch consumer")
        }
    }
    switch target:=site.Target.Stmt.(type){
    case *ast.ForStmt:
    case *ast.RangeStmt:
        if callback:=l.binding.Graph.RangeClosure(l.fn.Instance,target);callback!=nil&&callback!=site.consumer{
            l.bad(n,"range transfer differs from the actual function-range label frame")
        }
    case *ast.SwitchStmt,*ast.TypeSwitchStmt:
        if site.Tok!=token.BREAK{l.bad(n,"range transfer to a labeled switch requires break")}
    default:l.bad(n,"range transfer target is not a checked labeled loop or switch")
    }
}

// A nonlocal branch does not perform the target jump while its source
// iterator is still executing. Signal the exact pending target, stop
// this yield callback normally and let the original producer return.
func(l *irASTLower) rangeBranchTransfer(x *ast.BranchStmt,site *typedIRRangeBranchSite){
    if l.binding==nil||site==nil||site.closure==nil||site.closure.ID!=l.fn.Closure||
        site.Statement!=x||l.binding.RangeBranchStatement(l.fn.Closure,x)!=site||
        !l.binding.rangeBranchHasSite(l.fn.Closure,site,false)||
        !l.binding.rangeBranchHasSite(l.fn.Closure,site,true){
        l.bad(x,"different actual range branch statement")
    }
    plan:=site.Plan
    l.checkedRangeBranchPlan(x,plan)
    l.checkedRangeBranchSite(x,plan,site)
    l.current()
    l.store(x,l.variablePlace(plan.Code,types.Typ[types.Int],x),
        l.constValue(x,types.Typ[types.Int],constant.MakeInt64(site.Code)))
    l.rangeReturnFalse(x)
}

// Consumption belongs to the exact original frame or a specific
// enclosing synthetic callback. A relay is never a target frame.
func(l *irASTLower) rangeBranchConsumes(site *typedIRRangeBranchSite)bool{
    if site.consumer==nil{return !l.rangeCallback&&l.fn==site.Plan.Owner}
    return l.rangeCallback&&l.fn.Closure==site.consumer.ID&&
        l.binding.actualRangeReturnShell(site.consumer)==l.fn&&
        l.binding.rangeBranchHasSite(l.fn.Closure,site,false)&&
        !l.binding.rangeBranchHasSite(l.fn.Closure,site,true)
}

func(l *irASTLower) rangeBranchTarget(x *ast.RangeStmt,site *typedIRRangeBranchSite)IRBlockID{
    if !l.rangeBranchConsumes(site){l.bad(x,"range branch target not in actual consuming frame")}
    if target,ok:=site.Target.Stmt.(*ast.RangeStmt);ok{
        if callback:=l.binding.Graph.RangeClosure(l.fn.Instance,target);callback!=nil&&
            (callback!=site.consumer||!l.rangeCallback||l.rangeLabels==nil||l.rangeLabels.self!=site.Label){
            l.bad(x,"range branch differs from actual enclosing Bool continuation")
        }
    }
    for i:=len(l.frames)-1;i>=0;i--{
        frame:=l.frames[i]
        if frame.label!=site.Label{continue}
        switch site.Target.Stmt.(type){
        case *ast.SwitchStmt,*ast.TypeSwitchStmt:
            // The label must be the frame's actual switch exit, not a
            // next/post edge or the adjacent expression-switch case.
            if frame.next!=0||site.Tok!=token.BREAK{
                l.bad(x,"range branch differs from actual enclosing switch exit")
            }
        }
        switch site.Tok{
        case token.BREAK:
            if frame.exit!=0{return frame.exit}
        case token.CONTINUE:
            if frame.next!=0{return frame.next}
        }
        break
    }
    l.bad(x,"range branch lacks actual enclosing loop or switch CFG target")
    return 0
}

// Called only after IRRangeFuncCall returns (including the real
// iterator's ordinary defers), and after the existing nonlocal-return
// check. Each actual route either consumes the code at its checked
// target frame or relays false to that frame's ancestor. Consumption
// clears the cell before the existing stop/keep, exit or next/post edge,
// preserving loop identity and the actual producer continuation.
func(l *irASTLower) rangeBranchAfter(x *ast.RangeStmt,c *typedIRClosure){
    if l.binding==nil||c==nil{l.bad(x,"missing actual child range branch callback")}
    plan:=l.binding.RangeBranchClosure(c.ID)
    routes:=l.binding.RangeBranchRoutes(c.ID)
    if plan==nil{
        if len(routes)!=0{l.bad(x,"range branch routes lack checked owner")}
        return
    }
    l.checkedRangeBranchPlan(x,plan)
    // A capture-only child can have no outgoing transfers, but must
    // still use the exact parent/child frame relation. Its zero check
    // below verifies that it returned with no pending branch code.
    if c.Range!=x||c.Parent!=l.fn.Closure||
        l.binding.Graph.Closure(c.ID)!=c||l.binding.Graph.RangeClosure(l.fn.Instance,x)!=c||
        l.binding.actualRangeReturnShell(c)==nil{
        l.bad(x,"range branch dispatch differs from actual child callback")
    }
    place:=l.variablePlace(plan.Code,types.Typ[types.Int],x)
    code:=l.load(x,place)
    zero:=l.constValue(x,types.Typ[types.Int],constant.MakeInt64(0))
    empty:=l.emit(x,IRInstr{Op:IRBinary,Token:token.EQL,Inputs:[]IRValueID{code,zero}},types.Typ[types.Bool])[0]
    dispatch,next:=l.block(),l.block()
    l.branch(x,empty,next,dispatch)
    l.cur=dispatch
    seen:=map[int64]bool{}
    for _,site:=range routes{
        l.checkedRangeBranchSite(x,plan,site)
        if !l.binding.rangeBranchHasSite(c.ID,site,false)||
            !l.binding.rangeBranchHasSite(c.ID,site,true)||seen[site.Code]{
            l.bad(x,"different actual outgoing child range branch route")
        }
        seen[site.Code]=true
        targetCode:=l.constValue(x,types.Typ[types.Int],constant.MakeInt64(site.Code))
        match:=l.emit(x,IRInstr{Op:IRBinary,Token:token.EQL,Inputs:[]IRValueID{code,targetCode}},types.Typ[types.Bool])[0]
        hit,check:=l.block(),l.block()
        l.branch(x,match,hit,check)
        l.cur=hit
        if l.rangeBranchConsumes(site){
            target:=l.rangeBranchTarget(x,site)
            // Reset only at the exact target, before another iteration
            // can execute or the actual enclosing yield returns.
            l.store(x,place,zero)
            l.jump(x,target)
        }else{
            if !l.rangeCallback||!l.binding.rangeBranchHasSite(l.fn.Closure,site,false)||
                !l.binding.rangeBranchHasSite(l.fn.Closure,site,true){
                l.bad(x,"range branch has no actual relay through this callback")
            }
            l.rangeReturnFalse(x)
        }
        l.cur=check
    }
    // All possible positive codes through this physical child are in
    // its checked route list; the private cell has no other writers.
    // An unrecognized internal value cannot be a normal Go continuation.
    l.term(x,IRTerminator{Kind:IRUnreachable})
    l.cur=next
}
