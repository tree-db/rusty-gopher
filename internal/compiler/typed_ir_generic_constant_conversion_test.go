package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "testing"
)

func TestTypedIRGenericConstantDirectFloatPrecision(t *testing.T) {
    p := lowerConcreteIRSource(t, `package main
type Score float32
type Alias = Score
const near = 0x1.0000010000000001p0
const typed float64 = near
func above[T ~float32 | ~float64]() T {return T(0x1.0000010000000001p0)}
func named[T ~float32]() T {return T(near)}
func below[T ~float32]() T {return T(0x1.000000ffffffffffffp0)}
func tie[T ~float32]() T {return T(0x1.000001p0)}
func rounded[T ~float32]() T {return T(typed)}
func runtimeValue[T ~float32](x float64) T {return T(x)}
func main(){
    println(above[float32]()==0x1.000002p0, above[float64]()==0x1.000001p0, above[Score]()==0x1.000002p0)
    println(named[Alias]()==0x1.000002p0, below[float32]()==1, tie[float32]()==1)
    println(rounded[float32]()==1, runtimeValue[float32](typed)==1)
}
`)
    type expectation struct{ literal, bits string }
    want := map[string]expectation{
        "above/float32": {"0x1.0000010000000001p0", "f32::from_bits(0x3f800001u32)"},
        "above/Score": {"0x1.0000010000000001p0", "f32::from_bits(0x3f800001u32)"},
        "above/float64": {"0x1.0000010000000001p0", "f64::from_bits(0x3ff0000010000000u64)"},
        "named/Score": {"0x1.0000010000000001p0", "f32::from_bits(0x3f800001u32)"},
        "below/float32": {"0x1.000000ffffffffffffp0", "f32::from_bits(0x3f800000u32)"},
        "tie/float32": {"0x1.000001p0", "f32::from_bits(0x3f800000u32)"},
        "rounded/float32": {"0x1.000001p0", "f32::from_bits(0x3f800000u32)"},
        "runtimeValue/float32": {},
    }
    seen := map[string]bool{}
    for _, f := range p.Functions {
        obj, _ := p.Symbols[f.Symbol].Object.(*types.Func)
        if obj == nil {continue}
        original, _ := obj.Origin().Type().(*types.Signature)
        if original == nil || original.TypeParams().Len() == 0 {continue}
        if f.Instance == 0 || f.Decl == nil {t.Fatal("missing concrete checked declaration")}
        sig := p.Types[f.Signature]
        if len(sig.Results) != 1 {t.Fatal("missing concrete conversion result")}
        targetID := sig.Results[0]
        target := p.Types[targetID].Go
        info := p.Packages[f.Package].Source.Info
        targetName := target.String()
        if named, ok := types.Unalias(target).(*types.Named); ok {
            score := p.Packages[f.Package].Source.Type.Scope().Lookup("Score")
            if score == nil || !types.Identical(target, score.Type()) || named.Obj() != score {
                t.Fatal("named target identity lost")
            }
            targetName = "Score"
        }
        key := obj.Origin().Name() + "/" + targetName
        expected, ok := want[key]
        if !ok || seen[key] {t.Fatalf("unexpected concrete instance %s", key)}
        seen[key] = true

        ret := f.Decl.Body.List[0].(*ast.ReturnStmt)
        call := ret.Results[0].(*ast.CallExpr)
        result := info.Types[call]
        dst := info.Types[call.Fun]
        arg := info.Types[ast.Unparen(call.Args[0])]
        if _, ok := types.Unalias(dst.Type).(*types.TypeParam); !ok || !dst.IsType() || result.Value != nil || !types.Identical(result.Type, dst.Type) {
            t.Fatalf("%s not a checked nonconstant conversion to a type parameter", key)
        }
        if !types.Identical(arg.Type, types.Typ[types.Float64]) {
            t.Fatalf("%s operand checker type = %v, want float64", key, arg.Type)
        }
        if expected.literal == "" {
            if arg.Value != nil {t.Fatalf("%s runtime operand became a constant", key)}
        } else {
            value := constant.MakeFromLiteral(expected.literal, token.FLOAT, 0)
            if arg.Value == nil || !constant.Compare(arg.Value, token.EQL, value) {
                t.Fatalf("%s checker operand %v, want %v", key, arg.Value, value)
            }
        }
        direct, conversions := 0, 0
        emitter := irRustEmitter{p:p, fn:f}
        for _, block := range f.Blocks {
            for _, op := range block.Instrs {
                if op.Type != targetID {continue}
                switch op.Op {
                case IRConst:
                    direct++
                    if expected.literal == "" || len(op.Results) != 1 || f.Values[op.Results[0]].Type != targetID ||
                        !constant.Compare(op.Constant, token.EQL, arg.Value) {
                        t.Fatalf("%s direct constant lost exact value or target identity", key)
                    }
                    bits, err := emitter.constantExpr(targetID, op.Constant)
                    if err != nil || bits != expected.bits {t.Fatalf("%s emitted %s (%v), want %s", key, bits, err, expected.bits)}
                case IRConvert:
                    conversions++
                }
            }
        }
        if expected.literal == "" {
            if direct != 0 || conversions != 1 {t.Fatalf("%s runtime convert count %d/%d", key, direct, conversions)}
        } else if direct != 1 || conversions != 0 {
            t.Fatalf("%s target constant was staged through a runtime conversion: %d/%d", key, direct, conversions)
        }
    }
    if len(seen) != len(want) {t.Fatalf("checked instances %v, want %v", seen, want)}
}
