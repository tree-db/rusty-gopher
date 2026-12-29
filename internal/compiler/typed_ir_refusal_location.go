package compiler

import (
	"go/ast"
	"go/types"
	"slices"
)

// A synthetic initializer can collect expressions from multiple files.
// Its first file identifies the owner, not necessarily the expression.
func (p *IRProgram) ownsRefusalSpan(fn *IRFunction, span IRSpan) bool {
	if span.File == 0 || int(span.File) >= len(p.Files) || (!fn.InitOwner && span.File != fn.File) {
		return false
	}
	file := &p.Files[span.File]
	return file.Package == fn.Package && file.ID == span.File &&
		span.Start >= 0 && span.Start < span.End && span.End <= len(file.Source)
}

// A nil entry represents a substituted slot that is not a bare type
// parameter. Its invocation can be located, but no single type argument
// is an exact witness for the entire slot.
func (p *IRProgram) refusalDeclarationSlots(fn *IRFunction, blocked []bool, record func(IRSpan)) []*types.TypeParam {
	if fn.Decl == nil || fn.Symbol == 0 || int(fn.Symbol) >= len(p.Symbols) ||
		fn.Signature == 0 || !blocked[fn.Signature] {
		return nil
	}
	owner := p.SourcePackage(fn.Package)
	if owner == nil || owner.Info == nil || !p.ownsRefusalSpan(fn, p.SpanNode(fn.Decl)) {
		return nil
	}
	info := owner.Info
	origin, _ := info.Defs[fn.Decl.Name].(*types.Func)
	if origin == nil || origin.Pkg() != owner.Type || origin != p.Symbols[fn.Symbol].Object {
		return nil
	}
	raw, _ := origin.Type().(*types.Signature)
	row := p.Types[fn.Signature]
	concrete, _ := row.Go.(*types.Signature)
	if raw == nil || concrete == nil || raw.Variadic() != concrete.Variadic() {
		return nil
	}
	var substituted []*types.TypeParam
	slots := func(fields *ast.FieldList, checked, selected *types.Tuple, ids []IRTypeID, variadic bool) {
		if fields == nil || fields.NumFields() != checked.Len() || checked.Len() != selected.Len() || len(ids) != selected.Len() {
			return
		}
		ordinal := 0
		for _, field := range fields.List {
			start := ordinal
			ordinal += max(1, len(field.Names))
			expr := field.Type
			if ellipsis, ok := expr.(*ast.Ellipsis); ok {
				if !variadic || start != len(ids)-1 {
					continue
				}
				expr = ellipsis.Elt
			}
			tv := info.Types[expr]
			for i := start; i < ordinal; i++ {
				if !blocked[ids[i]] || !types.Identical(selected.At(i).Type(), p.Types[ids[i]].Go) {
					continue
				}
				source, lowered := checked.At(i).Type(), selected.At(i).Type()
				if variadic && i == len(ids)-1 {
					if _, ok := field.Type.(*ast.Ellipsis); !ok {
						continue
					}
					source = source.(*types.Slice).Elem()
					lowered = lowered.(*types.Slice).Elem()
				}
				if !tv.IsType() || !types.Identical(tv.Type, source) {
					continue
				}
				if types.Identical(source, lowered) {
					if len(field.Names) == 0 {
						record(p.Span(fn.File, field.Type))
					}
				} else if raw.TypeParams().Len() != 0 {
					param, _ := types.Unalias(source).(*types.TypeParam)
					substituted = append(substituted, param)
				}
			}
		}
	}
	slots(fn.Decl.Type.Params, raw.Params(), concrete.Params(), row.Params, raw.Variadic())
	slots(fn.Decl.Type.Results, raw.Results(), concrete.Results(), row.Results, false)
	return substituted
}

type refusalLoweredCall struct {
	owner *IRFunction
	instr IRInstr
}

type refusalStorageUse struct {
	owner  *IRFunction
	typ    types.Type
	symbol IRSymbolID
}

// Several instantiations can share the same syntax. Only the frame
// that produced this blocked storage can substitute its checked type.
func (p *IRProgram) refusalBodyUse(b *typedIRInstanceBindings, info *types.Info, expr ast.Expr, span IRSpan, use refusalStorageUse) bool {
	if b == nil || b.Program != p || b.Graph == nil || info == nil || use.owner == nil ||
		!p.ownsRefusalSpan(use.owner, span) || p.SpanNode(expr) != span {
		return false
	}
	source, inst := typedIRMethodSiteSourceOwner(b, use.owner, expr)
	if source == nil || source.Info != info || inst == nil || inst.ID != use.owner.Instance || inst.sub == nil {
		return false
	}
	checked := info.TypeOf(expr)
	if checked == nil {
		return false
	}
	actual, err := b.Graph.ActualType(inst.ID, checked)
	return err == nil && actual != nil && types.Identical(actual, use.typ)
}

// A physical call can be lowered in several enclosing instances. Rejoin
// the checked invocation using the lexical instance of this lowered copy
// before comparing the target's concrete type arguments and signature.
func (p *IRProgram) refusalInstanceUse(b *typedIRInstanceBindings, info *types.Info, call *ast.CallExpr, lowered refusalLoweredCall, id *ast.Ident, args []ast.Expr, slots []*types.TypeParam) IRSpan {
	ir := lowered.instr
	if b == nil || b.Program != p || b.Graph == nil ||
		ir.Symbol == 0 || int(ir.Symbol) >= len(p.Symbols) || ir.Type == 0 || int(ir.Type) >= len(p.Types) ||
		ir.Callee != 0 || ir.Receiver != 0 || ir.Closure != 0 || p.SpanNode(call) != ir.Span {
		return IRSpan{}
	}
	if ir.Op != IRCall && ir.Op != IRGo && ir.Op != IRDefer {
		return IRSpan{}
	}
	target := p.Function(ir.Symbol)
	selected := b.Graph.Instance(ir.Instance)
	if target == nil || target.Symbol != ir.Symbol || target.Instance != ir.Instance ||
		selected == nil || selected.ID != ir.Instance || selected.External || selected.Decl != target.Decl ||
		b.functions[ir.Instance] != ir.Symbol || target.Signature != ir.Type || p.Symbols[ir.Symbol].Type != ir.Type {
		return IRSpan{}
	}
	source, caller := typedIRMethodSiteSourceOwner(b, lowered.owner, call)
	if source == nil || source.Info != info || caller == nil || caller.ID != lowered.owner.Instance || caller.sub == nil ||
		!p.ownsRefusalSpan(lowered.owner, ir.Span) {
		return IRSpan{}
	}
	origin, raw := refusalGenericOrigin(info.Uses[id])
	if origin == nil || origin != selected.Origin || origin != p.Symbols[ir.Symbol].Object {
		return IRSpan{}
	}
	concrete := p.Types[ir.Type].Go
	ref, ok := b.Graph.Resolve(caller.ID, call.Fun)
	if !ok || ref.Kind != typedIRDirectFunction || ref.Instance != selected.ID || ref.Origin != origin ||
		ref.Signature == nil || selected.Signature == nil || concrete == nil ||
		!types.Identical(ref.Signature, concrete) || !types.Identical(selected.Signature, concrete) {
		return IRSpan{}
	}
	inst, ok := info.Instances[id]
	funType := info.TypeOf(call.Fun)
	if !ok || inst.TypeArgs.Len() != raw.TypeParams().Len() ||
		len(args) > inst.TypeArgs.Len() || inst.Type == nil || funType == nil {
		return IRSpan{}
	}
	typeArgs := typedIRCopyTypeArgs(inst.TypeArgs)
	for i, arg := range typeArgs {
		if arg == nil {
			return IRSpan{}
		}
		if i < len(args) {
			tv := info.Types[args[i]]
			if !tv.IsType() || !types.Identical(tv.Type, arg) {
				return IRSpan{}
			}
		}
		actual, err := b.Graph.ActualType(caller.ID, arg)
		if err != nil || actual == nil {
			return IRSpan{}
		}
		typeArgs[i] = actual
	}
	if !typedIRSameArgs(typeArgs, selected.Args) {
		return IRSpan{}
	}
	for _, sig := range []types.Type{inst.Type, funType} {
		actual, err := b.Graph.ActualType(caller.ID, sig)
		if err != nil || !types.Identical(actual, concrete) {
			return IRSpan{}
		}
	}
	checked, err := types.Instantiate(nil, raw, typeArgs, true)
	if err != nil || !types.Identical(checked, concrete) {
		return IRSpan{}
	}
	var explicit IRSpan
	for _, slot := range slots {
		if slot != nil && slot.Index() < len(args) && raw.TypeParams().At(slot.Index()) == slot {
			span := p.Span(ir.Span.File, args[slot.Index()])
			if typedIRCheckedSourceSpanContains(ir.Span, span) && p.earlierRefusalLocation(span, explicit) {
				explicit = span
			}
		}
	}
	if explicit.File != 0 {
		return explicit
	}
	return ir.Span
}

func refusalGenericOrigin(object types.Object) (*types.Func, *types.Signature) {
	if fn, ok := object.(*types.Func); ok {
		origin := fn.Origin()
		if sig, ok := origin.Type().(*types.Signature); ok && sig.TypeParams().Len() != 0 {
			return origin, sig
		}
	}
	return nil, nil
}

func refusalInstanceSyntax(info *types.Info, fun ast.Expr) (*ast.Ident, []ast.Expr, bool) {
	if info.Types[fun].IsType() {
		return nil, nil, false
	}
	id := typedIRGenericIdent(fun)
	var args []ast.Expr
	switch e := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		args = []ast.Expr{e.Index}
	case *ast.IndexListExpr:
		args = e.Indices
	}
	if origin, _ := refusalGenericOrigin(info.Uses[id]); origin != nil {
		return id, args, true
	}
	if checked, ok := info.Instances[id]; ok {
		if _, ok := checked.Type.(*types.Signature); ok {
			return id, args, true
		}
	}
	return id, args, len(args) != 0 && !slices.ContainsFunc(args, func(arg ast.Expr) bool {
		return !info.Types[arg].IsType()
	})
}

// The bytes admission check works on interned types, which have no
// location. Find selected lowered uses of those same types (including
// containing storage), then recover their original checked syntax.
func (q *typedIRBytesProvider) stockStorageUse(b *typedIRInstanceBindings) IRSpan {
	p := q.program
	if p.Compiler == nil || len(p.Files) < 2 {
		return IRSpan{}
	}
	parents := make([][]IRTypeID, len(p.Types))
	var queue []IRTypeID
	for _, row := range p.Types[1:] {
		if q.rejectsStockType(row.Go) {
			queue = append(queue, row.ID)
		}
		children := []IRTypeID{row.Underlying, row.Elem, row.Key}
		children = append(children, row.Params...)
		children = append(children, row.Results...)
		for _, field := range row.Fields {
			children = append(children, field.Type)
		}
		for _, child := range children {
			if child != 0 {
				parents[child] = append(parents[child], row.ID)
			}
		}
	}
	blocked := make([]bool, len(p.Types))
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		if !blocked[id] {
			blocked[id] = true
			queue = append(queue, parents[id]...)
		}
	}

	var first IRSpan
	record := func(span IRSpan) {
		if p.earlierRefusalLocation(span, first) {
			first = span
		}
	}
	substituted := make(map[IRSymbolID][]*types.TypeParam)
	for _, fn := range p.Functions {
		if slots := p.refusalDeclarationSlots(fn, blocked, record); len(slots) != 0 {
			substituted[fn.Symbol] = slots
		}
	}
	var body IRSpan
	uses := make(map[IRSpan][]refusalStorageUse)
	calls := make(map[IRSpan][]refusalLoweredCall)
	for _, fn := range p.Functions {
		observe := func(span IRSpan, id IRTypeID, symbol IRSymbolID) {
			if blocked[id] && p.ownsRefusalSpan(fn, span) {
				uses[span] = append(uses[span], refusalStorageUse{owner: fn, typ: p.Types[id].Go, symbol: symbol})
			}
		}
		for _, value := range fn.Values {
			observe(value.Span, value.Type, 0)
		}
		for _, place := range fn.Places {
			observe(place.Span, place.Type, place.Symbol)
		}
		// The checker gives a multi-result call a tuple type. Lowering
		// retains one value per result, or none for a discarded call.
		// Match the selected invocation and the exact checked signature.
		for _, block := range fn.Blocks {
		instructions:
			for _, call := range block.Instrs {
				switch call.Op {
				case IRCall, IRCallInterface, IRGo, IRGoMethod, IRGoClosure, IRGoIndirect, IRDefer:
				default:
					continue
				}
				if call.Type == 0 || !blocked[call.Type] || !p.ownsRefusalSpan(fn, call.Span) {
					continue
				}
				sig := p.Types[call.Type]
				if (len(substituted[call.Symbol]) == 0 && !slices.ContainsFunc(sig.Results, func(id IRTypeID) bool { return blocked[id] })) ||
					(len(call.Results) != 0 && len(call.Results) != len(sig.Results)) {
					continue
				}
				for i, id := range call.Results {
					if id == 0 || int(id) >= len(fn.Values) || fn.Values[id].Type != sig.Results[i] {
						continue instructions
					}
				}
				calls[call.Span] = append(calls[call.Span], refusalLoweredCall{owner: fn, instr: call})
			}
		}
	}

	declarations := make(map[types.Object][]types.Type)
	observeDeclaration := func(object types.Object, id IRTypeID, typ types.Type) {
		if object != nil && blocked[id] {
			declarations[object] = append(declarations[object], typ)
		}
	}
	for _, symbol := range p.Symbols {
		if symbol.Kind == IRSymbolVar && !symbol.External {
			observeDeclaration(symbol.Object, symbol.Type, p.Types[symbol.Type].Go)
		}
	}
	for _, row := range p.Types[1:] {
		if named, ok := row.Go.(*types.Named); ok {
			observeDeclaration(named.Obj(), row.ID, named.Underlying())
		}
		for _, field := range row.Fields {
			if field.Go != nil {
				observeDeclaration(field.Go, field.Type, p.Types[field.Type].Go)
			}
		}
	}
	for _, file := range p.Files[1:] {
		owner := p.SourcePackage(file.Package)
		if file.AST == nil || file.Source == nil || owner == nil || owner.Info == nil {
			continue
		}
		info := owner.Info
		declaredType := func(names []*ast.Ident, expr ast.Expr, typeDefinition bool) {
			if expr == nil {
				return
			}
			checked := info.TypeOf(expr)
			if checked == nil {
				return
			}
			if typeDefinition {
				checked = checked.Underlying()
			}
			for _, name := range names {
				if slices.ContainsFunc(declarations[info.Defs[name]], func(selected types.Type) bool {
					return types.Identical(checked, selected)
				}) {
					record(p.Span(file.ID, expr))
					return
				}
			}
		}
		ast.Inspect(file.AST, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.ValueSpec:
				declaredType(node.Names, node.Type, false)
				// A declaration place is lowered at the name, while
				// the checked storage type belongs to its annotation.
				if node.Type != nil && b != nil {
					span := p.Span(file.ID, node.Type)
					for _, name := range node.Names {
						for _, use := range uses[p.Span(file.ID, name)] {
							if use.symbol != 0 && int(use.symbol) < len(p.Symbols) && p.Symbols[use.symbol].Object == info.Defs[name] &&
								b.locals[use.owner.Instance][info.Defs[name]] == use.symbol && !blocked[use.owner.Signature] &&
								p.earlierRefusalLocation(span, body) &&
								p.refusalBodyUse(b, info, node.Type, span, use) {
								body = span
							}
						}
					}
				}
			case *ast.Field:
				declaredType(node.Names, node.Type, false)
			case *ast.TypeSpec:
				declaredType([]*ast.Ident{node.Name}, node.Type, true)
			case ast.Expr:
				// A synthesized declaration or assignment may share a
				// span with the left-hand identifier. Use the checked
				// type annotation or actual value expression instead.
				if id, ok := node.(*ast.Ident); ok && info.Defs[id] != nil {
					break
				}
				span := p.Span(file.ID, node)
				if call, ok := node.(*ast.CallExpr); ok {
					loweredCalls := calls[span]
					if len(loweredCalls) == 0 && len(uses[span]) == 0 {
						break
					}
					id, args, generic := refusalInstanceSyntax(info, call.Fun)
					if generic || slices.ContainsFunc(loweredCalls, func(lowered refusalLoweredCall) bool {
						origin, _ := refusalGenericOrigin(q.symbol(lowered.instr.Symbol))
						return origin != nil
					}) {
						for _, lowered := range loweredCalls {
							record(p.refusalInstanceUse(b, info, call, lowered, id, args, substituted[lowered.instr.Symbol]))
						}
						break
					}
					if got := info.TypeOf(call.Fun); got != nil && slices.ContainsFunc(loweredCalls, func(lowered refusalLoweredCall) bool {
						return types.Identical(got.Underlying(), p.Types[lowered.instr.Type].Go)
					}) {
						record(span)
					}
				}
				for _, use := range uses[span] {
					if got := info.TypeOf(node); got != nil && types.Identical(got, use.typ) {
						record(span)
					} else if !blocked[use.owner.Signature] && p.earlierRefusalLocation(span, body) && p.refusalBodyUse(b, info, node, span, use) {
						body = span
					}
				}
			}
			return true
		})
	}
	// Preserve explicit signature and invocation witnesses when the
	// same parameter also occurs in the body.
	if first.File == 0 {
		return body
	}
	return first
}

// packedValues proved that the pack is fresh and sequential. Rejoin
// its rejected element to the original argument ordinal, skipping the
// fixed format operand. Receiver values are not source arguments.
func (d *typedIRFmtDomain) locateOperandRefusal(i IRInstr, args []IRValueID, index int, err error) error {
	switch err.(type) {
	case *irRustError, irLowerFailure:
		return err
	}
	call := i.Span
	p := d.q.program
	if i.Ellipsis || !p.ownsRefusalSpan(d.fn, call) || index < 0 || index >= len(args) {
		return err
	}
	file := p.Files[call.File]
	owner := p.SourcePackage(file.Package)
	if file.AST == nil || owner == nil || owner.Info == nil {
		return err
	}
	var operand IRSpan
	var tuple *types.Tuple
	var producer *ast.CallExpr
	var ordinal int
	ast.Inspect(file.AST, func(node ast.Node) bool {
		expr, ok := node.(*ast.CallExpr)
		if !ok || p.Span(file.ID, expr) != call {
			return true
		}
		fixed := len(i.Inputs) - 1
		if fixed < 0 || expr.Ellipsis.IsValid() || owner.Info.TypeOf(expr.Fun) == nil {
			return false
		}
		ordinal = fixed + index
		if len(expr.Args) == fixed+len(args) {
			operand = p.Span(file.ID, expr.Args[ordinal])
		} else if len(expr.Args) == 1 {
			inner, ok := ast.Unparen(expr.Args[0]).(*ast.CallExpr)
			if !ok {
				return false
			}
			tuple, _ = owner.Info.TypeOf(inner).(*types.Tuple)
			if tuple != nil && tuple.Len() == fixed+len(args) {
				producer = inner
				operand = p.Span(file.ID, inner)
			}
		}
		return false
	})
	if operand.File == 0 || operand == call || !typedIRCheckedSourceSpanContains(call, operand) {
		return err
	}
	// Implicit boxing may use the whole call's span. Require its
	// sampled value to agree with the actual operand before locating it.
	v := args[index]
	for remaining := len(d.fn.Values); remaining > 0 && v != 0 && int(v) < len(d.fn.Values); remaining-- {
		span := d.fn.Values[v].Span
		op := d.defs[v]
		if tuple != nil {
			// Every result shares the same source span. Follow only the
			// implicit outer adaptations to the exact inner result slot.
			if op.Op == IRCall || op.Op == IRCallInterface {
				id := d.fn.Values[v].Type
				slot := tuple.At(ordinal).Type()
				if b := d.q.familyBindings; b != nil && d.fn.Instance != 0 {
					if b.Program != p || b.Graph == nil {
						return err
					}
					source, caller := typedIRMethodSiteSourceOwner(b, d.fn, producer)
					if source != owner || caller == nil || caller.ID != d.fn.Instance {
						return err
					}
					actual, e := b.Graph.ActualType(caller.ID, slot)
					if e != nil || actual == nil {
						return err
					}
					slot = actual
				}
				if span == operand && op.Span == operand && len(op.Results) == tuple.Len() &&
					op.Results[ordinal] == v && id != 0 && int(id) < len(p.Types) &&
					types.Identical(p.Types[id].Go, slot) {
					return irUnsupported(operand, "%s", err)
				}
				return err
			}
			if span != call || op.Span != call || len(op.Results) != 1 || op.Results[0] != v {
				return err
			}
		} else if span == operand || typedIRCheckedSourceSpanContains(operand, span) {
			return irUnsupported(span, "%s", err)
		}
		if (op.Op != IRBox && op.Op != IRConvert) || len(op.Inputs) != 1 {
			break
		}
		v = op.Inputs[0]
	}
	return err
}
