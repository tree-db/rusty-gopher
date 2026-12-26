package compiler

import (
    "go/token"
    "go/types"
)

// Go gives the same static type to a channel value and a parent-only interface
// header. Their Rust representation is a property of the checked value/slot
// flow, not of the spelling "any". A component containing an owner-local box
// may use the ordinary interface header only when every producer and consumer
// is confined to known operations on the entry goroutine. A channel, a capture,
// an addressable subplace, an opaque call, or a return makes it ineligible.
type typedIRParentHeaders struct {
    owner *IRFunction
    global *typedIRParentGlobalHeaders
    values map[IRValueID]bool
    slots map[IRSymbolID]bool
    sites map[typedIRParentHeaderSite]IROp
}
type typedIRParentHeaderSite struct{ block IRBlockID; index int }
func (h *typedIRParentHeaders) value(f *IRFunction,v IRValueID)bool{return h!=nil&&(f==h.owner&&h.values[v]||h.global!=nil&&h.global.values[f][v])}
func (h *typedIRParentHeaders) slot(id IRSymbolID)bool{return h!=nil&&(h.slots[id]||h.global!=nil&&h.global.slots[id])}
func (h *typedIRParentHeaders) globalSlot(id IRSymbolID)bool{return h!=nil&&h.global!=nil&&h.global.globals[id]}
func (h *typedIRParentHeaders) blankGlobal(id IRSymbolID)bool{return h!=nil&&h.global!=nil&&h.global.blankGlobals[id]}
func (m *typedIRParentMaps) blankGlobal(id IRSymbolID)bool{return m!=nil&&m.headers.blankGlobal(id)}
func (s *typedIRSharedPointerPlan) blankGlobal(id IRSymbolID)bool{return s!=nil&&(s.parentCalls.blankGlobal(id)||s.headers().blankGlobal(id)||s.region.blankGlobal(id))}
func (h *typedIRParentHeaders) any()bool{return h!=nil&&(len(h.values)!=0||h.global!=nil&&len(h.global.globals)!=0)}
func (h *typedIRParentHeaders) site(f *IRFunction,b IRBlockID,index int,op IROp)bool{
    if h==nil{return false};if f==h.owner{if o,ok:=h.sites[typedIRParentHeaderSite{b,index}];ok&&o==op{return true}}
    if h.global!=nil{o,ok:=h.global.sites[typedIRGlobalHeaderSite{f,b,index}];return ok&&o==op};return false
}
func (s *typedIRSharedPointerPlan) headers()*typedIRParentHeaders{
    if s==nil||s.parentMaps==nil{return nil};return s.parentMaps.headers
}

// Classify only structurally checked, finite concrete values. Raw pointers,
// imported or imperative descriptor factories, nested interface-bearing
// aggregates, arbitrary maps and methodful dynamic boxing are not a grant.
func typedIRParentBoxKind(p *IRProgram,q *typedIRInterfacePlanner,t types.Type)(kind int){
    if t==nil{return 0}
    if types.Identical(t,types.Typ[types.UntypedNil]){return 1}
    t=types.Default(t)
    if _,array,ok:=typedIRWorkerPlainGlobal(p,t);ok{if array{return 2};return 1}
    if ptr,ok:=t.Underlying().(*types.Pointer);ok{
        if _,array,ok:=typedIRWorkerPlainGlobal(p,ptr.Elem());ok&&!array{return 3}
        return 0
    }
    for i:=1;i<len(p.Types);i++{
        id:=IRTypeID(i);if p.Types[i].Go!=nil&&types.Identical(p.Types[i].Go,t)&&typedIRLocalNumericMap(p,id){return 4}
    }
    return 0
}

func prepareTypedIRParentHeaders(p *IRProgram,q *typedIRInterfacePlanner,entry *IRFunction)*typedIRParentHeaders{
    if p==nil||q==nil||q.program!=p||entry==nil||p.Function(p.Entry)!=entry||entry.InitOwner{return nil}
    typeCount,dynamicCount:=len(p.Types),len(q.dynamic)
    // Lookup only: q.Box/q.Assert can intern a type or record a box. Require
    // the unique existing canonical type and descriptor *before* either call.
    // An empty-interface nil has no dynamic descriptor.
    known:=func(t types.Type,mustBeBoxed bool)*typedIRDynamicType{
        var id IRTypeID
        for j:=1;j<typeCount;j++{row:=p.Types[j];if row.Go==nil||!types.Identical(row.Go,t){continue};if id!=0||row.ID!=IRTypeID(j){return nil};id=row.ID}
        if id==0||(mustBeBoxed&&!q.boxed[id]){return nil}
        var found *typedIRDynamicType
        for _,d:=range q.dynamic{if d==nil{return nil};if d.ID!=id&&!types.Identical(d.Go,t){continue};if found!=nil||d.ID!=id||!types.Identical(d.Go,t){return nil};found=d}
        return found
    }
    h:=&typedIRParentHeaders{owner:entry,values:map[IRValueID]bool{},slots:map[IRSymbolID]bool{},sites:map[typedIRParentHeaderSite]IROp{}}
    // Nodes [1,n) are real empty-interface IR temporaries; n+symbol are
    // eligible local slots. Union records physical header copies and equality
    // operands (the latter must have the same concrete Rust representation).
    n:=len(entry.Values);parent:=make([]int,n+len(p.Symbols));rank:=make([]int,len(parent))
    validType:=func(id IRTypeID)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&typedIRSharedEmptyInterface(p.Types[id].Go)}
    vn:=func(v IRValueID)int{if v==0||int(v)>=n||entry.Values[v].ID!=v||!validType(entry.Values[v].Type){return 0};return int(v)}
    slots:=map[IRSymbolID]bool{}
    for _,s:=range entry.Locals{
        if s==0||int(s)>=len(p.Symbols){return nil};a:=p.Symbols[s]
        if a.ID==s&&a.Kind==IRSymbolVar&&!a.Global&&!a.External&&validType(a.Type){slots[s]=true}
    }
    sn:=func(s IRSymbolID)int{if !slots[s]{return 0};return n+int(s)}
    for i:=range parent{parent[i]=i}
    find:=func(x int)int{for parent[x]!=x{parent[x]=parent[parent[x]];x=parent[x]};return x}
    join:=func(a,b int){if a==0||b==0{return};a=find(a);b=find(b);if a==b{return};if rank[a]<rank[b]{a,b=b,a};parent[b]=a;if rank[a]==rank[b]{rank[a]++}}
    plainSlot:=func(id IRPlaceID)int{
        if id==0||int(id)>=len(entry.Places){return 0};x:=entry.Places[id]
        if x.ID!=id||x.Kind!=IRPlaceSymbol||x.Parent!=0||x.Base!=0||x.Index!=0||len(x.Field)!=0||x.Symbol==0||int(x.Symbol)>=len(p.Symbols)||x.Type!=p.Symbols[x.Symbol].Type{return 0};return sn(x.Symbol)
    }
    bad,seed,uncomparable:=map[int]bool{},map[int]bool{},map[int]bool{}
    compare:=map[int]bool{}
    bysite:=map[typedIRParentHeaderSite][]int{}
    mark:=func(nodes []int){for _,x:=range nodes{if x!=0{bad[x]=true}}}
    for _,ids:=range [][]IRSymbolID{entry.Params,entry.Results,entry.Captures,entry.CapturedCells}{for _,id:=range ids{mark([]int{sn(id)})}}
    for _,f:=range p.Functions{if f!=entry{for _,a:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range a{mark([]int{sn(id)})}}}}
    for _,pl:=range entry.Places[1:]{
        mark([]int{vn(pl.Base),vn(pl.Index)})
        if pl.Parent!=0{mark([]int{plainSlot(pl.Parent)})}
        if pl.Symbol!=0&&plainSlot(pl.ID)==0{mark([]int{sn(pl.Symbol)})}
    }
    // An evaluated header belongs to exactly one source instruction. Never
    // accept a dangling, multiply produced, or externally supplied temporary.
    producers:=map[int]int{}
    for _,b:=range entry.Blocks[1:]{
        for _,v:=range b.Term.Inputs{mark([]int{vn(v)})}
        for j,i:=range b.Instrs{
            nodes:=[]int{}
            add:=func(id int){if id!=0{nodes=append(nodes,id)}}
            for _,v:=range i.Inputs{add(vn(v))}
            for _,v:=range i.Results{if x:=vn(v);x!=0{add(x);producers[x]++}}
            for _,id:=range i.Places{add(plainSlot(id))}
            add(sn(i.Symbol));add(vn(i.Callee))
            for _,sc:=range i.SelectCases{add(vn(sc.Send));add(vn(sc.Channel))}
            if len(nodes)==0{continue}
            loc:=typedIRParentHeaderSite{b.ID,j}
            bysite[loc]=nodes
            switch i.Op{
            case IRBox:
                if len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||vn(i.Results[0])==0{mark(nodes);continue}
                src,err:=irInterfaceValueType(p,entry,i.Inputs[0]);dst,err2:=irInterfaceValueType(p,entry,i.Results[0])
                if err!=nil||err2!=nil||!typedIRSharedEmptyInterface(dst){mark(nodes);continue}
                // A conversion/assignment between actual empty interfaces must
                // preserve (dynamic type, payload), including typed nil. Join
                // real value nodes only; an undetermined or escaping consumer
                // invalidates their connected component below. No descriptor is
                // created on the planner's ReuseDynamic path.
                if u:=vn(i.Inputs[0]);u!=0{
                    if i.Symbol!=0||i.Callee!=0||i.Type!=entry.Values[i.Results[0]].Type||!typedIRSharedEmptyInterface(src)||!types.AssignableTo(src,dst){mark(nodes);continue}
                    box,e:=q.Box(src,dst)
                    if e!=nil||box==nil||!box.ReuseDynamic||box.Nil||box.Dynamic!=nil||len(box.Required)!=0||!types.Identical(box.Source,src)||!types.Identical(box.Target,dst){mark(nodes);continue}
                    join(u,vn(i.Results[0]));continue
                }
                k:=typedIRParentBoxKind(p,q,src);if k==0{mark(nodes);continue}
                nilBox:=types.Identical(src,types.Typ[types.UntypedNil]);var d *typedIRDynamicType
                if !nilBox{d=known(types.Default(src),true);if d==nil||len(d.Methods)!=0{mark(nodes);continue}}
                box,err:=q.Box(src,dst)
                if err!=nil||box==nil||box.ReuseDynamic||len(box.Required)!=0||box.Nil!=nilBox||box.Dynamic!=d{mark(nodes);continue}
                if k>=2{seed[nodes[0]]=true};if k==4{uncomparable[nodes[0]]=true}
            case IRZero:
                if len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=0||vn(i.Results[0])==0{mark(nodes)}
            case IRDeclare:
                if len(i.Inputs)!=0||len(i.Results)!=0||!slots[i.Symbol]{mark(nodes)}
            case IRLoad,IRStore:
                if len(i.Places)!=1||plainSlot(i.Places[0])==0{mark(nodes);continue}
                k:=plainSlot(i.Places[0]);v:=0
                if i.Op==IRLoad&&len(i.Inputs)==0&&len(i.Results)==1{v=vn(i.Results[0])}
                if i.Op==IRStore&&len(i.Inputs)==1&&len(i.Results)==0{v=vn(i.Inputs[0])}
                if v==0{mark(nodes);continue};join(v,k)
            case IRTypeAssert:
                // Only comma-ok assertions: a possible mismatch is represented
                // by false, not by a Rust panic with a different Go exit code.
                if len(i.Inputs)!=1||len(i.Results)!=2||vn(i.Inputs[0])==0||vn(i.Results[0])!=0||vn(i.Results[1])!=0||len(i.Places)!=0{mark(nodes);continue}
                src,err:=irInterfaceValueType(p,entry,i.Inputs[0]);dst,err2:=irInterfaceValueType(p,entry,i.Results[0])
                if err!=nil||err2!=nil||typedIRParentBoxKind(p,q,dst)==0{mark(nodes);continue}
                d:=known(dst,false);if d==nil||len(d.Methods)!=0{mark(nodes);continue}
                a,err:=q.Assert(src,dst);if err!=nil||a==nil||a.InterfaceTarget||a.Concrete!=d{mark(nodes)}
            case IRIsNil:
                if len(i.Inputs)!=1||len(i.Results)!=1||vn(i.Inputs[0])==0||vn(i.Results[0])!=0||(i.Token!=token.EQL&&i.Token!=token.NEQ){mark(nodes)}
            case IRBinary:
                if len(i.Inputs)!=2||len(i.Results)!=1||vn(i.Inputs[0])==0||vn(i.Inputs[1])==0||vn(i.Results[0])!=0||(i.Token!=token.EQL&&i.Token!=token.NEQ){mark(nodes);continue}
                a,b:=vn(i.Inputs[0]),vn(i.Inputs[1]);join(a,b);compare[a]=true
            default:mark(nodes)
            }
        }
    }
    for i:=1;i<n;i++{v:=IRValueID(i);if x:=vn(v);x!=0&&producers[x]!=1{bad[x]=true}}
    rootSet:=func(s map[int]bool)map[int]bool{x:=map[int]bool{};for k:=range s{x[find(k)]=true};return x}
    bad=rootSet(bad);seed=rootSet(seed);uncomparable=rootSet(uncomparable);compare=rootSet(compare)
    chosen:=func(x int)bool{if x==0{return false};r:=find(x);return seed[r]&&!bad[r]&&!(uncomparable[r]&&compare[r])}
    for id:=1;id<n;id++{v:=IRValueID(id);if chosen(vn(v)){h.values[v]=true}}
    for s:=range slots{if chosen(sn(s)){h.slots[s]=true}}
    for loc,ns:=range bysite{if !chosen(ns[0]){continue};for _,v:=range ns{if !chosen(v){return nil}};h.sites[loc]=entry.Blocks[loc.block].Instrs[loc.index].Op}
    if len(p.Types)!=typeCount||len(q.dynamic)!=dynamicCount{return nil}
    return h
}