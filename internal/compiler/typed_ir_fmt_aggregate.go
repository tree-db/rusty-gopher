package compiler

import (
    "fmt"
    "go/types"
    "strings"
)

// Reusable ordinary aggregate fmt lowering. This accepts the actual
// typed element/field/key graph, so a real original test diagnostic on
// []int/records/maps is emitted even when its passing run does not
// execute that diagnostic. No fixture-specific format substitutions.

func typedIRFmtDefaultScalar(t types.Type)bool{
    b,ok:=t.Underlying().(*types.Basic);if !ok{return false}
    switch b.Kind(){
    case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
        types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr,types.Float32,types.Float64:
        return true
    }
    return false
}

// Go fmt sorts map keys with internal/fmtsort's typed comparison,
// not by generic Go range order. Keep each checked scalar key's actual
// underlying ordering. For floats, Go cmp.Compare puts every NaN before
// non-NaNs and compares all NaNs equal; +/-0 are equal. Stable Rust
// sort_by preserves the sampled map-range order for comparison ties,
// which Go also leaves unspecified. No compound/pointer/interface keys.
func typedIRFmtKeyComparator(t types.Type)(string,bool){
    if t==nil{return "",false}
    b,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return "",false}
    switch b.Kind(){
    case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:
        return "a.0.cmp(&b.0)",true
    case types.Float32,types.Float64:
        return "if a.0.is_nan() { if b.0.is_nan() { std::cmp::Ordering::Equal } else { std::cmp::Ordering::Less } } else if b.0.is_nan() { std::cmp::Ordering::Greater } else if a.0 < b.0 { std::cmp::Ordering::Less } else if a.0 > b.0 { std::cmp::Ordering::Greater } else { std::cmp::Ordering::Equal }",true
    }
    return "",false
}
func typedIRFmtSortedKey(t types.Type)bool{
    _,ok:=typedIRFmtKeyComparator(t);return ok
}
func typedIRFmtChildMethods(t types.Type)bool{
    // Detect a possible child method before considering its ordinary
    // underlying value. Strict aggregate proof still refuses these;
    // the separate nested-method proof may authorize an exact callback.
    set:=types.NewMethodSet(t)
    for i:=0;i<set.Len();i++{
        m,_:=set.At(i).Obj().(*types.Func);if m==nil{return true}
        if m.Name()=="Format"{return true}
        if m.Name()=="Error"||m.Name()=="String"{
            sig,_:=set.At(i).Type().(*types.Signature)
            if sig!=nil&&sig.Params().Len()==0&&sig.Results().Len()==1&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){return true}
        }
    }
    return false
}
func typedIRFmtOrdinaryAggregateSpec(spec *typedIRFmtSpec)bool{
    return spec==nil||(spec.verb=='v'&&spec.flags&^irFmtPlus==0&&spec.width == -1&&spec.precision == -1)
}
// The top-level ordinary pointer case is not the nested aggregate
// predicate: Go fmt dereferences only a nonnil pointer to an aggregate
// at the top level (and prefixes '&'). This first profile covers the
// exact unnamed pointer to a struct or array with the existing static
// ordinary children, never pointer addresses or a callback.
func typedIRFmtPlainPointerAggregate(t types.Type)(types.Type,bool){
    if t==nil{return nil,false}
    pointer,ok:=types.Unalias(t).(*types.Pointer)
    if !ok{return nil,false}
    elem:=pointer.Elem()
    switch elem.Underlying().(type){case *types.Struct,*types.Array:default:return nil,false}
    // Bound the expanded formatter tree before even the existing
    // recursive static proof or child method walks. Shared type DAG
    // edges count separately because emitted Rust repeats each field.
    if !typedIRFmtPointerExpansionBounded(elem)||typedIRFmtChildMethods(t)||
        typedIRFmtChildMethods(elem)||!typedIRFmtOrdinaryAggregateSupported(elem){return nil,false}
    return elem,true
}
const typedIRFmtPointerExpansionNodes=256
const typedIRFmtPointerExpansionDepth=16

func typedIRFmtPointerExpansionBounded(root types.Type)bool{
    remaining:=typedIRFmtPointerExpansionNodes
    active:=map[types.Type]bool{}
    var visit func(types.Type,int)bool
    visit=func(t types.Type,depth int)bool{
        if t==nil||remaining==0||depth>typedIRFmtPointerExpansionDepth{return false}
        remaining--
        t=types.Unalias(t)
        if active[t]{return false}
        if typedIRFmtDefaultScalar(t){return true}
        active[t]=true;defer delete(active,t)
        switch k:=t.Underlying().(type){
        case *types.Struct:
            for j:=0;j<k.NumFields();j++{if !visit(k.Field(j).Type(),depth+1){return false}}
            return true
        case *types.Array:return visit(k.Elem(),depth+1)
        case *types.Slice:return visit(k.Elem(),depth+1)
        case *types.Map:return typedIRFmtSortedKey(k.Key())&&visit(k.Key(),depth+1)&&visit(k.Elem(),depth+1)
        }
        return false
    }
    return visit(root,0)
}

func typedIRFmtPlainPointerSpec(spec *typedIRFmtSpec)bool{
    return spec==nil||(spec.verb=='v'&&spec.flags==0&&spec.width==-1&&spec.precision==-1)
}
func typedIRFmtPlainPointerProgram(p *IRProgram)bool{
    if !typedIRChannelOrdinaryOwnership(p)||p.Entry==0||p.Function(p.Entry)==nil||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil{return false}
    // The ordinary Rc pointer representation is the only carrier
    // authorized by this first receipt. Any actual worker formation
    // keeps the old unsupported formatting path.
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0{return false}
        for _,b:=range f.Blocks{for _,op:=range b.Instrs{
            if op.Op==IRGo||op.Op==IRGoClosure||op.Op==IRGoMethod||op.Op==IRGoIndirect{return false}
        }}
    }
    return true
}
// The final interface inventory validates the selected function graph
// before its native fmt proofs, and any subsequent graph expansion
// rebuilds the inventory and planner. A pointer demand belongs only
// to this exact planner and never authorizes an arbitrary boxed type.
func(q *typedIRInterfacePlanner) provePlainPointerAggregate(actual *typedIRDynamicType)bool{
    if q==nil||actual==nil||actual.ID==0||actual.Go==nil{return false}
    if _,ok:=types.Unalias(actual.Go).(*types.Pointer);!ok{return false}
    // A nonordinary/capsule planner must leave all three proof fields
    // inert; even a refused attempt cannot become a provider fact.
    if !typedIRChannelOrdinaryOwnership(q.program)||q.fmtConcreteAlready(actual.Go)!=actual{return false}
    if q.fmtPlainPointerRoots[actual.ID]!=nil{return true}
    elem,ok:=typedIRFmtPlainPointerAggregate(actual.Go)
    if !ok{return false}
    if !q.fmtPlainPointerScanned{
        q.fmtPlainPointerScanned=true
        q.fmtPlainPointerOrdinary=typedIRFmtPlainPointerProgram(q.program)
    }
    if !q.fmtPlainPointerOrdinary{return false}
    if q.fmtPlainPointerRoots==nil{q.fmtPlainPointerRoots=map[IRTypeID]types.Type{}}
    q.fmtPlainPointerRoots[actual.ID]=elem
    return true
}
func(q *typedIRInterfacePlanner) fmtPlainPointerAggregateProved(p *IRProgram,t types.Type)(types.Type,bool){
    if q==nil||q.program!=p||q.inventoryPending||!q.fmtPlainPointerScanned||!q.fmtPlainPointerOrdinary||t==nil{return nil,false}
    if _,ok:=types.Unalias(t).(*types.Pointer);!ok{return nil,false}
    actual:=q.fmtConcreteAlready(t)
    if actual==nil{return nil,false}
    elem:=q.fmtPlainPointerRoots[actual.ID]
    return elem,elem!=nil
}

func typedIRFmtOrdinaryAggregateSupported(t types.Type)bool{
    if t==nil{return false}
    switch t.Underlying().(type){case *types.Struct,*types.Array,*types.Slice,*types.Map:default:return false}
    return typedIRFmtStaticDefault(t,false,map[types.Type]bool{})
}
func typedIRFmtStaticDefault(t types.Type,child bool,active map[types.Type]bool)bool{
    t=types.Unalias(t)
    if active[t]{return false} // recursive reference-shaped aggregate held
    if child&&typedIRFmtChildMethods(t){return false}
    if typedIRFmtDefaultScalar(t){return true}
    active[t]=true;defer delete(active,t)
    switch k:=t.Underlying().(type){
    case *types.Array:return typedIRFmtStaticDefault(k.Elem(),true,active)
    case *types.Slice:return typedIRFmtStaticDefault(k.Elem(),true,active)
    case *types.Struct:
        for i:=0;i<k.NumFields();i++{
            if !typedIRFmtStaticDefault(k.Field(i).Type(),true,active){return false}
        }
        return true
    case *types.Map:
        return typedIRFmtSortedKey(k.Key())&&
            typedIRFmtStaticDefault(k.Key(),true,active)&&
            typedIRFmtStaticDefault(k.Elem(),true,active)
    }
    // No pointer-address, dynamic interface child, channel or function
    // representation is guessed, even for an ordinary default verb.
    return false
}

func typedIRFmtScalarAtom(t types.Type,ref string)(string,bool){
    b,ok:=t.Underlying().(*types.Basic);if !ok{return "",false}
    var variant,value string
    switch b.Kind(){
    case types.Bool:variant="Bool";value="*("+ref+")"
    case types.String:variant="Text";value="(*("+ref+")).clone()"
    case types.Int,types.Int8,types.Int16,types.Int32,types.Int64:variant="Signed";value="*("+ref+") as i64"
    case types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:variant="Unsigned";value="*("+ref+") as u64"
    case types.Float32:variant="Float32";value="*("+ref+")"
    case types.Float64:variant="Float64";value="*("+ref+")"
    default:return "",false
    }
    return "crate::go_interface::ScalarAtom::"+variant+"("+value+")",true
}

// Return an expression over the actual typed Rust value reference. The
// callback is attached to the genuine concrete interface box. The
// strict path uses only static scalar/aggregate data. The separate
// proved nested-method path invokes its actual copied child receiver
// only after load/snapshot, never while a collection is borrowed.
func (e *irRustEmitter) aggregateFmtExpression(t types.Type,ref string,depth int,active map[types.Type]bool)(string,error){
    return e.aggregateFmtExpressionMode(t,ref,depth,active,false,true)
}
func (e *irRustEmitter) aggregateFmtExpressionMode(t types.Type,ref string,depth int,active map[types.Type]bool,nested,visible bool)(string,error){
    if nested&&depth>0&&typedIRFmtChildMethods(t){
        if !visible{return "",fmt.Errorf("unproved hidden nested ordinary formatter")}
        expression,err:=e.fmtNestedMethodExpression(t,ref);if err!=nil{return "",err}
        return expression,nil
    }
    if atom,ok:=typedIRFmtScalarAtom(t,ref);ok{return "crate::go_fmt_scalar::aggregate_scalar("+atom+", spec)",nil}
    t=types.Unalias(t)
    if active[t]{return "",fmt.Errorf("recursive aggregate default format is not yet implemented")}
    active[t]=true;defer delete(active,t)
    out:=fmt.Sprintf("fmt_out_%d",depth)
    index:=fmt.Sprintf("fmt_index_%d",depth)
    item:=fmt.Sprintf("fmt_item_%d",depth)
    good:=func(x string)string{return "Ok::<Vec<u8>,crate::go_fmt_scalar::ScalarFormatFault>("+x+")"}
    switch k:=t.Underlying().(type){
    case *types.Struct:
        parts:=[]string{"let mut "+out+"=vec![b'{'];"}
        for i:=0;i<k.NumFields();i++{
            f:=k.Field(i)
            child,err:=e.aggregateFmtExpressionMode(f.Type(),"&("+ref+")."+irInterfaceField(i,f),depth+1,active,nested,visible&&f.Exported());if err!=nil{return "",err}
            if i!=0{parts=append(parts,out+".push(b' ');")}
            if f.Name()!=""{
                parts=append(parts,"if spec.verbose_fields() { "+out+".extend_from_slice(&"+irByteString(f.Name())+"); "+out+".push(b':'); }")
            }
            parts=append(parts,out+".extend(("+child+")?);")
        }
        parts=append(parts,out+".push(b'}');",good(out))
        return "{ "+strings.Join(parts," ")+" }",nil
    case *types.Array,*types.Slice:
        var element types.Type
        if a,ok:=k.(*types.Array);ok{element=a.Elem()}else{element=k.(*types.Slice).Elem()}
        child,err:=e.aggregateFmtExpressionMode(element,"&"+item,depth+1,active,nested,visible);if err!=nil{return "",err}
        return fmt.Sprintf("{ let mut %s = vec![b'[']; for %s in 0..(%s).len() { if %s != 0 { %s.push(b' '); } let %s = (%s).get(%s); %s.extend((%s)?); } %s.push(b']'); %s }",out,index,ref,index,out,item,ref,index,out,child,out,good(out)),nil
    case *types.Map:
        comparator,ok:=typedIRFmtKeyComparator(k.Key());if !ok{return "",fmt.Errorf("typed map fmt key order is not implemented for %s",k.Key())}
        key,value:=fmt.Sprintf("fmt_key_%d",depth),fmt.Sprintf("fmt_value_%d",depth)
        a,err:=e.aggregateFmtExpressionMode(k.Key(),"&"+key,depth+1,active,nested,visible);if err!=nil{return "",err}
        b,err:=e.aggregateFmtExpressionMode(k.Elem(),"&"+value,depth+1,active,nested,visible);if err!=nil{return "",err}
        pairs:=fmt.Sprintf("fmt_pairs_%d",depth)
        // Real Go fmt snapshot sorting, independent of arbitrary range
        // order except lawful comparison ties (e.g. distinct NaN keys).
        // sort_by is stable, matching the sampled permitted Go range.
        return fmt.Sprintf("{ let mut %s: Vec<_> = (%s).range().collect(); %s.sort_by(|a,b| %s); let mut %s=b\"map[\".to_vec(); for (%s,(%s,%s)) in %s.into_iter().enumerate() { if %s != 0 { %s.push(b' '); } %s.extend((%s)?); %s.push(b':'); %s.extend((%s)?); } %s.push(b']'); %s }",pairs,ref,pairs,comparator,out,index,key,value,pairs,index,out,out,a,out,out,b,out,good(out)),nil
    }
    return "",fmt.Errorf("typed aggregate fmt for %s is not implemented",t)
}
