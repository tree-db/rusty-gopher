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

// The bytes admission check works on interned types, which have no
// location. Find selected lowered uses of those same types (including
// containing storage), then recover their original checked syntax.
func (q *typedIRBytesProvider) stockStorageUse() IRSpan {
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

	uses := make(map[IRSpan][]types.Type)
	calls := make(map[IRSpan][]types.Type)
	for _, fn := range p.Functions {
		observe := func(span IRSpan, id IRTypeID) {
			if blocked[id] && p.ownsRefusalSpan(fn, span) {
				uses[span] = append(uses[span], p.Types[id].Go)
			}
		}
		for _, value := range fn.Values {
			observe(value.Span, value.Type)
		}
		for _, place := range fn.Places {
			observe(place.Span, place.Type)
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
				if !slices.ContainsFunc(sig.Results, func(id IRTypeID) bool { return blocked[id] }) ||
					(len(call.Results) != 0 && len(call.Results) != len(sig.Results)) {
					continue
				}
				for i, id := range call.Results {
					if id == 0 || int(id) >= len(fn.Values) || fn.Values[id].Type != sig.Results[i] {
						continue instructions
					}
				}
				calls[call.Span] = append(calls[call.Span], sig.Go)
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
	// Unnamed parameters and results have no identifier in Info.Defs.
	// Join the selected declaration to its signature, by ordinal. A dead
	// function with an identical signature is not a source witness.
	var first IRSpan
	for _, fn := range p.Functions {
		if fn.Decl == nil || fn.File == 0 || fn.Signature == 0 || !blocked[fn.Signature] {
			continue
		}
		sig, ok := p.Types[fn.Signature].Go.(*types.Signature)
		if !ok {
			continue
		}
		unnamed := func(fields *ast.FieldList, tuple *types.Tuple, ids []IRTypeID) {
			if fields == nil || fields.NumFields() != tuple.Len() || len(ids) != tuple.Len() {
				return
			}
			i := 0
			for _, field := range fields.List {
				if len(field.Names) == 0 && blocked[ids[i]] && types.Identical(tuple.At(i).Type(), p.Types[ids[i]].Go) {
					span := p.Span(fn.File, field.Type)
					if p.earlierRefusalLocation(span, first) {
						first = span
					}
				}
				i += max(1, len(field.Names))
			}
		}
		typ := p.Types[fn.Signature]
		unnamed(fn.Decl.Type.Params, sig.Params(), typ.Params)
		unnamed(fn.Decl.Type.Results, sig.Results(), typ.Results)
	}
	for _, file := range p.Files[1:] {
		owner := p.SourcePackage(file.Package)
		if file.AST == nil || file.Source == nil || owner == nil || owner.Info == nil {
			continue
		}
		info := owner.Info
		record := func(span IRSpan) {
			if p.earlierRefusalLocation(span, first) {
				first = span
			}
		}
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
				if call, ok := node.(*ast.CallExpr); ok && slices.ContainsFunc(calls[span], func(sig types.Type) bool {
					got := info.TypeOf(call.Fun)
					return got != nil && types.Identical(got.Underlying(), sig)
				}) {
					record(span)
				}
				if got := info.TypeOf(node); got != nil && slices.ContainsFunc(uses[span], func(want types.Type) bool {
					return types.Identical(got, want)
				}) {
					record(span)
				}
			}
			return true
		})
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
				if span == operand && op.Span == operand && len(op.Results) == tuple.Len() &&
					op.Results[ordinal] == v && id != 0 && int(id) < len(p.Types) &&
					types.Identical(p.Types[id].Go, tuple.At(ordinal).Type()) {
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
