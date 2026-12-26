package compiler

import (
    "fmt"
    "go/types"
)

// The provisional source candidate is only a channel with a real empty
// runtime interface element. No final Send permission exists until the
// actual complete entered program binds its finite concrete sites.
func typedIRSharedEmptyInterface(t types.Type)bool{
    if t==nil{return false}
    i,ok:=typedIRRuntimeInterface(t)
    return ok&&i.NumMethods()==0
}
func typedIRSharedCaptureCandidate(t types.Type)bool{
    if typedIRThreadValue(t,map[types.Type]bool{}){return true}
    if t==nil{return false}
    c,ok:=t.Underlying().(*types.Chan)
    return ok&&typedIRSharedEmptyInterface(c.Elem())
}
func typedIRContainsSharedInterface(t types.Type,seen map[types.Type]bool)bool{
    if t==nil||seen[t]{return false}
    seen[t]=true
    switch x:=t.Underlying().(type){
    case *types.Interface:return true
    case *types.Pointer:return typedIRContainsSharedInterface(x.Elem(),seen)
    case *types.Chan:return typedIRContainsSharedInterface(x.Elem(),seen)
    case *types.Array:return typedIRContainsSharedInterface(x.Elem(),seen)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if typedIRContainsSharedInterface(x.Field(j).Type(),seen){return true}}
    case *types.Tuple:
        for j:=0;j<x.Len();j++{if typedIRContainsSharedInterface(x.At(j).Type(),seen){return true}}
    }
    return false
}
func(s *typedIRSharedPointerPlan) permits(t types.Type,storage bool)bool{
    return s!=nil&&s.program!=nil&&(typedIRSharedCarrierValue(t,s.program.GoSizes,map[types.Type]bool{},storage,s.emptyInterface)||
        s.scalarSlices&&typedIRSharedScalarSliceCarrier(t,s.program.GoSizes,storage))
}

type typedIRSharedInterfaceSite struct{
    owner *IRFunction
    result IRValueID
}
type typedIRSharedInterfaceBinding struct{
    op IROp
    input,second IRValueID
    target IRTypeID
    dynamic IRTypeID
    nilBox,reuse bool
}
func(s *typedIRSharedPointerPlan) concreteInterfaceValue(q *typedIRInterfacePlanner,d *typedIRDynamicType,t types.Type)bool{
    if d==nil||d.ID==0||!types.Identical(d.Go,t)||typedIRContainsSharedInterface(d.Go,map[types.Type]bool{})||
        !typedIRSharedPointerValue(d.Go,s.program.GoSizes,map[types.Type]bool{},true){return false}
    count:=0
    for _,actual:=range q.dynamic{if actual==d{count++}}
    return count==1&&int(d.ID)<len(s.program.Types)&&types.Identical(s.program.Types[d.ID].Go,d.Go)
}
func(s *typedIRSharedPointerPlan) bindInterfaceSite(q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)bool{
    if s==nil||!s.emptyInterface||q==nil||q.program!=s.program||f==nil||s.program.Function(f.Symbol)!=f||
        len(i.Inputs)!=1||len(i.Results)==0||len(i.Results)>2||i.Type==0||int(i.Type)>=len(s.program.Types){return false}
    src,err:=irInterfaceValueType(s.program,f,i.Inputs[0]);if err!=nil{return false}
    dst:=s.program.Types[i.Type].Go
    result,err:=irInterfaceValueType(s.program,f,i.Results[0])
    if err!=nil||!types.Identical(result,dst){return false}
    b:=typedIRSharedInterfaceBinding{op:i.Op,input:i.Inputs[0],target:i.Type}
    if len(i.Results)==2{
        b.second=i.Results[1]
        okType,err:=irInterfaceValueType(s.program,f,b.second)
        if err!=nil{return false}
        basic,ok:=okType.Underlying().(*types.Basic)
        if !ok||basic.Kind()!=types.Bool{return false}
    }
    // This is a validation of a completed actual inventory, not a
    // second inventory-construction phase. A rejected alternative must
    // not intern any type/method or enroll a boxed dynamic descriptor.
    existing:=func(t types.Type,boxed bool)*typedIRDynamicType{
        if t==nil{return nil}
        var id IRTypeID
        for j,row:=range s.program.Types[1:]{
            if row.Go==nil||!types.Identical(row.Go,t){continue}
            if id!=0||row.ID!=IRTypeID(j+1){return nil};id=row.ID
        }
        if id==0{return nil}
        var found *typedIRDynamicType
        for _,d:=range q.dynamic{
            if d==nil||!types.Identical(d.Go,t){continue}
            if found!=nil{return nil};found=d
        }
        if !s.concreteInterfaceValue(q,found,t)||found.ID!=id||boxed&&!q.boxed[found.ID]{return nil}
        return found
    }
    if q.inventoryPending{return false}
    switch i.Op{
    case IRBox:
        if len(i.Results)!=1||!typedIRSharedEmptyInterface(dst)||!types.AssignableTo(src,dst){return false}
        if types.Identical(src,types.Typ[types.UntypedNil]){
            b.nilBox=true
        }else if _,ok:=typedIRRuntimeInterface(src);ok{
            if !typedIRSharedEmptyInterface(src){return false};b.reuse=true
        }else{
            d:=existing(types.Default(src),true);if d==nil{return false};b.dynamic=d.ID
        }
    case IRTypeAssert:
        if !typedIRSharedEmptyInterface(src)||typedIRContainsSharedInterface(dst,map[types.Type]bool{}){return false}
        iface,ok:=typedIRRuntimeInterface(src)
        if !ok||!types.AssertableTo(iface,dst){return false}
        d:=existing(dst,false);if d==nil{return false};b.dynamic=d.ID
    default:return false
    }
    key:=typedIRSharedInterfaceSite{owner:f,result:i.Results[0]}
    if _,exists:=s.interfaceSites[key];exists{return false}
    s.interfaceSites[key]=b
    return true
}

func(s *typedIRSharedPointerPlan) interfaceBinding(f *IRFunction,i IRInstr)(typedIRSharedInterfaceBinding,bool){
    var bad typedIRSharedInterfaceBinding
    if s==nil||!s.emptyInterface||f==nil||s.program.Function(f.Symbol)!=f||len(i.Inputs)!=1||len(i.Results)==0||len(i.Results)>2{return bad,false}
    key:=typedIRSharedInterfaceSite{owner:f,result:i.Results[0]}
    b,ok:=s.interfaceSites[key]
    if !ok||b.op!=i.Op||b.target!=i.Type||b.input!=i.Inputs[0]||
        (len(i.Results)==1&&b.second!=0)||(len(i.Results)==2&&b.second!=i.Results[1]){return bad,false}
    return b,true
}

func (e irRustEmitter) sharedInterfaceInstruction(i IRInstr)(string,bool,error){
    if e.parentHeader||e.sharedPointers==nil||!e.sharedPointers.emptyInterface{return "",false,nil}
    if code,handled,err:=e.sharedEqualInstruction(i);handled||err!=nil{return code,handled,err}
    if i.Op!=IRBox&&i.Op!=IRTypeAssert{return "",false,nil}
    b,ok:=e.sharedPointers.interfaceBinding(e.fn,i)
    if !ok{return "",true,fmt.Errorf("different actual finite shared interface site")}
    src:=e.value(b.input)
    if i.Op==IRBox{
        var expr string
        if b.nilBox{expr="crate::go_shared_empty_interface::SharedInterface::nil()"}else if b.reuse{expr="("+src+").clone()"}else{
            typ,err:=e.rustType(b.dynamic);if err!=nil{return "",true,err}
            id,ok:=e.memoryValueType(i.Inputs[0]);if !ok{return "",true,fmt.Errorf("missing actual shared box operand")}
            actual,err:=e.rustType(id);if err!=nil||actual!=typ{return "",true,fmt.Errorf("different shared dynamic physical value")}
            expr=fmt.Sprintf("crate::go_shared_empty_interface::SharedInterface::boxed::<%s>(%d, crate::go_shared_memory::SharedValue::go_copy(&%s))",typ,b.dynamic,src)
        }
        return e.value(i.Results[0])+" = "+expr+";",true,nil
    }
    ty,err:=e.rustType(b.dynamic);if err!=nil{return "",true,err}
    target,err:=e.rustType(i.Type);if err!=nil||target!=ty{return "",true,fmt.Errorf("different shared assertion physical value")}
    extract:=fmt.Sprintf("(%s).assert_concrete::<%s>(%d)",src,ty,b.dynamic)
    if len(i.Results)==1{
        // This complete ordinary scope owns no defer/recover/unwind.
        // A failed assertion must terminate the Go process with status2;
        // exact stack and dynamic panic text are not yet this owner's claim.
        return e.value(i.Results[0])+" = "+extract+".unwrap_or_else(|| { eprintln!(\"panic: Go shared interface type assertion failed\"); std::process::exit(2); });",true,nil
    }
    zero,err:=e.zero(i.Type);if err!=nil{return "",true,err}
    temp:=fmt.Sprintf("__rg_shared_assert_%d",i.Results[0])
    return fmt.Sprintf("{ let %s = %s; %s = %s.is_some(); %s = %s.unwrap_or_else(|| %s); }",temp,extract,e.value(i.Results[1]),temp,e.value(i.Results[0]),temp,zero),true,nil
}


// Equality follows actual Go value-comparison leaves. Pointer and
// channel identity never compare their payloads. The full referent
// containment helper remains authoritative for activation and boxing.
func typedIRSharedEqualityNeedsDynamic(t types.Type,seen map[types.Type]bool)bool{
    if t==nil{return true}
    if seen[t]{return false}
    seen[t]=true
    switch x:=types.Unalias(t).Underlying().(type){
    case *types.Interface:return true
    case *types.Pointer,*types.Chan,*types.Basic:return false
    case *types.Array:return typedIRSharedEqualityNeedsDynamic(x.Elem(),seen)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{
            if typedIRSharedEqualityNeedsDynamic(x.Field(j).Type(),seen){return true}
        }
        return false
    default:return true
    }
}

// A projected concrete pointer may hide an interface-bearing owning
// SharedPlace root despite its Go pointee having no interface. Boxing
// that pointer can retain its own root. Conservatively refuse address
// formation independent of later aliases/boxing. This is not a Go GC
// or general heap acyclicity proof.
func typedIRSharedAddressProjectionSafe(p *IRProgram,f *IRFunction,i IRInstr)bool{
    if p==nil||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRAddress||
        len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=1{return false}
    value,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil||value==nil{return false}
    pointer,ok:=types.Unalias(value).Underlying().(*types.Pointer)
    if !ok{return false}
    contains:=func(t types.Type)bool{return typedIRContainsSharedInterface(t,map[types.Type]bool{})}
    targetContains:=contains(pointer.Elem())
    seen:=map[IRPlaceID]bool{}
    id:=i.Places[0]
    for id!=0{
        if int(id)>=len(f.Places)||seen[id]{return false}
        seen[id]=true
        place:=f.Places[id]
        if place.ID!=id||place.Type==0||int(place.Type)>=len(p.Types)||p.Types[place.Type].ID!=place.Type{return false}
        actual:=p.Types[place.Type].Go
        if actual==nil{return false}
        if id==i.Places[0]&&!types.Identical(actual,pointer.Elem()){return false}
        if !targetContains&&contains(actual){return false}
        if place.Base!=0{
            if place.Parent!=0{return false}
            base,err:=irInterfaceValueType(p,f,place.Base);if err!=nil||base==nil{return false}
            if !targetContains&&contains(base){return false}
        }
        switch place.Kind{
        case IRPlaceSymbol:
            if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].ID!=place.Symbol||
                p.Symbols[place.Symbol].Type!=place.Type||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return false}
        case IRPlaceDeref:
            if place.Base==0||place.Parent!=0||place.Symbol!=0||place.Index!=0||len(place.Field)!=0{return false}
        case IRPlaceIndex:
            if (place.Parent==0)==(place.Base==0)||place.Symbol!=0||place.Index==0||len(place.Field)!=0{return false}
        case IRPlaceField:
            if (place.Parent==0)==(place.Base==0)||place.Symbol!=0||place.Index!=0||len(place.Field)!=1{return false}
        default:return false
        }
        id=place.Parent
    }
    return len(seen)!=0
}
