package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// admitNamedSliceLengthMethod is a typed, closed dispatch witness for a
// copied named []int header. This does not admit general slice methods,
// pointer receivers, method values, or promoted dispatch.
func (e Emitter) admitNamedSliceLengthMethod(t types.Type, plan *scalarInterfacePlan) (*types.Named, *types.Func) {
	if t == nil || plan.set.NumMethods() != 1 {
		return nil, nil
	}
	n := e.nominalSlice(types.Unalias(t))
	if n == nil || !types.Identical(n.Underlying().(*types.Slice).Elem(), types.Typ[types.Int]) ||
		!types.Implements(n, plan.set) {
		return nil, nil
	}
	want := plan.set.Method(0)
	o, path, _ := types.LookupFieldOrMethod(n, false, want.Pkg(), want.Name())
	f, _ := o.(*types.Func)
	if f == nil || len(path) != 1 {
		return nil, nil
	}
	if !e.provedNamedSliceLengthBody(n, f) {
		return nil, nil
	}
	return n, f
}

func (e Emitter) provedNamedSliceLengthBody(n *types.Named, f *types.Func) bool {
	sig := f.Type().(*types.Signature)
	p := e.c.pkgs[n.Obj().Pkg().Path()]
	if p == nil || e.c.testOnly[p.ImportPath] {
		return false
	}
	for _, file := range p.Files {
		pos := e.c.fs.File(file.Pos())
		if pos == nil || strings.HasSuffix(pos.Name(), "_test.go") {
			continue
		}
		for _, raw := range file.Decls {
			decl, _ := raw.(*ast.FuncDecl)
			if decl != nil && p.Info.Defs[decl.Name] == f {
				return typedNamedSliceLengthCall(p.Info, decl, n, sig) != nil
			}
		}
	}
	return false
}

func typedNamedSliceLengthCall(info *types.Info, decl *ast.FuncDecl, n *types.Named, sig *types.Signature) *ast.CallExpr {
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), n) ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
		decl.Body == nil || len(decl.Body.List) != 1 {
		return nil
	}
	ret, _ := decl.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	builtin, _ := ast.Unparen(call.Fun).(*ast.Ident)
	recv, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
	if builtin == nil || recv == nil || info.Uses[builtin] != types.Universe.Lookup("len") ||
		info.Uses[recv] != sig.Recv() {
		return nil
	}
	return call
}

func (e Emitter) boxNamedSliceHeader(x ast.Expr, got types.Type, p *scalarInterfacePlan) (string, bool) {
	if !e.production() || e.genericName != "" {
		return "", false
	}
	n, method := e.admitNamedSliceLengthMethod(got, p)
	if method == nil {
		return "", false
	}
	if p.sliceValues == nil {
		p.sliceValues = make(map[*types.Named]string)
	}
	o := n.Obj()
	variant := p.sliceValues[n]
	if variant == "" {
		variant = "S_" + rnd(o.Pkg().Path()+"."+o.Name())
		p.sliceValues[n] = variant
	}
	// Evaluating a slice value copies its header, sharing its backing.
	// A nil header is still a concrete dynamic value inside the interface.
	return p.rustType() + "::" + variant + "(" + e.eval(x, got) + ")", true
}

// Lower an immediate method expression for the same admitted direct length
// method, without adding first-class method-expression values.
func (e Emitter) namedSliceLengthMethodExpr(n *ast.CallExpr, m *types.Selection) string {
	if m.Kind() != types.MethodExpr || len(m.Index()) != 1 || !e.production() || e.genericName != "" {
		return ""
	}
	receiver := types.Unalias(m.Recv())
	pointer, indirect := receiver.(*types.Pointer)
	valueType := receiver
	if indirect {
		valueType = types.Unalias(pointer.Elem())
	}
	slice := e.nominalSlice(valueType)
	if slice == nil || !types.Identical(slice.Underlying().(*types.Slice).Elem(), types.Typ[types.Int]) {
		return ""
	}
	method, _ := m.Obj().(*types.Func)
	if method == nil || !e.provedNamedSliceLengthBody(slice, method) {
		return ""
	}
	info := e.p.Info
	if len(n.Args) != 1 || n.Ellipsis.IsValid() || !types.Identical(info.TypeOf(n.Args[0]), receiver) {
		e.reject(n, "named slice method expression requires one exact receiver argument")
	}
	call := "crate::" + packageName(slice.Obj().Pkg().Path()) + "::" + flatMethodName(slice, method.Name())
	if !indirect {
		return call + "(" + e.eval(n.Args[0], receiver) + ")"
	}
	// *T's value-receiver method expression reads T through the pointer.
	// Admit only the owned non-nil address of a local slice header, and
	// release the borrow before dispatching the value method.
	address, _ := ast.Unparen(n.Args[0]).(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND || e.slotVar(address.X) == nil ||
		!types.Identical(info.TypeOf(address.X), valueType) {
		e.reject(n, "named slice pointer method expression requires the address of a local slice slot")
	}
	return "{ let _g_method_header = (" + e.eval(n.Args[0], receiver) +
		").with(|_g_slot| _g_slot.clone()); " + call + "(_g_method_header) }"
}
