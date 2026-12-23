package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The live numbered JSON provider directly creates this recursive value
// family. Scalars cannot be typed errors, and each successfully decoded
// collection owns fresh backing independent of the source Reader and the
// previous decoder frame. This is an ingress fact, not an alias proof
// after query/module callbacks have seen the value.
type liveJSONNumberedIngress struct {
	pkg       *Package
	field     *logicalDecoderFieldTicket
	reader    *logicalDecoderReaderInputs
	bridge    *liveLogicalDecoderBridge
	next      *types.Func
	plain     *logicalDecoderProducer
	success   *ast.ReturnStmt
	value     *types.Var
	number    *types.Named
	dynamic   [5]types.Type // bool, string, json.Number, []any, map[string]any; plus nil
	arguments map[*ast.CallExpr]liveJSONNumberedArgument
}

// The calling source ignores the bool but immediately returns a real
// typed error before using the local as data. False therefore supplies
// the original nil and does not buy any data from the error path.
type liveJSONNumberedArgument struct {
	factory *ast.CallExpr
	reader  *ast.CallExpr
	next    *ast.CallExpr
	value   *types.Var
	guard   *ast.IfStmt
}

func logicalJSONArgumentErrorGuard(info *types.Info, branch *ast.IfStmt, v *types.Var) bool {
	if branch == nil || branch.Else != nil || branch.Body == nil || len(branch.Body.List) != 1 {
		return false
	}
	init, _ := branch.Init.(*ast.AssignStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 {
		return false
	}
	e, _ := logicalID(info, init.Lhs[0], true).(*types.Var)
	ok, _ := logicalID(info, init.Lhs[1], true).(*types.Var)
	x, _ := ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
	if e == nil || ok == nil || x == nil || x.Type == nil ||
		!types.Identical(info.TypeOf(x.Type), types.Universe.Lookup("error").Type()) ||
		!types.Identical(e.Type(), types.Universe.Lookup("error").Type()) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) ||
		logicalID(info, x.X, false) != v || logicalID(info, branch.Cond, false) != ok {
		return false
	}
	ret, _ := branch.Body.List[0].(*ast.ReturnStmt)
	return ret != nil && len(ret.Results) == 1 && logicalID(info, ret.Results[0], false) == e
}

func planLiveJSONNumberedIngress(p *Package, iter *logicalDecoderIteratorRole,
	readers *logicalDecoderReaderInputs, provider *liveLogicalDecoderBridge,
) *liveJSONNumberedIngress {
	if p == nil || p.Info == nil || p.Type == nil || iter == nil || iter.next == nil || iter.holder == nil ||
		iter.holder.Obj().Pkg() != p.Type || provider == nil || provider.fields == nil ||
		readers == nil || provider.inputs != readers || readers.pull != provider.fields || len(provider.whole) != 1 {
		return nil
	}
	info, fields := p.Info, provider.fields
	var owned *logicalDecoderProducer
	for closure, q := range provider.whole {
		if q == nil || q.closure != closure || q.kind != liveDecoderOwnedClosure || q.constructor == nil ||
			q.decoder == nil || q.decode == nil || q.useNumber == nil || q.newDecoder == nil ||
			fields.producers[q.constructor] != q || provider.mode[q.useNumber] != q || provider.fresh[q.newDecoder] != q {
			return nil
		}
		owned = q
	}
	stock := jsonV1NumberedType(owned.decoder.Type())
	if stock == nil || stock.Obj().Pkg() == nil {
		return nil
	}
	textNumber, _ := stock.Obj().Pkg().Scope().Lookup("Number").(*types.TypeName)
	if textNumber == nil || textNumber.IsAlias() || !exactOrdinaryJSONNumber(textNumber.Type()) {
		return nil
	}
	number, _ := textNumber.Type().(*types.Named)
	if number == nil {
		return nil
	}
	decl := logicalDecl(p, iter.next)
	if decl == nil || decl.Body == nil || len(decl.Body.List) < 4 {
		return nil
	}
	pull, _ := decl.Body.List[1].(*ast.AssignStmt)
	success, _ := decl.Body.List[len(decl.Body.List)-1].(*ast.ReturnStmt)
	if pull == nil || pull.Tok != token.DEFINE || len(pull.Lhs) != 2 || len(pull.Rhs) != 1 ||
		logicalCall(pull.Rhs[0]) != fields.consumer || decl.Body.List[2] != iter.failed ||
		success == nil || len(success.Results) != 2 {
		return nil
	}
	value, _ := logicalID(info, pull.Lhs[0], true).(*types.Var)
	successID, _ := ast.Unparen(success.Results[0]).(*ast.Ident)
	pass, known := logicalBool(info, success.Results[1])
	if value == nil || !exactRecursiveEmptyInterface(value.Type()) || successID == nil ||
		info.Uses[successID] != value || !known || !pass {
		return nil
	}
	for id, use := range info.Uses {
		if use == value && id != successID {
			return nil // no rebound, captured, or intermediate exposure before success
		}
	}
	anyType := types.Universe.Lookup("any").Type()
	out := &liveJSONNumberedIngress{
		pkg: p, field: fields, reader: readers, bridge: provider, next: iter.next, plain: owned,
		value: value, success: success, number: number,
		dynamic: [5]types.Type{types.Typ[types.Bool], types.Typ[types.String], number,
			types.NewSlice(anyType), types.NewMap(types.Typ[types.String], anyType)},
		arguments: make(map[*ast.CallExpr]liveJSONNumberedArgument),
	}
	for _, f := range p.Files {
		parents := parentNodes(f)
		for node := range ast.Preorder(f) {
			makeIter, _ := node.(*ast.CallExpr)
			makeReader := readers.localText[makeIter]
			if makeReader == nil || logicalID(info, makeIter.Fun, false) != owned.constructor {
				continue
			}
			host := fixtureOuter(makeIter, parents)
			sel, _ := parents[host].(*ast.SelectorExpr)
			if sel == nil || sel.X != host {
				return nil
			}
			method := info.Selections[sel]
			if method == nil || method.Kind() != types.MethodVal || method.Obj().Name() != iter.next.Name() ||
				!types.Identical(method.Recv(), info.TypeOf(makeIter)) {
				return nil
			}
			resultType := info.TypeOf(makeIter)
			if resultType == nil {
				return nil
			}
			result, _ := resultType.Underlying().(*types.Interface)
			canonical := types.NewMethodSet(resultType).Lookup(nil, iter.next.Name())
			if result == nil || canonical == nil || canonical.Obj() != method.Obj() ||
				!types.Implements(types.NewPointer(iter.holder), result) {
				return nil
			}
			invoke, _ := parents[fixtureOuter(sel, parents)].(*ast.CallExpr)
			if invoke == nil || ast.Unparen(invoke.Fun) != sel || len(invoke.Args) != 0 || invoke.Ellipsis.IsValid() {
				return nil
			}
			bind, _ := parents[fixtureOuter(invoke, parents)].(*ast.AssignStmt)
			if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 2 || len(bind.Rhs) != 1 ||
				logicalCall(bind.Rhs[0]) != invoke {
				return nil
			}
			v, _ := logicalID(info, bind.Lhs[0], true).(*types.Var)
			ignored, _ := ast.Unparen(bind.Lhs[1]).(*ast.Ident)
			block, _ := parents[bind].(*ast.BlockStmt)
			if v == nil || !exactRecursiveEmptyInterface(v.Type()) || ignored == nil || ignored.Name != "_" || block == nil {
				return nil
			}
			var guard *ast.IfStmt
			for i, line := range block.List {
				if line == bind && i+1 < len(block.List) {
					guard, _ = block.List[i+1].(*ast.IfStmt)
					break
				}
			}
			if !logicalJSONArgumentErrorGuard(info, guard, v) {
				return nil
			}
			out.arguments[invoke] = liveJSONNumberedArgument{makeIter, makeReader, invoke, v, guard}
		}
	}
	return out
}

// Expose only the exact plain-Decode origins. The unrelated Token/More
// iterator, raw/YAML inputs, wrappers and the polymorphic Code.Run call do
// not become numbered here. The app data owner must still prove their own
// ingress/guards and how the selected objects flow through real mutations.
func (q *liveJSONNumberedIngress) plainValueFamily(bridge *liveLogicalDecoderBridge, factory *types.Func) ([]types.Type, bool) {
	if q == nil || q.bridge != bridge || q.plain == nil || q.field == nil ||
		factory != q.plain.constructor || q.field.producers[factory] != q.plain {
		return nil, false
	}
	return append([]types.Type(nil), q.dynamic[:]...), true
}

func (q *liveJSONNumberedIngress) checkedArgument(call *ast.CallExpr, guard *ast.IfStmt, value *types.Var) bool {
	if q == nil || q.pkg == nil || q.pkg.Info == nil || q.reader == nil || q.plain == nil ||
		call == nil || guard == nil || value == nil {
		return false
	}
	r, ok := q.arguments[call]
	return ok && r.guard == guard && r.value == value && r.next == call &&
		q.reader.localText[r.factory] == r.reader && logicalID(q.pkg.Info, r.factory.Fun, false) == q.plain.constructor
}

func (q *liveJSONNumberedIngress) matches(r *liveLogicalInputRuntime) bool {
	return q != nil && r != nil && q.pkg == r.pkg && q.field == r.field &&
		q.reader == r.inputs && q.bridge == r.producer && r.iterator != nil &&
		q.next == r.iterator.next && q.success != nil && q.number != nil &&
		q.plain != nil && r.field != nil && r.field.producers[q.plain.constructor] == q.plain
}


// The original selected CLI consumes input through an interface and can
// still choose raw, YAML, Token, file or slurped input. This receipt binds
// its physical Next-to-Code.Run edge but does not choose a factory. E must
// prove the actual originating iterator in addition to this handoff.
type logicalJSONRunHandoff struct {
	ingress    *liveJSONNumberedIngress
	process    *types.Func
	iterator   *types.Var
	pull       *ast.CallExpr
	value      *types.Var
	errorGuard *ast.IfStmt
	run        *ast.CallExpr
	coreRun    *types.Func
}

func checkedLogicalJSONLoopExit(info *types.Info, s ast.Stmt, pass *types.Var) bool {
	branch, _ := s.(*ast.IfStmt)
	if branch == nil || branch.Init != nil || branch.Else != nil || branch.Body == nil || len(branch.Body.List) != 1 {
		return false
	}
	test, _ := ast.Unparen(branch.Cond).(*ast.UnaryExpr)
	end, _ := branch.Body.List[0].(*ast.BranchStmt)
	return test != nil && test.Op == token.NOT && logicalID(info, test.X, false) == pass &&
		end != nil && end.Tok == token.BREAK && end.Label == nil
}

func checkedLogicalJSONLoopError(info *types.Info, s ast.Stmt, value *types.Var) *ast.IfStmt {
	branch, _ := s.(*ast.IfStmt)
	if branch == nil || branch.Else != nil || branch.Body == nil || len(branch.Body.List) < 1 {
		return nil
	}
	init, _ := branch.Init.(*ast.AssignStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 {
		return nil
	}
	errVar, _ := logicalID(info, init.Lhs[0], true).(*types.Var)
	okVar, _ := logicalID(info, init.Lhs[1], true).(*types.Var)
	x, _ := ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
	end, _ := branch.Body.List[len(branch.Body.List)-1].(*ast.BranchStmt)
	if x == nil || x.Type == nil || end == nil || end.Tok != token.CONTINUE || end.Label != nil ||
		errVar == nil || okVar == nil || logicalID(info, x.X, false) != value ||
		!types.Identical(info.TypeOf(x.Type), types.Universe.Lookup("error").Type()) ||
		!types.Identical(errVar.Type(), types.Universe.Lookup("error").Type()) ||
		!types.Identical(okVar.Type(), types.Typ[types.Bool]) || logicalID(info, branch.Cond, false) != okVar {
		return nil
	}
	return branch
}

// Require the core Run provider already selected by E. A name match, a
// local call with the same signature or a generic interface invocation
// does not grant this ingress.
func (q *liveJSONNumberedIngress) planRunHandoff(coreRun *types.Func) *logicalJSONRunHandoff {
	if q == nil || q.pkg == nil || q.pkg.Info == nil || q.plain == nil || q.next == nil ||
		coreRun == nil || coreRun.Pkg() == nil || coreRun.Pkg() == q.pkg.Type {
		return nil
	}
	info := q.pkg.Info
	inputType := q.plain.constructor.Type().(*types.Signature).Results().At(0).Type()
	next := types.NewMethodSet(inputType).Lookup(nil, q.next.Name())
	coreSig, _ := coreRun.Type().(*types.Signature)
	if next == nil || coreSig == nil || coreSig.Recv() == nil || !coreSig.Variadic() ||
		coreSig.Params().Len() != 2 || coreSig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(coreSig.Params().At(0).Type()) ||
		!exactRecursiveEmptyInterface(logicalSliceElement(coreSig.Params().At(1).Type())) {
		return nil
	}
	var out *logicalJSONRunHandoff
	for _, file := range q.pkg.Files {
		for _, raw := range file.Decls {
			fn, _ := raw.(*ast.FuncDecl)
			if fn == nil || fn.Recv == nil || fn.Body == nil {
				continue
			}
			m, _ := info.Defs[fn.Name].(*types.Func)
			if m == nil {
				return nil
			}
			sig, _ := m.Type().(*types.Signature)
			if sig == nil || sig.Params().Len() != 2 || !types.Identical(sig.Params().At(0).Type(), inputType) ||
				!types.Identical(sig.Params().At(1).Type(), coreSig.Recv().Type()) {
				continue
			}
			iter, code := sig.Params().At(0), sig.Params().At(1)
			for _, stmt := range fn.Body.List {
				loop, _ := stmt.(*ast.ForStmt)
				if loop == nil || loop.Init != nil || loop.Cond != nil || loop.Post != nil ||
					loop.Body == nil || len(loop.Body.List) != 4 {
					continue
				}
				b := loop.Body.List
				read, _ := b[0].(*ast.AssignStmt)
				if read == nil || read.Tok != token.DEFINE || len(read.Lhs) != 2 || len(read.Rhs) != 1 {
					continue
				}
				pull := logicalCall(read.Rhs[0])
				value, _ := logicalID(info, read.Lhs[0], true).(*types.Var)
				ok, _ := logicalID(info, read.Lhs[1], true).(*types.Var)
				if pull == nil || len(pull.Args) != 0 || pull.Ellipsis.IsValid() || value == nil || ok == nil ||
					!exactRecursiveEmptyInterface(value.Type()) || !types.Identical(ok.Type(), types.Typ[types.Bool]) ||
					!checkedLogicalJSONLoopExit(info, b[1], ok) {
					continue
				}
				selector, pullMethod := logicalSelector(info, pull.Fun, types.MethodVal, iter)
				if selector == nil || pullMethod.Obj() != next.Obj() {
					continue
				}
				errorBranch := checkedLogicalJSONLoopError(info, b[2], value)
				remaining, _ := b[3].(*ast.IfStmt)
				if errorBranch == nil || remaining == nil || remaining.Else != nil {
					continue
				}
				init, _ := remaining.Init.(*ast.AssignStmt)
				if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
					continue
				}
				outer := logicalCall(init.Rhs[0])
				if outer == nil || outer.Ellipsis.IsValid() || len(outer.Args) != 1 {
					continue
				}
				run := logicalCall(outer.Args[0])
				if run == nil || !run.Ellipsis.IsValid() || len(run.Args) != 2 || logicalID(info, run.Args[0], false) != value {
					continue
				}
				sel, runMethod := logicalSelector(info, run.Fun, types.MethodVal, code)
				if sel == nil || runMethod.Obj() != coreRun || out != nil {
					return nil
				}
				// The loop is entered via its original Next/eof/error
				// gates, never a jump into the lower part of the body.
				for node := range ast.Preorder(fn.Body) {
					if b, ok := node.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
						return nil
					}
				}
				out = &logicalJSONRunHandoff{
					ingress: q, process: m, iterator: iter, pull: pull, value: value,
					errorGuard: errorBranch, run: run, coreRun: coreRun,
				}
			}
		}
	}
	return out
}
