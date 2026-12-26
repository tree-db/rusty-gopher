package compiler

import (
    "fmt"
    "go/types"
)

// Go1.26.3 default amd64 unsigned float conversions are not a Rust
// saturating float cast. The byte and 16-bit operations use the same
// signed 32-bit CVTT intermediate as the qualified signed conversions,
// then keep the low bits. The pinned compiler's default flag.go sets
// ConvertHash to the nonnil quiet-disable ("qn") matcher. Its old u32
// path uses signed 64-bit conversion then truncates to 32 bits. The
// old u64/uint/uintptr path keeps the signed low branch (including negative
// modulo results); its high branch subtracts the cutoff at source
// precision, converts to signed 64 bits and sets the high bit.
func typedIRAMD64UnsignedFloatCode(src,dst types.BasicKind,a,b,x string)(string,bool){
    if !(src==types.Float32&&a=="f32"||src==types.Float64&&a=="f64"){return "",false}
    var signedKind types.BasicKind
    var signed,cutoff,high string
    switch dst{
    case types.Uint8,types.Uint16:
        want:="u8";if dst==types.Uint16{want="u16"}
        if b!=want{return "",false}
        code,ok:=typedIRAMD64SignedFloatCode(src,types.Int32,a,"i32",x)
        if !ok{return "",false}
        return "("+code+" as "+b+")",true
    case types.Uint32:
        if b!="u32"{return "",false}
        code,ok:=typedIRAMD64SignedFloatCode(src,types.Int64,a,"i64",x)
        if !ok{return "",false}
        return "("+code+" as "+b+")",true
    case types.Uint64,types.Uint,types.Uintptr:
        if b!="u64"{return "",false}
        signedKind,signed,cutoff,high=types.Int64,"i64","9223372036854775808.0"+a,"0x8000000000000000u64"
    default:
        return "",false
    }
    low,ok:=typedIRAMD64SignedFloatCode(src,signedKind,a,signed,"__rg_source")
    reduced,ok2:=typedIRAMD64SignedFloatCode(src,signedKind,a,signed,"__rg_reduced")
    if !ok||!ok2{return "",false}
    // Keep the source float width for comparison/subtraction; widening
    // the already reduced f32 to f64 inside the signed helper is exact.
    // Unordered NaN comparisons take the same high branch as Go.
    return fmt.Sprintf("{ let __rg_source = %s; let __rg_cutoff = %s; if __rg_source < __rg_cutoff { (%s) as %s } else { let __rg_reduced = __rg_source - __rg_cutoff; ((%s) as %s) | %s } }",
        x,cutoff,low,b,reduced,b,high),true
}

func(e irRustEmitter) checkedUnsignedFloatConvert(from,to IRTypeID,a,b,x string)(string,bool,error){
    s,err:=e.base(from);if err!=nil{return "",false,err}
    d,err:=e.base(to);if err!=nil{return "",false,err}
    if s.Kind!=IRTypeBasic||d.Kind!=IRTypeBasic{return "",false,nil}
    code,ok:=typedIRAMD64UnsignedFloatCode(s.Basic,d.Basic,a,b,x)
    if !ok{return "",false,nil}
    // This profile independently checks actual Go version, OS/arch,
    // effective GOAMD64, GOEXPERIMENT, flags and compiler debug settings.
    if !typedIRAMD64SignedFloatProfile(e.p){
        return "",true,fmt.Errorf("typed-ir dynamic unsigned float conversion requires default Go 1.26.3 Linux/amd64 target")
    }
    // The native compiler concretizes uintptr to u64 on an eight-byte
    // pointer target. Verify that width independently of the int width.
    if d.Basic==types.Uintptr&&e.p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8{
        return "",true,fmt.Errorf("typed-ir numeric uintptr conversion requires an eight-byte checked Go uintptr")
    }
    return code,true,nil
}
