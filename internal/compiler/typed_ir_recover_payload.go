package compiler

import (
    "fmt"
    "go/types"
    "reflect"
    "go/token"
    "strconv"
)

// Only an independently sealed callback frame may lower the exact Go
// Universe error type to this private finite runtime-error observation.
// All ordinary Go interface lowering and old nilness-only recovery
// remain unchanged; there is no boxing or dynamic error identity grant.
func(s *typedIRRecoverPlan) recoveryErrorType(e irRustEmitter,id IRTypeID)bool{
    return s!=nil&&e.p!=nil&&s.program==e.p&&e.fn!=nil&&e.p.Function(e.fn.Symbol)==e.fn&&
        s.errorProjections[e.fn]!=nil&&id!=0&&int(id)<len(e.p.Types)&&e.p.Types[id].Go!=nil&&
        types.Identical(e.p.Types[id].Go,types.Universe.Lookup("error").Type())
}

func(e irRustEmitter) recoverErrorObservationInstruction(k typedIRRecoverSite,i IRInstr)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("different exact prepared runtime error observation")}
    s:=e.recoverPlan
    if s==nil||e.p==nil||e.fn==nil||s.program!=e.p||k.owner!=e.fn||s.site(e)!=k||
        !typedIRRecoverExactInstruction(e.p,k,i){return fail()}
    projection:=s.errorProjectionSites[k]
    if projection==nil||s.errorProjections[e.fn]!=projection||
        projection.assertion==projection.errorCall||projection.assertion.owner!=e.fn||projection.errorCall.owner!=e.fn||
        s.errorProjectionSites[projection.assertion]!=projection||s.errorProjectionSites[projection.errorCall]!=projection||
        !typedIRRecoverExactInstruction(e.p,projection.assertion,projection.assertionOp)||
        !typedIRRecoverExactInstruction(e.p,projection.errorCall,projection.errorCallOp){return fail()}
    valueType:=func(v IRValueID)IRTypeID{
        if v==0||int(v)>=len(e.fn.Values)||e.fn.Values[v].ID!=v{return 0}
        return e.fn.Values[v].Type
    }
    typ:=func(v IRValueID)types.Type{
        id:=valueType(v);if id==0||int(id)>=len(e.p.Types){return nil};return e.p.Types[id].Go
    }
    if len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Callee!=0||
        !s.recoveryErrorType(e,valueType(projection.errorValue))||
        !types.Identical(typ(projection.messageValue),types.Typ[types.String]){return fail()}
    if k==projection.assertion{
        if !reflect.DeepEqual(i,projection.assertionOp)||i.Op!=IRTypeAssert||
            !s.observation(e,valueType(i.Inputs[0]))||i.Results[0]!=projection.errorValue{return fail()}
        return e.value(i.Results[0])+" = "+e.value(i.Inputs[0])+".assert_error();\n",nil
    }
    if k==projection.errorCall{
        errorType:=types.Universe.Lookup("error").Type().Underlying().(*types.Interface).Complete()
        if errorType.NumMethods()!=1||!reflect.DeepEqual(i,projection.errorCallOp)||i.Op!=IRCallInterface||
            i.Receiver!=IRReceiverInterface||i.Inputs[0]!=projection.errorValue||i.Results[0]!=projection.messageValue||
            i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols)||e.p.Symbols[i.Symbol].Object!=errorType.Method(0){return fail()}
        return e.value(i.Results[0])+" = "+e.value(i.Inputs[0])+".error_text();\n",nil
    }
    return fail()
}

// The planner authenticates each finite dynamic object and its
// evaluated operands. This emitter is only the final exact checked
// site join to the same private runtime-error carrier; no general
// interface identity, host panic conversion, or interface dispatch.
func(e irRustEmitter) recoverInterfaceTrapInstruction(k typedIRRecoverSite,i IRInstr)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("different exact prepared finite interface runtime-error trap")}
    s:=e.recoverPlan
    if s==nil||e.p==nil||e.fn==nil||s.program!=e.p||k.owner!=e.fn||s.site(e)!=k||
        !typedIRRecoverExactInstruction(e.p,k,i){return fail()}
    proof:=s.interfaceTrapSites[k]
    if proof==nil||proof.site!=k||!reflect.DeepEqual(i,proof.instruction)||!typedIRRecoverExactInstruction(e.p,k,proof.instruction)||
        proof.dynamic==nil{return fail()}
    checkedName:=func(t types.Type,want string)(string,bool){
        name,ok:=typedIRRecoverInterfaceTypeName(t)
        if !ok||name==""||name!=want||len(name)>128{return "",false}
        // Initial canonical runtime spellings are ASCII concrete basic
        // and package-qualified nominal names. Avoid any host string
        // escape or same-spelling different-scope assertion claim.
        for _,ch:=range name{
            if !(ch>='a'&&ch<='z'||ch>='A'&&ch<='Z'||ch>='0'&&ch<='9'||ch=='_'||ch=='.'){return "",false}
        }
        return strconv.Quote(name),true
    }
    if proof.kind==typedIRRecoverInterfaceMissingMethod{
        missing:=proof.missing
        if missing==nil||i.Op!=IRTypeAssert||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||
            !types.Identical(proof.dynamic,missing.concrete)||!types.Identical(proof.asserted,missing.target)||
            proof.dynamicName!=missing.concreteName||proof.assertedName!=missing.targetName{return fail()}
        typ:=func(v IRValueID)types.Type{
            if v==0||int(v)>=len(e.fn.Values)||e.fn.Values[v].ID!=v{return nil}
            id:=e.fn.Values[v].Type;if id==0||int(id)>=len(e.p.Types){return nil};return e.p.Types[id].Go
        }
        if !types.Identical(typ(i.Inputs[0]),missing.source)||!types.Identical(typ(i.Results[0]),missing.target){return fail()}
        actual,ok:=typedIRRecoverKnownMissingMethod(e.p,e.interfaces,e.p.SourcePackage(e.fn.Package),missing.concrete,missing.source,missing.target)
        if !ok||!reflect.DeepEqual(missing,&actual){return fail()}
        // The first rule is exact checked package-qualified named types
        // and one exported method. Restrict literal spelling to ASCII.
        for _,name:=range []string{missing.concreteName,missing.targetName,missing.missing}{
            if name==""||len(name)>128{return fail()}
            for _,ch:=range name{if !(ch>='a'&&ch<='z'||ch>='A'&&ch<='Z'||ch>='0'&&ch<='9'||ch=='_'||ch=='.'||ch=='*'){return fail()}}
        }
        expression:="crate::go_recover::recover_missing_interface_method("+strconv.Quote(missing.concreteName)+", "+strconv.Quote(missing.targetName)+", "+strconv.Quote(missing.missing)+")"
        return e.value(i.Results[0])+" = "+expression+";\n",nil
    }
    dynamic,ok:=checkedName(proof.dynamic,proof.dynamicName);if !ok{return fail()}
    any:=types.Universe.Lookup("any");if any==nil{return fail()}
    typ:=func(v IRValueID)types.Type{
        if v==0||int(v)>=len(e.fn.Values)||e.fn.Values[v].ID!=v{return nil}
        id:=e.fn.Values[v].Type
        if id==0||int(id)>=len(e.p.Types){return nil};return e.p.Types[id].Go
    }
    isAny:=func(v IRValueID)bool{return types.Identical(typ(v),any.Type())}
    var expression string
    switch proof.kind{
    case typedIRRecoverInterfaceAssertion:
        asserted,ok:=checkedName(proof.asserted,proof.assertedName)
        if !ok||proof.dynamicName==proof.assertedName||types.Identical(proof.dynamic,proof.asserted)||i.Op!=IRTypeAssert||
            len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||!isAny(i.Inputs[0])||!types.Identical(typ(i.Results[0]),proof.asserted){return fail()}
        expression="crate::go_recover::recover_interface_assertion("+dynamic+", "+asserted+")"
    case typedIRRecoverInterfaceEquality:
        if proof.asserted!=nil||proof.assertedName!=""||types.Comparable(proof.dynamic)||i.Op!=IRBinary||
            (i.Token!=token.EQL&&i.Token!=token.NEQ)||len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0||
            !isAny(i.Inputs[0])||!isAny(i.Inputs[1])||(!types.Identical(typ(i.Results[0]),types.Typ[types.Bool])&&!types.Identical(typ(i.Results[0]),types.Typ[types.UntypedBool])){return fail()}
        expression="crate::go_recover::recover_uncomparable_equality("+dynamic+")"
    case typedIRRecoverInterfaceMapKey:
        if proof.asserted!=nil||proof.assertedName!=""||types.Comparable(proof.dynamic)||i.Op!=IRStore||
            len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0||i.Places[0]==0||int(i.Places[0])>=len(e.fn.Places){return fail()}
        pl:=e.fn.Places[i.Places[0]]
        base:=typ(pl.Base);if base==nil{return fail()}
        m,ok:=types.Unalias(base).Underlying().(*types.Map)
        if !ok||pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||
            !types.Identical(m.Key(),any.Type())||!isAny(pl.Index)||!types.Identical(typ(i.Inputs[0]),m.Elem()){return fail()}
        return "crate::go_recover::recover_unhashable_map_key("+dynamic+");\n",nil
    default:return fail()
    }
    return e.value(i.Results[0])+" = "+expression+";\n",nil
}
