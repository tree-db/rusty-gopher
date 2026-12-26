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
    slots map[IRSymbolID]bool
    values map[*IRFunction]map[IRValueID]bool
    places map[*IRFunction]map[IRPlaceID]bool
    lookups map[*IRFunction]map[IRPlaceID]bool
    cases map[IRTypeID]bool
    sendCount, nilSends int
}
func (m *typedIRParentMaps) slot(id IRSymbolID) bool {return m!=nil&&m.slots[id]}
func (m *typedIRParentMaps) value(f *IRFunction,id IRValueID) bool {return m!=nil&&m.values[f][id]}
func (m *typedIRParentMaps) place(f *IRFunction,id IRPlaceID) bool {return m!=nil&&m.places[f][id]}
func (m *typedIRParentMaps) lookup(f *IRFunction,id IRPlaceID) bool {return m!=nil&&m.lookups[f][id]}
func (e irRustEmitter) slotCarrier(id IRSymbolID)string {
    if e.sharedPointers!=nil&&e.sharedPointers.parentMaps.slot(id){return "crate::go_memory::Place"}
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
func prepareTypedIRParentMaps(p *IRProgram,q *typedIRInterfacePlanner)*typedIRParentMaps{
    if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||len(p.Packages)!=2||p.Entry==0{return nil}
    has:=false
    for _,s:=range p.Symbols[1:]{if s.Kind==IRSymbolVar&&typedIRLocalNumericMap(p,s.Type){has=true;break}}
    if !has||p.checkSourceSnapshot()!=nil||!typedIRSharedChannelStartupNoWorkers(p){return nil}
    entry:=p.Function(p.Entry);if entry==nil||entry.Body==nil||entry.Decl==nil{return nil}
    pkg:=p.SourcePackage(1);if pkg==nil||pkg.Info==nil||pkg.Type==nil||!pkg.Type.Complete()||len(pkg.Type.Imports())!=0{return nil}
    parents,ok:=typedIRFrozenArraySourceParents(p,1,nil);if !ok{return nil}
    plan:=&typedIRParentMaps{program:p,slots:map[IRSymbolID]bool{},values:map[*IRFunction]map[IRValueID]bool{},places:map[*IRFunction]map[IRPlaceID]bool{},lookups:map[*IRFunction]map[IRPlaceID]bool{},cases:map[IRTypeID]bool{}}
    byBody:=map[*ast.BlockStmt]*IRFunction{}
    workers:=map[*IRFunction]bool{}
    channels:=0
    for _,f:=range p.Functions{
        if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||f.Package!=1||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||f.Receiver!=0{return nil}
        if !f.InitOwner{if f.Body==nil||byBody[f.Body]!=nil{return nil};byBody[f.Body]=f}
        for _,b:=range f.Blocks{for _,i:=range b.Instrs{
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
                if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin{return nil}
            case IRBox:
                if len(i.Inputs)!=1||len(i.Results)!=1||i.Type==0||int(i.Type)>=len(p.Types)||!typedIRSharedEmptyInterface(p.Types[i.Type].Go){return nil}
                t,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil||t==nil{return nil}
                if types.Identical(t,types.Typ[types.UntypedNil]){continue}
                if _,array,ok:=typedIRWorkerPlainGlobal(p,types.Default(t));!ok||array{return nil}
                if f.Values[i.Inputs[0]].Type==0{return nil}
            }
        }}
    }
    if channels==0{return nil}
    // A typed nil literal is lowered directly as IRZero, not always IRBox.
    // Collect exact source spans only for the Go universe nil in an actual
    // send value (possibly under a conversion to an empty interface).
    // This excludes a variable load, a default local zero, and (*T)(nil).
    nilSources:=map[IRSpan]bool{}
    for _,fid:=range p.Packages[1].Files{
        ast.Inspect(p.Files[fid].AST,func(n ast.Node)bool{
            send,ok:=n.(*ast.SendStmt);if !ok{return true}
            raw:=ast.Unparen(send.Value)
            expr:=raw
            if call,yes:=raw.(*ast.CallExpr);yes{
                if len(call.Args)!=1||call.Ellipsis.IsValid()||!pkg.Info.Types[call.Fun].IsType()||!typedIRSharedEmptyInterface(pkg.Info.Types[call].Type){return true}
                expr=ast.Unparen(call.Args[0])
            }
            id,yes:=expr.(*ast.Ident);if !yes||pkg.Info.Uses[id]!=types.Universe.Lookup("nil"){return true}
            span:=p.SpanNode(raw);if span.File!=0{nilSources[span]=true}
            return true
        })
    }
    // Inventory only values that are actually sent, not every interface
    // construction elsewhere in main. The first scope handles direct boxing;
    // an opaque header/load or merged producer requires a later dataflow proof.
    for _,f:=range p.Functions{
        boxes:=map[IRValueID]IRTypeID{}
        for _,b:=range f.Blocks{for _,i:=range b.Instrs{
            if i.Op==IRZero&&nilSources[i.Span]{
                if len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Type==0||int(i.Type)>=len(p.Types)||!typedIRSharedEmptyInterface(p.Types[i.Type].Go){return nil}
                v:=i.Results[0];t,err:=irInterfaceValueType(p,f,v);if err!=nil||!types.Identical(t,p.Types[i.Type].Go)||f.Values[v].Type!=i.Type{return nil}
                if _,dup:=boxes[v];dup{return nil};boxes[v]=0
                continue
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
        if s.Kind!=IRSymbolVar||!typedIRLocalNumericMap(p,s.Type){continue}
        obj,ok:=s.Object.(*types.Var);if !ok||s.External||obj.Pkg()!=pkg.Type||!types.Identical(obj.Type(),p.Types[s.Type].Go){return nil}
        if s.Global{
            if !globals[s.ID]||pkg.Type.Scope().Lookup(obj.Name())!=obj{return nil}
        }else{
            local:=false;for _,id:=range entry.Locals{if id==s.ID{local=true}}
            if !local{return nil}
        }
        for use,actual:=range pkg.Info.Uses{if actual==obj{
            f:=frameOf(use);if f!=entry{return nil}
        }}
        plan.slots[s.ID]=true
    }
    for _,f:=range p.Functions{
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
            for _,i:=range b.Instrs{
                if plan.slot(i.Symbol)&&(i.Op!=IRDeclare||!allowedFrame(f)){return nil}
                for _,r:=range i.Results{if vs[r]{
                    if !allowedFrame(f)||len(i.Results)!=1{return nil}
                    switch i.Op{case IRLoad:if len(i.Places)!=1||!ps[i.Places[0]]{return nil}
                    case IRMake,IRComposite,IRZero:if len(i.Places)!=0{return nil}
                    default:return nil}
                }}
                for _,v:=range i.Inputs{if vs[v]{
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
