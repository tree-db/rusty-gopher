package compiler

import (
    "go/ast"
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
            {types.Uintptr,"u64","i64","9223372036854775808.0","0x8000000000000000u64"},
        }{
            code,ok:=typedIRAMD64UnsignedFloatCode(src.k,dst.k,src.a,dst.b,"actual")
            if strings.Contains(code,"__rg_source < 0.0"){t.Fatal("default quiet-disabled negative clamp admitted")}
            for _,marker:=range []string{"let __rg_source = actual",dst.cut+src.a,"__rg_source < __rg_cutoff",
                "__rg_source - __rg_cutoff",dst.signed+"::MIN",dst.high}{
                if !ok||!strings.Contains(code,marker){t.Fatalf("different width-sensitive unsigned conversion, missing %s: %s",marker,code)}
            }
        }
        for _,dst:=range []struct{k types.BasicKind;b string}{{types.Uintptr,"u32"},{types.Int32,"i32"},{types.Uint32,"u64"},{types.Uint64,"u32"}}{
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


type typedIRWrongNumericUintptrSize struct{types.Sizes}
func(s typedIRWrongNumericUintptrSize) Sizeof(t types.Type) int64{
    if types.Identical(t,types.Typ[types.Uintptr]){return 4}
    return s.Sizes.Sizeof(t)
}

func TestTypedIRAMD64NumericUintptrUsesCheckedWidth(t *testing.T){
    t.Setenv("GOCOMPILEDEBUG","")
    t.Setenv("GOEXPERIMENT","")
    for _,src:=range []struct{k types.BasicKind; a string}{{types.Float32,"f32"},{types.Float64,"f64"}}{
        ptr,ok:=typedIRAMD64UnsignedFloatCode(src.k,types.Uintptr,src.a,"u64","actual")
        word,wordOK:=typedIRAMD64UnsignedFloatCode(src.k,types.Uint64,src.a,"u64","actual")
        if !ok||!wordOK||ptr!=word{t.Fatalf("different numeric uintptr conversion for %s: %s vs %s",src.a,ptr,word)}
    }
    sizes:=types.SizesFor("gc","amd64")
    p:=&IRProgram{IntBits:64,GoSizes:sizes,
        StockProfile:&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"},
        Types:[]IRType{{},{ID:1,Go:types.Typ[types.Float64],Kind:IRTypeBasic,Basic:types.Float64},
            {ID:2,Go:types.Typ[types.Uintptr],Kind:IRTypeBasic,Basic:types.Uintptr}}}
    e:=irRustEmitter{p:p}
    if _,handled,err:=e.checkedUnsignedFloatConvert(1,2,"f64","u64","actual");!handled||err!=nil{t.Fatalf("pinned numeric uintptr profile refused: %v",err)}
    p.GoSizes=typedIRWrongNumericUintptrSize{sizes}
    if !typedIRAMD64SignedFloatProfile(p){t.Fatal("control did not isolate uintptr width from int width")}
    if _,handled,err:=e.checkedUnsignedFloatConvert(1,2,"f64","u64","actual");!handled||err==nil||!strings.Contains(err.Error(),"eight-byte checked Go uintptr"){t.Fatal("mismatched checked uintptr width admitted")}
    p.GoSizes=sizes
    p.StockProfile.GoAMD64="v2"
    if _,handled,err:=e.checkedUnsignedFloatConvert(1,2,"f64","u64","actual");!handled||err==nil{t.Fatal("alternate target profile admitted")}
}

func TestTypedIRNumericUintptrConversionsUseCheckedCarrier(t *testing.T){
    t.Setenv("GOCOMPILEDEBUG","")
    t.Setenv("GOEXPERIMENT","")
    p:=lowerConcreteIRSource(t,`package main
type NumericWord uintptr
type WordAlias = NumericWord
type InputFloat float32
func plain32(v float32) uintptr {return uintptr(v)}
func named32(v InputFloat) NumericWord {return NumericWord(v)}
func generic32[T ~uintptr](v float32) T {return T(v)}
func generic64[T ~uintptr](v float64) T {return T(v)}
func main(){
    println(uint64(plain32(1.75)),uint64(named32(2.75)),uint64(generic32[uintptr](3.75)),uint64(generic64[WordAlias](4.75)))
}
`)
    p.GoSizes=types.SizesFor("gc","amd64")
    p.StockProfile=&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    q:=p.Packages[1].Source
    word:=q.Type.Scope().Lookup("NumericWord").Type()
    inputFloat:=q.Type.Scope().Lookup("InputFloat").Type()
    want:=map[string]struct{source,target types.Type; sourceKind types.BasicKind; rust string}{
        "plain32":{types.Typ[types.Float32],types.Typ[types.Uintptr],types.Float32,"f32"},
        "named32":{inputFloat,word,types.Float32,"f32"},
        "generic32":{types.Typ[types.Float32],types.Typ[types.Uintptr],types.Float32,"f32"},
        "generic64":{types.Typ[types.Float64],word,types.Float64,"f64"},
    }
    seen:=map[string]bool{}
    for _,f:=range p.Functions{
        obj,_:=p.Symbols[f.Symbol].Object.(*types.Func)
        if obj==nil{continue}
        name:=obj.Origin().Name()
        expected,ok:=want[name]
        if !ok{continue}
        if seen[name]||f.Decl==nil{t.Fatalf("unexpected checked function %s",name)}
        seen[name]=true
        sig:=p.Types[f.Signature]
        if len(sig.Params)!=1||len(sig.Results)!=1||
            !types.Identical(p.Types[sig.Params[0]].Go,expected.source)||
            !types.Identical(p.Types[sig.Results[0]].Go,expected.target){t.Fatalf("%s lost checked nominal source or target",name)}
        call:=f.Decl.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
        arg:=q.Info.Types[ast.Unparen(call.Args[0])]
        if arg.Value!=nil||!types.Identical(arg.Type,expected.source)||!q.Info.Types[call.Fun].IsType(){
            t.Fatalf("%s lost checked runtime conversion",name)
        }
        produced:=map[IRValueID]IROp{}
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{for _,v:=range op.Results{produced[v]=op.Op}}}
        emitter:=irRustEmitter{p:p,fn:f}
        conversions:=0
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{
            if op.Op!=IRConvert{continue}
            conversions++
            if len(op.Inputs)!=1||len(op.Results)!=1||produced[op.Inputs[0]]!=IRLoad||
                f.Values[op.Inputs[0]].Type!=sig.Params[0]||f.Values[op.Results[0]].Type!=sig.Results[0]{
                t.Fatalf("%s lost sampled runtime numeric conversion",name)
            }
            expectedCode,ok:=typedIRAMD64UnsignedFloatCode(expected.sourceKind,types.Uint64,expected.rust,"u64","actual")
            actualCode,err:=emitter.convert(sig.Params[0],sig.Results[0],"actual")
            if !ok||err!=nil||actualCode!=expectedCode{t.Fatalf("%s differs from identical native-width unsigned conversion: %s (%v)",name,actualCode,err)}
        }}
        if conversions!=1{t.Fatalf("%s conversion count = %d",name,conversions)}
    }
    if len(seen)!=len(want){t.Fatalf("missing checked numeric uintptr functions: %v",seen)}
}
