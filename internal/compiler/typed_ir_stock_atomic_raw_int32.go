package compiler

import "go/types"

// The raw Int32 functions reuse only the prior *sequential* primitive
// atomic lowering. They do not admit a Go worker, shared atomic global,
// arbitrary pointer producer, stock callback, or a new Rust atomic
// carrier. The actual address is a direct sampled IRAddress of the
// same ordinary local scalar or value-record field used by Go.
func(q *typedIRAtomicUint64Provider) rawInt32DirectLocalPlace(f *IRFunction,id IRValueID)bool{
    if q==nil||q.program==nil||q.stock==nil||q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil||f==nil{return false}
    p:=q.program
    if p.Entry==0||p.Function(p.Entry)==nil||p.Function(f.Symbol)!=f||
        p.archiveSource!=nil||p.manualPlan!=nil||p.externalPlan!=nil||
        p.externalManualProvider!=nil||p.dependencyCapsuleInput!=nil||
        p.manualLocalResourcePlan!=nil||p.ownedV7!=nil||
        len(p.TestRoots)!=0||f.InitOwner||f.Closure!=0||f.RangeDeferOwner!=0||
        id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Instance==0{return false}
    // All entered source belongs to the same checked local graph; the
    // sole opaque standard import in this initial scope is canonical
    // sync/atomic itself. A worker anywhere invalidates this sequential
    // proof even if its immediate Go arguments do not contain a pointer.
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return false}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep==nil||(dep!=q.stock&&p.packageIDs[dep]==0){return false}
        }
    }
    for _,fn:=range p.Functions{
        if fn==nil{return false}
        for _,block:=range fn.Blocks[1:]{
            for _,i:=range block.Instrs{
                switch i.Op{
                case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return false
                }
            }
        }
    }
    // Require the actual unique address producer and unique consumer.
    // No pointer-valued formal, load, alias slot, arbitrary pointer
    // expression, or escaped closure value is treated as a local root.
    addr:=IRPlaceID(0);defs,uses:=0,0
    for _,block:=range f.Blocks[1:]{
        for _,i:=range block.Instrs{
            for _,v:=range i.Results{
                if v!=id{continue}
                defs++
                if defs!=1||i.Op!=IRAddress||i.Type!=f.Values[id].Type||
                    len(i.Results)!=1||len(i.Places)!=1||len(i.Inputs)!=0||
                    i.Symbol!=0||i.Callee!=0{return false}
                addr=i.Places[0]
            }
            for _,v:=range i.Inputs{if v==id{uses++}}
            if i.Callee==id{uses++}
            for _,c:=range i.SelectCases{
                if c.Channel==id{uses++};if c.Send==id{uses++}
            }
        }
        for _,v:=range block.Term.Inputs{if v==id{uses++}}
    }
    for _,place:=range f.Places[1:]{
        if place.Base==id{uses++};if place.Index==id{uses++}
    }
    if defs!=1||uses!=1||addr==0||int(addr)>=len(f.Places){return false}
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    actual:=goType(f.Places[addr].Type)
    if actual==nil||!types.Identical(actual,types.Typ[types.Int32]){return false}
    // Only actual direct value fields through their real parent place,
    // never a pointer/deref, map/index location or fabricated field
    // path. Match every checked struct field and its result type.
    place:=addr
    seen:=map[IRPlaceID]bool{}
    for {
        if place==0||int(place)>=len(f.Places)||seen[place]{return false}
        seen[place]=true
        loc:=f.Places[place]
        if loc.ID!=place||goType(loc.Type)==nil{return false}
        if loc.Kind==IRPlaceSymbol{
            if loc.Parent!=0||loc.Base!=0||loc.Index!=0||len(loc.Field)!=0||
                loc.Symbol==0||int(loc.Symbol)>=len(p.Symbols){return false}
            sym:=p.Symbols[loc.Symbol]
            obj,ok:=sym.Object.(*types.Var)
            source:=p.SourcePackage(f.Package)
            if !ok||obj==nil||sym.ID!=loc.Symbol||sym.Kind!=IRSymbolVar||
                sym.Global||sym.External||sym.Type!=loc.Type||sym.Package!=f.Package||
                source==nil||source.Type==nil||obj.Pkg()!=source.Type||
                q.bindings.locals[f.Instance][obj]!=loc.Symbol||
                !types.Identical(obj.Type(),goType(loc.Type)){return false}
            local:=false
            for _,v:=range f.Locals{if v==loc.Symbol{if local{return false};local=true}}
            if !local||f.Receiver==loc.Symbol{return false}
            for _,set:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
                for _,v:=range set{if v==loc.Symbol{return false}}
            }
            for _,other:=range p.Functions{
                if other==f{continue}
                for _,set:=range [][]IRSymbolID{other.Captures,other.CapturedCells}{
                    for _,v:=range set{if v==loc.Symbol{return false}}
                }
            }
            return true
        }
        if loc.Kind!=IRPlaceField||loc.Parent==0||int(loc.Parent)>=len(f.Places)||
            loc.Symbol!=0||loc.Base!=0||loc.Index!=0||len(loc.Field)!=1{return false}
        parent:=goType(f.Places[loc.Parent].Type)
        if parent==nil{return false}
        record,ok:=types.Unalias(parent).Underlying().(*types.Struct)
        index:=loc.Field[0]
        result:=goType(loc.Type)
        if !ok||index<0||index>=record.NumFields()||result==nil||
            !types.Identical(record.Field(index).Type(),result){return false}
        place=loc.Parent
    }
}
