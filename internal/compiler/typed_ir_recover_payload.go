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
    if s==nil||e.p==nil||s.program!=e.p||e.fn==nil||e.p.Function(e.fn.Symbol)!=e.fn||
        id==0||int(id)>=len(e.p.Types)||e.p.Types[id].Go==nil{return false}
    projection:=s.errorProjections[e.fn]
    if projection==nil{return false}
    if projection.comma!=nil{
        return e.interfaces!=nil&&projection.comma.typ!=nil&&types.Identical(e.p.Types[id].Go,projection.comma.typ)
    }
    return types.Identical(e.p.Types[id].Go,types.Universe.Lookup("error").Type())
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
    if len(i.Inputs)!=1||len(i.Places)!=0||i.Callee!=0||
        !s.recoveryErrorType(e,valueType(projection.errorValue))||
        !types.Identical(typ(projection.messageValue),types.Typ[types.String]){return fail()}
    if comma:=projection.comma;comma!=nil{
        if e.interfaces==nil||comma.typ==nil||!typedIRRecoverRuntimeErrorCommaOKCurrent(e.p,e.interfaces,projection)||
            comma.errorSlot==0||comma.okSlot==0||comma.errorSlot==comma.okSlot||comma.receiver==0||comma.ok==0||
            !types.Identical(typ(projection.errorValue),comma.typ)||!types.Identical(typ(comma.receiver),comma.typ)||
            !types.Identical(typ(comma.ok),types.Typ[types.Bool]){return fail()}
        if k==projection.assertion{
            if !reflect.DeepEqual(i,projection.assertionOp)||i.Op!=IRTypeAssert||len(i.Results)!=2||
                !s.observation(e,valueType(i.Inputs[0]))||i.Results[0]!=projection.errorValue||i.Results[1]!=comma.ok{return fail()}
            return e.callableAssign(i,e.value(i.Inputs[0])+".assert_runtime_error()")
        }
        if k==projection.errorCall{
            interfaceType,ok:=comma.typ.Underlying().(*types.Interface)
            if !ok{return fail()}
            interfaceType.Complete()
            var errorMethod *types.Func
            for j:=0;j<interfaceType.NumMethods();j++{m:=interfaceType.Method(j);if m.Name()=="Error"{if errorMethod!=nil{return fail()};errorMethod=m}}
            if errorMethod==nil||!reflect.DeepEqual(i,projection.errorCallOp)||i.Op!=IRCallInterface||len(i.Results)!=1||
                i.Receiver!=IRReceiverInterface||i.Inputs[0]!=comma.receiver||i.Results[0]!=projection.messageValue||
                i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols)||e.p.Symbols[i.Symbol].Object!=errorMethod{return fail()}
            return e.value(i.Results[0])+" = "+e.value(i.Inputs[0])+".error_text();\n",nil
        }
        return fail()
    }
    if len(i.Results)!=1{return fail()}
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
    case typedIRRecoverInterfaceMissingMethod:
        asserted,ok:=checkedName(proof.asserted,proof.assertedName)
        method,missing:=typedIRRecoverUniqueMissingMethod(proof.dynamic,proof.asserted)
        if !ok||!missing||method==nil||method!=proof.missingMethod||proof.dynamicName==proof.assertedName||
            types.Identical(proof.dynamic,proof.asserted)||i.Op!=IRTypeAssert||len(i.Inputs)!=1||len(i.Results)!=1||
            len(i.Places)!=0||!isAny(i.Inputs[0])||!types.Identical(typ(i.Results[0]),proof.asserted){return fail()}
        name:=method.Name()
        if len(name)==0||len(name)>128{return fail()}
        for _,ch:=range name{if !(ch>='a'&&ch<='z'||ch>='A'&&ch<='Z'||ch>='0'&&ch<='9'||ch=='_'){return fail()}}
        expression="crate::go_recover::recover_interface_missing_method("+dynamic+", "+asserted+", "+strconv.Quote(name)+")"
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
