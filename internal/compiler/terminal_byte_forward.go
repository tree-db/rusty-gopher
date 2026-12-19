package compiler

import (
	"go/ast"
	"go/types"
)

type terminalByteForward struct {
	call   *ast.CallExpr
	buf    *types.Var
	target *types.Func
}

// A signed wrapper may pass its by-value slice header by move only when its
// entire body returns one call to an already-proved terminal byte packer.
// The remaining operand is a nontrapping same-width unsigned conversion of
// its other formal. Any observable caller alias still owns its Rust Rc.
func (e Emitter) planTerminalByteForward(f *ast.FuncDecl, sig *types.Signature) *terminalByteForward {
	if !e.production() || e.genericName != "" || e.c.heapClasses == "" || e.c.stdlibCallAudit != nil ||
		f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || len(f.Body.List) != 1 ||
		sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	buf, n := sig.Params().At(0), sig.Params().At(1)
	slice := types.NewSlice(types.Typ[types.Byte])
	if buf.Name() == "" || buf.Name() == "_" || e.slots[buf] || e.slots[n] ||
		!types.Identical(buf.Type(), slice) || !types.Identical(sig.Results().At(0).Type(), slice) {
		return nil
	}
	var unsigned *types.Basic
	switch {
	case types.Identical(n.Type(), types.Typ[types.Int16]):
		unsigned = types.Typ[types.Uint16]
	case types.Identical(n.Type(), types.Typ[types.Int32]):
		unsigned = types.Typ[types.Uint32]
	case types.Identical(n.Type(), types.Typ[types.Int64]):
		unsigned = types.Typ[types.Uint64]
	default:
		return nil
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 || !types.Identical(e.p.Info.TypeOf(call), slice) {
		return nil
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || workerUse(e.p, call.Args[0]) != buf {
		return nil
	}
	target, ok := e.p.Info.Uses[id].(*types.Func)
	if !ok || target.Pkg() != e.p.Type || target.Parent() != e.p.Type.Scope() || !e.productionObject(target) {
		return nil
	}
	ts := target.Type().(*types.Signature)
	if ts.Recv() != nil || ts.TypeParams().Len() != 0 || ts.Variadic() || ts.Params().Len() != 2 ||
		!types.Identical(ts.Params().At(0).Type(), slice) || !types.Identical(ts.Params().At(1).Type(), unsigned) {
		return nil
	}
	conv, ok := ast.Unparen(call.Args[1]).(*ast.CallExpr)
	if !ok || conv.Ellipsis.IsValid() || len(conv.Args) != 1 || !e.p.Info.Types[conv.Fun].IsType() ||
		!types.Identical(e.p.Info.TypeOf(conv), unsigned) || workerUse(e.p, conv.Args[0]) != n {
		return nil
	}
	for _, file := range e.p.Files {
		for _, decl := range file.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && e.p.Info.Defs[d.Name] == target && planTerminalByteAppend(e.p, d, ts, nil) != nil {
				return &terminalByteForward{call, buf, target}
			}
		}
	}
	return nil
}

func (e Emitter) emitTerminalByteForward(n *ast.CallExpr) string {
	p := e.terminalByteForward
	if p == nil || p.call != n {
		return ""
	}
	return e.object(p.target, p.target.Name()) + "(" + e.object(p.buf, p.buf.Name()) + ", " + e.eval(n.Args[1], p.target.Type().(*types.Signature).Params().At(1).Type()) + ")"
}
