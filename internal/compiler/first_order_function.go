package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e Emitter) functionHandle(t types.Type) (*types.Named, *types.Signature) {
	if t == nil {
		return nil, nil
	}
	n, ok := types.Unalias(t).(*types.Named)
	if ok && e.c.closedBinaryNamed != nil {
		if ref := e.c.closedBinaryNamed.types[n.Obj()]; ref != nil && types.Identical(n, ref.named) {
			return n, ref.signature
		}
	}
	if !ok || n.Obj().Pkg() == nil || n.Obj().Parent() != n.Obj().Pkg().Scope() || e.c.pkgs[n.Obj().Pkg().Path()] == nil || n.TypeParams().Len() != 0 || n.NumMethods() != 0 {
		return nil, nil
	}
	s, ok := n.Underlying().(*types.Signature)
	if !ok || s.Recv() != nil || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 1 {
		return nil, nil
	}
	if !ordinaryByteWindowSignature(s) &&
		(!genericScalar(s.Params().At(0).Type()) || !genericScalar(s.Results().At(0).Type())) {
		return nil, nil
	}
	return n, s
}

// Use the same nullable function-pointer representation for a single
// ordinary byte-window argument. A Go slice parameter copies only its header,
// so the existing Slice<u8> shares the backing with the caller. Keep named
// slice/element types, capturing closures, and other result widths out.
func ordinaryByteWindowSignature(s *types.Signature) bool {
	return s != nil && !s.Variadic() && s.Recv() == nil && s.Params().Len() == 1 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), types.NewSlice(types.Typ[types.Uint8])) &&
		types.Identical(s.Results().At(0).Type(), types.Typ[types.Uint32])
}

func (e Emitter) ordinaryByteWindowNilTest(n *ast.BinaryExpr) (string, bool) {
	_, left := e.functionHandle(e.p.Info.TypeOf(n.X))
	_, right := e.functionHandle(e.p.Info.TypeOf(n.Y))
	if !ordinaryByteWindowSignature(left) && !ordinaryByteWindowSignature(right) {
		return "", false
	}
	side, other, signature := n.X, n.Y, left
	if e.nilLiteral(side) {
		side, other, signature = other, side, right
	}
	if !ordinaryByteWindowSignature(signature) || !e.nilLiteral(other) ||
		(n.Op != token.EQL && n.Op != token.NEQ) {
		e.reject(n, "named byte-window function can only be compared with nil")
	}
	method := "is_none"
	if n.Op == token.NEQ {
		method = "is_some"
	}
	return "(" + e.eval(side, nil) + ")." + method + "()", true
}

func (e Emitter) staticFunctionHandle(x ast.Expr, want types.Type) (string, bool) {
	if code, ok := e.knownBinaryFunctionItem(x, want); ok {
		return code, true
	}
	_, sig := e.functionHandle(want)
	if sig == nil || sig.Params().Len() != 1 || e.p.Info.TypeOf(x) == nil {
		return "", false
	}
	var fn *types.Func
	switch f := ast.Unparen(x).(type) {
	case *ast.Ident:
		fn, _ = e.p.Info.ObjectOf(f).(*types.Func)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[f] == nil {
			fn, _ = e.p.Info.ObjectOf(f.Sel).(*types.Func)
		}
	}
	if fn == nil {
		return "", false
	}
	if stock, ok := e.stockChecksumIEEEValue(x, fn, sig); ok {
		return stock, true
	}
	if fn.Pkg() == nil || e.c.pkgs[fn.Pkg().Path()] == nil || fn.Parent() != fn.Pkg().Scope() || !types.Identical(fn.Type(), sig) {
		if ordinaryByteWindowSignature(sig) {
			e.reject(x, "byte-window callback requires a compiled direct package function with the exact signature")
		}
		e.reject(x, "function handle requires a compiled direct package function with exact scalar signature")
	}
	return "Some(" + e.object(fn, fn.Name()) + ")", true
}

func (e Emitter) stockChecksumIEEEValue(x ast.Expr, fn *types.Func, want *types.Signature) (string, bool) {
	if !e.c.standardChecksumIEEE || !ordinaryByteWindowSignature(want) || fn == nil || fn.Pkg() == nil {
		return "", false
	}
	pkg := fn.Pkg()
	if pkg.Path() != "hash/crc32" || e.c.pkgs[pkg.Path()] != nil || pkg.Scope().Lookup("ChecksumIEEE") != fn {
		return "", false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.TypeParams().Len() != 0 || !types.Identical(sig, want) {
		return "", false
	}
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || e.p.Info.Selections[sel] != nil {
		return "", false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return "", false
	}
	qualifier, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
	if !ok || qualifier.Imported() != pkg || e.p.Info.ObjectOf(sel.Sel) != fn {
		return "", false
	}
	if e.c.stdlibCallAudit != nil {
		e.reject(x, "ChecksumIEEE function values are outside the fixed stdlib call-site audit")
	}

	// Reuse the exact existing opaque stock adapter even when the source
	// never calls ChecksumIEEE directly. Nothing eagerly calls the function.
	e.c.usesStd, e.c.usesSlice, e.c.usesChecksumIEEE = true, true, true
	return "Some(crate::go_std::checksum_ieee as fn(crate::go_slice::Slice<u8>) -> u32)", true
}

func (e Emitter) callFunctionHandle(call *ast.CallExpr) (string, bool) {
	if code, ok := e.knownBinaryFunctionCall(call); ok {
		return code, true
	}
	named, sig := e.functionHandle(e.p.Info.TypeOf(call.Fun))
	if sig == nil {
		return "", false
	}
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		e.reject(call, "unsupported function handle call")
	}
	if ordinaryByteWindowSignature(sig) && e.p.Info.Types[call.Fun].IsType() {
		// This checked syntax is a conversion, not a call of the type alias.
		// All admitted byte-window types share the same nullable Rust ABI.
		arg := call.Args[0]
		// A conversion is typed even with no expected Rust type, for
		// example Hash(nil) == nil. Type the temporary so None has its
		// payload and a function item coerces to the declared pointer.
		typed := func(value string) string {
			return "{ let _g_byte_window_handle: " + e.valueType(named, call) + " = " + value + "; _g_byte_window_handle }"
		}
		if fn, ok := e.staticFunctionHandle(arg, named); ok {
			return typed(fn), true
		}
		if e.nilLiteral(arg) {
			return typed("None"), true
		}
		if _, src := e.functionHandle(e.p.Info.TypeOf(arg)); ordinaryByteWindowSignature(src) {
			return e.eval(arg, nil), true
		}
		e.reject(arg, "byte-window function conversion requires a compiled direct function, nil, or an admitted named byte window")
	}
	f := e.goOperandOrder(call.Args[0])
	if f.call {
		e.reject(call, "function handle call requires an effect-free argument or explicit sequencing")
	}
	dst := e.eval(call.Fun, nil)
	arg := e.byteWindowFieldHeapOperand(call, sig)
	if arg == "" {
		arg = e.eval(call.Args[0], sig.Params().At(0).Type())
	}
	return "{ let _g_func_value = " + dst + "; let _g_func_arg = " + arg + "; _g_func_value.expect(\"call of nil Go function\")(_g_func_arg) }", true
}

func (c *Compiler) collectFirstOrderFunctionValues() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.TYPE {
					continue
				}
				for _, raw := range g.Specs {
					s := raw.(*ast.TypeSpec)
					if s.Name.Name == "_" || s.Assign.IsValid() {
						continue
					}
					if v := p.Info.Defs[s.Name]; v != nil {
						if _, sig := e.functionHandle(v.Type()); sig != nil {
							c.firstOrderFunctionValues = true
							return
						}
					}
				}
			}
		}
	}
}
