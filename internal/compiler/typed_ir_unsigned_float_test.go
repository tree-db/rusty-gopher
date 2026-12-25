package compiler

import (
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRAMD64UnsignedFloatConversionWidthAndProfile(t *testing.T) {
    for _,src:=range []struct{k types.BasicKind;a string}{{types.Float32,"f32"},{types.Float64,"f64"}}{
        for _,dst:=range []struct{k types.BasicKind;b string}{{types.Uint8,"u8"},{types.Uint16,"u16"}}{
            code,ok:=typedIRAMD64UnsignedFloatCode(src.k,dst.k,src.a,dst.b,"actual")
            if !ok||!strings.Contains(code,"actual as f64")||!strings.Contains(code,"i32::MIN")||
                !strings.Contains(code,"as "+dst.b)||strings.Contains(code,"__rg_cutoff"){
                t.Fatalf("different low-bit unsigned conversion: %s",code)
            }
        }
        code32,ok:=typedIRAMD64UnsignedFloatCode(src.k,types.Uint32,src.a,"u32","actual")
        if !ok||!strings.Contains(code32,"actual as f64")||!strings.Contains(code32,"i64::MIN")||
            !strings.Contains(code32,"as u32")||strings.Contains(code32,"__rg_cutoff"){
            t.Fatalf("different default old uint32 low-bit conversion: %s",code32)
        }
        for _,dst:=range []struct{k types.BasicKind;b,signed,cut,high string}{
            {types.Uint64,"u64","i64","9223372036854775808.0","0x8000000000000000u64"},
            {types.Uint,"u64","i64","9223372036854775808.0","0x8000000000000000u64"},
        }{
            code,ok:=typedIRAMD64UnsignedFloatCode(src.k,dst.k,src.a,dst.b,"actual")
            if strings.Contains(code,"__rg_source < 0.0"){t.Fatal("default quiet-disabled negative clamp admitted")}
            for _,marker:=range []string{"let __rg_source = actual",dst.cut+src.a,"__rg_source < __rg_cutoff",
                "__rg_source - __rg_cutoff",dst.signed+"::MIN",dst.high}{
                if !ok||!strings.Contains(code,marker){t.Fatalf("different width-sensitive unsigned conversion, missing %s: %s",marker,code)}
            }
        }
        for _,dst:=range []struct{k types.BasicKind;b string}{{types.Uintptr,"u64"},{types.Int32,"i32"},{types.Uint32,"u64"},{types.Uint64,"u32"}}{
            if _,ok:=typedIRAMD64UnsignedFloatCode(src.k,dst.k,src.a,dst.b,"actual");ok{t.Fatalf("unproved unsigned carrier admitted: %+v",dst)}
        }
    }
    if _,ok:=typedIRAMD64UnsignedFloatCode(types.UntypedFloat,types.Uint8,"f64","u8","actual");ok{t.Fatal("untyped constant admitted as dynamic unsigned")}
    t.Setenv("GOCOMPILEDEBUG","")
    t.Setenv("GOEXPERIMENT","")
    p:=&IRProgram{IntBits:64,GoSizes:types.SizesFor("gc","amd64"),
        StockProfile:&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"},
        Types:[]IRType{{},{ID:1,Go:types.Typ[types.Float64],Kind:IRTypeBasic,Basic:types.Float64},
            {ID:2,Go:types.Typ[types.Uint8],Kind:IRTypeBasic,Basic:types.Uint8}}}
    e:=irRustEmitter{p:p}
    if _,handled,err:=e.checkedUnsignedFloatConvert(1,2,"f64","u8","actual");!handled||err!=nil{t.Fatalf("default pinned unsigned profile refused: %v",err)}
    p.StockProfile.GoFlags="-gcflags=all=-d=converthash=y"
    if _,handled,err:=e.checkedUnsignedFloatConvert(1,2,"f64","u8","actual");!handled||err==nil{t.Fatal("alternate compiler conversion flags admitted")}
    p.StockProfile.GoFlags=""
    p.StockProfile.GoExperiment="different"
    if _,handled,err:=e.checkedUnsignedFloatConvert(1,2,"f64","u8","actual");!handled||err==nil{t.Fatal("unproved effective experiment admitted")}
}
