package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// A narrowly checked ordinary integer expression evaluation region.
// The source checker selects only checked constants, ordinary local
// integer values, exact integer operators and integer conversions.
// The actual IR check consumes the original evaluated instruction
// sequence in Go order; it never emits arithmetic, reparses source,
// or grants an owner/storage/concurrency policy.
type typedIRCheckedPureIntegerExpressionSource struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    info *types.Info
    expression ast.Expr
}

func typedIRCheckedPureIntegerExpressionFor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,expr ast.Expr)*typedIRCheckedPureIntegerExpressionSource{
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||expr==nil||f.Decl==nil||f.Body!=f.Decl.Body||
        f.InitOwner||f.Closure!=0||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return nil}
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{return nil}
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{if n==expr{count++};return true})
    span:=p.SpanNode(expr)
    if count!=1||span.File==0||span.End<=span.Start{return nil}
    proof:=&typedIRCheckedPureIntegerExpressionSource{p,b,f,caller.Package.Info,expr}
    if !proof.checkedExpression(expr){return nil}
    return proof
}

func typedIRPureIntegerType(t types.Type)bool{
    if t==nil{return false}
    basic,ok:=t.Underlying().(*types.Basic)
    return ok&&basic.Info()&types.IsInteger!=0
}
func(s *typedIRCheckedPureIntegerExpressionSource) checkedActualType(t types.Type)types.Type{
    if s==nil||s.bindings==nil||s.bindings.Graph==nil||s.frame==nil||t==nil{return nil}
    actual,e:=s.bindings.Graph.ActualType(s.frame.Instance,t)
    if e!=nil{return nil}
    return actual
}
func(s *typedIRCheckedPureIntegerExpressionSource) actualType(t types.Type)types.Type{
    actual:=s.checkedActualType(t)
    if !typedIRPureIntegerType(actual){return nil}
    return actual
}
func(s *typedIRCheckedPureIntegerExpressionSource) expressionType(n ast.Expr)types.Type{
    if s==nil||s.info==nil||n==nil{return nil}
    return s.actualType(s.info.TypeOf(ast.Unparen(n)))
}
func(s *typedIRCheckedPureIntegerExpressionSource) irType(id IRTypeID)types.Type{
    if s==nil||s.program==nil||id==0||int(id)>=len(s.program.Types)||s.program.Types[id].ID!=id{return nil}
    return s.program.Types[id].Go
}
func(s *typedIRCheckedPureIntegerExpressionSource) localSlot(id *ast.Ident,t types.Type)IRSymbolID{
    if s==nil||id==nil||t==nil{return 0}
    obj,ok:=s.info.Uses[id].(*types.Var)
    if !ok||obj==nil||!types.Identical(s.checkedActualType(obj.Type()),t){return 0}
    slot:=s.bindings.locals[s.frame.Instance][obj]
    if slot==0||int(slot)>=len(s.program.Symbols){return 0}
    row:=s.program.Symbols[slot]
    if row.ID!=slot||row.Global||row.External||row.Object!=obj||!types.Identical(s.irType(row.Type),t){return 0}
    locals:=0
    for _,id:=range s.frame.Locals{if id==slot{locals++}}
    if locals!=1||s.frame.Receiver==slot{return 0}
    // A named result or a captured cell can be this frame's
    // original checked local slot (and the ordinary lowerer records
    // it in Locals). Its value is still loaded at the exact actual
    // source evaluation point. Outer captures, formals and receivers
    // are not this selected local custody.
    for _,group:=range [][]IRSymbolID{s.frame.Params,s.frame.Captures}{
        for _,id:=range group{if id==slot{return 0}}
    }
    return slot
}
func typedIRPureIntegerUnary(op token.Token)bool{
    switch op{case token.ADD,token.SUB,token.XOR:return true}
    return false
}
func typedIRPureIntegerBinary(op token.Token)bool{
    switch op{
    case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,
        token.AND,token.OR,token.XOR,token.AND_NOT,token.SHL,token.SHR:return true
    }
    return false
}
// A read-only observation of one actual ordinary local slice header.
// The slice type and the builtin identity are both checked. This is
// not an admission for arbitrary noninteger expressions, a source
// spelling match, a field/indirect load, or a runtime function call.
type typedIRCheckedLocalSliceHeaderObservation struct{
    call *ast.CallExpr
    arg *ast.Ident
    header types.Type
    slot IRSymbolID
    builtin *types.Builtin
    op IROp
}
func(s *typedIRCheckedPureIntegerExpressionSource) sliceObservation(call *ast.CallExpr,t types.Type)*typedIRCheckedLocalSliceHeaderObservation{
    if s==nil||call==nil||len(call.Args)!=1||call.Ellipsis.IsValid()||!types.Identical(t,types.Typ[types.Int]){return nil}
    fun,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok{return nil}
    builtin,ok:=s.info.Uses[fun].(*types.Builtin)
    if !ok||builtin==nil{return nil}
    var op IROp
    if builtin==types.Universe.Lookup("len"){op=IRLen
    }else if builtin==types.Universe.Lookup("cap"){op=IRCap
    }else{return nil}
    arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    if !ok{return nil}
    header:=s.checkedActualType(s.info.TypeOf(arg))
    if header==nil{return nil}
    if _,ok:=header.Underlying().(*types.Slice);!ok{return nil}
    slot:=s.localSlot(arg,header)
    if slot==0{return nil}
    return &typedIRCheckedLocalSliceHeaderObservation{call,arg,header,slot,builtin,op}
}

// Nonconstant zero divisors are not yet a supported evaluated index
// region: the ordinary Rust arithmetic carrier cannot establish the
// Go-language failure/defer behavior here. Checked whole expressions
// that Go already folded to an integer constant remain unchanged.
func(s *typedIRCheckedPureIntegerExpressionSource) checkedBinary(x *ast.BinaryExpr)bool{
    if s==nil||x==nil||!typedIRPureIntegerBinary(x.Op){return false}
    if x.Op!=token.QUO&&x.Op!=token.REM{return true}
    rhs:=ast.Unparen(x.Y)
    tv,ok:=s.info.Types[rhs]
    return ok&&tv.Value!=nil&&tv.Value.Kind()==constant.Int&&constant.Sign(tv.Value)!=0
}

func(s *typedIRCheckedPureIntegerExpressionSource) checkedExpression(n ast.Expr)bool{
    if s==nil||n==nil{return false}
    n=ast.Unparen(n)
    tv,known:=s.info.Types[n]
    t:=s.expressionType(n)
    if !known||tv.IsType()||t==nil{return false}
    if tv.Value!=nil{return tv.Value.Kind()==constant.Int}
    switch x:=n.(type){
    case *ast.Ident:return s.localSlot(x,t)!=0
    case *ast.UnaryExpr:return typedIRPureIntegerUnary(x.Op)&&s.checkedExpression(x.X)
    case *ast.BinaryExpr:return s.checkedBinary(x)&&s.checkedExpression(x.X)&&s.checkedExpression(x.Y)
    case *ast.CallExpr:
        // A checked type conversion is not a runtime invocation.
        target,ok:=s.info.Types[x.Fun]
        if ok&&target.IsType(){
            return len(x.Args)==1&&!x.Ellipsis.IsValid()&&
                types.Identical(s.actualType(target.Type),t)&&s.checkedExpression(x.Args[0])&&
                types.ConvertibleTo(s.expressionType(x.Args[0]),t)
        }
        return s.sliceObservation(x,t)!=nil
    }
    return false
}

type typedIRPureIntegerRegionValue struct{
    value IRValueID
    typ types.Type
}

// Rejoin the exact actual evaluated region, not just the last index
// SSA value. The result has one use at the selected actual Place.Index.
// Internal results each have one checked use and one actual producer.
// An actual mismatch is a proof invariant failure, not an unsupported
// source diagnosis. This is a source/SSA evaluation proof, not a
// general arithmetic totality or runtime failure-handling claim.
func(s *typedIRCheckedPureIntegerExpressionSource) matchesActualRegion(block IRBlockID,first,last int,root IRValueID,placeID IRPlaceID)bool{
    if s==nil{return false}
    actualSource:=typedIRCheckedPureIntegerExpressionFor(s.program,s.bindings,s.frame,s.expression)
    if actualSource==nil||actualSource.info!=s.info||actualSource.expression!=s.expression||
        block==0||int(block)>=len(s.frame.Blocks)||s.frame.Blocks[block].ID!=block||
        first<0||last<first||last>=len(s.frame.Blocks[block].Instrs)||root==0||int(root)>=len(s.frame.Values)||
        placeID==0||int(placeID)>=len(s.frame.Places){return false}
    p,f:=s.program,s.frame
    target:=f.Places[placeID]
    if target.ID!=placeID||target.Kind!=IRPlaceIndex||target.Index!=root||target.Base==0||target.Parent!=0{return false}
    instructions:=f.Blocks[block].Instrs
    cursor:=first
    owned:=map[IRValueID]int{}
    takeActual:=func(n ast.Node,op IROp,t types.Type,tokenValue token.Token,cv constant.Value,inputs []IRValueID,slot IRSymbolID,
        observed *typedIRCheckedLocalSliceHeaderObservation,header bool)typedIRPureIntegerRegionValue{
        fail:=typedIRPureIntegerRegionValue{}
        if cursor>last||t==nil{return fail}
        if header{
            if observed==nil||n!=observed.arg||op!=IRLoad||slot!=observed.slot||!types.Identical(t,observed.header){return fail}
        }else if !typedIRPureIntegerType(t){return fail}
        i:=instructions[cursor]
        if observed!=nil&&!header{
            if n!=observed.call||op!=observed.op||slot!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
                p.Symbols[i.Symbol].ID!=i.Symbol||p.Symbols[i.Symbol].Object!=observed.builtin{return fail}
        }else if i.Symbol!=0{return fail}
        span:=p.SpanNode(n)
        if span.File==0||span.End<=span.Start||i.Op!=op||i.Token!=tokenValue||i.Span!=span||
            i.Type==0||!types.Identical(s.irType(i.Type),t)||len(i.Results)!=1||len(i.Inputs)!=len(inputs)||
            i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
            len(i.FieldPath)!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||
            i.Spread||i.Ellipsis||i.BoundMask!=0||i.Index!=0{return fail}
        if cv==nil{
            if i.Constant!=nil{return fail}
        }else if i.Constant==nil||i.Constant.Kind()!=cv.Kind()||!constant.Compare(i.Constant,token.EQL,cv){return fail}
        for j,v:=range inputs{
            if v==0||i.Inputs[j]!=v{return fail}
            if _,ok:=owned[v];!ok{return fail}
        }
        if slot==0{
            if len(i.Places)!=0{return fail}
        }else{
            if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){return fail}
            pl:=f.Places[i.Places[0]]
            if pl.ID!=i.Places[0]||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Span!=span||pl.Type!=i.Type||
                pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail}
        }
        v:=i.Results[0]
        if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type!=i.Type||f.Values[v].Span!=span{return fail}
        if _,exists:=owned[v];exists{return fail}
        owned[v]=cursor
        cursor++
        return typedIRPureIntegerRegionValue{v,t}
    }
    take:=func(n ast.Node,op IROp,t types.Type,tokenValue token.Token,cv constant.Value,inputs []IRValueID,slot IRSymbolID)typedIRPureIntegerRegionValue{
        return takeActual(n,op,t,tokenValue,cv,inputs,slot,nil,false)
    }
    implicit:=func(n ast.Expr,v typedIRPureIntegerRegionValue,target types.Type)typedIRPureIntegerRegionValue{
        if v.value==0||target==nil||!types.AssignableTo(v.typ,target){return typedIRPureIntegerRegionValue{}}
        if types.Identical(v.typ,target){return v}
        return take(n,IRConvert,target,token.ILLEGAL,nil,[]IRValueID{v.value},0)
    }
    var eval func(ast.Expr)typedIRPureIntegerRegionValue
    eval=func(n ast.Expr)typedIRPureIntegerRegionValue{
        fail:=typedIRPureIntegerRegionValue{}
        if n==nil{return fail}
        n=ast.Unparen(n)
        tv,known:=s.info.Types[n]
        t:=s.expressionType(n)
        if !known||tv.IsType()||t==nil{return fail}
        if tv.Value!=nil{
            if tv.Value.Kind()!=constant.Int{return fail}
            return take(n,IRConst,t,token.ILLEGAL,tv.Value,nil,0)
        }
        switch x:=n.(type){
        case *ast.Ident:
            slot:=s.localSlot(x,t)
            if slot==0{return fail}
            return take(x,IRLoad,t,token.ILLEGAL,nil,nil,slot)
        case *ast.UnaryExpr:
            if !typedIRPureIntegerUnary(x.Op){return fail}
            v:=eval(x.X)
            if v.value==0{return fail}
            return take(x,IRUnary,t,x.Op,nil,[]IRValueID{v.value},0)
        case *ast.BinaryExpr:
            if !s.checkedBinary(x){return fail}
            // The actual common lowerer evaluates left, then right,
            // then checked contextual integer conversions.
            a:=eval(x.X)
            if a.value==0{return fail}
            b:=eval(x.Y)
            if b.value==0{return fail}
            if x.Op==token.SHL||x.Op==token.SHR{
                if irIsUntyped(a.typ)&&!irIsUntyped(t)&&types.AssignableTo(a.typ,t){a=implicit(x.X,a,t)}
            }else if irIsUntyped(a.typ)&&!irIsUntyped(b.typ)&&types.AssignableTo(a.typ,b.typ){
                a=implicit(x.X,a,b.typ)
            }else if irIsUntyped(b.typ)&&!irIsUntyped(a.typ)&&types.AssignableTo(b.typ,a.typ){
                b=implicit(x.Y,b,a.typ)
            }
            if a.value==0||b.value==0{return fail}
            return take(x,IRBinary,t,x.Op,nil,[]IRValueID{a.value,b.value},0)
        case *ast.CallExpr:
            target,ok:=s.info.Types[x.Fun]
            if ok&&target.IsType(){
                if len(x.Args)!=1||x.Ellipsis.IsValid()||!types.Identical(s.actualType(target.Type),t){return fail}
                v:=eval(x.Args[0])
                if v.value==0||!types.ConvertibleTo(v.typ,t){return fail}
                return take(x,IRConvert,t,token.ILLEGAL,nil,[]IRValueID{v.value},0)
            }
            observed:=s.sliceObservation(x,t)
            if observed==nil{return fail}
            // The only noninteger temp is this actual sampled checked
            // local slice header, consumed once by len/cap. No element
            // read, header rebind, re-evaluation or other use exists.
            header:=takeActual(observed.arg,IRLoad,observed.header,token.ILLEGAL,nil,nil,observed.slot,observed,true)
            if header.value==0{return fail}
            return takeActual(x,observed.op,t,token.ILLEGAL,nil,[]IRValueID{header.value},0,observed,false)
        }
        return fail
    }
    result:=eval(s.expression)
    if result.value!=root||cursor!=last+1||len(owned)!=last-first+1||owned[root]!=last{return false}
    producers,uses:=map[IRValueID]int{},map[IRValueID]int{}
    for _,bb:=range f.Blocks[1:]{
        for j,i:=range bb.Instrs{
            for _,v:=range i.Results{
                if where,ok:=owned[v];ok{
                    if bb.ID!=block||where!=j{return false}
                    producers[v]++
                }
            }
            for _,v:=range i.Inputs{if _,ok:=owned[v];ok{uses[v]++}}
            if _,ok:=owned[i.Callee];ok{uses[i.Callee]++}
            for _,selected:=range i.SelectCases{
                if _,ok:=owned[selected.Channel];ok{uses[selected.Channel]++}
                if _,ok:=owned[selected.Send];ok{uses[selected.Send]++}
            }
        }
        for _,v:=range bb.Term.Inputs{if _,ok:=owned[v];ok{uses[v]++}}
    }
    for _,pl:=range f.Places[1:]{
        if _,ok:=owned[pl.Base];ok{return false}
        if _,ok:=owned[pl.Index];ok{
            if pl.ID!=placeID||pl.Index!=root{return false}
            uses[pl.Index]++
        }
    }
    for v:=range owned{if producers[v]!=1||uses[v]!=1{return false}}
    return true
}
