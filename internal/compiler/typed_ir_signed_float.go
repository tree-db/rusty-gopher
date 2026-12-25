package compiler

import (
    "fmt"
    "go/types"
    "os"
)

// Go's nonconstant out-of-range float-to-integer result is target
// dependent. Support the pinned ordinary amd64 conversion instructions,
// not Rust's saturating out-of-range conversion. On this Go compiler's
// default conversion profile CVTTSS2SL/SQ and CVTTSD2SL/SQ truncate
// toward zero, or return the signed indefinite value (MinInt32/64).
// Smaller signed results truncate the resulting signed 32-bit word.
func typedIRAMD64SignedFloatProfile(p *IRProgram) bool {
    if p==nil||p.StockProfile==nil||p.GoSizes==nil||p.IntBits!=64||
        p.GoSizes.Sizeof(types.Typ[types.Int])!=8{return false}
    s:=p.StockProfile
    return s.GoVersion=="go1.26.3"&&s.GoOS=="linux"&&s.GoArch=="amd64"&&
        s.GoFlags==""&&s.GoAMD64=="v1"&&s.GoExperiment==""&&
        os.Getenv("GOCOMPILEDEBUG")==""&&os.Getenv("GOEXPERIMENT")==""
}

// No untyped constant is treated as a dynamic float here. Go's checked
// constant representability and ordinary IRConst folding are separate.
func typedIRAMD64SignedFloatCode(src,dst types.BasicKind,a,b,x string)(string,bool){
    if !(src==types.Float32&&a=="f32"||src==types.Float64&&a=="f64"){return "",false}
    var wide,lower,upper string
    switch dst{
    case types.Int8:
        if b!="i8"{return "",false}
        wide,lower,upper="i32","-2147483648.0f64","2147483648.0f64"
    case types.Int16:
        if b!="i16"{return "",false}
        wide,lower,upper="i32","-2147483648.0f64","2147483648.0f64"
    case types.Int32:
        if b!="i32"{return "",false}
        wide,lower,upper="i32","-2147483648.0f64","2147483648.0f64"
    case types.Int64,types.Int:
        if b!="i64"{return "",false}
        wide,lower,upper="i64","-9223372036854775808.0f64","9223372036854775808.0f64"
    default:return "",false
    }
    // f32 to f64 is exact. Comparisons reject NaN and infinities.
    // A negative number immediately below the lower bound that would
    // truncate to MinInt has the same result as the invalid sentinel.
    // Only use Rust's float cast within the signed hardware range.
    return fmt.Sprintf("{ let __rg_float = %s as f64; let __rg_wide = if __rg_float >= %s && __rg_float < %s { __rg_float as %s } else { %s::MIN }; __rg_wide as %s }",
        x,lower,upper,wide,wide,b),true
}

func(e irRustEmitter) checkedSignedFloatConvert(from,to IRTypeID,a,b,x string)(string,bool,error){
    s,err:=e.base(from);if err!=nil{return "",false,err}
    d,err:=e.base(to);if err!=nil{return "",false,err}
    if s.Kind!=IRTypeBasic||d.Kind!=IRTypeBasic{return "",false,nil}
    code,ok:=typedIRAMD64SignedFloatCode(s.Basic,d.Basic,a,b,x)
    if !ok{return "",false,nil}
    if !typedIRAMD64SignedFloatProfile(e.p){
        return "",true,fmt.Errorf("typed-ir dynamic signed float conversion requires default Go 1.26.3 Linux/amd64 target")
    }
    return code,true,nil
}
