package compiler

import (
	"crypto/sha256"
	"go/ast"
	"go/constant"
	"go/types"
)

// Split retains its own canonical origin even though genSplit and its
// raw byte and rune lowering are shared with SplitN.
type typedIRStringSplitSource struct {
	origin    *types.Func
	runeAsset [32]byte
}

func typedIRStringSplitSignature(fn *types.Func) bool {
	if fn == nil || fn.Origin() != fn || fn.Name() != "Split" || fn.Pkg() == nil ||
		fn.Pkg().Path() != "strings" || fn.Pkg().Scope().Lookup("Split") != fn {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	str := types.Typ[types.String]
	return ok && sig.Recv() == nil && typedIRParamLen(sig.TypeParams()) == 0 &&
		typedIRParamLen(sig.RecvTypeParams()) == 0 &&
		irStdSignature(sig, false, []types.Type{str, str}, []types.Type{types.NewSlice(str)})
}

// Join both selected wrappers to the same pinned genSplit declaration.
// The separator save count is zero for both. Split fixes n at -1, whereas
// SplitN must forward its exact third parameter.
func typedIRStringSplitWrapper(info *types.Info, public, gen *types.Func, decl *ast.FuncDecl) bool {
	bounded := typedIRStringSplitNSignature(public)
	if gen == nil || (!bounded && !typedIRStringSplitSignature(public)) || decl == nil || decl.Body == nil ||
		info.Defs[decl.Name] != public || len(decl.Body.List) != 1 {
		return false
	}
	ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 4 ||
		!types.Identical(info.TypeOf(call), types.NewSlice(types.Typ[types.String])) {
		return false
	}
	exactID := func(expr ast.Expr, want types.Object) bool {
		id, ok := ast.Unparen(expr).(*ast.Ident)
		return ok && info.Uses[id] == want
	}
	params := public.Type().(*types.Signature).Params()
	save := info.Types[ast.Unparen(call.Args[2])].Value
	if !exactID(call.Fun, gen) || !exactID(call.Args[0], params.At(0)) || !exactID(call.Args[1], params.At(1)) ||
		save == nil || save.Kind() != constant.Int || constant.Sign(save) != 0 {
		return false
	}
	if bounded {
		return exactID(call.Args[3], params.At(2))
	}
	n := info.Types[ast.Unparen(call.Args[3])].Value
	if n == nil || n.Kind() != constant.Int {
		return false
	}
	count, exact := constant.Int64Val(n)
	return exact && count == -1
}

func typedIRStringSplitRuneAsset() [32]byte {
	return sha256.Sum256([]byte(genericStringRangeRuntime()))
}
