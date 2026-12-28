package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
)

// An ordinary archived source file may provisionally select the builtin
// unsafe package only for two immediate projections into one equality.
// Nothing is erased or trusted until the complete actual checked owner
// accounts for every use. The original AST and archive bytes stay intact.
type typedIRArchivedPointerProjection struct {
	expr      *ast.BinaryExpr
	call      *ast.CallExpr
	sel       *ast.SelectorExpr
	qualifier *ast.Ident
	value     *ast.Ident
}

type typedIRArchivedPointerFile struct {
	owner       *Package
	file        *ast.File
	importSpec  *ast.ImportSpec
	site        string
	projections []typedIRArchivedPointerProjection
}

type typedIRArchivedPointerSite struct {
	file, owner, pointerType string
	start, end               int
	op                       token.Token
}

type typedIRArchivedPointerIdentity struct {
	sites  []typedIRArchivedPointerSite
	owners map[*Package]*types.Package
	pairs  map[*ast.BinaryExpr]typedIRArchivedPointerOperands
}

type typedIRArchivedPointerOperands struct {
	owner        *Package
	importObject *types.PkgName
	a, b         typedIRArchivedPointerProjection
	x, y         *types.Var
	op           token.Token
}

// Match original checked AST and objects, not current text or a freshly
// reconstructed expression with the same type. Exactly these two
// conversions may disappear when ordinary pointer identity is emitted.
func (v typedIRArchivedPointerProjection) matches(info *types.Info, imported *types.PkgName, canonical types.Object) bool {
	return v.call != nil && v.sel != nil && v.qualifier != nil && v.value != nil &&
		len(v.call.Args) == 1 && !v.call.Ellipsis.IsValid() &&
		ast.Unparen(v.call.Fun) == v.sel && v.sel.X == v.qualifier &&
		ast.Unparen(v.call.Args[0]) == v.value &&
		info.Uses[v.qualifier] == imported && info.Uses[v.sel.Sel] == canonical &&
		info.Selections[v.sel] == nil && info.Types[v.sel].IsType() &&
		types.Identical(info.TypeOf(v.call), types.Typ[types.UnsafePointer])
}

func typedIRArchivedPointerBoolean(t types.Type) bool {
	return types.Identical(t, types.Typ[types.Bool]) || types.Identical(t, types.Typ[types.UntypedBool])
}

func (s *typedIRArchivedPointerIdentity) operands(owner *Package, expr *ast.BinaryExpr) (*ast.Ident, *ast.Ident, bool, error) {
	if s == nil {
		return nil, nil, false, nil
	}
	q, ok := s.pairs[expr]
	if !ok {
		return nil, nil, false, nil
	}
	if owner == nil || q.owner != owner || owner.Type == nil || s.owners[owner] != owner.Type || owner.Info == nil ||
		q.importObject == nil || q.importObject.Pkg() != owner.Type || q.importObject.Imported() != types.Unsafe ||
		q.op != expr.Op || q.op != token.EQL && q.op != token.NEQ ||
		q.a.expr != expr || q.b.expr != expr || ast.Unparen(expr.X) != q.a.call || ast.Unparen(expr.Y) != q.b.call ||
		!typedIRArchivedPointerBoolean(owner.Info.TypeOf(expr)) {
		return nil, nil, true, fmt.Errorf("different actual checked archived pointer comparison")
	}
	info := owner.Info
	canonical := types.Unsafe.Scope().Lookup("Pointer")
	if !q.a.matches(info, q.importObject, canonical) || !q.b.matches(info, q.importObject, canonical) ||
		q.x == nil || q.y == nil || info.Uses[q.a.value] != q.x || info.Uses[q.b.value] != q.y ||
		!types.Identical(info.TypeOf(q.a.value), q.x.Type()) || !types.Identical(info.TypeOf(q.b.value), q.y.Type()) ||
		!types.Identical(q.x.Type(), q.y.Type()) || !typedIRArchivedPointerPointee(owner.Type, q.x.Type()) {
		return nil, nil, true, fmt.Errorf("different actual checked archived pointer comparison operands")
	}
	return q.a.value, q.b.value, true, nil
}

func typedIRProvisionalArchivedPointerFile(owner *Package, f *ast.File, imp *ast.ImportSpec, site string) (typedIRArchivedPointerFile, bool) {
	q := typedIRArchivedPointerFile{owner: owner, file: f, importSpec: imp, site: site}
	name := "unsafe"
	if imp.Name != nil {
		name = imp.Name.Name
	}
	if name == "_" || name == "." {
		return q, false
	}
	one := func(expr *ast.BinaryExpr, n ast.Expr) (typedIRArchivedPointerProjection, bool) {
		call, ok := ast.Unparen(n).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return typedIRArchivedPointerProjection{}, false
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Pointer" {
			return typedIRArchivedPointerProjection{}, false
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != name {
			return typedIRArchivedPointerProjection{}, false
		}
		value, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
		if !ok {
			return typedIRArchivedPointerProjection{}, false
		}
		return typedIRArchivedPointerProjection{expr: expr, call: call, sel: sel, qualifier: id, value: value}, true
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if len(q.projections) > 64 {
			return false
		}
		e, ok := n.(*ast.BinaryExpr)
		if !ok || e.Op != token.EQL && e.Op != token.NEQ {
			return true
		}
		a, ok := one(e, e.X)
		b, ok2 := one(e, e.Y)
		if ok && ok2 {
			q.projections = append(q.projections, a, b)
		}
		return len(q.projections) <= 64
	})
	// A small finite checked plan; an incomplete or empty candidate can
	// never admit an import. In particular this does not select terminal.
	return q, len(q.projections) > 0 && len(q.projections) <= 64
}

func typedIRBindArchivedPointerIdentity(root string, fs *token.FileSet, files []typedIRArchivedPointerFile) (*typedIRArchivedPointerIdentity, error) {
	if len(files) == 0 {
		return nil, nil
	}
	out := &typedIRArchivedPointerIdentity{owners: map[*Package]*types.Package{}, pairs: map[*ast.BinaryExpr]typedIRArchivedPointerOperands{}}
	canonical := types.Unsafe.Scope().Lookup("Pointer")
	seen := map[*ast.File]bool{}
	checkedUses := map[*types.Info]map[*ast.Ident]types.Object{}
	var owners []*Package
	for _, f := range files {
		fail := func(reason string) (*typedIRArchivedPointerIdentity, error) {
			return nil, fmt.Errorf("unproved selected source import: %s: %s", f.site, reason)
		}
		p := f.owner
		if p == nil || p.Type == nil || p.Info == nil || p.State != 2 || p.Module == nil || p.Module.Main ||
			seen[f.file] || len(f.projections) == 0 || len(f.projections)%2 != 0 {
			return fail("different checked archived pointer source owner")
		}
		seen[f.file] = true
		if checkedUses[p.Info] == nil {
			checkedUses[p.Info] = map[*ast.Ident]types.Object{}
			owners = append(owners, p)
		}
		uses := checkedUses[p.Info]
		info := p.Info
		var imported types.Object = info.Implicits[f.importSpec]
		if f.importSpec.Name != nil {
			imported = info.Defs[f.importSpec.Name]
		}
		imp, ok := imported.(*types.PkgName)
		want, err := strconv.Unquote(f.importSpec.Path.Value)
		if !ok || imp.Imported() != types.Unsafe || imp.Pkg() != p.Type || err != nil || want != "unsafe" {
			return fail("different actual canonical unsafe import")
		}
		for j := 0; j < len(f.projections); j += 2 {
			a, b := f.projections[j], f.projections[j+1]
			comparison := info.TypeOf(a.expr)
			if a.expr != b.expr || a.call == b.call ||
				!typedIRArchivedPointerBoolean(comparison) {
				return fail("different checked pointer comparison result")
			}
			for _, v := range []typedIRArchivedPointerProjection{a, b} {
				if !v.matches(info, imp, canonical) || uses[v.qualifier] != nil || uses[v.sel.Sel] != nil {
					return fail("unproved canonical immediate pointer projection")
				}
				uses[v.qualifier], uses[v.sel.Sel] = imp, canonical
			}
			x, _ := info.Uses[a.value].(*types.Var)
			y, _ := info.Uses[b.value].(*types.Var)
			if x == nil || y == nil || !types.Identical(info.TypeOf(a.value), x.Type()) ||
				!types.Identical(info.TypeOf(b.value), y.Type()) || !types.Identical(x.Type(), y.Type()) ||
				!typedIRArchivedPointerPointee(p.Type, x.Type()) {
				return fail("pointer operands require identical ordinary pointers to a local named integer")
			}
			if _, ok := out.pairs[a.expr]; ok {
				return fail("duplicate actual pointer comparison")
			}
			tf := fs.File(a.expr.Pos())
			if tf == nil || fs.File(a.expr.End()) != tf || fs.File(f.file.Pos()) != tf {
				return fail("different actual pointer source span")
			}
			out.sites = append(out.sites, typedIRArchivedPointerSite{f.site, p.Type.Path(), types.TypeString(x.Type(), (*types.Package).Path), tf.Offset(a.expr.Pos()), tf.Offset(a.expr.End()), a.expr.Op})
			out.pairs[a.expr] = typedIRArchivedPointerOperands{owner: p, importObject: imp, a: a, b: b, x: x, y: y, op: a.expr.Op}
		}
		out.owners[p] = p.Type
	}
	// Reject *all* other uses, including unused bodies, unsafe.Pointer
	// type positions, other members, and aliases hidden in another file.
	// Visit source order; no map iteration can select a diagnostic.
	for _, owner := range owners {
		uses := checkedUses[owner.Info]
		for _, file := range owner.Files {
			var bad *ast.Ident
			ast.Inspect(file, func(n ast.Node) bool {
				if bad != nil {
					return false
				}
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				obj := owner.Info.Uses[id]
				name, _ := obj.(*types.PkgName)
				if obj != nil && (obj.Pkg() == types.Unsafe || name != nil && name.Imported() == types.Unsafe || types.Unsafe.Scope().Lookup(obj.Name()) == obj) && uses[id] != obj {
					bad = id
				}
				return bad == nil
			})
			if bad != nil {
				pos := fs.PositionFor(bad.Pos(), false)
				rel, err := filepath.Rel(root, pos.Filename)
				if err != nil || !in(root, pos.Filename) {
					return nil, fmt.Errorf("different checked archived pointer origin")
				}
				return nil, fmt.Errorf("unproved selected source import: %s: other checked unsafe use at byte %d", filepath.ToSlash(rel), pos.Offset)
			}
		}
	}
	return out, nil
}

func typedIRArchivedPointerPointee(owner *types.Package, t types.Type) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || named.Obj().Pkg() != owner || named.TypeParams().Len() != 0 {
		return false
	}
	basic, ok := named.Underlying().(*types.Basic)
	return ok && basic.Kind() != types.Uintptr && basic.Info()&types.IsInteger != 0
}

func (s *typedIROrdinaryArchivedSource) archivedPointerIdentity() *typedIRArchivedPointerIdentity {
	if s == nil || s.graph == nil || s.graph.ownedSource != nil || s.graph.resourceForeign != nil {
		return nil
	}
	return s.graph.pointerIdentity
}

func (s *typedIROrdinaryArchivedSource) ownsArchivedPointerImport(owner *Package, dep *types.Package) bool {
	identity := s.archivedPointerIdentity()
	return identity != nil && owner != nil && owner.Type != nil && dep == types.Unsafe && identity.owners[owner] == owner.Type
}

func (s *typedIRArchivedPointerIdentity) sourceSites() []typedIRArchivedPointerSite {
	if s == nil {
		return nil
	}
	return s.sites
}
