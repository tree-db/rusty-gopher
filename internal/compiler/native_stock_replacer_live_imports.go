package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strconv"
)

// Keep original physical imports and the smaller live codegen frontier
// separate. Loading an archive or proving its local TEST variables inert
// does not grant arbitrary stock package initialization or operations.
type nativeOriginalStringsBindings struct {
	effects  *nativeOriginalStringsEffects
	trim     *nativeStockTrimUnit
	trimInit *nativeOriginalStringsInit
	split    *nativeStockSplitUnit
	splitInit *nativeOriginalStringsInit
	physical map[*ast.ImportSpec]*types.PkgName
	live     map[*ast.Ident]types.Object
	repeats  map[*ast.CallExpr]*types.Func
}

func prepareNativeOriginalStringsBindings(effects *nativeOriginalStringsEffects, spread *nativeReplacerSpreadPlan) (*nativeOriginalStringsBindings, error) {
	if effects == nil || effects.init == nil || effects.init.original == nil || effects.init.values == nil ||
		spread == nil || effects.init.values.binding != spread.binding || spread.binding == nil ||
		effects.init.values.lengths == nil {
		return nil, fmt.Errorf("requires same original strings terminal, startup and spread owners")
	}
	src := effects.init.original
	p, root := src.pkg, src.root
	if p == nil || p.Type == nil || p.Info == nil || root == nil || src.stock != spread.binding.Imported() {
		return nil, fmt.Errorf("missing exact original strings archive and typed root")
	}
	physical, err := readNativeOriginalStringsPhysicalImports(src)
	if err != nil {
		return nil, err
	}
	q := &nativeOriginalStringsBindings{effects: effects, physical: physical,
		live: make(map[*ast.Ident]types.Object), repeats: make(map[*ast.CallExpr]*types.Func)}
	var stringsImport *ast.ImportSpec
	for _, file := range p.Files {
		for _, im := range file.Imports {
			if physical[im] == spread.binding {
				if file != src.file || stringsImport != nil {
					return nil, externalMathError(im, "ambiguous live stock strings qualification")
				}
				stringsImport = im
			}
		}
	}
	if stringsImport == nil {
		return nil, fmt.Errorf("cannot locate the exact live strings import")
	}
	mark := func(x ast.Expr, obj types.Object) bool {
		if obj == nil {
			return false
		}
		switch n := ast.Unparen(x).(type) {
		case *ast.Ident:
			if p.Info.Uses[n] == obj {
				q.live[n] = obj
				return true
			}
		case *ast.SelectorExpr:
			if p.Info.Uses[n.Sel] != obj {
				return false
			}
			q.live[n.Sel] = obj
			if id := nativeOriginalStringsIdent(n.X); id != nil {
				if b, _ := p.Info.Uses[id].(*types.PkgName); b != nil {
					if obj.Pkg() != b.Imported() || p.Info.Selections[n] != nil {
						return false
					}
					q.live[id] = b
				}
			}
			return true
		}
		return false
	}
	pp, _ := effects.handle.Type().(*types.Pointer)
	if pp == nil || root.Type.Params == nil || len(root.Type.Params.List) != 1 {
		return nil, externalMathError(root, "missing typed *testing.T qualification")
	}
	named, _ := types.Unalias(pp.Elem()).(*types.Named)
	astp, _ := ast.Unparen(root.Type.Params.List[0].Type).(*ast.StarExpr)
	if named == nil || astp == nil || !mark(astp.X, named.Obj()) {
		return nil, externalMathError(root, "missing typed *testing.T qualification")
	}
	ds := effects.init.values.table.rangeUse.Body.List[1].(*ast.DeclStmt)
	g := ds.Decl.(*ast.GenDecl)
	spec := g.Specs[0].(*ast.ValueSpec)
	buf, _ := types.Unalias(effects.writer.buffer.Type()).(*types.Named)
	if buf == nil || spec.Type == nil || !mark(spec.Type, buf.Obj()) {
		return nil, externalMathError(spec, "missing typed bytes.Buffer qualification")
	}
	tickets := effects.init.values
	var localType *ast.TypeSpec
	for _, st := range root.Body.List {
		decl, _ := st.(*ast.DeclStmt)
		if decl == nil {
			continue
		}
		group, _ := decl.Decl.(*ast.GenDecl)
		if group == nil {
			continue
		}
		for _, raw := range group.Specs {
			n, _ := raw.(*ast.TypeSpec)
			if n != nil && p.Info.Defs[n.Name] == tickets.table.record.Obj() {
				localType = n
			}
		}
	}
	if localType == nil {
		return nil, externalMathError(root, "missing same lexical Replacer row definition")
	}
	layout, _ := ast.Unparen(localType.Type).(*ast.StructType)
	replacer, _ := src.stock.Scope().Lookup("Replacer").(*types.TypeName)
	if layout == nil || layout.Fields == nil || len(layout.Fields.List) == 0 || replacer == nil {
		return nil, externalMathError(localType, "missing same typed Replacer row owner")
	}
	ptr, _ := ast.Unparen(layout.Fields.List[0].Type).(*ast.StarExpr)
	if ptr == nil || !types.Identical(p.Info.TypeOf(ptr), types.NewPointer(replacer.Type())) || !mark(ptr.X, replacer) {
		return nil, externalMathError(localType, "missing actual *strings.Replacer row qualification")
	}
	for n, item := range tickets.constructs {
		if item == nil || item.call != n || spread.stockCall(p, n, "NewReplacer") != item.fn || !mark(n.Fun, item.fn) {
			return nil, externalMathError(n, "lost exact original Replacer constructor qualification")
		}
	}
	for n, fn := range effects.report {
		if !mark(n.Fun, fn) {
			return nil, externalMathError(n, "lost exact original testing.Errorf qualification")
		}
	}
	selectedMethod := func(call *ast.CallExpr) (*ast.SelectorExpr, *types.Func) {
		if call == nil {
			return nil, nil
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel := p.Info.Selections[s]; sel != nil && sel.Kind() == types.MethodVal {
			f, _ := sel.Obj().(*types.Func)
			return s, f
		}
		return nil, nil
	}
	field, rfn := selectedMethod(tickets.table.replace)
	back, bfn := selectedMethod(effects.writer.readback)
	if rfn == nil || bfn == nil || !mark(field, rfn) || !mark(back, bfn) ||
		!mark(effects.writer.call.Fun, effects.writer.method) {
		return nil, externalMathError(root, "lost exact native Writer or Replacer receiver qualification")
	}
	var refused *ast.CallExpr
	ast.Inspect(root, func(n ast.Node) bool {
		if refused != nil {
			return false
		}
		call, _ := n.(*ast.CallExpr)
		if call == nil {
			return true
		}
		f := spread.stockCall(p, call, "Repeat")
		if f == nil {
			return true
		}
		_, inRows := tickets.lengths.bytes(p, call, 12)
		if (!inRows && spread.repeats[call] != f) || !mark(call.Fun, f) {
			refused = call
			return false
		}
		q.repeats[call] = f
		return true
	})
	if refused != nil {
		return nil, externalMathError(refused, "unowned stock Repeat call in original selected strings unit")
	}
	liveNodes := []ast.Node{root}
	for _, row := range effects.init.order {
		if row.keep {
			liveNodes = append(liveNodes, row.spec)
		}
	}
	for _, n := range liveNodes {
		var missed *ast.Ident
		ast.Inspect(n, func(n ast.Node) bool {
			if missed != nil {
				return false
			}
			id, _ := n.(*ast.Ident)
			if id != nil {
				obj := p.Info.Uses[id]
				if obj != nil && q.live[id] != obj {
					_, isImport := obj.(*types.PkgName)
					if isImport || obj.Pkg() != nil && obj.Pkg() != p.Type {
						missed = id
					}
				}
			}
			return missed == nil
		})
		if missed != nil {
			return nil, externalMathError(missed, "original selected strings use has no typed native binding")
		}
	}
	return q, nil
}

func readNativeOriginalStringsPhysicalImports(src *nativeStockStringsOriginal) (map[*ast.ImportSpec]*types.PkgName, error) {
	if src == nil || src.pkg == nil || src.pkg.Info == nil || src.pkg.Type == nil || src.stock == nil {
		return nil, fmt.Errorf("requires the authentic original strings physical package")
	}
	p := src.pkg
	ledger := make(map[*ast.ImportSpec]*types.PkgName)
	for _, file := range p.Files {
		seen := map[*types.Package]bool{}
		for _, im := range file.Imports {
			b := checkedInitImport(p, im)
			path, err := strconv.Unquote(im.Path.Value)
			if b == nil || b.Imported() == nil || b.Pkg() != p.Type || b.Name() == "_" || err != nil ||
				path != b.Imported().Path() || seen[b.Imported()] ||
				b.Name() == "." && b.Imported() != src.stock {
				return nil, externalMathError(im, "unproved original external strings physical import")
			}
			ledger[im], seen[b.Imported()] = b, true
		}
	}
	return ledger, nil
}

func (q *nativeOriginalStringsBindings) renderRepeat(e Emitter, n *ast.CallExpr) string {
	if q == nil || q.effects == nil || q.effects.init == nil || !q.effects.init.values.ordinaryTestEmitter(e) {
		return ""
	}
	f := q.repeats[n]
	if f == nil || f.Pkg() != q.effects.init.original.stock || n.Ellipsis.IsValid() {
		return ""
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || len(n.Args) != 2 {
		e.reject(n, "checked stock Repeat lost its original typed arguments")
	}
	e.c.usesStringRepeat = true
	return "crate::go_string::repeat(" + e.readerCallArgs(n, sig) + ")"
}
