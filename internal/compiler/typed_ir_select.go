package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
)

type irSelectCase struct{
    clause *ast.CommClause
    channel,value IRValueID
    channelType types.Type
    element types.Type
    recv *ast.UnaryExpr
    assign *ast.AssignStmt
    target IRBlockID
}

// Stage all channel operands and send values in source order, but not
// the receive assignment destinations. Readiness is sampled only after
// this complete evaluation phase. Communication happens in the chosen
// case before any receive LHS evaluation or body execution.
func(l *irASTLower) selectStmt(x *ast.SelectStmt,label *types.Label){
    done:=l.block()
    var cases []irSelectCase
    var fallback *ast.CommClause
    for _,statement:=range x.Body.List{
        c,ok:=statement.(*ast.CommClause)
        if !ok{l.bad(statement,"select requires a checked communication clause")}
        if c.Comm==nil{
            if fallback!=nil{l.bad(c,"select has multiple defaults")}
            fallback=c
            continue
        }
        row:=irSelectCase{clause:c,target:l.block()}
        var operand ast.Expr
        var sent ast.Expr
        switch comm:=c.Comm.(type){
        case *ast.SendStmt:
            operand,sent=comm.Chan,comm.Value
        case *ast.ExprStmt:
            row.recv,_=ast.Unparen(comm.X).(*ast.UnaryExpr)
        case *ast.AssignStmt:
            if (comm.Tok!=token.DEFINE&&comm.Tok!=token.ASSIGN)||len(comm.Rhs)!=1||
                (len(comm.Lhs)!=1&&len(comm.Lhs)!=2){l.bad(comm,"invalid checked receive assignment in select")}
            row.recv,_=ast.Unparen(comm.Rhs[0]).(*ast.UnaryExpr)
            row.assign=comm
        default:l.bad(c,"unsupported checked select communication")
        }
        if sent==nil{
            if row.recv==nil||row.recv.Op!=token.ARROW{l.bad(c,"select receive requires the checked receive expression")}
            operand=row.recv.X
        }
        row.channel=l.single(operand)
        row.channelType=l.valueTypes[row.channel]
        ch,ok:=row.channelType.Underlying().(*types.Chan)
        if !ok||sent!=nil&&ch.Dir()==types.RecvOnly||sent==nil&&ch.Dir()==types.SendOnly{
            l.bad(c,"invalid checked select channel direction")
        }
        row.element=ch.Elem()
        if sent!=nil{row.value=l.coerce(sent,l.contextualValue(sent,row.element),row.element)}
        cases=append(cases,row)
    }
    if typedIRHasGoSource(l.program)&&(len(cases)!=0||fallback==nil){
        l.concurrentSelect(x,label,done,cases,fallback)
        return
    }
    // A default-only select is just its checked body, no channel
    // runtime dependency. An empty select has no possible operation.
    if len(cases)==0{
        if fallback!=nil{
            l.withFrame(irLowerFrame{label:label,exit:done},func(){l.stmts(fallback.Body)})
            l.jump(x,done)
        }else{
            l.emit(x,IRInstr{Op:IRSelectDeadlock})
            l.term(x,IRTerminator{Kind:IRUnreachable})
        }
        l.cur=done
        return
    }
    var ready []IRValueID
    for _,row:=range cases{
        kind:=0
        if row.value!=0{kind=1}
        ready=append(ready,l.emit(row.clause,IRInstr{Op:IRSelectReady,Inputs:[]IRValueID{row.channel},
            Type:l.typeID(row.channelType,row.clause),Index:kind},types.Typ[types.Bool])[0])
    }
    chosen:=l.emit(x,IRInstr{Op:IRSelectChoose,Inputs:ready},types.Typ[types.Int])[0]
    for i,row:=range cases{
        next:=l.block()
        index:=l.constValue(row.clause,types.Typ[types.Int],constant.MakeInt64(int64(i)))
        eq:=l.emit(row.clause,IRInstr{Op:IRBinary,Token:token.EQL,Inputs:[]IRValueID{chosen,index}},types.Typ[types.Bool])[0]
        l.branch(row.clause,eq,row.target,next)
        l.cur=next
    }
    if fallback!=nil{
        l.withFrame(irLowerFrame{label:label,exit:done},func(){l.stmts(fallback.Body)})
        l.jump(x,done)
    }else{
        l.emit(x,IRInstr{Op:IRSelectDeadlock})
        l.term(x,IRTerminator{Kind:IRUnreachable})
    }
    for _,row:=range cases{
        l.cur=row.target
        tid:=l.typeID(row.channelType,row.clause)
        if row.value!=0{
            l.emit(row.clause,IRInstr{Op:IRChanSend,Type:tid,Inputs:[]IRValueID{row.channel,row.value}})
        }else{
            ins:=IRInstr{Op:IRChanRecv,Type:tid,Inputs:[]IRValueID{row.channel}}
            if row.assign==nil{
                l.emit(row.recv,ins)
            }else{
                var values []IRValueID
                if len(row.assign.Lhs)==2{
                    value,status:=l.commaOKTypes(row.recv,row.element)
                    values=l.emit(row.recv,ins,value,status)
                }else{values=l.emit(row.recv,ins,row.element)}
                l.assignSampled(row.assign,values)
            }
        }
        l.withFrame(irLowerFrame{label:label,exit:done},func(){l.stmts(row.clause.Body)})
        l.jump(row.clause,done)
    }
    l.cur=done
}

func verifyTypedIRSelectInstruction(p *IRProgram,f *IRFunction,i IRInstr)error{
    bad:=func()error{return fmt.Errorf("invalid checked ordinary select operation")}
    if len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Instance!=0||i.Closure!=0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil{return bad()}
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types){return nil}
        return p.Types[id].Go
    }
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(f.Values){return nil}
        return typ(f.Values[id].Type)
    }
    switch i.Op{
    case IRSelectReady:
        t:=typ(i.Type)
        if t==nil||len(i.Inputs)!=1||len(i.Results)!=1||(i.Index!=0&&i.Index!=1)||
            !types.Identical(t,valueType(i.Inputs[0]))||
            !types.Identical(valueType(i.Results[0]),types.Typ[types.Bool]){return bad()}
        q,ok:=t.Underlying().(*types.Chan)
        if !ok||i.Index==0&&q.Dir()==types.SendOnly||i.Index==1&&q.Dir()==types.RecvOnly{return bad()}
    case IRSelectChoose:
        if len(i.Inputs)==0||len(i.Results)!=1||i.Index!=0||
            !types.Identical(typ(i.Type),types.Typ[types.Int])||
            !types.Identical(valueType(i.Results[0]),types.Typ[types.Int]){return bad()}
        for _,v:=range i.Inputs{if !types.Identical(valueType(v),types.Typ[types.Bool]){return bad()}}
    case IRSelectDeadlock:
        if len(i.Inputs)!=0||len(i.Results)!=0||i.Type!=0||i.Index!=0{return bad()}
    default:return bad()
    }
    return nil
}

// The readiness probes are not a multiple-channel reservation. The first
// select scope is intentionally a complete generated command without any
// opaque startup/call owner or another Go source thread. The concurrent
// invocation implementation must fence simultaneous use until it provides
// an atomic selection/transfer registration protocol.
func typedIRSelectScope(p *IRProgram)bool{
    if !typedIRChannelOrdinaryOwnership(p)||len(p.Packages)<2||p.Entry==0||p.Function(p.Entry)==nil||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil{return false}
    owners:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||owners[pkg.Source.Type]{return false}
        owners[pkg.Source.Type]=true
    }
    for _,pkg:=range p.Packages[1:]{for _,imp:=range pkg.Source.Type.Imports(){if !owners[imp]{return false}}}
    for _,fn:=range p.Functions{
        if fn==nil||len(fn.Blocks)==0||fn.ManualAdapter!=0||fn.localResource!=nil{return false}
    }
    return !typedIRHasGoSource(p)
}

// Missing physical source is not an authority for sole-thread probing.
func typedIRHasGoSource(p *IRProgram)bool{
    if len(p.Files)<2{return true}
    for _,file:=range p.Files[1:]{
        if file.AST==nil{return true}
        spawn:=false
        ast.Inspect(file.AST,func(n ast.Node)bool{
            if _,ok:=n.(*ast.GoStmt);ok{spawn=true;return false}
            return !spawn
        })
        if spawn{return true}
    }
    return false

}

func(e irRustEmitter) memorySelect(i IRInstr)(string,bool,error){
    if !typedIRSelectScope(e.p){return "",true,fmt.Errorf("typed select requires the complete sole-source-thread ordinary generated ownership profile")}
    if err:=verifyTypedIRSelectInstruction(e.p,e.fn,i);err!=nil{return "",true,err}
    switch i.Op{
    case IRSelectReady:
        if _,err:=e.checkedChannelRepresentation(i.Type);err!=nil{return "",true,err}
        method:="select_ready_recv"
        if i.Index==1{method="select_ready_send"}
        return e.value(i.Results[0])+" = ("+e.value(i.Inputs[0])+")."+method+"();\n",true,nil
    case IRSelectChoose:
        var values []string
        for _,v:=range i.Inputs{values=append(values,e.value(v))}
        return e.value(i.Results[0])+" = crate::go_channel::select_ready_case(&["+strings.Join(values,", ")+"]);\n",true,nil
    case IRSelectDeadlock:
        // The only possible source goroutine cannot proceed. Match the
        // Go fatal status and first diagnostic line, not a Go stack.
        return "crate::typed_ir_runtime::write_bytes(b\"fatal error: all goroutines are asleep - deadlock!\\n\\n\");\nstd::process::exit(2);\n",true,nil
    }
    return "",true,fmt.Errorf("unsupported checked select operation")
}
