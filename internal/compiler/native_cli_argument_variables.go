package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeCLIArgumentVariables struct {
	source      *nativeCLIArgumentValues
	retained    *ordinaryRetainedOptionGraph
	option      *ordinaryRetainedLiteral
	compile     *ast.CallExpr
	compiled    *types.Var
	process     *ast.CallExpr
	namesField  *types.Var
	optionField *types.Var
	restore     *nativeCompilerHeaderRestore
}

// WithVariables already uses the checked retained shallow string-header
// capture. Certify its actual CLI Compile argument, the exact real Code
// destination, and that same Code's physical process -> Run use. Never
// reconstruct a variable list from parsed argv at invocation.
func prepareNativeCLIArgumentVariables(src *nativeCLIArgumentValues, graph *ordinaryRetainedOptionGraph,
	compile, constructor *types.Func) *nativeCLIArgumentVariables {
	if src == nil || src.p == nil || src.withVars == nil || src.codeRun == nil || src.run == nil || src.process == nil ||
		graph == nil || graph.pkg == nil || graph.option == nil || graph.owner == nil || compile == nil || constructor == nil {
		return nil
	}
	p, core := src.p, graph.pkg
	if core.Info == nil || compile.Pkg() != core.Type || constructor.Pkg() != core.Type ||
		compile.Parent() != core.Type.Scope() || constructor.Parent() != core.Type.Scope() {
		return nil
	}
	maker := logicalDecl(core, constructor)
	if maker == nil || maker.Body == nil || len(maker.Body.List) != 1 {
		return nil
	}
	lit, _ := nativeVMWireStackReturn(maker.Body.List[0]).(*ast.FuncLit)
	capture := graph.literals[lit]
	s := constructor.Type().(*types.Signature)
	if capture == nil || capture.sig == nil || lit.Body == nil || len(lit.Body.List) != 1 ||
		s.Params().Len() != 1 || s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), graph.option) ||
		!types.Identical(s.Params().At(0).Type(), src.names.Type()) || capture.sig.Params().Len() != 1 ||
		capture.sig.Results().Len() != 0 || len(capture.captures) != 1 ||
		capture.captures[0].object != s.Params().At(0) || capture.captures[0].kind != ordinaryRetainedHeader {
		return nil
	}
	a := nativeVMF64Assignment(lit.Body.List[0], token.ASSIGN, 1, 1)
	env := capture.sig.Params().At(0)
	if a == nil || !types.Identical(env.Type(), types.NewPointer(graph.owner)) ||
		!nativeVMWireStackRef(core, a.Rhs[0], s.Params().At(0)) {
		return nil
	}
	optField := nativeVMEntryDirectField(core, a.Lhs[0], env)
	if optField == nil || !types.Identical(optField.Type(), src.names.Type()) {
		return nil
	}

	opt := nativeCLIArgumentImportedCall(p, src.withVars, constructor)
	cliDecl := logicalDecl(p, src.run)
	processBody := logicalDecl(p, src.process)
	if !opt || cliDecl == nil || cliDecl.Body == nil || processBody == nil || processBody.Body == nil ||
		len(cliDecl.Body.List) < 3 {
		return nil
	}
	processSig := src.process.Type().(*types.Signature)
	if processSig.Params().Len() != 2 {
		return nil
	}
	call, _ := ast.Unparen(src.codeRun.Fun).(*ast.SelectorExpr)
	if call == nil || !nativeVMWireStackRef(p, call.X, processSig.Params().At(1)) {
		return nil
	}

	parents := parentNodes(cliDecl.Body)
	c, _ := closedCallableParent(parents, src.withVars).(*ast.CallExpr)
	if c == nil || !nativeCLIArgumentImportedCall(p, c, compile) {
		return nil
	}
	found := 0
	for _, x := range c.Args {
		if ast.Unparen(x) == src.withVars {
			found++
		}
	}
	if found != 1 {
		return nil
	}
	bind, _ := closedCallableParent(parents, c).(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 2 ||
		len(bind.Rhs) != 1 || ast.Unparen(bind.Rhs[0]) != c {
		return nil
	}
	code := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	err := nativeCLIReusedNamedError(p, src.run, bind.Lhs[1])
	if code == nil || err == nil || !goError(err.Type()) || !types.Identical(code.Type(), processSig.Params().At(1).Type()) {
		return nil
	}
	body := cliDecl.Body.List
	hand := nativeVMWireStackReturn(body[len(body)-1])
	toProcess, _ := ast.Unparen(hand).(*ast.CallExpr)
	_, selected, fn := ordinaryNormalizeBoundCall(p, hand)
	if selected == nil || fn != src.process || toProcess == nil || toProcess.Ellipsis.IsValid() || len(toProcess.Args) != 2 ||
		!nativeVMWireStackRef(p, selected.X, src.owner) || !nativeVMWireStackRef(p, toProcess.Args[1], code) ||
		!nativeCLIArgSingleUse(p, cliDecl.Body, code, toProcess.Args[1]) {
		return nil
	}
	checked := false
	for i, n := range body[:len(body)-1] {
		if n != bind {
			continue
		}
		g, _ := body[i+1].(*ast.IfStmt)
		if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) == 0 {
			return nil
		}
		test, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
		if test == nil || test.Op != token.NEQ || !nativeVMWireStackRef(p, test.X, err) || !p.Info.Types[test.Y].IsNil() ||
			nativeVMWireStackReturn(g.Body.List[len(g.Body.List)-1]) == nil {
			return nil
		}
		checked = true
	}
	if !checked {
		return nil
	}

	restore := prepareNativeCompilerHeaderRestore(core, graph.owner, optField)
	field := nativeCoreCompileVariableField(core, graph, compile, code.Type(), optField, a, restore)
	if restore == nil || field == nil {
		return nil
	}
	return &nativeCLIArgumentVariables{src, graph, capture, c, code, toProcess, field, optField, restore}
}

func nativeCLIArgumentImportedCall(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || p.Info.Selections[s] != nil || p.Info.Uses[s.Sel] != fn || call.Ellipsis.IsValid() {
		return false
	}
	host, _ := ast.Unparen(s.X).(*ast.Ident)
	qual, _ := p.Info.Uses[host].(*types.PkgName)
	return qual != nil && qual.Imported() == fn.Pkg()
}

func nativeCoreCompileVariableField(p *Package, graph *ordinaryRetainedOptionGraph, compile *types.Func,
	codeType types.Type, vars *types.Var, store *ast.AssignStmt, restore *nativeCompilerHeaderRestore) *types.Var {
	if restore == nil || restore.vars != vars {
		return nil
	}
	d := logicalDecl(p, compile)
	sig := compile.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) < 3 || !sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 2 || !types.Identical(sig.Results().At(0).Type(), codeType) {
		return nil
	}
	owner := nativeVMF64Assignment(d.Body.List[0], token.DEFINE, 1, 1)
	options, _ := d.Body.List[1].(*ast.RangeStmt)
	if owner == nil || options == nil || options.Tok != token.DEFINE ||
		options.Body == nil || len(options.Body.List) != 1 ||
		!nativeVMWireStackRef(p, options.X, sig.Params().At(1)) {
		return nil
	}
	c := ordinaryKeysDefined(p.Info, owner.Lhs[0])
	o := ordinaryKeysDefined(p.Info, options.Value)
	fresh, _ := ast.Unparen(owner.Rhs[0]).(*ast.UnaryExpr)
	stmt, _ := options.Body.List[0].(*ast.ExprStmt)
	if c == nil || !types.Identical(c.Type(), types.NewPointer(graph.owner)) ||
		fresh == nil || fresh.Op != token.AND || o == nil || !types.Identical(o.Type(), graph.option) || stmt == nil {
		return nil
	}
	lit, _ := ast.Unparen(fresh.X).(*ast.CompositeLit)
	call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	if lit == nil || len(lit.Elts) != 0 || call == nil || call.Ellipsis.IsValid() ||
		len(call.Args) != 1 || !nativeVMWireStackRef(p, call.Fun, o) || !nativeVMWireStackRef(p, call.Args[0], c) {
		return nil
	}
	last, _ := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
	if last == nil || len(last.Results) != 2 || !p.Info.Types[last.Results[1]].IsNil() {
		return nil
	}
	addr, _ := ast.Unparen(last.Results[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND || !types.Identical(p.Info.TypeOf(addr), codeType) {
		return nil
	}
	rec, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if rec == nil {
		return nil
	}
	var field *types.Var
	var read *ast.SelectorExpr
	var codeNames *ast.Ident
	for _, elem := range rec.Elts {
		kv, _ := elem.(*ast.KeyValueExpr)
		if kv == nil || nativeVMEntryDirectField(p, kv.Value, c) != vars {
			continue
		}
		key, _ := ast.Unparen(kv.Key).(*ast.Ident)
		if field != nil || key == nil {
			return nil
		}
		field, _ = p.Info.Uses[key].(*types.Var)
		codeNames = key
		read, _ = ast.Unparen(kv.Value).(*ast.SelectorExpr)
	}
	made, _ := ast.Unparen(store.Lhs[0]).(*ast.SelectorExpr)
	if field == nil || read == nil || made == nil || !types.Identical(field.Type(), vars.Type()) {
		return nil
	}

	// Same compiler vars header can only be set by this one original
	// option and cannot be changed by another retained option or range.
	ranges := 0
	for _, f := range p.Files {
		parents := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != vars {
				continue
			}
			node, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
			if node == made || node == read || restore.uses[node] {
				continue
			}
			loop, _ := closedCallableParent(parents, node).(*ast.RangeStmt)
			if node == nil || loop == nil || ast.Unparen(loop.X) != node ||
				nativeVMEntryDirectField(p, node, c) != vars || ordinaryIteratorEnclosingDecl(parents, loop) != d {
				return nil
			}
			ranges++
		}
	}
	if ranges != 1 || !nativeCoreCodeVariablesReadOnly(p, field, codeNames, codeType) {
		return nil
	}
	return field
}

type nativeCLIArgumentVariablesReady struct {
	owner   *nativeCLIArgumentVariables
	restore *nativeCompilerHeaderRestoreReady
}

func (q *nativeCLIArgumentVariables) finish(restore *nativeCompilerHeaderRestoreReady) *nativeCLIArgumentVariablesReady {
	if q == nil || restore == nil || restore.source != q.restore {
		return nil
	}
	return &nativeCLIArgumentVariablesReady{q, restore}
}

func (q *nativeCLIArgumentVariablesReady) ownsVariables(p *Package, setup, run *ast.CallExpr, names, values *types.Var) bool {
	if q == nil || q.owner == nil || q.restore == nil {
		return false
	}
	r := q.owner
	return r.source != nil && r.source.p == p && setup == r.source.withVars && run == r.source.codeRun &&
		names == r.source.names && values == r.source.values && r.namesField != nil && r.optionField != nil
}

func nativeCLIArgSingleUse(p *Package, body ast.Node, object *types.Var, site ast.Expr) bool {
	seen := false
	for n := range ast.Preorder(body) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != object {
			continue
		}
		if seen || id != ast.Unparen(site) {
			return false
		}
		seen = true
	}
	return seen
}

func nativeCoreCodeVariablesReadOnly(p *Package, field *types.Var, initializer *ast.Ident, codeType types.Type) bool {
	var observed *ast.FuncDecl
	count := 0
	for _, f := range p.Files {
		parents := parentNodes(f)
		for n := range ast.Preorder(f) {
			id, _ := n.(*ast.Ident)
			if id == nil || p.Info.Uses[id] != field || id == initializer {
				continue
			}
			sel, _ := closedCallableParent(parents, id).(*ast.SelectorExpr)
			if sel == nil || sel.Sel != id {
				return false
			}
			recv := ordinaryIteratorVariable(p.Info, sel.X)
			if recv == nil || !types.Identical(recv.Type(), codeType) {
				return false
			}
			d := ordinaryIteratorEnclosingDecl(parents, sel)
			if d == nil || observed != nil && d != observed {
				return false
			}
			switch use := closedCallableParent(parents, sel).(type) {
			case *ast.CallExpr:
				if nativeCLIArgBuiltin(p, use, "len", 1) == nil || ast.Unparen(use.Args[0]) != sel {
					return false
				}
			case *ast.IndexExpr:
				if ast.Unparen(use.X) != sel {
					return false
				}
				if a, _ := closedCallableParent(parents, use).(*ast.AssignStmt); a != nil {
					for _, x := range a.Lhs {
						if ast.Unparen(x) == use {
							return false
						}
					}
				}
				if a, _ := closedCallableParent(parents, use).(*ast.UnaryExpr); a != nil && a.Op == token.AND {
					return false
				}
			default:
				return false
			}
			observed = d
			count++
		}
	}
	return observed != nil && count == 3
}

// These real short declarations add the query/Code local but reuse
// runInternal's existing named Go error. Go/types records the latter
// occurrence in Uses, not Defs; do not accept a similarly typed shadow.
func nativeCLIReusedNamedError(p *Package, run *types.Func, expr ast.Expr) *types.Var {
	if p == nil || p.Info == nil || run == nil {
		return nil
	}
	sig, _ := run.Type().(*types.Signature)
	id, _ := ast.Unparen(expr).(*ast.Ident)
	if sig == nil || sig.Results().Len() != 1 || id == nil {
		return nil
	}
	actual := sig.Results().At(0)
	if actual.Name() == "" || actual.Name() == "_" || !goError(actual.Type()) || p.Info.Uses[id] != actual {
		return nil
	}
	return actual
}
