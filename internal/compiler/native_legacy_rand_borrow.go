package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const legacyRandBorrowFeature = "direct borrowing of an existing seeded Rand for private Intn calls"

// This is a closed ordinary local Rust ABI, not the general Go *rand.Rand
// carrier. A formal is a reference to one already constructed owner.
type legacyRandBorrowFormal struct {
	pkg    *Package
	file   *ast.File
	fn     *types.Func
	formal *types.Var
	index  int
	calls  map[*ast.CallExpr]*ast.Ident
}

type legacyRandBorrowCall struct {
	formal *legacyRandBorrowFormal
	owner  *types.Var
	arg    *ast.Ident
}

func legacyRandBorrowType(t types.Type) *types.Named {
	ptr, _ := types.Unalias(t).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil {
		return nil
	}
	o := n.Obj()
	p := o.Pkg()
	if p == nil || p.Path() != goLegacyRandPath || o.Name() != "Rand" || p.Scope().Lookup("Rand") != o {
		return nil
	}
	return n
}

// Only the already implemented Intn operation is admitted on a borrowed
// formal. Do not use this role to extend the owning local method set.
func legacyRandBorrowIntn(p *Package, call *ast.CallExpr, formal *types.Var) *ast.Ident {
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	n := legacyRandBorrowType(formal.Type())
	if n == nil {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil || p.Info.Uses[id] != formal {
		return nil
	}
	selection := p.Info.Selections[sel]
	if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 ||
		!types.Identical(selection.Recv(), formal.Type()) {
		return nil
	}
	f, _ := selection.Obj().(*types.Func)
	if f == nil || f.Name() != "Intn" || f.Pkg() != n.Obj().Pkg() || p.Info.Uses[sel.Sel] != f {
		return nil
	}
	s, _ := f.Type().(*types.Signature)
	if s == nil || s.Recv() == nil || !types.Identical(s.Recv().Type(), formal.Type()) ||
		s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	return id
}

func legacyRandBorrowScalar(t types.Type) bool {
	b, _ := types.Unalias(t).(*types.Basic)
	return b != nil && b.Info()&(types.IsInteger|types.IsBoolean) != 0
}

func inspectLegacyRandBorrowFormal(p *Package, file *ast.File, d *ast.FuncDecl) *legacyRandBorrowFormal {
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	if fn == nil || fn.Exported() || fn.Name() == "init" || fn.Pkg() != p.Type ||
		p.Type.Scope().Lookup(fn.Name()) != fn || d.Body == nil {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 {
		return nil
	}
	q := &legacyRandBorrowFormal{pkg: p, file: file, fn: fn, calls: map[*ast.CallExpr]*ast.Ident{}}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if legacyRandBorrowType(v.Type()) == nil {
			if !legacyRandBorrowScalar(v.Type()) {
				return nil
			}
			continue
		}
		if q.formal != nil || v.Name() == "" || v.Name() == "_" {
			return nil
		}
		q.formal, q.index = v, i
	}
	if q.formal == nil {
		return nil
	}
	// This first borrowing ABI is a leaf: its only executable calls are
	// the canonical Intn operation and the exact ordinary builtins below.
	// No direct, indirect or mutual recursion (including through another
	// fresh owner), callback, closure, defer, or goroutine can cross it.
	allowed := map[*ast.Ident]bool{}
	for node := range ast.Preorder(d.Body) {
		switch n := node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return nil
		case *ast.RangeStmt:
			// Function-valued range implicitly invokes an iterator even
			// when the source expression contains no explicit CallExpr.
			t := p.Info.TypeOf(n.X)
			if t == nil {
				return nil
			}
			if _, callable := t.Underlying().(*types.Signature); callable {
				return nil
			}
		case *ast.CallExpr:
			if id := legacyRandBorrowIntn(p, n, q.formal); id != nil {
				q.calls[n], allowed[id] = id, true
				continue
			}
			if p.Info.Types[n.Fun].IsType() {
				continue
			}
			id, _ := ast.Unparen(n.Fun).(*ast.Ident)
			if id != nil {
				b, _ := p.Info.Uses[id].(*types.Builtin)
				if b != nil && types.Universe.Lookup(b.Name()) == b &&
					(b.Name() == "make" || b.Name() == "len" || b.Name() == "cap") {
					continue
				}
			}
			return nil
		}
	}
	for node := range ast.Preorder(d.Body) {
		if id, ok := node.(*ast.Ident); ok && p.Info.Uses[id] == q.formal && !allowed[id] {
			return nil
		}
	}
	if len(q.calls) == 0 {
		return nil
	}
	return q
}

// Argument siblings must be simple scalar values. A direct borrow of an
// already constructed owner introduces no other evaluation or state change.
func legacyRandBorrowSiblings(p *Package, file *ast.File, call *ast.CallExpr, index int, unstable map[*types.Var]bool) bool {
	for i, arg := range call.Args {
		if i == index {
			continue
		}
		x := ast.Unparen(arg)
		if p.Info.Types[x].Value != nil {
			continue
		}
		id, _ := x.(*ast.Ident)
		if id == nil {
			return false
		}
		v, _ := p.Info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
			v.Pos() < file.Pos() || v.Pos() >= file.End() || !legacyRandBorrowScalar(v.Type()) || unstable[v] {
			return false
		}
	}
	return true
}

// This census is intentionally a same-file ordinary selected-source cut.
// It reuses the current import authorization supplied by a real direct
// constructor in that file. No imported or Source-forwarded owner is moved.
func (c *Compiler) collectLegacyRandBorrowing() {
	if !c.standardLegacyRand || c.pkgs[goLegacyRandPath] != nil || c.rustLayout != nil || c.externalSource != nil {
		return
	}
	possible := map[*types.Func]*legacyRandBorrowFormal{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				d, _ := raw.(*ast.FuncDecl)
				if d != nil {
					if q := inspectLegacyRandBorrowFormal(p, file, d); q != nil {
						possible[q.fn] = q
					}
				}
			}
		}
	}
	if len(possible) == 0 {
		return
	}
	ownedUses := map[*ast.Ident]bool{}
	hasCalls, denied := map[*types.Func]bool{}, map[*types.Func]bool{}
	sites := map[*ast.CallExpr]legacyRandBorrowCall{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			blocked := map[*ast.CallExpr]bool{}
			unstable := map[*types.Var]bool{}
			for node := range ast.Preorder(file) {
				switch n := node.(type) {
				case *ast.UnaryExpr:
					if n.Op == token.AND {
						if id, ok := ast.Unparen(n.X).(*ast.Ident); ok {
							if v, ok := p.Info.Uses[id].(*types.Var); ok {
								unstable[v] = true
							}
						}
					}
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					for inner := range ast.Preorder(node) {
						if call, ok := inner.(*ast.CallExpr); ok {
							blocked[call] = true
						}
						if _, literal := node.(*ast.FuncLit); literal {
							if id, ok := inner.(*ast.Ident); ok {
								if v, ok := p.Info.Uses[id].(*types.Var); ok {
									unstable[v] = true
								}
							}
						}
					}
				}
			}
			for node := range ast.Preorder(file) {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					continue
				}
				name, _ := ast.Unparen(call.Fun).(*ast.Ident)
				if name == nil {
					continue
				}
				fn, _ := p.Info.Uses[name].(*types.Func)
				q := possible[fn]
				if q == nil || q.pkg != p || q.file != file || blocked[call] || call.Ellipsis.IsValid() ||
					len(call.Args) != fn.Type().(*types.Signature).Params().Len() {
					continue
				}
				arg, _ := ast.Unparen(call.Args[q.index]).(*ast.Ident)
				if arg == nil {
					continue
				}
				v, _ := p.Info.Uses[arg].(*types.Var)
				local := c.legacyRandLocals[v]
				if v == nil || local == nil || local.seed == nil || v.Pkg() != p.Type ||
					v.Pos() < file.Pos() || v.Pos() >= file.End() || unstable[v] ||
					!types.Identical(v.Type(), q.formal.Type()) || !legacyRandBorrowSiblings(p, file, call, q.index, unstable) {
					continue
				}
				sites[call] = legacyRandBorrowCall{formal: q, owner: v, arg: arg}
				ownedUses[name], hasCalls[fn] = true, true
			}
			for node := range ast.Preorder(file) {
				if id, ok := node.(*ast.Ident); ok {
					if fn, ok := p.Info.Uses[id].(*types.Func); ok && possible[fn] != nil && !ownedUses[id] {
						denied[fn] = true
					}
				}
			}
		}
	}
	for fn, q := range possible {
		if denied[fn] || !hasCalls[fn] {
			continue
		}
		if c.legacyRandBorrowFunctions == nil {
			c.legacyRandBorrowFunctions = map[*types.Func]*legacyRandBorrowFormal{}
			c.legacyRandBorrowFormals = map[*types.Var]*legacyRandBorrowFormal{}
			c.legacyRandBorrowCalls = map[*ast.CallExpr]legacyRandBorrowCall{}
		}
		c.legacyRandBorrowFunctions[fn], c.legacyRandBorrowFormals[q.formal] = q, q
	}
	for call, site := range sites {
		if c.legacyRandBorrowFunctions[site.formal.fn] == site.formal {
			c.legacyRandBorrowCalls[call] = site
		}
	}
}

func (e Emitter) emitLegacyRandBorrowArgument(call *ast.CallExpr, index int) string {
	site, ok := e.c.legacyRandBorrowCalls[call]
	if !ok || index != site.formal.index {
		return ""
	}
	q := site.formal
	fn, _ := directTypedOwnedFunction(e.p, call.Fun)
	if q.pkg != e.p || fn != q.fn || e.c.legacyRandBorrowFunctions[fn] != q ||
		index >= len(call.Args) || ast.Unparen(call.Args[index]) != site.arg ||
		e.p.Info.Uses[site.arg] != site.owner || e.c.legacyRandLocals[site.owner] == nil ||
		e.c.legacyRandLocals[site.owner].seed == nil || e.c.legacyRandReadOrder {
		e.reject(call, "different checked private seeded Rand borrow")
	}
	e.c.usedLegacyRandBorrow = true
	return "&" + e.object(site.owner, site.owner.Name())
}

func (e Emitter) emitLegacyRandBorrowFormal(fn *types.Func, v *types.Var, at ast.Node) string {
	q := e.c.legacyRandBorrowFunctions[fn]
	if q == nil || q.formal != v {
		return ""
	}
	if q.pkg != e.p || e.c.legacyRandBorrowFormals[v] != q ||
		legacyRandBorrowType(v.Type()) == nil || e.c.legacyRandReadOrder {
		e.reject(at, "different checked private seeded Rand formal")
	}
	return e.c.readableName(v, v.Name()) + ": &crate::go_legacy_rand::Seeded"
}
