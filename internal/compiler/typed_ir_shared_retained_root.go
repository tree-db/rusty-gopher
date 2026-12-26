package compiler

import (
    "go/token"
    "go/types"
)

// A projected SharedPtr owns its complete root, even when the checked
// Go pointee is just a scalar. The root can therefore retain the pointer
// itself (or another such root) through a different field. This proof
// is only a finite transient-projection fence, not a Go GC proof.
func typedIRSharedRetainingStorage(t types.Type, seen map[types.Type]bool)bool{
    if t==nil{return true}
    if seen[t]{return false}
    seen[t]=true
    switch x:=types.Unalias(t).Underlying().(type){
    case *types.Pointer,*types.Chan,*types.Interface:return true
    case *types.Basic:return false
    case *types.Array:return typedIRSharedRetainingStorage(x.Elem(),seen)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if typedIRSharedRetainingStorage(x.Field(j).Type(),seen){return true}}
        return false
    }
    return true
}

func typedIRSharedProjectionRoot(p *IRProgram,f *IRFunction,i IRInstr)(bool,bool){
    if p==nil||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRAddress||len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1{return false,false}
    value,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil||value==nil{return false,false}
    pointer,ok:=types.Unalias(value).Underlying().(*types.Pointer);if !ok{return false,false}
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    placeAt:=func(id IRPlaceID)(IRPlace,bool){
        if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return IRPlace{},false}
        return f.Places[id],true
    }
    seen:=map[IRPlaceID]bool{}
    id:=i.Places[0]
    projected:=false
    want:=pointer.Elem()
    for id!=0{
        place,ok:=placeAt(id)
        if !ok||seen[id]||want==nil{return false,false}
        seen[id]=true
        actual:=typ(place.Type)
        if actual==nil||!types.Identical(actual,want){return false,false}
        var root types.Type
        switch place.Kind{
        case IRPlaceSymbol:
            if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return false,false}
            sym:=p.Symbols[place.Symbol]
            if sym.ID!=place.Symbol||sym.Kind!=IRSymbolVar||sym.Type!=place.Type||sym.Global||sym.External{return false,false}
            return projected&&typedIRSharedRetainingStorage(actual,map[types.Type]bool{}),true
        case IRPlaceDeref:
            if place.Parent!=0||place.Base==0||place.Symbol!=0||place.Index!=0||len(place.Field)!=0{return false,false}
            base,err:=irInterfaceValueType(p,f,place.Base);if err!=nil||base==nil{return false,false}
            ptr,ok:=types.Unalias(base).Underlying().(*types.Pointer)
            if !ok||!types.Identical(ptr.Elem(),actual){return false,false}
            return projected&&typedIRSharedRetainingStorage(actual,map[types.Type]bool{}),true
        case IRPlaceField,IRPlaceIndex:
            if (place.Parent==0)==(place.Base==0)||place.Symbol!=0{return false,false}
            if place.Parent!=0{
                parent,ok:=placeAt(place.Parent);if !ok{return false,false}
                root=typ(parent.Type)
            }else{
                var err error
                root,err=irInterfaceValueType(p,f,place.Base);if err!=nil{return false,false}
            }
            if root==nil{return false,false}
            if place.Kind==IRPlaceField{
                record,ok:=types.Unalias(root).Underlying().(*types.Struct)
                if !ok||place.Index!=0||len(place.Field)!=1||place.Field[0]<0||place.Field[0]>=record.NumFields()||!types.Identical(record.Field(place.Field[0]).Type(),actual){return false,false}
            }else{
                array,ok:=types.Unalias(root).Underlying().(*types.Array)
                if !ok||place.Index==0||len(place.Field)!=0||!types.Identical(array.Elem(),actual){return false,false}
                idx,err:=irInterfaceValueType(p,f,place.Index)
                if err!=nil||idx==nil{return false,false}
                b,ok:=types.Unalias(idx).Underlying().(*types.Basic);if !ok||b.Info()&types.IsInteger==0{return false,false}
            }
            projected=true
            if place.Parent==0{return typedIRSharedRetainingStorage(root,map[types.Type]bool{}),true}
            want=root;id=place.Parent
        default:return false,false
        }
    }
    return false,false
}

// Prove that every handle hiding a retaining root remains a transient
// function-local pointer. A slot admitted here is never shared/captured,
// address-taken, returned, or accessed through a projected alias. The
// flow-insensitive closure includes all actual blocks and slot writes;
// unknown consumers refuse rather than assume two owners are distinct.
func typedIRSharedTransientProjectionSafe(p *IRProgram,f *IRFunction)bool{return typedIRSharedTransientProjectionSafeWithRegion(p,f,nil)}
func typedIRSharedTransientProjectionSafeWithRegion(p *IRProgram,f *IRFunction,r *typedIRParentRegion)bool{
    return typedIRSharedTransientProjectionSafeWithScalarSlices(p,f,r,false)
}
func typedIRSharedTransientProjectionSafeWithScalarSlices(p *IRProgram,f *IRFunction,r *typedIRParentRegion,scalarSlices bool)bool{
    if p==nil||f==nil||p.Function(f.Symbol)!=f{return false}
    taint:=map[IRValueID]bool{}
    aliases:=map[IRSymbolID]bool{}
    local:=map[IRSymbolID]bool{}
    for _,s:=range f.Locals{local[s]=true}
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,s:=range group{delete(local,s)}}
    delete(local,f.Receiver)
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
        t,err:=irInterfaceValueType(p,f,id);if err!=nil{return nil};return t
    }
    directSlot:=func(id IRPlaceID)(IRSymbolID,types.Type){
        if id==0||int(id)>=len(f.Places){return 0,nil}
        place:=f.Places[id]
        if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||!local[place.Symbol]||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return 0,nil}
        sym:=p.Symbols[place.Symbol]
        if sym.ID!=place.Symbol||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Type!=place.Type||sym.Type==0||int(sym.Type)>=len(p.Types)||p.Types[sym.Type].ID!=sym.Type{return 0,nil}
        t:=p.Types[sym.Type].Go;if t==nil{return 0,nil}
        if _,ok:=types.Unalias(t).Underlying().(*types.Pointer);!ok{return 0,nil}
        return place.Symbol,t
    }
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Op!=IRAddress{continue}
            // The retained-root rule describes SharedPtr, not the
            // ordinary local Place/Ptr representation. Only the exact
            // checked region formation and its ordinary result/alias
            // component may stay outside that shared taint seed census.
            if r.at(f,block.ID,j,i){
                if len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1||
                    !r.value(f,i.Results[0])||!r.place(f,i.Places[0]){return false}
                continue
            }
            risk,ok:=typedIRSharedProjectionRoot(p,f,i)
            if scalarSlices&&typedIRSharedScalarSliceAddress(p,f,i){risk,ok=true,true} // exact local scalar backing projection; no new escape grant
            if !ok{return false}
            if risk{taint[i.Results[0]]=true}
        }
    }
    if len(taint)==0{return true}
    isBlank:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places){return false}
        x:=f.Places[id]
        return x.ID==id&&x.Kind==IRPlaceBlank&&x.Symbol==0&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
    }
    // Alias closure over exact direct pointer slots only. Every other
    // consumer is checked below, including places used as destinations.
    for changed:=true;changed;{
        changed=false
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                if i.Op==IRStore&&len(i.Inputs)==1&&len(i.Places)==1&&taint[i.Inputs[0]]{
                    if isBlank(i.Places[0]){continue}
                    sym,t:=directSlot(i.Places[0])
                    v:=valueType(i.Inputs[0])
                    if sym==0||v==nil||!types.Identical(v,t){return false}
                    if !aliases[sym]{aliases[sym]=true;changed=true}
                }
                if i.Op==IRLoad&&len(i.Inputs)==0&&len(i.Places)==1&&len(i.Results)==1{
                    sym,t:=directSlot(i.Places[0])
                    if aliases[sym]{
                        v:=valueType(i.Results[0])
                        if v==nil||!types.Identical(v,t){return false}
                        if !taint[i.Results[0]]{taint[i.Results[0]]=true;changed=true}
                    }
                }
            }
        }
    }
    // Mark actual dereference/projection places reached by a tainted
    // pointer. A fresh address can not be formed through such a base.
    // No projected place may be rooted in the alias slot itself. Only
    // exact local alias slots can ever contain tainted handles and their
    // loads are re-tainted above. Thus a load from some other dereferenced
    // field can copy its separately stored pointer value without erasing a
    // hidden-root handle: every other tainted store/escape is refused in
    // all entered functions. Direct-root and other GC cycles remain out
    // of this projection proof.
    projected:=map[IRPlaceID]bool{}
    for changed:=true;changed;{
        changed=false
        for j,place:=range f.Places[1:]{
            id:=IRPlaceID(j+1)
            if place.ID!=id{return false}
            if taint[place.Index]{return false}
            if place.Parent!=0{
                if int(place.Parent)>=len(f.Places){return false}
                if aliases[f.Places[place.Parent].Symbol]{return false}
            }
            if taint[place.Base]&&place.Kind!=IRPlaceDeref{return false}
            if (taint[place.Base]||projected[place.Parent])&&!projected[id]{
                projected[id]=true;changed=true
            }
        }
    }
    for _,block:=range f.Blocks[1:]{
        for _,v:=range block.Term.Inputs{if taint[v]{return false}}
        for _,i:=range block.Instrs{
            if taint[i.Callee]{return false}
            for _,c:=range i.SelectCases{if taint[c.Channel]||taint[c.Send]{return false}}
            if aliases[i.Symbol]&&i.Op!=IRDeclare{return false}
            for _,id:=range i.Places{
                if id==0||int(id)>=len(f.Places){return false}
                sym:=f.Places[id].Symbol
                if aliases[sym]{
                    slot,_:=directSlot(id)
                    if slot!=sym{return false}
                }
                if aliases[sym]||projected[id]{
                    if len(i.Places)!=1{return false}
                    switch i.Op{
                    case IRLoad:
                        if len(i.Inputs)!=0||len(i.Results)!=1{return false}
                    case IRStore:
                        if len(i.Inputs)!=1||len(i.Results)!=0{return false}
                    default:return false
                    }
                }
            }
            for _,v:=range i.Inputs{
                if !taint[v]{continue}
                switch i.Op{
                case IRStore:
                    if len(i.Inputs)!=1||len(i.Places)!=1{return false}
                    if isBlank(i.Places[0]){continue}
                    sym,_:=directSlot(i.Places[0]);if !aliases[sym]{return false}
                case IRIsNil:
                    if len(i.Inputs)!=1||(i.Token!=token.EQL&&i.Token!=token.NEQ){return false}
                case IRBinary:
                    if len(i.Inputs)!=2||(i.Token!=token.EQL&&i.Token!=token.NEQ){return false}
                default:return false
                }
            }
        }
    }
    return true
}
