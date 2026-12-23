package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// inheritedTerminalAssertion identifies the exact two source statements that
// only observe terminal status through an already checked inherited Writer.
// This certificate is not import or descriptor ownership. The eventual
// caller must separately authenticate the selected Linux isatty module and
// its actual go/types package object, and seal every dynamic Writer producer
// with the borrowed process owner before installing a lowering.
type inheritedTerminalAssertion struct {
	declaration *ast.AssignStmt
	assignment  *ast.AssignStmt
	writer      *ast.SelectorExpr
	field       *types.Var
	result      *types.Var
	spec        *ast.ImportSpec
	binding     *types.PkgName
	terminal    *types.Func
	cygwin      *types.Func
}

func terminalInfoIdent(info *types.Info, x ast.Expr) (*ast.Ident, types.Object) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil, nil
	}
	return id, info.ObjectOf(id)
}

func terminalBinary(x ast.Expr, op token.Token) *ast.BinaryExpr {
	b, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if b == nil || b.Op != op {
		return nil
	}
	return b
}

func terminalSignature(sig *types.Signature, params int, result types.Type) bool {
	return sig != nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == params && sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), result)
}

func terminalFdMethod(t types.Type) *types.Func {
	if t == nil {
		return nil
	}
	iface, _ := types.Unalias(t).(*types.Interface)
	if iface == nil || !iface.IsMethodSet() || iface.NumMethods() != 1 {
		return nil
	}
	m := iface.Method(0)
	sig, _ := m.Type().(*types.Signature)
	if m.Name() != "Fd" || !terminalSignature(sig, 0, types.Typ[types.Uintptr]) {
		return nil
	}
	return m
}

// terminalCall recognizes one direct canonical package call and its exact
// direct Fd method invocation. No arbitrary uintptr or first-class callables
// cross this boundary. It returns the exact identifiers for the later audit.
func terminalCall(p *Package, x ast.Expr, ext *types.Package, name string,
	view *types.Var, method *types.Func,
) (*types.Func, *types.PkgName, *ast.Ident, *ast.Ident) {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, nil, nil, nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || p.Info.Selections[sel] != nil {
		return nil, nil, nil, nil
	}
	bindID, obj := terminalInfoIdent(p.Info, sel.X)
	binding, _ := obj.(*types.PkgName)
	fn, _ := p.Info.ObjectOf(sel.Sel).(*types.Func)
	if binding == nil || binding.Imported() != ext || fn == nil || fn.Pkg() != ext ||
		ext.Scope().Lookup(name) != fn {
		return nil, nil, nil, nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if !terminalSignature(sig, 1, types.Typ[types.Bool]) || sig.Recv() != nil ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Uintptr]) {
		return nil, nil, nil, nil
	}
	fd, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if fd == nil || len(fd.Args) != 0 || fd.Ellipsis.IsValid() {
		return nil, nil, nil, nil
	}
	fdSel, _ := ast.Unparen(fd.Fun).(*ast.SelectorExpr)
	if fdSel == nil {
		return nil, nil, nil, nil
	}
	selection := p.Info.Selections[fdSel]
	viewID, got := terminalInfoIdent(p.Info, fdSel.X)
	if selection == nil || selection.Kind() != types.MethodVal || selection.Obj() != method ||
		got != view || !types.Identical(p.Info.TypeOf(fd), types.Typ[types.Uintptr]) {
		return nil, nil, nil, nil
	}
	return fn, binding, bindID, viewID
}

// planInheritedTerminalAssertion only recognizes an adjacent checked type
// assertion and assignment. It cannot authorize a source package simply by
// matching names: ext must be the independently authenticated imported
// package; field must be the exact Writer field in the committed owner plan.
func planInheritedTerminalAssertion(p *Package, file *ast.File, block *ast.BlockStmt, i int,
	ext *types.Package, field *types.Var,
) *inheritedTerminalAssertion {
	if p == nil || p.Info == nil || file == nil || block == nil || i < 0 || i >= len(block.List)-1 ||
		!slices.Contains(p.Files, file) || block.Pos() < file.Pos() || block.End() > file.End() ||
		ext == nil || ext.Path() != "github.com/mattn/go-isatty" || field == nil || !field.IsField() {
		return nil
	}
	decl, _ := block.List[i].(*ast.AssignStmt)
	set, _ := block.List[i+1].(*ast.AssignStmt)
	if decl == nil || set == nil || decl.Tok != token.DEFINE || set.Tok != token.ASSIGN ||
		len(decl.Lhs) != 2 || len(decl.Rhs) != 1 || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
		return nil
	}
	t, _ := ast.Unparen(decl.Rhs[0]).(*ast.TypeAssertExpr)
	if t == nil || t.Type == nil {
		return nil
	}
	source, _ := ast.Unparen(t.X).(*ast.SelectorExpr)
	if source == nil {
		return nil
	}
	sel := p.Info.Selections[source]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || sel.Obj() != field {
		return nil
	}
	method := terminalFdMethod(p.Info.TypeOf(t.Type))
	fID, _ := ast.Unparen(decl.Lhs[0]).(*ast.Ident)
	okID, _ := ast.Unparen(decl.Lhs[1]).(*ast.Ident)
	if method == nil || fID == nil || okID == nil || fID.Name == "_" || okID.Name == "_" {
		return nil
	}
	view, _ := p.Info.Defs[fID].(*types.Var)
	ok, _ := p.Info.Defs[okID].(*types.Var)
	_, resultObj := terminalInfoIdent(p.Info, set.Lhs[0])
	result, _ := resultObj.(*types.Var)
	if view == nil || ok == nil || result == nil || result == ok ||
		!types.Identical(view.Type(), p.Info.TypeOf(t.Type)) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) ||
		!types.Identical(result.Type(), types.Typ[types.Bool]) {
		return nil
	}
	not, _ := ast.Unparen(set.Rhs[0]).(*ast.UnaryExpr)
	if not == nil || not.Op != token.NOT {
		return nil
	}
	and := terminalBinary(not.X, token.LAND)
	if and == nil {
		return nil
	}
	seenOK, okObj := terminalInfoIdent(p.Info, and.X)
	or := terminalBinary(and.Y, token.LOR)
	if or == nil || okObj != ok {
		return nil
	}
	terminal, a, aID, f1 := terminalCall(p, or.X, ext, "IsTerminal", view, method)
	cygwin, b, bID, f2 := terminalCall(p, or.Y, ext, "IsCygwinTerminal", view, method)
	if terminal == nil || cygwin == nil || a != b || f1 == f2 || aID == bID {
		return nil
	}
	var spec *ast.ImportSpec
	for _, s := range file.Imports {
		if checkedInitImport(p, s) == a {
			if spec != nil || s.Name != nil && (s.Name.Name == "." || s.Name.Name == "_") {
				return nil
			}
			spec = s
		}
	}
	if spec == nil {
		return nil
	}
	counts := [3]int{}
	for id, obj := range p.Info.Uses {
		switch obj {
		case a:
			if id != aID && id != bID {
				return nil
			}
			counts[0]++
		case view:
			if id != f1 && id != f2 {
				return nil
			}
			counts[1]++
		case ok:
			if id != seenOK {
				return nil
			}
			counts[2]++
		}
	}
	if counts != [3]int{2, 2, 1} {
		return nil
	}
	return &inheritedTerminalAssertion{
		declaration: decl, assignment: set, writer: source, field: field, result: result,
		spec: spec, binding: a, terminal: terminal, cygwin: cygwin,
	}
}
