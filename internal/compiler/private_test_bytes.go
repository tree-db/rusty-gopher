package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A fresh dynamic conversion local in a real test can sometimes have a
// Go-specific capacity. Qualify only uses that consume its bytes, never
// expose or retain its slice header, and do not invoke user formatting.
func (c *Compiler) collectPrivateReadOnlyTestBytes() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
				continue
			}
			for _, item := range file.Decls {
				f, ok := item.(*ast.FuncDecl)
				if !ok || f.Body == nil || !looksLikeGoTest(f.Name.Name, "Test") ||
					!testingParam(p, f, "T") || !goTestSyntax(f, "T") {
					continue
				}
				sig := p.Info.Defs[f.Name].Type().(*types.Signature)
				c.planPrivateReadOnlyTestBytes(p, f.Body, sig.Params().At(0))
			}
		}
	}
}

func (c *Compiler) planPrivateReadOnlyTestBytes(p *Package, body *ast.BlockStmt, test *types.Var) {
	converts := map[*types.Var]*ast.CallExpr{}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		id, ok := a.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			return true
		}
		v, _ := p.Info.Defs[id].(*types.Var)
		call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if v != nil && exactFixtureBytes(v.Type()) && ok && dynamicStringBytes(p.Info, call) {
			converts[v] = call
		}
		return true
	})
	if len(converts) == 0 {
		return
	}
	parents := parentNodes(body)
	// Track one fresh, length-bounded view layer. A bad use of either
	// header removes authorization for their original conversion.
	viewOrigin := map[*types.Var]*types.Var{}
	viewSource := map[*ast.Ident]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		id, ok := a.Lhs[0].(*ast.Ident)
		slice, isSlice := ast.Unparen(a.Rhs[0]).(*ast.SliceExpr)
		if !ok || !isSlice || id.Name == "_" {
			return true
		}
		view, _ := p.Info.Defs[id].(*types.Var)
		host := testByteLengthBoundedPrefix(p, slice)
		if view == nil || !exactFixtureBytes(view.Type()) || host == nil {
			return true
		}
		root, _ := p.Info.Uses[host].(*types.Var)
		if converts[root] != nil {
			viewOrigin[view] = root
			viewSource[host] = true
		}
		return true
	})
	observable := map[*types.Var]bool{}
	equal := map[*types.Var][]*ast.CallExpr{}
	ast.Inspect(body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if viewSource[id] {
			return true
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		if root := viewOrigin[v]; root != nil {
			v = root
		}
		if converts[v] == nil {
			return true
		}
		allowed, contents, equality := c.readOnlyTestByteConsumer(p, id, parents, test)
		if !allowed {
			delete(converts, v)
		} else if contents {
			observable[v] = true
			if equality != nil {
				equal[v] = append(equal[v], equality)
			}
		}
		return true
	})
	for v, call := range converts {
		// Keep the already-proved pure len path on its original gate.
		if observable[v] {
			if c.privateReadOnlyTestBytes == nil {
				c.privateReadOnlyTestBytes = map[*ast.CallExpr]bool{}
			}
			c.privateReadOnlyTestBytes[call] = true
			for _, compare := range equal[v] {
				if c.privateTestBytesEqual == nil {
					c.privateTestBytesEqual = map[*ast.CallExpr]bool{}
				}
				c.privateTestBytesEqual[compare] = true
			}
		}
	}
}

func (c *Compiler) readOnlyTestByteConsumer(p *Package, id *ast.Ident, parents map[ast.Node]ast.Node, test *types.Var) (allowed, contents bool, equality *ast.CallExpr) {
	x := outerRuneRowExpr(id, parents)
	call, ok := parents[x].(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return false, false, nil
	}
	for a := parents[call]; a != nil; a = parents[a] {
		if _, nested := a.(*ast.FuncLit); nested {
			return false, false, nil
		}
	}
	pos := -1
	for i, arg := range call.Args {
		if arg == x {
			pos = i
			break
		}
	}
	if pos < 0 {
		return false, false, nil
	}
	if callee, ok := call.Fun.(*ast.Ident); ok && p.Info.ObjectOf(callee) == types.Universe.Lookup("len") {
		return len(call.Args) == 1, false, nil
	}
	if f := c.standardBytesFunc(p, call); f != nil && f.Name() == "Equal" && f.Pkg().Scope().Lookup("Equal") == f {
		return len(call.Args) == 2, true, call
	}
	if pos == 0 && len(call.Args) == 1 && p.Info.Types[call.Fun].IsType() &&
		exactFixtureBytes(p.Info.TypeOf(x)) && goStr(p.Info.TypeOf(call)) {
		return true, true, nil
	}
	if c.compiledPrivateTestByteConsumer(p, call, pos) {
		return true, true, nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || pos == 0 || c.pkgs["testing"] != nil {
		return false, false, nil
	}
	host, ok := ast.Unparen(sel.X).(*ast.Ident)
	selection := p.Info.Selections[sel]
	if !ok || p.Info.Uses[host] != test || !privateTestByteDiagnosticMethod(selection) {
		return false, false, nil
	}
	f := p.Info.Types[call.Args[0]].Value
	if f == nil || f.Kind() != constant.String {
		return false, false, nil
	}
	// Use the renderer's positional directive grammar, not a second
	// approximation that mistakes a neighboring numeric flag for a byte use.
	format, arg := constant.StringVal(f), 1
	matched := false
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		directive, issue := readFormatDirective(format, i+1, true)
		if issue != "" {
			return false, false, nil
		}
		i = directive.end
		if directive.verb == '%' {
			continue
		}
		if arg == pos {
			matched = directive.verb == 's' || directive.verb == 'q' && !directive.sharp
		}
		arg++
	}
	return arg == len(call.Args) && matched, true, nil
}

func privateTestByteDiagnosticMethod(sel *types.Selection) bool {
	return stockTestingCommonMethod(sel, "Errorf") || stockTestingCommonMethod(sel, "Fatalf")
}

// Stock testing diagnostics on *testing.T are promoted from its single
// direct embedded testing.common value. Prove that exact selection path.
func stockTestingCommonMethod(sel *types.Selection, name string) bool {
	if sel == nil || sel.Kind() != types.MethodVal || !standardTestT(sel.Recv()) {
		return false
	}
	fn, ok := sel.Obj().(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "testing" ||
		fn.Name() != name {
		return false
	}
	pkg := fn.Pkg()
	owner, _ := pkg.Scope().Lookup("T").(*types.TypeName)
	common, _ := pkg.Scope().Lookup("common").(*types.TypeName)
	if owner == nil || common == nil || !types.Identical(sel.Recv(), types.NewPointer(owner.Type())) {
		return false
	}
	ownerStruct, _ := owner.Type().Underlying().(*types.Struct)
	commonNamed, _ := common.Type().(*types.Named)
	index := sel.Index()
	if ownerStruct == nil || commonNamed == nil || len(index) != 2 ||
		index[0] < 0 || index[0] >= ownerStruct.NumFields() ||
		index[1] < 0 || index[1] >= commonNamed.NumMethods() {
		return false
	}
	field := ownerStruct.Field(index[0])
	recv := fn.Type().(*types.Signature).Recv()
	return field.Embedded() && field.Name() == "common" && field.Pkg() == pkg &&
		types.Identical(field.Type(), commonNamed) && recv != nil &&
		types.Identical(recv.Type(), types.NewPointer(commonNamed)) &&
		commonNamed.Method(index[1]) == fn
}

// Extend the test-local proof through a direct compiled function only
// when its exact formal and every transitive use are contents-only.
func (c *Compiler) compiledPrivateTestByteConsumer(p *Package, call *ast.CallExpr, pos int) bool {
	var fn *types.Func
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ = p.Info.Uses[f].(*types.Func)
	case *ast.SelectorExpr:
		if pkg, ok := ast.Unparen(f.X).(*ast.Ident); ok && p.Info.Selections[f] == nil {
			if name, ok := p.Info.Uses[pkg].(*types.PkgName); ok {
				fn, _ = p.Info.Uses[f.Sel].(*types.Func)
				if fn == nil || fn.Pkg() != name.Imported() {
					return false
				}
			}
		}
	}
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return false
	}
	target := c.pkgs[fn.Pkg().Path()]
	if target == nil || target.Type != fn.Pkg() {
		return false
	}
	sig := fn.Type().(*types.Signature)
	return !call.Ellipsis.IsValid() && sig.Recv() == nil && !sig.Variadic() &&
		sig.TypeParams().Len() == 0 && sig.Params().Len() == len(call.Args) &&
		pos >= 0 && pos < sig.Params().Len() && c.guardedByteFormal(target, fn, pos)
}

// In b[:len(b)-k], for a nonnegative integer constant k, the high bound
// cannot exceed the same header's len. If it is negative, the ordinary
// slice bounds check still traps. This does not inspect or estimate cap.
func testByteLengthBoundedPrefix(p *Package, s *ast.SliceExpr) *ast.Ident {
	if s.Slice3 || s.High == nil {
		return nil
	}
	if s.Low != nil {
		low := integerConstant(p, s.Low)
		if low == nil || constant.Sign(low) != 0 {
			return nil
		}
	}
	host, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := p.Info.Uses[host].(*types.Var)
	if v == nil || !exactFixtureBytes(v.Type()) {
		return nil
	}
	sub, ok := ast.Unparen(s.High).(*ast.BinaryExpr)
	if !ok || sub.Op != token.SUB || !types.Identical(p.Info.TypeOf(sub), types.Typ[types.Int]) {
		return nil
	}
	size, ok := ast.Unparen(sub.X).(*ast.CallExpr)
	if !ok || size.Ellipsis.IsValid() || len(size.Args) != 1 || !sameByteHeader(p, size.Args[0], v) {
		return nil
	}
	callee, ok := ast.Unparen(size.Fun).(*ast.Ident)
	if !ok || p.Info.Uses[callee] != types.Universe.Lookup("len") {
		return nil
	}
	k := integerConstant(p, sub.Y)
	if k == nil {
		return nil
	}
	n, ok := constant.Int64Val(k)
	if !ok || n < 0 {
		return nil
	}
	return host
}
