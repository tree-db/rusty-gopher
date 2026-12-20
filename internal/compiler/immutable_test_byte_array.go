package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Recognize a whole view of a small unnamed local-package [N]byte slot.
// No pointer, field, computed owner or unchecked bound enters this path.
func (e Emitter) wholeFixtureArray(x ast.Expr) (*ast.SliceExpr, *types.Var) {
	s, ok := ast.Unparen(x).(*ast.SliceExpr)
	if !ok || s.Slice3 || s.Low != nil || s.High != nil || s.Max != nil || !exactFixtureBytes(e.p.Info.TypeOf(s)) {
		return nil, nil
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v := e.globalVar(id)
	if v == nil || v.Pkg() != e.p.Type || v.Exported() {
		return nil, nil
	}
	a, ok := v.Type().(*types.Array)
	if !ok || a.Len() <= 0 || a.Len() > 64 || !types.Identical(a.Elem(), types.Typ[types.Byte]) {
		return nil, nil
	}
	return s, v
}

// In the entire retained typed package the static can only be used as an
// array length, a read-only predicate operand, append's read source, or at
// this precise validated local fixture field. Therefore no write or address
// comparison can distinguish the checked local snapshot from a Go alias.
// Other whole views being considered do not become eligible by association.
func (e Emitter) immutableFixtureArray(v *types.Var, target *ast.SliceExpr) bool {
	found := false
	for _, f := range e.p.Files {
		for _, imp := range f.Imports {
			if selectedTestImport(imp) == "unsafe" {
				return false
			}
		}
		parents := mixedFixtureParents(f)
		valid, declares := true, false
		ast.Inspect(f, func(n ast.Node) bool {
			if !valid {
				return false
			}
			if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Names) == 1 && e.p.Info.Defs[spec.Names[0]] == v {
				if len(spec.Values) != 1 || found {
					valid = false
					return false
				}
				a, ok := ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
				if !ok || !types.Identical(e.p.Info.TypeOf(a), v.Type()) {
					valid = false
					return false
				}
				for _, el := range a.Elts {
					x := e.p.Info.Types[el].Value
					if x == nil || x.Kind() != constant.Int {
						valid = false
						return false
					}
				}
				found, declares = true, true
			}
			id, ok := n.(*ast.Ident)
			if !ok || e.p.Info.Uses[id] != v {
				return true
			}
			x := outerRuneRowExpr(id, parents)
			switch at := parents[x].(type) {
			case *ast.CallExpr:
				valid = !at.Ellipsis.IsValid() && len(at.Args) == 1 && at.Args[0] == x &&
					(fixtureBuiltin(e.p, at, "len") || fixtureBuiltin(e.p, at, "cap"))
			case *ast.SliceExpr:
				s, owner := e.wholeFixtureArray(at)
				if owner != v || at.X != x {
					valid = false
					return false
				}
				if s == target {
					return true
				}
				view := outerRuneRowExpr(s, parents)
				call, ok := parents[view].(*ast.CallExpr)
				valid = ok && (pinnedBytePredicate(e.c, e.p, view, call) ||
					(target == nil && !call.Ellipsis.IsValid() && len(call.Args) == 2 && call.Args[1] == view &&
						fixtureBuiltin(e.p, call, "copy") && exactFixtureBytes(e.p.Info.TypeOf(call.Args[0]))) ||
					(call.Ellipsis.IsValid() && len(call.Args) == 2 && call.Args[1] == view &&
						fixtureBuiltin(e.p, call, "append") && exactFixtureBytes(e.p.Info.TypeOf(call))))
			default:
				valid = false
			}
			return valid
		})
		if declares {
			walkLeafLocalBindings(e.p, f, func(local *types.Var) {
				if local.Name() == v.Name() {
					valid = false
				}
			})
		}
		if !valid {
			return false
		}
	}
	return found
}

func (e Emitter) mixedFixtureLiteralViews(lit *ast.CompositeLit, row *types.Struct, bytesField *types.Var) map[*ast.SliceExpr]bool {
	info := e.p.Info
	out := make(map[*ast.SliceExpr]bool)
	for _, element := range lit.Elts {
		a, ok := ast.Unparen(element).(*ast.CompositeLit)
		if !ok || info.TypeOf(a) != row || len(a.Elts) != row.NumFields() {
			return nil
		}
		for _, elem := range a.Elts {
			item, keyed := elem.(*ast.KeyValueExpr)
			if !keyed {
				return nil
			}
			id, ok := item.Key.(*ast.Ident)
			if !ok {
				return nil
			}
			field, _ := info.Uses[id].(*types.Var)
			if field == nil {
				return nil
			}
			if goError(field.Type()) && !e.nilLiteral(item.Value) {
				x := e.globalVar(item.Value)
				if x == nil || x.Pkg() != e.p.Type || !goError(x.Type()) || !e.fixtureErrorSingleton(x) {
					return nil
				}
			} else if field == bytesField {
				if v, owner := e.wholeFixtureArray(item.Value); owner != nil {
					if !e.immutableFixtureArray(owner, v) {
						return nil
					}
					out[v] = true
				}
			}
		}
	}
	return out
}

func (e Emitter) immutableFixtureSnapshot(s *ast.SliceExpr) string {
	_, v := e.wholeFixtureArray(s)
	e.c.usesSlice = true
	// Slice::literal retains exact logical length and capacity, including
	// raw zero/non-UTF-8 bytes. The proof excludes observable identity.
	return "crate::go_slice::Slice::literal((" + e.globalRead(v) + ").to_vec())"
}

// provedReadonlyArrayView allows a snapshot only if every use of the private
// package array in the typed package is read-only. In particular the builtin
// copy destination, mutation via an alias, and escaping a view invalidate it.
func (e Emitter) provedReadonlyArrayView(s *ast.SliceExpr) bool {
	_, v := e.wholeFixtureArray(s)
	if v == nil {
		return false
	}
	if ok, seen := e.c.readonlyPackageBytes[v]; seen {
		return ok
	}
	if e.c.readonlyPackageBytes == nil {
		e.c.readonlyPackageBytes = make(map[*types.Var]bool)
	}
	// No exempt target: every use, including this one, must be proved.
	ok := e.immutableFixtureArray(v, nil)
	e.c.readonlyPackageBytes[v] = ok
	return ok
}
