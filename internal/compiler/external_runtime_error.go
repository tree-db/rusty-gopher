package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

type externalRuntimeErrorPlan struct {
	guard       *ast.IfStmt
	assertion   *ast.IfStmt
	nilOperator token.Token
	ok          *types.Var
	errorCalls  map[*ast.CallExpr]bool
	stringPanic *ast.CallExpr
}

func (c *Compiler) planExternalRuntimeErrors(p *Package) {
	if c.stockArithmetic == nil || c.stockArithmetic.pkg != p.externalOwner || p.rebuiltRuntimeTesting["runtime"].id == "" {
		return
	}
	for _, file := range p.Files {
		if c.externalUnitCandidates[c.fs.File(file.Pos()).Name()] == nil {
			continue
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if path != "runtime" {
				continue
			}
			binding, _ := p.Info.Implicits[spec].(*types.PkgName)
			if spec.Name != nil {
				binding, _ = p.Info.Defs[spec.Name].(*types.PkgName)
			}
			if binding == nil || binding.Name() == "_" || binding.Name() == "." || binding.Imported().Path() != "runtime" {
				continue
			}
			c.planExternalRuntimeImport(p, file, spec, binding)
		}
	}
}

func (c *Compiler) planExternalRuntimeImport(p *Package, file *ast.File, spec *ast.ImportSpec, binding *types.PkgName) {
	errorType, _ := binding.Imported().Scope().Lookup("Error").(*types.TypeName)
	if errorType == nil || errorType.IsAlias() {
		return
	}
	errorMethod, _, _ := types.LookupFieldOrMethod(errorType.Type(), false, nil, "Error")
	plans := map[*ast.FuncDecl]*externalRuntimeErrorPlan{}
	uses := map[*ast.Ident]bool{}
	e := Emitter{c: c, p: p, test: true}
	for _, root := range c.testFileRoots(p, file) {
		f := root.decl
		if root.Kind != "unit" || !testingParam(p, f, "T") || !goTestSyntax(f, "T") {
			continue
		}
		plan, id := e.planExternalRuntimeErrorRoot(f, binding, errorType, errorMethod)
		if plan != nil {
			plans[f], uses[id] = plan, true
		}
	}
	if len(plans) == 0 {
		return
	}
	for id, obj := range p.Info.Uses {
		if obj == binding && !uses[id] {
			return
		}
	}
	inputs := map[string][]byte{}
	for f := range plans {
		if !c.externalObserverSources(p, f, inputs) {
			return
		}
	}
	c.retainExternalUnitInputs(inputs)
	if p.runtimeErrorImports == nil {
		p.runtimeErrorImports = map[*ast.ImportSpec]bool{}
		p.runtimeErrorRoots = map[*ast.FuncDecl]*externalRuntimeErrorPlan{}
	}
	p.runtimeErrorImports[spec] = true
	for f, plan := range plans {
		p.runtimeErrorRoots[f] = plan
	}
}

func (e Emitter) planExternalRuntimeErrorRoot(f *ast.FuncDecl, binding *types.PkgName, errorType *types.TypeName, errorMethod types.Object) (*externalRuntimeErrorPlan, *ast.Ident) {
	info := e.p.Info
	if f.Body == nil || len(f.Body.List) == 0 {
		return nil, nil
	}
	entry, _ := f.Body.List[0].(*ast.DeferStmt)
	if entry == nil || len(entry.Call.Args) != 0 {
		return nil, nil
	}
	lit, _ := ast.Unparen(entry.Call.Fun).(*ast.FuncLit)
	if lit == nil || lit.Type.Params.NumFields() != 0 || lit.Type.Results.NumFields() != 0 || len(lit.Body.List) != 1 {
		return nil, nil
	}
	guard, _ := lit.Body.List[0].(*ast.IfStmt)
	if guard == nil {
		return nil, nil
	}
	assertion, _ := guard.Else.(*ast.IfStmt)
	if assertion == nil {
		return nil, nil
	}
	recoverAssign, recoverLHS := e.runtimeErrorShortDeclaration(guard.Init, 1)
	assertAssign, assertLHS := e.runtimeErrorShortDeclaration(assertion.Init, 2)
	if recoverAssign == nil || assertAssign == nil {
		return nil, nil
	}
	recoverCall, _ := ast.Unparen(recoverAssign.Rhs[0]).(*ast.CallExpr)
	cond, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	recovered := info.Defs[recoverLHS[0]]
	if !e.recoverBuiltin(recoverCall, "recover", 0) || cond == nil ||
		(cond.Op != token.EQL && cond.Op != token.NEQ) || !e.recoverRef(cond.X, recovered) || !e.nilLiteral(cond.Y) {
		return nil, nil
	}
	check, _ := ast.Unparen(assertAssign.Rhs[0]).(*ast.TypeAssertExpr)
	if check == nil || check.Type == nil || !e.recoverRef(check.X, recovered) {
		return nil, nil
	}
	sel, _ := ast.Unparen(check.Type).(*ast.SelectorExpr)
	if sel == nil || !e.recoverRef(sel.X, binding) || info.Uses[sel.Sel] != errorType {
		return nil, nil
	}

	errorValue, _ := info.Defs[assertLHS[0]].(*types.Var)
	okValue, _ := info.Defs[assertLHS[1]].(*types.Var)
	if errorValue == nil || okValue == nil || errorValue.Name() == "_" || okValue.Name() == "_" {
		return nil, nil
	}
	plan := &externalRuntimeErrorPlan{
		guard: guard, assertion: assertion, nilOperator: cond.Op, ok: okValue,
		errorCalls: map[*ast.CallExpr]bool{},
	}
	// Only these expressions may read the recovered interface or asserted
	// error. The bool slot has ordinary lexical scope and lowering.
	forbidden := map[types.Object]bool{recovered: true, errorValue: true}
	allowed := map[ast.Node]bool{}
	handle := info.Defs[f.Name].Type().(*types.Signature).Params().At(0)
	forbidden[handle] = true
	valid := true
	inspect := func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if member, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok {
				method := info.Selections[member]
				if len(x.Args) == 0 && e.recoverRef(member.X, errorValue) &&
					method != nil && method.Kind() == types.MethodVal && method.Obj() == errorMethod {
					allowed[ast.Unparen(member.X)], plan.errorCalls[x] = true, true
					return true
				}
				if e.recoverRef(member.X, handle) && method != nil && method.Kind() == types.MethodVal {
					switch method.Obj().Name() {
					case "Error", "Errorf":
						allowed[ast.Unparen(member.X)] = true
						return true
					}
				}
			}
			var target *ast.Ident
			switch x := ast.Unparen(x.Fun).(type) {
			case *ast.Ident:
				target = x
			case *ast.SelectorExpr:
				target = x.Sel
			}
			if fn, ok := info.Uses[target].(*types.Func); ok && fn.Pkg() == e.p.externalOwner.Type &&
				fn.Parent() == fn.Pkg().Scope() && !x.Ellipsis.IsValid() {
				return true
			}
			valid = false
		case *ast.FuncLit, *ast.TypeAssertExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.SliceExpr, *ast.StarExpr:
			valid = false
		case *ast.BinaryExpr:
			switch x.Op {
			case token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ:
			default:
				valid = false
			}
		case *ast.UnaryExpr:
			valid = x.Op == token.NOT || x.Op == token.ADD || x.Op == token.SUB || x.Op == token.XOR
		case *ast.Ident:
			obj := info.Uses[x]
			if forbidden[obj] {
				valid = allowed[x]
			} else if v, ok := obj.(*types.Var); ok {
				// Const values and local scalars cover the stock body's
				// diagnostics. A mutable global or another receiver
				// would need its own recovery/effect proof.
				_, scalar := v.Type().(*types.Basic)
				valid = scalar && v.Parent() != nil && (v.Pkg() == nil || v.Parent() != v.Pkg().Scope())
			}
		case ast.Stmt:
			switch s := n.(type) {
			case *ast.BlockStmt, *ast.ExprStmt, *ast.IfStmt:
			case *ast.AssignStmt:
				valid = s.Tok == token.DEFINE
			default:
				valid = false
			}
		}
		return valid
	}
	ast.Inspect(guard.Body, inspect)
	ast.Inspect(assertion.Cond, inspect)
	ast.Inspect(assertion.Body, inspect)
	if assertion.Else != nil {
		ast.Inspect(assertion.Else, inspect)
	}

	// The handled operations are calls to checked stock arithmetic. The
	// only other supported panic is a direct terminal builtin string panic.
	body := f.Body.List[1:]
	for i, stmt := range body {
		if x, ok := stmt.(*ast.ExprStmt); ok && i == len(body)-1 {
			if call, ok := ast.Unparen(x.X).(*ast.CallExpr); ok && e.recoverBuiltin(call, "panic", 1) &&
				types.Identical(info.TypeOf(call.Args[0]), types.Typ[types.String]) &&
				info.Types[call.Args[0]].Value != nil {
				plan.stringPanic = call
				continue
			}
		}
		ast.Inspect(stmt, inspect)
	}
	if !valid {
		return nil, nil
	}
	return plan, ast.Unparen(sel.X).(*ast.Ident)
}

func (e Emitter) runtimeErrorShortDeclaration(stmt ast.Stmt, count int) (*ast.AssignStmt, []*ast.Ident) {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != count || len(a.Rhs) != 1 {
		return nil, nil
	}
	ids := make([]*ast.Ident, 0, count)
	for _, lhs := range a.Lhs {
		id, _ := lhs.(*ast.Ident)
		if id == nil || e.p.Info.Defs[id] == nil {
			return nil, nil
		}
		ids = append(ids, id)
	}
	return a, ids
}

func (e Emitter) emitExternalRuntimeErrorBody(f *ast.FuncDecl, p *externalRuntimeErrorPlan) string {
	const resume = "Err(_g_original_payload) => std::panic::resume_unwind(_g_original_payload),\n"
	other := resume
	if p.stringPanic != nil {
		e.markTypedPanic()
		e.c.externalRuntimeStringPanic = true
		other = "Err(_g_payload) => match _g_payload.downcast::<crate::go_typed_panic::BuiltinStringPanic>() {\n" +
			"Ok(_) => (true, None),\n" + resume + "},\n"
	}
	condition := "!_g_had_go_panic"
	if p.nilOperator == token.NEQ {
		condition = "_g_had_go_panic"
	}
	return "let _g_caught = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {\n" +
		e.seq(f.Body.List[1:], nil) + "}));\n" +
		"let (_g_had_go_panic, _g_runtime_error) = match _g_caught {\n" +
		"Ok(()) => (false, None),\n" +
		"Err(_g_payload) => match _g_payload.downcast::<crate::go_arithmetic::ArithmeticPanic>() {\n" +
		"Ok(_g_error) => (true, Some(*_g_error)),\n" + other + "},\n};\n" +
		"if " + condition + " {\n" + e.seq(p.guard.Body.List, nil) + "} else {\n" +
		"let " + e.object(p.ok, p.ok.Name()) + " = _g_runtime_error.is_some();\n" +
		e.emitExternalRuntimeErrorAssertion(p.assertion) + "}\n"
}

func (e Emitter) emitExternalRuntimeErrorAssertion(s *ast.IfStmt) string {
	// Emit the original comparison and diagnostic branches through the
	// ordinary emitter. The proven comma-ok initialization is already done.
	branch := *s
	branch.Init = nil
	return e.seq([]ast.Stmt{&branch}, nil)
}

func (e Emitter) emitExternalRuntimeErrorCall(n *ast.CallExpr) string {
	if e.externalRuntimeError == nil {
		return ""
	}
	if e.externalRuntimeError.errorCalls[n] {
		return "crate::go_string::Str::new(_g_runtime_error.unwrap_or_else(|| panic!(\"runtime error: invalid memory address or nil pointer dereference\")).go_message().as_bytes())"
	}
	if e.externalRuntimeError.stringPanic == n {
		return "crate::go_typed_panic::panic_builtin_str(" + e.eval(n.Args[0], nil) + ")"
	}
	return ""
}

// Only payloads originating from the checked Go arithmetic and string
// panic families can satisfy a source recover witness. Propagate the
// original box for Rust failures and all other unwind payloads.
func externalUnitPanicUnwindArms(stringPanic bool) string {
	arms := "Err(_g_payload) if _g_payload.is::<crate::go_arithmetic::ArithmeticPanic>() => {},\n"
	if stringPanic {
		arms += "Err(_g_payload) if _g_payload.is::<crate::go_typed_panic::BuiltinStringPanic>() => {},\n"
	}
	return arms + "Err(_g_payload) => std::panic::resume_unwind(_g_payload),\n"
}
