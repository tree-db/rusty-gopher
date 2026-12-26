package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
    "slices"
)

// Every case operand has already been evaluated in source order. One
// operation commits exactly one communication; selected receive destinations
// are evaluated later in the selected CFG body, not in the broker.
func(l *irASTLower) concurrentSelect(x *ast.SelectStmt,label *types.Label,done IRBlockID,cases []irSelectCase,fallback *ast.CommClause){
    ins:=IRInstr{Op:IRSelectCommit,SelectDefault:fallback!=nil}
    ts:=[]types.Type{types.Typ[types.Int]}
    for _,row:=range cases{
        ins.SelectCases=append(ins.SelectCases,IRSelectionCase{Channel:row.channel,ChannelType:l.typeID(row.channelType,row.clause),Send:row.value})
        ins.Inputs=append(ins.Inputs,row.channel)
        if row.value!=0{ins.Inputs=append(ins.Inputs,row.value);continue}
        value,status:=row.element,types.Type(types.Typ[types.Bool])
        if row.assign!=nil&&len(row.assign.Lhs)==2{value,status=l.commaOKTypes(row.recv,row.element)}
        ts=append(ts,value,status)
    }
    values:=l.emit(x,ins,ts...)
    for i,row:=range cases{
        next:=l.block()
        index:=l.constValue(row.clause,types.Typ[types.Int],constant.MakeInt64(int64(i)))
        eq:=l.emit(row.clause,IRInstr{Op:IRBinary,Token:token.EQL,Inputs:[]IRValueID{values[0],index}},types.Typ[types.Bool])[0]
        l.branch(row.clause,eq,row.target,next)
        l.cur=next
    }
    if fallback!=nil{
        l.withFrame(irLowerFrame{label:label,exit:done},func(){l.stmts(fallback.Body)})
        l.jump(x,done)
    }else{l.term(x,IRTerminator{Kind:IRUnreachable})}
    cursor:=1
    for _,row:=range cases{
        l.cur=row.target
        if row.value==0{
            if row.assign!=nil{l.assignSampled(row.assign,values[cursor:cursor+len(row.assign.Lhs)])}
            cursor+=2
        }
        l.withFrame(irLowerFrame{label:label,exit:done},func(){l.stmts(row.clause.Body)})
        l.jump(row.clause,done)
    }
    l.cur=done
}

func verifyTypedIRSelectCommit(p *IRProgram,f *IRFunction,i IRInstr)error{
    return verifyTypedIRSelectCommitMode(p,f,i,false)
}

// Local checked IR may contain a provisional direct empty-interface channel
// row. This does not authorize a Send carrier; actual emission and the
// worker graph must consume the same complete entered shared plan.
func verifyTypedIRSelectCommitCandidate(p *IRProgram,f *IRFunction,i IRInstr)error{
    return verifyTypedIRSelectCommitMode(p,f,i,true)
}

func verifyTypedIRSelectCommitMode(p *IRProgram,f *IRFunction,i IRInstr,provisional bool)error{
    bad:=func()error{return fmt.Errorf("invalid checked concurrent select communication")}
    if p==nil||f==nil||i.Op!=IRSelectCommit||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Instance!=0||i.Closure!=0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0||
        len(i.Results)==0{return bad()}
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
    val:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};return typ(f.Values[id].Type)}
    if val(i.Results[0])==nil||!types.Identical(val(i.Results[0]),types.Typ[types.Int])||
       len(i.Results)==1&&(typ(i.Type)==nil||!types.Identical(typ(i.Type),types.Typ[types.Int]))||
       len(i.Results)>1&&i.Type!=0{return bad()}
    at,rt:=0,1
    for _,row:=range i.SelectCases{
        ct:=typ(row.ChannelType)
        if ct==nil||at>=len(i.Inputs)||i.Inputs[at]!=row.Channel||val(row.Channel)==nil||!types.Identical(ct,val(row.Channel)){return bad()}
        ch,ok:=ct.Underlying().(*types.Chan)
        if !ok||(!typedIRThreadValue(ct,map[types.Type]bool{})&&!(provisional&&typedIRSharedEmptyInterface(ch.Elem()))){return fmt.Errorf("concurrent select requires Send-compatible checked channel elements")}
        at++
        if row.Send!=0{
            if ch.Dir()==types.RecvOnly||at>=len(i.Inputs)||i.Inputs[at]!=row.Send||val(row.Send)==nil||!types.Identical(val(row.Send),ch.Elem()){return bad()}
            at++
        }else{
            if ch.Dir()==types.SendOnly||rt+1>=len(i.Results)||val(i.Results[rt])==nil||!types.Identical(val(i.Results[rt]),ch.Elem()){return bad()}
            b:=val(i.Results[rt+1]);if b==nil{return bad()}
            basic,ok:=b.Underlying().(*types.Basic)
            if !ok||basic.Kind()!=types.Bool{return bad()}
            rt+=2
        }
    }
    if at!=len(i.Inputs)||rt!=len(i.Results)||!verifyTypedIRSelectSource(p,f,i){return bad()}
    return nil
}

// The immutable binding contains the exact checked broker row and its
// produced values. It is private to this one prepared shared plan.
type typedIRSharedSelectBinding struct{
    span IRSpan
    typ IRTypeID
    fallback bool
    inputs,results []IRValueID
    cases []IRSelectionCase
}

func(s *typedIRSharedPointerPlan) bindSelectSite(f *IRFunction,i IRInstr)bool{
    if s==nil||s.program==nil||!s.emptyInterface||f==nil||s.program.Function(f.Symbol)!=f||
        len(i.SelectCases)==0||verifyTypedIRSelectCommitCandidate(s.program,f,i)!=nil{return false}
    // No general mixed-row authority is granted: every communication
    // independently carries a direct checked empty-interface channel.
    for _,row:=range i.SelectCases{
        if row.ChannelType==0||int(row.ChannelType)>=len(s.program.Types)||!s.values[row.ChannelType]{return false}
        t:=s.program.Types[row.ChannelType].Go
        if t==nil{return false}
        ch,ok:=t.Underlying().(*types.Chan)
        if !ok||!typedIRSharedEmptyInterface(ch.Elem())||!s.permits(t,true){return false}
    }
    key:=typedIRSharedInterfaceSite{owner:f,result:i.Results[0]}
    if _,ok:=s.selectSites[key];ok{return false}
    s.selectSites[key]=typedIRSharedSelectBinding{
        span:i.Span,typ:i.Type,fallback:i.SelectDefault,
        inputs:slices.Clone(i.Inputs),results:slices.Clone(i.Results),cases:slices.Clone(i.SelectCases),
    }
    return true
}

func(s *typedIRSharedPointerPlan) verifySelectSite(p *IRProgram,f *IRFunction,i IRInstr)error{
    if s==nil{return verifyTypedIRSelectCommit(p,f,i)}
    bad:=fmt.Errorf("concurrent select requires an exact finite shared empty-interface carrier binding")
    if s.program!=p||!s.emptyInterface||p==nil||f==nil||p.Function(f.Symbol)!=f||len(i.Results)==0{return bad}
    key:=typedIRSharedInterfaceSite{owner:f,result:i.Results[0]}
    b,ok:=s.selectSites[key]
    if !ok||b.span!=i.Span||b.typ!=i.Type||b.fallback!=i.SelectDefault||
        !slices.Equal(b.inputs,i.Inputs)||!slices.Equal(b.results,i.Results)||!slices.Equal(b.cases,i.SelectCases){return bad}
    return verifyTypedIRSelectCommitCandidate(p,f,i)
}

// Rejoin the exact physical checked SelectStmt in this lexical owner,
// with a one-to-one source-order correspondence and operand provenance.
func verifyTypedIRSelectSource(p *IRProgram,f *IRFunction,i IRInstr)bool{
    if f==nil||f.Body==nil||i.Span.File==0{return false}
    var selected *ast.SelectStmt
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,nested:=n.(*ast.FuncLit);nested{return false}
        if x,ok:=n.(*ast.SelectStmt);ok&&p.SpanNode(x)==i.Span{selected=x;count++}
        return true
    })
    if count!=1{return false}
    within:=func(id IRValueID,n ast.Expr)bool{
        if n==nil||id==0||int(id)>=len(f.Values){return false}
        source,sampled:=p.SpanNode(n),f.Values[id].Span
        return source.File!=0&&source.File==sampled.File&&source.Start<=sampled.Start&&sampled.End<=source.End&&sampled.Start<sampled.End
    }
    k,defaults:=0,0
    for _,stmt:=range selected.Body.List{
        clause,ok:=stmt.(*ast.CommClause);if !ok{return false}
        if clause.Comm==nil{defaults++;continue}
        if k>=len(i.SelectCases){return false}
        row:=i.SelectCases[k];k++
        var channel,send ast.Expr
        var received *ast.UnaryExpr
        switch comm:=clause.Comm.(type){
        case *ast.SendStmt:channel,send=comm.Chan,comm.Value
        case *ast.ExprStmt:received,_=ast.Unparen(comm.X).(*ast.UnaryExpr)
        case *ast.AssignStmt:
            if len(comm.Rhs)!=1||len(comm.Lhs)<1||len(comm.Lhs)>2||
                (comm.Tok!=token.DEFINE&&comm.Tok!=token.ASSIGN){return false}
            received,_=ast.Unparen(comm.Rhs[0]).(*ast.UnaryExpr)
        default:return false
        }
        if send!=nil{
            if row.Send==0||!within(row.Send,send){return false}
        }else{
            if received==nil||received.Op!=token.ARROW||row.Send!=0{return false}
            channel=received.X
        }
        if !within(row.Channel,channel){return false}
    }
    return k==len(i.SelectCases)&&defaults<=1&&(defaults==1)==i.SelectDefault
}

// The mixed-source broker requires complete generated command ownership,
// without hidden native workers or independently manual resource effects.
func typedIRConcurrentSelectScope(p *IRProgram)bool{
    return typedIRConcurrentSelectScopeWithRuntime(p,nil)
}
func typedIRConcurrentSelectScopeWithRuntime(p *IRProgram,scheduler *typedIRRuntimeTargetProvider)bool{
    if !typedIRChannelOrdinaryOwnership(p)||len(p.Packages)<2||p.Entry==0||p.Function(p.Entry)==nil||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||len(p.Files)<2||!typedIRHasGoSource(p){return false}
    for _,file:=range p.Files[1:]{if file.AST==nil{return false}}
    owners:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||owners[pkg.Source.Type]{return false}
        owners[pkg.Source.Type]=true
    }
    for _,pkg:=range p.Packages[1:]{for _,imp:=range pkg.Source.Type.Imports(){
        if !owners[imp]&&(scheduler==nil||!scheduler.ownsConcurrencyLeaf(p,pkg.Source.Type,imp)){return false}
    }}
    for _,fn:=range p.Functions{if fn==nil||len(fn.Blocks)==0||fn.ManualAdapter!=0||fn.localResource!=nil{return false}}
    return true
}

func(e irRustEmitter) memorySelectCommit(i IRInstr)(string,bool,error){
    if !typedIRConcurrentSelectScopeWithRuntime(e.p,e.concurrencyRuntimeLeaf()){return "",true,fmt.Errorf("concurrent select requires complete ordinary generated command ownership")}
    if err:=e.sharedPointers.verifySelectSite(e.p,e.fn,i);err!=nil{return "",true,err}
    // A chosen closed-send is an unrecovered Go process panic, not a
    // worker-local Rust panic. Until the real unwind owner is available,
    // conservatively exclude any actual selected defer/recover.
    for _,fn:=range e.p.Functions{
        if fn.RangeDeferOwner!=0{return "",true,fmt.Errorf("concurrent select with actual defer or recover requires the unwind owner")}
        for _,block:=range fn.Blocks{for _,op:=range block.Instrs{
            if op.Op==IRDefer||(op.Symbol!=0&&int(op.Symbol)<len(e.p.Symbols)&&e.p.Symbols[op.Symbol].Object==types.Universe.Lookup("recover")){
                return "",true,fmt.Errorf("concurrent select with actual defer or recover requires the unwind owner")
            }
        }}
    }
    var b strings.Builder
    line:=func(f string,a ...any){fmt.Fprintf(&b,f+"\n",a...)}
    line("{")
    var ready []string
    type rowInfo struct{ch,send,slot,value,status,zero string}
    var rows []rowInfo
    r:=1
    for k,row:=range i.SelectCases{
        q,err:=e.checkedChannelRepresentation(row.ChannelType);if err!=nil{return "",true,err}
        _=q
        info:=rowInfo{ch:"("+e.value(row.Channel)+")"}
        if row.Send!=0{
            info.send=fmt.Sprintf("__rg_send_%d",k)
            line("let mut %s = Some((%s).clone());",info.send,e.value(row.Send))
            ready=append(ready,info.ch+".ready_send(&__rg_guard)")
        }else{
            info.slot=fmt.Sprintf("__rg_slot_%d",k)
            if !i.SelectDefault{line("let %s = crate::go_channel::ReceiveSlot::new();",info.slot)}
            info.value,info.status=e.value(i.Results[r]),e.value(i.Results[r+1]);r+=2
            shape,_:=e.memoryShape(row.ChannelType)
            info.zero,err=e.zero(shape.Elem);if err!=nil{return "",true,err}
            ready=append(ready,info.ch+".ready_recv(&__rg_guard)")
        }
        rows=append(rows,info)
    }
    if !i.SelectDefault{line("let __rg_ticket = crate::go_channel::SelectTicket::new();")}
    line("let __rg_guard = crate::go_channel::select_lock();")
    line("let __rg_choice = crate::go_channel::select_ready_case(&[%s]);",strings.Join(ready,", "))
    recv:=func(row rowInfo,expr string){
        line("match %s {",expr)
        line("crate::go_channel::ReceiveResult::Value(value) => { %s = value; %s = true; },",row.value,row.status)
        line("crate::go_channel::ReceiveResult::Closed => { %s = %s; %s = false; },",row.value,row.zero,row.status)
        line("crate::go_channel::ReceiveResult::NotReady => panic!(\"selected receive not ready\"),")
        line("}")
    }
    line("match __rg_choice {")
    for k,row:=range rows{
        line("%d => {",k)
        if row.send!=""{
            line("let __rg_result = %s.commit_send(&__rg_guard,%s.take().expect(\"sampled send\"));",row.ch,row.send)
            line("drop(__rg_guard);")
            line("match __rg_result { crate::go_channel::SendResult::Sent => {}, crate::go_channel::SendResult::Closed(value) => { drop(value); crate::typed_ir_runtime::write_bytes(b\"panic: send on closed channel\\n\"); std::process::exit(2); }, crate::go_channel::SendResult::NotReady(value) => { drop(value); panic!(\"selected send not ready\"); } }")
        }else{
            line("let __rg_result = %s.commit_recv(&__rg_guard);",row.ch)
            line("drop(__rg_guard);")
            recv(row,"__rg_result")
        }
        line("%s = __rg_choice;",e.value(i.Results[0]))
        line("},")
    }
    line("_ => {")
    if i.SelectDefault{
        line("drop(__rg_guard);")
        line("%s = -1;",e.value(i.Results[0]))
    }else{
        line("let mut __rg_failed = false;")
        for k,row:=range rows{
            if row.send!=""{
                line("if !%s.is_nil() { if let Err(value) = %s.register_send(&__rg_guard,&__rg_ticket,%d,%s.take().expect(\"sampled send\")) { %s = Some(value); __rg_failed = true; } }",row.ch,row.ch,k,row.send,row.send)
            }else{
                line("if !%s.is_nil() && !%s.register_recv(&__rg_guard,&__rg_ticket,%d,&%s) { __rg_failed = true; }",row.ch,row.ch,k,row.slot)
            }
        }
        line("if __rg_failed {")
        for k,row:=range rows{line("let __rg_cleanup_%d = %s.cancel(&__rg_guard,&__rg_ticket);",k,row.ch)}
        line("drop(__rg_guard);")
        for k:=range rows{line("drop(__rg_cleanup_%d);",k)}
        line("panic!(\"invalid select registration\");")
        line("}")
        line("drop(__rg_guard);")
        line("let __rg_choice = __rg_ticket.wait();")
        line("let __rg_guard = crate::go_channel::select_lock();")
        for k,row:=range rows{line("let __rg_cleanup_%d = %s.cancel(&__rg_guard,&__rg_ticket);",k,row.ch)}
        line("drop(__rg_guard);")
        for k:=range rows{line("drop(__rg_cleanup_%d);",k)}
        line("if __rg_choice.closed_send { crate::typed_ir_runtime::write_bytes(b\"panic: send on closed channel\\n\"); std::process::exit(2); }")
        line("match __rg_choice.index {")
        for k,row:=range rows{
            line("%d => {",k)
            if row.send==""{recv(row,row.slot+".take()")}
            line("},")
        }
        line("_ => panic!(\"invalid selected communication\"),")
        line("}")
        line("%s = __rg_choice.index as i64;",e.value(i.Results[0]))
    }
    line("}")
    line("}")
    line("}")
    return b.String(),true,nil
}
