package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Prepare the source-to-runtime bindings for the disjoint trim-shaped
// original unit. No permission for a dynamic string method or a new
// external qualifier comes from the selected test name.
func prepareNativeOriginalStringsTrimBindings(init *nativeOriginalStringsInit) (*nativeOriginalStringsBindings, error) {
	if init == nil || init.trim == nil || init.original == nil || init.trim.original != init.original ||
		init.kept[init.trim.table] == nil || len(init.kept) != 1 {
		return nil, fmt.Errorf("missing the same original trim startup table")
	}
	t := init.trim
	src, p := init.original, init.original.pkg
	if src.root == nil || p == nil || p.Info == nil {
		return nil, fmt.Errorf("missing original typed trim root")
	}
	physical, err := readNativeOriginalStringsPhysicalImports(src)
	if err != nil {
		return nil, err
	}
	q := &nativeOriginalStringsBindings{trim: t, trimInit: init, physical: physical,
		live: make(map[*ast.Ident]types.Object)}
	stockDot := false
	for _, imp := range src.file.Imports {
		b := physical[imp]
		if b != nil && b.Imported() == src.stock {
			if stockDot || b.Name() != "." {
				return nil, externalMathError(imp, "original trim function items require their exact physical dot binding")
			}
			stockDot = true
		}
	}
	if !stockDot {
		return nil, externalMathError(src.root, "lost the actual physical original trim package binding")
	}
	for a, fn := range t.assign {
		id := nativeOriginalStringsIdent(a.Rhs[0])
		if id == nil || fn == nil || p.Info.Uses[id] != fn || fn.Pkg() != src.stock {
			return nil, externalMathError(a, "original trim slot lost its physical typed provider")
		}
		q.live[id] = fn
	}
	for n, f := range t.reports {
		x, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if x == nil || f == nil || p.Info.Uses[x.Sel] != f {
			return nil, externalMathError(n, "original trim report lost its testing method")
		}
		q.live[x.Sel] = f
	}
	if src.root.Type.Params == nil || len(src.root.Type.Params.List) != 1 {
		return nil, externalMathError(src.root, "original selected trim testing handle is missing")
	}
	ptr, _ := ast.Unparen(src.root.Type.Params.List[0].Type).(*ast.StarExpr)
	if ptr == nil {
		return nil, externalMathError(src.root, "original selected trim requires *testing.T")
	}
	sel, _ := ast.Unparen(ptr.X).(*ast.SelectorExpr)
	if sel == nil {
		return nil, externalMathError(ptr, "no real testing.T qualification")
	}
	id := nativeOriginalStringsIdent(sel.X)
	b, _ := p.Info.Uses[id].(*types.PkgName)
	f, _ := p.Info.Uses[sel.Sel].(*types.TypeName)
	if b == nil || b.Imported().Path() != "testing" || f == nil || f != b.Imported().Scope().Lookup("T") {
		return nil, externalMathError(sel, "unproved original stock testing package")
	}
	q.live[id], q.live[sel.Sel] = b, f
	for _, liveRoot := range []ast.Node{src.root, init.kept[t.table]} {
		var missed *ast.Ident
		ast.Inspect(liveRoot, func(n ast.Node) bool {
			if missed != nil {
				return false
			}
			id, _ := n.(*ast.Ident)
			if id != nil {
				obj := p.Info.Uses[id]
				if obj != nil && q.live[id] != obj {
					_, imported := obj.(*types.PkgName)
					if imported || obj.Pkg() != nil && obj.Pkg() != p.Type {
						missed = id
					}
				}
			}
			return missed == nil
		})
		if missed != nil {
			return nil, externalMathError(missed, "original trim root refers to another unmapped external object")
		}
	}
	return q, nil
}
