package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

// The original direct SSA read-only proof remains unchanged. This
// separate ordinary local descriptor route authenticates a single
// initialized nonescaping []rune slot and its exact sampled uses. It
// never admits a capacity, view, growth, alias header, or element address.
type typedIRLocalRuneUse struct {
	id      *ast.Ident
	index   *ast.IndexExpr
	call    *ast.CallExpr
	length  bool
	assign  *ast.AssignStmt
	ordinal int
}
type typedIRLocalRuneWrite struct {
	use                       typedIRLocalRuneUse
	place                     IRPlace
	header, index, rhs, store typedIRNoGrowthPoint
}

func typedIRLocalRuneSliceSlotProof(p *IRProgram, b *typedIRInstanceBindings, f *IRFunction, conversion IRInstr) (accepted bool) {
	defer func() {
		if recover() != nil {
			accepted = false
		}
	}()
	if !typedIRProcessExitOrdinary(p) || b == nil || b.Program != p || b.Graph == nil || f == nil || f.Decl == nil || f.Body != f.Decl.Body || f.Receiver != 0 || f.Closure != 0 || f.InitOwner || f.ManualAdapter != 0 || f.Instance == 0 ||
		p.Function(f.Symbol) != f || b.functions[f.Instance] != f.Symbol || len(conversion.Inputs) != 1 || len(conversion.Results) != 1 || conversion.Op != IRConvert {
		return false
	}
	source := p.SourcePackage(f.Package)
	if source == nil || source.Info == nil || source.Type == nil || p.packageIDs[source.Type] != f.Package || f.File == 0 || int(f.File) >= len(p.Files) || p.Files[f.File].Package != f.Package {
		return false
	}
	file := p.Files[f.File].AST
	if file == nil || p.fileIDs[file] != f.File {
		return false
	}
	slice := types.NewSlice(types.Typ[types.Int32])
	runeType := types.Typ[types.Int32]
	from, to := typedIRNoGrowthValueType(p, f, conversion.Inputs[0]), typedIRNoGrowthValueType(p, f, conversion.Results[0])
	if !typedIRProcessIdentical(from, types.Typ[types.String]) || !typedIRProcessIdentical(to, slice) {
		return false
	}
	convert, ok := typedIRNoGrowthProducer(f, conversion.Results[0])
	if !ok || convert.block != f.Entry || !reflect.DeepEqual(convert.op, conversion) {
		return false
	}
	parents := parentNodes(file)
	var call *ast.CallExpr
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		c, ok := n.(*ast.CallExpr)
		if ok && p.SpanNode(c) == conversion.Span && typedIRProcessIdentical(source.Info.TypeOf(c), slice) {
			if call != nil {
				panic("duplicate rune conversion")
			}
			call = c
		}
		return true
	})
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !source.Info.Types[call.Fun].IsType() || !typedIRProcessIdentical(source.Info.TypeOf(call.Args[0]), from) {
		return false
	}
	actual, _ := typedIRMethodSiteSourceOwner(b, f, call)
	if actual != source {
		return false
	}
	assign, ok := parents[call].(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || assign.Rhs[0] != call {
		return false
	}
	root, ok := assign.Lhs[0].(*ast.Ident)
	if !ok {
		return false
	}
	variable, ok := source.Info.Defs[root].(*types.Var)
	if !ok || variable.Pkg() != source.Type || variable.Parent() == source.Type.Scope() || !typedIRProcessIdentical(variable.Type(), slice) {
		return false
	}
	slot := b.locals[f.Instance][variable]
	if slot == 0 || int(slot) >= len(p.Symbols) {
		return false
	}
	sym := p.Symbols[slot]
	if sym.ID != slot || sym.Object != variable || sym.Kind != IRSymbolVar || sym.Global || sym.External || sym.Package != f.Package || sym.Type == 0 || int(sym.Type) >= len(p.Types) || !typedIRProcessIdentical(p.Types[sym.Type].Go, slice) {
		return false
	}
	loc := 0
	for _, id := range f.Locals {
		if id == slot {
			loc++
		}
	}
	if loc != 1 {
		return false
	}
	uses := map[IRSpan]typedIRLocalRuneUse{}
	seenSource := map[*ast.Ident]bool{}
	sourceOK := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !sourceOK {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok || source.Info.Uses[id] != variable {
			return true
		}
		lexical, ok := typedIRStockOriginalLexicalAt(source.Info, file, id)
		if !ok || lexical.object != variable || seenSource[id] {
			sourceOK = false
			return false
		}
		seenSource[id] = true
		row := typedIRLocalRuneUse{id: id, ordinal: -1}
		switch parent := parents[id].(type) {
		case *ast.IndexExpr:
			if parent.X != id || !typedIRProcessIdentical(source.Info.TypeOf(parent), runeType) {
				sourceOK = false
				return false
			}
			row.index = parent
			switch outer := parents[parent].(type) {
			case *ast.UnaryExpr:
				if outer.Op == token.AND {
					sourceOK = false
					return false
				}
			case *ast.IncDecStmt:
				sourceOK = false
				return false
			case *ast.AssignStmt:
				for j, lhs := range outer.Lhs {
					if lhs == parent {
						if row.assign != nil || outer.Tok != token.ASSIGN || len(outer.Lhs) != len(outer.Rhs) {
							sourceOK = false
							return false
						}
						row.assign = outer
						row.ordinal = j
					}
				}
			}
		case *ast.CallExpr:
			if len(parent.Args) != 1 || parent.Args[0] != id || parent.Ellipsis.IsValid() {
				sourceOK = false
				return false
			}
			row.call = parent
			if typedIRNoGrowthBuiltin(source.Info, parent, "len") && typedIRProcessIdentical(source.Info.TypeOf(parent), types.Typ[types.Int]) {
				row.length = true
			} else if !source.Info.Types[parent.Fun].IsType() || !typedIRProcessIdentical(source.Info.TypeOf(parent), types.Typ[types.String]) || !types.ConvertibleTo(slice, source.Info.TypeOf(parent)) {
				sourceOK = false
				return false
			}
		default:
			sourceOK = false
			return false
		}
		span := p.SpanNode(id)
		if _, ok := uses[span]; ok {
			sourceOK = false
			return false
		}
		uses[span] = row
		return true
	})
	if !sourceOK || len(uses) == 0 {
		return false
	}
	for id, obj := range source.Info.Uses {
		if obj == variable && !seenSource[id] {
			return false
		}
	}
	// No hidden capture or cross-frame alias of this exact instance-local slot.
	for _, frame := range p.Functions {
		if frame == nil {
			return false
		}
		for _, id := range frame.Captures {
			if id == slot {
				return false
			}
		}
		for _, id := range frame.CapturedCells {
			if id == slot {
				return false
			}
		}
		if frame == f {
			continue
		}
		for _, pl := range frame.Places[1:] {
			if pl.Symbol == slot {
				return false
			}
		}
		for _, block := range frame.Blocks[1:] {
			for _, op := range block.Instrs {
				if op.Symbol == slot {
					return false
				}
			}
		}
	}
	localPlaces := map[IRPlaceID]IRPlace{}
	rootPlace := IRPlaceID(0)
	declSpan := p.SpanNode(root)
	for _, pl := range f.Places[1:] {
		if pl.Symbol != slot {
			continue
		}
		if pl.ID == 0 || int(pl.ID) >= len(f.Places) || !reflect.DeepEqual(f.Places[pl.ID], pl) || pl.Kind != IRPlaceSymbol || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 || pl.Type != sym.Type {
			return false
		}
		if pl.Span == declSpan {
			if rootPlace != 0 {
				return false
			}
			rootPlace = pl.ID
		} else if _, ok := uses[pl.Span]; !ok {
			return false
		}
		localPlaces[pl.ID] = pl
	}
	if rootPlace == 0 || len(localPlaces) != len(uses)+1 {
		return false
	}
	header := map[IRValueID]typedIRLocalRuneUse{}
	headerPoint := map[IRValueID]typedIRNoGrowthPoint{}
	seenPlaces := map[IRPlaceID]bool{}
	seenUses := map[IRSpan]bool{}
	var store, declare typedIRNoGrowthPoint
	for _, block := range f.Blocks[1:] {
		for j, op := range block.Instrs {
			point := typedIRNoGrowthPoint{block.ID, j, op}
			if op.Symbol == slot {
				if declare.block != 0 || op.Op != IRDeclare || block.ID != f.Entry || !typedIRNoGrowthPlainOp(op) || op.Constant != nil || op.Token != token.ILLEGAL || len(op.Inputs) != 0 || len(op.Results) != 0 || len(op.Places) != 0 || op.Type != sym.Type || (op.Span != declSpan && op.Span != p.SpanNode(assign)) {
					return false
				}
				declare = point
			}
			for _, pid := range op.Places {
				pl, ok := localPlaces[pid]
				if !ok {
					continue
				}
				if seenPlaces[pid] || len(op.Places) != 1 {
					return false
				}
				seenPlaces[pid] = true
				if pid == rootPlace {
					if store.block != 0 || block.ID != f.Entry || op.Op != IRStore || len(op.Inputs) != 1 || op.Inputs[0] != conversion.Results[0] || len(op.Results) != 0 || op.Span != p.SpanNode(assign) ||
						!typedIRNoGrowthPlainOp(op) || op.Symbol != 0 || op.Constant != nil || op.Token != token.ILLEGAL {
						return false
					}
					store = point
				} else {
					use, ok := uses[pl.Span]
					if !ok || seenUses[pl.Span] || op.Op != IRLoad || len(op.Results) != 1 {
						return false
					}
					id := op.Results[0]
					sample, ok := typedIRNoGrowthDirectLoad(p, f, id, use.id, variable, slot)
					if !ok || sample.block != block.ID || sample.index != j {
						return false
					}
					if _, ok := header[id]; ok {
						return false
					}
					header[id] = use
					headerPoint[id] = point
					seenUses[pl.Span] = true
				}
			}
		}
	}
	if declare.block != f.Entry || store.block != f.Entry || declare.index >= store.index || convert.index >= store.index || len(seenPlaces) != len(localPlaces) || len(seenUses) != len(uses) || len(header) != len(uses) {
		return false
	}
	for id, point := range headerPoint {
		if !typedIRStaticCallableDominates(f, typedIRStaticCallablePosition{block: store.block, index: store.index}, typedIRStaticCallablePosition{block: point.block, index: point.index}) || header[id].id == nil {
			return false
		}
	}
	// Complete header and element use census. Index places may be mutated,
	// but only as actual scalar places, not as exposed addresses/views.
	indexPlaces := map[IRPlaceID]typedIRLocalRuneUse{}
	indexPoint := map[IRPlaceID]typedIRNoGrowthPoint{}
	usesOfHeader := map[IRValueID]int{}
	conversionRefs := 0
	cv := conversion.Results[0]
	for _, pl := range f.Places[1:] {
		if pl.Base == cv || pl.Index == cv {
			return false
		}
		if _, ok := header[pl.Index]; ok {
			return false
		}
		if _, ok := localPlaces[pl.Parent]; ok {
			return false
		}
		if use, ok := header[pl.Base]; ok {
			if use.index == nil || pl.ID == 0 || int(pl.ID) >= len(f.Places) || !reflect.DeepEqual(f.Places[pl.ID], pl) || pl.Kind != IRPlaceIndex || pl.Parent != 0 || pl.Symbol != 0 || len(pl.Field) != 0 || !typedIRProcessIdentical(typedIRMethodSiteType(p, pl.Type), runeType) || pl.Span != p.SpanNode(use.index) {
				return false
			}
			ix, ok := typedIRNoGrowthProducer(f, pl.Index)
			base := headerPoint[pl.Base]
			typ := source.Info.TypeOf(use.index.Index)
			if !ok || !typedIRProcessTypePresent(typ) || !typedIRProcessIdentical(types.Default(typ), types.Typ[types.Int]) || !typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, pl.Index), types.Typ[types.Int]) || ix.block != base.block || ix.index <= base.index || f.Values[pl.Index].Span != p.SpanNode(use.index.Index) && f.Values[pl.Index].Span != p.SpanNode(ast.Unparen(use.index.Index)) {
				return false
			}
			usesOfHeader[pl.Base]++
			indexPlaces[pl.ID] = use
			indexPoint[pl.ID] = ix
		}
	}
	for _, pl := range f.Places[1:] {
		if _, ok := indexPlaces[pl.Parent]; ok {
			return false
		}
	}
	elementSeen := map[IRPlaceID]bool{}
	writes := map[*ast.AssignStmt]map[int]typedIRLocalRuneWrite{}
	for _, block := range f.Blocks[1:] {
		for j, op := range block.Instrs {
			if op.Callee == cv {
				return false
			}
			if _, ok := header[op.Callee]; ok {
				return false
			}
			for _, c := range op.SelectCases {
				if c.Channel == cv || c.Send == cv {
					return false
				}
				if _, ok := header[c.Channel]; ok {
					return false
				}
				if _, ok := header[c.Send]; ok {
					return false
				}
			}
			for _, id := range op.Inputs {
				if id == cv {
					conversionRefs++
					if block.ID != store.block || j != store.index {
						return false
					}
				}
				use, ok := header[id]
				if !ok {
					continue
				}
				if use.call == nil || len(op.Inputs) != 1 || len(op.Results) != 1 || len(op.Places) != 0 || !typedIRNoGrowthPlainOp(op) || op.Constant != nil || op.Token != token.ILLEGAL || op.Span != p.SpanNode(use.call) {
					return false
				}
				point := headerPoint[id]
				if point.block != block.ID || point.index >= j {
					return false
				}
				if use.length {
					if op.Op != IRLen || !typedIRNoGrowthIRBuiltin(p, op, "len") || !typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, op.Results[0]), types.Typ[types.Int]) {
						return false
					}
				} else if op.Op != IRConvert || op.Symbol != 0 || !typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, op.Results[0]), types.Typ[types.String]) {
					return false
				}
				usesOfHeader[id]++
			}
			for _, pid := range op.Places {
				use, ok := indexPlaces[pid]
				if !ok {
					continue
				}
				if elementSeen[pid] || len(op.Places) != 1 || !typedIRNoGrowthPlainOp(op) || op.Symbol != 0 || op.Constant != nil || op.Token != token.ILLEGAL {
					return false
				}
				elementSeen[pid] = true
				ix := indexPoint[pid]
				if ix.block != block.ID || ix.index >= j {
					return false
				}
				if use.assign == nil {
					if op.Op != IRLoad || len(op.Inputs) != 0 || len(op.Results) != 1 || !typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, op.Results[0]), runeType) || op.Span != p.SpanNode(use.index) {
						return false
					}
				} else {
					a := use.assign
					if use.ordinal < 0 || use.ordinal >= len(a.Rhs) || op.Op != IRStore || len(op.Inputs) != 1 || len(op.Results) != 0 || op.Span != p.SpanNode(a) || !typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, op.Inputs[0]), runeType) {
						return false
					}
					rhs := a.Rhs[use.ordinal]
					arg := op.Inputs[0]
					v, ok := typedIRNoGrowthProducer(f, arg)
					tv := source.Info.TypeOf(rhs)
					if !ok || !typedIRProcessTypePresent(tv) || !typedIRProcessIdentical(types.Default(tv), runeType) || v.block != block.ID || v.index >= j || f.Values[arg].Span != p.SpanNode(rhs) && f.Values[arg].Span != p.SpanNode(ast.Unparen(rhs)) {
						return false
					}
					if writes[a] == nil {
						writes[a] = map[int]typedIRLocalRuneWrite{}
					}
					if _, ok := writes[a][use.ordinal]; ok {
						return false
					}
					pl := f.Places[pid]
					writes[a][use.ordinal] = typedIRLocalRuneWrite{use, pl, headerPoint[pl.Base], ix, v, typedIRNoGrowthPoint{block.ID, j, op}}
				}
			}
		}
		for _, input := range block.Term.Inputs {
			if input == cv {
				return false
			}
			if _, ok := header[input]; ok {
				return false
			}
		}
	}
	if conversionRefs != 1 || len(elementSeen) != len(indexPlaces) {
		return false
	}
	for id := range header {
		if usesOfHeader[id] != 1 {
			return false
		}
	}
	// Checked simultaneous assignment: all LHS indices precede ordered
	// RHS samples and all RHS samples precede the ordered scalar stores.
	for a, rows := range writes {
		if len(rows) != len(a.Lhs) || len(a.Rhs) != len(a.Lhs) {
			return false
		}
		first, ok := rows[0]
		if !ok {
			return false
		}
		last, ok := rows[len(a.Lhs)-1]
		if !ok {
			return false
		}
		prevRHS, prevStore := -1, -1
		for j := range a.Lhs {
			x, ok := rows[j]
			if !ok || x.use.index != a.Lhs[j] || x.header.block != first.store.block || x.index.block != first.store.block || x.rhs.block != first.store.block || x.store.block != first.store.block ||
				x.index.index >= first.rhs.index || x.rhs.index <= prevRHS || x.rhs.index >= first.store.index || x.store.index <= prevStore || last.rhs.index >= x.store.index {
				return false
			}
			prevRHS, prevStore = x.rhs.index, x.store.index
		}
	}
	return true
}
