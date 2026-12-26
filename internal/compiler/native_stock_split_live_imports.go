package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

func prepareNativeOriginalStringsSplitBindings(init *nativeOriginalStringsInit) (*nativeOriginalStringsBindings, error) {
	if init == nil || init.split == nil || init.original == nil || init.split.original != init.original ||
		init.kept[init.split.table] != init.split.source || len(init.kept) != len(init.split.text)+1 {
		return nil, fmt.Errorf("missing the actual ordered split table and its scalar inputs")
	}
	t := init.split
	src, p := t.original, t.original.pkg
	physical, err := readNativeOriginalStringsPhysicalImports(src)
	if err != nil {
		return nil, err
	}
	q := &nativeOriginalStringsBindings{split: t, splitInit: init, physical: physical, live: make(map[*ast.Ident]types.Object)}
	byName := make(map[*types.PkgName]bool)
	stockDot := false
	for _, imp := range src.file.Imports {
		b := physical[imp]
		if b == nil {
			continue
		}
		byName[b] = true
		if b.Imported() == src.stock {
			if stockDot || b.Name() != "." {
				return nil, externalMathError(imp, "original split requires the exact stock dot binding")
			}
			stockDot = true
		}
	}
	if !stockDot {
		return nil, externalMathError(src.root, "original split lost the actual strings import")
	}
	qual := func(n *ast.SelectorExpr, path string) *types.PkgName {
		id := nativeOriginalStringsIdent(n.X)
		b, _ := p.Info.Uses[id].(*types.PkgName)
		if !byName[b] || b.Imported().Path() != path || p.Info.Selections[n] != nil {
			return nil
		}
		q.live[id] = b
		return b
	}
	callee := func(n *ast.CallExpr) bool {
		fn := nativeSplitUnitCalled(p, n)
		if fn == nil {
			return false
		}
		switch x := ast.Unparen(n.Fun).(type) {
		case *ast.Ident:
			if fn.Pkg() != src.stock {
				return false
			}
			q.live[x] = fn
			return true
		case *ast.SelectorExpr:
			if b := qual(x, "slices"); b != nil && fn.Pkg() == b.Imported() {
				q.live[x.Sel] = fn
				return true
			}
		}
		return false
	}
	for n, call := range t.sites {
		if !callee(n) || call.seq != nil && !callee(call.seq) {
			return nil, externalMathError(n, "original split consumer lost its exact strings or slices binding")
		}
	}
	for n, f := range t.reports {
		x, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if x == nil || f == nil || p.Info.Uses[x.Sel] != f {
			return nil, externalMathError(n, "original split report lost the exact testing method")
		}
		q.live[x.Sel] = f
	}
	ptr, _ := ast.Unparen(src.root.Type.Params.List[0].Type).(*ast.StarExpr)
	if ptr == nil {
		return nil, externalMathError(src.root, "original split testing handle must be a pointer")
	}
	typ, _ := ast.Unparen(ptr.X).(*ast.SelectorExpr)
	if typ == nil {
		return nil, externalMathError(src.root, "original split requires actual *testing.T")
	}
	b := qual(typ, "testing")
	name, _ := p.Info.Uses[typ.Sel].(*types.TypeName)
	if b == nil || name == nil || b.Imported().Scope().Lookup("T") != name {
		return nil, externalMathError(typ, "original split lost its testing.T binding")
	}
	q.live[typ.Sel] = name

	// The authentic large n uses just the regular Go MaxInt constant. It
	// has no callable math role and is evaluated as part of the real row.
	pins := make(map[*types.PkgName]bool)
	for _, cell := range t.tableLit.Elts {
		row := cell.(*ast.CompositeLit)
		ast.Inspect(row.Elts[2], func(node ast.Node) bool {
			s, _ := node.(*ast.SelectorExpr)
			if s == nil {
				return true
			}
			v, _ := p.Info.Uses[s.Sel].(*types.Const)
			if v != nil && v.Val().Kind() == constant.Int {
				if k, ok := constant.Int64Val(v.Val()); ok && k == 1<<63-1 {
					if b := qual(s, "math"); b != nil && b.Imported().Scope().Lookup("MaxInt") == v {
						q.live[s.Sel], pins[b] = v, true
					}
				}
			}
			return false
		})
	}
	if len(pins) > 1 {
		return nil, externalMathError(t.source, "ambiguous split int limit binding")
	}
	roots := []ast.Node{src.root, t.source}
	for dep, spec := range t.text {
		if init.kept[dep] != spec {
			return nil, externalMathError(spec, "unretained selected split input snapshot")
		}
		roots = append(roots, spec)
	}
	for _, root := range roots {
		var missed *ast.Ident
		ast.Inspect(root, func(n ast.Node) bool {
			id, _ := n.(*ast.Ident)
			if id == nil || missed != nil {
				return missed == nil
			}
			obj := p.Info.Uses[id]
			if obj != nil && q.live[id] != obj {
				_, imported := obj.(*types.PkgName)
				if imported || obj.Pkg() != nil && obj.Pkg() != p.Type {
					missed = id
				}
			}
			return missed == nil
		})
		if missed != nil {
			return nil, externalMathError(missed, "unmapped original stock split external object")
		}
	}
	return q, nil
}

// The legacy literal-only collector must not reclassify this same exact
// retained table: its own plan checks all uses, initializer order and
// storage before commit. Other tables still use the ordinary collector.
func (q *nativeOriginalStringsBindings) ownsOriginalSplitTable(c *Compiler, p *Package, v *types.Var, s *ast.ValueSpec) bool {
	if q == nil || q.split == nil || q.splitInit == nil || c == nil || p == nil || p.Info == nil || v == nil || s == nil {
		return false
	}
	t, init := q.split, q.splitInit
	return t.original != nil && t.original.pkg == p && init.original == t.original &&
		init.split == t && t.provider != nil && t.provider.compiler == c &&
		v == t.table && s == t.source && init.kept[v] == s &&
		len(s.Names) == 1 && p.Info.Defs[s.Names[0]] == v && len(s.Values) == 1 &&
		t.tableLit == ast.Unparen(s.Values[0])
}

// Generic selectors of only the already checked original Split call
// graph have no retained function-value representation. Reconfirm exact
// physical identity, canonical generic instantiation and result/argument
// types; leave every other generic use to the normal collector.
func (q *nativeOriginalStringsBindings) originalSplitGenericSelector(c *Compiler, p *Package, fn *ast.FuncDecl, call *ast.CallExpr) *ast.Ident {
	if q == nil || q.split == nil || q.splitInit == nil || c == nil || p == nil || p.Info == nil || fn == nil || call == nil {
		return nil
	}
	t := q.split
	if t.original == nil || t.original.pkg != p || t.original.root != fn ||
		!q.ownsOriginalSplitTable(c, p, t.table, t.source) {
		return nil
	}
	site, ok := t.sites[call]
	if !ok {
		return nil
	}
	str := types.Typ[types.String]
	ss := types.NewSlice(str)
	var name string
	var args []types.Type
	switch site.target {
	case "collect":
		name, args = "Collect", []types.Type{str}
		if site.seq == nil || len(call.Args) != 1 || ast.Unparen(call.Args[0]) != site.seq {
			return nil
		}
	case "equal":
		name, args = "Equal", []types.Type{ss, str}
	default:
		return nil
	}
	id := c.exactImportedGenericArity(p, call, "slices", name, site.arity)
	canonical := nativeSplitUnitCalled(p, call)
	if id == nil || canonical == nil || q.live[id] != canonical || canonical.Pkg().Path() != "slices" {
		return nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != len(args) || !types.Identical(inst.Type, p.Info.TypeOf(call.Fun)) {
		return nil
	}
	for i, want := range args {
		if !types.Identical(inst.TypeArgs.At(i), want) {
			return nil
		}
	}
	return id
}

// Copy the actual checked immutable Split table header only at its sole
// original range, using the same TLS storage as its completed initializer.
// Other global expressions still pass the ordinary read-only operation
// guard; no generic table value/address/escape is admitted.
func (q *nativeOriginalStringsBindings) originalSplitRangeRead(e Emitter, n *ast.RangeStmt) string {
	if q == nil || q.split == nil || n == nil || !e.test || e.example || e.genericName != "" ||
		e.c == nil || e.p == nil || e.c.stockExternalStrings != q {
		return ""
	}
	t := q.split
	if t.rangeUse != n || n.Tok != token.DEFINE ||
		!q.ownsOriginalSplitTable(e.c, e.p, t.table, t.source) ||
		e.globalVar(n.X) != t.table || !types.Identical(e.p.Info.TypeOf(n.X), t.table.Type()) {
		return ""
	}
	return e.globalRead(t.table)
}

func (q *nativeStockSplitUnit) globalDecl(e Emitter, init *nativeOriginalStringsInit, v *types.Var, s *ast.ValueSpec) (string, string) {
	if q == nil || init == nil || init.split != q || q.original.pkg != e.p ||
		q.provider.compiler != e.c || !e.test || e.example ||
		v == nil || s == nil || init.kept[v] != s || len(s.Values) != 1 {
		return "", ""
	}
	leaf := "_g_stock_external_split_" + name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n",
		leaf, e.valueType(v.Type(), s), e.eval(s.Values[0], v.Type())), leaf + " as " + name(v.Name())
}

func (q *nativeStockSplitUnit) testPrelude(e Emitter, init *nativeOriginalStringsInit, f *types.Func) string {
	if q == nil || init == nil || init.split != q || q.original.pkg != e.p ||
		q.provider.compiler != e.c || !e.test || e.example ||
		e.p.Info.Defs[q.original.root.Name] != f {
		return ""
	}
	var out strings.Builder
	for _, row := range init.order {
		if row.keep {
			fmt.Fprintf(&out, "%s.with(|_| ());\n", e.object(row.value, row.value.Name()))
		}
	}
	return out.String()
}
