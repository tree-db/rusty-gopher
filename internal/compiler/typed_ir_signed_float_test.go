package compiler

import (
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRAMD64SignedFloatConversionProfileAndWidth(t *testing.T){
    t.Setenv("GOCOMPILEDEBUG","")
    t.Setenv("GOEXPERIMENT","")
    p:=&IRProgram{IntBits:64,GoSizes:types.SizesFor("gc","amd64"),
        StockProfile:&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}}
    if !typedIRAMD64SignedFloatProfile(p){t.Fatal("default pinned profile refused")}
    p.StockProfile.GoFlags="-gcflags=all=-d=converthash=y"
    if typedIRAMD64SignedFloatProfile(p){t.Fatal("alternate conversion flags admitted")}
    p.StockProfile.GoFlags=""
    p.StockProfile.GoArch="arm64"
    if typedIRAMD64SignedFloatProfile(p){t.Fatal("other architecture admitted")}
    p.StockProfile.GoArch="amd64"
    p.StockProfile.GoAMD64="v2"
    if typedIRAMD64SignedFloatProfile(p){t.Fatal("unproved AMD64 level admitted")}
    p.StockProfile.GoAMD64="v1"
    p.StockProfile.GoExperiment="different"
    if typedIRAMD64SignedFloatProfile(p){t.Fatal("effective persisted Go experiment admitted")}
    p.StockProfile.GoExperiment=""
    t.Setenv("GOCOMPILEDEBUG","converthash=y")
    if typedIRAMD64SignedFloatProfile(p){t.Fatal("alternate compiler debug environment admitted")}
    t.Setenv("GOCOMPILEDEBUG","")
    for _,tc:=range []struct{kind types.BasicKind;name,wide string}{
        {types.Int8,"i8","i32"},{types.Int16,"i16","i32"},{types.Int32,"i32","i32"},
        {types.Int64,"i64","i64"},{types.Int,"i64","i64"},
    }{
        for _,src:=range []struct{k types.BasicKind;a string}{{types.Float32,"f32"},{types.Float64,"f64"}}{
            got,ok:=typedIRAMD64SignedFloatCode(src.k,tc.kind,src.a,tc.name,"v")
            if !ok||!strings.Contains(got,"v as f64")||!strings.Contains(got,tc.wide+"::MIN")||
                !strings.Contains(got,"__rg_wide as "+tc.name){
                t.Fatalf("wrong checked conversion %v→%v: %q",src.k,tc.kind,got)
            }
        }
    }
    for _,k:=range []types.BasicKind{types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uint,types.Uintptr}{
        if _,ok:=typedIRAMD64SignedFloatCode(types.Float64,k,"f64","u64","v");ok{
            t.Fatalf("unsigned destination %v admitted",k)
        }
    }
    if _,ok:=typedIRAMD64SignedFloatCode(types.UntypedFloat,types.Int64,"f64","i64","v");ok{
        t.Fatal("untyped constant admitted as dynamic float")
    }
}
