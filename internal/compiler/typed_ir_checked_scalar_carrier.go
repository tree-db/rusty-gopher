package compiler

// Checked integral/bool scalar carrier and constant value proof.
// Pure reusable source/type/target helper, independent of stock
// package initialization, callable selection, external adapters or
// any particular provider. Retains the existing exact conversion
// semantics and refuses unsupported scalar representations.

import (
    "fmt"
    "go/constant"
    "go/types"
    "strconv"
)

func typedIRStockConstScalarType(t types.Type,sizes types.Sizes) (string,int,bool,error) {
    if t==nil||sizes==nil{return "",0,false,fmt.Errorf("missing checked constant root scalar type")}
    basic,_:=t.Underlying().(*types.Basic)
    if basic==nil||basic.Info()&types.IsUntyped!=0{return "",0,false,fmt.Errorf("unproved checked constant root scalar")}
    switch basic.Kind(){
    case types.Bool:return "bool",0,false,nil
    case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
        types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64:
        width:=sizes.Sizeof(t)*8
        if width!=8&&width!=16&&width!=32&&width!=64{return "",0,false,fmt.Errorf("unrepresented actual constant root integer width")}
        unsigned:=basic.Info()&types.IsUnsigned!=0
        prefix:="i";if unsigned{prefix="u"}
        return fmt.Sprintf("%s%d",prefix,width),int(width),unsigned,nil
    }
    // Raw strings/floats and all pointer/reference-bearing types are
    // outside this first fixed value effect class. In particular,
    // uintptr is not a proof of ordinary represented address state.
    return "",0,false,fmt.Errorf("unrepresented constant root scalar type")
}

func typedIRStockConstScalar(v constant.Value,t types.Type,sizes types.Sizes) (string,error) {
    rt,bits,unsigned,err:=typedIRStockConstScalarType(t,sizes)
    if err!=nil{return "",err}
    if v==nil{return "",fmt.Errorf("missing actual checked initializer constant")}
    if rt=="bool"{
        if v.Kind()!=constant.Bool{return "",fmt.Errorf("different checked boolean root value")}
        return strconv.FormatBool(constant.BoolVal(v)),nil
    }
    iv:=constant.ToInt(v)
    if iv.Kind()!=constant.Int{return "",fmt.Errorf("different checked integral root value")}
    if unsigned{
        n,ok:=constant.Uint64Val(iv)
        if !ok||(bits<64&&n>=(uint64(1)<<uint(bits))){
            return "",fmt.Errorf("actual constant root unsigned value is not representable")
        }
        return strconv.FormatUint(n,10),nil
    }
    n,ok:=constant.Int64Val(iv)
    if !ok{return "",fmt.Errorf("actual constant root signed value is not representable")}
    if bits<64{
        bound:=int64(1)<<uint(bits-1)
        if n< -bound||n>=bound{return "",fmt.Errorf("actual constant root signed value exceeds its checked width")}
    }
    return strconv.FormatInt(n,10),nil
}

