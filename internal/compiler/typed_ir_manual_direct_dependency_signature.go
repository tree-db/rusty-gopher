package compiler

// Canonical resolved Go signature observations for the optional ordinary
// direct-dependency review only. These are checked source type identities,
// not manual ABI admission, layout, or transitive type-definition evidence.
import (
    "encoding/json"
    "fmt"
    "go/types"
)

const typedIRManualDependencySignatureDepth=128
const typedIRManualDependencySignatureNodes=4096

func typedIRManualDependencyResolvedSignatureSHA(sig *types.Signature)(string,error){
    if sig==nil{return "",fmt.Errorf("missing checked direct dependency signature")}
    remaining:=typedIRManualDependencySignatureNodes
    shape,err:=typedIRManualDependencyResolvedType(sig,map[types.Type]bool{},0,&remaining)
    if err!=nil{return "",err}
    raw,err:=json.Marshal([]any{"go2rust.direct-dependency-resolved-signature/v1",shape})
    if err!=nil{return "",err}
    return typedIRManualDigest(raw),nil
}

func typedIRManualDependencyResolvedTuple(tuple *types.Tuple,active map[types.Type]bool,depth int,remaining *int)([]any,error){
    values:=[]any{}
    if tuple==nil{return values,nil}
    for i:=0;i<tuple.Len();i++{
        v:=tuple.At(i)
        if v==nil{return nil,fmt.Errorf("missing checked direct dependency tuple type")}
        shape,err:=typedIRManualDependencyResolvedType(v.Type(),active,depth,remaining)
        if err!=nil{return nil,err}
        values=append(values,shape)
    }
    return values,nil
}

func typedIRManualDependencyResolvedType(t types.Type,active map[types.Type]bool,depth int,remaining *int)(any,error){
    fail:=func()(any,error){return nil,fmt.Errorf("unproved resolved direct dependency signature type")}
    // Count every expanded occurrence, not just unique type pointers:
    // a shared type DAG can otherwise build an exponential JSON tree.
    // A bound refusal never hashes a truncated shape.
    if t==nil||remaining==nil||*remaining<=0||depth>typedIRManualDependencySignatureDepth{return fail()}
    *remaining = *remaining - 1
    t=types.Unalias(t)
    if t==nil||active[t]{return fail()}
    active[t]=true
    defer delete(active,t)
    child:=func(value types.Type)(any,error){return typedIRManualDependencyResolvedType(value,active,depth+1,remaining)}
    switch x:=t.(type){
    case *types.Basic:
        kind:=x.Kind()
        if kind<=types.Invalid||int(kind)>=len(types.Typ)||types.Typ[kind]==nil||x.Info()&types.IsUntyped!=0{return fail()}
        return []any{"basic",types.Typ[kind].Name()},nil
    case *types.Named:
        origin:=x.Origin()
        if origin==nil||origin.Obj()==nil||x.Obj()!=origin.Obj(){return fail()}
        obj:=origin.Obj()
        if obj.IsAlias()||obj.Name()==""{return fail()}
        pkgPath:=""
        if obj.Pkg()==nil{
            if types.Universe.Lookup(obj.Name())!=obj{return fail()}
        }else{
            if obj.Pkg().Path()==""||obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{return fail()}
            pkgPath=obj.Pkg().Path()
        }
        args:=[]any{}
        if list:=x.TypeArgs();list!=nil{
            for i:=0;i<list.Len();i++{
                shape,err:=child(list.At(i));if err!=nil{return nil,err}
                args=append(args,shape)
            }
        }
        if len(args)!=typedIRParamLen(origin.TypeParams()){return fail()}
        // Nominal identity and checked actual type arguments only; the
        // underlying declaration is a separate type dependency.
        return []any{"named",pkgPath,obj.Name(),args},nil
    case *types.Pointer:
        elem,err:=child(x.Elem());if err!=nil{return nil,err}
        return []any{"pointer",elem},nil
    case *types.Slice:
        elem,err:=child(x.Elem());if err!=nil{return nil,err}
        return []any{"slice",elem},nil
    case *types.Array:
        if x.Len()<0{return fail()}
        elem,err:=child(x.Elem());if err!=nil{return nil,err}
        return []any{"array",x.Len(),elem},nil
    case *types.Map:
        key,err:=child(x.Key());if err!=nil{return nil,err}
        value,err:=child(x.Elem());if err!=nil{return nil,err}
        return []any{"map",key,value},nil
    case *types.Chan:
        direction:=""
        switch x.Dir(){case types.SendRecv:direction="both";case types.SendOnly:direction="send";case types.RecvOnly:direction="receive";default:return fail()}
        elem,err:=child(x.Elem());if err!=nil{return nil,err}
        return []any{"channel",direction,elem},nil
    case *types.Struct:
        fields:=[]any{}
        for i:=0;i<x.NumFields();i++{
            field:=x.Field(i)
            if field==nil||field.Name()==""{return fail()}
            pkgPath:=""
            if !field.Exported(){
                if field.Pkg()==nil||field.Pkg().Path()==""{return fail()}
                pkgPath=field.Pkg().Path()
            }
            shape,err:=child(field.Type());if err!=nil{return nil,err}
            fields=append(fields,[]any{field.Name(),pkgPath,field.Embedded(),[]byte(x.Tag(i)),shape})
        }
        return []any{"struct",fields},nil
    case *types.Interface:
        // No assumptions about arbitrary anonymous method/constraint
        // types. The genuinely empty checked method set is canonical.
        if !x.IsMethodSet()||x.NumMethods()!=0{return fail()}
        return []any{"empty-interface"},nil
    case *types.Signature:
        if x.Recv()!=nil||typedIRParamLen(x.TypeParams())!=0||typedIRParamLen(x.RecvTypeParams())!=0{return fail()}
        params,err:=typedIRManualDependencyResolvedTuple(x.Params(),active,depth+1,remaining);if err!=nil{return nil,err}
        results,err:=typedIRManualDependencyResolvedTuple(x.Results(),active,depth+1,remaining);if err!=nil{return nil,err}
        return []any{"signature",x.Variadic(),params,results},nil
    }
    return fail()
}
