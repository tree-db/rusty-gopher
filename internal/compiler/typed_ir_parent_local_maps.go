package compiler

import (
    "go/ast"
    "go/types"
)

// A Go map is a local reference, not a value to copy into Rust workers. This
// certificate keeps an entry/startup-only map on the ordinary Rc carrier.
// It never adds a map (or any reference) to the channel's Send payload.
type typedIRParentMaps struct {
    program *IRProgram
    headers *typedIRParentHeaders
    slots map[IRSymbolID]bool
    values map[*IRFunction]map[IRValueID]bool
    places map[*IRFunction]map[IRPlaceID]bool
    lookups map[*IRFunction]map[IRPlaceID]bool
    cases map[IRTypeID]bool
    sendCount, nilSends int
}
func (m *typedIRParentMaps) slot(id IRSymbolID) bool {return m!=nil&&m.slots[id]}
func (m *typedIRParentMaps) ordinaryGlobal(id IRSymbolID)bool{return m!=nil&&(m.slots[id]||m.headers.globalSlot(id))}
func (m *typedIRParentMaps) value(f *IRFunction,id IRValueID) bool {return m!=nil&&m.values[f][id]}
func (m *typedIRParentMaps) place(f *IRFunction,id IRPlaceID) bool {return m!=nil&&m.places[f][id]}
func (m *typedIRParentMaps) lookup(f *IRFunction,id IRPlaceID) bool {return m!=nil&&m.lookups[f][id]}
func (e irRustEmitter) slotCarrier(id IRSymbolID)string {
    if e.sharedPointers!=nil&&(e.sharedPointers.parentMaps.slot(id)||e.sharedPointers.headers().slot(id)){return "crate::go_memory::Place"}
    return e.placeCarrier()
}
func typedIRLocalNumericMap(p *IRProgram,id IRTypeID)bool{
    if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Go==nil{return false}
    t:=p.Types[id].Go
    if n,yes:=types.Unalias(t).(*types.Named);yes&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
    m,yes:=t.Underlying().(*types.Map);if !yes{return false}
    basic:=func(t types.Type) bool {
        b,yes:=t.Underlying().(*types.Basic);if !yes||b.Kind()==types.Uintptr||b.Info()&types.IsInteger==0||b.Info()&types.IsUntyped!=0{return false}
        _,a,ok:=typedIRWorkerPlainGlobal(p,t);return ok&&!a
    }
    return basic(m.Key())&&basic(m.Elem())
}
func prepareTypedIRParentMaps(p *IRProgram,q *typedIRInterfacePlanner)*typedIRParentMaps{return prepareTypedIRParentMapsWithCalls(p,q,nil)}
func prepareTypedIRParentMapsWithCalls(p *IRProgram,q *typedIRInterfacePlanner,calls *typedIRParentCalls)*typedIRParentMaps{
    if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||len(p.Packages)!=2||p.Entry==0{return nil}
    has:=false
    for _,s:=range p.Symbols[1:]{if s.Kind==IRSymbolVar&&!calls.slot(s.ID)&&typedIRLocalNumericMap(p,s.Type){has=true;break}}
    if p.checkSourceSnapshot()!=nil||!typedIRSharedChannelStartupNoWorkers(p){return nil}
    entry:=p.Function(p.Entry);if entry==nil||entry.Body==nil||entry.Decl==nil{return nil}
    pkg:=p.SourcePackage(1);if pkg==nil||pkg.Info==nil||pkg.Type==nil||!pkg.Type.Complete()||len(pkg.Type.Imports())!=0{return nil}
    parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{return nil}
    plan:=&typedIRParentMaps{program:p,slots:map[IRSymbolID]bool{},values:map[*IRFunction]map[IRValueID]bool{},places:map[*IRFunction]map[IRPlaceID]bool{},lookups:map[*IRFunction]map[IRPlaceID]bool{},cases:map[IRTypeID]bool{}}
    plan.headers=prepareTypedIRParentHeaders(p,q,entry)
    if global:=prepareTypedIRParentGlobalHeaders(p,q,entry);global!=nil{
        if plan.headers==nil{plan.headers=&typedIRParentHeaders{owner:entry}}
        plan.headers.global=global
    }
    // A pointer/array header does not require an otherwise unrelated map.
    // The same complete confinement and finite send checks still run below.
    if !has&&!plan.headers.any(){return nil}
    byBody:=map[*ast.BlockStmt]*IRFunction{}
    workers:=map[*IRFunction]bool{}
    nils:=typedIRParentDirectNilHeaders(p,pkg)
    channels:=0
    for _,f:=range p.Functions{
        if calls.owns(f){continue}
        if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||f.Package!=1||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||f.Receiver!=0{return nil}
        if !f.InitOwner{if f.Body==nil||byBody[f.Body]!=nil{return nil};byBody[f.Body]=f}
        for _,b:=range f.Blocks{for j,i:=range b.Instrs{
            switch i.Op{
            case IRGo,IRGoClosure:
                if f!=entry{return nil};w:=p.Function(i.Symbol);if w==nil||w==entry||w.InitOwner{return nil}
                if i.Op==IRGo{
                    if verifyTypedIRGoInstruction(p,f,i)!=nil{return nil}
                    ins:=q.familyBindings.Graph.Instance(i.Instance)
                    if ins==nil||ins.External||ins.Decl!=w.Decl||ins.Origin!=p.Symbols[w.Symbol].Object||len(ins.Args)!=0||ins.Package!=pkg{return nil}
                }else if verifyTypedIRGoClosureBinding(q.stock.bindings,f,i,true)!=nil{return nil}
                workerChans:=0
                for _,id:=range i.Inputs{
                    t,err:=irInterfaceValueType(p,f,id);if err!=nil||t==nil{return nil}
                    if c,ok:=t.Underlying().(*types.Chan);ok&&typedIRSharedEmptyInterface(c.Elem()){workerChans++;continue}
                    if _,_,ok:=typedIRWorkerPlainGlobal(p,t);!ok{return nil}
                }
                if workerChans==0{return nil};channels+=workerChans;workers[w]=true
            case IRGoMethod,IRGoIndirect,IRMakeClosure,IRDefer,IRFuncRef,IRMethodRef:return nil
            case IRCall:
                if calls.call(f,b.ID,j,i){continue}
                if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin{return nil}
            case IRBox:
                if plan.headers.site(f,b.ID,j,IRBox)||(len(i.Results)==1&&nils[typedIRSharedInterfaceSite{f,i.Results[0]}]){continue}
                if len(i.Inputs)!=1||len(i.Results)!=1||i.Type==0||int(i.Type)>=len(p.Types)||!typedIRSharedEmptyInterface(p.Types[i.Type].Go){return nil}
                t,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil||t==nil{return nil}
                if types.Identical(t,types.Typ[types.UntypedNil]){continue}
                if _,array,ok:=typedIRWorkerPlainGlobal(p,types.Default(t));!ok||array{return nil}
                if f.Values[i.Inputs[0]].Type==0{return nil}
            }
        }}
    }
    if channels==0{return nil}
    // Inventory only values that are actually sent, not every interface
    // construction elsewhere in main. The first scope handles direct boxing;
    // an opaque header/load or merged producer requires a later dataflow proof.
    for _,f:=range p.Functions{
        if calls.owns(f){continue}
        boxes:=map[IRValueID]IRTypeID{}
        for _,b:=range f.Blocks{for j,i:=range b.Instrs{
            if plan.headers.site(f,b.ID,j,IRBox){continue} // strictly local, never a channel producer
            if len(i.Results)==1&&nils[typedIRSharedInterfaceSite{f,i.Results[0]}]{
                v:=i.Results[0];if _,dup:=boxes[v];dup{return nil};boxes[v]=0;continue
            }
            if i.Op!=IRBox{continue}
            t,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil}
            var id IRTypeID
            if !types.Identical(t,types.Typ[types.UntypedNil]){id=f.Values[i.Inputs[0]].Type}
            if _,dup:=boxes[i.Results[0]];dup{return nil};boxes[i.Results[0]]=id
        }}
        sends:=func(ch,v IRValueID)bool{
            t,err:=irInterfaceValueType(p,f,ch);if err!=nil||t==nil{return false}
            c,yes:=t.Underlying().(*types.Chan);if !yes||!typedIRSharedEmptyInterface(c.Elem()){return false}
            id,yes:=boxes[v];if !yes{return false};plan.sendCount++;if id!=0{plan.cases[id]=true}else{plan.nilSends++};return true
        }
        for _,b:=range f.Blocks{for _,i:=range b.Instrs{
            switch i.Op{
            case IRChanSend:if len(i.Inputs)!=2||!sends(i.Inputs[0],i.Inputs[1]){return nil}
            case IRSelectCommit:for _,c:=range i.SelectCases{if c.Send!=0&&!sends(c.Channel,c.Send){return nil}}
            }
        }}
    }
    if plan.sendCount==0{return nil}
    allowedFrame:=func(f *IRFunction)bool{return f!=nil&&(f==entry||f.InitOwner)}
    frameOf:=func(n ast.Node)*IRFunction{for n!=nil{if b,yes:=n.(*ast.BlockStmt);yes&&byBody[b]!=nil{return byBody[b]};n=parents[n]};return nil}
    globals:=map[IRSymbolID]bool{}
    for _,id:=range p.Packages[1].Globals{if globals[id]{return nil};globals[id]=true}
    for _,s:=range p.Symbols[1:]{
        if s.Kind!=IRSymbolVar||calls.slot(s.ID)||!typedIRLocalNumericMap(p,s.Type){continue}
        obj,ok:=s.Object.(*types.Var);if !ok||s.External||obj.Pkg()!=pkg.Type||!types.Identical(obj.Type(),p.Types[s.Type].Go){return nil}
        if s.Global{
            if !globals[s.ID]||pkg.Type.Scope().Lookup(obj.Name())!=obj{return nil}
        }else{
            local:=false;for _,id:=range entry.Locals{if id==s.ID{local=true}}
            if !local{return nil}
        }
        for use,actual:=range pkg.Info.Uses{if actual==obj{
            f:=frameOf(use);if f!=entry&&(f!=nil||!typedIRParentMapStartupAlias(p,use,obj)){return nil}
        }}
        plan.slots[s.ID]=true
    }
    for _,f:=range p.Functions{
        if calls.owns(f){continue}
        if !allowedFrame(f)&&!workers[f]{return nil}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range group{if plan.slot(id){return nil}}}
        vs:=map[IRValueID]bool{};ps:=map[IRPlaceID]bool{};lookup:=map[IRPlaceID]bool{}
        plan.values[f]=vs;plan.places[f]=ps;plan.lookups[f]=lookup
        for _,v:=range f.Values[1:]{if typedIRLocalNumericMap(p,v.Type){if !allowedFrame(f){return nil};vs[v.ID]=true}}
        for _,pl:=range f.Places[1:]{
            if plan.slot(pl.Symbol)||typedIRLocalNumericMap(p,pl.Type){
                if !allowedFrame(f)||pl.Kind!=IRPlaceSymbol||!plan.slot(pl.Symbol)||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||p.Symbols[pl.Symbol].Type!=pl.Type{return nil}
                ps[pl.ID]=true
            }
            if vs[pl.Base]{
                if !allowedFrame(f)||pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Index==0||vs[pl.Index]||pl.Symbol!=0||len(pl.Field)!=0{return nil}
                mt:=p.Types[f.Values[pl.Base].Type].Go.Underlying().(*types.Map)
                kt,err:=irInterfaceValueType(p,f,pl.Index);if err!=nil||!types.Identical(kt,mt.Key())||!types.Identical(p.Types[pl.Type].Go,mt.Elem()){return nil}
                lookup[pl.ID]=true
            }
            if vs[pl.Index]||ps[pl.Parent]||lookup[pl.Parent]{return nil}
        }
        for _,b:=range f.Blocks{
            for _,v:=range b.Term.Inputs{if vs[v]{return nil}}
            for j,i:=range b.Instrs{
                if plan.slot(i.Symbol)&&(i.Op!=IRDeclare||!allowedFrame(f)){return nil}
                for _,r:=range i.Results{if vs[r]{
                    if plan.headers.site(f,b.ID,j,IRTypeAssert)&&i.Results[0]==r{continue}
                    if !allowedFrame(f)||len(i.Results)!=1{return nil}
                    switch i.Op{case IRLoad:if len(i.Places)!=1||!ps[i.Places[0]]{return nil}
                    case IRMake,IRComposite,IRZero:if len(i.Places)!=0{return nil}
                    default:return nil}
                }}
                for _,v:=range i.Inputs{if vs[v]{
                    if plan.headers.site(f,b.ID,j,IRBox){continue}
                    if !allowedFrame(f)||i.Op!=IRStore||len(i.Inputs)!=1||len(i.Places)!=1||!ps[i.Places[0]]{return nil}
                }}
                for _,id:=range i.Places{
                    if ps[id]&&(len(i.Places)!=1||(i.Op!=IRLoad&&i.Op!=IRStore)){return nil}
                    if lookup[id]&&(len(i.Places)!=1||(i.Op!=IRLoad&&i.Op!=IRStore&&i.Op!=IRMapLookup)){return nil}
                }
            }
        }
    }
    return plan
}

// Check a direct package initializer alias against go/types' exact InitOrder
// and the actual synthetic owner's single load -> single store. A global
// initializer is not an ordinary lexical function; unknown startup uses refuse.
func typedIRParentMapStartupAlias(p *IRProgram,use *ast.Ident,src *types.Var)bool{
    pkg:=p.SourcePackage(1);ir:=p.Packages[1]
    if pkg==nil||pkg.Info==nil||pkg.Info.Uses[use]!=src||src==nil||src.Parent()!=pkg.Type.Scope()||len(pkg.Info.InitOrder)!=len(ir.InitOrder){return false}
    var dst *types.Var
    var rhs ast.Expr
    for j,row:=range pkg.Info.InitOrder{
        if row==nil||row!=ir.InitOrder[j]{return false}
        if ast.Unparen(row.Rhs)!=use{continue}
        if dst!=nil||len(row.Lhs)!=1||row.Lhs[0]==nil{return false}
        dst=row.Lhs[0];rhs=row.Rhs
    }
    if dst==nil||src==dst||dst.Pkg()!=pkg.Type||dst.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(dst.Name())!=dst||!types.Identical(src.Type(),dst.Type()){return false}
    var sid,did IRSymbolID
    for _,id:=range ir.Globals{
        if id==0||int(id)>=len(p.Symbols){return false};sy:=p.Symbols[id]
        if sy.Object==src{if sid!=0{return false};sid=id}
        if sy.Object==dst{if did!=0{return false};did=id}
    }
    f:=p.Function(ir.InitFunction)
    if sid==0||did==0||sid==did||f==nil||!f.InitOwner||f.Package!=1||f.Symbol!=ir.InitFunction{return false}
    var root,dest IRPlaceID
    for _,pl:=range f.Places[1:]{
        if pl.Symbol!=sid&&pl.Symbol!=did{continue}
        if pl.Symbol==sid&&pl.Span==p.SpanNode(use){if root!=0||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0{return false};root=pl.ID}
        if pl.Symbol==did&&pl.Span==p.SpanNode(rhs){if dest!=0||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0{return false};dest=pl.ID}
    }
    if root==0||dest==0{return false}
    var loaded,stored IRValueID;var block IRBlockID;at:=-1
    for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
        for _,pl:=range i.Places{
            if pl==root{
                if loaded!=0||i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0||i.Span!=p.SpanNode(use){return false}
                loaded=i.Results[0];block=b.ID;at=j
            }
            if pl==dest{
                if stored!=0||i.Op!=IRStore||len(i.Places)!=1||len(i.Inputs)!=1||i.Span!=p.SpanNode(rhs)||b.ID!=block||j<=at{return false}
                stored=i.Inputs[0]
            }
        }
    }}
    return loaded!=0&&stored==loaded
}


// Same-send nil provenance, not general header dataflow. For bare nil,
// contextualValue gives IRZero the span of the full send operand. For
// (any(nil)) expr strips outer parentheses and emits IRZero at the call.
// A Go assignment to a distinct named empty interface can then emit one
// IRBox at the full operand; it must reuse that exact verified IRZero.
func typedIRParentDirectNilHeaders(p *IRProgram,pkg *Package)map[typedIRSharedInterfaceSite]bool{
    type target struct{ zero IRSpan; src,dst types.Type }
    zeros:=map[IRSpan]types.Type{};assign:=map[IRSpan]target{}
    result:=map[typedIRSharedInterfaceSite]bool{}
    for _,fid:=range p.Packages[1].Files{
        ast.Inspect(p.Files[fid].AST,func(n ast.Node)bool{
            send,ok:=n.(*ast.SendStmt);if !ok{return true}
            t:=pkg.Info.TypeOf(send.Chan);if t==nil{return true}
            ch,ok:=t.Underlying().(*types.Chan);if !ok||!typedIRSharedEmptyInterface(ch.Elem()){return true}
            raw:=ast.Unparen(send.Value)
            var expr ast.Expr=raw
            origin:=send.Value
            src:=ch.Elem()
            if call,yes:=raw.(*ast.CallExpr);yes{
                if len(call.Args)!=1||call.Ellipsis.IsValid()||!pkg.Info.Types[call.Fun].IsType(){return true}
                src=pkg.Info.TypeOf(call);if src==nil||!typedIRSharedEmptyInterface(src){return true}
                origin=call;expr=ast.Unparen(call.Args[0])
            }
            id,ok:=expr.(*ast.Ident);if !ok||pkg.Info.Uses[id]!=types.Universe.Lookup("nil"){return true}
            z:=p.SpanNode(origin);v:=p.SpanNode(send.Value)
            if z.File==0||v.File!=z.File||!types.AssignableTo(src,ch.Elem()){return true}
            zeros[z]=src
            if !types.Identical(src,ch.Elem()){assign[v]=target{z,src,ch.Elem()}}
            return true
        })
    }
    for _,f:=range p.Functions{
        if f==nil{continue}
        values:=map[IRValueID]IRSpan{}
        for _,b:=range f.Blocks{for _,i:=range b.Instrs{
            t:=zeros[i.Span]
            if t==nil||i.Op!=IRZero||len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(t,p.Types[i.Type].Go){continue}
            v:=i.Results[0];actual,err:=irInterfaceValueType(p,f,v);if err!=nil||!types.Identical(actual,t)||f.Values[v].Type!=i.Type{continue}
            values[v]=i.Span;result[typedIRSharedInterfaceSite{f,v}]=true
        }}
        for _,b:=range f.Blocks{for _,i:=range b.Instrs{
            x,ok:=assign[i.Span];if !ok||i.Op!=IRBox||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||values[i.Inputs[0]]!=x.zero||i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,x.dst){continue}
            src,err:=irInterfaceValueType(p,f,i.Inputs[0]);dst,err2:=irInterfaceValueType(p,f,i.Results[0])
            if err==nil&&err2==nil&&types.Identical(src,x.src)&&types.Identical(dst,x.dst)&&f.Values[i.Results[0]].Type==i.Type{result[typedIRSharedInterfaceSite{f,i.Results[0]}]=true}
        }}
    }
    return result
}
