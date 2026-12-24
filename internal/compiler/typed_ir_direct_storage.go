package compiler

// Bounded typed storage equations for private local records and actual
// address-of aliases. Field identity is the checked ordinal path, not a
// field spelling. Value records are copied component by component;
// pointer headers refer to the same private root/path. Weak joins only.
// No pointer params/returns, reference children, containers or foreign
// mutation grant. Finite by-value record formal/return leaf summaries
// feed the existing direct result proof.

import (
    "go/types"
    "strconv"
)

type typedIRStorageLeaf struct{
    key string
    fields []int
}
func directStorageKey(path []int)string{
    out:=""
    for _,i:=range path{out+="/"+strconv.Itoa(i)}
    return out
}
func directStorageLeaves(t types.Type)[]typedIRStorageLeaf{
    var out []typedIRStorageLeaf
    active:=map[*types.Struct]bool{}
    var visit func(types.Type,[]int)bool
    visit=func(t types.Type,path []int)bool{
        if t==nil{return false}
        if _,ok:=typedIRRuntimeInterface(t);ok{
            out=append(out,typedIRStorageLeaf{key:directStorageKey(path),fields:append([]int(nil),path...)});return true
        }
        if record,ok:=t.Underlying().(*types.Struct);ok{
            // Genuine checked Go by-value record layouts are finite.
            // Refuse a cyclic metadata path rather than fabricate
            // a truncated or repeated leaf family.
            if active[record]{return false}
            active[record]=true;defer delete(active,record)
            for j:=0;j<record.NumFields();j++{
                next:=append(append([]int(nil),path...),j)
                if !visit(record.Field(j).Type(),next){return false}
            }
        }
        // Do not descend through any pointer, map, slice, array,
        // callable, channel or other reference-bearing type here.
        return true
    }
    if !visit(t,nil){return nil}
    return out
}
func directStorageHasLeaf(t types.Type,path string)bool{
    for _,leaf:=range directStorageLeaves(t){if leaf.key==path{return true}}
    return false
}
func directStoragePlaceType(p *IRProgram,f *IRFunction,id IRPlaceID)types.Type{
    if id==0||int(id)>=len(f.Places){return nil}
    t:=f.Places[id].Type
    if t==0||int(t)>=len(p.Types){return nil}
    return p.Types[t].Go
}
func directStorageSymbolType(p *IRProgram,id IRSymbolID)types.Type{
    if id==0||int(id)>=len(p.Symbols){return nil}
    t:=p.Symbols[id].Type
    if t==0||int(t)>=len(p.Types){return nil}
    return p.Types[t].Go
}
func directStorageValueType(p *IRProgram,f *IRFunction,id IRValueID)types.Type{
    t,err:=irInterfaceValueType(p,f,id);if err!=nil{return nil};return t
}
func directStoragePointer(t types.Type)*types.Pointer{
    if t==nil{return nil};v,_:=t.Underlying().(*types.Pointer);return v
}
type typedIRStorageLoc struct{
    root IRSymbolID
    path string
}
type typedIRStorageAlias struct{
    locations map[typedIRStorageLoc]bool
    unknown bool
}
func directStorageAliasJoin(a,b typedIRStorageAlias)(typedIRStorageAlias,bool){
    changed:=false
    if b.unknown&&!a.unknown{a.unknown=true;changed=true}
    if len(b.locations)!=0{
        if a.locations==nil{a.locations=make(map[typedIRStorageLoc]bool)}
        for loc:=range b.locations{
            if !a.locations[loc]{a.locations[loc]=true;changed=true}
        }
    }
    return a,changed
}
type typedIRStorageProjection struct{
    alias typedIRStorageAlias
    // Nonaddressable record value fields are read-only snapshots.
    base IRValueID
    path string
}
func directStorageUnknownProjection()typedIRStorageProjection{
    return typedIRStorageProjection{alias:typedIRStorageAlias{unknown:true}}
}
type typedIRDirectStorage struct{
    p *IRProgram
    m *typedIRDirectFunctionFamily
    aliases map[IRValueID]typedIRStorageAlias
    escaped map[IRSymbolID]bool
    cells map[typedIRStorageLoc]typedIRDirectFamily
    records map[IRValueID]map[string]typedIRDirectFamily
    blocked bool
}
func(d *typedIRDirectStorage) alias(v IRValueID)typedIRStorageAlias{
    if !d.m.defs[v]||directStoragePointer(directStorageValueType(d.p,d.m.f,v))==nil{
        return typedIRStorageAlias{unknown:true}
    }
    return d.aliases[v]
}
func(d *typedIRDirectStorage) privatePointerSlot(id IRSymbolID)bool{
    if !d.m.locals[id]||d.m.escaped[id]||directStoragePointer(directStorageSymbolType(d.p,id))==nil{return false}
    if _,formal:=d.m.formal[id];formal{return false}
    for _,result:=range d.m.f.Results{if id==result{return false}}
    return true
}
func(d *typedIRDirectStorage) project(id IRPlaceID)typedIRStorageProjection{
    p,f:=d.p,d.m.f;t:=directStoragePlaceType(p,f,id)
    if t==nil{return directStorageUnknownProjection()}
    q:=f.Places[id]
    switch q.Kind{
    case IRPlaceSymbol:
        if q.Parent!=0||q.Base!=0||q.Index!=0||len(q.Field)!=0||!d.m.locals[q.Symbol]{return directStorageUnknownProjection()}
        actual:=directStorageSymbolType(p,q.Symbol)
        if actual==nil||!types.Identical(actual,t){return directStorageUnknownProjection()}
        return typedIRStorageProjection{alias:typedIRStorageAlias{locations:map[typedIRStorageLoc]bool{{root:q.Symbol}:true}}}
    case IRPlaceDeref:
        if q.Parent!=0||q.Base==0||q.Index!=0||len(q.Field)!=0{return directStorageUnknownProjection()}
        ptr:=directStoragePointer(directStorageValueType(p,f,q.Base))
        if ptr==nil||!types.Identical(ptr.Elem(),t){return directStorageUnknownProjection()}
        return typedIRStorageProjection{alias:d.alias(q.Base)}
    case IRPlaceField:
        if len(q.Field)!=1||q.Index!=0||(q.Parent==0)==(q.Base==0){return directStorageUnknownProjection()}
        var owner types.Type
        var from typedIRStorageProjection
        if q.Parent!=0{
            if q.Parent>=id{return directStorageUnknownProjection()}
            owner=directStoragePlaceType(p,f,q.Parent);from=d.project(q.Parent)
        }else{
            owner=directStorageValueType(p,f,q.Base);from=typedIRStorageProjection{base:q.Base}
        }
        if owner==nil{return directStorageUnknownProjection()}
        record,ok:=owner.Underlying().(*types.Struct);j:=q.Field[0]
        if !ok||j<0||j>=record.NumFields()||!types.Identical(record.Field(j).Type(),t){return directStorageUnknownProjection()}
        suffix:=directStorageKey(q.Field)
        if from.base!=0{return typedIRStorageProjection{base:from.base,path:from.path+suffix,alias:typedIRStorageAlias{unknown:from.alias.unknown}}}
        to:=typedIRStorageAlias{unknown:from.alias.unknown}
        if len(from.alias.locations)!=0{
            to.locations=make(map[typedIRStorageLoc]bool)
            for loc:=range from.alias.locations{to.locations[typedIRStorageLoc{root:loc.root,path:loc.path+suffix}]=true}
        }
        return typedIRStorageProjection{alias:to}
    }
    return directStorageUnknownProjection()
}
func(d *typedIRDirectStorage) samePointerConvert(i IRInstr)bool{
    if i.Op!=IRConvert||len(i.Inputs)!=1||len(i.Results)!=1{return false}
    a:=directStorageValueType(d.p,d.m.f,i.Inputs[0]);b:=directStorageValueType(d.p,d.m.f,i.Results[0])
    return directStoragePointer(a)!=nil&&directStoragePointer(b)!=nil&&types.Identical(a,b)
}
func(d *typedIRDirectStorage) pointerProducer(i IRInstr,id IRValueID)typedIRStorageAlias{
    unknown:=typedIRStorageAlias{unknown:true}
    if len(i.Results)!=1||i.Results[0]!=id{return unknown}
    switch i.Op{
    case IRZero:
        // Nil has no normal addressable location. A later checked
        // dereference with no proved target is not an admitted load.
        return typedIRStorageAlias{}
    case IRAddress:
        if len(i.Places)!=1||len(i.Inputs)!=0{return unknown}
        place:=directStoragePlaceType(d.p,d.m.f,i.Places[0])
        ptr:=directStoragePointer(directStorageValueType(d.p,d.m.f,id))
        if place==nil||ptr==nil||!types.Identical(ptr.Elem(),place)||
            len(directStorageLeaves(place))==0{return unknown}
        q:=d.project(i.Places[0])
        if q.base!=0{return unknown}
        return q.alias
    case IRLoad:
        if len(i.Places)!=1{return unknown}
        slot,ok:=directFamilySlot(d.p,d.m.f,i.Places[0])
        if !ok||!d.privatePointerSlot(slot){return unknown}
        if !types.Identical(directStorageSymbolType(d.p,slot),directStorageValueType(d.p,d.m.f,id)){return unknown}
        var out typedIRStorageAlias
        for _,v:=range d.m.writes[slot]{out,_=directStorageAliasJoin(out,d.alias(v))}
        return out
    case IRConvert:
        if d.samePointerConvert(i){return d.alias(i.Inputs[0])}
    }
    // This includes pointer parameters, foreign returns, allocation
    // sites, address-of-pointer and aggregate reference children.
    return unknown
}
func(d *typedIRDirectStorage) taint(a typedIRStorageAlias){
    for loc:=range a.locations{d.escaped[loc.root]=true}
}
func(d *typedIRDirectStorage) prepareAliases(){
    f:=d.m.f
    // Finite roots and structural paths; direct paths cannot recurse
    // through reference children. Pointer slot writes join weakly.
    for changed:=true;changed;{
        changed=false
        for _,bid:=range d.m.blocks{for _,op:=range f.Blocks[bid].Instrs{
            for _,id:=range op.Results{
                if directStoragePointer(directStorageValueType(d.p,f,id))==nil{continue}
                next,c:=directStorageAliasJoin(d.aliases[id],d.pointerProducer(op,id))
                d.aliases[id]=next;changed=changed||c
            }
        }}
    }
    for _,id:=range f.CapturedCells{d.escaped[id]=true}
    // Verify all actual uses of the tracked pointer headers. Passing
    // one into an unmodeled call, interface, aggregate, capture, global
    // or return taints its original root. Never drop that alias.
    for _,bid:=range d.m.blocks{
        b:=f.Blocks[bid]
        for _,op:=range b.Instrs{
            for j,v:=range op.Inputs{
                if directStoragePointer(directStorageValueType(d.p,f,v))==nil{continue}
                allowed:=false
                switch op.Op{
                case IRStore:
                    if j<len(op.Places){
                        slot,ok:=directFamilySlot(d.p,f,op.Places[j])
                        allowed=ok&&d.privatePointerSlot(slot)&&
                            types.Identical(directStorageSymbolType(d.p,slot),directStorageValueType(d.p,f,v))
                    }
                case IRConvert:allowed=d.samePointerConvert(op)
                case IRIsNil:allowed=true
                }
                if !allowed{d.taint(d.alias(v))}
            }
            switch op.Op{
            case IRMakeClosure,IRDefer:
                for _,place:=range op.Places{d.taint(d.project(place).alias)}
            case IRDeclare:
                if len(op.Inputs)!=0{
                    if op.Symbol!=0{d.escaped[op.Symbol]=true}
                    for _,place:=range op.Places{d.taint(d.project(place).alias)}
                }
            }
            if op.Op==IRStore{
                for _,place:=range op.Places{
                    if len(directStorageLeaves(directStoragePlaceType(d.p,f,place)))==0{continue}
                    q:=d.project(place)
                    // An unresolved write cannot be ignored. First
                    // phase conservatively holds all new storage proof
                    // in that function until the target is modeled.
                    if q.base!=0||q.alias.unknown||len(q.alias.locations)==0{d.blocked=true}
                }
            }
        }
        for _,v:=range b.Term.Inputs{
            if directStoragePointer(directStorageValueType(d.p,f,v))!=nil{d.taint(d.alias(v))}
        }
    }
    for _,place:=range f.Places{
        if place.Kind!=IRPlaceDeref&&directStoragePointer(directStorageValueType(d.p,f,place.Base))!=nil{
            d.taint(d.alias(place.Base))
        }
        if directStoragePointer(directStorageValueType(d.p,f,place.Index))!=nil{d.taint(d.alias(place.Index))}
    }
}
func newTypedIRDirectStorage(p *IRProgram,m *typedIRDirectFunctionFamily)*typedIRDirectStorage{
    d:=&typedIRDirectStorage{p:p,m:m,aliases:map[IRValueID]typedIRStorageAlias{},
        escaped:map[IRSymbolID]bool{},cells:map[typedIRStorageLoc]typedIRDirectFamily{},
        records:map[IRValueID]map[string]typedIRDirectFamily{}}
    d.prepareAliases();return d
}
func(d *typedIRDirectStorage) value(s *typedIRDirectFamilies,id IRValueID,path string)typedIRDirectFamily{
    if path==""{return s.value(d.m,id)}
    if !d.m.defs[id]{return directFamilyAtom(directFamilyUnknown)}
    for _,leaf:=range directStorageLeaves(directStorageValueType(d.p,d.m.f,id)){
        if leaf.key==path{return d.records[id][path]}
    }
    return directFamilyAtom(directFamilyUnknown)
}
func(d *typedIRDirectStorage) cell(loc typedIRStorageLoc)typedIRDirectFamily{
    actual:=directStorageSymbolType(d.p,loc.root)
    if d.blocked||d.escaped[loc.root]||!d.m.locals[loc.root]||!directStorageHasLeaf(actual,loc.path){
        return directFamilyAtom(directFamilyUnknown)
    }
    if j,param:=d.m.formal[loc.root];param{
        // The existing exact private formal slot is the caller's
        // sampled by-value record/header. A structural interface
        // leaf keeps the same finite formal ordinal and checked
        // ordinal path, not the source field's name or a type guess.
        if j<0||j>=d.m.sig.Params().Len()||!types.Identical(actual,d.m.sig.Params().At(j).Type()){
            return directFamilyAtom(directFamilyUnknown)
        }
        return directFamilyUnion(typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyFormal,formal:j,fieldPath:loc.path}:true},d.cells[loc])
    }
    return directFamilyUnion(directFamilyAtom(directFamilyNil),d.cells[loc])
}
func(d *typedIRDirectStorage) read(s *typedIRDirectFamilies,id IRPlaceID,path string)typedIRDirectFamily{
    q:=d.project(id)
    if q.alias.unknown{return directFamilyAtom(directFamilyUnknown)}
    if q.base!=0{return d.value(s,q.base,q.path+path)}
    if len(q.alias.locations)==0{return directFamilyAtom(directFamilyUnknown)}
    var out typedIRDirectFamily
    for loc:=range q.alias.locations{
        loc.path+=path
        out,_=directFamilyJoin(out,d.cell(loc))
    }
    return out
}
func(d *typedIRDirectStorage) recordProducer(s *typedIRDirectFamilies,i IRInstr,id IRValueID,leaf typedIRStorageLeaf)typedIRDirectFamily{
    unknown:=func()typedIRDirectFamily{return directFamilyAtom(directFamilyUnknown)}
    if i.Op==IRCall{
        // Ordinary call results may be a tuple. The actual result
        // ordinal and the checked record's own finite leaf must
        // select the same callee summary, not a structural guess.
        return s.recordCallLeaf(d.m,i,id,leaf)
    }
    if len(i.Results)!=1||i.Results[0]!=id{return unknown()}
    switch i.Op{
    case IRZero:return directFamilyAtom(directFamilyNil)
    case IRLoad:
        if len(i.Places)==1{return d.read(s,i.Places[0],leaf.key)}
    case IRConvert:
        if len(i.Inputs)==1{
            a:=directStorageValueType(d.p,d.m.f,i.Inputs[0]);b:=directStorageValueType(d.p,d.m.f,id)
            if a!=nil&&b!=nil&&types.Identical(a,b){return d.value(s,i.Inputs[0],leaf.key)}
        }
    case IRComposite:
        t:=directStorageValueType(d.p,d.m.f,id)
        if t==nil||len(i.CompositeKeys)!=len(i.Inputs)||len(leaf.fields)==0{return unknown()}
        record,ok:=t.Underlying().(*types.Struct);if !ok{return unknown()}
        found:=-1;seen:=map[int]bool{}
        for j,key:=range i.CompositeKeys{
            if len(key)!=1||key[0]<0||key[0]>=record.NumFields()||seen[key[0]]{return unknown()}
            seen[key[0]]=true
            actual:=directStorageValueType(d.p,d.m.f,i.Inputs[j])
            if actual==nil||!types.Identical(actual,record.Field(key[0]).Type()){return unknown()}
            if key[0]==leaf.fields[0]{found=j}
        }
        if found<0{return directFamilyAtom(directFamilyNil)} // omitted zero field
        return d.value(s,i.Inputs[found],directStorageKey(leaf.fields[1:]))
    }
    // Arrays, unknown native/reference output, and other producers
    // remain outside this checked by-value record proof.
    return unknown()
}
func(d *typedIRDirectStorage) step(s *typedIRDirectFamilies,i IRInstr)bool{
    changed:=false
    for _,id:=range i.Results{
        t:=directStorageValueType(d.p,d.m.f,id)
        if t==nil{continue}
        if _,record:=t.Underlying().(*types.Struct);!record{continue}
        if d.records[id]==nil{d.records[id]=map[string]typedIRDirectFamily{}}
        for _,leaf:=range directStorageLeaves(t){
            next,c:=directFamilyJoin(d.records[id][leaf.key],d.recordProducer(s,i,id,leaf))
            d.records[id][leaf.key]=next;changed=changed||c
        }
    }
    if i.Op!=IRStore||len(i.Places)!=len(i.Inputs){return changed}
    for j,place:=range i.Places{
        t:=directStoragePlaceType(d.p,d.m.f,place)
        leaves:=directStorageLeaves(t);if len(leaves)==0{continue}
        q:=d.project(place)
        if q.base!=0||q.alias.unknown||len(q.alias.locations)==0{continue}
        src:=directStorageValueType(d.p,d.m.f,i.Inputs[j])
        for _,leaf:=range leaves{
            fact:=directFamilyAtom(directFamilyUnknown)
            if src!=nil&&types.Identical(src,t){fact=d.value(s,i.Inputs[j],leaf.key)}
            for loc:=range q.alias.locations{
                loc.path+=leaf.key
                next,c:=directFamilyJoin(d.cells[loc],fact);d.cells[loc]=next;changed=changed||c
            }
        }
    }
    return changed
}
