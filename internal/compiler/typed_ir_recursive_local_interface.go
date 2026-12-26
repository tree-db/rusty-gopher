package compiler

import (
    "go/ast"
    "go/types"
)

// This private proof admits only local interface boxes of a finite record
// with one embedded pointer into an already checked nominal-slice SCC.
// It neither changes the interface planner nor grants arbitrary dynamic
// carriers/ownership. Every carrier use must remain in one ordinary entry
// frame and every dispatch reads a definitely nonnil local interface slot.
type typedIRRecursiveLocalInterfacePlan struct {
    frame *IRFunction
    boxes map[IRValueID]bool
}

func (x *typedIRRecursiveLocalInterfacePlan) box(f *IRFunction,i IRInstr)bool{
    return x!=nil&&x.frame==f&&i.Op==IRBox&&len(i.Results)==1&&x.boxes[i.Results[0]]
}

func typedIRRecursiveLocalScalar(t types.Type)bool{
    if t==nil{return false}
    if n,ok:=types.Unalias(t).(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
    v,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return false}
    switch v.Kind(){case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
        types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64:return true}
    return false
}
func typedIRRecursiveLocalConcrete(r *typedIRRecursiveSlicePlan,t types.Type)(types.Type,int,bool){
    if r==nil||t==nil{return nil,0,false}
    root:=types.Unalias(t)
    if ptr,ok:=root.(*types.Pointer);ok{root=types.Unalias(ptr.Elem())}
    n,ok:=root.(*types.Named)
    if !ok||n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{return nil,0,false}
    record,ok:=root.Underlying().(*types.Struct);if !ok{return nil,0,false}
    var receiver types.Type;index:=-1
    for j:=0;j<record.NumFields();j++{
        field:=record.Field(j)
        if field.Embedded(){
            ptr,ok:=types.Unalias(field.Type()).(*types.Pointer)
            if !ok||receiver!=nil{return nil,0,false}
            member:=false
            for _,m:=range r.members{if m.named!=nil&&types.Identical(types.Unalias(ptr.Elem()),m.named){member=true}}
            if !member{return nil,0,false}
            receiver=field.Type();index=j
        }else if !typedIRRecursiveLocalScalar(field.Type()){return nil,0,false}
    }
    return receiver,index,receiver!=nil
}

func typedIRRecursiveLocalMethodID(q *typedIRInterfacePlanner,m *types.Func,sig *types.Signature)(typedIRMethodID,bool){
    if q==nil||m==nil||sig==nil{return 0,false}
    var id typedIRMethodID
    for _,row:=range q.methods{
        if row.IDName==types.Id(m.Pkg(),m.Name())&&row.Signature!=nil&&types.Identical(row.Signature,sig){
            if id!=0||row.ID==0{return 0,false}
            id=row.ID
        }
    }
    return id,id!=0&&q.demanded[id]
}
func typedIRRecursiveLocalBoxMethods(r *typedIRRecursiveSlicePlan,q *typedIRInterfacePlanner,b *typedIRInstanceBindings,src,dst types.Type,receiver types.Type,index int)bool{
    if q==nil||b==nil||q.program!=r.program||q.familyBindings!=b||q.inventoryPending{return false}
    iface,ok:=typedIRRuntimeInterface(dst)
    if !ok||iface.NumMethods()==0||!types.AssignableTo(src,dst){return false}
    var dynamic *typedIRDynamicType
    for _,d:=range q.dynamic{
        if d!=nil&&d.Go!=nil&&types.Identical(d.Go,src){
            if dynamic!=nil{return false};dynamic=d
        }
    }
    if dynamic==nil||!q.boxed[dynamic.ID]||!typedIRMethodSiteIdentical(typedIRMethodSiteType(r.program,dynamic.ID),src){return false}
    actual:=types.NewMethodSet(src)
    required:=types.NewMethodSet(dst)
    if required.Len()!=iface.NumMethods(){return false}
    for j:=0;j<required.Len();j++{
        req:=required.At(j);method,ok:=req.Obj().(*types.Func);if !ok{return false}
        sig:=typedIRSignatureWithoutReceiver(req.Type())
        key,ok:=typedIRRecursiveLocalMethodID(q,method,sig);if !ok{return false}
        if sig==nil||r.relatedGo(sig,map[types.Type]bool{}){return false}
        selected:=actual.Lookup(method.Pkg(),method.Name())
        if selected==nil||len(selected.Index())!=2||selected.Index()[0]!=index{return false}
        origin,ok:=selected.Obj().(*types.Func);if !ok{return false}
        origin=origin.Origin()
        var bound *typedIRMethodBinding
        for k:=range dynamic.Methods{
            m:=&dynamic.Methods[k]
            if m.ID==key{if bound!=nil{return false};bound=m}
        }
        if bound==nil||bound.Method==nil||bound.Method.Origin()!=origin||bound.Selection==nil||
            !typedIRSameMethodSitePath(bound.Index,selected.Index())||
            !typedIRSameMethodSitePath(bound.Selection.Index(),selected.Index())||
            !typedIRMethodSiteIdentical(bound.Receiver,receiver)||bound.Signature==nil||
            !types.Identical(bound.Signature,sig)||!types.Identical(typedIRSignatureWithoutReceiver(selected.Type()),sig){return false}
        var f *IRFunction
        for _,fn:=range r.program.Functions{
            if fn==nil||fn.Symbol==0||int(fn.Symbol)>=len(r.program.Symbols){continue}
            if r.program.Symbols[fn.Symbol].Object==origin{
                if f!=nil{return false};f=fn
            }
        }
        if f==nil||!typedIRRecursiveCheckedReceiver(b,f)||
            !typedIRRecursiveDeclaringReceiver(r.program,r.members,r.program.Symbols[f.Receiver].Type)||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(r.program,r.program.Symbols[f.Receiver].Type),receiver){return false}
    }
    return true
}

// classify only identical actual interface method sets, and one local
// value record whose sole field embeds one of those interfaces. Nested
// storage/callable types that can carry it are not admitted.
func typedIRRecursiveLocalCarrier(t types.Type,targets []types.Type)(int){
    if t==nil{return 0}
    direct:=func(t types.Type)bool{
        if t==nil{return false}
        i,ok:=typedIRRuntimeInterface(t);if !ok{return false}
        for _,v:=range targets{
            if u,ok:=typedIRRuntimeInterface(v);ok&&types.Identical(i,u){return true}
        }
        return false
    }
    if direct(t){return 1}
    if s,ok:=types.Unalias(t).Underlying().(*types.Struct);ok&&s.NumFields()==1&&s.Field(0).Embedded()&&direct(s.Field(0).Type()){return 2}
    var contains func(types.Type,map[types.Type]bool)bool
    contains=func(t types.Type,seen map[types.Type]bool)bool{
        if t==nil{return false};t=types.Unalias(t)
        if direct(t){return true}
        if seen[t]{return false};seen[t]=true
        has:=func(u types.Type)bool{return contains(u,seen)}
        switch v:=t.Underlying().(type){
        case *types.Pointer:return has(v.Elem())
        case *types.Slice:return has(v.Elem())
        case *types.Array:return has(v.Elem())
        case *types.Map:return has(v.Key())||has(v.Elem())
        case *types.Chan:return has(v.Elem())
        case *types.Struct:for j:=0;j<v.NumFields();j++{if has(v.Field(j).Type()){return true}}
        case *types.Tuple:for j:=0;j<v.Len();j++{if has(v.At(j).Type()){return true}}
        case *types.Signature:return has(v.Params())||has(v.Results())
        case *types.Interface:for j:=0;j<v.NumMethods();j++{if has(v.Method(j).Type()){return true}}
        }
        return false
    }
    if contains(t,map[types.Type]bool{}){return -1}
    return 0
}

type typedIRRecursiveLocalInterfaceSite struct{ block IRBlockID; index int }
type typedIRRecursiveLocalInterfaceStore struct{slot IRSymbolID; nonnil bool}
type typedIRRecursiveLocalInterfaceLoad struct{slot IRSymbolID; value IRValueID}
func prepareTypedIRRecursiveLocalInterfaces(r *typedIRRecursiveSlicePlan,q *typedIRInterfacePlanner,b *typedIRInstanceBindings,related map[IRTypeID]bool)(*typedIRRecursiveLocalInterfacePlan,bool){
    if r==nil||r.program==nil{return nil,false}
    p:=r.program
    typ:=func(id IRTypeID)types.Type{return typedIRMethodSiteType(p,id)}
    vtyp:=func(f *IRFunction,v IRValueID)types.Type{return typedIRMethodSiteValueType(p,f,v)}
    entry:=p.Function(p.Entry)
    boxes:=map[IRValueID]bool{}
    var targets []types.Type
    // Find every actual related box (no source spelling). A direct
    // approved nonnil allocation/header may only be boxed in entry.
    for _,f:=range p.Functions{
        if f==nil{continue}
        for _,block:=range f.Blocks{for _,i:=range block.Instrs{
            if i.Op!=IRBox||len(i.Inputs)!=1||i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values)||!related[f.Values[i.Inputs[0]].Type]{continue}
            if f!=entry||q==nil||b==nil||q.program!=p||b.Program!=p||q.familyBindings!=b||q.inventoryPending||
                f.Receiver!=0||f.Closure!=0||f.InitOwner||len(f.Params)!=0||len(f.Results)!=0||
                len(i.Results)!=1||i.Results[0]==0||boxes[i.Results[0]]||len(i.Places)!=0||i.Callee!=0||i.Symbol!=0||i.Instance!=0||i.Closure!=0||
                i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0{return nil,false}
            src,dst:=vtyp(f,i.Inputs[0]),typ(i.Type)
            if src==nil||dst==nil||!typedIRMethodSiteIdentical(vtyp(f,i.Results[0]),dst){return nil,false}
            recv,field,ok:=typedIRRecursiveLocalConcrete(r,src)
            if !ok||!typedIRRecursiveLocalBoxMethods(r,q,b,src,dst,recv,field){return nil,false}
            if _,pointer:=types.Unalias(src).(*types.Pointer);pointer{
                // Only an actual nonnil local address or allocated
                // composite root, never a possibly nil pointer slot.
                count:=0
                for _,body:=range f.Blocks{for _,op:=range body.Instrs{for _,v:=range op.Results{if v==i.Inputs[0]{
                    count++
                    if len(op.Results)!=1||op.Results[0]!=v{return nil,false}
                    if op.Op==IRComposite{break}
                    if op.Op!=IRAddress||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return nil,false}
                    pl:=f.Places[op.Places[0]]
                    if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
                        pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){return nil,false}
                    row:=p.Symbols[pl.Symbol];owned:=false
                    for _,id:=range f.Locals{if id==pl.Symbol{owned=true}}
                    if !owned||row.Global||row.External||!typedIRMethodSiteIdentical(typ(pl.Type),types.Unalias(src).(*types.Pointer).Elem()){return nil,false}
                }}}}
                if count!=1{return nil,false}
            }
            boxes[i.Results[0]]=true;targets=append(targets,dst)
        }}
    }
    if len(boxes)==0{return nil,true}
    if entry==nil||entry.Entry==0||int(entry.Entry)>=len(entry.Blocks){return nil,false}
    class:=func(id IRTypeID)int{return typedIRRecursiveLocalCarrier(typ(id),targets)}
    valueClass:=func(f *IRFunction,v IRValueID)int{
        if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return 0}
        return class(f.Values[v].Type)
    }
    locals:=map[IRSymbolID]bool{}
    for _,id:=range entry.Locals{locals[id]=true}
    for _,sym:=range p.Symbols{
        if sym.Kind==IRSymbolVar&&class(sym.Type)!=0&&(sym.Global||sym.External||!locals[sym.ID]){return nil,false}
    }
    for _,f:=range p.Functions{
        if f==nil{return nil,false}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
            for _,id:=range group{if id==0||int(id)>=len(p.Symbols)||class(p.Symbols[id].Type)!=0{return nil,false}}
        }
        for _,id:=range f.Locals{if id==0||int(id)>=len(p.Symbols)||class(p.Symbols[id].Type)!=0&&(f!=entry||class(p.Symbols[id].Type)<0){return nil,false}}
        for _,v:=range f.Values{if v.ID!=0&&class(v.Type)!=0&&(f!=entry||class(v.Type)<0){return nil,false}}
        for _,pl:=range f.Places{if pl.ID!=0&&class(pl.Type)!=0&&(f!=entry||class(pl.Type)<0){return nil,false}}
    }
    placeSlot:=func(id IRPlaceID)(IRSymbolID,bool){
        if id==0||int(id)>=len(entry.Places){return 0,false}
        pl:=entry.Places[id]
        if pl.ID!=id||class(pl.Type)<=0||pl.Base!=0||pl.Index!=0{return 0,false}
        if pl.Kind==IRPlaceField{
            if class(pl.Type)!=1||pl.Parent==0||int(pl.Parent)>=len(entry.Places)||pl.Symbol!=0||len(pl.Field)!=1||pl.Field[0]!=0{return 0,false}
            parent:=entry.Places[pl.Parent]
            if parent.ID!=pl.Parent||class(parent.Type)!=2||parent.Kind!=IRPlaceSymbol||parent.Base!=0||parent.Index!=0||parent.Parent!=0||len(parent.Field)!=0{return 0,false}
            s:=typ(parent.Type).Underlying().(*types.Struct)
            if !typedIRMethodSiteIdentical(s.Field(0).Type(),typ(pl.Type)){return 0,false}
            pl=parent
        }
        if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||len(pl.Field)!=0||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||!locals[pl.Symbol]{return 0,false}
        row:=p.Symbols[pl.Symbol]
        if row.ID!=pl.Symbol||row.Global||row.External||!typedIRMethodSiteIdentical(typ(row.Type),typ(pl.Type)){return 0,false}
        if _,ok:=row.Object.(*types.Var);!ok{return 0,false}
        return pl.Symbol,true
    }
    for _,pl:=range entry.Places{
        if pl.ID!=0&&class(pl.Type)!=0{if _,ok:=placeSlot(pl.ID);!ok{return nil,false}}
        if valueClass(entry,pl.Base)!=0||valueClass(entry,pl.Index)!=0{return nil,false}
    }
    zeros:=map[IRValueID]bool{}
    loads:=map[typedIRRecursiveLocalInterfaceSite]typedIRRecursiveLocalInterfaceLoad{}
    stores:=map[typedIRRecursiveLocalInterfaceSite]typedIRRecursiveLocalInterfaceStore{}
    calls:=map[IRValueID]int{}
    callSites:=map[IRValueID]typedIRRecursiveLocalInterfaceSite{}
    producerLoads:=map[IRValueID]typedIRRecursiveLocalInterfaceSite{}
    // Full immutable entry IR census. No typed carrier may become an
    // address, captured cell, generic callable, assertion, aggregate
    // escape, ordinary call argument or return.
    sourceIndex:=newTypedIRRecursiveMethodIndex(b,p,entry,newTypedIRRecursiveMethodFileIndex(p))
    if sourceIndex==nil{return nil,false}
    for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op==IRZero&&len(i.Results)==1&&valueClass(entry,i.Results[0])>0{zeros[i.Results[0]]=true}
        if i.Op==IRBox&&len(i.Results)==1&&len(i.Inputs)==1&&valueClass(entry,i.Results[0])==1&&
            typedIRMethodSiteIdentical(vtyp(entry,i.Inputs[0]),types.Typ[types.UntypedNil])&&
            typedIRMethodSiteIdentical(vtyp(entry,i.Results[0]),typ(i.Type)){zeros[i.Results[0]]=true}
    }}
    for _,block:=range entry.Blocks[1:]{
        for _,v:=range block.Term.Inputs{if valueClass(entry,v)!=0{return nil,false}}
        for index,i:=range block.Instrs{
            site:=typedIRRecursiveLocalInterfaceSite{block.ID,index}
            used:=false
            for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){used=used||valueClass(entry,v)!=0}
            if valueClass(entry,i.Callee)!=0{return nil,false}
            for _,s:=range i.SelectCases{if valueClass(entry,s.Channel)!=0||valueClass(entry,s.Send)!=0{return nil,false}}
            for _,id:=range i.Places{if id!=0&&int(id)<len(entry.Places)&&class(entry.Places[id].Type)!=0{used=true}}
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Kind==IRSymbolVar&&class(p.Symbols[i.Symbol].Type)!=0{used=true}
            if !used{continue}
            switch i.Op{
            case IRDeclare:
                if !locals[i.Symbol]||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||class(i.Type)<=0||!typedIRMethodSiteIdentical(typ(i.Type),typ(p.Symbols[i.Symbol].Type))||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return nil,false}
                stores[site]=typedIRRecursiveLocalInterfaceStore{slot:i.Symbol}
            case IRZero:
                if len(i.Results)!=1||!zeros[i.Results[0]]||len(i.Inputs)!=0||len(i.Places)!=0{return nil,false}
            case IRBox:
                if len(i.Results)!=1||!boxes[i.Results[0]]&&!zeros[i.Results[0]]||valueClass(entry,i.Results[0])!=1{return nil,false}
            case IRStore:
                if len(i.Inputs)!=1||len(i.Places)!=1||len(i.Results)!=0{return nil,false}
                key,ok:=placeSlot(i.Places[0]);if !ok||!typedIRMethodSiteIdentical(vtyp(entry,i.Inputs[0]),typ(entry.Places[i.Places[0]].Type)){return nil,false}
                if !boxes[i.Inputs[0]]&&!zeros[i.Inputs[0]]{return nil,false}
                stores[site]=typedIRRecursiveLocalInterfaceStore{key,boxes[i.Inputs[0]]}
            case IRLoad:
                if len(i.Results)!=1||len(i.Places)!=1||len(i.Inputs)!=0||valueClass(entry,i.Results[0])!=1{return nil,false}
                key,ok:=placeSlot(i.Places[0]);if !ok||class(entry.Places[i.Places[0]].Type)!=1||!typedIRMethodSiteIdentical(vtyp(entry,i.Results[0]),typ(entry.Places[i.Places[0]].Type)){return nil,false}
                if _,exists:=producerLoads[i.Results[0]];exists{return nil,false}
                producerLoads[i.Results[0]]=site
                loads[site]=typedIRRecursiveLocalInterfaceLoad{key,i.Results[0]}
            case IRCallInterface:
                if len(i.Inputs)==0||valueClass(entry,i.Inputs[0])!=1||i.Receiver!=IRReceiverInterface||i.Callee!=0||i.Closure!=0||i.Instance!=0||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Constant!=nil||i.Index!=0{return nil,false}
                for _,v:=range append(append([]IRValueID(nil),i.Inputs[1:]...),i.Results...){if valueClass(entry,v)!=0{return nil,false}}
                obj,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return nil,false}
                receiver:=vtyp(entry,i.Inputs[0]);selected:=types.NewMethodSet(receiver).Lookup(obj.Pkg(),obj.Name())
                if selected==nil{return nil,false}
                sig:=typedIRSignatureWithoutReceiver(selected.Type())
                if sig==nil||!typedIRMethodSiteIdentical(sig,typ(i.Type))||len(i.Inputs)!=sig.Params().Len()+1||
                    len(i.Results)!=0&&len(i.Results)!=sig.Results().Len(){return nil,false}
                if _,ok:=typedIRRecursiveLocalMethodID(q,obj,sig);!ok{return nil,false}
                expr,source,_,ok:=sourceIndex.sourceLookup(i.Span,func(expr ast.Expr)bool{
                    c,yes:=ast.Unparen(expr).(*ast.CallExpr);if !yes{return false}
                    ref,valid:=b.Graph.Resolve(entry.Instance,c.Fun)
                    return valid&&ref.DynamicInterface&&ref.Kind==typedIRBoundMethod&&ref.Origin!=nil&&
                        types.Id(ref.Origin.Pkg(),ref.Origin.Name())==types.Id(obj.Pkg(),obj.Name())&&
                        typedIRMethodSiteIdentical(ref.Signature,sig)
                })
                if !ok||source==nil{return nil,false}
                c,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok||c.Ellipsis.IsValid()!=i.Ellipsis{return nil,false}
                for _,arg:=range c.Args{if !typedIRRecursiveSimpleMethodArg(arg){return nil,false}}
                for j,v:=range i.Inputs[1:]{if !typedIRMethodSiteIdentical(vtyp(entry,v),sig.Params().At(j).Type()){return nil,false}}
                for j,v:=range i.Results{if !typedIRMethodSiteIdentical(vtyp(entry,v),sig.Results().At(j).Type()){return nil,false}}
                calls[i.Inputs[0]]++;callSites[i.Inputs[0]]=site
            default:return nil,false
            }
        }
    }
    for v,producer:=range producerLoads{consumer,ok:=callSites[v];if !ok||calls[v]!=1||producer.block!=consumer.block||producer.index>=consumer.index{return nil,false}}
    for v,n:=range calls{if _,ok:=producerLoads[v];n!=1||!ok{return nil,false}}
    // Definite nonnil dataflow. First reachable incoming state is
    // copied; subsequent predecessors intersect, including backedges.
    // A declaration/zero store clears the exact slot fact.
    type facts map[IRSymbolID]bool
    copyFacts:=func(in facts)facts{out:=facts{};for k,v:=range in{if v{out[k]=true}};return out}
    transfer:=func(id IRBlockID,in facts,check bool) (facts,bool){
        out:=copyFacts(in)
        for j:=range entry.Blocks[id].Instrs{
            site:=typedIRRecursiveLocalInterfaceSite{id,j}
            if s,ok:=stores[site];ok{if s.nonnil{out[s.slot]=true}else{delete(out,s.slot)}}
            if l,ok:=loads[site];ok&&check&&!out[l.slot]{return nil,false}
        }
        return out,true
    }
    incoming:=map[IRBlockID]facts{entry.Entry:{}}
    queue:=[]IRBlockID{entry.Entry}
    for len(queue)>0{
        id:=queue[0];queue=queue[1:]
        if id==0||int(id)>=len(entry.Blocks)||entry.Blocks[id].ID!=id{return nil,false}
        out,_:=transfer(id,incoming[id],false)
        for _,next:=range entry.Blocks[id].Term.Targets{
            if next==0||int(next)>=len(entry.Blocks){return nil,false}
            old,known:=incoming[next]
            if !known{incoming[next]=copyFacts(out);queue=append(queue,next);continue}
            changed:=false
            for k:=range old{if !out[k]{delete(old,k);changed=true}}
            if changed{queue=append(queue,next)}
        }
    }
    for site:=range loads{if _,ok:=incoming[site.block];!ok{return nil,false}}
    for id,in:=range incoming{if _,ok:=transfer(id,in,true);!ok{return nil,false}}
    return &typedIRRecursiveLocalInterfacePlan{entry,boxes},true
}
