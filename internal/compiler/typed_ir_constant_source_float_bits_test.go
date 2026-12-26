package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "testing"
)

func irTestSignedFloatConst(literal string, negative bool) constant.Value {
    v := constant.MakeFromLiteral(literal, token.FLOAT, 0)
    if negative {
        v = constant.UnaryOp(token.SUB, v, 0)
    }
    return v
}

func TestIRGoConstantFloatBitsCanonicalZero(t *testing.T) {
    for _, row := range []struct {
        literal string
        negative bool
        want uint32
    }{
        {"0x1p-151", true, 0},
        {"0x1p-150", true, 0},
        {"0x1p-149", true, 0x80000001},
        {"0x1p-149", false, 1},
        {"1.0", true, 0xbf800000},
    } {
        v := irTestSignedFloatConst(row.literal, row.negative)
        if got := irGoConstantFloat32Bits(v); got != row.want {
            t.Fatalf("float32 constant %v: got %08x, want %08x", v, got, row.want)
        }
    }
    for _, row := range []struct {
        literal string
        negative bool
        want uint64
    }{
        {"0x1p-1076", true, 0},
        {"0x1p-1075", true, 0},
        {"0x1p-1074", true, 0x8000000000000001},
        {"0x1p-1074", false, 1},
        {"1.0", true, 0xbff0000000000000},
    } {
        v := irTestSignedFloatConst(row.literal, row.negative)
        if got := irGoConstantFloat64Bits(v); got != row.want {
            t.Fatalf("float64 constant %v: got %016x, want %016x", v, got, row.want)
        }
    }
    if irGoConstantFloat32Bits(constant.MakeInt64(0)) != 0 || irGoConstantFloat64Bits(constant.MakeInt64(0)) != 0 {
        t.Fatal("integer-form float zero lost canonical bits")
    }
}

func TestTypedIRGenericFloatPreservesCheckedSourceWidth(t *testing.T) {
    p := lowerConcreteIRSource(t, `package main
type Wide float64
type Narrow float32
func sourceZero[T ~float64]() T {return T(-0x1p-1076)}
func sourceMin[T ~float64]() T {return T(-0x1p-1074)}
func narrowTiny[T ~float32]() T {return T(-0x1p-152)}
func narrowMid[T ~float32]() T {return T(0x1.0000010000000001p2)}
func dynamicNarrow[T ~float32](v float64) T {return T(v)}
func dynamicWide[T ~float64](v float64) T {return T(v)}
func main(){
    println(sourceZero[Wide]()==0, sourceMin[float64]()<0)
    println(narrowTiny[Narrow]()==0, narrowMid[float32]()==4)
    println(dynamicNarrow[float32](-0x1p-152)==0, dynamicWide[float64](-0x1p-1074)<0)
}
`)
    type expectation struct {
        sourceBits, convert string
        target types.Type
        dynamic bool
    }
    sourcePackage := p.Packages[1].Source
    want := map[string]expectation{
        "sourceZero": {"f64::from_bits(0x0000000000000000u64)", "x.clone()", sourcePackage.Type.Scope().Lookup("Wide").Type(), false},
        "sourceMin": {"f64::from_bits(0x8000000000000001u64)", "x.clone()", types.Typ[types.Float64], false},
        "narrowTiny": {"f64::from_bits(0xb670000000000000u64)", "(x as f32)", sourcePackage.Type.Scope().Lookup("Narrow").Type(), false},
        "narrowMid": {"f64::from_bits(0x4010000010000000u64)", "(x as f32)", types.Typ[types.Float32], false},
        "dynamicNarrow": {"", "(x as f32)", types.Typ[types.Float32], true},
        "dynamicWide": {"", "x.clone()", types.Typ[types.Float64], true},
    }
    seen := map[string]bool{}
    for _, f := range p.Functions {
        obj, _ := p.Symbols[f.Symbol].Object.(*types.Func)
        if obj == nil {
            continue
        }
        original, _ := obj.Origin().Type().(*types.Signature)
        if original == nil || original.TypeParams().Len() == 0 {
            continue
        }
        name := obj.Origin().Name()
        expected, ok := want[name]
        if !ok || seen[name] || f.Instance == 0 || f.Decl == nil {
            t.Fatalf("unexpected concrete checked function %s", name)
        }
        seen[name] = true
        sig := p.Types[f.Signature]
        if len(sig.Results) != 1 {
            t.Fatalf("%s missing result type", name)
        }
        targetID := sig.Results[0]
        if !types.Identical(p.Types[targetID].Go, expected.target) {
            t.Fatalf("%s lost instantiated target identity", name)
        }
        call := f.Decl.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
        info := sourcePackage.Info
        result := info.Types[call]
        dst := info.Types[call.Fun]
        arg := info.Types[ast.Unparen(call.Args[0])]
        if _, ok := types.Unalias(dst.Type).(*types.TypeParam); !ok || !dst.IsType() || result.Value != nil ||
            !types.Identical(result.Type, dst.Type) || !types.Identical(arg.Type, types.Typ[types.Float64]) {
            t.Fatalf("%s missing checked conversion/source width", name)
        }
        if (arg.Value == nil) != expected.dynamic {
            t.Fatalf("%s unexpected constant/runtime source", name)
        }
        emitter := irRustEmitter{p:p, fn:f}
        var sourceID, conversionInput IRValueID
        constants, conversions := 0, 0
        for _, block := range f.Blocks {
            for _, op := range block.Instrs {
                switch op.Op {
                case IRConst:
                    constants++
                    if expected.dynamic || len(op.Results) != 1 || op.Constant == nil ||
                        !types.Identical(p.Types[f.Values[op.Results[0]].Type].Go, arg.Type) ||
                        !constant.Compare(op.Constant, token.EQL, arg.Value) {
                        t.Fatalf("%s lost actual checked source constant", name)
                    }
                    sourceID = op.Results[0]
                    bits, err := emitter.constantExpr(f.Values[sourceID].Type, op.Constant)
                    if err != nil || bits != expected.sourceBits {
                        t.Fatalf("%s source bits = %q (%v), want %q", name, bits, err, expected.sourceBits)
                    }
                case IRConvert:
                    if op.Type != targetID || len(op.Inputs) != 1 || len(op.Results) != 1 || f.Values[op.Results[0]].Type != targetID {
                        t.Fatalf("%s lost actual conversion operand/result", name)
                    }
                    conversions++
                    conversionInput = op.Inputs[0]
                    sourceType := f.Values[conversionInput].Type
                    if !types.Identical(p.Types[sourceType].Go, arg.Type) {
                        t.Fatalf("%s conversion changed checked source width", name)
                    }
                    code, err := emitter.convert(sourceType, targetID, "x")
                    if err != nil || code != expected.convert {
                        t.Fatalf("%s conversion = %q (%v), want %q", name, code, err, expected.convert)
                    }
                }
            }
        }
        if conversions != 1 || (expected.dynamic && constants != 0) ||
            (!expected.dynamic && (constants != 1 || sourceID != conversionInput)) {
            t.Fatalf("%s source/convert path = %d/%d, source %v, input %v", name, constants, conversions, sourceID, conversionInput)
        }
    }
    if len(seen) != len(want) {
        t.Fatalf("checked instances %v, want %v", seen, want)
    }
}

func TestTypedIRConcreteFloatConstantSourceWidth(t *testing.T) {
    p := lowerConcreteIRSource(t, `package main
func direct32() float32 {var v float32 = -0x1p-151; return v}
func direct64() float64 {var v float64 = -0x1p-1076; return v}
func main(){println(direct32()==0, direct64()==0)}
`)
    for _, row := range []struct {
        name, bits string
        kind types.BasicKind
    }{
        {"direct32", "f32::from_bits(0x00000000u32)", types.Float32},
        {"direct64", "f64::from_bits(0x0000000000000000u64)", types.Float64},
    } {
        f := ordinaryIRFunction(t, p, row.name)
        emitter := irRustEmitter{p:p, fn:f}
        constants := 0
        for _, block := range f.Blocks {
            for _, op := range block.Instrs {
                if op.Op != IRConst {
                    continue
                }
                constants++
                if len(op.Results) != 1 || !types.Identical(p.Types[f.Values[op.Results[0]].Type].Go, types.Typ[row.kind]) {
                    t.Fatalf("%s lost checked concrete source width", row.name)
                }
                bits, err := emitter.constantExpr(f.Values[op.Results[0]].Type, op.Constant)
                if err != nil || bits != row.bits {
                    t.Fatalf("%s source constant bits = %q (%v), want %q", row.name, bits, err, row.bits)
                }
            }
        }
        if constants != 1 {
            t.Fatalf("%s constant count = %d", row.name, constants)
        }
    }
}
