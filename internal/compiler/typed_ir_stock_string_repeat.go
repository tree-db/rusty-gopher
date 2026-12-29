package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Charge each selected instruction once across the complete program.
// Runtime repetition preserves the two sampled operands and raw string
// bytes without embedding an expanded string in the translation.
const typedIRStringRepeatLimit = 1 << 20

func typedIRStringRepeatSignature(fn *types.Func) bool {
	if fn == nil || fn.Origin() != fn || fn.Name() != "Repeat" || fn.Pkg() == nil || fn.Pkg().Scope().Lookup("Repeat") != fn {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	return ok && sig.Recv() == nil && typedIRParamLen(sig.TypeParams()) == 0 && typedIRParamLen(sig.RecvTypeParams()) == 0 &&
		irStdSignature(sig, false, []types.Type{types.Typ[types.String], types.Typ[types.Int]}, []types.Type{types.Typ[types.String]})
}

// Only the ordinary, single source-package test path can substitute
// original Test roots for main. No alternate loader inherits the proof.
func typedIRStringUnitProfile(p *IRProgram) bool {
	if p.Entry != 0 || len(p.TestRoots) == 0 || p.TestingPackage == nil || p.TestingType == nil ||
		p.TestingPackage.Path() != "testing" || !p.StockPaths["testing"] || len(p.TestingProfile) == 0 ||
		p.TestingGoRoot != p.StockProfile.GoRoot || p.TestingGoVersion != p.StockProfile.GoVersion ||
		p.archiveSource != nil || p.manualPlan != nil || p.ownedV7 != nil || p.manualOrdinaryResources != nil ||
		p.localSourceDisposition != nil || p.selectedSourceDispositions != nil || p.manualUnsafeRegions != nil ||
		p.externalPlan != nil || p.dependencyCapsuleInput != nil {
		return false
	}
	for _, root := range p.TestRoots {
		// Stock discovery precedes bindTypedIRTestRoots, which verifies the final symbol and body.
		pkg := p.SourcePackage(root.Package)
		if pkg == nil || pkg.Type == nil || pkg.Info == nil || root.Object == nil || root.Object.Pkg() != pkg.Type ||
			pkg.Type.Scope().Lookup(root.Name) != root.Object || root.File == 0 || int(root.File) >= len(p.Files) ||
			p.Files[root.File].Package != root.Package || p.Files[root.File].AST == nil {
			return false
		}
		found := false
		for _, decl := range p.Files[root.File].AST.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && pkg.Info.Defs[fn.Name] == root.Object {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (s *typedIRStringIndexProvider) repeatBytes(site *typedIRCheckedExternalFunctionSite) (int, error) {
	op := site.instruction
	args := site.expression.Args
	if len(args) != 2 || len(op.Inputs) != 2 || !typedIRStringRepeatSignature(site.origin) {
		return 0, irUnsupported(op.Span, "different checked strings.Repeat call")
	}
	var operands [2]constant.Value
	for j, arg := range args {
		checked := site.source.Info.Types[arg]
		v := op.Inputs[j]
		def, _, ok := typedIRGoIndirectDefinition(site.caller, v)
		span := site.caller.Values[v].Span
		if !ok || def.Op != IRConst || def.Constant == nil || checked.Value == nil ||
			def.Constant.Kind() != checked.Value.Kind() || !constant.Compare(def.Constant, token.EQL, checked.Value) ||
			def.Span != span || (span != s.program.SpanNode(arg) && span != s.program.SpanNode(ast.Unparen(arg))) {
			return 0, irUnsupported(s.program.SpanNode(arg), "strings.Repeat requires direct checked constant operands")
		}
		operands[j] = checked.Value
	}
	if operands[0].Kind() != constant.String || operands[1].Kind() != constant.Int {
		return 0, irUnsupported(op.Span, "different checked strings.Repeat operand types")
	}
	n, ok := constant.Int64Val(operands[1])
	size := len(constant.StringVal(operands[0]))
	if !ok || n < 0 || n > typedIRStringRepeatLimit || size > typedIRStringRepeatLimit || n != 0 && size > typedIRStringRepeatLimit/int(n) {
		return 0, irUnsupported(op.Span, "strings.Repeat requires a nonnegative bounded count and byte length")
	}
	return size * int(n), nil
}

func typedIRStringRepeatInstruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	for j, v := range append(append([]IRValueID{}, i.Inputs...), i.Results...) {
		typ, err := e.valueType(v)
		if err != nil {
			return "", true, err
		}
		rust, err := e.rustType(typ)
		if err != nil {
			return "", true, err
		}
		want := "Vec<u8>"
		if j == 1 {
			want = "i64"
		}
		if rust != want {
			return "", true, irUnsupported(i.Span, "different strings.Repeat carrier")
		}
	}
	lhs := "let _"
	if len(i.Results) == 1 {
		lhs = e.value(i.Results[0])
	}
	return fmt.Sprintf("%s = (%s).repeat((%s) as usize);\n", lhs, e.value(i.Inputs[0]), e.value(i.Inputs[1])), true, nil
}
