package compiler

import (
    "fmt"
    "go/types"
    "reflect"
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
