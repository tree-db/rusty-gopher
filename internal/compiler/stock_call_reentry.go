package compiler

import (
	"go/ast"
	"go/types"
)

// This proves only that an admitted stock lowering cannot invoke Go code.
// It says nothing about read/write effects, traps, or operand evaluation.
// Feature-specific calls are handled by each reachability policy first; a
// caller must still walk the receiver and arguments of every proved leaf.
func (e Emitter) stockCallCannotReenterGo(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] != nil {
		return false
	}
	switch f.Pkg().Path() {
	case "strings":
		return e.exactStockStringReaderLeaf(call, f)
	case "bytes":
		return e.exactBytesLexCompare(call)
	case "cmp":
		id := standardCompare(e.p, call)
		if id == nil || e.p.Info.Uses[id] != f {
			return false
		}
		t := compareOrderedType(e.p, call, id)
		return types.Identical(t, types.Typ[types.String]) ||
			types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.Uint8])
	case "slices":
		st, elem := supportedPrimitiveSliceEqual(e.p, call, f)
		// The existing Equal path may also lower some named slices. Do
		// not prove that larger ABI here: certify the plain shape alone.
		return st != nil && types.Identical(st, types.NewSlice(elem)) &&
			types.Identical(e.p.Info.TypeOf(call.Args[0]), st) &&
			types.Identical(e.p.Info.TypeOf(call.Args[1]), st)
	case "math/bits":
		return e.exactBitsLen64Call(call, f)
	}
	return false
}

func exactCallSignatureTypes(sig *types.Signature, args, results []types.Type) bool {
	if sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != len(args) || sig.Results().Len() != len(results) {
		return false
	}
	for i, t := range args {
		if !types.Identical(sig.Params().At(i).Type(), t) {
			return false
		}
	}
	for i, t := range results {
		if !types.Identical(sig.Results().At(i).Type(), t) {
			return false
		}
	}
	return true
}

func (e Emitter) exactBitsLen64Call(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "math/bits" || f.Name() != "Len64" ||
		e.c.standardImportedFunc(e.p, call) != f || f.Pkg().Scope().Lookup(f.Name()) != f ||
		call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() == nil && exactCallSignatureTypes(sig,
		[]types.Type{types.Typ[types.Uint64]}, []types.Type{types.Typ[types.Int]})
}

func (e Emitter) exactStockStringReaderLeaf(call *ast.CallExpr, f *types.Func) bool {
	if !e.c.stockStringByte || !e.c.stockRegularReadIO || e.c.pkgs["strings"] != nil ||
		f.Pkg() == nil || f.Pkg().Path() != "strings" || call.Ellipsis.IsValid() {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil {
		return f.Name() == "NewReader" && e.c.standardImportedFunc(e.p, call) == f &&
			f.Pkg().Scope().Lookup(f.Name()) == f && len(call.Args) == 1 &&
			!sig.Variadic() && sig.TypeParams().Len() == 0 && sig.Params().Len() == 1 &&
			sig.Results().Len() == 1 && types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
			e.readerKind(sig.Results().At(0).Type()) == stringReader
	}

	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	s := e.p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || s.Obj() != f ||
		e.readerKind(s.Recv()) != stringReader || !types.Identical(sig.Recv().Type(), s.Recv()) {
		return false
	}
	b := types.NewSlice(types.Typ[types.Uint8])
	i64, machineInt := types.Typ[types.Int64], types.Typ[types.Int]
	goErr := types.Universe.Lookup("error").Type()
	switch stringReaderMethodLowering(f) {
	case "read":
		return len(call.Args) == 1 && exactCallSignatureTypes(sig,
			[]types.Type{b}, []types.Type{machineInt, goErr})
	case "read_at":
		return len(call.Args) == 2 && exactCallSignatureTypes(sig,
			[]types.Type{b, i64}, []types.Type{machineInt, goErr})
	case "seek":
		return e.exactStringReaderSeek(call, f)
	}
	return false
}
