package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeTestTempPlan struct {
	bodies  map[*ast.FuncDecl]string
	imports map[*ast.ImportSpec]bool
}

func (c *Compiler) collectNativeTestTemp() {
	if !c.stockProcessOS || c.pkgs["os"] != nil {
		return
	}
	plan := &nativeTestTempPlan{map[*ast.FuncDecl]string{}, map[*ast.ImportSpec]bool{}}
	for _, p := range c.pkgs {
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || !strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			var ospkg *types.PkgName
			var spec *ast.ImportSpec
			for _, im := range file.Imports {
				o := testImportObject(p, im)
				if o != nil && o.Name() != "." && o.Name() != "_" && o.Imported().Path() == "os" {
					ospkg, spec = o, im
				}
			}
			if ospkg == nil {
				continue
			}
			accepted := map[*ast.FuncDecl]string{}
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Body == nil || !looksLikeGoTest(f.Name.Name, "Test") ||
					!testingParam(p, f, "T") || !goTestSyntax(f, "T") {
					continue
				}
				if body := nativeTestTempBody(p, f, ospkg); body != "" {
					accepted[f] = body
				}
			}
			if len(accepted) == 0 {
				continue
			}
			covered := true
			ast.Inspect(file, func(n ast.Node) bool {
				if f, ok := n.(*ast.FuncDecl); ok && accepted[f] != "" {
					return false
				}
				if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == ospkg {
					covered = false
				}
				return covered
			})
			if !covered {
				continue
			}
			for f, body := range accepted {
				plan.bodies[f] = body
			}
			plan.imports[spec] = true
		}
	}
	if len(plan.bodies) != 0 {
		c.nativeTestTemp = plan
	}
}

func nativeTestTempBody(p *Package, f *ast.FuncDecl, ospkg *types.PkgName) string {
	fn, _ := p.Info.Defs[f.Name].(*types.Func)
	if fn == nil {
		return ""
	}
	t := fn.Type().(*types.Signature).Params().At(0)
	stmts := f.Body.List
	if len(stmts) != 6 {
		return ""
	}
	obj := func(x ast.Expr, def bool) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		if def {
			v, _ := p.Info.Defs[id].(*types.Var)
			return v
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		return v
	}
	call := func(x ast.Expr) *ast.CallExpr { v, _ := ast.Unparen(x).(*ast.CallExpr); return v }
	method := func(c *ast.CallExpr, on *types.Var, path, name string) bool {
		if c == nil {
			return false
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		if !ok || obj(sel.X, false) != on {
			return false
		}
		s := p.Info.Selections[sel]
		return s != nil && s.Kind() == types.MethodVal && types.Identical(s.Recv(), on.Type()) &&
			s.Obj().Pkg() != nil && s.Obj().Pkg().Path() == path && s.Obj().Name() == name
	}
	confirm := func(st ast.Stmt, err *types.Var) bool {
		n, ok := st.(*ast.IfStmt)
		if !ok || n.Init != nil || n.Else != nil || len(n.Body.List) != 1 || err == nil ||
			!types.Identical(err.Type(), types.Universe.Lookup("error").Type()) {
			return false
		}
		b, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
		if !ok || b.Op != token.NEQ || obj(b.X, false) != err {
			return false
		}
		id, ok := ast.Unparen(b.Y).(*ast.Ident)
		if !ok || p.Info.Uses[id] != types.Universe.Lookup("nil") {
			return false
		}
		e, ok := n.Body.List[0].(*ast.ExprStmt)
		if !ok {
			return false
		}
		fatal := call(e.X)
		return method(fatal, t, "testing", "Fatal") && len(fatal.Args) == 1 && obj(fatal.Args[0], false) == err
	}
	assign := func(i, lhs int) *ast.AssignStmt {
		n, ok := stmts[i].(*ast.AssignStmt)
		if !ok || n.Tok != token.DEFINE || len(n.Lhs) != lhs || len(n.Rhs) != 1 {
			return nil
		}
		return n
	}
	d := assign(0, 1)
	if d == nil {
		return ""
	}
	tc := call(d.Rhs[0])
	dir := obj(d.Lhs[0], true)
	if dir == nil || !types.Identical(dir.Type(), types.Typ[types.String]) ||
		!method(tc, t, "testing", "TempDir") || len(tc.Args) != 0 {
		return ""
	}
	a := assign(1, 2)
	if a == nil {
		return ""
	}
	create := call(a.Rhs[0])
	if create == nil || len(create.Args) != 2 || obj(create.Args[0], false) != dir {
		return ""
	}
	sel, ok := ast.Unparen(create.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok || p.Info.Uses[id] != ospkg ||
		p.Info.Uses[sel.Sel] != ospkg.Imported().Scope().Lookup("CreateTemp") {
		return ""
	}
	pat, ok := regularReadLiteral(p, create.Args[1])
	file := obj(a.Lhs[0], true)
	if !ok || len(pat) > 128 || strings.ContainsAny(pat, "/\x00") || file == nil ||
		!types.Identical(file.Type(), types.NewPointer(ospkg.Imported().Scope().Lookup("File").Type())) ||
		!confirm(stmts[2], obj(a.Lhs[1], true)) {
		return ""
	}
	lower := regularWriteLowerer{regularReadLowerer: regularReadLowerer{p: p}}
	checkOp := func(i int, name string, narg, nlhs int) (*ast.CallExpr, bool) {
		n, ok := stmts[i].(*ast.IfStmt)
		if !ok || n.Init == nil {
			return nil, false
		}
		a, ok := n.Init.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != nlhs || len(a.Rhs) != 1 {
			return nil, false
		}
		if nlhs == 2 {
			id, ok := a.Lhs[0].(*ast.Ident)
			if !ok || id.Name != "_" {
				return nil, false
			}
		}
		cp := *n
		cp.Init = nil
		v := call(a.Rhs[0])
		return v, method(v, file, "os", name) && len(v.Args) == narg && confirm(&cp, obj(a.Lhs[nlhs-1], true))
	}
	write, ok := checkOp(3, "Write", 1, 2)
	if !ok {
		return ""
	}
	data, ok := lower.byteLiteral(write.Args[0])
	if !ok || len(data) > 4096 {
		return ""
	}
	if _, ok = checkOp(4, "Sync", 0, 1); !ok {
		return ""
	}
	if _, ok = checkOp(5, "Close", 0, 1); !ok {
		return ""
	}
	return "let mut scope = crate::go_test_temp::TestOwnedTemp::new().unwrap_or_else(|e|e.test_failure());\n" +
		"scope.create(" + rustByteLiteral(pat) + ").unwrap_or_else(|e|e.test_failure());\n" +
		"scope.write(" + rustByteLiteral(data) + ").unwrap_or_else(|e|e.test_failure());\n" +
		"scope.sync().unwrap_or_else(|e|e.test_failure());\n" +
		"scope.close().unwrap_or_else(|e|e.test_failure());\n" +
		"scope.finish().unwrap_or_else(|e|e.test_failure());\n"
}

func (c *Compiler) emitNativeTestTemp(top *strings.Builder) {
	if c.nativeTestTemp == nil {
		return
	}
	top.WriteString("#[cfg(all(test," + regularTempTarget + "))]\nmod go_test_temp;\n")
	top.WriteString("#[cfg(all(test,not(" + regularTempTarget + ")))]\ncompile_error!(\"native Go test temporary files require Linux x86_64 GNU LP64\");\n")
	c.files["src/go_test_temp.rs"] = []byte(nativeRegularReadRuntime + nativeRegularWriteRuntime + nativeRegularTempRuntime)
}
