package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// The generic lowering pass does not choose library profiles or look at
// package/test names. It consumes Go's checked object/type identities and
// preserves original evaluation and control edges in common typed IR.
type irLowerFailure struct{
    pos token.Pos
    source token.Position
    reason string
}
func (e irLowerFailure) Error() string {return fmt.Sprintf("%s: typed IR: %s",e.source,e.reason)}

type irLowerFrame struct {
    label *types.Label
    exit, next, fall IRBlockID
}

type irASTLower struct {
    p *Package
    program *IRProgram
    fn *IRFunction
    cur IRBlockID
    sig *types.Signature
    local map[IRSymbolID]bool
    valueTypes map[IRValueID]types.Type
    placeTypes map[IRPlaceID]types.Type
    labels map[*types.Label]IRBlockID
    frames []irLowerFrame
}

// Lower every checked function, in the deterministic program order. A
// source diagnostic stops this candidate before the Rust backend runs.
func lowerTypedIR(p *IRProgram)(err error){
    defer func(){
        if x:=recover();x!=nil{
            if failure,ok:=x.(irLowerFailure);ok{err=failure}else{panic(x)}
        }
    }()
    if p==nil||p.Compiler==nil{return fmt.Errorf("typed IR requires checked source")}
    for _,f:=range p.Functions{
        if f==nil||f.Decl==nil||f.Decl.Body==nil||f.Entry==0||len(f.Blocks)!=2||
            len(f.Values)!=1||len(f.Places)!=1{return fmt.Errorf("invalid or already lowered IR function")}
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Info==nil{return fmt.Errorf("typed IR function lacks checked source")}
        obj,_:=p.Symbols[f.Symbol].Object.(*types.Func)
        if obj==nil{return fmt.Errorf("typed IR function lacks Go binding")}
        sig,_:=obj.Type().(*types.Signature)
        if sig==nil{return fmt.Errorf("typed IR function lacks checked signature")}
        l:=&irASTLower{p:source,program:p,fn:f,sig:sig,cur:f.Entry,local:make(map[IRSymbolID]bool),
            valueTypes:make(map[IRValueID]types.Type),placeTypes:make(map[IRPlaceID]types.Type),
            labels:make(map[*types.Label]IRBlockID)}
        l.body()
    }
    return nil
}

func(l *irASTLower) body(){
    d,sig:=l.fn.Decl,l.sig
    for i:=0;i<sig.Results().Len();i++{
        v:=sig.Results().At(i);s:=l.fn.Results[i]
        if v.Name()!=""{l.addLocal(s);l.declare(s,v.Type(),d)}
    }
    // Labels identify actual checker objects, not source spelling.
    // A nested function has its own lexical control flow.
    ast.Inspect(d.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        if x,ok:=n.(*ast.LabeledStmt);ok{
            lab,_:=l.p.Info.Defs[x.Label].(*types.Label)
            if lab==nil{l.bad(x,"unbound Go label")}
            l.labels[lab]=l.block()
        }
        return true
    })
    l.stmts(d.Body.List)
    // Synthetic continuations after an exhaustive branch/infinite loop
    // need a valid unreachable terminator, not a fabricated result.
    for i:=1;i<len(l.fn.Blocks);i++{
        b:=&l.fn.Blocks[i]
        if b.Term.Kind==IRTermInvalid{
            if sig.Results().Len()==0{b.Term=IRTerminator{Kind:IRReturn,Span:l.span(d)}} else{b.Term=IRTerminator{Kind:IRUnreachable,Span:l.span(d)}}
        }
    }
}

func(l *irASTLower) span(n ast.Node)IRSpan{return l.program.Span(l.fn.File,n)}

func(l *irASTLower) bad(n ast.Node,reason string){
    pos:=token.NoPos;if n!=nil{pos=n.Pos()}
    panic(irLowerFailure{pos,l.program.Compiler.fs.PositionFor(pos,false),reason})
}
func(l *irASTLower) typeID(t types.Type,n ast.Node)IRTypeID{
    if t==nil{l.bad(n,"expression has no checked Go type")}
    id:=l.program.TypeID(t);if id==0{l.bad(n,"Go type cannot be interned")}
    return id
}
func(l *irASTLower) symbol(o types.Object,n ast.Node)IRSymbolID{
    if o==nil{l.bad(n,"missing checked object")}
    id:=l.program.SymbolID(o);if id==0{l.bad(n,"Go object cannot be interned")}
    return id
}
func(l *irASTLower) addLocal(s IRSymbolID){
    if s==0||l.local[s]{return}
    l.local[s]=true;l.fn.Locals=append(l.fn.Locals,s)
}
func(l *irASTLower) block()IRBlockID{return l.fn.NewBlock()}
func(l *irASTLower) current()*IRBlock{
    if l.cur==0{l.cur=l.block()}
    return &l.fn.Blocks[l.cur]
}
func(l *irASTLower) value(t types.Type,n ast.Node)IRValueID{
    id:=l.fn.NewValue(l.typeID(t,n),l.span(n))
    l.valueTypes[id]=t;return id
}
func(l *irASTLower) makePlace(p IRPlace,t types.Type,n ast.Node)IRPlaceID{
    p.Type=l.typeID(t,n);p.Span=l.span(n)
    id:=l.fn.NewPlace(p);l.placeTypes[id]=t;return id
}
func(l *irASTLower) emit(n ast.Node,i IRInstr,ts ...types.Type)[]IRValueID{
    i.Span=l.span(n)
    for _,t:=range ts{i.Results=append(i.Results,l.value(t,n))}
    if len(ts)==1&&i.Type==0{i.Type=l.typeID(ts[0],n)}
    b:=l.current()
    if b.Term.Kind!=IRTermInvalid{l.bad(n,"instruction after closed IR block")}
    b.Instrs=append(b.Instrs,i);return i.Results
}
func(l *irASTLower) term(n ast.Node,t IRTerminator){
    b:=l.current()
    if b.Term.Kind!=IRTermInvalid{l.bad(n,"duplicate IR terminator")}
    t.Span=l.span(n);b.Term=t;l.cur=0
}
func(l *irASTLower) jump(n ast.Node,to IRBlockID){
    if l.cur!=0{l.term(n,IRTerminator{Kind:IRJump,Targets:[]IRBlockID{to}})}
}
func(l *irASTLower) branch(n ast.Node,c IRValueID,y,z IRBlockID){
    l.term(n,IRTerminator{Kind:IRBranch,Inputs:[]IRValueID{c},Targets:[]IRBlockID{y,z}})
}
func(l *irASTLower) constValue(n ast.Node,t types.Type,v constant.Value)IRValueID{
    return l.emit(n,IRInstr{Op:IRConst,Constant:v},t)[0]
}
func(l *irASTLower) variablePlace(s IRSymbolID,t types.Type,n ast.Node)IRPlaceID{
    return l.makePlace(IRPlace{Kind:IRPlaceSymbol,Symbol:s},t,n)
}
func(l *irASTLower) declare(s IRSymbolID,t types.Type,n ast.Node){
    l.addLocal(s)
    l.emit(n,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(t,n)})
    p:=l.variablePlace(s,t,n)
    z:=l.emit(n,IRInstr{Op:IRZero},t)[0]
    l.store(n,p,z)
}
func(l *irASTLower) temporary(t types.Type,n ast.Node)IRPlaceID{
    s:=l.program.NewTemp(l.fn,l.typeID(t,n),l.span(n));if s==0{l.bad(n,"cannot allocate typed temporary")}
    l.local[s]=true
    l.declare(s,t,n);return l.variablePlace(s,t,n)
}
func(l *irASTLower) load(n ast.Node,p IRPlaceID)IRValueID{
    return l.emit(n,IRInstr{Op:IRLoad,Places:[]IRPlaceID{p}},l.placeTypes[p])[0]
}
func(l *irASTLower) coerce(n ast.Node,v IRValueID,t types.Type)IRValueID{
    s:=l.valueTypes[v]
    if types.Identical(s,t){return v}
    if !types.AssignableTo(s,t){l.bad(n,"checked assignment conversion is not assignable")}
    return l.emit(n,IRInstr{Op:IRConvert,Inputs:[]IRValueID{v}},t)[0]
}
func(l *irASTLower) store(n ast.Node,p IRPlaceID,v IRValueID){
    if p==0{return}
    v=l.coerce(n,v,l.placeTypes[p])
    l.emit(n,IRInstr{Op:IRStore,Places:[]IRPlaceID{p},Inputs:[]IRValueID{v}})
}
func(l *irASTLower) stmts(xs []ast.Stmt){for _,x:=range xs{l.stmt(x,nil)}}

func(l *irASTLower) stmt(n ast.Stmt,label *types.Label){
    if n==nil{return}
    switch x:=n.(type){
    case *ast.EmptyStmt:
    case *ast.BlockStmt:
        l.stmts(x.List)
    case *ast.DeclStmt:
        g,ok:=x.Decl.(*ast.GenDecl)
        if !ok{l.bad(x,"non-general local declaration")}
        l.declarations(g)
    case *ast.AssignStmt:
        l.assign(x)
    case *ast.IncDecStmt:
        p:=l.place(x.X)
        a:=l.load(x,p);t:=l.placeTypes[p]
        one:=l.constValue(x,t,constant.MakeInt64(1))
        op:=token.ADD;if x.Tok==token.DEC{op=token.SUB}
        value:=l.emit(x,IRInstr{Op:IRBinary,Token:op,Inputs:[]IRValueID{a,one}},t)[0]
        l.store(x,p,value)
    case *ast.ExprStmt:
        l.expr(x.X,0)
    case *ast.ReturnStmt:
        l.ret(x)
    case *ast.IfStmt:
        l.stmt(x.Init,nil)
        test:=l.single(x.Cond)
        yes,no,done:=l.block(),l.block(),l.block()
        l.branch(x,test,yes,no)
        l.cur=yes;l.stmts(x.Body.List);l.jump(x,done)
        l.cur=no;l.stmt(x.Else,nil);l.jump(x,done)
        l.cur=done
    case *ast.ForStmt:
        l.forStmt(x,label)
    case *ast.RangeStmt:
        l.rangeStmt(x,label)
    case *ast.SwitchStmt:
        l.switchStmt(x,label)
    case *ast.LabeledStmt:
        lab,_:=l.p.Info.Defs[x.Label].(*types.Label)
        to:=l.labels[lab]
        if to==0{l.bad(x,"missing checked label target")}
        l.jump(x,to);l.cur=to;l.stmt(x.Stmt,lab)
    case *ast.BranchStmt:
        l.branchStmt(x)
    case *ast.DeferStmt:
        l.invoke(x.Call,0,IRDefer)
    case *ast.GoStmt:
        l.bad(x,"go call needs the IR concurrent invocation runtime")
    case *ast.SendStmt:
        l.bad(x,"channel send needs the IR channel runtime")
    case *ast.SelectStmt:
        l.bad(x,"select needs the IR channel selection runtime")
    case *ast.TypeSwitchStmt:
        l.bad(x,"type switch needs the IR dynamic type runtime")
    default:
        l.bad(x,fmt.Sprintf("unimplemented typed statement %T",x))
    }
}

func(l *irASTLower) declarations(g *ast.GenDecl){
    switch g.Tok{
    case token.TYPE:
        for _,spec:=range g.Specs{
            t,ok:=spec.(*ast.TypeSpec);if !ok{l.bad(spec,"unproved local type declaration")}
            o:=l.p.Info.Defs[t.Name];if o==nil{l.bad(t,"unbound local type")}
            l.typeID(o.Type(),t)
        }
    case token.CONST:
        // Constant expressions are compile-time Go values in Info.Types.
        // No runtime evaluation or local initialization is introduced.
        for _,spec:=range g.Specs{
            v,ok:=spec.(*ast.ValueSpec);if !ok{l.bad(spec,"unproved local constant")}
            for _,id:=range v.Names{
                if id.Name=="_"{continue}
                o,ok:=l.p.Info.Defs[id].(*types.Const);if !ok||o.Val()==nil{l.bad(id,"unbound local constant")}
            }
        }
    case token.VAR:
        for _,spec:=range g.Specs{
            v,ok:=spec.(*ast.ValueSpec);if !ok{l.bad(spec,"unproved local variable declaration")}
            ps:=make([]IRPlaceID,len(v.Names));ss:=make([]IRSymbolID,len(v.Names));ts:=make([]types.Type,len(v.Names))
            for i,id:=range v.Names{
                if id.Name=="_"{continue}
                o,ok:=l.p.Info.Defs[id].(*types.Var);if !ok{l.bad(id,"unbound declared local")}
                ss[i],ts[i]=l.symbol(o,id),o.Type()
                ps[i]=l.variablePlace(ss[i],ts[i],id)
            }
            if len(v.Values)==0{
                for i,s:=range ss{if s!=0{l.declare(s,ts[i],v)}}
                continue
            }
            values:=l.exprList(v.Values,len(ps))
            for i,p:=range ps{if p!=0{values[i]=l.coerce(v,values[i],ts[i])}}
            for i,s:=range ss{
                if s!=0{
                    l.addLocal(s);l.emit(v,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(ts[i],v)})
                }
            }
            for i,p:=range ps{l.store(v,p,values[i])}
        }
    default:
        l.bad(g,"unimplemented local declaration kind")
    }
}

func(l *irASTLower) exprList(xs []ast.Expr,want int)[]IRValueID{
    var out []IRValueID
    for _,x:=range xs{
        arity:=1;if len(xs)==1{arity=want}
        out=append(out,l.expr(x,arity)...)
    }
    if len(out)!=want{n:=ast.Node(nil);if len(xs)>0{n=xs[0]};l.bad(n,"checked tuple arity differs from IR assignment")}
    return out
}

func(l *irASTLower) assign(a *ast.AssignStmt){
    if a.Tok!=token.ASSIGN&&a.Tok!=token.DEFINE{
        if len(a.Lhs)!=1||len(a.Rhs)!=1{l.bad(a,"compound assignment arity")}
        // Capture the original place operands once. The pinned Go
        // ordering stages RHS calls before the compound value read;
        // a reentrant RHS may change the captured live storage.
        p:=l.place(a.Lhs[0]);right:=l.single(a.Rhs[0]);left:=l.load(a,p)
        op,ok:=map[token.Token]token.Token{
            token.ADD_ASSIGN:token.ADD,token.SUB_ASSIGN:token.SUB,token.MUL_ASSIGN:token.MUL,
            token.QUO_ASSIGN:token.QUO,token.REM_ASSIGN:token.REM,token.AND_ASSIGN:token.AND,token.OR_ASSIGN:token.OR,
            token.XOR_ASSIGN:token.XOR,token.AND_NOT_ASSIGN:token.AND_NOT,token.SHL_ASSIGN:token.SHL,token.SHR_ASSIGN:token.SHR,
        }[a.Tok]
        if !ok{l.bad(a,"unproved compound operator")}
        t:=l.placeTypes[p]
        if op!=token.SHL&&op!=token.SHR{right=l.coerce(a,right,t)}
        value:=l.emit(a,IRInstr{Op:IRBinary,Token:op,Inputs:[]IRValueID{left,right}},t)[0]
        l.store(a,p,value);return
    }
    // Go's assignment transaction evaluates all address operands of
    // left sides and all right sides before the first write. A variable
    // place is not a copied value; a pointer/map/slice place captures the
    // live header/operand exactly once. The second phase writes in source order.
    ps:=make([]IRPlaceID,len(a.Lhs));news:=make([]IRSymbolID,len(ps));ts:=make([]types.Type,len(ps))
    for i,left:=range a.Lhs{
        if id,ok:=ast.Unparen(left).(*ast.Ident);ok{
            if id.Name=="_"{continue}
            if a.Tok==token.DEFINE{
                if v,ok:=l.p.Info.Defs[id].(*types.Var);ok{
                    news[i],ts[i]=l.symbol(v,id),v.Type()
                    ps[i]=l.variablePlace(news[i],ts[i],left)
                    continue
                }
            }
        }
        ps[i]=l.place(left);ts[i]=l.placeTypes[ps[i]]
    }
    values:=l.exprList(a.Rhs,len(ps))
    // Complete assignment conversions before stores, too.
    for i,p:=range ps{if p!=0{values[i]=l.coerce(a,values[i],ts[i])}}
    for i,s:=range news{
        if s!=0{l.addLocal(s);l.emit(a,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(ts[i],a)})}
    }
    for i,p:=range ps{l.store(a,p,values[i])}
}

func(l *irASTLower) ret(r *ast.ReturnStmt){
    n:=l.sig.Results().Len()
    var values []IRValueID
    if len(r.Results)==0{
        for i:=0;i<n;i++{
            v:=l.sig.Results().At(i)
            if v.Name()==""{l.bad(r,"bare return without named results")}
            values=append(values,l.load(r,l.variablePlace(l.symbol(v,r),v.Type(),r)))
        }
    }else{
        values=l.exprList(r.Results,n)
        for i:=range values{values[i]=l.coerce(r,values[i],l.sig.Results().At(i).Type())}
        // Named result variables receive explicit return values; this is
        // also the location a later real deferred invocation must observe.
        for i,value:=range values{
            v:=l.sig.Results().At(i)
            if v.Name()!=""{l.store(r,l.variablePlace(l.symbol(v,r),v.Type(),r),value)}
        }
    }
    l.term(r,IRTerminator{Kind:IRReturn,Inputs:values})
}

func(l *irASTLower) withFrame(f irLowerFrame,work func()){
    l.frames=append(l.frames,f);work();l.frames=l.frames[:len(l.frames)-1]
}

func(l *irASTLower) branchStmt(x *ast.BranchStmt){
    var lab *types.Label
    if x.Label!=nil{lab,_=l.p.Info.Uses[x.Label].(*types.Label);if lab==nil{l.bad(x,"unbound branch label")}}
    var target IRBlockID
    if x.Tok==token.GOTO{target=l.labels[lab]}else{
        for i:=len(l.frames)-1;i>=0;i--{
            f:=l.frames[i]
            if lab!=nil&&f.label!=lab{continue}
            switch x.Tok{case token.BREAK:target=f.exit;case token.CONTINUE:target=f.next;case token.FALLTHROUGH:target=f.fall}
            if target!=0{break}
        }
    }
    if target==0{l.bad(x,"branch has no checked target")}
    l.current()
    l.jump(x,target)
}

func(l *irASTLower) forStmt(x *ast.ForStmt,label *types.Label){
    l.stmt(x.Init,nil)
    cond,body,post,done:=l.block(),l.block(),l.block(),l.block()
    l.current();l.jump(x,cond)
    l.cur=cond
    if x.Cond==nil{l.jump(x,body)}else{l.branch(x,l.single(x.Cond),body,done)}
    l.cur=body
    l.withFrame(irLowerFrame{label:label,exit:done,next:post},func(){l.stmts(x.Body.List)})
    l.jump(x,post)
    l.cur=post
    // Go 1.22+ for declaration variables are distinct iteration cells.
    // Snapshot all old values, establish fresh slots, then run Post.
    if a,ok:=x.Init.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE{
        var vars []*types.Var;var values []IRValueID
        for _,left:=range a.Lhs{
            id,_:=ast.Unparen(left).(*ast.Ident)
            if id==nil||id.Name=="_"{continue}
            v,_:=l.p.Info.Defs[id].(*types.Var);if v==nil{continue}
            vars=append(vars,v);values=append(values,l.load(x,l.variablePlace(l.symbol(v,x),v.Type(),x)))
        }
        for i,v:=range vars{
            s:=l.symbol(v,x)
            l.emit(x,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(v.Type(),x)})
            l.store(x,l.variablePlace(s,v.Type(),x),values[i])
        }
    }
    l.stmt(x.Post,nil);l.jump(x,cond)
    l.cur=done
}

func(l *irASTLower) rangeStmt(x *ast.RangeStmt,label *types.Label){
    t:=l.p.Info.TypeOf(x.X)
    if t==nil{l.bad(x,"range expression has no checked type")}
    b,_:=t.Underlying().(*types.Basic)
    if b==nil||b.Info()&types.IsInteger==0{
        l.bad(x,"this range needs the common collection/iterator runtime")
    }
    if x.Value!=nil{l.bad(x,"integer range has no second value")}
    if b.Info()&types.IsUntyped!=0{
        if x.Key!=nil&&x.Tok==token.ASSIGN{t=l.p.Info.TypeOf(x.Key)}
        if basic,ok:=t.Underlying().(*types.Basic);ok&&basic.Info()&types.IsUntyped!=0{t=types.Default(t)}
    }
    bound:=l.coerce(x,l.single(x.X),t)
    index:=l.temporary(t,x);l.store(x,index,l.constValue(x,t,constant.MakeInt64(0)))
    cond,body,post,done:=l.block(),l.block(),l.block(),l.block()
    l.current();l.jump(x,cond);l.cur=cond
    i:=l.load(x,index)
    test:=l.emit(x,IRInstr{Op:IRBinary,Token:token.LSS,Inputs:[]IRValueID{i,bound}},types.Typ[types.Bool])[0]
    l.branch(x,test,body,done);l.cur=body
    if x.Key!=nil{
        id,_:=ast.Unparen(x.Key).(*ast.Ident)
        if id==nil||id.Name!="_"{
            if x.Tok==token.DEFINE{
                v,_:=l.p.Info.Defs[id].(*types.Var);if v==nil{l.bad(x,"unbound integer range variable")}
                s:=l.symbol(v,x);l.addLocal(s);l.emit(x,IRInstr{Op:IRDeclare,Symbol:s,Type:l.typeID(v.Type(),x)})
                l.store(x,l.variablePlace(s,v.Type(),x),i)
            }else{l.store(x,l.place(x.Key),i)}
        }
    }
    l.withFrame(irLowerFrame{label:label,exit:done,next:post},func(){l.stmts(x.Body.List)})
    l.jump(x,post);l.cur=post
    prev:=l.load(x,index)
    next:=l.emit(x,IRInstr{Op:IRBinary,Token:token.ADD,Inputs:[]IRValueID{prev,l.constValue(x,t,constant.MakeInt64(1))}},t)[0]
    l.store(x,index,next);l.jump(x,cond);l.cur=done
}

func(l *irASTLower) switchStmt(x *ast.SwitchStmt,label *types.Label){
    l.stmt(x.Init,nil)
    tag:=IRValueID(0)
    if x.Tag==nil{tag=l.constValue(x,types.Typ[types.Bool],constant.MakeBool(true))}else{tag=l.single(x.Tag)}
    tagType:=l.valueTypes[tag]
    done:=l.block()
    var cases []*ast.CaseClause;var bodies []IRBlockID
    miss:=done
    for _,stmt:=range x.Body.List{
        c,ok:=stmt.(*ast.CaseClause);if !ok{l.bad(stmt,"unproved switch clause")}
        target:=l.block();cases=append(cases,c);bodies=append(bodies,target)
        if len(c.List)==0{miss=target}
    }
    for i,c:=range cases{
        for _,candidate:=range c.List{
            value:=l.coerce(candidate,l.single(candidate),tagType)
            eq:=l.emit(candidate,IRInstr{Op:IRBinary,Token:token.EQL,Inputs:[]IRValueID{tag,value}},types.Typ[types.Bool])[0]
            probe:=l.block();l.branch(candidate,eq,bodies[i],probe);l.cur=probe
        }
    }
    l.current();l.jump(x,miss)
    for i,c:=range cases{
        l.cur=bodies[i]
        fall:=IRBlockID(0);if i+1<len(cases){fall=bodies[i+1]}
        l.withFrame(irLowerFrame{label:label,exit:done,fall:fall},func(){l.stmts(c.Body)})
        l.jump(c,done)
    }
    l.cur=done
}

func(l *irASTLower) single(n ast.Expr)IRValueID{
    values:=l.expr(n,1)
    if len(values)!=1{l.bad(n,"expression does not have one checked value")}
    return values[0]
}
func(l *irASTLower) resultTypes(n ast.Expr)[]types.Type{
    t:=l.p.Info.TypeOf(n)
    if t==nil{return nil}
    if tuple,ok:=t.(*types.Tuple);ok{
        out:=make([]types.Type,tuple.Len())
        for i:=range out{out[i]=tuple.At(i).Type()}
        return out
    }
    return []types.Type{t}
}
func(l *irASTLower) expr(n ast.Expr,want int)[]IRValueID{
    if n==nil{l.bad(n,"missing Go expression")}
    n=ast.Unparen(n)
    info:=l.p.Info
    tv,known:=info.Types[n]
    if known&&tv.IsType(){l.bad(n,"a Go type is not a runtime expression")}
    if known&&tv.Value!=nil{
        return []IRValueID{l.constValue(n,tv.Type,tv.Value)}
    }
    switch x:=n.(type){
    case *ast.Ident:
        switch o:=info.Uses[x].(type){
        case *types.Var:
            return []IRValueID{l.load(x,l.place(x))}
        case *types.Func:
            if _,ok:=info.Instances[x];ok{l.bad(x,"generic function value needs the common typed instance descriptor")}
            return []IRValueID{l.emit(x,IRInstr{Op:IRFuncRef,Symbol:l.symbol(o,x)},info.TypeOf(x))[0]}
        case *types.Nil:
            return []IRValueID{l.emit(x,IRInstr{Op:IRZero},info.TypeOf(x))[0]}
        case *types.Const:
            return []IRValueID{l.constValue(x,info.TypeOf(x),o.Val())}
        }
        l.bad(x,"identifier has no runtime value")
    case *ast.BinaryExpr:
        if x.Op==token.LAND||x.Op==token.LOR{return []IRValueID{l.shortCircuit(x)}}
        a:=l.single(x.X);b:=l.single(x.Y)
        a,b=l.contextualBinary(x,a,b)
        return l.emit(x,IRInstr{Op:IRBinary,Token:x.Op,Inputs:[]IRValueID{a,b}},info.TypeOf(x))
    case *ast.UnaryExpr:
        switch x.Op{
        case token.AND:
            p:=l.place(x.X)
            return l.emit(x,IRInstr{Op:IRAddress,Places:[]IRPlaceID{p}},info.TypeOf(x))
        case token.ARROW:
            l.bad(x,"channel receive needs the common channel runtime")
        default:
            v:=l.single(x.X)
            return l.emit(x,IRInstr{Op:IRUnary,Token:x.Op,Inputs:[]IRValueID{v}},info.TypeOf(x))
        }
    case *ast.StarExpr:
        return []IRValueID{l.load(x,l.place(x))}
    case *ast.SelectorExpr:
        if s:=info.Selections[x];s!=nil{
            if s.Kind()!=types.FieldVal{l.bad(x,"method value needs the common callable descriptor")}
            return []IRValueID{l.load(x,l.place(x))}
        }
        switch o:=info.Uses[x.Sel].(type){
        case *types.Var:
            return []IRValueID{l.load(x,l.place(x))}
        case *types.Func:
            if _,ok:=info.Instances[x.Sel];ok{l.bad(x,"generic function value needs the common typed instance descriptor")}
            return l.emit(x,IRInstr{Op:IRFuncRef,Symbol:l.symbol(o,x)},info.TypeOf(x))
        case *types.Const:
            return []IRValueID{l.constValue(x,info.TypeOf(x),o.Val())}
        }
        l.bad(x,"unbound qualified runtime selector")
    case *ast.IndexExpr:
        // A generic function instance is not an indexed memory place.
        if f:=l.instanceFunction(x.X);f!=nil{
            l.bad(x,"generic instance needs the common typed instance descriptor")
        }
        p:=l.place(x)
        if _,ok:=info.TypeOf(x.X).Underlying().(*types.Map);ok&&want==2{
            return l.emit(x,IRInstr{Op:IRLoad,Places:[]IRPlaceID{p}},l.placeTypes[p],types.Typ[types.Bool])
        }
        return []IRValueID{l.load(x,p)}
    case *ast.IndexListExpr:
        if f:=l.instanceFunction(x.X);f!=nil{
            l.bad(x,"generic instance needs the common typed instance descriptor")
        }
        l.bad(x,"unproved generic function instance")
    case *ast.CallExpr:
        return l.call(x,want)
    case *ast.CompositeLit:
        l.bad(x,"composite literal needs the common aggregate runtime")
    case *ast.SliceExpr:
        l.bad(x,"slice expression needs the common slice/runtime operations")
    case *ast.TypeAssertExpr:
        if x.Type==nil{l.bad(x,"type-switch assertion is not a standalone value")}
        t:=info.TypeOf(x.Type);v:=l.single(x.X)
        if want==2{return l.emit(x,IRInstr{Op:IRTypeAssert,Inputs:[]IRValueID{v}},t,types.Typ[types.Bool])}
        return l.emit(x,IRInstr{Op:IRTypeAssert,Inputs:[]IRValueID{v}},t)
    case *ast.FuncLit:
        l.bad(x,"function literal needs the common closure/capture descriptor")
    default:
        l.bad(x,fmt.Sprintf("unimplemented typed expression %T",x))
    }
    return nil
}

func(l *irASTLower) instanceFunction(n ast.Expr)*types.Func{
    var id *ast.Ident
    switch x:=ast.Unparen(n).(type){
    case *ast.Ident:id=x
    case *ast.SelectorExpr:id=x.Sel
    }
    if id==nil{return nil}
    if _,ok:=l.p.Info.Instances[id];!ok{return nil}
    fn,_:=l.p.Info.Uses[id].(*types.Func)
    return fn
}
func irIsUntyped(t types.Type)bool{
    if t==nil{return false}
    b,_:=t.Underlying().(*types.Basic)
    return b!=nil&&b.Info()&types.IsUntyped!=0
}
func(l *irASTLower) contextualBinary(x *ast.BinaryExpr,a,b IRValueID)(IRValueID,IRValueID){
    left,right:=l.valueTypes[a],l.valueTypes[b]
    if x.Op==token.SHL||x.Op==token.SHR{
        // A Go shift count has its own integer type. The left value's
        // type is determined by the surrounding expression, not the count.
        t:=l.p.Info.TypeOf(x)
        if irIsUntyped(left)&&!irIsUntyped(t)&&types.AssignableTo(left,t){a=l.coerce(x.X,a,t)}
        return a,b
    }
    if irIsUntyped(left)&&!irIsUntyped(right)&&types.AssignableTo(left,right){
        a=l.coerce(x.X,a,right)
    }else if irIsUntyped(right)&&!irIsUntyped(left)&&types.AssignableTo(right,left){
        b=l.coerce(x.Y,b,left)
    }
    return a,b
}

func(l *irASTLower) shortCircuit(x *ast.BinaryExpr)IRValueID{
    t:=l.p.Info.TypeOf(x)
    left:=l.single(x.X)
    target:=l.temporary(t,x)
    rhs,skip,done:=l.block(),l.block(),l.block()
    if x.Op==token.LAND{l.branch(x,left,rhs,skip)}else{l.branch(x,left,skip,rhs)}
    l.cur=skip;l.store(x,target,left);l.jump(x,done)
    l.cur=rhs;right:=l.single(x.Y);l.store(x,target,right);l.jump(x,done)
    l.cur=done
    return l.load(x,target)
}
func(l *irASTLower) call(n *ast.CallExpr,want int)[]IRValueID{
    if tv:=l.p.Info.Types[n.Fun];tv.IsType(){
        if len(n.Args)!=1||n.Ellipsis.IsValid(){l.bad(n,"conversion arity")}
        return l.emit(n,IRInstr{Op:IRConvert,Inputs:[]IRValueID{l.single(n.Args[0])}},l.p.Info.TypeOf(n))
    }
    return l.invoke(n,want,IRCall)
}

// Evaluate a call once, retaining the actual direct object or evaluated
// callable. IRDefer uses precisely the same operands; execution is
// delayed by the backend's unwind runtime, never by replaying the AST.
func(l *irASTLower) invoke(n *ast.CallExpr,want int,op IROp)[]IRValueID{
    info:=l.p.Info
    if n.Ellipsis.IsValid(){l.bad(n,"variadic spread needs the common spread representation")}
    var direct types.Object
    switch x:=ast.Unparen(n.Fun).(type){
    case *ast.Ident:direct=info.Uses[x]
    case *ast.SelectorExpr:
        if info.Selections[x]==nil{direct=info.Uses[x.Sel]}
    }
    if f:=l.instanceFunction(n.Fun);f!=nil{l.bad(n,"generic call needs the common instance descriptor")}
    if b,ok:=direct.(*types.Builtin);ok{
        return l.builtin(n,b,want,op)
    }
    functionType:=info.TypeOf(n.Fun)
    if functionType==nil{l.bad(n,"call has no checked function type")}
    sig,_:=functionType.Underlying().(*types.Signature)
    if sig==nil{l.bad(n,"call has no checked Go signature")}
    var symbol IRSymbolID
    var callee IRValueID
    if f,ok:=direct.(*types.Func);ok{
        symbol=l.symbol(f,n.Fun)
    }else{callee=l.single(n.Fun)}
    var args []IRValueID
    for _,a:=range n.Args{
        if len(n.Args)==1{
            if tuple,ok:=info.TypeOf(a).(*types.Tuple);ok{
                args=append(args,l.expr(a,tuple.Len())...);continue
            }
        }
        args=append(args,l.single(a))
    }
    if (!sig.Variadic()&&len(args)!=sig.Params().Len())||
        (sig.Variadic()&&len(args)<sig.Params().Len()-1){
        l.bad(n,"IR argument arity differs from checked signature")
    }
    // The exact original Go parameter types choose implicit assignment
    // conversions. Preserve variadic elements as individual values.
    for i,v:=range args{
        k:=i
        if sig.Variadic()&&i>=sig.Params().Len()-1{k=sig.Params().Len()-1}
        t:=sig.Params().At(k).Type()
        if sig.Variadic()&&k==sig.Params().Len()-1{t=t.Underlying().(*types.Slice).Elem()}
        args[i]=l.coerce(n,v,t)
    }
    var results []types.Type
    if want!=0&&op!=IRDefer{results=l.resultTypes(n)}
    return l.emit(n,IRInstr{Op:op,Symbol:symbol,Callee:callee,Inputs:args,Type:l.typeID(sig,n)},results...)
}

func(l *irASTLower) builtin(n *ast.CallExpr,b *types.Builtin,want int,op IROp)[]IRValueID{
    if b==nil||b!=types.Universe.Lookup(b.Name()){l.bad(n,"unproved builtin object")}
    var args []IRValueID
    // make/new carry their checked result type, not a runtime evaluation
    // of the syntactic type operand. Their source argument order is kept.
    first:=0
    if b.Name()=="make"||b.Name()=="new"{first=1}
    if len(n.Args)<first{l.bad(n,"builtin type operand missing")}
    for _,a:=range n.Args[first:]{
        // The Go checker permits print/println(f()) when f returns
        // multiple values. Evaluate the sole tuple once and forward
        // the actual values exactly as an ordinary multi-result call.
        if len(n.Args)==1&&(b.Name()=="print"||b.Name()=="println"){
            if tuple,ok:=l.p.Info.TypeOf(a).(*types.Tuple);ok{
                values:=l.expr(a,tuple.Len())
                if len(values)!=tuple.Len(){l.bad(a,"checked print tuple arity changed")}
                args=append(args,values...);continue
            }
        }
        args=append(args,l.single(a))
    }
    if op==IRCall{
        switch b.Name(){
        case "len":op=IRLen
        case "cap":op=IRCap
        case "make":op=IRMake
        case "new":op=IRNew
        case "append":op=IRAppend
        case "copy":op=IRCopy
        }
    }
    var results []types.Type
    if want!=0&&op!=IRDefer{results=l.resultTypes(n)}
    t:=IRTypeID(0)
    if typ:=l.p.Info.TypeOf(n);typ!=nil{t=l.typeID(typ,n)}
    return l.emit(n,IRInstr{Op:op,Symbol:l.symbol(b,n.Fun),Inputs:args,Type:t},results...)
}

func(l *irASTLower) place(n ast.Expr)IRPlaceID{
    x:=ast.Unparen(n)
    info:=l.p.Info
    t:=info.TypeOf(x)
    switch a:=x.(type){
    case *ast.Ident:
        if a.Name=="_"{l.bad(a,"blank identifier has no addressable place")}
        v,_:=info.ObjectOf(a).(*types.Var)
        if v==nil{l.bad(a,"not a checked Go variable place")}
        return l.variablePlace(l.symbol(v,a),v.Type(),a)
    case *ast.StarExpr:
        ptr:=l.single(a.X)
        return l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:ptr},t,a)
    case *ast.SelectorExpr:
        if info.Selections[a]==nil{
            v,_:=info.Uses[a.Sel].(*types.Var)
            if v==nil{l.bad(a,"not a qualified Go variable place")}
            return l.variablePlace(l.symbol(v,a),v.Type(),a)
        }
        return l.fieldPlace(a)
    case *ast.IndexExpr:
        baseType:=info.TypeOf(a.X)
        if baseType==nil{l.bad(a,"index base has no checked type")}
        var parent IRPlaceID
        var base IRValueID
        kind:=IRPlaceIndex
        switch q:=baseType.Underlying().(type){
        case *types.Array:
            if info.Types[a.X].Addressable(){parent=l.place(a.X)}else{base=l.single(a.X)}
        case *types.Pointer:
            if _,ok:=q.Elem().Underlying().(*types.Array);!ok{l.bad(a,"index pointer is not an array pointer")}
            pointer:=l.single(a.X)
            parent=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:pointer},q.Elem(),a.X)
        case *types.Slice,*types.Basic:
            base=l.single(a.X)
        case *types.Map:
            kind=IRPlaceIndex;base=l.single(a.X);t=q.Elem()
        default:
            l.bad(a,"unproved Go index base")
        }
        index:=l.single(a.Index)
        return l.makePlace(IRPlace{Kind:kind,Base:base,Parent:parent,Index:index},t,a)
    default:
        l.bad(x,fmt.Sprintf("unimplemented typed place %T",x))
    }
    return 0
}

func(l *irASTLower) fieldPlace(x *ast.SelectorExpr)IRPlaceID{
    sel:=l.p.Info.Selections[x]
    if sel==nil||sel.Kind()!=types.FieldVal{l.bad(x,"not a checked field selection")}
    t:=l.p.Info.TypeOf(x.X)
    var parent IRPlaceID
    var base IRValueID
    if p,ok:=t.Underlying().(*types.Pointer);ok{
        pointer:=l.single(x.X)
        t=p.Elem()
        parent=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:pointer},t,x)
    }else if l.p.Info.Types[x.X].Addressable(){
        parent=l.place(x.X)
    }else{
        base=l.single(x.X)
    }
    for _,i:=range sel.Index(){
        // An embedded pointer is sampled exactly once when traversed.
        if p,ok:=t.Underlying().(*types.Pointer);ok{
            if parent!=0{base=l.load(x,parent)}
            t=p.Elem();parent=l.makePlace(IRPlace{Kind:IRPlaceDeref,Base:base},t,x);base=0
        }
        record,ok:=t.Underlying().(*types.Struct)
        if !ok||i<0||i>=record.NumFields(){l.bad(x,"unproved checked embedded field path")}
        t=record.Field(i).Type()
        parent=l.makePlace(IRPlace{Kind:IRPlaceField,Parent:parent,Base:base,Field:[]int{i}},t,x)
        base=0
    }
    if parent==0||!types.Identical(l.placeTypes[parent],l.p.Info.TypeOf(x)){l.bad(x,"checked field result type changed")}
    return parent
}
