package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A pinned testdir command has no external callers. An exported template can
// therefore share the private-record specialization path without inventing a
// public Rust generic ABI. Keep this boundary smaller than checkPlainRecord.
func (c *Compiler) closedScalarBox(n *types.Named) bool {
	if !c.officialRundir || n == nil || !n.Obj().Exported() || n != n.Origin() || n.TypeParams().Len() != 1 || n.NumMethods() != 0 {
		return false
	}
	p := n.TypeParams().At(0)
	r, ok := n.Underlying().(*types.Struct)
	if !ok || r.NumFields() != 1 || r.Tag(0) != "" || !types.Identical(p.Constraint(), types.Universe.Lookup("any").Type()) {
		return false
	}
	f := r.Field(0)
	return f.Exported() && !f.Embedded() && types.Identical(f.Type(), p)
}

func (c *Compiler) closedBoxTarget(t types.Type) *types.Named {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.TypeArgs().Len() != 1 || !c.closedScalarBox(n.Origin()) || !genericScalar(n.TypeArgs().At(0)) {
		return nil
	}
	return n
}

func (e Emitter) closedBoxDecl(a *ast.TypeSpec) string {
	if !e.c.officialRundir || a.TypeParams != nil {
		return ""
	}
	target := e.c.closedBoxTarget(e.p.Info.TypeOf(a.Type))
	if target == nil {
		return ""
	}
	if a.Assign.IsValid() {
		alias, ok := e.p.Info.Defs[a.Name].Type().(*types.Alias)
		if !ok || alias.TypeParams().Len() != 0 || !types.Identical(alias, target) {
			return ""
		}
		return "#[allow(non_camel_case_types)]\npub(crate) type " + name(a.Name.Name) + " = " + e.valueType(target, a) + ";\n"
	}
	// A definition has a new identity, even with identical fields. Emit a
	// fresh Rust struct rather than a second alias to the specialization.
	defined, ok := e.p.Info.Defs[a.Name].Type().(*types.Named)
	if !ok || defined.NumMethods() != 0 || !types.Identical(defined.Underlying(), target.Underlying()) {
		return ""
	}
	f := target.Underlying().(*types.Struct).Field(0)
	traits := "Clone, Debug, Default, PartialEq"
	if !hasFloatField(defined) {
		traits += ", Eq"
	}
	return fmt.Sprintf("#[derive(%s)]\npub struct %s {\n%s %s: %s,\n}\n", traits, name(a.Name.Name), e.c.libraryMemberVisibility(f.Name()), name(f.Name()), e.valueType(f.Type(), a))
}

// Distinguish a definition over a concrete box from an unrelated struct with
// identical fields. Go underlying types alone cannot establish this provenance.
func (c *Compiler) closedBoxReceiver(t types.Type) bool {
	if c.closedBoxTarget(t) != nil {
		return true
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.NumMethods() != 0 {
		return false
	}
	p := c.pkgs[n.Obj().Pkg().Path()]
	if p == nil {
		return false
	}
	for _, f := range p.Files {
		for _, decl := range f.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok || g.Tok != token.TYPE {
				continue
			}
			for _, raw := range g.Specs {
				a := raw.(*ast.TypeSpec)
				if p.Info.Defs[a.Name] == n.Obj() {
					return !a.Assign.IsValid() && c.closedBoxTarget(p.Info.TypeOf(a.Type)) != nil
				}
			}
		}
	}
	return false
}

// Return an exact int/string field operand, never a method/getter, promoted
// selector, pointer dereference or named scalar. These two Go payloads already
// have complete terminal byte renderings; a recoverable panic is not text.
func (e Emitter) boxPanicField(call *ast.CallExpr) *ast.SelectorExpr {
	if !e.recoverBuiltin(call, "panic", 1) {
		return nil
	}
	s, ok := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	sel := e.p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 || !e.c.closedBoxReceiver(sel.Recv()) {
		return nil
	}
	if _, ok := ast.Unparen(s.X).(*ast.Ident); !ok {
		return nil
	}
	r, ok := sel.Recv().Underlying().(*types.Struct)
	if !ok || r.NumFields() != 1 || r.Tag(0) != "" || r.Field(0).Embedded() || !r.Field(0).Exported() {
		return nil
	}
	t := e.p.Info.TypeOf(s)
	if !types.Identical(t, types.Typ[types.Int]) && !types.Identical(t, types.Typ[types.String]) {
		return nil
	}
	return s
}

// Reuse the existing terminal-panic transport only for a closed testdir
// command with no functions besides main, external imports, init expressions,
// user calls, defers, goroutines, or recover. Refuse mixed panic sites, not just
// the chosen site. Do not statically decide any branch or substitute a zero.
func (e Emitter) closedBoxPanic(call *ast.CallExpr) string {
	if !e.c.officialRundir || e.p.ImportPath != "main" || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	field := e.boxPanicField(call)
	if field == nil {
		return ""
	}
	found := false
	for _, p := range e.c.pkgs {
		for _, imported := range p.Type.Imports() {
			if q := e.c.pkgs[imported.Path()]; q == nil || q.Type != imported {
				return ""
			}
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.GenDecl:
					if d.Tok != token.TYPE && d.Tok != token.IMPORT {
						return ""
					}
				case *ast.FuncDecl:
					if p != e.p || d.Name.Name != "main" || d.Recv != nil || d.Body == nil {
						return ""
					}
					safe := true
					ast.Inspect(d.Body, func(n ast.Node) bool {
						switch n := n.(type) {
						case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
							safe = false
						case *ast.CallExpr:
							if e.boxPanicField(n) == nil {
								safe = false
							}
							found = found || n == call
						}
						return safe
					})
					if !safe {
						return ""
					}
				default:
					return ""
				}
			}
		}
	}
	if !found {
		return ""
	}
	v := e.eval(field, nil)
	e.c.usesTerminalTextPanic = true
	if types.Identical(e.p.Info.TypeOf(field), types.Typ[types.Int]) {
		return "crate::go_terminal_text_panic::raise((" + v + ").to_string().as_bytes())"
	}
	return "crate::go_terminal_text_panic::raise((" + v + ").bytes())"
}
